<template>
  <n-config-provider
    :theme="appStore.currentTheme.isDark ? darkTheme : null"
    :theme-overrides="appStore.currentTheme.naiveOverrides"
  >
    <n-message-provider>
      <n-dialog-provider>
        <div
          class="h-screen w-screen flex overflow-hidden transition-colors duration-200"
          :style="{
            backgroundColor: appStore.currentTheme.appBg,
            color: appStore.currentTheme.textColor,
          }"
        >
          <!-- 左侧边栏 -->
          <aside
            class="w-56 shrink-0 border-r flex flex-col justify-between p-3 transition-colors duration-200"
            :style="{
              backgroundColor: appStore.currentTheme.sidebarBg,
              borderColor: appStore.currentTheme.borderColor,
            }"
          >
            <div>
              <!-- 品牌标识 -->
              <div class="px-2.5 py-3 mb-3 flex items-center gap-2.5">
                <img
                  :src="logoUrl"
                  alt="GoPurgeDisk Logo"
                  class="w-10 h-10 rounded-xl shadow-md object-cover ring-1 ring-cyan-400/30 shrink-0"
                />
                <div>
                  <div class="font-bold text-sm leading-tight">GoPurgeDisk</div>
                  <div class="text-[11px] opacity-55">Windows 磁盘清理</div>
                </div>
              </div>

              <!-- 导航菜单 -->
              <nav class="space-y-1">
                <button
                  v-for="item in navItems"
                  :key="item.key"
                  class="w-full flex items-center gap-2.5 px-3 py-2.5 rounded-xl text-sm font-medium transition-all"
                  :class="
                    appStore.activePage === item.key
                      ? 'text-white shadow-sm'
                      : appStore.darkMode
                        ? 'text-slate-300 hover:bg-white/5'
                        : 'text-slate-700 hover:bg-black/5'
                  "
                  :style="
                    appStore.activePage === item.key
                      ? { backgroundColor: appStore.currentTheme.accent }
                      : undefined
                  "
                  @click="appStore.activePage = item.key"
                >
                  <n-icon :size="18" :component="item.icon" class="shrink-0" />
                  <span>{{ item.label }}</span>
                </button>
              </nav>
            </div>

            <!-- 底部快捷主题切换菜单与版本信息 -->
            <div
              class="space-y-2.5 pt-3 border-t"
              :style="{ borderColor: appStore.currentTheme.borderColor }"
            >
              <n-dropdown
                trigger="click"
                placement="top-start"
                :options="themeDropdownOptions"
                @select="handleQuickThemeSelect"
              >
                <button
                  class="w-full flex items-center justify-between px-2.5 py-2 rounded-xl border text-xs transition-colors"
                  :style="{
                    borderColor: appStore.currentTheme.borderColor,
                    backgroundColor: appStore.currentTheme.accentSoft,
                  }"
                >
                  <div class="flex items-center gap-2 min-w-0">
                    <span
                      class="w-3 h-3 rounded-full shrink-0 ring-2 ring-white/25"
                      :style="{ backgroundColor: appStore.currentTheme.accent }"
                    ></span>
                    <span class="font-medium truncate">{{ appStore.currentTheme.name }}</span>
                  </div>
                  <span class="opacity-65 text-[11px]">切换 ▾</span>
                </button>
              </n-dropdown>

              <div class="px-2 text-[11px] opacity-55 flex items-center justify-between">
                <span>v{{ appStore.appVersion }} · Go + Wails</span>
                <span>{{ appStore.stats.isAdmin ? 'Admin' : 'User' }}</span>
              </div>
            </div>
          </aside>

          <!-- 右侧主内容区 -->
          <main class="flex-1 min-w-0 h-full overflow-y-auto p-5">
            <DashboardView v-if="appStore.activePage === 'dashboard'" />
            <JunkCleanView v-else-if="appStore.activePage === 'junk'" />
            <DiskAnalyzerView v-else-if="appStore.activePage === 'analyzer'" />
            <LargeDuplicateView v-else-if="appStore.activePage === 'large'" />
            <FileSearchView v-else-if="appStore.activePage === 'search'" />
            <LogsSettingsView v-else-if="appStore.activePage === 'logs'" />
            <ThemeView v-else-if="appStore.activePage === 'themes'" />
          </main>
        </div>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { computed, h, onMounted, type Component } from 'vue'
import { darkTheme, type DropdownOption } from 'naive-ui'
import {
  SpeedometerOutline,
  SparklesOutline,
  PieChartOutline,
  CopyOutline,
  SearchOutline,
  ShieldCheckmarkOutline,
  ColorPaletteOutline,
} from '@vicons/ionicons5'
import { useAppStore, type NavPage } from '@/stores/appStore'
import { THEME_PRESETS, type ThemeId } from '@/themes/presets'
import logoUrl from '@logo/logo.jpg'
import DashboardView from '@/views/DashboardView.vue'
import JunkCleanView from '@/views/JunkCleanView.vue'
import DiskAnalyzerView from '@/views/DiskAnalyzerView.vue'
import LargeDuplicateView from '@/views/LargeDuplicateView.vue'
import FileSearchView from '@/views/FileSearchView.vue'
import LogsSettingsView from '@/views/LogsSettingsView.vue'
import ThemeView from '@/views/ThemeView.vue'

const appStore = useAppStore()

const navItems: Array<{ key: NavPage; label: string; icon: Component }> = [
  { key: 'dashboard', label: '仪表盘概览', icon: SpeedometerOutline },
  { key: 'junk', label: '垃圾清理', icon: SparklesOutline },
  { key: 'analyzer', label: '空间分析 / 排序', icon: PieChartOutline },
  { key: 'large', label: '大文件去重', icon: CopyOutline },
  { key: 'search', label: '文件检索', icon: SearchOutline },
  { key: 'logs', label: '日志与设置', icon: ShieldCheckmarkOutline },
  { key: 'themes', label: '主题风格', icon: ColorPaletteOutline },
]

const themeDropdownOptions = computed<DropdownOption[]>(() =>
  THEME_PRESETS.map((t) => ({
    key: t.id,
    label: `${t.name}（${t.isDark ? '深色' : '浅色'}）${appStore.themeId === t.id ? ' ✓' : ''}`,
    icon: () =>
      h('span', {
        style: {
          display: 'inline-block',
          width: '10px',
          height: '10px',
          borderRadius: '9999px',
          backgroundColor: t.accent,
          border: '1px solid rgba(255,255,255,0.35)',
        },
      }),
  })),
)

function handleQuickThemeSelect(key: string) {
  appStore.setTheme(key as ThemeId)
}

onMounted(() => {
  appStore.initApp()
})
</script>
