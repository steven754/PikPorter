package app

import (
	"context"
	"time"
)

// schedule 在同一把锁下检查名额、占用目标文件并启动任务。排队任务不创建
// goroutine。刚被暂停或删除的下载在退出前仍持有名额和 .part 的写入权。
func (a *App) schedule() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing || len(a.cancels) >= a.set.Concurrency {
		return
	}
	if a.activePaths == nil {
		a.activePaths = make(map[string]bool)
	}
	// 列表按新建时间倒序保存，先调度旧任务。
	for i := len(a.tasks) - 1; i >= 0 && len(a.cancels) < a.set.Concurrency; i-- {
		t := a.tasks[i]
		if t.Status != "queued" || a.cancels[t.ID] != nil {
			continue
		}
		target, _ := taskTargetPath(t.SaveDir, t.Path)
		if a.activePaths[target] {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		t.Status = "downloading"
		t.meter = speedMeter{}
		t.startLocked()
		a.taskVersion++
		t.Error, t.Note, t.Speed = "", "", 0
		a.cancels[t.ID] = cancel
		a.activePaths[target] = true
		a.workers.Add(1)
		go a.runTask(ctx, t, target)
	}
}

func (a *App) runTask(ctx context.Context, t *Task, target string) {
	defer a.workers.Done()
	err := a.transfer(ctx, t)
	a.mu.Lock()
	// 退出期间用户可能已经暂停、取消、删除或重新排队。旧请求不能覆盖这些操作。
	if ctx.Err() == nil && t.Status == "downloading" {
		if err != nil {
			t.Status, t.Error = "failed", safeError(err.Error())
			t.eventLocked("failed", failureReason(t.Error))
		} else {
			t.sampleLocked(time.Now(), true)
			t.Status, t.FinishedAt = "completed", time.Now().Unix()
			t.eventLocked("completed", "下载完成，文件已保存")
		}
	}
	t.Speed, t.Note = 0, ""
	a.taskVersion++
	a.cancels[t.ID]()
	delete(a.cancels, t.ID)
	delete(a.activePaths, target)
	a.mu.Unlock()
	a.saveTasks()
	a.schedule()
}

func (a *App) Close() {
	a.mu.Lock()
	a.closing = true
	for _, cancel := range a.cancels {
		cancel()
	}
	a.mu.Unlock()
	a.workers.Wait()
	a.saveTasks()
}

func (a *App) stopLocked(t *Task, status string) {
	if cancel := a.cancels[t.ID]; cancel != nil {
		cancel()
	}
	if t.Status != status {
		if status == "paused" {
			t.eventLocked("pause", "手动暂停")
		} else {
			t.eventLocked("cancel", "已取消，保留断点")
		}
	}
	t.Status, t.Note, t.Speed = status, "", 0
}

func (a *App) retryLocked(t *Task, idx targetIndex) string {
	switch t.Status {
	case "paused", "failed", "cancelled":
	default:
		return "skipped"
	}
	if a.cancels[t.ID] != nil {
		// 暂停后立即继续时，旧下载仍可能在收尾，先不修改它正在使用的文件信息。
		if idx.duplicate(t, "downloading", "queued") != nil {
			return "skipped"
		}
	} else if result := idx.dedupOnRetryLocked(t); result != "" {
		return result
	} else {
		idx.isolatePart(t)
	}
	t.eventLocked("retry", "继续或重试，已加入队列")
	t.Status, t.Error, t.Note, t.Speed, t.FinishedAt = "queued", "", "", 0, 0
	return ""
}
