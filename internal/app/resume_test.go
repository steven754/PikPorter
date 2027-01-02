package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInvalidDownloadResponse(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, cr, body string
		code                   int
	}{
		{"short-original", "", "", "abc", 200},
		{"missing-range", "abc", "", "def", 206},
		{"wrong-start", "abc", "bytes 0-2/6", "abc", 206},
		{"wrong-total", "abc", "bytes 3-5/7", "def", 206},
		{"wrong-length", "abc", "bytes 3-5/6", "de", 206},
		{"invalid-end", "abc", "bytes 3-6/6", "defg", 206},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			target := filepath.Join(dir, "test")
			if err := os.WriteFile(target+".part", []byte(tc.prefix), 0600); err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Range", tc.cr)
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			task := &Task{SaveDir: dir, Path: "test", Size: 6}
			if err := a.downloadOnce(context.Background(), server.Client(), task, server.URL, false); err == nil {
				t.Fatal("accepted invalid response")
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatal("unexpected final file")
			}
			if b, err := os.ReadFile(target + ".part"); err != nil || string(b) != tc.prefix || task.Size != 6 {
				t.Fatalf("checkpoint changed: %q %v, size=%d", b, err, task.Size)
			}
		})
	}
}

// 单区间测试与实际连续下载共用同一套目录预检和写入逻辑。
func (a *App) downloadOnce(ctx context.Context, client *http.Client, t *Task, link string, refreshed bool) error {
	target, err := a.prepareDownload(t)
	if err != nil {
		return err
	}
	return a.downloadRange(ctx, client, t, target, link, refreshed)
}

func TestTranscodedResume(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "test")
	if err := os.WriteFile(target+".part", []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes 3-4/6")
		w.WriteHeader(206)
		fmt.Fprint(w, "de")
	}))
	defer srv.Close()
	task := &Task{SaveDir: dir, Path: "test", Transcoded: true, SourceSize: 100, Size: 100}
	if err := a.downloadOnce(context.Background(), srv.Client(), task, srv.URL, false); !errors.Is(err, errMoreRanges) {
		t.Fatalf("incomplete transcoded file: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) || task.Size != 6 || task.Done != 5 || task.sourceSize() != 100 {
		t.Fatalf("partial or inconsistent: %+v", task)
	}
	resp := &http.Response{StatusCode: 206, ContentLength: 2, Header: http.Header{"Content-Range": []string{"bytes 5-6/7"}}}
	var re *rangeError
	if _, _, err := downloadBounds(task, resp, 5); !errors.As(err, &re) || !re.restart {
		t.Fatalf("continued different version: %v", err)
	}
	if err := a.selectVariant(task, false); err != nil {
		t.Fatal(err)
	}
	backups, _ := filepath.Glob(target + ".part.bak-*")
	if len(backups) != 1 || task.Transcoded || task.Size != 100 || task.Done != 0 {
		t.Fatalf("variant switch: %v %+v", backups, task)
	}
	if b, err := os.ReadFile(backups[0]); err != nil || string(b) != "abcde" {
		t.Fatalf("lost partial bytes: %q %v", b, err)
	}
}

func TestInterruptedDownloadAutoResume(t *testing.T) {
	old := retryBackoff
	retryBackoff = time.Millisecond
	defer func() { retryBackoff = old }()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/initial" {
			w.Header().Set("Content-Length", "6")
			fmt.Fprint(w, "abc")
			return
		}
		if r.Header.Get("Range") != "bytes=3-" {
			t.Errorf("lost range: %q", r.Header.Get("Range"))
		}
		if r.URL.Path == "/expired" {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Range", "bytes 3-5/6")
		w.WriteHeader(206)
		fmt.Fprint(w, "def")
	}))
	defer srv.Close()
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	task := &Task{SaveDir: t.TempDir(), Path: "test", Size: 6}
	calls := 0
	err = a.download(context.Background(), task, srv.URL+"/initial", func() (string, bool, error) {
		calls++
		if calls == 1 {
			return srv.URL + "/expired", false, nil
		}
		return srv.URL + "/good", false, nil
	})
	if err != nil || calls != 2 {
		t.Fatalf("retry: %v, calls=%d", err, calls)
	}
	if b, err := os.ReadFile(filepath.Join(task.SaveDir, "test")); err != nil || string(b) != "abcdef" {
		t.Fatalf("bad output: %q %v", b, err)
	}
}

func TestResolveTranscodedVariant(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("file_id") == "large" {
			fmt.Fprint(w, `{"file_info":{"size":"2100000000","medias":[{"is_origin":true,"link":{"url":"origin"}},{"link":{"url":"small"}}]}}`)
		} else {
			fmt.Fprint(w, `{"file_info":{"size":"8","medias":[{"link":{"url":"small"}}]}}`)
		}
	}))
	defer srv.Close()
	old := apiHost
	apiHost = srv.URL
	defer func() { apiHost = old }()
	c := newPikClient(srv.Client(), "test")
	c.captcha = "test"
	for _, id := range []string{"large", "only-transcoded"} {
		if url, tr, err := c.resolveLink(context.Background(), "s", id, "", 8); err != nil || !tr || url != "small" {
			t.Fatalf("%s: %s %v %v", id, url, tr, err)
		}
	}
}

func TestFinalizePreservesConflicts(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string]string{"v.mp4": "old", "v (x).mp4": "copy", "v.mp4.part": "new data"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(dir, "v.mp4")
	task := &Task{ID: "x", SaveDir: dir, Path: "v.mp4", ShareID: "share", FileID: "v"}
	if err := a.finalizePart(task, target, target+".part", 8, 8); err != nil {
		t.Fatal(err)
	}
	task.Status = "completed"
	a.tasks = []*Task{task}
	query := &Task{Path: "v.mp4", SaveDir: dir, Size: 8, ShareID: "share", FileID: "v"}
	if task.SavedAs != "v (x-1).mp4" || a.targetsLocked().duplicate(query, "completed") != task {
		t.Fatal("completed copy must participate in deduplication")
	}
	for name, want := range map[string]string{"v.mp4": "old", "v (x).mp4": "copy", "v (x-1).mp4": "new data"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != want {
			t.Fatalf("%s=%q %v", name, b, err)
		}
	}
}

func TestSameNameSeparateCheckpoints(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	save := t.TempDir()
	a.set.SaveDir, a.set.Concurrency = save, 0
	target := filepath.Join(save, "video")
	if err := os.WriteFile(target+".part", []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	original := &Task{ID: "old", Path: "video", SaveDir: save, Status: "paused", Size: 20, Done: 5}
	a.tasks = []*Task{original}
	r := taskRequest(a, "POST", "", `{"items":[{"id":"new","path":"video","size":10}]}`)
	if r.Code != 200 || len(a.tasks) != 2 {
		t.Fatalf("create: %s", r.Body)
	}
	other := a.tasks[0]
	if other.partPath(target) == original.partPath(target) {
		t.Fatal("same name shares checkpoint")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			t.Errorf("inherited other download's prefix")
		}
		fmt.Fprint(w, "0123456789")
	}))
	defer server.Close()
	if err := a.downloadOnce(context.Background(), server.Client(), other, server.URL, false); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(target + ".part"); err != nil || string(b) != "first" {
		t.Fatalf("old checkpoint: %q %v", b, err)
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != "0123456789" {
		t.Fatalf("new file: %q %v", b, err)
	}
	reopened, err := New(a.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.tasks[0].partPath(target) != other.partPath(target) {
		t.Fatal("lost private part path")
	}
}
