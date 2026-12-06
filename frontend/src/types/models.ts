export interface DiskInfo {
  drive: string
  label: string
  fileSystem: string
  driveType: string
  totalBytes: number
  freeBytes: number
  usedBytes: number
  usedPercent: number
}

export interface ScanProgress {
  taskId: string
  taskType: string
  phase?: string
  currentPath: string
  scannedFiles: number
  matchedFiles: number
  matchedBytes: number
  elapsedMs: number
}

export interface CleanProgress {
  taskId: string
  currentPath: string
  processedCount: number
  totalCount: number
  freedBytes: number
  skippedCount: number
}

export interface FileNode {
  name: string
  path: string
  size: number
  isDir: boolean
  fileCount: number
  dirCount: number
  modTime: number
  children?: FileNode[]
}

export interface RankedFileItem {
  name: string
  path: string
  ext: string
  size: number
  modTime: number
  percent: number
}

export interface ExtStat {
  ext: string
  totalBytes: number
  fileCount: number
  percent: number
}

export interface DiskAnalysisResult {
  root: FileNode
  topFiles: RankedFileItem[]
  extStats: ExtStat[]
  totalFiles: number
  totalDirs: number
  totalBytes: number
  elapsedMs: number
}

export interface CleanResult {
  historyId: number
  successCount: number
  skippedCount: number
  failedCount: number
  freedBytes: number
  errors?: string[]
}

export interface CleanRule {
  id: string
  category: 'system' | 'browser' | 'developer' | string
  name: string
  description: string
  paths: string[]
  patterns: string[]
  exclude_patterns?: string[]
  risk_level: 'safe' | 'moderate' | 'caution' | string
  require_admin: boolean
  special_action?: string
}

export interface JunkItem {
  path: string
  size: number
  modTime: number
  ruleId: string
  category: string
}

export interface JunkCategoryResult {
  ruleId: string
  category: string
  name: string
  description: string
  riskLevel: string
  requireAdmin: boolean
  specialAction?: string
  fileCount: number
  totalBytes: number
  items: JunkItem[]
  warning?: string
}

export interface LargeFileItem {
  path: string
  name: string
  ext: string
  category: string
  size: number
  modTime: number
}

export interface DuplicateFile {
  path: string
  name: string
  size: number
  modTime: number
  recommendedKeep: boolean
}

export interface DuplicateGroup {
  hash: string
  size: number
  count: number
  totalBytes: number
  reclaimableBytes: number
  files: DuplicateFile[]
}

export interface CleanHistory {
  id: number
  taskType: string
  deleteMode: string
  fileCount: number
  freedBytes: number
  skippedCount: number
  createdAt: string
}

export interface CleanLog {
  id: number
  historyId: number
  filePath: string
  fileSize: number
  status: string
  errorMsg?: string
}

export interface WhitelistItem {
  id: number
  path: string
  note: string
  createdAt: string
}

export interface DashboardStats {
  totalFreedBytes: number
  totalCleanCount: number
  lastCleanAt: string
  isAdmin: boolean
}

export interface CleanRequest {
  taskType: string
  paths: string[]
  toRecycleBin: boolean
  emptyRecycleBin: boolean
  delayRebootOnLocked: boolean
}

export interface SearchIndexStatus {
  indexed: boolean
  indexing: boolean
  totalItems: number
  totalFiles: number
  totalDirs: number
  indexedDrives: string[]
  lastIndexedAt: string
  elapsedMs: number
}

export interface SearchIndexProgress {
  taskId: string
  currentPath: string
  indexedItems: number
  elapsedMs: number
}

export interface FileSearchRequest {
  query: string
  drive: string
  filterType: string
  matchPath: boolean
  caseSensitive: boolean
  sortBy: 'size' | 'modTime' | 'name'
  sortOrder: 'desc' | 'asc'
  limit: number
}

export interface FileSearchItem {
  name: string
  dir: string
  path: string
  ext: string
  size: number
  modTime: number
  isDir: boolean
}

export interface FileSearchResponse {
  items: FileSearchItem[]
  totalMatched: number
  elapsedMs: number
}
