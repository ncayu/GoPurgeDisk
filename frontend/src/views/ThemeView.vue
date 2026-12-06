<template>
  <div class="space-y-5 max-w-5xl">
    <!-- 顶部说明卡片 -->
    <div
      class="rounded-2xl border p-5 flex flex-wrap items-center justify-between gap-4"
      :style="{
        backgroundColor: appStore.currentTheme.cardBg,
        borderColor: appStore.currentTheme.borderColor,
      }"
    >
      <div class="flex items-center gap-3.5">
        <div
          class="w-11 h-11 rounded-xl flex items-center justify-center text-xl text-white shadow-md shrink-0"
          :style="{ backgroundColor: appStore.currentTheme.accent }"
        >
          🎨
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h1 class="text-lg font-bold tracking-tight">主题外观与配色风格</h1>
            <n-tag size="tiny" round type="primary" :bordered="false">
              当前：{{ appStore.currentTheme.name }}
            </n-tag>
          </div>
          <p class="text-xs opacity-65 mt-0.5">
            内置 {{ THEME_PRESETS.length }} 套精选深色与浅色主题，点击卡片立即全局生效并自动持久保存至本地配置数据库
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <n-radio-group v-model:value="filterMode" size="small">
          <n-radio-button value="all">全部 ({{ THEME_PRESETS.length }})</n-radio-button>
          <n-radio-button value="dark">深色 ({{ darkCount }})</n-radio-button>
          <n-radio-button value="light">浅色 ({{ lightCount }})</n-radio-button>
        </n-radio-group>
        <n-button size="small" secondary @click="selectTheme('midnight', '深海星夜')">
          恢复默认
        </n-button>
      </div>
    </div>

    <!-- 主题画廊网格 -->
    <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
      <div
        v-for="theme in filteredThemes"
        :key="theme.id"
        class="rounded-2xl border p-4 cursor-pointer transition-all hover:-translate-y-0.5"
        :style="{
          backgroundColor: appStore.currentTheme.cardBg,
          borderColor:
            appStore.themeId === theme.id
              ? theme.accent
              : appStore.currentTheme.borderColor,
          boxShadow:
            appStore.themeId === theme.id
              ? `0 0 0 2px ${theme.accent}55`
              : undefined,
        }"
        @click="selectTheme(theme.id, theme.name)"
      >
        <!-- 迷你桌面界面缩略图预览 -->
        <div
          class="h-28 rounded-xl border overflow-hidden flex mb-3.5"
          :style="{
            backgroundColor: theme.appBg,
            borderColor: theme.borderColor,
          }"
        >
          <!-- 迷你侧边栏 -->
          <div
            class="w-14 p-2 flex flex-col gap-1.5 border-r"
            :style="{
              backgroundColor: theme.sidebarBg,
              borderColor: theme.borderColor,
            }"
          >
            <div class="w-5 h-5 rounded-md" :style="{ backgroundColor: theme.accent }"></div>
            <div class="h-2 rounded-full w-full mt-1" :style="{ backgroundColor: theme.accent }"></div>
            <div class="h-1.5 rounded-full w-4/5 opacity-30" :style="{ backgroundColor: theme.textColor }"></div>
            <div class="h-1.5 rounded-full w-3/4 opacity-25" :style="{ backgroundColor: theme.textColor }"></div>
            <div class="h-1.5 rounded-full w-4/5 opacity-20" :style="{ backgroundColor: theme.textColor }"></div>
          </div>

          <!-- 迷你主内容区 -->
          <div class="flex-1 p-2.5 flex flex-col justify-between gap-2">
            <div class="flex items-center justify-between">
              <div class="h-2 rounded-full w-20 opacity-60" :style="{ backgroundColor: theme.textColor }"></div>
              <div class="h-3.5 w-10 rounded-md" :style="{ backgroundColor: theme.accent }"></div>
            </div>
            <div class="grid grid-cols-3 gap-1.5 flex-1">
              <div
                class="rounded-lg border p-1.5 flex flex-col justify-between"
                :style="{ backgroundColor: theme.cardBg, borderColor: theme.borderColor }"
              >
                <div class="h-1.5 w-8 rounded opacity-35" :style="{ backgroundColor: theme.textColor }"></div>
                <div class="h-1.5 w-full rounded" :style="{ backgroundColor: theme.previewColors[2] }"></div>
              </div>
              <div
                class="rounded-lg border p-1.5 flex flex-col justify-between"
                :style="{ backgroundColor: theme.cardBg, borderColor: theme.borderColor }"
              >
                <div class="h-1.5 w-8 rounded opacity-35" :style="{ backgroundColor: theme.textColor }"></div>
                <div class="h-1.5 w-4/5 rounded" :style="{ backgroundColor: theme.previewColors[3] }"></div>
              </div>
              <div
                class="rounded-lg border p-1.5 flex flex-col justify-between"
                :style="{ backgroundColor: theme.cardBg, borderColor: theme.borderColor }"
              >
                <div class="h-1.5 w-8 rounded opacity-35" :style="{ backgroundColor: theme.textColor }"></div>
                <div class="h-1.5 w-3/5 rounded opacity-50" :style="{ backgroundColor: theme.previewColors[2] }"></div>
              </div>
            </div>
          </div>
        </div>

        <!-- 主题名称与色板 -->
        <div class="flex items-start justify-between gap-2">
          <div>
            <div class="flex items-center gap-2">
              <span class="font-bold text-sm">{{ theme.name }}</span>
              <n-tag size="tiny" :bordered="false" :type="theme.isDark ? 'info' : 'warning'">
                {{ theme.isDark ? '深色' : '浅色' }}
              </n-tag>
              <n-tag
                v-if="appStore.themeId === theme.id"
                size="tiny"
                round
                type="success"
                :bordered="false"
              >
                ✓ 使用中
              </n-tag>
            </div>
            <p class="text-xs opacity-65 mt-1">{{ theme.subtitle }}</p>
          </div>
        </div>

        <!-- 配色圆点展示 -->
        <div class="flex items-center justify-between mt-3 pt-2.5 border-t" :style="{ borderColor: appStore.currentTheme.borderColor }">
          <div class="flex items-center gap-1.5">
            <span
              v-for="(c, idx) in theme.previewColors"
              :key="idx"
              class="w-4 h-4 rounded-full border border-white/20 shadow-sm"
              :style="{ backgroundColor: c }"
            ></span>
          </div>
          <span
            class="text-xs font-medium"
            :style="{ color: appStore.themeId === theme.id ? theme.accent : undefined }"
          >
            {{ appStore.themeId === theme.id ? '当前主题' : '点击切换 →' }}
          </span>
        </div>
      </div>
    </div>

    <!-- 实时控件风格预览条 -->
    <div
      class="rounded-2xl border p-4 flex flex-wrap items-center justify-between gap-4"
      :style="{
        backgroundColor: appStore.currentTheme.cardBg,
        borderColor: appStore.currentTheme.borderColor,
      }"
    >
      <div class="text-xs opacity-75">当前主题实时控件预览：</div>
      <div class="flex items-center gap-3 flex-wrap">
        <n-button type="primary" size="small">主操作按钮</n-button>
        <n-button type="primary" secondary size="small">次级按钮</n-button>
        <n-tag type="primary" round size="small">主题徽章</n-tag>
        <div class="w-36">
          <n-progress
            type="line"
            :percentage="68"
            :color="appStore.currentTheme.accent"
            :show-indicator="false"
            :height="8"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useMessage } from 'naive-ui'
import { useAppStore } from '@/stores/appStore'
import { THEME_PRESETS, type ThemeId } from '@/themes/presets'

const appStore = useAppStore()
const message = useMessage()

const filterMode = ref<'all' | 'dark' | 'light'>('all')
const darkCount = computed(() => THEME_PRESETS.filter((t) => t.isDark).length)
const lightCount = computed(() => THEME_PRESETS.filter((t) => !t.isDark).length)
const filteredThemes = computed(() => {
  if (filterMode.value === 'dark') return THEME_PRESETS.filter((t) => t.isDark)
  if (filterMode.value === 'light') return THEME_PRESETS.filter((t) => !t.isDark)
  return THEME_PRESETS
})

function selectTheme(id: ThemeId, name: string) {
  appStore.setTheme(id)
  message.success(`已切换并保存主题：${name}`)
}
</script>
