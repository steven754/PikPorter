package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func taskRequest(a *App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.DevHandler().ServeHTTP(rec, httptest.NewRequest(method, "/api/tasks"+path, strings.NewReader(body)))
	return rec
}

func TestStartAll(t *testing.T) {
	dir, save := t.TempDir(), t.TempDir()
	a, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.set.Concurrency = 0 // 在调度前检查原子入队结果。
	for _, status := range []string{"paused", "failed", "cancelled", "completed", "queued", "downloading"} {
		a.tasks = append(a.tasks, &Task{ID: status, Status: status, SaveDir: save, Path: status, Size: 10, Done: 3})
	}
	a.tasks[1].Error = "old error"
	a.tasks = append(a.tasks,
		&Task{ID: "dup", Status: "paused", SaveDir: save, Path: "./failed", Size: 10},
		&Task{ID: "disk", Status: "failed", SaveDir: save, Path: "exists", Size: 3},
		&Task{ID: "missing", Status: "failed", SaveDir: save, Path: "completed", Size: 10},
	)
	if err := os.WriteFile(filepath.Join(save, "exists"), []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	// 即使界面勾选了某一条，全部开始仍按当前服务端状态处理。
	r := taskRequest(a, "POST", "/batch", `{"action":"startAll","ids":["cancelled"]}`)
	var result struct{ Count, Skipped, AlreadyDone int }
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &result) != nil || result.Count != 3 || result.Skipped != 2 || result.AlreadyDone != 1 {
		t.Fatalf("startAll: %d %s", r.Code, r.Body)
	}
	for i, want := range []string{"queued", "queued", "cancelled", "completed", "queued", "downloading", "paused", "completed", "queued"} {
		if got := a.tasks[i].Status; got != want {
			t.Errorf("%s status = %s, want %s", a.tasks[i].ID, got, want)
		}
	}
	if a.tasks[1].Error != "" || a.tasks[1].Done != 3 || a.tasks[7].Done != 3 {
		t.Fatal("retry lost the checkpoint or did not clear an old error")
	}
	r = taskRequest(a, "POST", "/batch", `{"action":"startAll"}`)
	if !strings.Contains(r.Body.String(), `"count":0`) {
		t.Fatalf("repeat: %s", r.Body)
	}
	for _, action := range []string{"cancel", "delete", "retry", "unknown"} {
		if r := taskRequest(a, "POST", "/batch", `{"action":"`+action+`"}`); r.Code != 400 {
			t.Errorf("batch %s without ids: %d", action, r.Code)
		}
	}
	for _, path := range []string{"/completed/pause", "/completed/cancel", "/completed/retry", "/downloading/start", "/queued/retry"} {
		taskRequest(a, "POST", path, "")
	}
	if a.tasks[3].Status != "completed" || a.tasks[4].Status != "queued" || a.tasks[5].Status != "downloading" {
		t.Fatal("invalid single-task transition")
	}
	if r := taskRequest(a, "GET", "/queued/delete", ""); r.Code == 200 || len(a.tasks) != 9 {
		t.Fatal("GET must not mutate tasks")
	}
	reopened, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.tasks[0].Status != "paused" || reopened.tasks[1].Done != 3 || reopened.tasks[5].Status != "paused" || reopened.tasks[7].Status != "completed" {
		t.Fatal("unexpected queue after restart")
	}
	for _, want := range []string{`id="startAll"`, "全部开始", "startCount", "a==='startAll'"} {
		if !strings.Contains(indexHTML, want) {
			t.Errorf("missing UI: %s", want)
		}
	}
}

func TestConcurrentStartAll(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.set.Concurrency = 0
	save := t.TempDir()
	for i := 0; i < 50; i++ {
		id := fmt.Sprint(i)
		a.tasks = append(a.tasks, &Task{ID: id, Status: "paused", Path: id, SaveDir: save, Size: 20})
	}
	var wg sync.WaitGroup
	counts := make(chan int, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := taskRequest(a, "POST", "/batch", `{"action":"startAll"}`)
			var res struct{ Count int }
			if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &res) != nil {
				t.Errorf("batch: %s", r.Body)
			}
			counts <- res.Count
			if r := taskRequest(a, "GET", "", ""); !json.Valid(r.Body.Bytes()) {
				t.Errorf("invalid snapshot: %s", r.Body)
			}
			a.saveTasks()
			if b, err := os.ReadFile(filepath.Join(a.dataDir, "tasks.json")); err != nil || !json.Valid(b) {
				t.Errorf("incomplete tasks.json: %v", err)
			}
		}()
	}
	wg.Wait()
	close(counts)
	total := 0
	for n := range counts {
		total += n
	}
	if total != len(a.tasks) {
		t.Fatalf("enqueued %d, want %d", total, len(a.tasks))
	}
}

func TestQueueConcurrencyAndResume(t *testing.T) {
	const data = "0123456789"
	starts := make(chan string, 16)
	release := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/shield/captcha/init", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"captcha_token":"test"}`)
	})
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"file_info":{"medias":[{"is_origin":true,"link":{"url":"http://%s/data/%s"}}]}}`, r.Host, r.URL.Query().Get("file_id"))
	})
	mux.HandleFunc("/data/", func(w http.ResponseWriter, r *http.Request) {
		off := 0
		if r.Header.Get("Range") != "" {
			if r.Header.Get("Range") != "bytes=3-" {
				t.Errorf("range: %s", r.Header.Get("Range"))
			}
			off = 3
			w.Header().Set("Content-Range", "bytes 3-9/10")
			w.WriteHeader(206)
		} else {
			w.Header().Set("Content-Length", "10")
			fmt.Fprint(w, data[:3])
		}
		w.(http.Flusher).Flush()
		starts <- strings.TrimPrefix(r.URL.Path, "/data/") + fmt.Sprint(off)
		select {
		case <-release:
			fmt.Fprint(w, data[3:])
		case <-r.Context().Done():
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	oldAPI, oldUser := apiHost, userHost
	apiHost, userHost = srv.URL, srv.URL
	defer func() { apiHost, userHost = oldAPI, oldUser }()
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.set.Concurrency = 2
	save := t.TempDir()
	for _, id := range []string{"d", "c", "b", "a"} {
		a.tasks = append(a.tasks, &Task{ID: id, Path: id, SaveDir: save, FileID: id, ShareID: "s", Status: "paused", Size: 10})
	}
	next := func() string {
		t.Helper()
		select {
		case id := <-starts:
			return id
		case <-time.After(5 * time.Second):
			t.Fatal("queue did not advance")
		}
		return ""
	}
	wait := func(check func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			a.mu.Lock()
			ready := check()
			a.mu.Unlock()
			if ready {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("unexpected task snapshot: %s", taskRequest(a, "GET", "", "").Body)
	}
	post := func(path, body string) {
		t.Helper()
		if r := taskRequest(a, "POST", path, body); r.Code != 200 {
			t.Fatalf("%s: %d %s", path, r.Code, r.Body)
		}
	}
	post("/batch", `{"action":"startAll"}`)
	if got := next() + next(); got != "a0b0" && got != "b0a0" {
		t.Fatal(got)
	}
	wait(func() bool {
		return a.tasks[2].Done == 3 && a.tasks[3].Done == 3 && len(a.cancels) == 2 && a.tasks[1].Status == "queued"
	})
	post("/a/pause", "")
	if got := next(); got != "c0" {
		t.Fatal(got)
	}
	post("/batch", `{"action":"startAll"}`)
	post("/batch", `{"action":"startAll"}`)
	wait(func() bool { return a.tasks[3].Status == "queued" && len(a.cancels) == 2 })
	post("/b/cancel", "")
	if got := next(); got != "a3" {
		t.Fatal(got)
	}
	close(release)
	if got := next(); got != "d0" {
		t.Fatal(got)
	}
	wait(func() bool {
		return len(a.cancels) == 0 && a.tasks[2].Status == "cancelled" && a.tasks[3].Status == "completed"
	})
	for _, name := range []string{"a", "b.part", "c", "d"} {
		want := data
		if name == "b.part" {
			want = data[:3]
		}
		if b, err := os.ReadFile(filepath.Join(save, name)); err != nil || string(b) != want {
			t.Errorf("%s: %q %v", name, b, err)
		}
	}
}

func TestDamagedStatePreserved(t *testing.T) {
	for _, name := range []string{"tasks.json", "settings.json"} {
		dir := t.TempDir()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := New(dir); err == nil {
			t.Errorf("accepted invalid %s", name)
		}
		if contents, err := os.ReadFile(path); err != nil || string(contents) != "{" {
			t.Fatalf("overwritten %s: %v", name, err)
		}
	}
}
