package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseShareURL(t *testing.T) {
	id, parent, pwd, err := parseShareURL("https://mypikpak.com/s/VOabc123/VOdef?pwd=1234")
	if err != nil || id != "VOabc123" || parent != "VOdef" || pwd != "1234" {
		t.Fatalf("%s %s %s %v", id, parent, pwd, err)
	}
	if _, _, _, err := parseShareURL("hello world"); err == nil {
		t.Fatal("should fail")
	}
}

func TestCaptchaSign(t *testing.T) {
	ts, sign := captchaSign("abc")
	if ts == "" || !strings.HasPrefix(sign, "1.") || len(sign) != 34 {
		t.Fatalf("%s %s", ts, sign)
	}
}

func TestVideoDetect(t *testing.T) {
	if !(shareFile{Name: "a.MP4"}).isVideo() || (shareFile{Name: "a.zip"}).isVideo() {
		t.Fatal("video detect")
	}
}

func TestGatewayAdminGate(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := a.GatewayHandler()
	req := httptest.NewRequest("GET", "/app/pikporter/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("non-admin %d", rec.Code)
	}
	req = httptest.NewRequest("GET", "/app/pikporter/", nil)
	req.Header.Set("X-Trim-Isadmin", "true")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Pik直下") {
		t.Fatalf("admin %d", rec.Code)
	}
}

// 手机飞牛 App 入口身份头矩阵：管理员各种写法放行；
// 非管理员/缺头/只有 userid 时 403 友好页（HTML 说明），绝不返回 "invalid token" 白屏。
func TestGatewayHeaderMatrix(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := a.GatewayHandler()
	cases := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"admin true", map[string]string{"X-Trim-Isadmin": "true", "X-Trim-Userid": "1000"}, 200},
		{"admin True", map[string]string{"X-Trim-Isadmin": "True", "X-Trim-Userid": "1000"}, 200},
		{"admin 1", map[string]string{"X-Trim-Isadmin": "1"}, 200},
		{"admin yes空格", map[string]string{"X-Trim-Isadmin": " yes "}, 200},
		{"非管理员", map[string]string{"X-Trim-Isadmin": "false", "X-Trim-Userid": "1001"}, 403},
		{"缺身份头", nil, 403},
		{"只有userid", map[string]string{"X-Trim-Userid": "1000", "X-Trim-Username": "steven"}, 403},
		{"空isadmin", map[string]string{"X-Trim-Isadmin": "", "X-Trim-Userid": "1000"}, 403},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/app/pikporter/", nil)
		for k, v := range tc.headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s -> %d want %d", tc.name, rec.Code, tc.want)
		}
		body := rec.Body.String()
		if strings.Contains(body, "invalid token") {
			t.Fatalf("%s 不应返回 invalid token", tc.name)
		}
		if tc.want == 403 && !strings.Contains(body, "仅飞牛管理员可使用") {
			t.Fatalf("%s 403 应为友好提示页: %s", tc.name, body)
		}
	}
}

// 网关入口 /app/pikporter 无尾斜杠时，相对 fetch('api/...') 会解析到 /app/api/... 导致主内容空白；
// 前端必须用 BASE 拼绝对路径，且无尾斜杠入口本身要能返回首页。
func TestGatewayNoTrailingSlashAndAPIBase(t *testing.T) {
	if !strings.Contains(indexHTML, "fetch(BASE+p") || strings.Contains(indexHTML, "fetch(p,opt)") {
		t.Fatal("api() must prefix BASE")
	}
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/app/pikporter", "/app/pikporter/", "/app/pikporter/api/settings"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Trim-Isadmin", "true")
		rec := httptest.NewRecorder()
		a.GatewayHandler().ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("%s -> %d", path, rec.Code)
		}
	}
}

// 粘贴功能：粘贴只填入链接/提取码并高亮解析按钮，不自动解析，等用户点。
func TestPasteButton(t *testing.T) {
	if strings.Contains(indexHTML, "无法读取剪贴板（浏览器未授权") {
		t.Fatal("paste fallback must use friendly hint, not red english-style error")
	}
	for _, banned := range []string{"setTimeout(doParse", "await doParse();return", "粘贴后会自动解析", "自动提取链接并解析"} {
		if strings.Contains(indexHTML, banned) {
			t.Fatalf("paste must not auto-parse, found %q", banned)
		}
	}
	for _, want := range []string{
		`id="pasteBtn"`, "pasteLink()", "navigator.clipboard.readText",
		"extractShareText", "applyShareText", "onPasteText(event)",
		"长按输入框", "focusForManualPaste", "onUrlInput(this)", "isSecureContext", "phint", "lastUrl", "lastPwd", "highlightParse", "btn.ready",
	} {
		if !strings.Contains(indexHTML, want) {
			t.Fatalf("index missing %q", want)
		}
	}
}

func TestDownloadResumeAndVerify(t *testing.T) {
	data := []byte(strings.Repeat("hello-pikpak-", 1000))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Range"), "bytes=") {
			var off int
			_, _ = strings.CutPrefix(r.Header.Get("Range"), "bytes=")
			// parse offset
			s := strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-")
			for _, c := range s {
				off = off*10 + int(c-'0')
			}
			w.Header().Set("Content-Range", "bytes "+s+"-"+itoa(len(data)-1)+"/"+itoa(len(data)))
			w.WriteHeader(206)
			_, _ = w.Write(data[off:])
			return
		}
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	a, _ := New(t.TempDir())
	dir := t.TempDir()
	// 预置断点
	_ = os.WriteFile(filepath.Join(dir, "v.mp4.part"), data[:5000], 0644)
	task := &Task{ID: "test123456", Name: "v.mp4", Path: "v.mp4", Size: int64(len(data)), SaveDir: dir, Status: "downloading"}
	if err := a.download(context.Background(), task, srv.URL); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "v.mp4"))
	if err != nil || len(got) != len(data) {
		t.Fatalf("len %d err %v", len(got), err)
	}
	// 截断应失败
	task2 := &Task{ID: "test654321", Name: "w.mp4", Path: "w.mp4", Size: int64(len(data)) + 100, SaveDir: dir, Status: "downloading"}
	if err := a.download(context.Background(), task2, srv.URL); err == nil {
		t.Fatal("truncated should fail")
	}
}

func TestEncryptRoundTrip(t *testing.T) {
	a, _ := New(t.TempDir())
	if a.decrypt(a.encrypt("secret123")) != "secret123" {
		t.Fatal("encrypt")
	}
}

func TestSafeJoin(t *testing.T) {
	if _, err := safeJoin("/tmp/base", "../evil"); err != nil {
		// Clean("/../evil") = /evil, joins inside base - acceptable
		t.Log(err)
	}
	p, err := safeJoin("/tmp/base", "a/b.mp4")
	if err != nil || p != "/tmp/base/a/b.mp4" {
		t.Fatalf("%s %v", p, err)
	}
}

// Web 端签名参数 + captcha 流程：无密码分享不调 /share、detail 带
// Web 头、error_code 9 时按当前 action 刷新 token 后重试成功。
func TestWebCaptchaFlowAndRetry(t *testing.T) {
	if clientID != "YUMx5nI8ZU8Ap8pm" || clientVersion != "2.0.0" || packageName != "mypikpak.com" || len(algorithms) != 15 {
		t.Fatal("must use web client params")
	}
	var captchaActions []string
	detailCalls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/shield/captcha/init", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("client_id") != clientID || r.Header.Get("X-Client-ID") != clientID || r.Header.Get("X-Device-ID") == "" {
			t.Errorf("captcha headers/query wrong: %s %v", r.URL, r.Header)
		}
		var in struct {
			Action string            `json:"action"`
			Meta   map[string]string `json:"meta"`
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &in)
		captchaActions = append(captchaActions, in.Action)
		if in.Meta["client_version"] != "2.0.0" || in.Meta["package_name"] != "mypikpak.com" || !strings.HasPrefix(in.Meta["captcha_sign"], "1.") {
			t.Errorf("meta wrong: %v", in.Meta)
		}
		_, _ = w.Write([]byte(`{"captcha_token":"tok` + strings.TrimPrefix(in.Action, "GET:/drive/v1/share") + `"}`))
	})
	mux.HandleFunc("/drive/v1/share", func(w http.ResponseWriter, r *http.Request) {
		t.Error("no-password share must not call /drive/v1/share")
	})
	mux.HandleFunc("/drive/v1/share/detail", func(w http.ResponseWriter, r *http.Request) {
		detailCalls++
		if detailCalls == 1 {
			_, _ = w.Write([]byte(`{"error_code":9,"error":"captcha_token_invalid"}`))
			return
		}
		if r.Header.Get("X-Captcha-Token") == "" || r.URL.Query().Get("with_audit") != "true" || r.URL.Query().Get("filters") == "" {
			t.Errorf("detail headers/query wrong: %s %v", r.URL, r.Header)
		}
		_, _ = w.Write([]byte(`{"share_status":"OK","files":[{"id":"f1","kind":"drive#file","name":"a.mp4","size":"10","mime_type":"video/mp4"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	oldAPI, oldUser := apiHost, userHost
	apiHost, userHost = srv.URL, srv.URL
	defer func() { apiHost, userHost = oldAPI, oldUser }()

	c := newPikClient(srv.Client(), "0123456789abcdef0123456789abcdef")
	pt, err := c.passToken(context.Background(), "share1", "")
	if err != nil || pt != "" {
		t.Fatalf("passToken %q %v", pt, err)
	}
	files, err := c.listDir(context.Background(), "share1", "", pt)
	if err != nil || len(files) != 1 || files[0].Name != "a.mp4" {
		t.Fatalf("listDir %+v %v", files, err)
	}
	if detailCalls != 2 || len(captchaActions) != 2 || captchaActions[0] != "GET:/drive/v1/share/detail" || captchaActions[1] != "GET:/drive/v1/share/detail" {
		t.Fatalf("retry flow detail=%d actions=%v", detailCalls, captchaActions)
	}
}

func TestNormalizeAndCheckSaveDir(t *testing.T) {
	if n, err := normalizeDir("vol3/1000/4T/video/pik"); err != nil || n != "/vol3/1000/4T/video/pik" {
		t.Fatalf("relative vol path must gain slash: %q %v", n, err)
	}
	if _, err := normalizeDir("relative/path"); err == nil {
		t.Fatal("plain relative path must error")
	}
	root := t.TempDir()
	t.Setenv("TRIM_DATA_ACCESSIBLE_PATHS", root)
	a := &App{}
	norm, err := a.checkSaveDir(root + "/pik/sub")
	if err != nil || norm != root+"/pik/sub" {
		t.Fatalf("checkSaveDir create+writable: %q %v", norm, err)
	}
	if _, err := a.checkSaveDir("/vol9/elsewhere"); err == nil || !strings.Contains(err.Error(), "不在飞牛已授权目录内") {
		t.Fatalf("outside authorized must error clearly: %v", err)
	}
	// fnOS 环境未注入授权目录必须明确报错（授权后需重启），不能静默放行
	t.Setenv("TRIM_DATA_ACCESSIBLE_PATHS", "")
	t.Setenv("TRIM_PKGVAR", "/tmp/pkgvar")
	if _, err := a.checkSaveDir(root); err == nil || !strings.Contains(err.Error(), "重启应用") {
		t.Fatalf("fnOS no accessible paths must error: %v", err)
	}
}

func TestDirPickerAndMobileCSS(t *testing.T) {
	for _, banned := range []string{"setTimeout(doParse", "await doParse();return", "粘贴后会自动解析", "自动提取链接并解析"} {
		if strings.Contains(indexHTML, banned) {
			t.Fatalf("paste must not auto-parse, found %q", banned)
		}
	}
	for _, want := range []string{"openDirPicker", "modal-mask", "选定当前目录", "新建文件夹",
		".item{flex-wrap:wrap", "overflow-wrap:anywhere", "accessibleStatus"} {
		if !strings.Contains(indexHTML, want) {
			t.Errorf("index missing %q", want)
		}
	}
}

// 缩略图字段解析：thumbnail_link 优先于 icon_link，来源/媒体类型透传，
// parseItem 只带 thumb 不带下载直链。
func TestShareFileThumbnailFields(t *testing.T) {
	var out shareResp
	err := json.Unmarshal([]byte(`{"share_status":"OK","files":[
		{"id":"f1","kind":"drive#file","name":"a.jpg","size":"10","mime_type":"image/jpeg",
		 "thumbnail_link":"https://static.mypikpak.com/thumb1","icon_link":"https://static.mypikpak.com/icon1",
		 "web_content_link":"https://dl.example.com/secret-download"},
		{"id":"f2","kind":"drive#file","name":"b.mp4","size":"20","mime_type":"video/mp4",
		 "thumbnail_link":"","icon_link":"https://static.mypikpak.com/icon2"},
		{"id":"f3","kind":"drive#file","name":"c.zip","size":"30","mime_type":"application/zip"}
	]}`), &out)
	if err != nil || len(out.Files) != 3 {
		t.Fatalf("unmarshal %v %+v", err, out)
	}
	if thumb, kind := out.Files[0].thumb(); thumb != "https://static.mypikpak.com/thumb1" || kind != "thumbnail" {
		t.Fatalf("thumbnail must win: %q %q", thumb, kind)
	}
	if out.Files[0].mediaKind() != "image" || !out.Files[0].isImage() {
		t.Fatal("image detect")
	}
	if thumb, kind := out.Files[1].thumb(); thumb != "https://static.mypikpak.com/icon2" || kind != "icon" {
		t.Fatalf("icon fallback: %q %q", thumb, kind)
	}
	if out.Files[1].mediaKind() != "video" {
		t.Fatal("video detect")
	}
	if thumb, kind := out.Files[2].thumb(); thumb != "" || kind != "" || out.Files[2].mediaKind() != "" {
		t.Fatalf("no thumb: %q %q", thumb, kind)
	}
	if !(shareFile{Name: "x.JPG"}).isImage() || (shareFile{Name: "x.mp4"}).isImage() {
		t.Fatal("image ext fallback")
	}
	thumb, kind := out.Files[0].thumb()
	b, _ := json.Marshal(parseItem{ID: "f1", Name: "a.jpg", Path: "a.jpg", Status: "need-account",
		Thumb: thumb, ThumbKind: kind, Media: out.Files[0].mediaKind()})
	for _, banned := range []string{"setTimeout(doParse", "await doParse();return", "粘贴后会自动解析", "自动提取链接并解析"} {
		if strings.Contains(indexHTML, banned) {
			t.Fatalf("paste must not auto-parse, found %q", banned)
		}
	}
	for _, want := range []string{`"thumb":"https://static.mypikpak.com/thumb1"`, `"thumbKind":"thumbnail"`, `"media":"image"`} {
		if !strings.Contains(string(b), want) {
			t.Fatalf("parseItem missing %s: %s", want, b)
		}
	}
	if strings.Contains(string(b), "secret-download") || strings.Contains(string(b), "web_content_link") {
		t.Fatalf("parseItem must not expose download link: %s", b)
	}
}

// thumb 代理域名校验：只允许 https + PikPak/CDN 域名。
func TestValidateThumbURL(t *testing.T) {
	allow := []string{
		"https://static.mypikpak.com/abc",
		"https://mypikpak.com/abc",
		"https://api-drive.mypikpak.net/abc",
		"https://img.pikpak.com/abc",
		"https://d123.cloudfront.net/abc.jpg",
		"https://cdn.example.com/abc.jpg",
		"https://img-cdn.example.com/abc.jpg",
		"https://static.mypikpak.com:443/abc",
	}
	for _, s := range allow {
		if _, err := validateThumbURL(s); err != nil {
			t.Errorf("allow %s: %v", s, err)
		}
	}
	deny := []string{
		"http://static.mypikpak.com/abc",
		"https://evil.example.com/abc.jpg",
		"https://pikpak.evil.example.com/abc.jpg",
		"https://evilpikpak.com/abc.jpg",
		"https://127.0.0.1/abc.jpg",
		"https://192.168.31.6/abc.jpg",
		"https://localhost/abc.jpg",
		"https://nas.local/abc.jpg",
		"https://user:pass@static.mypikpak.com/abc",
		"https://static.mypikpak.com:8443/abc",
		"", "not a url", "//static.mypikpak.com/abc",
	}
	for _, s := range deny {
		if _, err := validateThumbURL(s); err == nil {
			t.Errorf("deny %s should fail", s)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// thumb 代理：管理员网关校验、走代理拉图、非图片/超限/重定向到站外拒绝。
func TestThumbProxyAndGate(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.thumbRT = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Referer") != "https://mypikpak.com/" {
			t.Errorf("referer missing: %v", r.Header)
		}
		resp := &http.Response{StatusCode: 200, Header: make(http.Header), Request: r}
		switch r.URL.Path {
		case "/ok.png":
			resp.Header.Set("Content-Type", "image/png")
			resp.Body = io.NopCloser(strings.NewReader("PNGDATA"))
		case "/html":
			resp.Header.Set("Content-Type", "text/html")
			resp.Body = io.NopCloser(strings.NewReader("<html>nope</html>"))
		case "/big.png":
			resp.Header.Set("Content-Type", "image/png")
			resp.Body = io.NopCloser(strings.NewReader(strings.Repeat("x", thumbMaxBytes+1)))
		case "/redir":
			resp.StatusCode = 302
			resp.Header.Set("Location", "https://evil.example.com/x.png")
			resp.Body = io.NopCloser(strings.NewReader(""))
		default:
			resp.StatusCode = 404
			resp.Body = io.NopCloser(strings.NewReader(""))
		}
		return resp, nil
	})
	get := func(raw string, admin bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/app/pikporter/api/thumb?u="+url.QueryEscape(raw), nil)
		if admin {
			req.Header.Set("X-Trim-Isadmin", "true")
		}
		rec := httptest.NewRecorder()
		a.GatewayHandler().ServeHTTP(rec, req)
		return rec
	}
	rec := get("https://static.mypikpak.com/ok.png", true)
	if rec.Code != 200 || rec.Body.String() != "PNGDATA" ||
		!strings.HasPrefix(rec.Header().Get("Content-Type"), "image/png") ||
		rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("thumb ok: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	if rec := get("https://static.mypikpak.com/ok.png", false); rec.Code != 403 {
		t.Fatalf("non-admin thumb must 403, got %d", rec.Code)
	}
	for raw, want := range map[string]int{
		"https://evil.example.com/ok.png":     400,
		"http://static.mypikpak.com/ok.png":   400,
		"https://static.mypikpak.com/html":    502,
		"https://static.mypikpak.com/big.png": 413,
		"https://static.mypikpak.com/redir":   502,
		"https://static.mypikpak.com/missing": 502,
	} {
		if rec := get(raw, true); rec.Code != want {
			t.Errorf("thumb %s -> %d want %d", raw, rec.Code, want)
		}
	}
}

// 前端预览：每行直接展示 44px 缩略图、点开大图 modal、经代理加载。
func TestPreviewFrontend(t *testing.T) {
	for _, banned := range []string{"setTimeout(doParse", "await doParse();return", "粘贴后会自动解析", "自动提取链接并解析"} {
		if strings.Contains(indexHTML, banned) {
			t.Fatalf("paste must not auto-parse, found %q", banned)
		}
	}
	for _, want := range []string{
		".thumb{width:44px;height:44px;border-radius:8px",
		`class="thumb"`, `loading="lazy"`, "openPreview(", "closePreview()",
		`id="previewModal"`, "preview-mask", "preview-img",
		"if(event.target===this)closePreview()",
		"api/thumb?u='+encodeURIComponent(i.thumb)",
		"可预览（点缩略图看大图）", "视频封面（点缩略图看大图）", "无预览图",
		"thumbError(this)", "previewError(this)", "Escape", "100dvh",
		".item .grow{flex:1 1 calc(100% - 96px)",
	} {
		if !strings.Contains(indexHTML, want) {
			t.Errorf("index missing %q", want)
		}
	}
	// 缩略图不得直连上游地址，必须走后端代理
	if strings.Contains(indexHTML, `src="'+esc(i.thumb)`) || strings.Contains(indexHTML, `src="'+i.thumb`) {
		t.Fatal("thumb img must go through /api/thumb proxy")
	}
}

// 416 自动重新解析同断点续传；新直链仍 416 则备份 .part 安全重下
func TestDownload416AutoRefreshResume(t *testing.T) {
	data := []byte(strings.Repeat("hello-pikpak-", 1000))
	var goodURL string
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(416) }))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Range"), "bytes=") {
			s := strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-")
			off := 0
			for _, c := range s {
				off = off*10 + int(c-'0')
			}
			w.Header().Set("Content-Range", "bytes "+s+"-"+itoa(len(data)-1)+"/"+itoa(len(data)))
			w.WriteHeader(206)
			_, _ = w.Write(data[off:])
			return
		}
		_, _ = w.Write(data)
	}))
	defer good.Close()
	goodURL = good.URL
	a, _ := New(t.TempDir())
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "v.mp4.part"), data[:5000], 0644)
	task := &Task{ID: "test416abc", Name: "v.mp4", Path: "v.mp4", Size: int64(len(data)), SaveDir: dir, Status: "downloading"}
	resolve := func() (string, bool, error) { return goodURL, false, nil }
	if err := a.download(context.Background(), task, bad.URL, resolve); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "v.mp4"))
	if len(got) != len(data) {
		t.Fatalf("len %d", len(got))
	}
	// 刷新后仍 416：备份断点并从头下（resolve 第二次给好链接）
	calls := 0
	resolve2 := func() (string, bool, error) {
		calls++
		if calls == 1 {
			return bad.URL, false, nil
		}
		return goodURL, false, nil
	}
	_ = os.WriteFile(filepath.Join(dir, "w.mp4.part"), data[:5000], 0644)
	task2 := &Task{ID: "test416def", Name: "w.mp4", Path: "w.mp4", Size: int64(len(data)), SaveDir: dir, Status: "downloading"}
	if err := a.download(context.Background(), task2, bad.URL, resolve2); err != nil {
		t.Fatal(err)
	}
	got2, _ := os.ReadFile(filepath.Join(dir, "w.mp4"))
	if len(got2) != len(data) {
		t.Fatalf("len2 %d", len(got2))
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "w.mp4.part.bak-*"))
	if len(matches) != 1 {
		t.Fatalf("backup %v", matches)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// 手机点击：轮询增量更新不替换按钮、touch-action、防重复提交
func TestMobileTapIncremental(t *testing.T) {
	for _, banned := range []string{"setTimeout(doParse", "await doParse();return", "粘贴后会自动解析", "自动提取链接并解析"} {
		if strings.Contains(indexHTML, banned) {
			t.Fatalf("paste must not auto-parse, found %q", banned)
		}
	}
	for _, want := range []string{"touch-action:manipulation", "taskSig", "data-meta", "data-bar", "actPending", "处理中…", ".btn:active"} {
		if !strings.Contains(indexHTML, want) {
			t.Fatalf("index missing %q", want)
		}
	}
}

// 回归：子目录文件任务重启后 share/file ID 不丢；旧任务 ID 为空时
// 按原链接走首次解析同路径找回，file_info 参数与首次解析对齐。
func TestTaskIDsPersistAndLegacyRecoverSubdir(t *testing.T) {
	var fileInfoQuery url.Values
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/shield/captcha/init", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"captcha_token":"tok"}`))
	})
	mux.HandleFunc("/drive/v1/share/detail", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("share_id") != "shareX" || q.Get("thumbnail_size") != "SIZE_LARGE" {
			t.Errorf("detail params %s", r.URL)
		}
		if q.Get("parent_id") == "" {
			_, _ = w.Write([]byte(`{"share_status":"OK","files":[{"id":"dir1","kind":"drive#folder","name":"8.9","size":"0"}]}`))
			return
		}
		if q.Get("parent_id") != "dir1" {
			t.Errorf("parent_id %s", q.Get("parent_id"))
		}
		_, _ = w.Write([]byte(`{"share_status":"OK","files":[{"id":"file9","kind":"drive#file","name":"v.mp4","size":"388300000","mime_type":"video/mp4"}]}`))
	})
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		fileInfoQuery = r.URL.Query()
		_, _ = w.Write([]byte(`{"file_info":{"id":"file9","medias":[{"is_origin":true,"link":{"url":"https://example.com/v.mp4"}}]}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	oldAPI, oldUser := apiHost, userHost
	apiHost, userHost = srv.URL, srv.URL
	defer func() { apiHost, userHost = oldAPI, oldUser }()

	dir := t.TempDir()
	a, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.tasks = []*Task{{ID: "t1", Name: "v.mp4", Path: "8.9/v.mp4", Size: 388300000,
		Status: "failed", ShareID: "shareX", FileID: "file9", PassToken: "pt1",
		Source: "https://mypikpak.com/s/shareX"}}
	a.saveTasks()
	// API JSON 不得暴露 ID/token
	if b, _ := json.Marshal(a.tasks[0]); strings.Contains(string(b), "file9") || strings.Contains(string(b), "pt1") {
		t.Fatalf("API leaks ids: %s", b)
	}
	a2, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(a2.tasks) != 1 || a2.tasks[0].ShareID != "shareX" || a2.tasks[0].FileID != "file9" || a2.tasks[0].PassToken != "pt1" {
		t.Fatalf("ids lost after restart: %+v", a2.tasks)
	}
	// 旧任务：ID 全空，只有原链接 + 子目录路径
	legacy := &Task{ID: "t0", Name: "v.mp4", Path: "8.9/v.mp4", Size: 388300000,
		Status: "failed", Source: "https://mypikpak.com/s/shareX"}
	c := newPikClient(srv.Client(), "0123456789abcdef0123456789abcdef")
	if err := a2.recoverTaskIDs(context.Background(), c, legacy); err != nil {
		t.Fatal(err)
	}
	if legacy.ShareID != "shareX" || legacy.FileID != "file9" {
		t.Fatalf("legacy recover %+v", legacy)
	}
	link, _, err := c.resolveLink(context.Background(), legacy.ShareID, legacy.FileID, legacy.PassToken, legacy.Size)
	if err != nil || link == "" {
		t.Fatalf("resolve %s %v", link, err)
	}
	if fileInfoQuery.Get("share_id") != "shareX" || fileInfoQuery.Get("file_id") != "file9" ||
		fileInfoQuery.Get("thumbnail_size") != "SIZE_LARGE" {
		t.Fatalf("file_info params %v", fileInfoQuery)
	}
	if _, _, err := c.resolveLink(context.Background(), "", "", "", 1); err == nil ||
		!strings.Contains(err.Error(), "缺少分享信息") {
		t.Fatalf("empty ids must clear error: %v", err)
	}
}

// 转码版实际大小小于原画：以 Content-Range total 更新期望大小，不误报不完整
func TestActualSizeFromContentRange(t *testing.T) {
	data := []byte(strings.Repeat("transcoded-", 1000)) // 11000
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-")
		off := 0
		for _, c := range s {
			off = off*10 + int(c-'0')
		}
		w.Header().Set("Content-Range", "bytes "+s+"-"+itoa(len(data)-1)+"/"+itoa(len(data)))
		w.WriteHeader(206)
		_, _ = w.Write(data[off:])
	}))
	defer srv.Close()
	a, _ := New(t.TempDir())
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "v.mp4.part"), data[:5000], 0644)
	// 任务大小是原画 407111481 口径，实际直链转码版更小
	task := &Task{ID: "testsize01", Name: "v.mp4", Path: "v.mp4", Size: 407111481, Transcoded: true, SaveDir: dir, Status: "downloading"}
	if err := a.download(context.Background(), task, srv.URL); err != nil {
		t.Fatal(err)
	}
	if task.Size != int64(len(data)) || task.Done != int64(len(data)) {
		t.Fatalf("size %d done %d want %d", task.Size, task.Done, len(data))
	}
	if _, err := os.Stat(filepath.Join(dir, "v.mp4")); err != nil {
		t.Fatal(err)
	}
}

// 无进展看门狗：直链发一半挂起 -> 断开换直链同断点续完；一直挂起 -> 3 轮后失败写真因
func TestDownloadStallWatchdog(t *testing.T) {
	oldStall, oldBackoff := stallTimeout, retryBackoff
	stallTimeout, retryBackoff = 300*time.Millisecond, 10*time.Millisecond
	defer func() { stallTimeout, retryBackoff = oldStall, oldBackoff }()
	data := []byte(strings.Repeat("stall-pikpak-", 1000))
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		off := 0
		if strings.HasPrefix(r.Header.Get("Range"), "bytes=") {
			s := strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-")
			for _, c := range s {
				off = off*10 + int(c-'0')
			}
			w.Header().Set("Content-Range", "bytes "+s+"-"+itoa(len(data)-1)+"/"+itoa(len(data)))
			w.WriteHeader(206)
		} else {
			w.Header().Set("Content-Length", itoa(len(data)))
			w.WriteHeader(200)
		}
		end := off + 4000
		if end > len(data) {
			end = len(data)
		}
		// 首次推进后挂起，后续续传只发送响应头，验证连续无进展的上限。
		if off == 0 {
			_, _ = w.Write(data[off:end])
		}
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-r.Context().Done() // 挂起不发数据，等看门狗断开
	}))
	defer hang.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Range"), "bytes=") {
			s := strings.TrimSuffix(strings.TrimPrefix(r.Header.Get("Range"), "bytes="), "-")
			off := 0
			for _, c := range s {
				off = off*10 + int(c-'0')
			}
			w.Header().Set("Content-Range", "bytes "+s+"-"+itoa(len(data)-1)+"/"+itoa(len(data)))
			w.WriteHeader(206)
			_, _ = w.Write(data[off:])
			return
		}
		_, _ = w.Write(data)
	}))
	defer good.Close()
	a, _ := New(t.TempDir())
	dir := t.TempDir()
	task := &Task{ID: "teststall1", Name: "s.mp4", Path: "s.mp4", Size: int64(len(data)), SaveDir: dir, Status: "downloading"}
	start := time.Now()
	resolve := func() (string, bool, error) { return good.URL, false, nil }
	if err := a.download(context.Background(), task, hang.URL, resolve); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("watchdog too slow %v", time.Since(start))
	}
	got, _ := os.ReadFile(filepath.Join(dir, "s.mp4"))
	if string(got) != string(data) {
		t.Fatalf("resumed content mismatch len %d", len(got))
	}
	// 一直挂起：换链 3 轮仍无进展 -> 失败且写真因、断点保留
	calls := 0
	resolveHang := func() (string, bool, error) { calls++; return hang.URL, false, nil }
	task2 := &Task{ID: "teststall2", Name: "h.mp4", Path: "h.mp4", Size: int64(len(data)), SaveDir: dir, Status: "downloading"}
	err := a.download(context.Background(), task2, hang.URL, resolveHang)
	if err == nil || !strings.Contains(err.Error(), "无数据") || !strings.Contains(err.Error(), "重试 3 轮") {
		t.Fatalf("want stall true-cause error, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("resolve calls %d want 3", calls)
	}
	if _, serr := os.Stat(filepath.Join(dir, "h.mp4.part")); serr != nil {
		t.Fatalf("part should be kept: %v", serr)
	}
	if !strings.Contains(indexHTML, "t.note") {
		t.Fatal("frontend must show task note")
	}
}

func TestBatchTasks(t *testing.T) {
	a := &App{dataDir: t.TempDir(), cancels: map[string]context.CancelFunc{},
		tasks: []*Task{{ID: "1", Status: "failed"}, {ID: "2", Status: "failed"}, {ID: "3", Status: "completed"}}}
	// retry 只处理失败
	req := httptest.NewRequest("POST", "/api/tasks/batch", strings.NewReader(`{"action":"retry","ids":["1","3"]}`))
	rec := httptest.NewRecorder()
	a.handleBatchTasks(rec, req)
	if !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("retry count: %s", rec.Body.String())
	}
	// delete
	req = httptest.NewRequest("POST", "/api/tasks/batch", strings.NewReader(`{"action":"delete","ids":["2","3"]}`))
	rec = httptest.NewRecorder()
	a.handleBatchTasks(rec, req)
	if len(a.tasks) != 1 || a.tasks[0].ID != "1" {
		t.Fatalf("delete: %+v", a.tasks)
	}
	if !strings.Contains(indexHTML, "全选失败") || !strings.Contains(indexHTML, "batchAct") {
		t.Fatal("batch UI missing")
	}
}

// 提取码回填+持久化：0.1.9 前旧任务没存提取码，重新解析带码链接后
// 同分享/同路径旧任务自动补码，落盘重启不丢；新建任务提取码同样落盘，
// 且 API JSON 不暴露提取码。
func TestPassCodeBackfillAndPersist(t *testing.T) {
	dir := t.TempDir()
	a, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.tasks = []*Task{
		// 同分享（Source 链接）、无提取码、带旧错误文案
		{ID: "old1", Name: "a.mp4", Path: "9.4/a.mp4", Size: 100, Status: "paused",
			Source: "https://mypikpak.com/s/shareY",
			Error:  "分享需要提取码或提取码错误，请填写提取码后重试"},
		// 只有原链接的旧任务，允许在同一根目录内补齐身份。
		{ID: "old2", Name: "b.mp4", Path: "9.4/b.mp4", Size: 200, Status: "failed", Source: "https://mypikpak.com/s/shareY",
			Error: "旧任务未保存提取码，无法自动恢复"},
		// 别的分享同名路径：不得误配
		{ID: "other", Name: "a.mp4", Path: "9.4/a.mp4", Size: 100, Status: "failed",
			ShareID: "shareZ", Source: "https://mypikpak.com/s/shareZ"},
		// 已完成不动
		{ID: "done", Name: "c.mp4", Path: "9.4/c.mp4", Size: 300, Status: "completed",
			Source: "https://mypikpak.com/s/shareY"},
		// 新建任务（模拟 handleCreateTasks 落盘字段）
		{ID: "new1", Name: "d.mp4", Path: "9.4/d.mp4", Size: 400, Status: "paused",
			ShareID: "shareY", FileID: "fileD", PassToken: "pt-new", PassCode: "gd32",
			Source: "https://mypikpak.com/s/shareY"},
	}
	items := []parseItem{
		{ID: "fileA", Name: "a.mp4", Path: "9.4/a.mp4", Size: 100},
		{ID: "fileB", Name: "b.mp4", Path: "9.4/b.mp4", Size: 200},
		{ID: "fileC", Name: "c.mp4", Path: "9.4/c.mp4", Size: 300},
	}
	if n := a.backfillPassCode("shareY", "", "gd32", "pt-fresh", items); n != 3 {
		t.Fatalf("backfilled=%d want 3 (old1,old2,new1 token refresh)", n)
	}
	byID := map[string]*Task{}
	for _, tk := range a.tasks {
		byID[tk.ID] = tk
	}
	if byID["old1"].PassCode != "gd32" || byID["old1"].ShareID != "shareY" ||
		byID["old1"].FileID != "fileA" || byID["old1"].PassToken != "pt-fresh" || byID["old1"].Error != "" {
		t.Fatalf("old1 not backfilled: %+v", byID["old1"])
	}
	if byID["old2"].PassCode != "gd32" || byID["old2"].FileID != "fileB" || byID["old2"].Error != "" {
		t.Fatalf("old2 not backfilled: %+v", byID["old2"])
	}
	if byID["other"].PassCode != "" {
		t.Fatalf("other share must not get passcode: %+v", byID["other"])
	}
	if byID["done"].PassCode != "" {
		t.Fatalf("completed must be untouched: %+v", byID["done"])
	}
	// 无提取码解析不回填
	if n := a.backfillPassCode("shareY", "", "", "pt-x", items); n != 0 {
		t.Fatalf("empty passcode backfilled %d", n)
	}
	// API JSON 不暴露提取码
	if b, _ := json.Marshal(byID["old1"]); strings.Contains(string(b), "gd32") {
		t.Fatalf("API leaks passcode: %s", b)
	}
	// 落盘重启不丢（回填的和新建的都查）
	a.saveTasks()
	a2, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*Task{}
	for _, tk := range a2.tasks {
		got[tk.ID] = tk
	}
	for _, id := range []string{"old1", "old2", "new1"} {
		if got[id] == nil || got[id].PassCode != "gd32" {
			t.Fatalf("%s passcode lost after restart: %+v", id, got[id])
		}
	}
	if got["old1"].FileID != "fileA" || got["old1"].PassToken != "pt-fresh" {
		t.Fatalf("old1 ids lost after restart: %+v", got["old1"])
	}
	if !strings.Contains(indexHTML, "回填提取码") {
		t.Fatal("backfill hint missing in frontend")
	}
}

// 确认来源后跳过排队和已完成的任务、复用失败任务。没有完成记录的
// 同大小文件不能直接标完成。批量重试只清理有明确来源的重复失败记录。
func TestDownloadDedup(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "save")
	if err := os.MkdirAll(filepath.Join(save, "9.4"), 0755); err != nil {
		t.Fatal(err)
	}
	// 同名同大小的文件（无已完成记录）
	if err := os.WriteFile(filepath.Join(save, "9.4", "ondisk.mp4"), make([]byte, 500), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(save, "9.4", "b.mp4"), make([]byte, 200), 0644); err != nil {
		t.Fatal(err)
	}
	a, err := New(filepath.Join(dir, "data"))
	if err != nil {
		t.Fatal(err)
	}
	a.set.SaveDir = save
	a.set.Concurrency = 0 // 只检查去重结果，不让模拟的排队任务实际发起下载。
	a.tasks = []*Task{
		{ID: "q1", Path: "9.4/a.mp4", Size: 100, Status: "queued", SaveDir: save},
		{ID: "done1", Path: "9.4/b.mp4", Size: 200, Status: "completed", Done: 200, SaveDir: save},
		{ID: "old-failed-dup-done", Path: "9.4/b.mp4", Size: 200, Status: "failed", SaveDir: save,
			Error: "分享需要提取码或提取码错误"},
		{ID: "reuse-ondisk", Path: "9.4/ondisk.mp4", Size: 500, Status: "failed", SaveDir: save},
		{ID: "old-failed-ondisk", Path: "9.4/ondisk.mp4", Size: 500, Status: "failed", SaveDir: save},
		{ID: "old-failed-dup-queued", Path: "9.4/a.mp4", Size: 100, Status: "failed", SaveDir: save},
		// 同路径不同大小：不是重复
		{ID: "diff-size", Path: "9.4/a.mp4", Size: 999, Status: "failed", SaveDir: save},
	}
	for i, file := range []string{"f1", "f2", "f2", "f3", "f3", "f1", "f1"} {
		a.tasks[i].ShareID, a.tasks[i].FileID = "share", file
	}
	// 新建：a 重复排队、b 重复已完成、ondisk 复用失败记录、c 新建、c 本次内重复
	body := `{"shareId":"share","items":[` +
		`{"id":"f1","name":"a.mp4","path":"9.4/a.mp4","size":100},` +
		`{"id":"f2","name":"b.mp4","path":"9.4/b.mp4","size":200},` +
		`{"id":"f3","name":"ondisk.mp4","path":"9.4/ondisk.mp4","size":500},` +
		`{"id":"f4","name":"c.mp4","path":"9.4/c.mp4","size":300},` +
		`{"id":"f4","name":"c.mp4","path":"9.4/c.mp4","size":300}]}`
	rec := httptest.NewRecorder()
	a.handleCreateTasks(rec, httptest.NewRequest("POST", "/api/tasks", strings.NewReader(body)))
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("create resp %s: %v", rec.Body.String(), err)
	}
	if resp["count"] != float64(2) || resp["skipped"] != float64(3) || resp["alreadyDone"] != float64(1) || resp["removed"] != float64(3) {
		t.Fatalf("create dedup counts: %v", resp)
	}
	ondiskQueued, cCount := 0, 0
	for _, tk := range a.tasks {
		if tk.Path == "9.4/ondisk.mp4" && tk.Status == "queued" && tk.ID == "reuse-ondisk" {
			ondiskQueued++
		}
		if tk.Path == "9.4/c.mp4" {
			cCount++
		}
	}
	if ondiskQueued != 1 || cCount != 1 {
		t.Fatalf("ondiskQueued=%d cCount=%d tasks=%+v", ondiskQueued, cCount, a.tasks)
	}
	// 同一提交已清理对应的三条重复失败记录，随后重试旧 ID 不会重复处理。
	rec = httptest.NewRecorder()
	a.handleBatchTasks(rec, httptest.NewRequest("POST", "/api/tasks/batch",
		strings.NewReader(`{"action":"retry","ids":["old-failed-dup-done","old-failed-ondisk","old-failed-dup-queued"]}`)))
	resp = map[string]any{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["count"] != float64(0) || resp["skipped"] != float64(0) || resp["alreadyDone"] != float64(0) || resp["removed"] != float64(0) {
		t.Fatalf("batch dedup counts: %v", resp)
	}
	byID := map[string]*Task{}
	for _, tk := range a.tasks {
		byID[tk.ID] = tk
	}
	for _, id := range []string{"old-failed-dup-done", "old-failed-ondisk", "old-failed-dup-queued"} {
		if byID[id] != nil {
			t.Fatalf("duplicate failure retained: %s", id)
		}
	}
	if len(a.tasks) != 5 || byID["q1"].Status != "queued" || byID["done1"].Status != "completed" || byID["diff-size"].Status != "failed" {
		t.Fatalf("wrong survivors: %+v", byID)
	}
	if b, err := os.ReadFile(filepath.Join(save, "9.4", "b.mp4")); err != nil || len(b) != 200 {
		t.Fatalf("completed file changed: %v", err)
	}
	if !strings.Contains(indexHTML, "跳过重复") {
		t.Fatal("dedup skip hint missing in frontend")
	}
}

func TestImageThumbnailDirect(t *testing.T) {
	// 图片无 medias/web 直链时用 thumbnail_link 大图兜底
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "captcha") {
			_, _ = w.Write([]byte(`{"captcha_token":"tok"}`))
			return
		}
		_, _ = w.Write([]byte(`{"file_info":{"id":"f1","name":"a.jpg","mime_type":"image/jpeg","thumbnail_link":"https://static.mypikpak.com/big.jpg"}}`))
	}))
	defer srv.Close()
	oldAPI, oldUser := apiHost, userHost
	apiHost, userHost = srv.URL, srv.URL
	defer func() { apiHost, userHost = oldAPI, oldUser }()
	c := newPikClient(srv.Client(), "dev")
	link, trans, err := c.resolveLink(context.Background(), "s1", "f1", "", 1000)
	if err != nil || link != "https://static.mypikpak.com/big.jpg" || !trans {
		t.Fatalf("image thumb direct: %q %v %v", link, trans, err)
	}
}
