package app

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func scanFixtures(t *testing.T, a *App) residueScan {
	t.Helper()
	rec := callFeature(a, "POST", "residue/scan", "")
	var result residueScan
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return result
}
func submitClean(a *App, scan residueScan, confirm, unknown bool, ids ...string) *httptest.ResponseRecorder {
	data, _ := json.Marshal(map[string]any{"scan": scan.ID, "ids": ids, "confirm": confirm, "includeUnknown": unknown})
	return callFeature(a, "POST", "residue/clean", string(data))
}
func putResidue(t *testing.T, dir, rel string) string {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestScanProtectsTasksAndLimitsSelection(t *testing.T) {
	a := newReviewApp(t)
	dir := a.set.SaveDir
	t.Setenv("TRIM_DATA_ACCESSIBLE_PATHS", dir)
	for i, status := range []string{"paused", "failed", "cancelled", "downloading", "queued", "completed"} {
		task := &Task{ID: fmt.Sprintf("%016x", i), Path: status + ".mp4", SaveDir: dir, Status: status, PrivatePart: true}
		a.tasks = append(a.tasks, task)
		putResidue(t, dir, task.partPath(task.Path))
		putResidue(t, dir, task.Path+".part")
		putResidue(t, dir, task.partPath(task.Path)+".bak-1712345678901234567")
	}
	a.tasks = append(a.tasks, &Task{ID: "file", Path: "regular", SavedAs: "movie.bak", SaveDir: dir, Status: "completed"})
	a.activePaths = map[string]bool{filepath.Join(dir, "stopping"): true}
	for _, rel := range []string{"movie.bak", "stopping.0123456789abcdef.part", "normal.mp4", ".hidden/old.bak", "@eaDir/info.part", "sample.part.txt"} {
		putResidue(t, dir, rel)
	}
	outside := putResidue(t, t.TempDir(), "other.part")
	if err := os.Symlink(outside, filepath.Join(dir, "symlink.bak")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	// 同名但任务 ID 不同的旧断点，应能在清理页面单独找到。
	putResidue(t, dir, "failed.mp4.ffffffffffffffff.part")
	old := putResidue(t, dir, "Sam's/old.0123456789abcdef.part")
	backup := putResidue(t, dir, "other.part.bak-1712345678901234567")
	generic := putResidue(t, dir, "ordinary.bak")
	putResidue(t, dir, "other.part")
	scan := scanFixtures(t, a)
	if len(scan.Items) != 5 || scan.Protected != 20 || scan.Bytes != 15 {
		t.Fatalf("invalid scan %+v", scan)
	}
	var private, unknown string
	for _, f := range scan.Items {
		if f.Path == "ordinary.bak" && f.Unknown {
			unknown = f.ID
		}
		if strings.HasPrefix(f.Path, "Sam's") && !f.Unknown {
			private = f.ID
		}
	}
	if private == "" || unknown == "" {
		t.Fatal("invalid categories")
	}
	for _, r := range []*httptest.ResponseRecorder{
		submitClean(a, scan, false, false, private),
		submitClean(a, scan, true, false, unknown),
		submitClean(a, scan, true, true, "../other.part"),
		submitClean(a, scan, true, true, private, private),
		callFeature(a, "POST", "residue/clean", `{"path":"ordinary.bak","confirm":true}`),
		callFeature(a, "GET", "residue/clean", ""),
	} {
		if r.Code < 400 {
			t.Fatal(r.Body)
		}
	}
	assertFile(t, old, "abc")
	r := submitClean(a, scan, true, false, private)
	if !strings.Contains(r.Body.String(), `"removed":1`) {
		t.Fatal(r.Body)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("selected orphan still present")
	}
	if r := submitClean(a, scan, true, true, unknown); r.Code != 409 {
		t.Fatal("replayed scan")
	}
	for _, p := range []string{backup, generic, outside, filepath.Join(dir, "movie.bak"), filepath.Join(dir, "stopping.0123456789abcdef.part")} {
		assertFile(t, p, "abc")
	}
}

func TestCleanupRevalidatesAndConfines(t *testing.T) {
	a := newReviewApp(t)
	dir := a.set.SaveDir
	t.Setenv("TRIM_DATA_ACCESSIBLE_PATHS", dir)
	for _, name := range []string{"changed.part", "newTask.part", "replace.part", "sub/exit.bak", "delete.bak"} {
		putResidue(t, dir, name)
	}
	scan := scanFixtures(t, a)
	var ids []string
	for _, f := range scan.Items {
		ids = append(ids, f.ID)
	}
	if len(ids) != 5 {
		t.Fatal(scan)
	}
	if err := os.WriteFile(filepath.Join(dir, "changed.part"), []byte("longer"), 0600); err != nil {
		t.Fatal(err)
	}
	a.tasks = []*Task{{Path: "newTask", SaveDir: dir, Status: "queued"}}
	if err := os.Rename(filepath.Join(dir, "replace.part"), filepath.Join(dir, "retired")); err != nil {
		t.Fatal(err)
	}
	putResidue(t, dir, "replace.part")
	outDir := t.TempDir()
	outside := putResidue(t, outDir, "exit.bak")
	if err := os.Rename(filepath.Join(dir, "sub"), filepath.Join(dir, "orig")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outDir, filepath.Join(dir, "sub")); err != nil {
		t.Fatal(err)
	}
	r := submitClean(a, scan, true, true, ids...)
	if !strings.Contains(r.Body.String(), `"skipped":4`) || !strings.Contains(r.Body.String(), `"removed":1`) {
		t.Fatal(r.Body)
	}
	assertFile(t, outside, "abc")
	assertFile(t, filepath.Join(dir, "changed.part"), "longer")
	for _, name := range []string{"replace.part", "newTask.part", "orig/exit.bak"} {
		assertFile(t, filepath.Join(dir, name), "abc")
	}
}

func TestCleanupRefusesStaleOrUnauthorizedScan(t *testing.T) {
	a := newReviewApp(t)
	dir := a.set.SaveDir
	path := putResidue(t, dir, "stale.bak")
	t.Setenv("TRIM_DATA_ACCESSIBLE_PATHS", dir)
	scan := scanFixtures(t, a)
	a.scan.expires = time.Now().Add(-time.Minute)
	if rec := submitClean(a, scan, true, true, scan.Items[0].ID); rec.Code != 409 {
		t.Fatal(rec.Body)
	}
	scan = scanFixtures(t, a)
	t.Setenv("TRIM_DATA_ACCESSIBLE_PATHS", t.TempDir())
	if rec := submitClean(a, scan, true, true, scan.Items[0].ID); rec.Code < 400 {
		t.Fatal(rec.Body)
	}
	if rec := callFeature(a, "POST", "residue/scan", ""); rec.Code < 400 {
		t.Fatal(rec.Body)
	}
	assertFile(t, path, "abc")
}
