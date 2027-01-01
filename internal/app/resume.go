package app

import (
	"fmt"
	"net/http"
)

func (t *Task) sourceSize() int64 {
	if t.SourceSize > 0 || t.Transcoded {
		return t.SourceSize
	}
	return t.Size // 旧版原画任务
}

func sameFileSize(a, b *Task) bool {
	// 旧版转码记录可能只存有实际大小。两端均有原始大小时优先按原始大小区分。
	if x, y := a.sourceSize(), b.sourceSize(); x > 0 && y > 0 {
		return x == y
	}
	return a.Transcoded || b.Transcoded || (a.Size > 0 && a.Size == b.Size)
}

func (t *Task) savedPath() string {
	if t.SavedAs != "" {
		return t.SavedAs
	}
	return t.Path
}

func (t *Task) partPath(target string) string {
	if t.PrivatePart {
		return target + "." + t.ID + ".part"
	}
	return target + ".part"
}

// 串行写入也不能让不同文件共用断点。保留原任务的 .part，
// 给同名不同大小的新任务分配独立断点，重启和删除另一条记录后沿用。
func (idx targetIndex) isolatePart(t *Task) {
	if t.PrivatePart {
		return
	}
	target, ok := taskTargetPath(t.SaveDir, t.Path)
	if !ok {
		return
	}
	for _, other := range idx[target] {
		if other == t || other.PrivatePart || other.Status == "completed" || sameFileSize(t, other) {
			continue
		}
		if t.Done > 0 && other.Done == 0 && other.Status != "queued" && other.Status != "downloading" {
			continue
		}
		t.PrivatePart, t.Done = true, 0
		return
	}
}

func (t *Task) expectedSize() int64 {
	// 取到直链前显示的原画大小，以及旧版转码任务里口径不明的大小，都不能用来校验转码文件。
	if t.Transcoded && (t.SourceSize == 0 || t.SourceSize == t.Size) {
		return 0
	}
	return t.Size
}

func (a *App) selectVariant(t *Task, transcoded bool) error {
	if t.Transcoded == transcoded {
		return nil
	}
	// 新直链切换原画/转码时，即使字节数相同也不能混用断点。
	if err := a.backupPart(t); err != nil {
		return err
	}
	a.mu.Lock()
	t.SourceSize = t.sourceSize()
	t.Size, t.Transcoded = t.SourceSize, transcoded
	a.mu.Unlock()
	a.saveTasks()
	return nil
}

// 返回完整文件长度及本次响应应写到的位置（不含），0 表示长度未知。
// 206 的 Content-Length 只表示本段长度，不能当成剩余文件的全部长度。
func downloadBounds(t *Task, resp *http.Response, offset int64) (int64, int64, error) {
	expected := t.expectedSize()
	total := resp.ContentLength
	limit := total
	if resp.StatusCode == http.StatusPartialContent {
		cr := resp.Header.Get("Content-Range")
		var start, end int64
		n, _ := fmt.Sscanf(cr, "bytes %d-%d/%d", &start, &end, &total)
		if n != 3 || cr != fmt.Sprintf("bytes %d-%d/%d", start, end, total) ||
			start != offset || end < start || end >= total ||
			(resp.ContentLength >= 0 && resp.ContentLength != end-start+1) {
			return 0, 0, fmt.Errorf("续传范围不一致（Content-Range %q，断点 %d），已保留断点", cr, offset)
		}
		limit = end + 1
	} else if total < 0 {
		total, limit = expected, expected
	} else if total == 0 {
		return 0, 0, fmt.Errorf("下载为空")
	}
	if expected > 0 && total != expected {
		if !t.Transcoded {
			return 0, 0, fmt.Errorf("原文件大小不一致：直链 %d，预期 %d 字节，已保留断点", total, expected)
		}
		if offset > 0 {
			return 0, 0, &rangeError{code: resp.StatusCode, restart: true, msg: "转码文件大小已变化，不能拼接旧断点"}
		}
	}
	if offset > 0 && resp.StatusCode == http.StatusOK {
		return 0, 0, &rangeError{code: 200, restart: true, msg: "服务器不支持断点续传"}
	}
	return total, limit, nil
}
