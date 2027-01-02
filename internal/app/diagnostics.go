package app

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type logEvent struct {
	At      int64  `json:"at"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Done    int64  `json:"done"`
}

type speedPoint struct {
	At    int64 `json:"at"`
	Speed int64 `json:"speed"`
}

type taskTrace struct {
	Starts    int          `json:"starts"`
	Refreshes int          `json:"refreshes"`
	Peak      int64        `json:"peak"`
	Events    []logEvent   `json:"events,omitempty"`
	Samples   []speedPoint `json:"samples,omitempty"`
}

// 队列与保存快照不能共享仍会被下载线程追加的切片。
func (trace *taskTrace) clone() *taskTrace {
	if trace == nil {
		return nil
	}
	c := *trace
	c.Events = slices.Clone(trace.Events)
	c.Samples = slices.Clone(trace.Samples)
	return &c
}

func (t *Task) traceLocked() *taskTrace {
	if t.trace == nil {
		t.trace = &taskTrace{}
	}
	return t.trace
}

// 只接受应用生成的固定说明和数字。外部错误、文件名、路径及 URL 不写入诊断记录。
func (t *Task) eventLocked(kind, message string) {
	trace := t.traceLocked()
	if len(trace.Events) >= 32 {
		trace.Events = trace.Events[len(trace.Events)-31:]
	}
	trace.Events = append(trace.Events, logEvent{time.Now().Unix(), kind, message, t.Done})
}

func (t *Task) startLocked() {
	t.traceLocked().Starts++
	t.eventLocked("start", "开始获取下载链接")
}

type speedMeter struct {
	since time.Time
	bytes int64
}

// 以任务为单位跨短 206 区间采样，避免每次请求都重新计时。
func (t *Task) sampleLocked(now time.Time, finish bool) {
	elapsed := now.Sub(t.meter.since)
	if t.meter.since.IsZero() || elapsed <= 0 || (!finish && elapsed < time.Second) || t.meter.bytes == 0 {
		return
	}
	t.Speed = int64(float64(t.meter.bytes) / elapsed.Seconds())
	t.meter = speedMeter{since: now}
	trace := t.traceLocked()
	trace.Peak = max(trace.Peak, t.Speed)
	n := len(trace.Samples)
	if n > 0 && now.Unix()-trace.Samples[n-1].At < 5 {
		if finish && now.Unix() != trace.Samples[n-1].At {
			trace.Samples[n-1] = speedPoint{now.Unix(), t.Speed}
		}
		return
	}
	if n >= 36 {
		trace.Samples = trace.Samples[n-35:]
	}
	trace.Samples = append(trace.Samples, speedPoint{now.Unix(), t.Speed})
}

var (
	httpFailure  = regexp.MustCompile(`(?i)\bHTTP\s+([1-5][0-9]{2})\b`)
	privateURL   = regexp.MustCompile(`(?i)(https?|socks5h?)://[^\s"<>]+`)
	privateValue = regexp.MustCompile(`(?i)(pass[_-]?code(?:_token)?|pwd|password|authorization|captcha_token|access_token|token|signature)\s*[:=]\s*[^&\s]+`)
)

func safeError(message string) string {
	message = privateURL.ReplaceAllString(message, "[链接已隐藏]")
	return privateValue.ReplaceAllString(message, "$1=[已隐藏]")
}

// 服务端可能把已签名的 URL 和凭据直接放在错误中。诊断和导出只使用下列分类。
func failureReason(message string) string {
	if message == "" {
		return ""
	}
	s := strings.ToLower(message)
	switch {
	case strings.Contains(s, "提取码"), strings.Contains(s, "凭据"):
		return "分享凭据失效，请重新解析带提取码的链接"
	case strings.Contains(s, "原画直链"):
		return "仅原画模式下没有可用的原画直链"
	case strings.Contains(s, "no space left"), strings.Contains(s, "disk quota"), strings.Contains(s, "空间不足"):
		return "下载目录空间或配额不足"
	case strings.Contains(s, "permission denied"), strings.Contains(s, "不可写"), strings.Contains(s, "只读"), strings.Contains(s, "授权目录"):
		return "下载目录不可写或未授权"
	case strings.Contains(s, "断点已变化"), strings.Contains(s, "大小不一致"), strings.Contains(s, "范围不一致"):
		return "文件大小、断点或续传范围不一致"
	case strings.Contains(s, "文件与任务不一致"), strings.Contains(s, "未找到该文件"):
		return "源文件已变化或无法定位"
	case strings.Contains(s, "无数据"), strings.Contains(s, "timeout"), strings.Contains(s, "deadline"):
		return "连接超时或长时间无数据"
	case strings.Contains(s, "reset by peer"), strings.Contains(s, "unexpected eof"), strings.Contains(s, "连接中断"):
		return "传输中断，已保留断点"
	case strings.Contains(s, "no such host"), strings.Contains(s, "connection refused"), strings.Contains(s, "proxyconnect"):
		return "网络或代理连接失败"
	case strings.Contains(s, "转存失败"), strings.Contains(s, "转存任务失败"), strings.Contains(s, "登录失败"):
		return "账号登录或转存失败"
	case strings.Contains(s, "无免账号直链"):
		return "无可用直链，需要账号转存"
	case strings.Contains(s, "分享信息"), strings.Contains(s, "原链接"):
		return "缺少有效的原分享信息"
	case strings.Contains(s, "分享状态异常"), strings.Contains(s, "屏蔽"):
		return "分享状态异常或访问受限"
	}
	if m := httpFailure.FindStringSubmatch(message); m != nil {
		switch m[1] {
		case "403", "410":
			return "HTTP " + m[1] + "，直链已失效或访问受限"
		case "416":
			return "HTTP 416，文件续传范围被拒绝"
		case "429":
			return "HTTP 429，服务限流"
		}
		return "上游请求失败，HTTP " + m[1]
	}
	return "下载失败，请在任务页核对详情"
}

type traceRow struct {
	ID         string `json:"id,omitempty"`
	Name       string `json:"name,omitempty"`
	Status     string `json:"status"`
	Quality    string `json:"quality,omitempty"`
	Transcoded bool   `json:"transcoded"`
	Resolved   bool   `json:"resolved"`
	Reason     string `json:"reason,omitempty"`
	Speed      int64  `json:"speed"`
	Size       int64  `json:"size"`
	Done       int64  `json:"done"`
	*taskTrace
}

func (t *Task) diagnosticLocked(detail, export bool) traceRow {
	row := traceRow{Status: t.Status, Quality: t.Quality, Transcoded: t.Transcoded, Resolved: t.Resolved, Reason: failureReason(t.Error), Speed: t.Speed, Size: t.Size, Done: t.Done}
	if !export {
		row.ID, row.Name = t.ID, t.savedPath()
	}
	if t.trace != nil {
		if detail {
			row.taskTrace = t.trace.clone()
		} else {
			row.taskTrace = &taskTrace{Starts: t.trace.Starts, Refreshes: t.trace.Refreshes, Peak: t.trace.Peak}
		}
	}
	return row
}

func (a *App) handleLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id, keyword := q.Get("id"), strings.ToLower(strings.TrimSpace(q.Get("q")))
	export := q.Get("export") == "1"
	failed := q.Get("failed") == "1"
	page, _ := strconv.Atoi(q.Get("page"))
	const pageSize = 40
	page = max(1, min(page, 1000000))
	rows := make([]traceRow, 0)
	total := 0
	a.mu.Lock()
	for _, t := range a.tasks {
		if id != "" && t.ID != id {
			continue
		}
		if id == "" && ((failed && t.Status != "failed") || (keyword != "" && !strings.Contains(strings.ToLower(t.savedPath()), keyword))) {
			continue
		}
		total++
		if id == "" && !export && (total <= (page-1)*pageSize || total > page*pageSize) {
			continue
		}
		row := t.diagnosticLocked(id != "" || export, export)
		if export {
			row.ID = fmt.Sprintf("task-%04d", total)
		}
		rows = append(rows, row)
	}
	a.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	if id != "" && total == 0 {
		writeErr(w, 404, errors.New("这条任务记录已删除"))
		return
	}
	if export {
		w.Header().Set("Content-Disposition", `attachment; filename="pikporter-diagnostics.json"`)
	}
	writeJSON(w, map[string]any{"tasks": rows, "total": total, "page": page, "pageSize": pageSize})
}

func (t *Task) logVariantLocked() {
	message := "已获取文件直链"
	switch {
	case (shareFile{Name: t.Path}).isImage() && t.Transcoded:
		message = "已获取图片预览大图"
	case t.Transcoded:
		message = "使用转码版"
	case t.Quality != "" || (shareFile{Name: t.Path}).isVideo():
		message = "使用原画"
	}
	t.eventLocked("link", message)
}

type taskProgress struct {
	ID    string `json:"id"`
	Done  int64  `json:"done"`
	Size  int64  `json:"size"`
	Speed int64  `json:"speed"`
	Note  string `json:"note"`
}

func publicSource(source string) string {
	if source == "" {
		return ""
	}
	id, parent, _, err := parseShareURL(source)
	if err != nil {
		return ""
	}
	if parent != "" {
		id += "/" + parent
	}
	return "https://mypikpak.com/s/" + id
}
