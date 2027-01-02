package app

import (
	"encoding/json"
	"errors"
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

func callFeature(a *App, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/app/pikporter/api/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Trim-Isadmin", "true")
	a.GatewayHandler().ServeHTTP(rec, req)
	return rec
}

func TestMediaQualityChoice(t *testing.T) {
	var f shareFile
	if err := json.Unmarshal([]byte(`{"medias":[{"link":{"url":"small"}},{"is_origin":true,"link":{"url":"original"}}]}`), &f); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		mode   string
		size   int64
		denied bool
		want   string
	}{
		{qualityAuto, 8, false, "original"},
		{qualityAuto, originCap + 1, false, "small"},
		{qualityPrefer, originCap + 1, false, "original"},
		{qualityPrefer, 0, false, "original"},
		{qualityPrefer, 20, true, "small"},
		{qualityOriginal, originCap + 1, true, "original"},
	} {
		link, tr, err := f.mediaLink(tc.mode, tc.size, tc.denied)
		if err != nil || link != tc.want || tr != (tc.want == "small") {
			t.Fatalf("%+v -> %q %v %v", tc, link, tr, err)
		}
	}
	f.Medias = f.Medias[:1]
	if _, _, err := f.mediaLink(qualityOriginal, 1, false); !errors.Is(err, errNoOriginal) {
		t.Fatal(err)
	}
	if link, tr, err := f.mediaLink(qualityPrefer, 1, false); link != "small" || !tr || err != nil {
		t.Fatal("missing fallback")
	}
	f.WebContentLink = "raw"
	if link, tr, err := f.mediaLink(qualityOriginal, 1, false); link != "raw" || tr || err != nil {
		t.Fatal("missed original")
	}
}

func TestQualityPersistenceAndDedup(t *testing.T) {
	a := newReviewApp(t)
	body := func(q string) string {
		return fmt.Sprintf(`{"saveDir":%q,"concurrency":1,"quality":%q}`, a.set.SaveDir, q)
	}
	if r := callFeature(a, "POST", "settings", body("bad")); r.Code != 400 {
		t.Fatal(r.Body)
	}
	if r := callFeature(a, "POST", "settings", body("original")); r.Code != 200 {
		t.Fatal(r.Body)
	}
	if r := callFeature(a, "GET", "settings", ""); !strings.Contains(r.Body.String(), `"quality":"original"`) {
		t.Fatal(r.Body)
	}
	a.set.Concurrency = 0
	if r := callFeature(a, "POST", "tasks", `{"quality":"bad","items":[{"id":"f"}]}`); r.Code != 400 {
		t.Fatal(r.Body)
	}
	save := a.set.SaveDir
	if err := os.WriteFile(filepath.Join(save, "clip.mp4"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	a.tasks = []*Task{{ID: "old", Path: "clip.mp4", SaveDir: save, ShareID: "source", FileID: "file", Status: "completed", Size: 3, SourceSize: 6, Transcoded: true}}
	reviewCreate(t, a, "source", "file")
	if len(a.tasks) != 2 || a.tasks[0].Quality != qualityOriginal || a.tasks[0].Transcoded {
		t.Fatal("transcode shadowed requested original")
	}
	r := callFeature(a, "POST", "tasks", `{"shareId":"source","quality":"prefer","items":[{"id":"x","path":"x.mp4","status":"transcoded","size":2300000000},{"id":"picture","path":"img.jpg","status":"image","size":20}]}`)
	if r.Code != 200 || a.tasks[1].Quality != qualityPrefer || a.tasks[0].Quality != "" {
		t.Fatal(r.Body)
	}
	b, err := New(a.dataDir)
	if err != nil || b.set.Quality != qualityOriginal || b.tasks[1].Quality != qualityPrefer || b.tasks[2].Quality != qualityOriginal {
		t.Fatalf("policy lost on restart %v", err)
	}
	if err := a.selectVariant(a.tasks[2], true); !errors.Is(err, errNoOriginal) {
		t.Fatal("strict task accepted transcode")
	}
	assertFile(t, filepath.Join(save, "clip.mp4"), "old")
}

func TestQualityFallbackAndTrace(t *testing.T) {
	a := newReviewApp(t)
	old := retryBackoff
	retryBackoff = time.Millisecond
	t.Cleanup(func() { retryBackoff = old })
	var denied, downgraded atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
		var original string
		if r.URL.Query().Get("file_id") == "video" {
			original = fmt.Sprintf(`{"is_origin":true,"link":{"url":"http://%s/denied"}},`, r.Host)
		}
		fmt.Fprintf(w, `{"file_info":{"size":"6","medias":[%s{"link":{"url":"http://%s/small"}}]}}`, original, r.Host)
	})
	mux.HandleFunc("/denied", func(w http.ResponseWriter, r *http.Request) { denied.Add(1); w.WriteHeader(403) })
	mux.HandleFunc("/small", func(w http.ResponseWriter, r *http.Request) { downgraded.Add(1); fmt.Fprint(w, "abc") })
	installReviewAPI(t, mux)
	a.set.Concurrency = 1
	a.set.Quality = qualityOriginal
	reviewCreate(t, a, "source", "unavailable")
	a.workers.Wait()
	if a.tasks[0].Status != "failed" || !strings.Contains(a.tasks[0].Error, "原画") || downgraded.Load() != 0 {
		t.Fatalf("ignored strict setting %v", a.tasks[0])
	}
	a.set.Quality = qualityPrefer
	reviewCreate(t, a, "source", "video")
	a.workers.Wait()
	task := a.tasks[0]
	if task.Status != "completed" || denied.Load() != 2 || downgraded.Load() != 1 || !task.Transcoded || task.trace.Refreshes != 2 || !task.Resolved {
		t.Fatalf("bad fallback: %v %v", task, task.trace)
	}
	assertFile(t, filepath.Join(task.SaveDir, task.savedPath()), "abc")
	b, err := New(a.dataDir)
	if err != nil {
		t.Fatal(err)
	}
	rec := callFeature(b, "GET", "logs?id="+task.ID, "")
	if !strings.Contains(rec.Body.String(), `"refreshes":2`) || !strings.Contains(rec.Body.String(), "使用转码版") || !strings.Contains(rec.Body.String(), `"samples"`) {
		t.Fatal(rec.Body)
	}
}

func TestResubmitOriginalPreservesTranscodedCheckpoint(t *testing.T) {
	a := newReviewApp(t)
	target := filepath.Join(a.set.SaveDir, "clip.mp4")
	task := &Task{ID: "prior", Path: "clip.mp4", SaveDir: a.set.SaveDir, ShareID: "source", FileID: "file", Quality: qualityAuto, Status: "failed", SourceSize: 6, Size: 4, Transcoded: true, PrivatePart: true, Done: 2}
	a.tasks = []*Task{task}
	if err := os.WriteFile(task.partPath(target), []byte("ab"), 0600); err != nil {
		t.Fatal(err)
	}
	a.set.Quality = qualityOriginal
	reviewCreate(t, a, "source", "file")
	reused := a.tasks[0]
	if len(a.tasks) != 1 || reused.Quality != qualityOriginal || reused.ID != "prior" || !reused.Transcoded {
		t.Fatalf("lost checkpoint %v", reused)
	}
	if err := a.selectVariant(reused, false); err != nil {
		t.Fatal(err)
	}
	paths, _ := filepath.Glob(reused.partPath(target) + ".bak-*")
	if len(paths) != 1 || reused.Done != 0 || reused.Size != 6 {
		t.Fatalf("unsafe switch: %v %v", paths, reused)
	}
	assertFile(t, paths[0], "ab")
}

func TestResumeKeepsVideoVariantThroughRefresh(t *testing.T) {
	old := retryBackoff
	retryBackoff = time.Millisecond
	t.Cleanup(func() { retryBackoff = old })
	for _, tc := range []struct {
		mode       string
		transcoded bool
		endpoint   string
	}{
		{qualityPrefer, true, "/small"},
		{qualityAuto, false, "/raw"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			a := newReviewApp(t)
			dir := a.set.SaveDir
			task := &Task{ID: "abcd123412345678", Path: "clip.mp4", SaveDir: dir, ShareID: "source", FileID: "video", Status: "paused", PrivatePart: true, Quality: tc.mode, Resolved: true, Transcoded: tc.transcoded, Done: 3, Size: 6, SourceSize: 6}
			if tc.transcoded {
				task.SourceSize = 10
			} else {
				task.Size, task.SourceSize = 0, 0
			}
			a.tasks = []*Task{task}
			putResidue(t, dir, task.partPath(task.Path))
			if err := a.saveTasks(); err != nil {
				t.Fatal(err)
			}
			b, err := New(a.dataDir)
			if err != nil {
				t.Fatal(err)
			}
			var calls atomic.Int32
			mux := http.NewServeMux()
			mux.HandleFunc("/drive/v1/share/file_info", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"file_info":{"size":"%d","medias":[{"is_origin":true,"link":{"url":"http://%s/raw"}},{"link":{"url":"http://%s/small"}}]}}`, task.SourceSize, r.Host, r.Host)
			})
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.endpoint || r.Header.Get("Range") != "bytes=3-" {
					t.Errorf("lost variant or checkpoint: %s, range %q", r.URL.Path, r.Header.Get("Range"))
					w.WriteHeader(400)
					return
				}
				if calls.Add(1) == 1 {
					w.WriteHeader(410)
					return
				}
				w.Header().Set("Content-Range", "bytes 3-5/6")
				w.WriteHeader(206)
				fmt.Fprint(w, "def")
			})
			installReviewAPI(t, mux)
			if rec := callFeature(b, "POST", "tasks/batch", `{"action":"startAll"}`); rec.Code != 200 {
				t.Fatal(rec.Body)
			}
			b.workers.Wait()
			if calls.Load() != 2 || b.tasks[0].Status != "completed" || b.tasks[0].trace.Refreshes != 1 {
				t.Fatalf("failed resume %+v", b.tasks[0])
			}
			assertFile(t, filepath.Join(dir, task.Path), "abcdef")
		})
	}
}
