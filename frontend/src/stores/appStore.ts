import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { backend } from '@/api/backend'
import type { DashboardStats, DiskInfo } from '@/types/models'
import { getThemePreset, THEME_PRESETS, type ThemeId } from '@/themes/presets'

export type NavPage = 'dashboard' | 'junk' | 'analyzer' | 'large' | 'search' | 'logs' | 'themes'

const STORAGE_THEME_KEY = 'gopurgedisk_theme_id'

export const useAppStore = defineStore('app', () => {
  const activePage = ref<NavPage>('dashboard')

  const savedTheme = (typeof localStorage !== 'undefined'
    ? localStorage.getItem(STORAGE_THEME_KEY)
    : null) as ThemeId | null
  const themeId = ref<ThemeId>(
    savedTheme && THEME_PRESETS.some((t) => t.id === savedTheme) ? savedTheme : 'midnight',
  )
  const appVersion = ref<string>('1.9.0')

  const currentTheme = computed(() => getThemePreset(themeId.value))
  const darkMode = computed({
    get: () => currentTheme.value.isDark,
    set: (val: boolean) => {
      setTheme(val ? 'midnight' : 'daylight')
    },
  })

  function setTheme(id: ThemeId) {
    themeId.value = id
    try {
      localStorage.setItem(STORAGE_THEME_KEY, id)
    } catch {
      // ignore storage errors
    }
    // 持久化写入 SQLite (%APPDATA%\GoPurgeDisk\data.db)，跨版本与重命名永久生效
    backend.setSetting('theme_id', id).catch(() => {})
  }

  async function initApp() {
    try {
      const [ver, dbTheme] = await Promise.all([
        backend.getAppVersion().catch(() => ''),
        backend.getSetting('theme_id').catch(() => ''),
      ])
      if (ver) {
        appVersion.value = ver
      }
      if (dbTheme && THEME_PRESETS.some((t) => t.id === dbTheme)) {
        themeId.value = dbTheme as ThemeId
        try {
          localStorage.setItem(STORAGE_THEME_KEY, dbTheme)
        } catch {
          // ignore
        }
      }
    } catch {
      // ignore init errors in browser preview
    }
  }

  const toRecycleBin = ref<boolean>(true)
  const delayRebootOnLocked = ref<boolean>(false)

  const disks = ref<DiskInfo[]>([])
  const loadingDisks = ref<boolean>(false)
  const stats = ref<DashboardStats>({
    totalFreedBytes: 0,
    totalCleanCount: 0,
    lastCleanAt: '',
    isAdmin: false,
  })

  // 从仪表盘触发“一键快速扫描”时的跨页信号
  const triggerQuickScan = ref<boolean>(false)
  // 从仪表盘点击某个盘符跳转到空间分析
  const targetAnalyzeDrive = ref<string>('')

  async function refreshOverview() {
    loadingDisks.value = true
    try {
      const [diskList, dashStats] = await Promise.all([
        backend.getDiskList(),
        backend.getDashboardStats(),
      ])
      disks.value = diskList || []
      stats.value = dashStats
    } catch (err) {
      console.error('刷新磁盘概览失败:', err)
    } finally {
      loadingDisks.value = false
    }
  }

  function goQuickScan() {
    triggerQuickScan.value = true
    activePage.value = 'junk'
  }

  function goAnalyzeDrive(drive: string) {
    targetAnalyzeDrive.value = drive
    activePage.value = 'analyzer'
  }

  return {
    activePage,
    appVersion,
    themeId,
    currentTheme,
    darkMode,
    setTheme,
    initApp,
    toRecycleBin,
    delayRebootOnLocked,
    disks,
    loadingDisks,
    stats,
    triggerQuickScan,
    targetAnalyzeDrive,
    refreshOverview,
    goQuickScan,
    goAnalyzeDrive,
  }
})
