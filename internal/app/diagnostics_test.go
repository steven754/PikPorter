package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestLogRedactionAndRetention(t *testing.T) {
	a := newReviewApp(t)
	task := &Task{ID: "privateTask", Status: "failed", Quality: "original", Path: "privateFile.mp4", SaveDir: "/vol1/privateDir", ShareID: "privateShare", FileID: "privateID", Source: "https://mypikpak.com/s/privateShare?pwd=privatePwd", PassToken: "privateToken", PassCode: "privatePwd", Error: "HTTP 429 https://server/download?token=privateToken&pass_code=privatePwd"}
	a.tasks = []*Task{task}
	task.startLocked()
	for i := 0; i < 45; i++ {
		task.eventLocked("refresh", "重新获取直链")
		now := time.Unix(int64(i)*6+100, 0)
		task.meter = speedMeter{since: now.Add(-time.Second), bytes: int64(i+1) * 100}
		task.sampleLocked(now, false)
	}
	if len(task.trace.Events) != 32 || len(task.trace.Samples) != 36 || task.trace.Peak != 4500 {
		t.Fatal("invalid retention or peak")
	}
	if err := a.saveTasks(); err != nil {
		t.Fatal(err)
	}
	b, err := New(a.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"logs?export=1", "logs?id=privateTask&export=1"} {
		rec := callFeature(b, "GET", path, "")
		s := rec.Body.String()
		if rec.Code != 200 || !strings.Contains(s, "服务限流") || strings.Contains(s, "private") || strings.Contains(s, "https") || !strings.Contains(s, "task-0001") || !strings.Contains(s, `"peak":4500`) || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
			t.Fatal(s)
		}
	}
	if s := callFeature(b, "GET", "tasks", "").Body.String(); strings.Contains(s, "privatePwd") || strings.Contains(s, "privateToken") || strings.Contains(s, "samples") {
		t.Fatal("queue leaked credentials or trace")
	}
	if s := callFeature(b, "GET", "logs?q=privatefile&failed=1", "").Body.String(); !strings.Contains(s, "privateFile.mp4") || strings.Contains(s, "privateToken") || strings.Contains(s, "samples") {
		t.Fatal(s)
	}
	if r := callFeature(b, "GET", "logs?id=missing", ""); r.Code != 404 {
		t.Fatal(r.Body)
	}
	if r := callFeature(b, "POST", "logs", ""); r.Code == 200 {
		t.Fatal("unexpected POST")
	}
}

func TestShortRangesShareSpeedMeter(t *testing.T) {
	now := time.Now()
	task := new(Task)
	task.meter.since = now
	for i := 1; i <= 4; i++ {
		task.meter.bytes += 500
		task.sampleLocked(now.Add(time.Duration(i)*250*time.Millisecond), false)
	}
	if task.Speed != 2000 || task.trace.Peak != 2000 || len(task.trace.Samples) != 1 {
		t.Fatal("short ranges lost speed")
	}
	if failureReason("链接错误 HTTP 403 还有参数") != "HTTP 403，直链已失效或访问受限" {
		t.Fatal("missing failure code")
	}
}

func TestQueueIncrementalRefresh(t *testing.T) {
	a := newReviewApp(t)
	for i := 0; i < 5000; i++ {
		status, speed := "completed", int64(0)
		if i < 2 {
			status, speed = "downloading", int64(i+1)
		}
		a.tasks = append(a.tasks, &Task{ID: fmt.Sprintf("%016d", i), Name: fmt.Sprintf("episode-%d.mp4", i), Path: fmt.Sprintf("example/episode-%d.mp4", i), SaveDir: "/vol1/media", Source: "https://mypikpak.com/s/sample", PrivatePart: true, Done: 536870912, Size: 1342177280, SourceSize: 1342177280, Speed: speed, Status: status})
	}
	first := callFeature(a, "GET", "tasks", "")
	var initial struct {
		Version string
		Tasks   []Task
	}
	if err := json.Unmarshal(first.Body.Bytes(), &initial); err != nil || initial.Version == "" || len(initial.Tasks) != 5000 || initial.Tasks[0].ID != a.tasks[0].ID {
		t.Fatal("unstable initial list")
	}
	a.tasks[0].Speed = 400
	a.tasks[1].Note = "正在重新连接"
	second := callFeature(a, "GET", "tasks?version="+initial.Version, "")
	var delta struct{ Progress []taskProgress }
	if err := json.Unmarshal(second.Body.Bytes(), &delta); err != nil || len(delta.Progress) != 2 || delta.Progress[0].Speed != 400 || delta.Progress[1].Note == "" || second.Body.Len() > 512 {
		t.Fatal("invalid incremental response")
	}
	t.Logf("5000 tasks, two active: full %d bytes, progress %d bytes", first.Body.Len(), second.Body.Len())
	a.tasks[0].Status = "failed"
	if err := a.saveTasks(); err != nil {
		t.Fatal(err)
	}
	if third := callFeature(a, "GET", "tasks?version="+initial.Version, ""); !strings.Contains(third.Body.String(), `"tasks":[`) {
		t.Fatal("stale version after state change")
	}
	if r := callFeature(a, "GET", "logs?page=2", ""); !strings.Contains(r.Body.String(), `"total":5000`) || strings.Count(r.Body.String(), `"status":`) != 40 {
		t.Fatal("logs pagination failed")
	}
}
