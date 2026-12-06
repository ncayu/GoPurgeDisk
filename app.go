package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"GoPurgeDisk/internal/cleaner"
	"GoPurgeDisk/internal/config"
	"GoPurgeDisk/internal/model"
	"GoPurgeDisk/internal/scanner"
	"GoPurgeDisk/internal/search"
	"GoPurgeDisk/internal/store"
	"GoPurgeDisk/internal/winapi"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// AppVersion 应用版本号（可通过 -ldflags "-X main.AppVersion=x.y.z" 在打包时动态注入）
var AppVersion = "2.0.1"

type App struct {
	ctx     context.Context
	store   *store.Store
	cleaner *cleaner.Cleaner
	indexer *search.Indexer

	mu       sync.Mutex
	tasks    map[string]context.CancelFunc
	taskSeq  atomic.Uint64
	rules    []model.CleanRule
}

func NewApp() *App {
	return &App{
		tasks: make(map[string]context.CancelFunc),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	s, err := store.Open()
	if err == nil {
		a.store = s
	}
	a.cleaner = cleaner.New(a.store)
	a.indexer = search.NewIndexer()

	if rules, err := config.LoadRules(); err == nil {
		a.rules = rules
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	for id, cancel := range a.tasks {
		cancel()
		delete(a.tasks, id)
	}
	a.mu.Unlock()

	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) newTask(prefix string) (string, context.Context) {
	seq := a.taskSeq.Add(1)
	taskID := fmt.Sprintf("%s-%d", prefix, seq)
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	taskCtx, cancel := context.WithCancel(baseCtx)

	a.mu.Lock()
	a.tasks[taskID] = cancel
	a.mu.Unlock()
	return taskID, taskCtx
}

func (a *App) finishTask(taskID string) {
	a.mu.Lock()
	if cancel, ok := a.tasks[taskID]; ok {
		cancel()
		delete(a.tasks, taskID)
	}
	a.mu.Unlock()
}

// CancelTask 取消正在进行的扫描或清理任务
func (a *App) CancelTask(taskID string) error {
	a.mu.Lock()
	cancel, ok := a.tasks[taskID]
	if ok {
		cancel()
		delete(a.tasks, taskID)
	}
	a.mu.Unlock()
	return nil
}

// GetDiskList 获取本机所有逻辑磁盘分区概览
func (a *App) GetDiskList() ([]model.DiskInfo, error) {
	return winapi.GetDiskList()
}

// GetDashboardStats 获取仪表盘累计释放空间、清理次数与管理员权限状态
func (a *App) GetDashboardStats() (model.DashboardStats, error) {
	stats := model.DashboardStats{
		IsAdmin: winapi.IsAdmin(),
	}
	if a.store != nil {
		freed, count, lastAt, err := a.store.GetDashboardStats()
		if err != nil {
			return stats, err
		}
		stats.TotalFreedBytes = freed
		stats.TotalCleanCount = count
		stats.LastCleanAt = lastAt
	}
	return stats, nil
}

// GetRules 返回所有内置垃圾清理规则
func (a *App) GetRules() []model.CleanRule {
	if len(a.rules) == 0 {
		if rules, err := config.LoadRules(); err == nil {
			a.rules = rules
		}
	}
	return a.rules
}

// StartJunkScan 启动异步垃圾扫描，返回 taskID，通过 scan:progress / scan:completed 推送结果
func (a *App) StartJunkScan(ruleIDs []string) (string, error) {
	allRules := a.GetRules()
	var selected []model.CleanRule
	if len(ruleIDs) == 0 {
		selected = allRules
	} else {
		want := make(map[string]bool, len(ruleIDs))
		for _, id := range ruleIDs {
			want[id] = true
		}
		for _, r := range allRules {
			if want[r.ID] {
				selected = append(selected, r)
			}
		}
	}

	var userWhitelist []string
	if a.store != nil {
		if items, err := a.store.ListWhitelist(); err == nil {
			for _, it := range items {
				userWhitelist = append(userWhitelist, it.Path)
			}
		}
	}

	taskID, taskCtx := a.newTask("junk")
	go func() {
		defer a.finishTask(taskID)
		results, err := scanner.ScanJunk(taskCtx, taskID, selected, userWhitelist, func(p model.ScanProgress) {
			runtime.EventsEmit(a.ctx, "scan:progress", p)
		})
		payload := map[string]any{
			"taskId":    taskID,
			"taskType":  "junk",
			"cancelled": err != nil && taskCtx.Err() != nil,
			"results":   results,
		}
		if err != nil && taskCtx.Err() == nil {
			payload["error"] = err.Error()
		}
		runtime.EventsEmit(a.ctx, "scan:completed", payload)
	}()

	return taskID, nil
}

// StartDiskAnalysis 启动磁盘/目录空间分析，返回目录树、文件大小排行与扩展名统计
func (a *App) StartDiskAnalysis(rootPath string) (string, error) {
	if rootPath == "" {
		return "", fmt.Errorf("请先选择要分析的磁盘或目录")
	}
	taskID, taskCtx := a.newTask("analyze")
	go func() {
		defer a.finishTask(taskID)
		analysis, err := scanner.AnalyzeDisk(taskCtx, taskID, rootPath, func(p model.ScanProgress) {
			runtime.EventsEmit(a.ctx, "scan:progress", p)
		})
		payload := map[string]any{
			"taskId":    taskID,
			"taskType":  "analyze",
			"cancelled": err != nil && taskCtx.Err() != nil,
			"analysis":  analysis,
		}
		if analysis != nil {
			payload["tree"] = analysis.Root
		}
		if err != nil && taskCtx.Err() == nil {
			payload["error"] = err.Error()
		}
		runtime.EventsEmit(a.ctx, "scan:completed", payload)
	}()
	return taskID, nil
}

// StartLargeFileScan 启动大文件扫描（minSizeMB 默认 100MB）
func (a *App) StartLargeFileScan(rootPath string, minSizeMB uint64) (string, error) {
	if rootPath == "" {
		return "", fmt.Errorf("请先选择要扫描的磁盘或目录")
	}
	if minSizeMB == 0 {
		minSizeMB = 100
	}
	taskID, taskCtx := a.newTask("large")
	go func() {
		defer a.finishTask(taskID)
		items, err := scanner.ScanLargeFiles(taskCtx, taskID, rootPath, minSizeMB*1024*1024, func(p model.ScanProgress) {
			runtime.EventsEmit(a.ctx, "scan:progress", p)
		})
		payload := map[string]any{
			"taskId":    taskID,
			"taskType":  "large",
			"cancelled": err != nil && taskCtx.Err() != nil,
			"items":     items,
		}
		if err != nil && taskCtx.Err() == nil {
			payload["error"] = err.Error()
		}
		runtime.EventsEmit(a.ctx, "scan:completed", payload)
	}()
	return taskID, nil
}

// StartDuplicateScan 启动三阶段漏斗重复文件扫描（minSizeMB 默认 1MB）
func (a *App) StartDuplicateScan(rootPath string, minSizeMB uint64) (string, error) {
	if rootPath == "" {
		return "", fmt.Errorf("请先选择要扫描的磁盘或目录")
	}
	minBytes := minSizeMB * 1024 * 1024
	if minBytes == 0 {
		minBytes = 1024 * 1024
	}
	taskID, taskCtx := a.newTask("duplicate")
	go func() {
		defer a.finishTask(taskID)
		groups, err := scanner.ScanDuplicates(taskCtx, taskID, rootPath, minBytes, func(p model.ScanProgress) {
			runtime.EventsEmit(a.ctx, "scan:progress", p)
		})
		payload := map[string]any{
			"taskId":    taskID,
			"taskType":  "duplicate",
			"cancelled": err != nil && taskCtx.Err() != nil,
			"groups":    groups,
		}
		if err != nil && taskCtx.Err() == nil {
			payload["error"] = err.Error()
		}
		runtime.EventsEmit(a.ctx, "scan:completed", payload)
	}()
	return taskID, nil
}

// ExecuteClean 执行清理任务并实时推送 clean:progress
func (a *App) ExecuteClean(req model.CleanRequest) (model.CleanResult, error) {
	taskID, taskCtx := a.newTask("clean")
	defer a.finishTask(taskID)

	return a.cleaner.Execute(taskCtx, taskID, req, func(p model.CleanProgress) {
		runtime.EventsEmit(a.ctx, "clean:progress", p)
	})
}

// RunWinSxSCleanup 调用 DISM 安全清理 WinSxS 组件存储
func (a *App) RunWinSxSCleanup() (string, error) {
	taskID, taskCtx := a.newTask("dism")
	defer a.finishTask(taskID)
	return a.cleaner.RunWinSxSCleanup(taskCtx)
}

// OpenInExplorer 在资源管理器中定位文件或目录
func (a *App) OpenInExplorer(path string) error {
	return winapi.OpenInExplorer(path)
}

// OpenFile 使用系统默认程序打开文件或目录
func (a *App) OpenFile(path string) error {
	return winapi.OpenFile(path)
}

// GetSearchIndexStatus 返回文件检索引擎当前索引状态
func (a *App) GetSearchIndexStatus() model.SearchIndexStatus {
	if a.indexer == nil {
		return model.SearchIndexStatus{}
	}
	return a.indexer.Status()
}

// StartSearchIndexing 异步建立或重建全局文件索引，返回 taskID
func (a *App) StartSearchIndexing(roots []string) (string, error) {
	if a.indexer == nil {
		a.indexer = search.NewIndexer()
	}
	taskID, taskCtx := a.newTask("index")
	go func() {
		defer a.finishTask(taskID)
		status, err := a.indexer.BuildIndex(taskCtx, roots, func(p model.SearchIndexProgress) {
			runtime.EventsEmit(a.ctx, "search:index_progress", map[string]any{
				"taskId":       taskID,
				"currentPath":  p.CurrentPath,
				"indexedItems": p.IndexedItems,
				"elapsedMs":    p.ElapsedMs,
			})
		})
		runtime.EventsEmit(a.ctx, "search:index_completed", map[string]any{
			"taskId":    taskID,
			"cancelled": err != nil && taskCtx.Err() != nil,
			"status":    status,
		})
	}()
	return taskID, nil
}

// SearchFiles Everything 风格毫秒级内存文件检索
func (a *App) SearchFiles(req model.FileSearchRequest) model.FileSearchResponse {
	if a.indexer == nil {
		return model.FileSearchResponse{Items: []model.FileSearchItem{}}
	}
	return a.indexer.Search(req)
}

// SelectDirectory 弹出原生目录选择对话框
func (a *App) SelectDirectory(title string) (string, error) {
	if title == "" {
		title = "选择目录"
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
	})
}

// IsAdmin 返回当前进程是否具备管理员权限
func (a *App) IsAdmin() bool {
	return winapi.IsAdmin()
}

// RestartAsAdmin 触发 UAC 提权并退出当前普通权限实例
func (a *App) RestartAsAdmin() error {
	if err := winapi.RestartAsAdmin(); err != nil {
		return err
	}
	runtime.Quit(a.ctx)
	return nil
}

// GetCleanHistory 获取清理历史记录
func (a *App) GetCleanHistory(limit int) ([]model.CleanHistory, error) {
	if a.store == nil {
		return []model.CleanHistory{}, nil
	}
	return a.store.GetCleanHistory(limit)
}

// GetCleanLogs 获取指定历史记录的明细日志
func (a *App) GetCleanLogs(historyID int64) ([]model.CleanLog, error) {
	if a.store == nil {
		return []model.CleanLog{}, nil
	}
	return a.store.GetCleanLogs(historyID, 1000)
}

// GetHardcodedWhitelist 返回系统硬编码保护白名单
func (a *App) GetHardcodedWhitelist() []string {
	return cleaner.GetHardcodedWhitelist()
}

// ListWhitelist 获取用户自定义白名单
func (a *App) ListWhitelist() ([]model.WhitelistItem, error) {
	if a.store == nil {
		return []model.WhitelistItem{}, nil
	}
	return a.store.ListWhitelist()
}

// AddWhitelist 添加用户自定义白名单
func (a *App) AddWhitelist(path, note string) (model.WhitelistItem, error) {
	if a.store == nil {
		return model.WhitelistItem{}, fmt.Errorf("数据库未初始化")
	}
	return a.store.AddWhitelist(path, note)
}

// RemoveWhitelist 删除用户自定义白名单
func (a *App) RemoveWhitelist(id int64) error {
	if a.store == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return a.store.RemoveWhitelist(id)
}

// GetAppVersion 返回当前打包版本号
func (a *App) GetAppVersion() string {
	return AppVersion
}

// GetSetting 从 SQLite 读取持久化偏好配置（如主题偏好）
func (a *App) GetSetting(key string) (string, error) {
	if a.store == nil {
		return "", nil
	}
	return a.store.GetSetting(key)
}

// SetSetting 将偏好配置持久化写入 SQLite
func (a *App) SetSetting(key, value string) error {
	if a.store == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return a.store.SetSetting(key, value)
}
