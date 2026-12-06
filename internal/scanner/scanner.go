package scanner

import (
	"container/heap"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"GoPurgeDisk/internal/cleaner"
	"GoPurgeDisk/internal/config"
	"GoPurgeDisk/internal/model"
	"GoPurgeDisk/internal/winapi"
	"github.com/cespare/xxhash/v2"
)

type ProgressFunc func(p model.ScanProgress)

// progressTracker 后端 100ms 节流进度推送器
type progressTracker struct {
	taskID       string
	taskType     string
	startTime    time.Time
	scannedFiles atomic.Int64
	matchedFiles atomic.Int64
	matchedBytes atomic.Uint64
	currentPath  atomic.Value
	phase        atomic.Value
	onProgress   ProgressFunc
	stopCh       chan struct{}
	once         sync.Once
}

func newProgressTracker(taskID, taskType string, onProgress ProgressFunc) *progressTracker {
	pt := &progressTracker{
		taskID:     taskID,
		taskType:   taskType,
		startTime:  time.Now(),
		onProgress: onProgress,
		stopCh:     make(chan struct{}),
	}
	pt.currentPath.Store("")
	pt.phase.Store("")
	if onProgress != nil {
		go pt.loop()
	}
	return pt
}

func (pt *progressTracker) loop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-pt.stopCh:
			pt.emit()
			return
		case <-ticker.C:
			pt.emit()
		}
	}
}

func (pt *progressTracker) emit() {
	if pt.onProgress == nil {
		return
	}
	cp, _ := pt.currentPath.Load().(string)
	ph, _ := pt.phase.Load().(string)
	pt.onProgress(model.ScanProgress{
		TaskID:       pt.taskID,
		TaskType:     pt.taskType,
		Phase:        ph,
		CurrentPath:  cp,
		ScannedFiles: pt.scannedFiles.Load(),
		MatchedFiles: pt.matchedFiles.Load(),
		MatchedBytes: pt.matchedBytes.Load(),
		ElapsedMs:    time.Since(pt.startTime).Milliseconds(),
	})
}

func (pt *progressTracker) setPath(p string) {
	pt.currentPath.Store(p)
}

func (pt *progressTracker) setPhase(ph string) {
	pt.phase.Store(ph)
}

func (pt *progressTracker) stop() {
	pt.once.Do(func() {
		close(pt.stopCh)
	})
}

func workerCount() int {
	n := runtime.NumCPU() * 2
	if n < 4 {
		n = 4
	}
	if n > 16 {
		n = 16
	}
	return n
}

// walkConcurrent 使用 os.ReadDir + 固定大小 Goroutine Worker Pool 并发遍历目录，自动跳过重解析点
func walkConcurrent(ctx context.Context, roots []string, onFile func(path string, info os.FileInfo), tracker *progressTracker) {
	var wg sync.WaitGroup
	// 使用动态队列避免深层目录遍历时阻塞 channel 死锁
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	var queue []string
	var active int

	for _, r := range roots {
		r = filepath.Clean(r)
		if r == "" {
			continue
		}
		if winapi.IsReparsePoint(r) {
			continue
		}
		if info, err := os.Lstat(r); err == nil && info.IsDir() {
			queue = append(queue, r)
		}
	}
	if len(queue) == 0 {
		return
	}

	// 监听 context 取消，唤醒等待中的 worker
	doneWake := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			mu.Lock()
			cond.Broadcast()
			mu.Unlock()
		case <-doneWake:
		}
	}()
	defer close(doneWake)

	workers := workerCount()
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				for len(queue) == 0 && active > 0 && ctx.Err() == nil {
					cond.Wait()
				}
				if ctx.Err() != nil || (len(queue) == 0 && active == 0) {
					mu.Unlock()
					return
				}
				dir := queue[len(queue)-1]
				queue = queue[:len(queue)-1]
				active++
				mu.Unlock()

				if tracker != nil {
					tracker.setPath(dir)
				}

				entries, err := os.ReadDir(dir)
				if err == nil {
					var subDirs []string
					for _, entry := range entries {
						if ctx.Err() != nil {
							break
						}
						fullPath := filepath.Join(dir, entry.Name())
						// 严格跳过符号链接与 NTFS 重解析点，防止死循环与体积重复统计
						if entry.Type()&os.ModeSymlink != 0 || winapi.IsReparsePoint(fullPath) {
							continue
						}
						if entry.IsDir() {
							subDirs = append(subDirs, fullPath)
							continue
						}
						info, infoErr := entry.Info()
						if infoErr != nil {
							continue
						}
						if tracker != nil {
							tracker.scannedFiles.Add(1)
						}
						onFile(fullPath, info)
					}

					if len(subDirs) > 0 && ctx.Err() == nil {
						mu.Lock()
						queue = append(queue, subDirs...)
						cond.Broadcast()
						mu.Unlock()
					}
				}

				mu.Lock()
				active--
				if len(queue) == 0 && active == 0 {
					cond.Broadcast()
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
}

// ScanJunk 按规则引擎并发扫描系统、浏览器与开发者垃圾文件
func ScanJunk(ctx context.Context, taskID string, rules []model.CleanRule, userWhitelist []string, onProgress ProgressFunc) ([]model.JunkCategoryResult, error) {
	tracker := newProgressTracker(taskID, "junk", onProgress)
	defer tracker.stop()

	results := make([]model.JunkCategoryResult, 0, len(rules))

	for _, rule := range rules {
		if ctx.Err() != nil {
			return results, ctx.Err()
		}

		catRes := model.JunkCategoryResult{
			RuleID:        rule.ID,
			Category:      rule.Category,
			Name:          rule.Name,
			Description:   rule.Description,
			RiskLevel:     rule.RiskLevel,
			RequireAdmin:  rule.RequireAdmin,
			SpecialAction: rule.SpecialAction,
			Items:         []model.JunkItem{},
		}

		// 特殊规则：回收站直接调用 Win32 SHQueryRecycleBinW
		if rule.SpecialAction == "recycle_bin" {
			tracker.setPath("Windows 回收站")
			numItems, totalBytes, err := winapi.QueryRecycleBin()
			if err == nil && (numItems > 0 || totalBytes > 0) {
				catRes.FileCount = numItems
				catRes.TotalBytes = totalBytes
				tracker.matchedFiles.Add(numItems)
				tracker.matchedBytes.Add(totalBytes)
			}
			results = append(results, catRes)
			continue
		}

		// 特殊规则：Windows Update 缓存检测 wuauserv 服务状态
		if rule.SpecialAction == "wuauserv_check" {
			if running, err := winapi.IsServiceRunning("wuauserv"); err == nil && running {
				catRes.Warning = "检测到 Windows Update (wuauserv) 服务正在运行，部分正在下载的更新文件可能被占用跳过"
			}
		}

		// 解析实际待扫描目录
		var scanRoots []string
		if rule.SpecialAction == "browser_profile" {
			scanRoots = resolveBrowserCacheDirs(rule)
		} else {
			for _, rawPath := range rule.Paths {
				expanded := config.ExpandEnvPath(rawPath)
				if expanded != "" {
					scanRoots = append(scanRoots, expanded)
				}
			}
		}

		if len(scanRoots) > 0 {
			var mu sync.Mutex
			walkConcurrent(ctx, scanRoots, func(path string, info os.FileInfo) {
				// 规则匹配（非 browser_profile 时检查 patterns 与 exclude_patterns）
				if rule.SpecialAction != "browser_profile" && !matchRuleFile(info.Name(), rule.Patterns, rule.ExcludePatterns) {
					return
				}
				// 白名单保护检查
				if protected, _ := cleaner.IsProtectedPath(path, userWhitelist); protected {
					return
				}

				sz := uint64(info.Size())
				tracker.matchedFiles.Add(1)
				tracker.matchedBytes.Add(sz)

				mu.Lock()
				catRes.FileCount++
				catRes.TotalBytes += sz
				catRes.Items = append(catRes.Items, model.JunkItem{
					Path:     path,
					Size:     sz,
					ModTime:  info.ModTime().Unix(),
					RuleID:   rule.ID,
					Category: rule.Category,
				})
				mu.Unlock()
			}, tracker)
		}

		// 按大小降序，方便前端优先查看大垃圾文件
		sort.Slice(catRes.Items, func(i, j int) bool {
			return catRes.Items[i].Size > catRes.Items[j].Size
		})

		results = append(results, catRes)
	}

	return results, ctx.Err()
}

func resolveBrowserCacheDirs(rule model.CleanRule) []string {
	var dirs []string
	for _, rawBase := range rule.Paths {
		base := config.ExpandEnvPath(rawBase)
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			profileDir := filepath.Join(base, entry.Name())
			for _, sub := range rule.Patterns {
				candidate := filepath.Join(profileDir, sub)
				if info, err := os.Stat(candidate); err == nil && info.IsDir() {
					dirs = append(dirs, candidate)
				}
			}
		}
	}
	return dirs
}

func matchRuleFile(name string, patterns, excludes []string) bool {
	lowerName := strings.ToLower(name)
	for _, ex := range excludes {
		if ok, _ := filepath.Match(strings.ToLower(ex), lowerName); ok {
			return false
		}
	}
	if len(patterns) == 0 {
		return true
	}
	for _, pat := range patterns {
		if pat == "*" {
			return true
		}
		if ok, _ := filepath.Match(strings.ToLower(pat), lowerName); ok {
			return true
		}
	}
	return false
}

type rankedFileMinHeap []model.RankedFileItem

func (h rankedFileMinHeap) Len() int           { return len(h) }
func (h rankedFileMinHeap) Less(i, j int) bool { return h[i].Size < h[j].Size }
func (h rankedFileMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *rankedFileMinHeap) Push(x any)        { *h = append(*h, x.(model.RankedFileItem)) }
func (h *rankedFileMinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

type extAccum struct {
	bytes uint64
	count int64
}

// AnalyzeDisk 扫描目标盘符或目录，同时构建：目录树（树查看 + Treemap）、Top 5000 文件大小排行（文件查看）、扩展名占用统计
func AnalyzeDisk(ctx context.Context, taskID, rootPath string, onProgress ProgressFunc) (*model.DiskAnalysisResult, error) {
	startTime := time.Now()
	tracker := newProgressTracker(taskID, "analyze", onProgress)
	defer tracker.stop()

	rootPath = filepath.Clean(rootPath)
	if len(rootPath) == 2 && rootPath[1] == ':' {
		rootPath += `\`
	}

	const maxTopFiles = 5000
	var statsMu sync.Mutex
	topHeap := &rankedFileMinHeap{}
	heap.Init(topHeap)
	extMap := make(map[string]*extAccum, 128)
	var totalDirs atomic.Int64

	recordFile := func(name, fullPath string, sz uint64, modTime int64) {
		ext := strings.ToLower(filepath.Ext(name))
		if ext == "" {
			ext = "(无扩展名)"
		}
		statsMu.Lock()
		acc := extMap[ext]
		if acc == nil {
			acc = &extAccum{}
			extMap[ext] = acc
		}
		acc.bytes += sz
		acc.count++

		if topHeap.Len() < maxTopFiles {
			heap.Push(topHeap, model.RankedFileItem{
				Name:    name,
				Path:    fullPath,
				Ext:     ext,
				Size:    sz,
				ModTime: modTime,
			})
		} else if sz > (*topHeap)[0].Size {
			(*topHeap)[0] = model.RankedFileItem{
				Name:    name,
				Path:    fullPath,
				Ext:     ext,
				Size:    sz,
				ModTime: modTime,
			}
			heap.Fix(topHeap, 0)
		}
		statsMu.Unlock()
	}

	rootNode := &model.FileNode{
		Name:  rootPath,
		Path:  rootPath,
		IsDir: true,
	}

	// 并发控制信号量
	sem := make(chan struct{}, workerCount())
	var build func(dirPath string, depth int) *model.FileNode
	build = func(dirPath string, depth int) *model.FileNode {
		if ctx.Err() != nil {
			return nil
		}
		tracker.setPath(dirPath)

		var dirModTime int64
		if st, err := os.Lstat(dirPath); err == nil {
			dirModTime = st.ModTime().Unix()
		}

		node := &model.FileNode{
			Name:    filepath.Base(dirPath),
			Path:    dirPath,
			IsDir:   true,
			ModTime: dirModTime,
		}
		if node.Name == "" || node.Name == `\` || node.Name == "." {
			node.Name = dirPath
		}

		entries, err := os.ReadDir(dirPath)
		if err != nil {
			return node
		}

		var mu sync.Mutex
		var wg sync.WaitGroup
		var directFiles []*model.FileNode

		for _, entry := range entries {
			if ctx.Err() != nil {
				break
			}
			fullPath := filepath.Join(dirPath, entry.Name())
			if entry.Type()&os.ModeSymlink != 0 || winapi.IsReparsePoint(fullPath) {
				continue
			}

			if entry.IsDir() {
				totalDirs.Add(1)
				// 顶层与次层尝试并发，深层直接在当前 goroutine 递归避免 goroutine 膨胀
				if depth < 2 {
					select {
					case sem <- struct{}{}:
						wg.Add(1)
						go func(p string) {
							defer wg.Done()
							defer func() { <-sem }()
							child := build(p, depth+1)
							if child != nil {
								mu.Lock()
								node.DirCount += 1 + child.DirCount
								node.FileCount += child.FileCount
								node.Size += child.Size
								if child.Size > 0 || child.FileCount > 0 {
									node.Children = append(node.Children, child)
								}
								mu.Unlock()
							}
						}(fullPath)
						continue
					default:
					}
				}
				child := build(fullPath, depth+1)
				if child != nil {
					mu.Lock()
					node.DirCount += 1 + child.DirCount
					node.FileCount += child.FileCount
					node.Size += child.Size
					if child.Size > 0 || child.FileCount > 0 {
						node.Children = append(node.Children, child)
					}
					mu.Unlock()
				}
			} else {
				info, infoErr := entry.Info()
				if infoErr != nil {
					continue
				}
				sz := uint64(info.Size())
				modTime := info.ModTime().Unix()
				tracker.scannedFiles.Add(1)
				tracker.matchedFiles.Add(1)
				tracker.matchedBytes.Add(sz)

				recordFile(entry.Name(), fullPath, sz, modTime)

				mu.Lock()
				node.Size += sz
				node.FileCount++
				directFiles = append(directFiles, &model.FileNode{
					Name:      entry.Name(),
					Path:      fullPath,
					Size:      sz,
					IsDir:     false,
					FileCount: 1,
					ModTime:   modTime,
				})
				mu.Unlock()
			}
		}

		wg.Wait()

		node.Children = append(node.Children, directFiles...)
		// 按大小降序排列子节点，保证树查看和 Treemap 始终优先展示最大项
		sort.Slice(node.Children, func(i, j int) bool {
			return node.Children[i].Size > node.Children[j].Size
		})
		const maxChildren = 80
		if len(node.Children) > maxChildren {
			var otherSize uint64
			var otherFiles int64
			var otherDirs int64
			for _, c := range node.Children[maxChildren:] {
				otherSize += c.Size
				otherFiles += c.FileCount
				otherDirs += c.DirCount
				if c.IsDir {
					otherDirs++
				}
			}
			kept := make([]*model.FileNode, maxChildren, maxChildren+1)
			copy(kept, node.Children[:maxChildren])
			if otherSize > 0 {
				kept = append(kept, &model.FileNode{
					Name:      fmt.Sprintf("<其他 %d 项>", len(node.Children)-maxChildren),
					Path:      dirPath,
					Size:      otherSize,
					IsDir:     false,
					FileCount: otherFiles,
					DirCount:  otherDirs,
				})
			}
			node.Children = kept
		}
		if depth >= 6 {
			node.Children = nil
		}
		return node
	}

	built := build(rootPath, 0)
	if built != nil {
		rootNode = built
		rootNode.Name = rootPath
	}

	totalBytes := rootNode.Size

	// 整理 TopFiles（按大小降序）
	topFiles := make([]model.RankedFileItem, topHeap.Len())
	for i := len(topFiles) - 1; i >= 0; i-- {
		item := heap.Pop(topHeap).(model.RankedFileItem)
		if totalBytes > 0 {
			item.Percent = float64(item.Size) / float64(totalBytes) * 100.0
		}
		topFiles[i] = item
	}

	// 整理 ExtStats（按总大小降序，保留前 100 个扩展名）
	extStats := make([]model.ExtStat, 0, len(extMap))
	for ext, acc := range extMap {
		pct := 0.0
		if totalBytes > 0 {
			pct = float64(acc.bytes) / float64(totalBytes) * 100.0
		}
		extStats = append(extStats, model.ExtStat{
			Ext:        ext,
			TotalBytes: acc.bytes,
			FileCount:  acc.count,
			Percent:    pct,
		})
	}
	sort.Slice(extStats, func(i, j int) bool {
		return extStats[i].TotalBytes > extStats[j].TotalBytes
	})
	if len(extStats) > 100 {
		extStats = extStats[:100]
	}

	return &model.DiskAnalysisResult{
		Root:       rootNode,
		TopFiles:   topFiles,
		ExtStats:   extStats,
		TotalFiles: rootNode.FileCount,
		TotalDirs:  totalDirs.Load(),
		TotalBytes: totalBytes,
		ElapsedMs:  time.Since(startTime).Milliseconds(),
	}, ctx.Err()
}

// ScanLargeFiles 并发扫描大于 minSizeBytes 的大文件（默认 100MB）
func ScanLargeFiles(ctx context.Context, taskID, rootPath string, minSizeBytes uint64, onProgress ProgressFunc) ([]model.LargeFileItem, error) {
	if minSizeBytes == 0 {
		minSizeBytes = 100 * 1024 * 1024
	}
	tracker := newProgressTracker(taskID, "large", onProgress)
	defer tracker.stop()

	rootPath = filepath.Clean(rootPath)
	if len(rootPath) == 2 && rootPath[1] == ':' {
		rootPath += `\`
	}

	var mu sync.Mutex
	var items []model.LargeFileItem

	walkConcurrent(ctx, []string{rootPath}, func(path string, info os.FileInfo) {
		sz := uint64(info.Size())
		if sz < minSizeBytes {
			return
		}
		tracker.matchedFiles.Add(1)
		tracker.matchedBytes.Add(sz)

		ext := strings.ToLower(filepath.Ext(info.Name()))
		mu.Lock()
		items = append(items, model.LargeFileItem{
			Path:     path,
			Name:     info.Name(),
			Ext:      ext,
			Category: classifyFileExt(ext),
			Size:     sz,
			ModTime:  info.ModTime().Unix(),
		})
		mu.Unlock()
	}, tracker)

	sort.Slice(items, func(i, j int) bool {
		return items[i].Size > items[j].Size
	})
	return items, ctx.Err()
}

func classifyFileExt(ext string) string {
	switch ext {
	case ".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm", ".ts":
		return "video"
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz":
		return "archive"
	case ".iso", ".img", ".vhd", ".vhdx", ".vmdk", ".wim", ".esd":
		return "image"
	case ".exe", ".msi", ".msix", ".apk", ".dmg":
		return "installer"
	case ".log", ".dmp", ".tmp", ".bak", ".etl":
		return "log"
	case ".pdf", ".psd", ".ai", ".pptx", ".docx", ".xlsx", ".db", ".sqlite":
		return "document"
	default:
		return "other"
	}
}

type fileMeta struct {
	path    string
	name    string
	size    uint64
	modTime int64
}

// ScanDuplicates 三阶段漏斗重复文件检测（大小分组 -> 首尾 4KB xxHash64 -> 全量 SHA-256）
func ScanDuplicates(ctx context.Context, taskID, rootPath string, minSizeBytes uint64, onProgress ProgressFunc) ([]model.DuplicateGroup, error) {
	if minSizeBytes == 0 {
		minSizeBytes = 1024 * 1024 // 默认跳过 < 1MB 的零碎小文件
	}
	tracker := newProgressTracker(taskID, "duplicate", onProgress)
	defer tracker.stop()

	rootPath = filepath.Clean(rootPath)
	if len(rootPath) == 2 && rootPath[1] == ':' {
		rootPath += `\`
	}

	// 阶段一：按文件大小分组
	tracker.setPhase("阶段 1/3：按文件大小分组")
	var mu sync.Mutex
	bySize := make(map[uint64][]fileMeta)

	walkConcurrent(ctx, []string{rootPath}, func(path string, info os.FileInfo) {
		sz := uint64(info.Size())
		if sz < minSizeBytes {
			return
		}
		mu.Lock()
		bySize[sz] = append(bySize[sz], fileMeta{
			path:    path,
			name:    info.Name(),
			size:    sz,
			modTime: info.ModTime().Unix(),
		})
		mu.Unlock()
	}, tracker)

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	var sizeCandidates []fileMeta
	for _, group := range bySize {
		if len(group) >= 2 {
			sizeCandidates = append(sizeCandidates, group...)
		}
	}
	if len(sizeCandidates) == 0 {
		return []model.DuplicateGroup{}, nil
	}

	// 阶段二：首尾 4KB 快速哈希 (xxHash64)
	tracker.setPhase("阶段 2/3：首尾 4KB 快速哈希 (xxHash64)")
	type fastKey struct {
		size uint64
		hash uint64
	}
	byFastHash := make(map[fastKey][]fileMeta)
	var fastMu sync.Mutex

	runPool(ctx, sizeCandidates, func(f fileMeta) {
		tracker.setPath(f.path)
		h, err := quickXXHash64(f.path, f.size)
		if err != nil {
			return
		}
		k := fastKey{size: f.size, hash: h}
		fastMu.Lock()
		byFastHash[k] = append(byFastHash[k], f)
		fastMu.Unlock()
	})

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	var hashCandidates []fileMeta
	for _, group := range byFastHash {
		if len(group) >= 2 {
			hashCandidates = append(hashCandidates, group...)
		}
	}
	if len(hashCandidates) == 0 {
		return []model.DuplicateGroup{}, nil
	}

	// 阶段三：全量 SHA-256 精确校验
	tracker.setPhase("阶段 3/3：全量 SHA-256 精确校验")
	byFullHash := make(map[string][]fileMeta)
	var fullMu sync.Mutex

	runPool(ctx, hashCandidates, func(f fileMeta) {
		tracker.setPath(f.path)
		h, err := fullSHA256(ctx, f.path)
		if err != nil {
			return
		}
		fullMu.Lock()
		byFullHash[h] = append(byFullHash[h], f)
		fullMu.Unlock()
	})

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	var groups []model.DuplicateGroup
	for hashHex, list := range byFullHash {
		if len(list) < 2 {
			continue
		}
		// 按修改时间降序，智能保留最新一份
		sort.Slice(list, func(i, j int) bool {
			return list[i].modTime > list[j].modTime
		})
		files := make([]model.DuplicateFile, 0, len(list))
		for idx, f := range list {
			files = append(files, model.DuplicateFile{
				Path:            f.path,
				Name:            f.name,
				Size:            f.size,
				ModTime:         f.modTime,
				RecommendedKeep: idx == 0,
			})
		}
		sz := list[0].size
		reclaimable := sz * uint64(len(list)-1)
		tracker.matchedFiles.Add(int64(len(list) - 1))
		tracker.matchedBytes.Add(reclaimable)

		groups = append(groups, model.DuplicateGroup{
			Hash:             hashHex,
			Size:             sz,
			Count:            len(list),
			TotalBytes:       sz * uint64(len(list)),
			ReclaimableBytes: reclaimable,
			Files:            files,
		})
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].ReclaimableBytes > groups[j].ReclaimableBytes
	})
	return groups, nil
}

func runPool[T any](ctx context.Context, items []T, fn func(T)) {
	ch := make(chan T, workerCount()*2)
	var wg sync.WaitGroup
	workers := workerCount()
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for item := range ch {
				if ctx.Err() != nil {
					return
				}
				fn(item)
			}
		}()
	}
	for _, it := range items {
		if ctx.Err() != nil {
			break
		}
		ch <- it
	}
	close(ch)
	wg.Wait()
}

const sampleChunkSize = 4096

func quickXXHash64(path string, size uint64) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	h := xxhash.New()
	buf := make([]byte, sampleChunkSize)

	// 读取头部 4KB
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return 0, err
	}
	_, _ = h.Write(buf[:n])

	// 若文件大于 4KB，再读取尾部 4KB
	if size > sampleChunkSize {
		offset := int64(size) - sampleChunkSize
		if offset < 0 {
			offset = 0
		}
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return 0, err
		}
		n2, err := io.ReadFull(f, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return 0, err
		}
		_, _ = h.Write(buf[:n2])
	}

	return h.Sum64(), nil
}

func fullSHA256(ctx context.Context, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	buf := make([]byte, 64*1024)
	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, err := f.Read(buf)
		if n > 0 {
			_, _ = h.Write(buf[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
