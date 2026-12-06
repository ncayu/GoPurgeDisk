import type {
  CleanHistory,
  CleanLog,
  CleanRequest,
  CleanResult,
  CleanRule,
  DashboardStats,
  DiskInfo,
  FileSearchRequest,
  FileSearchResponse,
  SearchIndexStatus,
  WhitelistItem,
} from '@/types/models'

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetDiskList(): Promise<DiskInfo[]>
          GetDashboardStats(): Promise<DashboardStats>
          GetRules(): Promise<CleanRule[]>
          StartJunkScan(ruleIDs: string[]): Promise<string>
          StartDiskAnalysis(rootPath: string): Promise<string>
          StartLargeFileScan(rootPath: string, minSizeMB: number): Promise<string>
          StartDuplicateScan(rootPath: string, minSizeMB: number): Promise<string>
          CancelTask(taskID: string): Promise<void>
          ExecuteClean(req: CleanRequest): Promise<CleanResult>
          RunWinSxSCleanup(): Promise<string>
          OpenInExplorer(path: string): Promise<void>
          OpenFile(path: string): Promise<void>
          GetSearchIndexStatus(): Promise<SearchIndexStatus>
          StartSearchIndexing(roots: string[]): Promise<string>
          SearchFiles(req: FileSearchRequest): Promise<FileSearchResponse>
          SelectDirectory(title: string): Promise<string>
          IsAdmin(): Promise<boolean>
          RestartAsAdmin(): Promise<void>
          GetCleanHistory(limit: number): Promise<CleanHistory[]>
          GetCleanLogs(historyID: number): Promise<CleanLog[]>
          GetHardcodedWhitelist(): Promise<string[]>
          ListWhitelist(): Promise<WhitelistItem[]>
          AddWhitelist(path: string, note: string): Promise<WhitelistItem>
          RemoveWhitelist(id: number): Promise<void>
          GetAppVersion(): Promise<string>
          GetSetting(key: string): Promise<string>
          SetSetting(key: string, value: string): Promise<void>
        }
      }
    }
    runtime?: {
      EventsOn(eventName: string, callback: (...data: any[]) => void): () => void
      EventsOff(eventName: string): void
    }
  }
}

function app() {
  const instance = window.go?.main?.App
  if (!instance) {
    throw new Error('Wails 后端未就绪，请在 GoPurgeDisk 桌面客户端中运行')
  }
  return instance
}

export const backend = {
  getDiskList: () => app().GetDiskList(),
  getDashboardStats: () => app().GetDashboardStats(),
  getRules: () => app().GetRules(),
  startJunkScan: (ruleIDs: string[]) => app().StartJunkScan(ruleIDs),
  startDiskAnalysis: (rootPath: string) => app().StartDiskAnalysis(rootPath),
  startLargeFileScan: (rootPath: string, minSizeMB: number) =>
    app().StartLargeFileScan(rootPath, minSizeMB),
  startDuplicateScan: (rootPath: string, minSizeMB: number) =>
    app().StartDuplicateScan(rootPath, minSizeMB),
  cancelTask: (taskID: string) => app().CancelTask(taskID),
  executeClean: (req: CleanRequest) => app().ExecuteClean(req),
  runWinSxSCleanup: () => app().RunWinSxSCleanup(),
  openInExplorer: (path: string) => app().OpenInExplorer(path),
  openFile: (path: string) => app().OpenFile(path),
  getSearchIndexStatus: () => app().GetSearchIndexStatus(),
  startSearchIndexing: (roots: string[]) => app().StartSearchIndexing(roots),
  searchFiles: (req: FileSearchRequest) => app().SearchFiles(req),
  selectDirectory: (title: string) => app().SelectDirectory(title),
  isAdmin: () => app().IsAdmin(),
  restartAsAdmin: () => app().RestartAsAdmin(),
  getCleanHistory: (limit = 50) => app().GetCleanHistory(limit),
  getCleanLogs: (historyID: number) => app().GetCleanLogs(historyID),
  getHardcodedWhitelist: () => app().GetHardcodedWhitelist(),
  listWhitelist: () => app().ListWhitelist(),
  addWhitelist: (path: string, note: string) => app().AddWhitelist(path, note),
  removeWhitelist: (id: number) => app().RemoveWhitelist(id),
  getAppVersion: () => app().GetAppVersion(),
  getSetting: (key: string) => app().GetSetting(key),
  setSetting: (key: string, value: string) => app().SetSetting(key, value),
}

export function onEvent<T = any>(eventName: string, handler: (payload: T) => void): () => void {
  if (window.runtime?.EventsOn) {
    return window.runtime.EventsOn(eventName, handler)
  }
  return () => {}
}
