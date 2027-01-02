package app

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Settings struct {
	Quality     string `json:"quality,omitempty"`
	SaveDir     string `json:"saveDir"`
	Concurrency int    `json:"concurrency"`
	Proxy       string `json:"proxy"`
	Account     string `json:"account"`
	PasswordEnc string `json:"passwordEnc,omitempty"`
}

type Task struct {
	trace       *taskTrace
	meter       speedMeter
	Quality     string `json:"quality,omitempty"` // 仅视频，策略与实际版本分别记录
	Resolved    bool   `json:"resolved,omitempty"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Path        string `json:"path"`                  // 相对路径
	SavedAs     string `json:"savedAs,omitempty"`     // 目标已存在时实际保存的相对路径
	PrivatePart bool   `json:"privatePart,omitempty"` // 同名不同文件独立保留断点
	Size        int64  `json:"size"`
	SourceSize  int64  `json:"sourceSize,omitempty"` // 分享中的原始大小，换链时不受转码进度影响
	Done        int64  `json:"done"`
	Status      string `json:"status"` // queued/downloading/paused/completed/failed/cancelled
	Error       string `json:"error,omitempty"`
	Note        string `json:"note,omitempty"` // 下载中瞬时状态（无数据断开换直链重试等），前端显示在进度行
	Speed       int64  `json:"speed"`
	Transcoded  bool   `json:"transcoded"`
	ShareID     string `json:"-"`
	FileID      string `json:"-"`
	PassToken   string `json:"-"`
	PassCode    string `json:"-"`
	Source      string `json:"source"`
	SaveDir     string `json:"saveDir"`
	CreatedAt   int64  `json:"createdAt"`
	FinishedAt  int64  `json:"finishedAt,omitempty"`
}

type App struct {
	taskVersion uint64
	scan        *residueScan
	dataDir     string
	mu          sync.Mutex
	set         Settings
	tasks       []*Task
	cancels     map[string]context.CancelFunc
	activePaths map[string]bool
	workers     sync.WaitGroup
	closing     bool
	saveMu      sync.Mutex
	key         []byte
	device      string
	// thumbRT 仅测试注入（缩略图代理的上游传输层），生产为 nil 走全局代理。
	thumbRT http.RoundTripper
}

func New(dataDir string) (*App, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	a := &App{dataDir: dataDir, taskVersion: uint64(time.Now().UnixNano()), cancels: map[string]context.CancelFunc{},
		set: Settings{Concurrency: 3, Quality: qualityAuto}}
	// secret key
	kp := filepath.Join(dataDir, "secret.key")
	if b, err := os.ReadFile(kp); err == nil && len(b) == 32 {
		a.key = b
	} else {
		a.key = make([]byte, 32)
		_, _ = rand.Read(a.key)
		_ = os.WriteFile(kp, a.key, 0600)
	}
	if err := readJSONFile(filepath.Join(dataDir, "settings.json"), &a.set); err != nil {
		return nil, err
	}
	if q, err := videoQuality(a.set.Quality); err == nil {
		a.set.Quality = q
	} else {
		return nil, err
	}
	if a.set.Concurrency < 1 || a.set.Concurrency > 16 {
		a.set.Concurrency = 3
	}
	if n, err := normalizeDir(a.set.SaveDir); err == nil {
		a.set.SaveDir = n
	}
	if b, err := os.ReadFile(filepath.Join(dataDir, "device.id")); err == nil {
		a.device = strings.TrimSpace(string(b))
	}
	if a.device == "" {
		a.device = md5hex(fmt.Sprint(time.Now().UnixNano()))
		_ = os.WriteFile(filepath.Join(dataDir, "device.id"), []byte(a.device), 0600)
	}
	var disk []taskDisk
	if err := readJSONFile(filepath.Join(dataDir, "tasks.json"), &disk); err != nil {
		return nil, err
	}
	for _, d := range disk {
		t := d.Task
		t.trace = d.Trace
		t.Error = safeError(t.Error)
		t.ShareID, t.FileID, t.PassToken, t.PassCode = d.ShareID, d.FileID, d.PassToken, d.PassCode
		if t.Status == "downloading" || t.Status == "queued" {
			t.Status = "paused"
			t.eventLocked("pause", "应用重启，等待手动继续")
		}
		t.Speed, t.Note = 0, ""
		a.tasks = append(a.tasks, &t)
	}
	a.targetsLocked().isolateLegacyParts()
	return a, nil
}

// 损坏或不可读时保留原文件，防止按空列表启动后覆盖用户记录。
func readJSONFile(path string, dst any) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("读取 %s 失败，原文件已保留: %w", path, err)
	}
	return nil
}

func (a *App) settings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.set
}

// 写完并关闭临时文件后再原子替换，避免重启时读到半份 JSON。
func writeJSONFile(path string, v any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pikporter-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	// 任务快照包含近期事件和速度采样，频繁保存时避免额外的缩进和编码开销。
	if _, tasks := v.([]taskDisk); !tasks {
		enc.SetIndent("", "  ")
	}
	err = enc.Encode(v)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// taskDisk 任务落盘结构：ShareID/FileID/PassToken/PassCode 必须持久化，
// 否则应用重启/升级后重试时重新解析带空 share_id/file_id，
// PikPak 回 HTTP 400 error_code 3。API 仍用 Task 的 json:"-" 隐藏这些字段。
type taskDisk struct {
	Task
	Trace     *taskTrace `json:"diagnostics,omitempty"`
	ShareID   string     `json:"shareId"`
	FileID    string     `json:"fileId"`
	PassToken string     `json:"passToken"`
	PassCode  string     `json:"passCode,omitempty"`
}

func (a *App) saveTasks() error {
	// 先串行化保存，再取快照，防止旧快照后写覆盖新状态。
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	a.mu.Lock()
	a.taskVersion++
	disk := taskSnapshot(a.tasks)
	a.mu.Unlock()
	if err := writeJSONFile(filepath.Join(a.dataDir, "tasks.json"), disk); err != nil {
		log.Printf("保存下载任务失败: %v", err)
		return err
	}
	return nil
}

func taskSnapshot(tasks []*Task) []taskDisk {
	disk := make([]taskDisk, 0, len(tasks))
	for _, t := range tasks {
		disk = append(disk, taskDisk{Task: *t, Trace: t.trace.clone(), ShareID: t.ShareID, FileID: t.FileID,
			PassToken: t.PassToken, PassCode: t.PassCode})
	}
	return disk
}

// 内存队列已更新，保存失败也要继续调度，同时告知调用方重启后可能恢复旧记录。
func (a *App) saveTaskAction(w http.ResponseWriter, schedule bool) bool {
	err := a.saveTasks()
	if schedule {
		a.schedule()
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, errors.New("任务已更新，但未能保存到磁盘，重启后可能恢复旧记录。请检查应用数据目录的空间和权限"))
		return false
	}
	return true
}

func (a *App) encrypt(s string) string {
	block, _ := aes.NewCipher(a.key)
	g, _ := cipher.NewGCM(block)
	nonce := make([]byte, g.NonceSize())
	_, _ = rand.Read(nonce)
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(s), nil))
}
func (a *App) decrypt(s string) string {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return ""
	}
	block, _ := aes.NewCipher(a.key)
	g, _ := cipher.NewGCM(block)
	if len(raw) < g.NonceSize() {
		return ""
	}
	b, err := g.Open(nil, raw[:g.NonceSize()], raw[g.NonceSize():], nil)
	if err != nil {
		return ""
	}
	return string(b)
}

// normalizeDir 把保存目录规范成绝对路径。真机事故：手动输入
// vol3/1000/4T/video/pik（少开头斜杠）被当相对路径，mkdir 相对包用户
// 工作目录必然 permission denied。NAS 卷路径（volN/...）自动补斜杠，
// 其他相对路径直接报错说明，不再静默存下。
func normalizeDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("请先在设置里填写保存目录")
	}
	dir = strings.ReplaceAll(dir, "\\", "/")
	if !strings.HasPrefix(dir, "/") {
		seg := strings.SplitN(dir, "/", 2)[0]
		if len(seg) > 3 && strings.HasPrefix(seg, "vol") {
			dir = "/" + dir
		} else {
			return "", fmt.Errorf("保存目录须是绝对路径（以 / 开头，如 /vol3/1000/4T/video/pik），当前填的是相对路径：%s", dir)
		}
	}
	return filepath.Clean(dir), nil
}

func accessiblePaths() []string {
	raw := os.Getenv("TRIM_DATA_ACCESSIBLE_PATHS")
	if raw == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(raw, ":") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if n, err := normalizeDir(p); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// inFnOS 判断是否跑在飞牛包环境（授权目录应由 fnOS 注入）。
func inFnOS() bool {
	return os.Getenv("TRIM_PKGVAR") != "" || os.Getenv("TRIM_APPDEST") != ""
}

func dirWritable(dir string) bool {
	// 真写探针：access(W_OK) 对 ACL/只读授权不可靠，写临时文件最准。
	f, err := os.CreateTemp(dir, ".pikporter-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

type dirStatus struct {
	Path     string `json:"path"`
	Exists   bool   `json:"exists"`
	Writable bool   `json:"writable"`
}

func statusOf(dir string) dirStatus {
	st := dirStatus{Path: dir}
	if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
		st.Exists = true
		st.Writable = dirWritable(dir)
	}
	return st
}

// checkSaveDir 下载前预检：规范化 → 授权范围 → 建目录 → 可写探针，
// 每一步失败都给明确原因，不再让任务以 permission denied 含糊失败。
func (a *App) checkSaveDir(dir string) (string, error) {
	norm, err := normalizeDir(dir)
	if err != nil {
		return "", err
	}
	paths := accessiblePaths()
	if len(paths) == 0 {
		if inFnOS() {
			return "", fmt.Errorf("飞牛尚未把已授权目录注入应用（TRIM_DATA_ACCESSIBLE_PATHS 为空）：请在飞牛应用中心打开 Pik直下设置，授权保存目录所在文件夹（读写），然后重启应用，再回来下载。只授权不重启不生效")
		}
		// 本地开发无注入时只做可写预检
	} else {
		ok := false
		for _, p := range paths {
			if norm == p || strings.HasPrefix(norm, p+string(os.PathSeparator)) {
				ok = true
			}
		}
		if !ok {
			return "", fmt.Errorf("保存目录 %s 不在飞牛已授权目录内（已授权：%s）。请在飞牛应用设置里授权该目录（读写）并重启应用，或改选已授权目录", norm, strings.Join(paths, "、"))
		}
	}
	if err := os.MkdirAll(norm, 0755); err != nil {
		return "", fmt.Errorf("保存目录 %s 无法创建：%v。常见原因：授权的是只读、授权后未重启应用、或父目录不允许包用户写入。请确认授权为读写并重启应用", norm, err)
	}
	if !dirWritable(norm) {
		return "", fmt.Errorf("保存目录 %s 不可写（包用户无写权限）：请确认飞牛授权为读写且授权后已重启应用", norm)
	}
	return norm, nil
}

// httpClient 按代理设置构造（http/https/socks5）。
func (a *App) httpClient() *http.Client {
	// 连接层超时：直链/代理挂起时不能无限等（此前零超时，下载可假死数分钟不报错）。
	// Body 读取无进展由 downloadRange 的看门狗处理，这里只管建连与响应头。
	tr := &http.Transport{Proxy: nil,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 5 * time.Second,
	}
	if proxy := a.settings().Proxy; proxy != "" {
		if u, err := url.Parse(proxy); err == nil {
			switch u.Scheme {
			case "http", "https", "socks5", "socks5h":
				tr.Proxy = http.ProxyURL(u)
			}
		}
	}
	return &http.Client{Transport: tr}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// 网关身份校验：只信任统一网关 Unix socket 转发的 X-Trim-* 头。
// 注意：手机飞牛 App 打开时若页面只显示 "invalid token"，那是 fnOS 网关在
// 请求到达本应用之前做的会话校验失败（本应用从不返回该文案），多为手机端
// 缓存了旧入口/旧会话；重装或重启应用重新注册网关、退出手机 App 重新登录
// 后再打开即可。请求真正到达这里时，非管理员/缺身份头给友好页，不白屏。
func (a *App) GatewayHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isAdmin := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Trim-Isadmin")))
		if isAdmin != "true" && isAdmin != "1" && isAdmin != "yes" {
			// 只记身份头是否存在与 Isadmin 原值，不记 userid/username 值，便于 NAS 日志定位手机入口问题
			log.Printf("网关请求被拒（非管理员或缺身份头）: X-Trim-Isadmin=%q userid存在=%v username存在=%v path=%s ua=%q",
				isAdmin, r.Header.Get("X-Trim-Userid") != "", r.Header.Get("X-Trim-Username") != "",
				r.URL.Path, r.UserAgent())
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8">`+
				`<meta name="viewport" content="width=device-width, initial-scale=1"><title>Pik直下</title></head>`+
				`<body style="font-family:system-ui,sans-serif;padding:32px 20px;color:#222;max-width:520px;margin:auto">`+
				`<h2 style="margin:0 0 12px">Pik直下仅飞牛管理员可使用</h2>`+
				`<p style="line-height:1.7;color:#555">当前账号不是飞牛管理员，或飞牛没有把登录身份传给应用。`+
				`请用管理员账号登录飞牛后，从桌面或手机飞牛 App 重新打开「Pik直下」；`+
				`若手机端仍打不开，请先退出飞牛 App 重新登录，再打开。</p></body></html>`)
			return
		}
		a.route(w, r)
	})
}
func (a *App) DevHandler() http.Handler { return http.HandlerFunc(a.route) }

func (a *App) route(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	// 网关前缀 /app/pikporter
	path = strings.TrimPrefix(path, "/app/pikporter")
	if path == "" {
		path = "/"
	}
	switch {
	case path == "/" || path == "/index.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, indexHTML)
	case path == "/api/settings" && r.Method == "GET":
		s := a.settings()
		roots := accessiblePaths()
		rootStatus := make([]dirStatus, 0, len(roots))
		for _, p := range roots {
			rootStatus = append(rootStatus, statusOf(p))
		}
		saveStatus := dirStatus{Path: s.SaveDir}
		saveErr := ""
		if s.SaveDir != "" {
			if norm, err := normalizeDir(s.SaveDir); err == nil {
				saveStatus = statusOf(norm)
			} else {
				saveErr = err.Error()
			}
		}
		writeJSON(w, map[string]any{"saveDir": s.SaveDir, "concurrency": s.Concurrency, "quality": s.Quality,
			"proxy": s.Proxy, "account": s.Account, "hasPassword": s.PasswordEnc != "",
			"accessiblePaths": roots, "accessibleStatus": rootStatus,
			"saveDirStatus": saveStatus, "saveDirError": saveErr, "inFnOS": inFnOS()})
	case path == "/api/settings" && r.Method == "POST":
		var in struct {
			SaveDir     string `json:"saveDir"`
			Concurrency int    `json:"concurrency"`
			Quality     string `json:"quality"`
			Proxy       string `json:"proxy"`
			Account     string `json:"account"`
			Password    string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, 400, err)
			return
		}
		if _, err := videoQuality(in.Quality); err != nil {
			writeErr(w, 400, err)
			return
		}
		if in.Concurrency < 1 || in.Concurrency > 16 {
			writeErr(w, 400, fmt.Errorf("同时下载数须在 1–16"))
			return
		}
		// 保存目录规范化+预检：相对 vol 路径补斜杠，授权/可写问题当场报错，
		// 不存一个下载时才 permission denied 的目录。空目录允许先存其他设置。
		saveDir := strings.TrimSpace(in.SaveDir)
		if saveDir != "" {
			norm, err := a.checkSaveDir(saveDir)
			if err != nil {
				writeErr(w, 400, err)
				return
			}
			saveDir = norm
		}
		a.mu.Lock()
		next := a.set
		next.SaveDir, next.Concurrency, next.Proxy, next.Account = saveDir, in.Concurrency, in.Proxy, in.Account
		if in.Quality != "" {
			next.Quality = in.Quality
		}
		if in.Password != "" {
			next.PasswordEnc = a.encrypt(in.Password)
		}
		if err := writeJSONFile(filepath.Join(a.dataDir, "settings.json"), next); err != nil {
			a.mu.Unlock()
			writeErr(w, 500, fmt.Errorf("保存设置失败: %w", err))
			return
		}
		a.set = next
		a.mu.Unlock()
		a.schedule()
		writeJSON(w, map[string]bool{"ok": true})
	case path == "/api/logs" && r.Method == "GET":
		a.handleLogs(w, r)
	case path == "/api/residue/scan" && r.Method == "POST":
		a.scanResidue(w, r)
	case path == "/api/residue/clean" && r.Method == "POST":
		a.cleanResidue(w, r)
	case path == "/api/dirs":
		a.handleDirs(w, r)
	case path == "/api/parse" && r.Method == "POST":
		a.handleParse(w, r)
	case path == "/api/thumb" && r.Method == "GET":
		a.handleThumb(w, r)
	case path == "/api/tasks" && r.Method == "GET":
		a.mu.Lock()
		version := strconv.FormatUint(a.taskVersion, 10)
		w.Header().Set("Cache-Control", "no-store")
		// 结构未变时，只有运行中的任务需要传输进度。日志详情由独立接口按需读取。
		if r.URL.Query().Get("version") == version {
			var progress []taskProgress
			for _, t := range a.tasks {
				if t.Status == "downloading" {
					progress = append(progress, taskProgress{ID: t.ID, Done: t.Done, Size: t.Size, Speed: t.Speed, Note: t.Note})
				}
			}
			a.mu.Unlock()
			writeJSON(w, map[string]any{"version": version, "progress": progress})
			return
		}
		tasks := make([]Task, len(a.tasks))
		for i, t := range a.tasks {
			tasks[i] = *t
		}
		a.mu.Unlock()
		// 同批下载通常共用分享链接，整批只需去除一次链接中的提取码。
		sources := make(map[string]string)
		for i := range tasks {
			raw := tasks[i].Source
			if _, ok := sources[raw]; !ok {
				sources[raw] = publicSource(raw)
			}
			tasks[i].Source = sources[raw]
		}
		sort.SliceStable(tasks, func(i, j int) bool {
			rank := func(s string) int {
				switch s {
				case "downloading":
					return 0
				case "queued":
					return 1
				case "paused":
					return 2
				case "failed":
					return 3
				default:
					return 4
				}
			}
			if rank(tasks[i].Status) != rank(tasks[j].Status) {
				return rank(tasks[i].Status) < rank(tasks[j].Status)
			}
			// 同一状态下保持位置稳定，速度变化不应重建整页或移动操作按钮。
			return false
		})
		writeJSON(w, map[string]any{"tasks": tasks, "version": version})
	case path == "/api/tasks" && r.Method == "POST":
		a.handleCreateTasks(w, r)
	case path == "/api/tasks/batch" && r.Method == "POST":
		a.handleBatchTasks(w, r)
	case strings.HasPrefix(path, "/api/tasks/") && r.Method == "POST":
		a.handleTaskAction(w, r, strings.TrimPrefix(path, "/api/tasks/"))
	default:
		http.NotFound(w, r)
	}
}

// 缩略图代理：前端 <img> 只请求同源 /api/thumb?u=...，由后端走全局代理
// 拉取，避免防盗链/跨域，且不把文件下载直链暴露给前端（这里只代理
// thumbnail_link/icon_link，永不代理 web_content_link/medias 直链）。
// 入口在 GatewayHandler 管理员校验之后，与其他 /api 一致。
const thumbMaxBytes = 10 << 20 // 10 MiB，SIZE_LARGE 缩略图足够，防大文件滥用

// validateThumbURL 只允许 https 且域名为 PikPak 相关或 CDN：
// pikpak 官方域名后缀、常见 CDN 后缀、或含 cdn 段的域名标签。
// 拒绝 http、IP 直连、localhost/内网后缀、带账号信息、非 443 端口，
// 以及 pikpak.evil.com / evilpikpak.com 这类仿冒域名。
func validateThumbURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("预览图地址不合法（只允许 https）")
	}
	if u.User != nil {
		return nil, fmt.Errorf("预览图地址不合法（不允许带账号信息）")
	}
	if p := u.Port(); p != "" && p != "443" {
		return nil, fmt.Errorf("预览图地址不合法（只允许 443 端口）")
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") || net.ParseIP(host) != nil {
		return nil, fmt.Errorf("预览图域名不允许")
	}
	for _, suf := range []string{
		"mypikpak.com", "mypikpak.net", "pikpak.com", "pikpak.net",
		// 常见 CDN 基础设施后缀（缩略图实际托管域名未经 NAS 实测，覆盖面尽量宽）
		"cloudfront.net", "akamaihd.net", "akamaized.net", "fastly.net",
		"aliyuncs.com", "myqcloud.com", "qiniucdn.com", "clouddn.com",
		"bcebos.com", "googleusercontent.com", "azureedge.net",
		"bunnycdn.com", "cdn77.org",
	} {
		if host == suf || strings.HasSuffix(host, "."+suf) {
			return u, nil
		}
	}
	for _, label := range strings.Split(host, ".") {
		if label == "cdn" || strings.HasPrefix(label, "cdn-") ||
			strings.HasSuffix(label, "-cdn") || strings.Contains(label, "-cdn-") {
			return u, nil
		}
	}
	return nil, fmt.Errorf("预览图域名不在允许范围（只允许 PikPak/CDN 域名）")
}

func (a *App) handleThumb(w http.ResponseWriter, r *http.Request) {
	u, err := validateThumbURL(r.URL.Query().Get("u"))
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	client := a.httpClient() // 走全局代理设置，与解析/下载一致
	if a.thumbRT != nil {
		client.Transport = a.thumbRT
	}
	client.Timeout = 30 * time.Second
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("预览图重定向次数过多")
		}
		_, err := validateThumbURL(req.URL.String()) // 重定向目标同样校验
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		writeErr(w, 400, fmt.Errorf("预览图地址不合法"))
		return
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Referer", "https://mypikpak.com/")
	req.Header.Set("Accept", "image/*")
	resp, err := client.Do(req)
	if err != nil {
		// 只记域名与底层错误，不记完整地址（缩略图 URL 可能带签名参数）
		detail := err
		var ue *url.Error
		if errors.As(err, &ue) {
			detail = ue.Err
		}
		log.Printf("预览图代理失败 host=%s: %v", u.Hostname(), detail)
		writeErr(w, 502, fmt.Errorf("预览图加载失败（检查网络/代理）"))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeErr(w, 502, fmt.Errorf("预览图加载失败（上游 HTTP %d）", resp.StatusCode))
		return
	}
	if resp.ContentLength > thumbMaxBytes {
		writeErr(w, 413, fmt.Errorf("预览图过大"))
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, thumbMaxBytes+1))
	if err != nil {
		writeErr(w, 502, fmt.Errorf("预览图加载失败（读取中断）"))
		return
	}
	if len(data) > thumbMaxBytes {
		writeErr(w, 413, fmt.Errorf("预览图过大"))
		return
	}
	ct := strings.ToLower(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]))
	if !strings.HasPrefix(ct, "image/") {
		// 部分 CDN 对缩略图回 octet-stream：以内容嗅探为准，非图片一律拒绝
		if sniff := http.DetectContentType(data); strings.HasPrefix(sniff, "image/") {
			ct = sniff
		} else {
			writeErr(w, 502, fmt.Errorf("预览图不是图片内容"))
			return
		}
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("Cache-Control", "private, max-age=3600")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Content-Disposition", "inline")
	_, _ = w.Write(data)
}

// handleDirs 目录弹窗选择（与 TG搬运工一致）：只能在已授权目录内浏览，
// 每项带可写状态，当前目录可直接选定，也可新建子文件夹后选。
func (a *App) handleDirs(w http.ResponseWriter, r *http.Request) {
	roots := accessiblePaths()
	type entry struct {
		Name     string `json:"name"`
		Path     string `json:"path"`
		Writable bool   `json:"writable"`
	}
	if r.Method == "POST" { // 新建子文件夹 {parent,name}
		var in struct {
			Parent string `json:"parent"`
			Name   string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, 400, err)
			return
		}
		parent, err := normalizeDir(in.Parent)
		if err != nil {
			writeErr(w, 400, err)
			return
		}
		name := strings.TrimSpace(strings.ReplaceAll(in.Name, "/", ""))
		if name == "" || name == "." || name == ".." {
			writeErr(w, 400, fmt.Errorf("文件夹名不能为空"))
			return
		}
		target := filepath.Join(parent, name)
		if _, err := a.checkSaveDir(target); err != nil {
			writeErr(w, 400, err)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "path": target})
		return
	}
	dir := strings.TrimSpace(r.URL.Query().Get("path"))
	if len(roots) == 0 {
		hint := "尚未授权任何目录：请先在飞牛应用中心打开 Pik直下设置，授权保存目录所在文件夹（读写）并重启应用，再回来选择；只授权不重启不生效"
		if !inFnOS() {
			hint = "本地开发模式未注入授权目录，可手动输入绝对路径"
		}
		writeJSON(w, map[string]any{"roots": []string{}, "path": "", "parent": "", "dirs": []entry{}, "writable": false, "hint": hint})
		return
	}
	if dir == "" {
		dirs := make([]entry, 0, len(roots))
		for _, p := range roots {
			dirs = append(dirs, entry{p, p, statusOf(p).Writable})
		}
		writeJSON(w, map[string]any{"roots": roots, "path": "", "parent": "", "dirs": dirs, "writable": false, "hint": ""})
		return
	}
	norm, err := normalizeDir(dir)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	ok := false
	for _, p := range roots {
		if norm == p || strings.HasPrefix(norm, p+string(os.PathSeparator)) {
			ok = true
		}
	}
	if !ok {
		writeErr(w, 403, fmt.Errorf("目录 %s 不在已授权范围内（已授权：%s）", norm, strings.Join(roots, "、")))
		return
	}
	ents, err := os.ReadDir(norm)
	if err != nil {
		writeErr(w, 400, fmt.Errorf("无法读取目录 %s：%v（授权后请重启应用）", norm, err))
		return
	}
	dirs := []entry{}
	for _, e := range ents {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			full := filepath.Join(norm, e.Name())
			dirs = append(dirs, entry{e.Name(), full, statusOf(full).Writable})
		}
	}
	sort.Slice(dirs, func(i, j int) bool { return dirs[i].Name < dirs[j].Name })
	parent := ""
	if par := filepath.Dir(norm); par != norm {
		for _, p := range roots {
			if par == p || strings.HasPrefix(par, p+string(os.PathSeparator)) {
				parent = par
			}
		}
	}
	writeJSON(w, map[string]any{"roots": roots, "path": norm, "parent": parent, "dirs": dirs,
		"writable": statusOf(norm).Writable, "hint": ""})
}

type parseItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	IsFolder  bool   `json:"isFolder"`
	Status    string `json:"status"`              // direct/transcoded/need-account/folder
	Thumb     string `json:"thumb,omitempty"`     // thumbnail_link 优先，退回 icon_link；经 /api/thumb 代理加载
	ThumbKind string `json:"thumbKind,omitempty"` // thumbnail=真缩略图/封面，icon=文件图标
	Media     string `json:"media,omitempty"`     // image/video/""，前端据此标注可预览/封面
}

func (a *App) handleParse(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL      string `json:"url"`
		PassCode string `json:"passCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, err)
		return
	}
	shareID, parentID, passCode, err := parseShareURL(in.URL)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	if in.PassCode != "" {
		passCode = in.PassCode
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	client := a.httpClient()
	defer client.CloseIdleConnections()
	c := newPikClient(client, a.device)
	passToken, err := c.passToken(ctx, shareID, passCode)
	if err != nil {
		writeErr(w, 502, err)
		return
	}
	items := make([]parseItem, 0)
	visiting := make(map[string]bool)
	var walk func(parent, prefix string, depth int) error
	walk = func(parent, prefix string, depth int) error {
		if depth > maxShareDepth {
			return fmt.Errorf("分享目录超过 %d 层，未完成解析，请分批粘贴子目录链接", maxShareDepth)
		}
		if visiting[parent] {
			return errors.New("分享目录存在循环，未完成解析，请检查子目录链接")
		}
		visiting[parent] = true
		defer delete(visiting, parent)
		files, err := c.listDir(ctx, shareID, parent, passToken)
		if err != nil {
			return err
		}
		for _, f := range files {
			if len(items) >= maxShareEntries {
				return errLargeShare
			}
			p := f.Name
			if prefix != "" {
				p = prefix + "/" + f.Name
			}
			if f.isFolder() {
				items = append(items, parseItem{ID: f.ID, Name: f.Name, Path: p, IsFolder: true, Status: "folder"})
				if err := walk(f.ID, p, depth+1); err != nil {
					return err
				}
			} else {
				st := "need-account"
				if f.isImage() && f.ThumbnailLink != "" {
					// 不走下载接口：分享预览的 SIZE_LARGE 大图可直接下，
					// 不是原图（原图仍需账号），前端标注「大图直下」
					st = "image"
				}
				if f.isVideo() {
					if f.sizeInt() > originCap {
						st = "transcoded"
					} else {
						st = "direct"
					}
				}
				thumb, thumbKind := f.thumb()
				if thumb != "" {
					if _, err := validateThumbURL(thumb); err != nil {
						// 域名不在代理允许范围就不透传，前端显示「无预览图」；
						// 只记域名不记完整地址，便于 NAS 日志核对真实缩略图域名
						if tu, e := url.Parse(thumb); e == nil {
							log.Printf("预览图域名不在允许范围，已隐藏 host=%s kind=%s", tu.Hostname(), thumbKind)
						}
						thumb, thumbKind = "", ""
					}
				}
				items = append(items, parseItem{ID: f.ID, Name: f.Name, Path: p, Size: f.sizeInt(),
					Status: st, Thumb: thumb, ThumbKind: thumbKind, Media: f.mediaKind()})
			}
		}
		return nil
	}
	err = walk(parentID, "", 0)
	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			writeErr(w, http.StatusGatewayTimeout, errors.New("分享解析超时，请分批粘贴子目录链接"))
		}
		return
	}
	if err != nil {
		writeErr(w, 502, err)
		return
	}
	backfilled := a.backfillPassCode(shareID, parentID, passCode, passToken, items)
	cfg := a.settings()
	writeJSON(w, map[string]any{"shareId": shareID, "passToken": passToken, "passCode": passCode, "items": items,
		"backfilled": backfilled,
		"hasAccount": cfg.Account != "" && cfg.PasswordEnc != ""})
}

// 提取码属于分享。只有同一解析根目录内的唯一完整路径才可补缺失的
// 文件 ID，绝不改写已有 ID，也不按文件名给无来源任务推测分享。
func (a *App) backfillPassCode(shareID, parentID, passCode, passToken string, items []parseItem) int {
	if passCode == "" || shareID == "" {
		return 0
	}
	byPath := map[string]parseItem{}
	for _, it := range items {
		if it.IsFolder {
			continue
		}
		if _, exists := byPath[it.Path]; exists {
			byPath[it.Path] = parseItem{}
		} else {
			byPath[it.Path] = it
		}
	}
	n := 0
	a.mu.Lock()
	for _, t := range a.tasks {
		if t.Status == "completed" || t.Status == "downloading" || a.cancels[t.ID] != nil || t.shareKey() != shareID {
			continue
		}
		sid, parent, _, _ := parseShareURL(t.Source)
		if sid != "" && sid != shareID {
			continue
		}
		item := byPath[t.Path]
		if t.FileID == "" && (sid != shareID || parent != parentID || item.ID == "" ||
			(t.sourceSize() > 0 && t.sourceSize() != item.Size)) {
			continue
		}
		changed := false
		if t.PassCode != passCode {
			t.PassCode = passCode
			changed = true
		}
		if t.ShareID == "" {
			t.ShareID = shareID
			changed = true
		}
		if t.FileID == "" {
			t.FileID = item.ID
			changed = true
		}
		if passToken != "" && t.PassToken != passToken {
			t.PassToken = passToken
			changed = true
		}
		if strings.Contains(t.Error, "提取码") {
			t.Error = ""
			changed = true
		}
		if changed {
			n++
		}
	}
	a.mu.Unlock()
	if n > 0 {
		a.saveTasks()
	}
	return n
}

// 路径只用于限定同名候选和串行写入，不能证明文件的来源相同。
func taskTargetPath(saveDir, rel string) (string, bool) {
	norm, err := normalizeDir(saveDir)
	if err != nil || strings.TrimSpace(rel) == "" {
		return "", false
	}
	target, err := safeJoin(norm, rel)
	if err != nil {
		return "", false
	}
	return target, true
}

// 每次批量操作只按目标路径建一次索引，避免逐个重试时反复扫描整个列表。
// 条目引用原任务，因此同一批次内刚进入 queued 的任务也会参与后续去重。
type targetIndex map[string][]*Task

func (a *App) targetsLocked() targetIndex {
	idx := make(targetIndex, len(a.tasks))
	for _, t := range a.tasks {
		idx.add(t)
	}
	return idx
}

func (idx targetIndex) add(t *Task) {
	if path, ok := taskTargetPath(t.SaveDir, t.Path); ok {
		idx[path] = append(idx[path], t)
	}
}

func (idx targetIndex) duplicate(t *Task, statuses ...string) *Task {
	target, ok := taskTargetPath(t.SaveDir, t.Path)
	if !ok {
		return nil
	}
	for _, x := range idx[target] {
		if x == t || !slices.Contains(statuses, x.Status) {
			continue
		}
		if !sameRetrySource(t, x) || !t.accepts(x) {
			continue
		}
		// 文件被移走或截断后，历史记录不应阻止重新下载。
		if x.Status == "completed" && !completeFileOnDisk(x.SaveDir, x.savedPath(), x.Size) {
			continue
		}
		return x
	}
	return nil
}

// completeFileOnDisk 目标文件已存在且大小一致（size>0）时返回 true。
func completeFileOnDisk(saveDir, path string, size int64) bool {
	if size <= 0 {
		return false
	}
	target, ok := taskTargetPath(saveDir, path)
	if !ok {
		return false
	}
	fi, err := os.Stat(target)
	return err == nil && fi.Mode().IsRegular() && fi.Size() == size
}

func markTaskCompletedLocked(t *Task) {
	t.Status = "completed"
	t.Error = ""
	t.Note = ""
	t.Speed = 0
	if t.Size > 0 {
		t.Done = t.Size
	}
	if t.FinishedAt == 0 {
		t.FinishedAt = time.Now().Unix()
	}
}

// 优先使用持久化的分享 ID。旧记录只有原链接时从链接读取。
func (t *Task) shareKey() string {
	if t.ShareID != "" || t.Source == "" {
		return t.ShareID
	}
	id, _, _, _ := parseShareURL(t.Source)
	return id
}

func (t *Task) identified() bool {
	return t.FileID != "" && t.shareKey() != ""
}

// 有来源信息就必须核对身份。不能用旧的无来源记录覆盖可恢复的任务。
func sameRetrySource(t, other *Task) bool {
	x, y := t.sourceSize(), other.sourceSize()
	if x > 0 && y > 0 && x != y {
		return false
	}
	share := t.shareKey()
	return share != "" && share == other.shareKey() && t.FileID != "" && t.FileID == other.FileID
}

func (t *Task) sharePassCode() string {
	if t.PassCode != "" || t.Source == "" {
		return t.PassCode
	}
	if id, _, code, err := parseShareURL(t.Source); err == nil && id == t.shareKey() {
		return code
	}
	return ""
}

// 调用前已核实文件身份。不要清掉唯一带有可用提取码或令牌的失败记录。
func canDropFailure(failed, keep *Task) bool {
	if keep.Status == "completed" {
		return true
	}
	if keep.sharePassCode() != "" {
		return true
	}
	return failed.sharePassCode() == "" && (failed.PassToken == "" || keep.PassToken == failed.PassToken)
}

// 调用方持 a.mu。返回 removed 时只从任务列表移除当前失败记录，
// 不能调用取消下载或清理文件的逻辑，另一任务可能正使用同一断点。
func (idx targetIndex) dedupOnRetryLocked(t *Task) string {
	dup := idx.duplicate(t, "completed")
	if dup == nil {
		dup = idx.duplicate(t, "downloading", "queued")
	}
	if dup == nil && !t.identified() {
		// 身份不完整且同名任务正在写入，保留记录等待核对，不占用其断点。
		target, _ := taskTargetPath(t.SaveDir, t.Path)
		for _, other := range idx[target] {
			if other == t || (other.Status != "downloading" && other.Status != "queued") {
				continue
			}
			x, y := t.sourceSize(), other.sourceSize()
			if x == 0 || y == 0 || x == y {
				return "skipped"
			}
		}
	}
	if dup != nil && t.Status == "failed" {
		if !canDropFailure(t, dup) {
			return "skipped"
		}
		return "removed"
	}
	if dup != nil && dup.Status == "completed" {
		t.SavedAs, t.Resolved = dup.SavedAs, true
		t.SourceSize, t.Size, t.Transcoded = dup.sourceSize(), dup.Size, dup.Transcoded
		markTaskCompletedLocked(t)
		return "completed"
	}
	if dup != nil {
		return "skipped"
	}
	return ""
}

// 沿用已确认的任务 ID、实际下载版本和进度，只有成功保存后才替换失败记录。
func (t *Task) resubmit(in *Task) *Task {
	next := *t
	next.trace = t.trace.clone()
	next.eventLocked("retry", "重新提交，复用失败任务")
	next.Status, next.Error, next.Note, next.Speed, next.FinishedAt = "queued", "", "", 0, 0
	next.ShareID = in.shareKey()
	next.Quality, next.Resolved = in.Quality, t.Resolved && in.policy() == t.policy()
	if in.SourceSize > 0 {
		next.SourceSize = in.SourceSize
		if !next.Transcoded {
			next.Size = in.SourceSize
		}
	}
	if in.Source != "" {
		next.Source = in.Source
	}
	if in.PassToken != "" {
		next.PassToken = in.PassToken
	}
	next.PassCode = in.sharePassCode()
	if next.PassCode == "" {
		next.PassCode = t.sharePassCode()
	}
	return &next
}

func (a *App) handleCreateTasks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Quality   string `json:"quality"`
		ShareID   string `json:"shareId"`
		PassToken string `json:"passToken"`
		PassCode  string `json:"passCode"`
		Source    string `json:"source"`
		Items     []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Path   string `json:"path"`
			Size   int64  `json:"size"`
			Status string `json:"status"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, 400, err)
		return
	}
	cfg := a.settings()
	if in.Quality == "" {
		in.Quality = cfg.Quality
	}
	policy, err := videoQuality(in.Quality)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	saveDir, err := a.checkSaveDir(cfg.SaveDir)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	if len(in.Items) == 0 {
		writeErr(w, 400, fmt.Errorf("未勾选文件"))
		return
	}
	// 与 saveTasks 保持相同锁顺序，先原子写入完整快照，再发布给调度器。
	created, skipped, alreadyDone := 0, 0, 0
	a.saveMu.Lock()
	a.mu.Lock()
	idx := a.targetsLocked()
	var added []*Task
	reused := make(map[*Task]*Task)
	removed := make(map[*Task]bool)
	for _, it := range in.Items {
		transcoded := it.Status == "transcoded" || it.Status == "image"
		t := &Task{
			ID:   md5hex(in.ShareID + it.ID + fmt.Sprint(time.Now().UnixNano()))[:16],
			Name: it.Name, Path: it.Path, Size: it.Size, SourceSize: it.Size, Status: "queued",
			ShareID: in.ShareID, FileID: it.ID, PassToken: in.PassToken, PassCode: in.PassCode,
			Source: in.Source, SaveDir: saveDir, CreatedAt: time.Now().Unix(),
			Transcoded: transcoded,
		}
		if it.Status == "direct" || it.Status == "transcoded" || (shareFile{Name: it.Path}).isVideo() {
			t.Quality = policy
			// 未获取直链前不将按大小预估的转码版当成实际下载版本。
			t.Transcoded = false
		}
		// 同一目标可能已有多个失败副本，优先保留进度最远的一条。
		var failures []*Task
		var best *Task
		if target, ok := taskTargetPath(saveDir, t.Path); ok {
			for _, x := range idx[target] {
				if x.Status != "failed" || a.cancels[x.ID] != nil || reused[x] != nil || removed[x] || !sameRetrySource(t, x) {
					continue
				}
				failures = append(failures, x)
				if best == nil || (t.accepts(x) && !t.accepts(best)) || (t.accepts(x) == t.accepts(best) && x.Done > best.Done) {
					best = x
				}
			}
		}
		keep := idx.duplicate(t, "downloading", "queued", "paused", "completed")
		if keep != nil {
			skipped++
			if keep.Status == "completed" {
				alreadyDone++
			}
		} else if best != nil {
			keep = best.resubmit(t)
			idx.isolatePart(keep)
			reused[best] = keep
			idx.add(keep)
			created++
		} else {
			// 新任务永不接管已删除记录遗留的公共 .part。
			t.PrivatePart = true
			created++
			added = append(added, t)
			idx.add(t)
			continue
		}
		for _, failed := range failures {
			if failed.ID != keep.ID && sameRetrySource(failed, keep) && failed.accepts(keep) && canDropFailure(failed, keep) {
				removed[failed] = true
			}
		}
	}
	if len(added)+len(reused)+len(removed) > 0 {
		slices.Reverse(added)
		next := make([]*Task, 0, len(added)+len(a.tasks))
		next = append(next, added...)
		for _, old := range a.tasks {
			if removed[old] {
				continue
			}
			if replacement := reused[old]; replacement != nil {
				old = replacement
			}
			next = append(next, old)
		}
		err = writeJSONFile(filepath.Join(a.dataDir, "tasks.json"), taskSnapshot(next))
		if err == nil {
			a.tasks = next
			a.taskVersion++
		}
	}
	a.mu.Unlock()
	a.saveMu.Unlock()
	if err != nil {
		log.Printf("保存新建下载任务失败: %v", err)
		writeErr(w, http.StatusInternalServerError, errors.New("保存任务失败，未加入队列。请检查应用数据目录的空间和权限后重试"))
		return
	}
	if created > 0 {
		a.schedule()
	}
	writeJSON(w, map[string]any{"ok": true, "count": created, "skipped": skipped, "alreadyDone": alreadyDone, "removed": len(removed)})
}

// startAll 按请求到达时的状态选择所有暂停和失败任务，与界面勾选无关。
// 其他批量操作仍需显式指定 ids，避免空选择触发取消或删除。
func (a *App) handleBatchTasks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string   `json:"action"`
		IDs    []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, err)
		return
	}
	all := req.Action == "startAll"
	if !all && req.Action != "retry" && req.Action != "cancel" && req.Action != "delete" {
		writeErr(w, 400, fmt.Errorf("未知操作"))
		return
	}
	if !all && len(req.IDs) == 0 {
		writeErr(w, 400, fmt.Errorf("请选择任务"))
		return
	}
	want := make(map[string]bool, len(req.IDs))
	for _, id := range req.IDs {
		want[id] = true
	}
	n, skipped, alreadyDone := 0, 0, 0
	removed := make(map[*Task]bool)
	a.mu.Lock()
	switch req.Action {
	case "delete":
		a.tasks = slices.DeleteFunc(a.tasks, func(t *Task) bool {
			if !want[t.ID] {
				return false
			}
			a.stopLocked(t, "cancelled")
			n++
			return true
		})
	case "cancel":
		for _, t := range a.tasks {
			if want[t.ID] && t.Status != "completed" && t.Status != "cancelled" {
				a.stopLocked(t, "cancelled")
				n++
			}
		}
	case "retry", "startAll":
		idx := a.targetsLocked()
		// 先恢复已暂停的任务，让同批次的失败副本命中它，与列表顺序无关。
		statuses := []string{"paused", "failed"}
		if !all {
			statuses = append(statuses, "cancelled")
		}
		for _, status := range statuses {
			for _, t := range a.tasks {
				if t.Status != status || (!all && !want[t.ID]) {
					continue
				}
				switch a.retryLocked(t, idx) {
				case "completed":
					alreadyDone++
					skipped++
				case "removed":
					removed[t] = true
					skipped++
				case "skipped":
					skipped++
				default:
					n++
				}
			}
		}
		if len(removed) > 0 {
			a.tasks = slices.DeleteFunc(a.tasks, func(t *Task) bool { return removed[t] })
		}
	}
	a.mu.Unlock()
	enqueue := n > 0 && (all || req.Action == "retry")
	if n+alreadyDone+len(removed) > 0 && !a.saveTaskAction(w, enqueue) {
		return
	}
	writeJSON(w, map[string]any{"ok": true, "count": n, "skipped": skipped, "alreadyDone": alreadyDone, "removed": len(removed)})
}

func (a *App) handleTaskAction(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.Split(rest, "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	id, action := parts[0], parts[1]
	a.mu.Lock()
	var t *Task
	var index int
	for i, x := range a.tasks {
		if x.ID == id {
			t = x
			index = i
			break
		}
	}
	if t == nil {
		a.mu.Unlock()
		writeErr(w, 404, fmt.Errorf("任务不存在"))
		return
	}
	dedup := ""
	switch action {
	case "pause":
		if t.Status == "downloading" || t.Status == "queued" {
			a.stopLocked(t, "paused")
		}
	case "cancel":
		if t.Status != "completed" {
			a.stopLocked(t, "cancelled")
		}
	case "retry", "start":
		dedup = a.retryLocked(t, a.targetsLocked())
		if dedup == "removed" {
			a.tasks = slices.Delete(a.tasks, index, index+1)
		}
	case "delete":
		a.stopLocked(t, "cancelled")
		a.tasks = slices.Delete(a.tasks, index, index+1)
	default:
		a.mu.Unlock()
		writeErr(w, 400, fmt.Errorf("未知操作"))
		return
	}
	a.mu.Unlock()
	enqueue := (action == "retry" || action == "start") && dedup == ""
	if !a.saveTaskAction(w, enqueue) {
		return
	}
	writeJSON(w, map[string]any{"ok": true, "dedup": dedup})
}

func safeJoin(base, rel string) (string, error) {
	rel = strings.ReplaceAll(rel, "\\", "/")
	clean := filepath.Clean("/" + rel)
	target := filepath.Join(base, clean)
	if target != filepath.Clean(base) && !strings.HasPrefix(target, filepath.Clean(base)+string(os.PathSeparator)) {
		return "", fmt.Errorf("非法路径")
	}
	return target, nil
}

// 沿原分享链接的父目录逐级定位，不猜测其他目录中的同名文件。
func (a *App) recoverTaskIDs(ctx context.Context, c *pikClient, t *Task) error {
	if strings.TrimSpace(t.Source) == "" {
		return fmt.Errorf("任务缺少分享信息且无原链接，请重新解析链接创建任务")
	}
	shareID, parentID, passCode, err := parseShareURL(t.Source)
	if err != nil {
		return fmt.Errorf("任务原链接无法识别，请重新解析链接创建任务: %w", err)
	}
	if t.ShareID != "" && t.ShareID != shareID {
		return errWrongFile
	}
	if t.PassCode != "" {
		passCode = t.PassCode
	}
	if t.FileID != "" {
		// 只有分享 ID 丢失时，原链接足以补齐，不依赖目录名仍然相同。
		a.mu.Lock()
		t.ShareID, t.PassCode = shareID, passCode
		a.mu.Unlock()
		return nil
	}
	passToken, err := c.passToken(ctx, shareID, passCode)
	if err != nil {
		return err
	}
	var found *shareFile
	parts := strings.Split(t.Path, "/")
	for level, name := range parts {
		files, err := c.listDir(ctx, shareID, parentID, passToken)
		if err != nil {
			return err
		}
		folder := level < len(parts)-1
		found = nil
		for i := range files {
			f := &files[i]
			if f.Name != name || f.isFolder() != folder || f.ID == "" {
				continue
			}
			if !folder && t.sourceSize() > 0 && f.sizeInt() != t.sourceSize() {
				continue
			}
			if found != nil {
				return fmt.Errorf("分享内路径重复（%s），请重新解析选择文件", t.Path)
			}
			found = f
		}
		if found == nil {
			return fmt.Errorf("原分享中未找到该文件（%s），链接内容可能已变化，请重新解析", t.Path)
		}
		parentID = found.ID
	}
	a.mu.Lock()
	t.ShareID, t.FileID, t.PassToken, t.PassCode = shareID, found.ID, passToken, passCode
	t.SourceSize = found.sizeInt()
	a.mu.Unlock()
	return nil
}

func (a *App) transfer(ctx context.Context, t *Task) error {
	cfg := a.settings()
	client := a.httpClient()
	client.Timeout = 90 * time.Second // 只限制分享接口，下载流另有无进度监控。
	defer client.CloseIdleConnections()
	c := newPikClient(client, a.device)
	if t.ShareID == "" || t.FileID == "" {
		if err := a.recoverTaskIDs(ctx, c, t); err != nil {
			return err
		}
		a.saveTasks()
	}
	// 只在仍有断点且画质策略不变时沿用上次取得的版本。手动改策略后重新选择。
	if t.Resolved && !t.hasCheckpoint() {
		a.mu.Lock()
		t.Resolved = false
		a.taskVersion++
		a.mu.Unlock()
	}
	resolve := func(fallback bool) (string, bool, error) {
		if err := ctx.Err(); err != nil {
			return "", false, err
		}
		policy, fallback := t.linkPreference(fallback)
		link, tr, err := c.resolveQuality(ctx, t.ShareID, t.FileID, t.PassToken, t.sourceSize(), policy, fallback)
		if errors.Is(err, errSharePassCode) {
			code := t.sharePassCode()
			if code == "" {
				return "", false, errSharePassCode
			}
			// 每轮只更新一次，提取码无效时不走账号转存。
			token, refreshErr := c.passToken(ctx, t.ShareID, code)
			if refreshErr != nil {
				return "", false, fmt.Errorf("更新分享凭据失败：%w", refreshErr)
			}
			link, tr, err = c.resolveQuality(ctx, t.ShareID, t.FileID, token, t.sourceSize(), policy, fallback)
			if !errors.Is(err, errSharePassCode) && !errors.Is(err, errWrongFile) {
				a.mu.Lock()
				t.PassToken, t.PassCode = token, code
				t.eventLocked("auth", "分享凭据已更新")
				a.mu.Unlock()
				a.saveTasks()
			}
		}
		if errors.Is(err, errSharePassCode) || errors.Is(err, errWrongFile) {
			return "", false, err
		}
		// 仅明确没有免账号直链时使用原有账号兜底，避免网络错误触发网盘转存。
		if errors.Is(err, errNoDirect) && ctx.Err() == nil && cfg.Account != "" && cfg.PasswordEnc != "" {
			if lerr := c.login(ctx, cfg.Account, a.decrypt(cfg.PasswordEnc)); lerr != nil {
				return "", false, fmt.Errorf("%v；账号兜底登录失败: %v", err, lerr)
			}
			link, tr, err = c.restoreLink(ctx, t.ShareID, t.FileID, t.PassToken, policy, fallback)
		}
		return link, tr, err
	}
	link, tr, err := resolve(false)
	if err != nil {
		if t.sharePassCode() == "" && errors.Is(err, errSharePassCode) {
			return fmt.Errorf("旧任务未保存提取码，请重新解析带提取码的链接后重试，已保留下载断点")
		}
		return err
	}
	if err := a.selectVariant(t, tr); err != nil {
		return err
	}
	return a.downloadStream(ctx, t, link, resolve)
}

type linkResolver func() (string, bool, error)

// 服务端可以只返回所请求区间的前一段，已按 Content-Range 完整收齐时继续同一条直链。
var errMoreRanges = errors.New("本段下载完成，继续请求后续区间")

func (a *App) download(ctx context.Context, t *Task, link string, resolvers ...linkResolver) error {
	var resolve linkResolver
	if len(resolvers) > 0 {
		resolve = resolvers[0]
	}
	if resolve == nil {
		return a.downloadStream(ctx, t, link, nil)
	}
	return a.downloadStream(ctx, t, link, func(bool) (string, bool, error) { return resolve() })
}

func (a *App) downloadStream(ctx context.Context, t *Task, link string, resolve func(bool) (string, bool, error)) error {
	client := a.httpClient()
	defer client.CloseIdleConnections()
	denied, fallback := 0, false
	// 只有超过本次下载曾达到的最远位置才重置重试次数。
	// 拒绝 Range 后反复从头下载同一段的情况仍受重试上限保护。
	// 切换版本后分别计算最远位置，较短的转码版也能正常获得重试机会。
	peaks := map[bool]int64{t.Transcoded: t.Done}
	attempt := 0
	var target string
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		// 同一条直链的连续 206 区间共用一次目录预检。重试或换链时重新检查。
		if target == "" {
			var err error
			target, err = a.prepareDownload(t)
			if err != nil {
				return err
			}
		}
		err := a.downloadRange(ctx, client, t, target, link, attempt > 0)
		if err == nil {
			a.setNote(t, "")
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if t.Done > peaks[t.Transcoded] {
			peaks[t.Transcoded], attempt = t.Done, 0
		}
		if errors.Is(err, errMoreRanges) {
			denied = 0
			continue
		}
		target = ""
		var re *rangeError
		var se *stallError
		isRange := errors.As(err, &re)
		isStall := errors.As(err, &se)
		interrupted := errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET)
		if (!isRange && !isStall && !interrupted) || attempt >= 3 || (resolve == nil && !(isRange && re.restart)) {
			a.setNote(t, "")
			if isStall && attempt >= 3 {
				return fmt.Errorf("下载连接反复无数据（已自动换直链重试 3 轮仍无进展，断点保留）：%v", se.cause)
			}
			return err
		}
		if isRange && re.restart {
			// 备份旧断点后从头下（大小不一致/Range 不支持/新直链仍 416）
			if berr := a.backupPart(t); berr != nil {
				return berr
			}
		}
		reason := "直链失效"
		if interrupted {
			reason = "下载连接中断"
		} else if isStall {
			reason = fmt.Sprintf("连接 %s 无数据已断开", stallTimeout)
		} else if isRange {
			reason = fmt.Sprintf("直链失效（HTTP %d）", re.code)
		}
		attempt++
		a.setNote(t, fmt.Sprintf("%s，正在换直链重试（第 %d/3 轮）…", reason, attempt))
		// 退避一下再换链，避免挂起的代理/直链被连环锤；用户暂停/取消立即退出
		select {
		case <-ctx.Done():
			a.setNote(t, "")
			return ctx.Err()
		case <-time.After(retryBackoff * time.Duration(attempt)):
		}
		if resolve == nil {
			continue
		}
		// 连续两次拒绝访问才尝试备用转码直链。仅原画任务始终禁止降级。
		if t.policy() != qualityOriginal && !t.Transcoded && isRange && (re.code == 403 || re.code == 410) {
			denied++
			fallback = denied >= 2
		} else {
			denied = 0
		}
		a.mu.Lock()
		t.traceLocked().Refreshes++
		t.eventLocked("refresh", reason+"，重新获取直链")
		a.mu.Unlock()
		nl, tr, rerr := resolve(fallback)
		if rerr != nil {
			a.setNote(t, "")
			return fmt.Errorf("%s且重新解析失败：%v", reason, rerr)
		}
		link = nl
		if err := a.selectVariant(t, tr); err != nil {
			return err
		}
	}
}

func (a *App) setNote(t *Task, note string) {
	a.mu.Lock()
	t.Note = note
	if note != "" {
		t.Speed = 0
		t.meter = speedMeter{}
	}
	a.mu.Unlock()
}

// stallTimeout：下载连接多久无任何字节进展就断开换直链（测试可调小）。
var stallTimeout = 60 * time.Second

// retryBackoff：换直链轮次间退避基数（测试可调小）。
var retryBackoff = 2 * time.Second

type stallError struct{ cause error }

func (e *stallError) Error() string {
	return fmt.Sprintf("下载连接 %s 无数据（直链或代理挂起），已断开：%v", stallTimeout, e.cause)
}

type rangeError struct {
	code    int
	restart bool
	msg     string
}

func (e *rangeError) Error() string { return e.msg }

func (a *App) backupPart(t *Task) error {
	saveDir, err := a.checkSaveDir(t.SaveDir)
	if err != nil {
		return err
	}
	target, err := safeJoin(saveDir, t.Path)
	if err != nil {
		return err
	}
	part := t.partPath(target)
	bak := fmt.Sprintf("%s.bak-%d", part, time.Now().UnixNano())
	if err := os.Rename(part, bak); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("备份断点失败：%v", err)
	}
	a.mu.Lock()
	t.Done = 0
	t.meter = speedMeter{}
	a.mu.Unlock()
	return nil
}

func (a *App) prepareDownload(t *Task) (string, error) {
	// 旧任务可能存了相对保存目录（vol3/... 少斜杠）：重试时自动规范化+预检，
	// 授权/可写问题给明确原因，不再 mkdir 相对路径 permission denied。
	saveDir, err := a.checkSaveDir(t.SaveDir)
	if err != nil {
		return "", err
	}
	a.mu.Lock()
	t.SaveDir = saveDir
	if t.meter.since.IsZero() {
		t.meter.since = time.Now()
	}
	a.mu.Unlock()
	target, err := safeJoin(saveDir, t.Path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return "", fmt.Errorf("无法创建下载目录 %s：%v（请确认授权为读写且授权后已重启应用）", filepath.Dir(target), err)
	}
	return target, nil
}

func (a *App) downloadRange(ctx context.Context, client *http.Client, t *Task, target, link string, refreshed bool) error {
	part := t.partPath(target)
	var offset int64
	if fi, err := os.Stat(part); err == nil {
		offset = fi.Size()
	}
	// 无进展看门狗：从发请求起计时，响应头/Body 任一阶段 stallTimeout 内
	// 无字节进展就取消本轮连接，由 download() 换直链同断点重试。
	// 用户暂停/取消走父 ctx，与看门狗取消可区分（stalled 标记）。
	reqCtx, reqCancel := context.WithCancel(ctx)
	defer reqCancel()
	var lastProgress atomic.Int64
	lastProgress.Store(time.Now().UnixNano())
	var stalled atomic.Bool
	timeout := stallTimeout
	watchDone := make(chan struct{})
	defer close(watchDone)
	go func() {
		tick := timeout / 4
		if tick > 5*time.Second {
			tick = 5 * time.Second
		}
		if tick < 10*time.Millisecond {
			tick = 10 * time.Millisecond
		}
		tk := time.NewTicker(tick)
		defer tk.Stop()
		for {
			select {
			case <-watchDone:
				return
			case now := <-tk.C:
				if now.Sub(time.Unix(0, lastProgress.Load())) >= timeout {
					stalled.Store(true)
					reqCancel()
					return
				}
			}
		}
	}()
	stallErr := func(cause error) error {
		if stalled.Load() && ctx.Err() == nil {
			return &stallError{cause: cause}
		}
		var ne net.Error
		if errors.As(cause, &ne) && ne.Timeout() && ctx.Err() == nil {
			return &stallError{cause: cause}
		}
		return cause
	}
	req, err := http.NewRequestWithContext(reqCtx, "GET", link, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Referer", "https://mypikpak.com/")
	req.Header.Set("Accept-Encoding", "identity")
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := client.Do(req)
	if err != nil {
		return stallErr(err)
	}
	defer resp.Body.Close()
	lastProgress.Store(time.Now().UnixNano())
	if resp.StatusCode == 416 || resp.StatusCode == 403 || resp.StatusCode == 410 {
		// 403/410 只能说明直链不可用，不能当作丢弃断点的依据。
		expected := t.expectedSize()
		if resp.StatusCode == 416 && offset > 0 && offset == expected {
			if cr := resp.Header.Get("Content-Range"); cr == "" || cr == fmt.Sprintf("bytes */%d", offset) {
				return a.finalizePart(t, target, part, offset, expected)
			}
		}
		restart := resp.StatusCode == 416 && offset > 0 && (refreshed || (expected > 0 && offset > expected))
		return &rangeError{code: resp.StatusCode, restart: restart,
			msg: fmt.Sprintf("下载直链 HTTP %d（已自动重新解析续传仍失败）", resp.StatusCode)}
	}
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return fmt.Errorf("下载直链 HTTP %d（链接可能过期，请重试）", resp.StatusCode)
	}
	total, limit, err := downloadBounds(t, resp, offset)
	if err != nil {
		return err
	}
	if total > 0 && total != t.Size {
		a.mu.Lock()
		t.Size = total
		a.mu.Unlock()
		a.saveTasks()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	flag := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flag |= os.O_APPEND
	} else {
		flag |= os.O_TRUNC
	}
	f, err := os.OpenFile(part, flag, 0644)
	if err != nil {
		return err
	}
	done := offset
	a.mu.Lock()
	t.Done = done
	a.mu.Unlock()
	buf := make([]byte, 256<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			lastProgress.Store(time.Now().UnixNano())
			if limit > 0 && int64(n) > limit-done {
				f.Close()
				return fmt.Errorf("下载数据超过声明范围，已保留断点")
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			done += int64(n)
			a.mu.Lock()
			t.Done, t.Note = done, ""
			t.meter.bytes += int64(n)
			t.sampleLocked(time.Now(), false)
			a.mu.Unlock()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			a.mu.Lock()
			t.Done = done
			t.Speed = 0
			a.mu.Unlock()
			return stallErr(rerr)
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if limit > 0 && done != limit {
		return fmt.Errorf("下载数据不足（已下 %d / 本段应到 %d 字节）: %w", done, limit, io.ErrUnexpectedEOF)
	}
	if resp.StatusCode == http.StatusPartialContent && done < total {
		return errMoreRanges
	}
	return a.finalizePart(t, target, part, done, total)
}

func (a *App) finalizePart(t *Task, target, part string, done, expected int64) error {
	if expected > 0 && done != expected {
		return fmt.Errorf("文件不完整：已下 %d / 预期 %d 字节（可重试续传）: %w", done, expected, io.ErrUnexpectedEOF)
	}
	if done == 0 {
		return fmt.Errorf("下载为空")
	}
	fi, err := os.Stat(part)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() || fi.Size() != done {
		return fmt.Errorf("下载断点已变化，文件大小与进度不符")
	}
	final := target
	for i := 0; ; i++ {
		_, err := os.Lstat(final)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Rename(part, final); err != nil {
				return err
			}
			break
		}
		if err != nil {
			return err
		}
		// 未知来源的同名文件即使大小一样也不能覆盖或当作本次结果。
		ext := filepath.Ext(target)
		tag := t.ID[:min(6, len(t.ID))]
		if i > 0 {
			tag += fmt.Sprintf("-%d", i)
		}
		final = strings.TrimSuffix(target, ext) + " (" + tag + ")" + ext
	}
	a.mu.Lock()
	t.Done, t.Size, t.SavedAs = done, done, ""
	if final != target {
		t.SavedAs = filepath.Join(filepath.Dir(t.Path), filepath.Base(final))
	}
	a.mu.Unlock()
	return nil
}
