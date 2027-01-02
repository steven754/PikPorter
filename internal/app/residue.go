package app

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	maxResidueItems = 2000
	scanLifetime    = 10 * time.Minute
)

var (
	taskPartName = regexp.MustCompile(`\.[0-9a-f]{16}\.part$`)
	backupName   = regexp.MustCompile(`\.part\.bak-[0-9]{18,20}$`)
)

type residueItem struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Kind     string `json:"kind"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
	Unknown  bool   `json:"unknown"`
	file     fs.FileInfo
}

type residueScan struct {
	ID         string        `json:"id"`
	Dir        string        `json:"dir"`
	Items      []residueItem `json:"items"`
	Bytes      int64         `json:"bytes"`
	Protected  int           `json:"protected"`
	Unreadable int           `json:"unreadable"`
	Truncated  bool          `json:"truncated"`
	root       fs.FileInfo
	expires    time.Time
}

// 扫描和清理都从配置中的保存目录重新打开句柄，不接收客户端指定的文件路径。
func openSaveRoot(dir string) (*os.Root, error) {
	roots := accessiblePaths()
	if len(roots) == 0 && !inFnOS() {
		roots = []string{dir}
	}
	for _, allowed := range roots {
		rel, err := filepath.Rel(allowed, dir)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		base, err := os.OpenRoot(allowed)
		if err != nil {
			return nil, err
		}
		defer base.Close()
		root, err := base.OpenRoot(rel)
		if err != nil {
			return nil, err
		}
		info, err := root.Stat(".")
		systemRoot, rootErr := os.Stat("/")
		if err != nil || rootErr != nil || os.SameFile(info, systemRoot) {
			root.Close()
			return nil, errors.New("请选择有效的下载子目录")
		}
		return root, nil
	}
	return nil, errors.New("保存目录未获飞牛授权，请检查授权并重启应用")
}

type protectedFiles struct {
	exact  map[string]bool
	active map[string]bool
}

// 即使任务被暂停、取消或刚删除但下载线程还未退出，也不能清理它的断点。
func (a *App) protectedPathsLocked() protectedFiles {
	paths := make(map[string]bool, len(a.tasks)*3)
	for _, t := range a.tasks {
		if target, ok := taskTargetPath(t.SaveDir, t.Path); ok {
			paths[target] = true
			paths[t.partPath(target)] = true
			paths[target+".part"] = true
		}
		if saved, ok := taskTargetPath(t.SaveDir, t.savedPath()); ok {
			paths[saved] = true
		}
	}
	active := make(map[string]bool, len(a.activePaths))
	for target := range a.activePaths {
		paths[target] = true
		active[target] = true
	}
	return protectedFiles{exact: paths, active: active}
}

func residueKind(name string) (kind string, unknown bool) {
	switch {
	case backupName.MatchString(name):
		return "断点备份", false
	case taskPartName.MatchString(name):
		return "任务断点", false
	case strings.HasSuffix(name, ".part"):
		return "普通 .part", true
	case strings.HasSuffix(name, ".bak"):
		return "普通 .bak", true
	}
	return "", false
}

func protectedResidue(protected protectedFiles, path string) bool {
	paths := protected.exact
	if paths[path] {
		return true
	}
	if backupName.MatchString(path) {
		path = path[:strings.LastIndex(path, ".bak-")]
	} else if strings.HasSuffix(path, ".bak") {
		path = strings.TrimSuffix(path, ".bak")
	}
	if paths[path] || paths[strings.TrimSuffix(path, ".part")] {
		return true
	}
	// 不同 ID 的孤立断点允许单独清理，目标仍在写入或退出时则全部保护。
	if suffix := taskPartName.FindString(path); suffix != "" && protected.active[strings.TrimSuffix(path, suffix)] {
		return true
	}
	return false
}

func (a *App) scanResidue(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	dir, err := normalizeDir(a.set.SaveDir)
	paths := a.protectedPathsLocked()
	a.mu.Unlock()
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	root, err := openSaveRoot(dir)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	defer root.Close()
	info, err := root.Stat(".")
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	appData, _ := os.Stat(a.dataDir)
	if appData != nil && os.SameFile(info, appData) {
		writeErr(w, 400, errors.New("不能扫描应用数据目录"))
		return
	}
	scan := &residueScan{ID: rand.Text(), Dir: dir, root: info, Items: []residueItem{}}
	err = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, walkErr error) error {
		if err := r.Context().Err(); err != nil {
			return err
		}
		if walkErr != nil {
			if rel == "." {
				return walkErr
			}
			scan.Unreadable++
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "@eaDir" || d.Name() == "#recycle" {
				return fs.SkipDir
			}
			if appData != nil {
				// 不能用 d.Info()：os.Root 嵌套打开后 root.FS() 的 Info 路径拼接有误，
				// 保存目录在授权目录下时会对每个文件报不存在。直接经 root 句柄 Lstat。
				fi, err := root.Lstat(rel)
				if err != nil {
					scan.Unreadable++
					return fs.SkipDir
				}
				if os.SameFile(fi, appData) {
					return fs.SkipDir
				}
			}
			return nil
		}
		kind, unknown := residueKind(d.Name())
		if kind == "" {
			return nil
		}
		if protectedResidue(paths, filepath.Join(dir, rel)) {
			scan.Protected++
			return nil
		}
		fi, err := root.Lstat(rel)
		if err != nil {
			scan.Unreadable++
			return nil
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		if len(scan.Items) >= maxResidueItems {
			scan.Truncated = true
			return fs.SkipAll
		}
		scan.Items = append(scan.Items, residueItem{ID: rand.Text(), Path: rel, Kind: kind, Size: fi.Size(), Modified: fi.ModTime().Unix(), Unknown: unknown, file: fi})
		scan.Bytes += fi.Size()
		return nil
	})
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	scan.expires = time.Now().Add(scanLifetime)
	a.mu.Lock()
	a.scan = scan
	a.mu.Unlock()
	writeJSON(w, scan)
}

// 父目录使用受限句柄，文件在两次操作之间被替换、写入或重新关联任务时跳过。
func removeScanned(root *os.Root, item residueItem) bool {
	parent, err := root.OpenRoot(filepath.Dir(item.Path))
	if err != nil {
		return false
	}
	defer parent.Close()
	name := filepath.Base(item.Path)
	fi, err := parent.Lstat(name)
	if err != nil || !fi.Mode().IsRegular() || !os.SameFile(fi, item.file) || fi.Size() != item.Size || !fi.ModTime().Equal(item.file.ModTime()) {
		return false
	}
	return parent.Remove(name) == nil
}

func (a *App) cleanResidue(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Scan           string   `json:"scan"`
		IDs            []string `json:"ids"`
		Confirm        bool     `json:"confirm"`
		IncludeUnknown bool     `json:"includeUnknown"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil || !in.Confirm || len(in.IDs) == 0 || len(in.IDs) > maxResidueItems {
		writeErr(w, 400, errors.New("请勾选要清理的文件并确认"))
		return
	}
	a.mu.Lock()
	scan := a.scan
	dir, _ := normalizeDir(a.set.SaveDir)
	a.mu.Unlock()
	if scan == nil || in.Scan != scan.ID || time.Now().After(scan.expires) || dir != scan.Dir {
		writeErr(w, 409, errors.New("扫描结果已失效，请重新扫描"))
		return
	}
	byID := make(map[string]residueItem, len(scan.Items))
	for _, item := range scan.Items {
		byID[item.ID] = item
	}
	items := make([]residueItem, 0, len(in.IDs))
	for _, id := range in.IDs {
		item, ok := byID[id]
		if !ok || (item.Unknown && !in.IncludeUnknown) {
			writeErr(w, 400, errors.New("选择无效或包含未经确认的普通文件"))
			return
		}
		delete(byID, id)
		items = append(items, item)
	}
	root, err := openSaveRoot(dir)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	defer root.Close()
	if current, err := root.Stat("."); err != nil || !os.SameFile(current, scan.root) {
		writeErr(w, 409, errors.New("保存目录已变化，请重新扫描"))
		return
	}
	removed := 0
	var bytes int64
	// 分组复核关联关系，长列表不持续占用下载队列锁。每份扫描结果只能使用一次。
	for offset := 0; offset < len(items); offset += 32 {
		a.mu.Lock()
		if offset == 0 {
			if a.scan != scan {
				a.mu.Unlock()
				writeErr(w, 409, errors.New("请重新扫描后再清理"))
				return
			}
			a.scan = nil
		}
		if current, _ := normalizeDir(a.set.SaveDir); current != dir || r.Context().Err() != nil {
			a.mu.Unlock()
			break
		}
		paths := a.protectedPathsLocked()
		for _, item := range items[offset:min(offset+32, len(items))] {
			if !protectedResidue(paths, filepath.Join(dir, item.Path)) && removeScanned(root, item) {
				removed++
				bytes += item.Size
			}
		}
		a.mu.Unlock()
	}
	writeJSON(w, map[string]any{"removed": removed, "bytes": bytes, "skipped": len(items) - removed})
}
