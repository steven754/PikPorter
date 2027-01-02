package app

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// PikPak 非官方分享 API 客户端（按接口行为自行实现）。
// 视频可免账号取直链；非视频无直链，需可选账号转存兜底。
//
// 必须整套使用 Web 端参数：此前用 Android 端 client_id/版本/包名/盐链
// 能换到 captcha_token，但分享接口反复回 error_code 9（token 失效）。
// Web 端（浏览器 UA + X-Client-ID + 下列盐链）是分享页本身走的链路。
const (
	clientID      = "YUMx5nI8ZU8Ap8pm"
	clientVersion = "2.0.0"
	packageName   = "mypikpak.com"
	browserUA     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36"
)

// 变量而非常量，便于测试指向本地 mock 服务。
var (
	apiHost  = "https://api-drive.mypikpak.com"
	userHost = "https://user.mypikpak.com"
)

var algorithms = []string{
	"C9qPpZLN8ucRTaTiUMWYS9cQvWOE",
	"+r6CQVxjzJV6LCV",
	"F",
	"pFJRC",
	"9WXYIDGrwTCz2OiVlgZa90qpECPD6olt",
	"/750aCr4lm/Sly/c",
	"RB+DT/gZCrbV",
	"",
	"CyLsf7hdkIRxRm215hl",
	"7xHvLi2tOYP0Y92b",
	"ZGTXXxu8E/MIWaEDB+Sm/",
	"1UI3",
	"E7fP5Pfijd+7K+t6Tg/NhuLq0eEUVChpJSkrKxpO",
	"ihtqpG6FMt65+Xk+tWUH2",
	"NhXXU9rg4XXdzo7u5o",
}

func md5hex(s string) string { h := md5.Sum([]byte(s)); return hex.EncodeToString(h[:]) }

func captchaSign(deviceID string) (string, string) {
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	str := clientID + clientVersion + packageName + deviceID + ts
	for _, salt := range algorithms {
		str = md5hex(str + salt)
	}
	return ts, "1." + str
}

type pikClient struct {
	http     *http.Client
	deviceID string
	captcha  string // 单个 token 跨 action 复用，失效（error_code 9）时按当前 action 刷新
	access   string
	userID   string
}

func newPikClient(hc *http.Client, deviceID string) *pikClient {
	return &pikClient{http: hc, deviceID: deviceID}
}

func (c *pikClient) setHeaders(req *http.Request) {
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Client-ID", clientID)
	req.Header.Set("X-Device-ID", c.deviceID)
	req.Header.Set("X-Captcha-Token", c.captcha)
	if c.access != "" {
		req.Header.Set("Authorization", "Bearer "+c.access)
	}
}

// refreshCaptcha 按 action 换新 token。extraMeta 非空时用它（登录前传
// email/phone_number/username），否则带 user_id（匿名为空串）。
// 返回的 url 非空表示服务端要求人机验证，调用方需提示用户。
func (c *pikClient) refreshCaptcha(ctx context.Context, action string, extraMeta map[string]string) (string, error) {
	ts, sign := captchaSign(c.deviceID)
	meta := map[string]string{
		"captcha_sign": sign, "client_version": clientVersion,
		"package_name": packageName, "timestamp": ts,
	}
	if extraMeta != nil {
		for k, v := range extraMeta {
			meta[k] = v
		}
	} else {
		meta["user_id"] = c.userID
	}
	body, _ := json.Marshal(map[string]any{
		"action": action, "captcha_token": c.captcha, "client_id": clientID,
		"device_id": c.deviceID, "meta": meta,
		"redirect_uri": "xlaccsdk01://xbase.cloud/callback?state=harbor",
	})
	req, err := http.NewRequestWithContext(ctx, "POST", userHost+"/v1/shield/captcha/init?client_id="+clientID, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	c.setHeaders(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取 captcha 失败（检查网络/代理）: %w", err)
	}
	defer resp.Body.Close()
	var out struct {
		CaptchaToken string `json:"captcha_token"`
		URL          string `json:"url"`
		ErrorCode    int64  `json:"error_code"`
		Error        string `json:"error"`
		ErrorDesc    string `json:"error_description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out)
	if out.CaptchaToken == "" {
		return "", fmt.Errorf("captcha 初始化失败 HTTP %d error_code %d: %s %s（签名参数可能已失效）", resp.StatusCode, out.ErrorCode, out.Error, out.ErrorDesc)
	}
	c.captcha = out.CaptchaToken
	return out.URL, nil
}

func (c *pikClient) do(ctx context.Context, method, rawurl string, body any, out any) error {
	action := method + ":" + strings.SplitN(strings.TrimPrefix(rawurl, apiHost), "?", 2)[0]
	if strings.HasPrefix(rawurl, userHost) {
		action = method + ":" + strings.SplitN(strings.TrimPrefix(rawurl, userHost), "?", 2)[0]
	}
	for attempt := 0; attempt < 3; attempt++ {
		if c.captcha == "" {
			if _, err := c.refreshCaptcha(ctx, action, nil); err != nil {
				return err
			}
		}
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawurl, rd)
		if err != nil {
			return err
		}
		c.setHeaders(req)
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		var e struct {
			ShareStatus string `json:"share_status"`
			ErrorCode   int64  `json:"error_code"`
			Error       string `json:"error"`
			ErrorDesc   string `json:"error_description"`
		}
		_ = json.Unmarshal(data, &e)
		if _, share := out.(*shareResp); share && (passCodeRejected(e.ShareStatus) || passCodeRejected(e.Error)) {
			return errSharePassCode
		}
		if e.ErrorCode == 9 { // captcha 失效：按当前 action 刷新后重试
			if attempt == 2 {
				return fmt.Errorf("captcha token 反复失效（%s，error_code 9: %s %s）", action, e.Error, e.ErrorDesc)
			}
			c.captcha = ""
			if _, err := c.refreshCaptcha(ctx, action, nil); err != nil {
				return err
			}
			continue
		}
		if resp.StatusCode >= 400 || e.ErrorCode != 0 || e.Error != "" {
			msg := e.ErrorDesc
			if msg == "" {
				msg = e.Error
			}
			return fmt.Errorf("PikPak 接口错误 HTTP %d error_code %d: %s", resp.StatusCode, e.ErrorCode, msg)
		}
		if out != nil {
			return json.Unmarshal(data, out)
		}
		return nil
	}
	return fmt.Errorf("captcha token 反复失效")
}

var shareRe = regexp.MustCompile(`mypikpak\.(?:com|net)/s/([A-Za-z0-9_-]+)(?:/([A-Za-z0-9_-]+))?`)

func parseShareURL(s string) (shareID, parentID, passCode string, err error) {
	s = strings.TrimSpace(s)
	m := shareRe.FindStringSubmatch(s)
	if m == nil {
		// 也接受裸 share_id
		if regexp.MustCompile(`^[A-Za-z0-9_-]{6,}$`).MatchString(s) {
			return s, "", "", nil
		}
		return "", "", "", fmt.Errorf("无法识别 PikPak 分享链接，应形如 https://mypikpak.com/s/xxxx")
	}
	if u, e := url.Parse(s); e == nil {
		passCode = u.Query().Get("pwd")
		if passCode == "" {
			passCode = u.Query().Get("pass_code")
		}
	}
	return m[1], m[2], passCode, nil
}

type shareFile struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Size     string `json:"size"`
	MimeType string `json:"mime_type"`
	// 缩略图/图标字段（drive 文件对象通用字段名；分享 detail 已带
	// thumbnail_size=SIZE_LARGE。真实分享响应未经 NAS 实测确认，
	// 若字段为空前端显示「无预览图」，不影响解析与下载）。
	ThumbnailLink  string `json:"thumbnail_link"`
	IconLink       string `json:"icon_link"`
	WebContentLink string `json:"web_content_link"`
	Medias         []struct {
		IsOrigin bool `json:"is_origin"`
		Link     struct {
			URL string `json:"url"`
		} `json:"link"`
	} `json:"medias"`
}

func (f shareFile) sizeInt() int64 { n, _ := strconv.ParseInt(f.Size, 10, 64); return n }
func (f shareFile) isFolder() bool { return strings.Contains(f.Kind, "folder") }

// thumb 返回预览图地址与来源：优先 thumbnail_link（图片缩略图/视频封面），
// 没有时退回 icon_link（多为文件类型图标）。来源要透传给前端区分标注，
// 不能把图标冒充封面。两者都空返回 "",""。
func (f shareFile) thumb() (string, string) {
	if strings.TrimSpace(f.ThumbnailLink) != "" {
		return strings.TrimSpace(f.ThumbnailLink), "thumbnail"
	}
	if strings.TrimSpace(f.IconLink) != "" {
		return strings.TrimSpace(f.IconLink), "icon"
	}
	return "", ""
}

func (f shareFile) isImage() bool {
	if strings.HasPrefix(f.MimeType, "image/") {
		return true
	}
	ext := strings.ToLower(f.Name)
	for _, e := range []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".avif", ".heic", ".heif", ".svg", ".tif", ".tiff"} {
		if strings.HasSuffix(ext, e) {
			return true
		}
	}
	return false
}

// mediaKind 供前端标注：image=图片可预览，video=视频封面，其他为空。
func (f shareFile) mediaKind() string {
	switch {
	case f.isImage():
		return "image"
	case f.isVideo():
		return "video"
	default:
		return ""
	}
}
func (f shareFile) isVideo() bool {
	if strings.HasPrefix(f.MimeType, "video/") {
		return true
	}
	ext := strings.ToLower(f.Name)
	for _, e := range []string{".mp4", ".mkv", ".mov", ".avi", ".webm", ".ts", ".flv", ".wmv", ".m4v", ".mpg", ".mpeg"} {
		if strings.HasSuffix(ext, e) {
			return true
		}
	}
	return false
}

var errSharePassCode = errors.New("分享凭据失效或提取码错误，请重新解析带提取码的分享链接")
var errWrongFile = errors.New("分享返回的文件与任务不一致，已保留断点，请重新解析")

func passCodeRejected(status string) bool {
	switch strings.ToUpper(status) {
	case "PASS_CODE_EMPTY", "PASS_CODE_ERROR", "PASS_CODE_TOKEN_EXPIRED", "PASS_CODE_TOKEN_INVALID":
		return true
	}
	return false
}

const (
	maxShareEntries = 20000
	maxShareDepth   = 64
)

var errLargeShare = fmt.Errorf("分享超过 %d 项，未完成解析，请分批粘贴子目录链接", maxShareEntries)

type shareResp struct {
	ShareStatus   string      `json:"share_status"`
	Files         []shareFile `json:"files"`
	FileInfo      shareFile   `json:"file_info"`
	NextPageToken string      `json:"next_page_token"`
	PassCodeToken string      `json:"pass_code_token"`
}

func (c *pikClient) passToken(ctx context.Context, shareID, passCode string) (string, error) {
	// 无密码分享直接用空 pass_code_token 列目录，不多调一次 /share；
	// 只有带提取码时才用它换 pass_code_token。
	if passCode == "" {
		return "", nil
	}
	q := url.Values{"share_id": {shareID}, "pass_code": {passCode},
		"thumbnail_size": {"SIZE_LARGE"}, "limit": {"100"}}
	var out shareResp
	if err := c.do(ctx, "GET", apiHost+"/drive/v1/share?"+q.Encode(), nil, &out); err != nil {
		return "", err
	}
	if out.ShareStatus == "PROHIBITED" {
		return "", fmt.Errorf("分享被 PikPak 屏蔽（PROHIBITED），多为出口 IP 被封，请在设置里配置代理后重试")
	}
	if out.PassCodeToken == "" {
		return "", errSharePassCode
	}
	return out.PassCodeToken, nil
}

func (c *pikClient) listDir(ctx context.Context, shareID, parentID, passToken string) ([]shareFile, error) {
	var all []shareFile
	seen := make(map[string]bool)
	page := ""
	for {
		q := url.Values{
			"share_id": {shareID}, "parent_id": {parentID}, "pass_code_token": {passToken},
			"limit": {"100"}, "thumbnail_size": {"SIZE_LARGE"}, "with_audit": {"true"},
			"filters": {`{"phase":{"eq":"PHASE_TYPE_COMPLETE"},"trashed":{"eq":false}}`},
		}
		if page != "" {
			q.Set("page_token", page)
		}
		var out shareResp
		if err := c.do(ctx, "GET", apiHost+"/drive/v1/share/detail?"+q.Encode(), nil, &out); err != nil {
			return nil, err
		}
		if out.ShareStatus == "PROHIBITED" {
			return nil, fmt.Errorf("分享被 PikPak 屏蔽（PROHIBITED），请配置代理后重试")
		}
		if out.ShareStatus != "" && out.ShareStatus != "OK" && len(out.Files) == 0 {
			return nil, fmt.Errorf("分享状态异常: %s（链接可能失效或需要提取码）", out.ShareStatus)
		}
		if len(all)+len(out.Files) > maxShareEntries {
			return nil, errLargeShare
		}
		all = append(all, out.Files...)
		if out.NextPageToken == "" {
			return all, nil
		}
		page = out.NextPageToken
		if seen[page] {
			return nil, errors.New("分享目录分页重复，未完成解析，请重新解析或使用子目录链接")
		}
		seen[page] = true
	}
}

// resolveLink 返回直链与是否转码版。
func (c *pikClient) resolveLink(ctx context.Context, shareID, fileID, passToken string, size int64) (string, bool, error) {
	if shareID == "" || fileID == "" {
		return "", false, fmt.Errorf("任务缺少分享信息（share_id/file_id 为空），请重新解析链接创建任务")
	}
	// 参数与首次解析 listDir 对齐：带 thumbnail_size
	q := url.Values{"share_id": {shareID}, "file_id": {fileID}, "pass_code_token": {passToken},
		"thumbnail_size": {"SIZE_LARGE"}}
	var out shareResp
	if err := c.do(ctx, "GET", apiHost+"/drive/v1/share/file_info?"+q.Encode(), nil, &out); err != nil {
		return "", false, err
	}
	if out.ShareStatus != "" && out.ShareStatus != "OK" {
		return "", false, fmt.Errorf("分享状态异常 %s，请检查分享链接", out.ShareStatus)
	}
	f := out.FileInfo
	if f.ID != "" && f.ID != fileID {
		return "", false, errWrongFile
	}
	var origin, trans string
	for _, m := range f.Medias {
		if m.Link.URL == "" {
			continue
		}
		if m.IsOrigin {
			if origin == "" {
				origin = m.Link.URL
			}
		} else if trans == "" {
			trans = m.Link.URL
		}
	}
	if f.sizeInt() > 0 {
		size = f.sizeInt()
	}
	const originCap = 1800 << 20 // 约 1.8GB，免转存原画上限（实测值，非官方）
	if (size > originCap || size == 0) && trans != "" {
		return trans, true, nil
	}
	if origin != "" {
		return origin, false, nil
	}
	if f.WebContentLink != "" {
		return f.WebContentLink, false, nil
	}
	if trans != "" {
		return trans, true, nil
	}
	// 图片不走下载接口：用分享预览 thumbnail_link（已请求 SIZE_LARGE
	// 最大档，枚举只有 SMALL/MEDIUM/LARGE）下大图，非原图；
	// transcoded=true 表示实际大小与原文件不同，校验/去重按实际大小。
	if f.isImage() && strings.TrimSpace(f.ThumbnailLink) != "" {
		if _, err := validateThumbURL(f.ThumbnailLink); err == nil {
			return strings.TrimSpace(f.ThumbnailLink), true, nil
		}
	}
	return "", false, fmt.Errorf("该文件无免账号直链（非视频需配账号转存兜底）")
}

// login 可选账号兜底。Web 端是公开客户端，不能传 client_secret。
func (c *pikClient) login(ctx context.Context, username, password string) error {
	meta := map[string]string{}
	switch {
	case strings.Contains(username, "@"):
		meta["email"] = username
	case len(username) >= 11 && len(username) <= 18:
		meta["phone_number"] = username
	default:
		meta["username"] = username
	}
	c.captcha = ""
	url, err := c.refreshCaptcha(ctx, "POST:/v1/auth/signin", meta)
	if err != nil {
		return err
	}
	if url != "" {
		return fmt.Errorf("PikPak 登录要求人机验证，应用内无法完成，请稍后重试或更换代理出口")
	}
	body, _ := json.Marshal(map[string]string{
		"captcha_token": c.captcha, "client_id": clientID,
		"username": username, "password": password,
	})
	req, _ := http.NewRequestWithContext(ctx, "POST", userHost+"/v1/auth/signin?client_id="+clientID, bytes.NewReader(body))
	c.setHeaders(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		AccessToken string `json:"access_token"`
		Sub         string `json:"sub"`
		ErrorCode   int64  `json:"error_code"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out)
	if out.AccessToken == "" {
		return fmt.Errorf("PikPak 登录失败 error_code %d: %s %s", out.ErrorCode, out.Error, out.ErrorDesc)
	}
	c.access, c.userID = out.AccessToken, out.Sub
	c.captcha = "" // 匿名阶段的 token 不带 user_id，登录后重新取
	return nil
}

// traceOwnID 从 trace_file_ids（JSON：分享内文件 ID -> 自己网盘文件 ID）取映射。
func traceOwnID(s, fileID string) string {
	if s == "" {
		return ""
	}
	var m map[string]string
	if json.Unmarshal([]byte(s), &m) != nil {
		return ""
	}
	return m[fileID]
}

// restoreLink 转存到自己网盘后取直链（尽力而为，接口可能变化）。
func (c *pikClient) restoreLink(ctx context.Context, shareID, fileID, passToken string) (string, error) {
	var out struct {
		RestoreStatus string `json:"restore_status"`
		RestoreTaskID string `json:"restore_task_id"`
		Params        struct {
			TraceFileIDs string `json:"trace_file_ids"`
		} `json:"params"`
	}
	err := c.do(ctx, "POST", apiHost+"/drive/v1/share/restore", map[string]any{
		"share_id": shareID, "pass_code_token": passToken,
		"file_ids": []string{fileID},
		"params":   map[string]string{"trace_file_ids": fileID},
	}, &out)
	if err != nil {
		return "", fmt.Errorf("转存失败: %w", err)
	}
	ownID := traceOwnID(out.Params.TraceFileIDs, fileID)
	if ownID == "" && out.RestoreTaskID != "" {
		for i := 0; i < 60; i++ {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(2 * time.Second):
			}
			var t struct {
				Phase   string `json:"phase"`
				Message string `json:"message"`
				Params  struct {
					TraceFileIDs string `json:"trace_file_ids"`
					ErrorDetail  string `json:"error_detail"`
				} `json:"params"`
			}
			if err := c.do(ctx, "GET", apiHost+"/drive/v1/tasks/"+out.RestoreTaskID, nil, &t); err != nil {
				return "", err
			}
			if id := traceOwnID(t.Params.TraceFileIDs, fileID); id != "" {
				ownID = id
			}
			if t.Phase == "PHASE_TYPE_ERROR" || t.Params.ErrorDetail != "" {
				return "", fmt.Errorf("转存任务失败: %s %s", t.Message, t.Params.ErrorDetail)
			}
			if t.Phase == "PHASE_TYPE_COMPLETE" || ownID != "" {
				break
			}
		}
	}
	if ownID == "" {
		return "", fmt.Errorf("转存后未取得文件 ID")
	}
	var f shareFile
	if err := c.do(ctx, "GET", apiHost+"/drive/v1/files/"+ownID+"?_magic=2021&usage=FETCH&thumbnail_size=SIZE_LARGE", nil, &f); err != nil {
		return "", err
	}
	if f.WebContentLink == "" && len(f.Medias) > 0 {
		return f.Medias[0].Link.URL, nil
	}
	if f.WebContentLink == "" {
		return "", fmt.Errorf("转存后无下载直链")
	}
	return f.WebContentLink, nil
}
