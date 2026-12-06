package search

import (
	"bufio"
	"context"
	"encoding/gob"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"GoPurgeDisk/internal/config"
	"GoPurgeDisk/internal/model"
	"GoPurgeDisk/internal/winapi"
)

type indexEntry struct {
	Name      string
	NameLower string
	Dir       string
	DirLower  string
	Ext       string
	Size      uint64
	ModTime   int64
	IsDir     bool
}

type persistedIndex struct {
	Drives        []string
	LastIndexedAt string
	ElapsedMs     int64
	TotalFiles    int
	TotalDirs     int
	Entries       []indexEntry
}

// Indexer 内存级极速文件索引与检索引擎（模仿 Everything）
type Indexer struct {
	mu            sync.RWMutex
	entries       []indexEntry
	drives        []string
	lastIndexedAt string
	elapsedMs     int64
	totalFiles    int
	totalDirs     int
	indexing      atomic.Bool
	cachePath     string
}

func NewIndexer() *Indexer {
	var cachePath string
	if dir, err := config.GetAppDataDir(); err == nil {
		cachePath = filepath.Join(dir, "file_index.gob")
	}
	idx := &Indexer{cachePath: cachePath}
	// 启动时异步加载上次持久化的本地索引缓存，实现秒开即搜
	go idx.loadCache()
	return idx
}

func (idx *Indexer) Status() model.SearchIndexStatus {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	drivesCopy := make([]string, len(idx.drives))
	copy(drivesCopy, idx.drives)
	return model.SearchIndexStatus{
		Indexed:       len(idx.entries) > 0,
		Indexing:      idx.indexing.Load(),
		TotalItems:    len(idx.entries),
		TotalFiles:    idx.totalFiles,
		TotalDirs:     idx.totalDirs,
		IndexedDrives: drivesCopy,
		LastIndexedAt: idx.lastIndexedAt,
		ElapsedMs:     idx.elapsedMs,
	}
}

// BuildIndex 并发遍历指定盘符/目录并构建内存文件索引
func (idx *Indexer) BuildIndex(ctx context.Context, roots []string, onProgress func(model.SearchIndexProgress)) (model.SearchIndexStatus, error) {
	if !idx.indexing.CompareAndSwap(false, true) {
		return idx.Status(), nil
	}
	defer idx.indexing.Store(false)

	startTime := time.Now()
	if len(roots) == 0 {
		if disks, err := winapi.GetDiskList(); err == nil {
			for _, d := range disks {
				if d.DriveType == "Fixed" {
					roots = append(roots, d.Drive+`\`)
				}
			}
		}
	}

	normalizedRoots := make([]string, 0, len(roots))
	for _, r := range roots {
		r = filepath.Clean(strings.TrimSpace(r))
		if r == "" {
			continue
		}
		if len(r) == 2 && r[1] == ':' {
			r += `\`
		}
		normalizedRoots = append(normalizedRoots, r)
	}

	var count atomic.Int64
	var currentPath atomic.Value
	currentPath.Store("")

	stopProgress := make(chan struct{})
	if onProgress != nil {
		go func() {
			ticker := time.NewTicker(100 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-stopProgress:
					cp, _ := currentPath.Load().(string)
					onProgress(model.SearchIndexProgress{
						CurrentPath:  cp,
						IndexedItems: count.Load(),
						ElapsedMs:    time.Since(startTime).Milliseconds(),
					})
					return
				case <-ticker.C:
					cp, _ := currentPath.Load().(string)
					onProgress(model.SearchIndexProgress{
						CurrentPath:  cp,
						IndexedItems: count.Load(),
						ElapsedMs:    time.Since(startTime).Milliseconds(),
					})
				}
			}
		}()
	}

	// 动态目录工作队列 + 固定 Worker Pool
	var qMu sync.Mutex
	cond := sync.NewCond(&qMu)
	queue := make([]string, 0, 1024)
	active := 0

	for _, r := range normalizedRoots {
		if !winapi.IsReparsePoint(r) {
			if info, err := os.Lstat(r); err == nil && info.IsDir() {
				queue = append(queue, r)
			}
		}
	}

	doneWake := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			qMu.Lock()
			cond.Broadcast()
			qMu.Unlock()
		case <-doneWake:
		}
	}()

	workers := runtime.NumCPU() * 2
	if workers < 4 {
		workers = 4
	}
	if workers > 16 {
		workers = 16
	}

	// 每个 worker 独立写入本地切片，结束时一次性合并，完全消除高并发锁竞争
	perWorkerEntries := make([][]indexEntry, workers)
	var fileCount atomic.Int64
	var dirCount atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)

	for w := 0; w < workers; w++ {
		go func(workerID int) {
			defer wg.Done()
			local := make([]indexEntry, 0, 4096)

			for {
				qMu.Lock()
				for len(queue) == 0 && active > 0 && ctx.Err() == nil {
					cond.Wait()
				}
				if ctx.Err() != nil || (len(queue) == 0 && active == 0) {
					qMu.Unlock()
					perWorkerEntries[workerID] = local
					return
				}
				dir := queue[len(queue)-1]
				queue = queue[:len(queue)-1]
				active++
				qMu.Unlock()

				currentPath.Store(dir)
				dirLower := strings.ToLower(dir)

				entries, err := os.ReadDir(dir)
				if err == nil {
					var subDirs []string
					for _, e := range entries {
						if ctx.Err() != nil {
							break
						}
						name := e.Name()
						fullPath := filepath.Join(dir, name)
						if e.Type()&os.ModeSymlink != 0 || winapi.IsReparsePoint(fullPath) {
							continue
						}

						info, infoErr := e.Info()
						var sz uint64
						var modTime int64
						if infoErr == nil {
							if !e.IsDir() {
								sz = uint64(info.Size())
							}
							modTime = info.ModTime().Unix()
						}

						isDir := e.IsDir()
						ext := ""
						if !isDir {
							ext = strings.ToLower(filepath.Ext(name))
							fileCount.Add(1)
						} else {
							dirCount.Add(1)
							subDirs = append(subDirs, fullPath)
						}

						local = append(local, indexEntry{
							Name:      name,
							NameLower: strings.ToLower(name),
							Dir:       dir,
							DirLower:  dirLower,
							Ext:       ext,
							Size:      sz,
							ModTime:   modTime,
							IsDir:     isDir,
						})
						count.Add(1)
					}

					if len(subDirs) > 0 && ctx.Err() == nil {
						qMu.Lock()
						queue = append(queue, subDirs...)
						cond.Broadcast()
						qMu.Unlock()
					}
				}

				qMu.Lock()
				active--
				if len(queue) == 0 && active == 0 {
					cond.Broadcast()
				}
				qMu.Unlock()
			}
		}(w)
	}

	wg.Wait()
	close(doneWake)
	close(stopProgress)

	totalLen := 0
	for _, s := range perWorkerEntries {
		totalLen += len(s)
	}
	merged := make([]indexEntry, 0, totalLen)
	for _, s := range perWorkerEntries {
		merged = append(merged, s...)
	}

	// 默认预排序：按大小降序，这样默认展示与按大小检索几乎零额外排序开销
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Size > merged[j].Size
	})

	elapsed := time.Since(startTime).Milliseconds()
	nowStr := time.Now().Format("2006-01-02 15:04:05")

	idx.mu.Lock()
	idx.entries = merged
	idx.drives = normalizedRoots
	idx.lastIndexedAt = nowStr
	idx.elapsedMs = elapsed
	idx.totalFiles = int(fileCount.Load())
	idx.totalDirs = int(dirCount.Load())
	idx.mu.Unlock()

	if ctx.Err() == nil {
		go idx.saveCache(persistedIndex{
			Drives:        normalizedRoots,
			LastIndexedAt: nowStr,
			ElapsedMs:     elapsed,
			TotalFiles:    int(fileCount.Load()),
			TotalDirs:     int(dirCount.Load()),
			Entries:       merged,
		})
	}

	return idx.Status(), ctx.Err()
}

// Search 毫秒级内存检索（支持空格多关键词 AND、-排除词、通配符 * ?、按盘符与文件类型过滤）
func (idx *Indexer) Search(req model.FileSearchRequest) model.FileSearchResponse {
	start := time.Now()
	limit := req.Limit
	if limit <= 0 || limit > 2000 {
		limit = 500
	}

	idx.mu.RLock()
	entries := idx.entries
	idx.mu.RUnlock()

	if len(entries) == 0 {
		return model.FileSearchResponse{
			Items:        []model.FileSearchItem{},
			TotalMatched: 0,
			ElapsedMs:    time.Since(start).Milliseconds(),
		}
	}

	// 解析查询词：空格分词，'-' 开头表示排除词，含 '*' 或 '?' 作为通配符
	rawTokens := strings.Fields(strings.TrimSpace(req.Query))
	type queryToken struct {
		text     string
		exclude  bool
		wildcard bool
	}
	tokens := make([]queryToken, 0, len(rawTokens))
	for _, raw := range rawTokens {
		exc := false
		t := raw
		if strings.HasPrefix(t, "-") && len(t) > 1 {
			exc = true
			t = t[1:]
		}
		if !req.CaseSensitive {
			t = strings.ToLower(t)
		}
		tokens = append(tokens, queryToken{
			text:     t,
			exclude:  exc,
			wildcard: strings.ContainsAny(t, "*?"),
		})
	}

	drivePrefix := strings.ToLower(strings.TrimSpace(req.Drive))
	if len(drivePrefix) == 2 && drivePrefix[1] == ':' {
		drivePrefix += `\`
	}

	filterType := strings.ToLower(strings.TrimSpace(req.FilterType))
	if filterType == "" {
		filterType = "all"
	}

	// 判断是否直接复用默认“按大小降序”顺序（零排序极速路径）
	useFastSizeDesc := (req.SortBy == "" || req.SortBy == "size") && (req.SortOrder == "" || req.SortOrder == "desc")

	matched := make([]indexEntry, 0, limit)
	totalMatched := 0

	for i := range entries {
		e := &entries[i]

		// 1. 盘符过滤
		if drivePrefix != "" && !strings.HasPrefix(e.DirLower, drivePrefix) {
			continue
		}

		// 2. 类型过滤
		if !matchFilterType(e, filterType) {
			continue
		}

		// 3. 关键词匹配
		if len(tokens) > 0 {
			ok := true
			for _, tk := range tokens {
				var targetName, targetDir string
				if req.CaseSensitive {
					targetName = e.Name
					targetDir = e.Dir
				} else {
					targetName = e.NameLower
					targetDir = e.DirLower
				}

				var hit bool
				if tk.wildcard {
					hit, _ = filepath.Match(tk.text, targetName)
					if !hit && req.MatchPath {
						hit, _ = filepath.Match("*"+tk.text+"*", targetDir+`\`+targetName)
					}
				} else {
					hit = strings.Contains(targetName, tk.text)
					if !hit && req.MatchPath {
						hit = strings.Contains(targetDir, tk.text)
					}
				}

				if tk.exclude {
					if hit {
						ok = false
						break
					}
				} else if !hit {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
		}

		totalMatched++
		if useFastSizeDesc {
			if len(matched) < limit {
				matched = append(matched, *e)
			}
		} else {
			// 非默认排序时，最多收集前 50,000 条排序截断，避免极端查询（如空查询）拖慢
			if len(matched) < 50000 {
				matched = append(matched, *e)
			}
		}
	}

	if !useFastSizeDesc && len(matched) > 1 {
		asc := req.SortOrder == "asc"
		sort.Slice(matched, func(i, j int) bool {
			switch req.SortBy {
			case "modTime":
				if asc {
					return matched[i].ModTime < matched[j].ModTime
				}
				return matched[i].ModTime > matched[j].ModTime
			case "name":
				if asc {
					return matched[i].NameLower < matched[j].NameLower
				}
				return matched[i].NameLower > matched[j].NameLower
			default: // size asc
				if asc {
					return matched[i].Size < matched[j].Size
				}
				return matched[i].Size > matched[j].Size
			}
		})
		if len(matched) > limit {
			matched = matched[:limit]
		}
	}

	items := make([]model.FileSearchItem, len(matched))
	for i, e := range matched {
		items[i] = model.FileSearchItem{
			Name:    e.Name,
			Dir:     e.Dir,
			Path:    filepath.Join(e.Dir, e.Name),
			Ext:     e.Ext,
			Size:    e.Size,
			ModTime: e.ModTime,
			IsDir:   e.IsDir,
		}
	}

	return model.FileSearchResponse{
		Items:        items,
		TotalMatched: totalMatched,
		ElapsedMs:    time.Since(start).Milliseconds(),
	}
}

func matchFilterType(e *indexEntry, filterType string) bool {
	switch filterType {
	case "all":
		return true
	case "folder":
		return e.IsDir
	case "file":
		return !e.IsDir
	case "video":
		if e.IsDir {
			return false
		}
		switch e.Ext {
		case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm", ".ts", ".m4v":
			return true
		}
		return false
	case "audio":
		if e.IsDir {
			return false
		}
		switch e.Ext {
		case ".mp3", ".flac", ".wav", ".aac", ".ogg", ".m4a", ".wma":
			return true
		}
		return false
	case "image":
		if e.IsDir {
			return false
		}
		switch e.Ext {
		case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg", ".ico", ".psd", ".heic":
			return true
		}
		return false
	case "document":
		if e.IsDir {
			return false
		}
		switch e.Ext {
		case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".md", ".csv", ".json", ".xml", ".yaml", ".yml":
			return true
		}
		return false
	case "archive":
		if e.IsDir {
			return false
		}
		switch e.Ext {
		case ".zip", ".rar", ".7z", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".iso", ".wim":
			return true
		}
		return false
	case "executable":
		if e.IsDir {
			return false
		}
		switch e.Ext {
		case ".exe", ".msi", ".bat", ".cmd", ".ps1", ".com", ".msix":
			return true
		}
		return false
	default:
		return true
	}
}

func (idx *Indexer) saveCache(data persistedIndex) {
	if idx.cachePath == "" {
		return
	}
	tmpPath := idx.cachePath + ".tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return
	}
	bw := bufio.NewWriterSize(f, 256*1024)
	enc := gob.NewEncoder(bw)
	if err := enc.Encode(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return
	}
	_ = bw.Flush()
	_ = f.Close()
	_ = os.Rename(tmpPath, idx.cachePath)
}

func (idx *Indexer) loadCache() {
	if idx.cachePath == "" {
		return
	}
	f, err := os.Open(idx.cachePath)
	if err != nil {
		return
	}
	defer f.Close()

	br := bufio.NewReaderSize(f, 256*1024)
	dec := gob.NewDecoder(br)
	var data persistedIndex
	if err := dec.Decode(&data); err != nil {
		return
	}

	idx.mu.Lock()
	if len(idx.entries) == 0 {
		idx.entries = data.Entries
		idx.drives = data.Drives
		idx.lastIndexedAt = data.LastIndexedAt
		idx.elapsedMs = data.ElapsedMs
		idx.totalFiles = data.TotalFiles
		idx.totalDirs = data.TotalDirs
	}
	idx.mu.Unlock()
}
