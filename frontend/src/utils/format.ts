export function formatBytes(bytes: number, decimals = 2): string {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(k)), units.length - 1)
  const val = bytes / Math.pow(k, i)
  return `${val.toFixed(i === 0 ? 0 : decimals)} ${units[i]}`
}

export function formatTimestamp(unixSec: number): string {
  if (!unixSec) return '-'
  const d = new Date(unixSec * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms} ms`
  const sec = ms / 1000
  if (sec < 60) return `${sec.toFixed(1)} s`
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}m ${s}s`
}

export function categoryLabel(cat: string): string {
  const map: Record<string, string> = {
    system: '系统垃圾',
    browser: '浏览器缓存',
    developer: '开发者缓存',
    video: '视频',
    archive: '压缩包',
    image: '系统镜像',
    installer: '安装包',
    log: '日志/转储',
    document: '文档/数据',
    other: '其他',
    junk: '垃圾清理',
    large_file: '大文件清理',
    duplicate: '重复文件清理',
    analyzer: '空间分析清理',
  }
  return map[cat] || cat
}
