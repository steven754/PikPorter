package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newReviewApp(t *testing.T) *App {
	t.Helper()
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.set.Concurrency = 0
	a.set.SaveDir = t.TempDir()
	return a
}

func reviewCreate(t *testing.T, a *App, share, id string) string {
	t.Helper()
	r := taskRequest(a, "POST", "", fmt.Sprintf(`{"shareId":%q,"items":[{"id":%q,"name":"clip.mp4","path":"clip.mp4","size":6,"status":"direct"}]}`, share, id))
	if r.Code != 200 {
		t.Fatalf("unexpected response %d %s", r.Code, r.Body)
	}
	return strings.TrimSpace(r.Body.String())
}

func installReviewAPI(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	mux.HandleFunc("/v1/shield/captcha/init", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"captcha_token":"test"}`) })
	s := httptest.NewServer(mux)
	oldAPI, oldUser := apiHost, userHost
	apiHost, userHost = s.URL, s.URL
	t.Cleanup(func() { s.Close(); apiHost, userHost = oldAPI, oldUser })
}

func TestReviewPartOwnership(t *testing.T) {
	a := newReviewApp(t)
	target := filepath.Join(a.set.SaveDir, "clip.mp4")
	a.tasks = []*Task{{ID: "old", Status: "failed", Path: "clip.mp4", Size: 6, SourceSize: 6, Done: 3, SaveDir: a.set.SaveDir, ShareID: "sourceA", FileID: "fileA"}}
	if err := os.WriteFile(target+".part", []byte("AAA"), 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"file_info":{"medias":[{"is_origin":true,"link":{"url":"http://%s/payload"}}]}}`, r.Host)
	})
	mux.HandleFunc("/payload", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "clip.mp4", time.Time{}, strings.NewReader("BBBBBB"))
	})
	installReviewAPI(t, mux)
	resp := reviewCreate(t, a, "sourceB", "fileB")
	if len(a.tasks) != 2 {
		t.Fatalf("fixture %s", resp)
	}
	a.set.Concurrency = 1
	a.schedule()
	a.workers.Wait()
	b, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("fileB expected BBBBBB, actual %s, status=%s, %d/%d bytes", b, a.tasks[0].Status, a.tasks[0].Done, a.tasks[0].Size)
	if string(b) != "BBBBBB" || a.tasks[0].Status != "completed" || a.tasks[0].Done != 6 {
		t.Error("incorrect source prefix in completed download")
	}
	assertFile(t, target+".part", "AAA")
}

func TestReviewNewIdentitySkipped(t *testing.T) {
	a := newReviewApp(t)
	first := reviewCreate(t, a, "sourceA", "fileA")
	second := reviewCreate(t, a, "sourceB", "fileB")
	t.Logf("create A: %s, create B: %s, total records=%d", first, second, len(a.tasks))
	if len(a.tasks) != 2 {
		t.Error("new identity silently skipped as a duplicate")
	}
}

func TestReviewDuplicateOnResubmit(t *testing.T) {
	a := newReviewApp(t)
	reviewCreate(t, a, "sourceA", "fileA")
	old := a.tasks[0]
	old.Status, old.Done, old.Error = "failed", 3, "disconnect"
	target := filepath.Join(a.set.SaveDir, old.Path)
	if err := os.WriteFile(old.partPath(target), []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	second := reviewCreate(t, a, "sourceA", "fileA")
	t.Logf("re-submit A: %s, total records=%d; original status=%s", second, len(a.tasks), a.tasks[len(a.tasks)-1].Status)
	if len(a.tasks) != 1 || a.tasks[0].Status != "queued" || a.tasks[0].ID != old.ID || a.tasks[0].Error != "" || a.tasks[0].Done != 3 {
		t.Fatal("failed record or progress not reused")
	}
	assertFile(t, a.tasks[0].partPath(target), "abc")
}

func TestReviewCreatePersistence(t *testing.T) {
	a := newReviewApp(t)
	if err := os.Mkdir(filepath.Join(a.dataDir, "tasks.json"), 0700); err != nil {
		t.Fatal(err)
	}
	r := taskRequest(a, "POST", "", `{"shareId":"sourceA","items":[{"id":"fileA","name":"clip.mp4","path":"clip.mp4","size":6}]}`)
	t.Logf("blocked disk write: HTTP %d %s", r.Code, r.Body)
	if r.Code != 500 || len(a.tasks) != 0 || !strings.Contains(r.Body.String(), "未加入队列") {
		t.Error("submission acknowledged even though it could not be saved")
	}
	old := &Task{ID: "old", SaveDir: a.set.SaveDir, Path: "clip.mp4", Status: "failed", Done: 3, Size: 6,
		ShareID: "sourceA", FileID: "fileA", PassToken: "old-token"}
	a.tasks = []*Task{old}
	r = taskRequest(a, "POST", "", `{"shareId":"sourceA","passToken":"new","items":[{"id":"fileA","path":"clip.mp4","size":6}]}`)
	if r.Code != 500 || len(a.tasks) != 1 || a.tasks[0] != old || old.Status != "failed" || old.Done != 3 || old.PassToken != "old-token" {
		t.Fatal("failed save mutated the existing failure")
	}
}

func TestReviewBackfillOtherSubdir(t *testing.T) {
	a := newReviewApp(t)
	task := &Task{ID: "old", Status: "paused", Path: "clip.mp4", Size: 6, Source: "https://mypikpak.com/s/share123/folderA", ShareID: "share123", FileID: "fileA", SaveDir: a.set.SaveDir}
	otherFolder := &Task{ID: "legacy", Status: "failed", Path: task.Path, Size: 6, Source: task.Source}
	thisFolder := &Task{ID: "here", Status: "paused", Path: task.Path, Size: 6, Source: "https://mypikpak.com/s/share123/folderB"}
	unknown := &Task{ID: "unknown", Status: "failed", Path: task.Path, Size: 6}
	a.tasks = []*Task{task, otherFolder, thisFolder, unknown}
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"share_status":"OK","pass_code_token":"example"}`)
	})
	mux.HandleFunc("/drive/v1/share/detail", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("parent_id") != "folderB" {
			t.Error("wrong fixture folder")
		}
		fmt.Fprint(w, `{"share_status":"OK","files":[{"id":"fileB","name":"clip.mp4","size":"6","kind":"drive#file"}]}`)
	})
	installReviewAPI(t, mux)
	rec := httptest.NewRecorder()
	a.DevHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/parse", strings.NewReader(`{"url":"https://mypikpak.com/s/share123/folderB","passCode":"demo"}`)))
	if rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	t.Logf("after parsing folderB, paused task from folderA has FileID %s; expected fileA", task.FileID)
	if task.FileID != "fileA" || task.PassToken != "example" || thisFolder.FileID != "fileB" ||
		otherFolder.FileID != "" || unknown.FileID != "" || unknown.ShareID != "" || unknown.PassCode != "" {
		t.Error("changed identity of earlier download or failed to recover the current directory")
	}
}

func TestReviewQueueConflictOrder(t *testing.T) {
	a := newReviewApp(t)
	for i, source := range []string{"other", "match", "match"} {
		status := "queued"
		if i == 2 {
			status = "failed"
		}
		a.tasks = append(a.tasks, &Task{ID: fmt.Sprint(i), Path: "clip.mp4", Status: status, FileID: source, ShareID: source, SaveDir: a.set.SaveDir, Size: 6})
	}
	rec := taskRequest(a, "POST", "/batch", `{"action":"startAll"}`)
	t.Logf("multiple candidates: %s, count=%d", rec.Body, len(a.tasks))
	if len(a.tasks) != 2 {
		t.Error("first conflict hides an exact duplicate")
	}
}

func TestReviewPartialRange(t *testing.T) {
	a := newReviewApp(t)
	old := retryBackoff
	retryBackoff = time.Millisecond
	t.Cleanup(func() { retryBackoff = old })
	file := "abcdefghijkl"
	path := filepath.Join(a.set.SaveDir, "clip.mp4.part")
	if err := os.WriteFile(path, []byte(file[:2]), 0600); err != nil {
		t.Fatal(err)
	}
	task := &Task{SaveDir: a.set.SaveDir, Path: "clip.mp4", Size: int64(len(file)), Done: 2}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var start int
		if n, _ := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &start); n != 1 {
			t.Errorf("bad range")
			w.WriteHeader(400)
			return
		}
		end := min(start+2, len(file))
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end-1, len(file)))
		w.WriteHeader(206)
		fmt.Fprint(w, file[start:end])
	}))
	defer server.Close()
	var refresh int
	err := a.download(context.Background(), task, server.URL, func() (string, bool, error) { refresh++; return server.URL, false, nil })
	t.Logf("valid short ranges: %d/%d, %d refreshes; err=%v", task.Done, task.Size, refresh, err)
	if err != nil || refresh != 0 || task.Done != int64(len(file)) {
		t.Fatal("valid ranges must advance without refreshing the link")
	}
	assertFile(t, filepath.Join(task.SaveDir, task.Path), file)
}

func TestReviewParseDepth(t *testing.T) {
	a := newReviewApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/detail", func(w http.ResponseWriter, r *http.Request) {
		depth := 0
		fmt.Sscanf(r.URL.Query().Get("parent_id"), "level%d", &depth)
		if depth < 9 {
			fmt.Fprintf(w, `{"share_status":"OK","files":[{"id":"level%d","name":"dir","kind":"drive#folder"}]}`, depth+1)
		} else {
			fmt.Fprint(w, `{"share_status":"OK","files":[{"id":"fileA","name":"clip.mp4","size":"6","kind":"drive#file"}]}`)
		}
	})
	installReviewAPI(t, mux)
	rec := httptest.NewRecorder()
	a.DevHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/parse", strings.NewReader(`{"url":"https://mypikpak.com/s/share123"}`)))
	var result struct {
		Items     []parseItem
		Truncated bool
		Error     string
		Warning   string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	files := 0
	for _, item := range result.Items {
		if !item.IsFolder {
			files++
		}
	}
	t.Logf("9 nested folders, HTTP %d, items=%d, files=%d, truncated=%v, warning=%q, error=%q", rec.Code, len(result.Items), files, result.Truncated, result.Warning, result.Error)
	if rec.Code != 200 || files != 1 || result.Items[len(result.Items)-1].Path != strings.Repeat("dir/", 9)+"clip.mp4" {
		t.Error("missing nested file")
	}
}

func TestReviewStartAllKeepsRecoverableSource(t *testing.T) {
	a := newReviewApp(t)
	// Simulate a pre-migration paused record lacking share information.
	a.tasks = []*Task{
		{ID: "current", Status: "failed", Path: "clip.mp4", Size: 6, SaveDir: a.set.SaveDir, ShareID: "share123", FileID: "file123", Source: "https://mypikpak.com/s/share123"},
		{ID: "legacy", Status: "paused", Path: "clip.mp4", Size: 6, SaveDir: a.set.SaveDir},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"file_info":{"medias":[{"is_origin":true,"link":{"url":"http://%s/payload"}}]}}`, r.Host)
	})
	mux.HandleFunc("/payload", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "123456") })
	installReviewAPI(t, mux)
	r := taskRequest(a, "POST", "/batch", `{"action":"startAll"}`)
	a.set.Concurrency = 1
	a.schedule()
	a.workers.Wait()
	for _, task := range a.tasks {
		t.Logf("after startAll: %s; survivor=%s, status=%s, reason=%s", strings.TrimSpace(r.Body.String()), task.ID, task.Status, task.Error)
		if task.ID == "current" && task.Status == "completed" && task.FileID == "file123" {
			assertFile(t, filepath.Join(task.SaveDir, task.savedPath()), "123456")
			return
		}
	}
	t.Error("removed the only known source")
}

func TestReviewLargeShareOmission(t *testing.T) {
	a := newReviewApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/detail", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("parent_id") == "sub" {
			fmt.Fprint(w, `{"share_status":"OK","files":[{"id":"last","name":"inside.mp4","kind":"drive#file","size":"6"}]}`)
			return
		}
		n := 0
		fmt.Sscanf(q.Get("page_token"), "%d", &n)
		if n >= 20 {
			fmt.Fprint(w, `{"share_status":"OK","files":[{"id":"sub","name":"sub","kind":"drive#folder"}]}`)
			return
		}
		files := make([]map[string]string, 100)
		for i := range files {
			id := fmt.Sprint(100*n + i)
			files[i] = map[string]string{"id": id, "name": id + ".mp4", "size": "6", "kind": "drive#file"}
		}
		json.NewEncoder(w).Encode(map[string]any{"files": files, "next_page_token": fmt.Sprint(n + 1)})
	})
	installReviewAPI(t, mux)
	rec := httptest.NewRecorder()
	a.DevHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/parse", strings.NewReader(`{"url":"https://mypikpak.com/s/share123"}`)))
	var result struct {
		Items     []parseItem
		Truncated bool
		Error     string
		Warning   string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	files := 0
	for _, item := range result.Items {
		if !item.IsFolder {
			files++
		}
	}
	t.Logf("2000 files and a child with one file; HTTP %d, files=%d, truncated=%v, warning=%q", rec.Code, files, result.Truncated, result.Warning)
	if rec.Code != 200 || files != 2001 || result.Items[len(result.Items)-1].ID != "last" {
		t.Error("missing final child file")
	}
}

func TestReviewStaleShareToken(t *testing.T) {
	a := newReviewApp(t)
	var renewals atomic.Int32
	task := &Task{ID: "old", Status: "failed", Path: "clip.mp4", Size: 6, SaveDir: a.set.SaveDir, ShareID: "share123", FileID: "fileA", PassToken: "old", PassCode: "demo"}
	a.tasks = []*Task{task}
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share", func(w http.ResponseWriter, r *http.Request) {
		renewals.Add(1)
		fmt.Fprint(w, `{"share_status":"OK","pass_code_token":"fresh"}`)
	})
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pass_code_token") != "fresh" {
			fmt.Fprint(w, `{"share_status":"PASS_CODE_ERROR"}`)
			return
		}
		fmt.Fprintf(w, `{"file_info":{"medias":[{"is_origin":true,"link":{"url":"http://%s/payload"}}]}}`, r.Host)
	})
	mux.HandleFunc("/payload", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "123456") })
	installReviewAPI(t, mux)
	a.set.Concurrency = 1
	taskRequest(a, "POST", "/old/retry", "")
	a.workers.Wait()
	if task.Status != "completed" || task.PassToken != "fresh" || renewals.Load() != 1 {
		t.Fatalf("failed to renew token once: %s %s", task.Status, task.Error)
	}
	reopened, err := New(a.dataDir)
	if err != nil || len(reopened.tasks) != 1 || reopened.tasks[0].PassToken != "fresh" {
		t.Fatalf("new token did not persist: %v", err)
	}
}

func assertFile(t *testing.T, path, expected string) {
	t.Helper()
	if data, err := os.ReadFile(path); err != nil || string(data) != expected {
		t.Fatalf("%s: got %q, want %q (err=%v)", path, data, expected, err)
	}
}

func TestSameNameConflictsSurviveRestart(t *testing.T) {
	a := newReviewApp(t)
	target := filepath.Join(a.set.SaveDir, "clip.mp4")
	if err := os.WriteFile(target+".part", []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("file_id")
		fmt.Fprintf(w, `{"file_info":{"id":%q,"medias":[{"is_origin":true,"link":{"url":"http://%s/content/%s"}}]}}`, id, r.Host, id)
	})
	mux.HandleFunc("/content/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			t.Error("new task adopted an orphan checkpoint")
		}
		fmt.Fprint(w, strings.Repeat(filepath.Base(r.URL.Path), 6))
	})
	installReviewAPI(t, mux)
	reviewCreate(t, a, "sourceA", "A")
	reviewCreate(t, a, "sourceB", "B")
	a.set.Concurrency = 2
	a.schedule()
	a.workers.Wait()
	reopened, err := New(a.dataDir)
	if err != nil || len(reopened.tasks) != 2 {
		t.Fatalf("reopen: %v", err)
	}
	assertFile(t, target+".part", "old")
	if reopened.tasks[0].savedPath() == reopened.tasks[1].savedPath() {
		t.Fatal("same-sized source overwrote existing file")
	}
	reopened.set.SaveDir, reopened.set.Concurrency = a.set.SaveDir, 0
	for _, task := range reopened.tasks {
		if task.Status != "completed" {
			t.Fatalf("unexpected status %s: %s", task.Status, task.Error)
		}
		assertFile(t, filepath.Join(task.SaveDir, task.savedPath()), strings.Repeat(task.FileID, 6))
		if result := reviewCreate(t, reopened, task.ShareID, task.FileID); !strings.Contains(result, `"alreadyDone":1`) {
			t.Fatal(result)
		}
	}
}

func TestLegacyCheckpointOwnership(t *testing.T) {
	for _, tc := range []struct {
		name        string
		ids         []string
		wantPrivate bool
	}{
		{"different IDs", []string{"A", "B"}, true},
		{"unknown ID", []string{""}, true},
		{"ambiguous ID", []string{"A", ""}, true},
		{"unambiguous", []string{"A"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newReviewApp(t)
			target := filepath.Join(a.set.SaveDir, "clip.mp4")
			if err := os.WriteFile(target+".part", []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
			for i, id := range tc.ids {
				a.tasks = append(a.tasks, &Task{ID: fmt.Sprint(i), ShareID: "share", FileID: id, Status: "failed", Size: 6, Done: 3, SaveDir: a.set.SaveDir, Path: "clip.mp4"})
			}
			if err := a.saveTasks(); err != nil {
				t.Fatal(err)
			}
			b, err := New(a.dataDir)
			if err != nil {
				t.Fatal(err)
			}
			for _, task := range b.tasks {
				if task.PrivatePart != tc.wantPrivate || (task.Done == 0) != tc.wantPrivate {
					t.Fatalf("checkpoint %q, done=%d", task.partPath(target), task.Done)
				}
			}
			assertFile(t, target+".part", "old")
		})
	}
}

func TestIncompleteSourceNeverRemoved(t *testing.T) {
	a := newReviewApp(t)
	for _, task := range []*Task{
		{ID: "live", Status: "queued"},
		{ID: "unknown", Status: "failed"},
		{ID: "oneID", FileID: "one", Status: "failed"},
		{ID: "known", ShareID: "share", FileID: "two", Status: "queued"},
		{ID: "onlyCode", ShareID: "share", FileID: "two", PassCode: "demo", Status: "failed"},
		{ID: "onlyToken", ShareID: "share", FileID: "two", PassToken: "token", Status: "failed"},
	} {
		task.SaveDir, task.Path, task.Size = a.set.SaveDir, "clip.mp4", 6
		a.tasks = append(a.tasks, task)
	}
	rec := taskRequest(a, "POST", "/batch", `{"action":"startAll"}`)
	if rec.Code != 200 || len(a.tasks) != 6 || !strings.Contains(rec.Body.String(), `"removed":0`) {
		t.Fatalf("incorrect removal: %s", rec.Body)
	}
}

func TestInterruptedRangesMakeProgress(t *testing.T) {
	a := newReviewApp(t)
	old := retryBackoff
	retryBackoff = time.Millisecond
	t.Cleanup(func() { retryBackoff = old })
	const file = "abcdefghijkl"
	task := &Task{SaveDir: a.set.SaveDir, Path: "video", Size: int64(len(file))}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := 0
		if header := r.Header.Get("Range"); header != "" {
			if n, _ := fmt.Sscanf(header, "bytes=%d-", &start); n != 1 || start >= len(file) {
				t.Errorf("invalid range %s", header)
				w.WriteHeader(400)
				return
			}
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(file)-start))
		if start > 0 {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(file)-1, len(file)))
			w.WriteHeader(206)
		}
		// 声明剩余整个文件，写两个字节就断流。
		fmt.Fprint(w, file[start:start+2])
	}))
	defer server.Close()
	calls := 0
	err := a.download(context.Background(), task, server.URL, func() (string, bool, error) {
		calls++
		if calls > 5 {
			t.Fatal("failed to advance Range")
		}
		return server.URL, false, nil
	})
	if err != nil || calls != 5 {
		t.Fatalf("refreshes=%d, err=%v", calls, err)
	}
	assertFile(t, filepath.Join(task.SaveDir, task.Path), file)
}

func TestParseLimitsAreExplicit(t *testing.T) {
	a := newReviewApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/detail", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch q.Get("share_id") {
		case "cycle":
			fmt.Fprint(w, `{"files":[{"id":"sub","name":"sub","kind":"drive#folder"}]}`)
		case "pages":
			fmt.Fprint(w, `{"files":[],"next_page_token":"same"}`)
		case "deep":
			fmt.Fprintf(w, `{"files":[{"id":"%sx","name":"x","kind":"drive#folder"}]}`, q.Get("parent_id"))
		case "large":
			n := 0
			fmt.Sscanf(q.Get("page_token"), "%d", &n)
			fmt.Fprintf(w, `{"files":[%s{}],"next_page_token":"%d"}`, strings.Repeat("{},", 999), n+1)
		}
	})
	installReviewAPI(t, mux)
	for id, want := range map[string]string{"cycle": "循环", "pages": "分页重复", "deep": "层", "large": "项"} {
		rec := httptest.NewRecorder()
		a.DevHandler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/parse", strings.NewReader(fmt.Sprintf(`{"url":"https://mypikpak.com/s/%s"}`, id))))
		if rec.Code != 502 || !strings.Contains(rec.Body.String(), want) || strings.Contains(rec.Body.String(), `"items"`) {
			t.Errorf("bad result for %s: %d %.200s", id, rec.Code, rec.Body.String())
		}
	}
}

func TestInvalidPassCodeStopsAfterOneRefresh(t *testing.T) {
	a := newReviewApp(t)
	task := &Task{ID: "old", Status: "failed", Path: "video", Size: 6, SaveDir: a.set.SaveDir, ShareID: "share123", FileID: "fileA", PassToken: "old", PassCode: "demo"}
	a.set.Account, a.set.PasswordEnc = "example", a.encrypt("test")
	a.tasks = []*Task{task}
	var renewals, requests atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share", func(w http.ResponseWriter, r *http.Request) {
		renewals.Add(1)
		fmt.Fprint(w, `{"share_status":"OK","pass_code_token":"new"}`)
	})
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"PASS_CODE_TOKEN_EXPIRED"}`)
	})
	mux.HandleFunc("/v1/auth/signin", func(w http.ResponseWriter, r *http.Request) {
		t.Error("rejected share credentials should not trigger account login")
	})
	installReviewAPI(t, mux)
	if err := a.transfer(context.Background(), task); err == nil || !strings.Contains(err.Error(), "提取码") || requests.Load() != 2 || renewals.Load() != 1 || task.PassToken != "old" {
		t.Fatalf("credentials failure: %v, requests=%d, renewals=%d", err, requests.Load(), renewals.Load())
	}
}

func TestResubmitKeepsBestCheckpoint(t *testing.T) {
	a := newReviewApp(t)
	for _, src := range []struct {
		id, file, data string
	}{
		{"short", "same", "a"},
		{"long", "same", "abcd"},
		{"other", "different", "z"},
	} {
		task := &Task{ID: src.id, FileID: src.file, ShareID: "share", Path: "clip.mp4", SaveDir: a.set.SaveDir, Status: "failed", Size: 6, PrivatePart: true, Done: int64(len(src.data))}
		a.tasks = append(a.tasks, task)
		if err := os.WriteFile(task.partPath(filepath.Join(task.SaveDir, task.Path)), []byte(src.data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	body := `{"shareId":"share","passToken":"new","items":[{"id":"same","path":"clip.mp4","size":6},{"id":"same","path":"clip.mp4","size":6}]}`
	r := taskRequest(a, "POST", "", body)
	var result struct{ Count, Skipped, Removed int }
	if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &result) != nil || result.Count != 1 || result.Skipped != 1 || result.Removed != 1 {
		t.Fatal(r.Body)
	}
	if len(a.tasks) != 2 || a.tasks[0].ID != "long" || a.tasks[0].Done != 4 || a.tasks[0].Status != "queued" || a.tasks[0].PassToken != "new" || a.tasks[1].ID != "other" || a.tasks[1].Status != "failed" {
		t.Fatal("wrong duplicate removed or checkpoint lost")
	}
	b, err := New(a.dataDir)
	if err != nil || len(b.tasks) != 2 || b.tasks[0].ID != "long" || b.tasks[0].Done != 4 {
		t.Fatalf("resubmit not persisted %v", err)
	}
	assertFile(t, filepath.Join(a.set.SaveDir, "clip.mp4.long.part"), "abcd")
	assertFile(t, filepath.Join(a.set.SaveDir, "clip.mp4.short.part"), "a")
}

func TestWrongFileRejectedBeforeDownload(t *testing.T) {
	a := newReviewApp(t)
	task := &Task{FileID: "fileA", Source: "https://mypikpak.com/s/shareX/subdir", Path: "clip.mp4", SaveDir: a.set.SaveDir, Size: 6}
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("file_id") != "fileA" || r.URL.Query().Get("share_id") != "shareX" {
			t.Error("original identity missing")
		}
		fmt.Fprint(w, `{"file_info":{"id":"fileB","size":"6"}}`)
	})
	installReviewAPI(t, mux)
	if err := a.transfer(context.Background(), task); err != errWrongFile || task.FileID != "fileA" {
		t.Fatalf("wrong file accepted: %v", err)
	}
}
