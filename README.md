<div align="center">
  <img src="build/appicon.png" alt="GoPurgeDisk Logo" width="110" />
  <h1>GoPurgeDisk</h1>
  <p><strong>轻量、高速、安全的 Windows 磁盘清理与空间分析桌面工具</strong></p>
  <p>
    <img src="https://img.shields.io/badge/Version-v2.0.1-2563eb?style=flat-square" alt="Version" />
    <img src="https://img.shields.io/badge/Platform-Windows%2010%2F11-0078d4?style=flat-square" alt="Platform" />
    <img src="https://img.shields.io/badge/Backend-Go%20%2B%20Wails%20v2-00add8?style=flat-square" alt="Go + Wails" />
    <img src="https://img.shields.io/badge/Frontend-Vue%203%20%2B%20Naive%20UI%20%2B%20ECharts-42b883?style=flat-square" alt="Vue 3" />
  </p>
</div>

---

## ✨ 软件简介

**GoPurgeDisk** 是一款基于 **Go + Wails v2 + Vue 3** 开发的原生 Windows 桌面端磁盘清理、空间可视化分析与文件检索工具。

借助 Go 的高并发扫描能力与原生 Win32 API，配合现代化的 Vue 3 + Naive UI 界面，GoPurgeDisk 在保持单文件轻量体积的同时，提供媲美商业软件的扫描速度、空间洞察力与安全防护能力。

---

## 🚀 核心功能

### 1. 仪表盘概览（Dashboard）
- 实时展示本机所有逻辑磁盘分区的总容量、已用空间、剩余空间与使用率。
- 统计历史累计释放空间、清理次数与最近清理时间。
- 自动检测当前运行权限状态（普通用户 / 管理员）。

### 2. 智能垃圾清理（Junk Clean）
内置 13 类常见系统、浏览器与开发环境清理规则，按风险等级（安全 / 中等）清晰标识：
- **系统垃圾**：系统/用户临时文件（`%TEMP%`、`C:\Windows\Temp`）、Prefetch 预读取缓存、错误报告与崩溃转储（WER / Minidump）、Windows 更新下载缓存（自动检测 `wuauserv` 服务状态）、Windows 回收站（调用 Win32 `SHEmptyRecycleBinW`）。
- **浏览器缓存**：Chrome、Edge、Firefox 磁盘/代码/GPU 缓存，**严格保留 Cookies、书签、历史记录与密码**。
- **开发者缓存**：Node.js (`npm` / `pnpm`)、Python (`pip`)、Go (`go-build` / `pkg/mod/cache`)、Java (`Gradle`)、Rust (`Cargo`) 等构建与依赖缓存。

### 3. 磁盘空间分析与可视化（Disk Analyzer）
- 多协程并发目录扫描，支持任务实时进度反馈与随时取消。
- 集成 **ECharts Treemap 矩形树图** 与交互式目录排序列表，支持点击下钻、面包屑返回与资源管理器定位，快速揪出占用空间的"罪魁祸首"。

### 4. 大文件与重复文件去重（Large & Duplicate Files）
- **大文件扫描**：按自定义阈值快速筛选全盘或指定目录的大体积文件。
- **重复文件检测**：采用「文件大小预分组 → 首尾局部哈希 → 全量 **xxHash** 校验」的多阶段极速比对算法，精准定位重复文件并支持一键勾选清理。

### 5. 高速文件检索（File Search）
- 内置内存文件索引引擎，支持对指定磁盘/目录建立索引并进行毫秒级文件名实时检索、类型过滤与快速定位。

### 6. 安全防护与审计日志（Safety & Logs）
- **默认安全删除**：优先调用 Windows API 将文件移入回收站，同时支持可选彻底删除。
- **系统关键路径白名单**：内置强保护白名单，防止误删 `System32`、`WinSxS`、`Program Files` 等系统关键目录，并支持自定义路径白名单。
- **SQLite 审计日志**：自动持久化记录每次清理的时间、释放空间、成功/失败条目，所有操作有据可查。

### 7. 多主题风格切换（Themes）
- 内置 **10 套精选深色/浅色主题**（深海星夜、极简清白、翡翠暗林、星云紫韵、落日余晖、樱花粉雪、北欧极光、绯红暗夜、薄荷清新、暖纸书卷），支持侧边栏一键切换并持久化保存。

---

## 🛠️ 技术栈

| 层级 | 技术选型 |
| :--- | :--- |
| **桌面框架** | [Wails v2](https://wails.io/) (WebView2，原生轻量单文件) |
| **后端核心** | Go 1.26、`golang.org/x/sys` (Win32 API)、`modernc.org/sqlite` (纯 Go SQLite)、`xxhash/v2` |
| **前端界面** | Vue 3、TypeScript、Vite 6、Pinia、Naive UI、Tailwind CSS |
| **数据可视化** | Apache ECharts 5 (Treemap 矩形树图) |

---

## 📁 目录结构

```text
GoPurgeDisk/
├── main.go                     # Wails 应用入口与窗口配置
├── app.go                      # 前后端绑定接口与任务生命周期管理
├── wails.json                  # Wails 构建与版本元数据配置
├── build/                      # 应用图标与 Windows manifest 资源
├── doc/                        # 技术方案与项目文档
├── internal/
│   ├── cleaner/                # 清理执行引擎与系统白名单保护
│   ├── config/                 # 内置清理规则 (rules.json) 与配置加载
│   ├── model/                  # 核心数据结构定义
│   ├── scanner/                # 并发磁盘扫描、大文件与重复文件检测
│   ├── search/                 # 内存文件索引与快速检索引擎
│   ├── store/                  # SQLite 持久化（清理历史、白名单、设置）
│   └── winapi/                 # Windows 原生 API 封装（磁盘信息、回收站、权限等）
└── frontend/                   # Vue 3 + TypeScript + Naive UI 前端工程
    └── src/
        ├── views/              # 7 大功能模块视图页面
        ├── components/         # TreemapChart 等可复用组件
        ├── stores/             # Pinia 状态管理
        └── themes/             # 10 套主题预设配置
```

---

## 💻 开发与构建

### 环境要求
- **操作系统**：Windows 10 / 11（需已安装 WebView2 Runtime）
- **Go**：1.22+（项目使用 Go 1.26）
- **Node.js**：18+
- **Wails CLI**：`go install github.com/wailsapp/wails/v2/cmd/wails@latest`

### 本地开发运行
```bash
# 克隆仓库
git clone https://github.com/ncayu/GoPurgeDisk.git
cd GoPurgeDisk

# 启动热重载开发模式
wails dev
```

### 编译发布可执行文件
```bash
# 构建 Windows 生产版本（输出位于 build/bin/GoPurgeDisk.exe）
wails build -clean
```

### 运行后端单元测试
```bash
go test ./...
```

---

## ⚠️ 安全提示

- 清理系统级目录（如 `C:\Windows\Prefetch`、`C:\Windows\SoftwareDistribution\Download`）需要**以管理员身份运行**。
- 删除重要目录前建议优先使用「移入回收站」模式，确认系统与应用正常后再清空回收站。
- 更多架构与实现细节可参考项目内的 [技术方案文档](./doc/Windows%20磁盘清理与空间分析工具技术方案.md)。
