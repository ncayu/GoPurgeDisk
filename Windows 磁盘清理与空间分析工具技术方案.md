# GoPurgeDisk — Windows 磁盘清理与空间分析工具技术方案

> **项目名称**：GoPurgeDisk  
> **目标平台**：Windows 10 / Windows 11 (x64 / ARM64)  
> **核心技术栈**：Go + Wails v2 + Vue 3 + TypeScript + SQLite  

---

## 1. 项目概述与核心目标

**GoPurgeDisk** 是一款轻量级、高性能、安全可控的 Windows 桌面端磁盘清理与空间分析工具。针对传统 Electron 应用内存占用高、安装包臃肿，以及传统 C++/MFC 应用 UI 开发效率低的痛点，本项目采用 **Go + Wails + Vue 3 + TypeScript** 技术栈，在保证原生级并发扫描性能与极小体积（单文件约 10MB~15MB）的同时，提供现代化的交互与可视化体验。

### 核心目标
1. **极速扫描**：利用 Go 并发模型与 Windows 底层 API，实现百万级文件的快速遍历、分类与体积统计。
2. **安全可控**：内置系统关键路径硬编码白名单，默认采用“移至回收站”策略，支持清理前预览与操作审计日志，杜绝误删导致系统崩溃。
3. **轻量无依赖**：复用 Windows 内置 WebView2 运行时，低内存占用，支持绿色单文件运行或轻量安装包分发。
4. **空间可视化**：提供直观的磁盘空间占用矩形树图（Treemap），帮助用户快速定位大文件、重复文件与冗余目录。

---

## 2. 技术栈选型与系统架构

### 2.1 技术栈清单

| 层级 | 技术选型 | 选型理由 |
| :--- | :--- | :--- |
| **后端核心** | Go (1.22+) | 原生并发（Goroutine）、编译为机器码性能极佳、内存占用低、单文件编译方便。 |
| **系统调用** | `golang.org/x/sys/windows` | 直接调用 Win32 API（清空回收站、提权检测、获取卷信息、识别重解析点等）。 |
| **桌面框架** | Wails v2 | 成熟的 Go 桌面框架，通过 WebView2 渲染前端，提供无缝的 Go-JS 方法绑定与事件通信。 |
| **前端框架** | Vue 3 + TypeScript + Vite | 强类型约束降低维护成本，组合式 API 适合复杂状态管理，Vite 提供极速构建与热更新。 |
| **状态管理** | Pinia | 轻量级 Vue 状态管理库，用于维护扫描进度、选中清理项与全局配置。 |
| **UI 组件库** | Naive UI + TailwindCSS | 现代桌面端视觉风格，自带暗黑模式、紧凑型数据表格与虚拟滚动支持。 |
| **数据可视化** | ECharts (Treemap / Pie) | 渲染磁盘目录树状矩形图（类似 SpaceSniffer/WizTree 效果），支持下钻交互。 |
| **本地存储** | SQLite (`modernc.org/sqlite`) | 纯 Go 实现的无 CGO 驱动，存储清理历史、自定义规则与白名单，便于交叉编译。 |

### 2.2 系统分层架构

```text
+-----------------------------------------------------------------------+
|                       前端展示层 (Vue 3 + TS)                          |
|  [仪表盘概览]   [垃圾清理]   [大文件/重复文件]   [空间可视化]   [日志/设置]  |
+-----------------------------------------------------------------------+
                                   ▲ ▼ (Wails IPC: 方法绑定 + Event 事件流)
+-----------------------------------------------------------------------+
|                       Wails 桥接与控制层 (Go)                          |
|   [App Controller]   [Context 生命周期/取消]   [节流事件推送器 Throttler]  |
+-----------------------------------------------------------------------+
                                   ▲ ▼
+-----------------------------------------------------------------------+
|                        核心业务引擎层 (Go)                             |
|  +--------------+  +--------------+  +------------+  +-------------+  |
|  | 并发扫描引擎  |  | 规则匹配引擎  |  | 安全清理器  |  | 重复哈希引擎 |  |
|  +--------------+  +--------------+  +------------+  +-------------+  |
+-----------------------------------------------------------------------+
                                   ▲ ▼
+-----------------------------------------------------------------------+
|                   Windows OS 底层适配层 (Win32 API)                    |
|   File I/O  |  Shell API (回收站)  |  UAC 提权  |  NTFS 属性/重解析点   |
+-----------------------------------------------------------------------+
```

---

## 3. 核心功能模块设计

### 3.1 仪表盘与磁盘概览
*   调用 `windows.GetLogicalDrives` 与 `windows.GetDiskFreeSpaceEx` 获取本机所有逻辑分区的总容量、已用空间、可用空间及文件系统类型（NTFS/FAT32/exFAT）。
*   展示最近一次清理时间、累计释放空间统计，提供“一键快速扫描”入口。

### 3.2 系统与软件垃圾清理（规则引擎驱动）
通过内置与可扩展的 JSON 规则文件定义扫描目标，支持用户按分类勾选与预览：
*   **系统临时文件**：`%TEMP%`、`C:\Windows\Temp`、`C:\Windows\Prefetch`、Windows 错误报告（WER）、蓝屏转储（Minidump）。
*   **Windows 更新缓存**：`C:\Windows\SoftwareDistribution\Download`（清理前检测 `wuauserv` 服务状态）。
*   **回收站**：调用 Win32 `SHEmptyRecycleBinW` 接口直接清空，避免手动遍历 `$Recycle.Bin` 的权限异常。
*   **浏览器缓存**：自动探测 Chrome、Edge、Firefox 的 User Data 目录，精准清理 `Cache`、`Code Cache`、`GPUCache`（严格跳过 Cookies、历史记录与登录凭证）。
*   **开发者缓存（特色模块）**：自动识别并清理 `npm`、`pnpm`、`pip`、`go mod`、`maven`、`gradle`、`Cargo` 等构建缓存目录。

**规则配置示例 (`rules.json`)：**
```json
{
  "id": "sys_temp",
  "category": "system",
  "name": "系统临时文件",
  "description": "Windows 运行过程中产生的临时缓存，可安全清理",
  "paths": [
    "%TEMP%",
    "C:\\Windows\\Temp"
  ],
  "patterns": ["*"],
  "exclude_patterns": ["*.lock"],
  "risk_level": "safe",
  "require_admin": false
}
```

### 3.3 磁盘空间分析与可视化
*   支持全盘或指定目录扫描，在内存中构建轻量级目录树（记录目录名、路径、自身文件大小、子树总大小、文件数）。
*   前端使用 ECharts **矩形树图（Treemap）** 渲染空间占比：
    *   支持点击区块逐层下钻与面包屑返回。
    *   支持右键菜单：在资源管理器中定位（`explorer.exe /select,"path"`）、复制路径、移至回收站、永久删除。

### 3.4 大文件与重复文件查找
*   **大文件扫描**：支持自定义大小阈值（默认 `> 100MB`），支持按扩展名分类筛选（视频、压缩包、系统镜像、日志文件等）。
*   **重复文件检测（三阶段漏斗算法）**：
    1.  **阶段一（大小分组）**：按文件字节大小分组，剔除大小唯一的文件（可过滤 90% 以上的非重复文件）。
    2.  **阶段二（首尾快哈希）**：对同大小候选集，仅读取文件头部 4KB 与尾部 4KB 计算 `xxHash64`，快速剔除内容不同的文件。
    3.  **阶段三（全量校验）**：对仍发生碰撞的文件计算完整 `SHA-256`，确保 100% 准确无误后输出重复组，支持“智能保留最新/最旧一份”。

### 3.5 安全防护与回滚机制
*   **硬编码保护白名单**：在清理器最底层拦截以下路径，任何规则或用户操作均不可删除：
    *   `C:\Windows\System32`、`C:\Windows\SysWOW64`、`C:\Windows\WinSxS`
    *   `C:\Windows\Boot`、`C:\Program Files` 核心目录、系统根目录引导文件（`bootmgr`、`pagefile.sys`、`hiberfil.sys`）。
*   **WinSxS 专项瘦身**：不直接操作文件，而是封装调用系统原生命令 `Dism.exe /online /Cleanup-Image /StartComponentCleanup` 安全清理组件存储。
*   **分级删除模式**：
    *   **安全模式（默认）**：调用 Shell API (`SHFileOperationW` / `IFileOperation`) 移至回收站，支持用户反悔恢复。
    *   **彻底删除模式**：直接调用 `os.Remove` / `os.RemoveAll`，不可恢复，前端强制弹出二次确认框。

---

## 4. 数据模型与前后端通信协议

### 4.1 核心数据结构 (Go 端定义，Wails 自动生成 TS 类型)

```go
package model

// 磁盘分区概览
type DiskInfo struct {
    Drive       string  `json:"drive"`        // 如 "C:"
    Label       string  `json:"label"`        // 卷标
    FileSystem  string  `json:"fileSystem"`   // NTFS / FAT32
    TotalBytes  uint64  `json:"totalBytes"`
    FreeBytes   uint64  `json:"freeBytes"`
    UsedBytes   uint64  `json:"usedBytes"`
    UsedPercent float64 `json:"usedPercent"`
}

// 扫描进度事件载荷 (节流推送)
type ScanProgress struct {
    TaskID       string `json:"taskId"`
    CurrentPath  string `json:"currentPath"`
    ScannedFiles int64  `json:"scannedFiles"`
    MatchedFiles int64  `json:"matchedFiles"`
    MatchedBytes uint64 `json:"matchedBytes"`
    ElapsedMs    int64  `json:"elapsedMs"`
}

// 目录树节点 (用于空间可视化)
type FileNode struct {
    Name      string      `json:"name"`
    Path      string      `json:"path"`
    Size      uint64      `json:"size"`
    IsDir     bool        `json:"isDir"`
    FileCount int64       `json:"fileCount"`
    Children  []*FileNode `json:"children,omitempty"`
}

// 清理结果汇总
type CleanResult struct {
    SuccessCount int      `json:"successCount"`
    SkippedCount int      `json:"skippedCount"`
    FreedBytes   uint64   `json:"freedBytes"`
    Errors       []string `json:"errors,omitempty"`
}
```

### 4.2 Wails IPC 通信设计
*   **同步/异步方法绑定（Frontend -> Backend）**：
    *   `GetDiskList() ([]DiskInfo, error)`
    *   `StartJunkScan(ruleIDs []string) (string, error)` (返回 `taskID`)
    *   `StartDiskAnalysis(rootPath string) (string, error)`
    *   `CancelTask(taskID string) error`
    *   `ExecuteClean(paths []string, toRecycleBin bool) (CleanResult, error)`
    *   `OpenInExplorer(path string) error`
*   **后端主动事件推送（Backend -> Frontend）**：
    *   `scan:progress`：每 100ms 推送一次 `ScanProgress`。
    *   `scan:completed`：扫描完成，推送最终分类结果或目录树。
    *   `clean:progress`：清理进度实时反馈。

---

## 5. 关键技术难点与工程解决方案

### 5.1 百万级文件并发扫描与取消控制
*   **问题**：标准库 `filepath.Walk` 为单线程且对每个文件执行 `Lstat`，在海量小文件下耗时极长。
*   **方案**：
    *   使用 `os.ReadDir` 替代 `filepath.Walk`（在 Windows 上可直接从 `FindNextFile` 结构体中获取文件大小与属性，减少系统调用）。
    *   构建固定大小的 **Goroutine Worker Pool**（并发数建议 `runtime.NumCPU() * 2`，避免过高并发导致机械硬盘磁头抖动或 SSD IOPS 饱和）。
    *   使用 `context.WithCancel` 贯穿所有 Worker，前端点击“停止”时立即取消上下文，毫秒级释放资源。
    *   **进阶优化（v2.0 规划）**：针对 NTFS 分区且具备管理员权限时，直接读取 **NTFS MFT（主文件表）**，将全盘扫描耗时从分钟级压缩至秒级。

### 5.2 NTFS 重解析点与符号链接死循环
*   **问题**：Windows 存在大量 Junction（目录联接，如 `C:\Documents and Settings` -> `C:\Users`）与符号链接，盲目递归会导致无限循环或体积重复统计。
*   **方案**：遍历目录前通过 `windows.GetFileAttributes` 检测 `windows.FILE_ATTRIBUTE_REPARSE_POINT` 标志位；一旦命中重解析点或符号链接，一律跳过不进入递归。

### 5.3 前后端 IPC 通信瓶颈与 UI 卡顿
*   **问题**：扫描引擎每秒处理数万文件，若逐条调用 `runtime.EventsEmit` 推送，会导致 WebView2 进程消息队列阻塞、界面假死。
*   **方案**：
    *   **后端节流（Throttler）**：使用 `sync/atomic` 记录已扫描文件数与字节数，另起一个 `time.Ticker(100 * time.Millisecond)` 定时向前端聚合推送最新状态。
    *   **前端虚拟滚动**：扫描结果列表（如大文件列表、垃圾明细）统一采用虚拟列表渲染，仅渲染可视区域 DOM。

### 5.4 UAC 权限提升与文件占用处理
*   **权限管理**：通过 Windows Manifest 配置默认以普通用户权限启动（降低用户心理防备）；当用户勾选需要管理员权限的清理项（如 `Windows Update` 缓存、`WinSxS`）时，检测当前进程令牌，若非管理员则通过 `ShellExecuteW(..., "runas", ...)` 引导提权重启。
*   **文件占用**：清理时遇到 `ERROR_SHARING_VIOLATION`（被其他进程占用）不中断任务，标记为“已跳过（被占用）”并在报告中展示；对顽固临时文件提供“下次重启时删除”选项（调用 `windows.MoveFileEx` 并传入 `MOVEFILE_DELAY_UNTIL_REBOOT`）。

---

## 6. 数据库设计 (SQLite)

数据库文件存放于 `%APPDATA%\GoPurgeDisk\data.db`，采用 `modernc.org/sqlite` 驱动。

```sql
-- 1. 清理历史记录表
CREATE TABLE IF NOT EXISTS clean_history (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    task_type     TEXT NOT NULL,          -- 'junk' | 'large_file' | 'duplicate'
    delete_mode   TEXT NOT NULL,          -- 'recycle_bin' | 'permanent'
    file_count    INTEGER NOT NULL,
    freed_bytes   INTEGER NOT NULL,
    skipped_count INTEGER DEFAULT 0,
    created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 2. 清理明细审计日志表 (按需保留最近 30 天)
CREATE TABLE IF NOT EXISTS clean_logs (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    history_id  INTEGER NOT NULL,
    file_path   TEXT NOT NULL,
    file_size   INTEGER NOT NULL,
    status      TEXT NOT NULL,            -- 'deleted' | 'skipped' | 'failed'
    error_msg   TEXT,
    FOREIGN KEY (history_id) REFERENCES clean_history(id) ON DELETE CASCADE
);

-- 3. 用户自定义白名单表
CREATE TABLE IF NOT EXISTS user_whitelist (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    path        TEXT NOT NULL UNIQUE,
    note        TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

---

## 7. 项目目录结构规划

```text
GoPurgeDisk/
├── build/                          # Wails 构建资源
│   └── windows/
│       ├── icon.ico                # 应用图标
│       ├── info.json               # Windows EXE 版本与版权信息
│       ├── wails.exe.manifest      # UAC 与 DPI 感知配置
│       └── installer/              # NSIS 安装包脚本
├── internal/                       # Go 后端核心代码
│   ├── config/                     # 默认配置与内嵌规则 (embed rules.json)
│   ├── scanner/                    # 并发扫描引擎、目录树构建、大文件/重复文件分析
│   ├── cleaner/                    # 安全清理器、回收站封装、白名单校验、DISM 调用
│   ├── winapi/                     # Win32 API 封装 (提权、磁盘信息、重解析点、重启删除)
│   ├── store/                      # SQLite 初始化与 DAO 层
│   └── model/                      # 前后端交互数据结构
├── frontend/                       # Vue 3 + TypeScript 前端工程
│   ├── src/
│   │   ├── components/             # 通用组件 (TreemapChart, VirtualFileTable)
│   │   ├── views/                  # 页面 (Dashboard, JunkClean, DiskAnalyzer, LargeFiles, Logs)
│   │   ├── stores/                 # Pinia 状态管理
│   │   ├── utils/                  # 字节格式化、路径处理工具
│   │   └── App.vue
│   ├── index.html
│   └── package.json
├── app.go                          # Wails 生命周期与暴露给前端的 API 方法
├── main.go                         # 程序入口与窗口配置
├── go.mod
└── wails.json                      # Wails 项目配置
```

---

## 8. 构建、打包与分发策略

1. **编译体积优化**：
   * 使用 Wails 生产构建命令：`wails build -clean -ldflags "-s -w -H windowsgui"`，去除调试符号并隐藏控制台黑框，单文件体积控制在 **12MB** 左右。
2. **WebView2 兼容性**：
   * Windows 11 及新版 Windows 10 已预装 WebView2。构建时配置 `-webview2 download` 或在 NSIS 安装脚本中集成 Evergreen Bootstrapper，确保老旧系统自动静默补全运行环境。
3. **防误报与代码签名**：
   * 磁盘清理工具涉及高频文件遍历与删除，易触发 Windows Defender 或杀软启发式误报。
   * 务必在 `build/windows/info.json` 中完善软件名称、版本号、公司/作者信息；正式对外分发前建议申请 **OV/EV 代码签名证书**，并向 Microsoft Security Intelligence 提交误报白名单审核。

---

## 9. 研发里程碑与安全测试计划

### 9.1 研发里程碑

| 阶段 | 周期建议 | 核心交付物 |
| :--- | :--- | :--- |
| **Phase 1: MVP 基础版** | 2 周 | Wails 脚手架搭建；磁盘概览仪表盘；并发扫描引擎；系统/浏览器基础垃圾清理；回收站安全删除与硬编码白名单防护。 |
| **Phase 2: 深度分析版** | 2 周 | 大文件扫描；三阶段漏斗重复文件检测；ECharts 磁盘空间矩形树图（支持下钻与资源管理器定位）；开发者缓存规则集。 |
| **Phase 3: 工程化与发布** | 1~2 周 | SQLite 历史与审计日志；UI 虚拟滚动与节流优化；UAC 提权无缝重启；NSIS 安装包制作与多版本 Windows 兼容测试。 |

### 9.2 安全测试清单（强制在虚拟机环境执行）
*   [ ] **白名单拦截测试**：构造指向 `System32`、`WinSxS` 的恶意规则，验证底层清理器是否 100% 拦截。
*   [ ] **符号链接防死循环测试**：手动创建目录环（Junction Loop），验证扫描器是否能安全跳过且不溢出内存。
*   [ ] **文件占用与权限不足测试**：锁定目标文件后执行清理，验证程序是否优雅跳过并准确记录日志。
*   [ ] **中断恢复测试**：在扫描 50 万个文件过程中频繁点击“取消”，通过 `pprof` 检查 Goroutine 是否完全释放、无内存泄漏。