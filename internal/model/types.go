package model

// DiskInfo 磁盘分区概览
type DiskInfo struct {
	Drive       string  `json:"drive"`       // 如 "C:"
	Label       string  `json:"label"`       // 卷标
	FileSystem  string  `json:"fileSystem"`  // NTFS / FAT32 / exFAT
	DriveType   string  `json:"driveType"`   // Fixed / Removable / Network
	TotalBytes  uint64  `json:"totalBytes"`
	FreeBytes   uint64  `json:"freeBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	UsedPercent float64 `json:"usedPercent"`
}

// ScanProgress 扫描进度事件载荷 (节流推送)
type ScanProgress struct {
	TaskID       string `json:"taskId"`
	TaskType     string `json:"taskType"` // junk | analyze | large | duplicate
	Phase        string `json:"phase,omitempty"`
	CurrentPath  string `json:"currentPath"`
	ScannedFiles int64  `json:"scannedFiles"`
	MatchedFiles int64  `json:"matchedFiles"`
	MatchedBytes uint64 `json:"matchedBytes"`
	ElapsedMs    int64  `json:"elapsedMs"`
}

// CleanProgress 清理进度事件载荷
type CleanProgress struct {
	TaskID         string `json:"taskId"`
	CurrentPath    string `json:"currentPath"`
	ProcessedCount int    `json:"processedCount"`
	TotalCount     int    `json:"totalCount"`
	FreedBytes     uint64 `json:"freedBytes"`
	SkippedCount   int    `json:"skippedCount"`
}

// FileNode 目录树节点 (用于空间可视化与树查看)
type FileNode struct {
	Name      string      `json:"name"`
	Path      string      `json:"path"`
	Size      uint64      `json:"size"`
	IsDir     bool        `json:"isDir"`
	FileCount int64       `json:"fileCount"`
	DirCount  int64       `json:"dirCount"`
	ModTime   int64       `json:"modTime"`
	Children  []*FileNode `json:"children,omitempty"`
}

// RankedFileItem 扁平化按大小排序的文件条目（用于“文件查看”排序）
type RankedFileItem struct {
	Name    string  `json:"name"`
	Path    string  `json:"path"`
	Ext     string  `json:"ext"`
	Size    uint64  `json:"size"`
	ModTime int64   `json:"modTime"`
	Percent float64 `json:"percent"`
}

// ExtStat 按扩展名聚合的空间占用统计
type ExtStat struct {
	Ext        string  `json:"ext"`
	TotalBytes uint64  `json:"totalBytes"`
	FileCount  int64   `json:"fileCount"`
	Percent    float64 `json:"percent"`
}

// DiskAnalysisResult 磁盘/目录空间分析完整结果（目录树 + 文件大小排行 + 扩展名统计）
type DiskAnalysisResult struct {
	Root       *FileNode        `json:"root"`
	TopFiles   []RankedFileItem `json:"topFiles"`
	ExtStats   []ExtStat        `json:"extStats"`
	TotalFiles int64            `json:"totalFiles"`
	TotalDirs  int64            `json:"totalDirs"`
	TotalBytes uint64           `json:"totalBytes"`
	ElapsedMs  int64            `json:"elapsedMs"`
}

// CleanResult 清理结果汇总
type CleanResult struct {
	HistoryID    int64    `json:"historyId"`
	SuccessCount int      `json:"successCount"`
	SkippedCount int      `json:"skippedCount"`
	FailedCount  int      `json:"failedCount"`
	FreedBytes   uint64   `json:"freedBytes"`
	Errors       []string `json:"errors,omitempty"`
}

// CleanRule 垃圾清理规则定义
type CleanRule struct {
	ID              string   `json:"id"`
	Category        string   `json:"category"` // system | browser | developer
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Paths           []string `json:"paths"`
	Patterns        []string `json:"patterns"`
	ExcludePatterns []string `json:"exclude_patterns,omitempty"`
	RiskLevel       string   `json:"risk_level"` // safe | moderate | caution
	RequireAdmin    bool     `json:"require_admin"`
	SpecialAction   string   `json:"special_action,omitempty"` // recycle_bin | wuauserv_check | browser_profile
}

// JunkItem 单条可清理垃圾文件
type JunkItem struct {
	Path     string `json:"path"`
	Size     uint64 `json:"size"`
	ModTime  int64  `json:"modTime"`
	RuleID   string `json:"ruleId"`
	Category string `json:"category"`
}

// JunkCategoryResult 按规则分组的扫描结果
type JunkCategoryResult struct {
	RuleID        string     `json:"ruleId"`
	Category      string     `json:"category"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	RiskLevel     string     `json:"riskLevel"`
	RequireAdmin  bool       `json:"requireAdmin"`
	SpecialAction string     `json:"specialAction,omitempty"`
	FileCount     int64      `json:"fileCount"`
	TotalBytes    uint64     `json:"totalBytes"`
	Items         []JunkItem `json:"items"`
	Warning       string     `json:"warning,omitempty"`
}

// LargeFileItem 大文件条目
type LargeFileItem struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Ext      string `json:"ext"`
	Category string `json:"category"` // video | archive | image | installer | log | document | other
	Size     uint64 `json:"size"`
	ModTime  int64  `json:"modTime"`
}

// DuplicateFile 重复文件条目
type DuplicateFile struct {
	Path            string `json:"path"`
	Name            string `json:"name"`
	Size            uint64 `json:"size"`
	ModTime         int64  `json:"modTime"`
	RecommendedKeep bool   `json:"recommendedKeep"`
}

// DuplicateGroup 重复文件组
type DuplicateGroup struct {
	Hash             string          `json:"hash"`
	Size             uint64          `json:"size"`
	Count            int             `json:"count"`
	TotalBytes       uint64          `json:"totalBytes"`
	ReclaimableBytes uint64          `json:"reclaimableBytes"`
	Files            []DuplicateFile `json:"files"`
}

// CleanHistory 清理历史记录
type CleanHistory struct {
	ID           int64  `json:"id"`
	TaskType     string `json:"taskType"`
	DeleteMode   string `json:"deleteMode"`
	FileCount    int    `json:"fileCount"`
	FreedBytes   uint64 `json:"freedBytes"`
	SkippedCount int    `json:"skippedCount"`
	CreatedAt    string `json:"createdAt"`
}

// CleanLog 清理明细日志
type CleanLog struct {
	ID        int64  `json:"id"`
	HistoryID int64  `json:"historyId"`
	FilePath  string `json:"filePath"`
	FileSize  uint64 `json:"fileSize"`
	Status    string `json:"status"` // deleted | skipped | failed | reboot_scheduled
	ErrorMsg  string `json:"errorMsg,omitempty"`
}

// WhitelistItem 用户自定义白名单项
type WhitelistItem struct {
	ID        int64  `json:"id"`
	Path      string `json:"path"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
}

// DashboardStats 仪表盘统计
type DashboardStats struct {
	TotalFreedBytes uint64 `json:"totalFreedBytes"`
	TotalCleanCount int    `json:"totalCleanCount"`
	LastCleanAt     string `json:"lastCleanAt"`
	IsAdmin         bool   `json:"isAdmin"`
}

// CleanRequest 清理请求参数
type CleanRequest struct {
	TaskType            string   `json:"taskType"` // junk | large_file | duplicate | analyzer
	Paths               []string `json:"paths"`
	ToRecycleBin        bool     `json:"toRecycleBin"`
	EmptyRecycleBin     bool     `json:"emptyRecycleBin"`
	DelayRebootOnLocked bool     `json:"delayRebootOnLocked"`
}

// SearchIndexStatus 文件检索引擎的当前索引状态
type SearchIndexStatus struct {
	Indexed       bool     `json:"indexed"`
	Indexing      bool     `json:"indexing"`
	TotalItems    int      `json:"totalItems"`
	TotalFiles    int      `json:"totalFiles"`
	TotalDirs     int      `json:"totalDirs"`
	IndexedDrives []string `json:"indexedDrives"`
	LastIndexedAt string   `json:"lastIndexedAt"`
	ElapsedMs     int64    `json:"elapsedMs"`
}

// SearchIndexProgress 建立索引实时进度事件载荷
type SearchIndexProgress struct {
	CurrentPath  string `json:"currentPath"`
	IndexedItems int64  `json:"indexedItems"`
	ElapsedMs    int64  `json:"elapsedMs"`
}

// FileSearchRequest Everything 风格文件检索请求
type FileSearchRequest struct {
	Query         string `json:"query"`
	Drive         string `json:"drive"`         // "" 表示全部已索引磁盘，或如 "E:"
	FilterType    string `json:"filterType"`    // all | file | folder | video | audio | image | document | archive | executable
	MatchPath     bool   `json:"matchPath"`     // 是否同时匹配所在路径
	CaseSensitive bool   `json:"caseSensitive"` // 是否区分大小写
	SortBy        string `json:"sortBy"`        // size | modTime | name
	SortOrder     string `json:"sortOrder"`     // desc | asc
	Limit         int    `json:"limit"`         // 默认 500
}

// FileSearchItem 检索命中的单条文件/目录
type FileSearchItem struct {
	Name    string `json:"name"`
	Dir     string `json:"dir"`
	Path    string `json:"path"`
	Ext     string `json:"ext"`
	Size    uint64 `json:"size"`
	ModTime int64  `json:"modTime"`
	IsDir   bool   `json:"isDir"`
}

// FileSearchResponse 检索结果响应
type FileSearchResponse struct {
	Items        []FileSearchItem `json:"items"`
	TotalMatched int              `json:"totalMatched"`
	ElapsedMs    int64            `json:"elapsedMs"`
}
