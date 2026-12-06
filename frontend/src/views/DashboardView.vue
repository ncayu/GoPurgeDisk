<template>
  <div class="space-y-5">
    <!-- 顶部横幅与快捷操作 -->
    <div
      class="rounded-xl p-5 border flex flex-wrap items-center justify-between gap-4"
      :class="
        appStore.darkMode
          ? 'bg-gradient-to-r from-slate-900 via-slate-900 to-blue-950/60 border-slate-800'
          : 'bg-gradient-to-r from-white via-blue-50/50 to-indigo-50 border-slate-200'
      "
    >
      <div>
        <div class="flex items-center gap-2.5">
          <h1 class="text-xl font-bold tracking-tight">磁盘概览与健康状态</h1>
          <n-tag :type="appStore.stats.isAdmin ? 'success' : 'warning'" size="small" round>
            {{ appStore.stats.isAdmin ? '管理员权限运行中' : '普通用户权限' }}
          </n-tag>
        </div>
        <p class="text-sm opacity-70 mt-1">
          原生 Go 并发扫描 · 硬编码系统路径白名单保护 · 默认安全移至回收站
        </p>
      </div>
      <div class="flex items-center gap-2.5">
        <n-button type="primary" size="large" @click="appStore.goQuickScan()">
          一键快速扫描垃圾
        </n-button>
        <n-button secondary @click="appStore.refreshOverview()" :loading="appStore.loadingDisks">
          刷新磁盘
        </n-button>
        <n-button
          v-if="!appStore.stats.isAdmin"
          type="warning"
          ghost
          @click="handleRestartAdmin"
        >
          管理员提权重启
        </n-button>
      </div>
    </div>

    <!-- 关键统计指标 -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <n-card size="small" :bordered="true" class="rounded-xl">
        <n-statistic label="累计释放空间" :value="formatBytes(appStore.stats.totalFreedBytes)" />
      </n-card>
      <n-card size="small" :bordered="true" class="rounded-xl">
        <n-statistic label="历史清理次数" :value="appStore.stats.totalCleanCount" />
      </n-card>
      <n-card size="small" :bordered="true" class="rounded-xl">
        <n-statistic label="最近一次清理" :value="appStore.stats.lastCleanAt || '尚未清理'" />
      </n-card>
      <n-card size="small" :bordered="true" class="rounded-xl">
        <n-statistic label="本机总可用空间" :value="formatBytes(totalFreeBytes)" />
      </n-card>
    </div>

    <!-- 逻辑磁盘分区卡片 -->
    <div>
      <div class="flex items-center justify-between mb-3">
        <h2 class="text-base font-semibold">本地磁盘分区 ({{ appStore.disks.length }})</h2>
        <span class="text-xs opacity-60">点击任意分区可立即进入空间可视化分析</span>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
        <n-card
          v-for="disk in appStore.disks"
          :key="disk.drive"
          hoverable
          class="rounded-xl cursor-pointer transition-transform hover:-translate-y-0.5"
          @click="appStore.goAnalyzeDrive(disk.drive + '\\')"
        >
          <div class="flex items-start justify-between mb-3">
            <div>
              <div class="flex items-center gap-2">
                <span class="text-lg font-bold">{{ disk.drive }}</span>
                <span class="text-sm opacity-75">{{ disk.label || '本地磁盘' }}</span>
              </div>
              <div class="flex items-center gap-1.5 mt-1">
                <n-tag size="tiny" :bordered="false" type="info">{{ disk.fileSystem || '未知' }}</n-tag>
                <n-tag size="tiny" :bordered="false">{{ driveTypeLabel(disk.driveType) }}</n-tag>
              </div>
            </div>
            <div class="text-right">
              <div class="text-base font-semibold" :class="usageColorClass(disk.usedPercent)">
                {{ disk.usedPercent.toFixed(1) }}%
              </div>
              <div class="text-xs opacity-60">已用</div>
            </div>
          </div>

          <n-progress
            type="line"
            :percentage="Number(disk.usedPercent.toFixed(1))"
            :status="progressStatus(disk.usedPercent)"
            :show-indicator="false"
            :height="8"
            border-radius="4px"
          />

          <div class="flex justify-between text-xs opacity-75 mt-3">
            <span>已用 {{ formatBytes(disk.usedBytes) }}</span>
            <span>可用 {{ formatBytes(disk.freeBytes) }} / 总计 {{ formatBytes(disk.totalBytes) }}</span>
          </div>
        </n-card>
      </div>
    </div>

    <!-- WinSxS 专项安全瘦身 -->
    <n-card size="small" class="rounded-xl">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <div class="font-semibold flex items-center gap-2">
            <span>Windows 组件存储 (WinSxS) 专项安全瘦身</span>
            <n-tag size="tiny" type="info">原生 DISM</n-tag>
          </div>
          <p class="text-xs opacity-70 mt-1">
            严禁直接删除 WinSxS 目录。此功能调用系统原生
            <code class="px-1 py-0.5 rounded bg-slate-500/20">Dism.exe /online /Cleanup-Image /StartComponentCleanup</code>
            安全压缩过期系统更新组件（需要管理员权限，耗时约 1~5 分钟）。
          </p>
        </div>
        <n-button
          type="info"
          secondary
          :loading="runningDism"
          @click="handleWinSxSCleanup"
        >
          执行 WinSxS 安全瘦身
        </n-button>
      </div>
      <pre
        v-if="dismOutput"
        class="mt-3 p-3 rounded-lg text-xs overflow-auto max-h-40 bg-slate-950/80 text-slate-200 whitespace-pre-wrap"
      >{{ dismOutput }}</pre>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useDialog, useMessage } from 'naive-ui'
import { useAppStore } from '@/stores/appStore'
import { backend } from '@/api/backend'
import { formatBytes } from '@/utils/format'

const appStore = useAppStore()
const message = useMessage()
const dialog = useDialog()

const runningDism = ref(false)
const dismOutput = ref('')

const totalFreeBytes = computed(() =>
  appStore.disks.reduce((acc, d) => acc + (d.freeBytes || 0), 0),
)

function driveTypeLabel(t: string): string {
  if (t === 'Fixed') return '固定硬盘'
  if (t === 'Removable') return '可移动磁盘'
  if (t === 'Network') return '网络驱动器'
  return t
}

function progressStatus(pct: number): 'success' | 'warning' | 'error' {
  if (pct >= 88) return 'error'
  if (pct >= 72) return 'warning'
  return 'success'
}

function usageColorClass(pct: number): string {
  if (pct >= 88) return 'text-red-400'
  if (pct >= 72) return 'text-amber-400'
  return 'text-emerald-400'
}

async function handleRestartAdmin() {
  try {
    await backend.restartAsAdmin()
  } catch (err: any) {
    message.error(String(err))
  }
}

function handleWinSxSCleanup() {
  if (!appStore.stats.isAdmin) {
    dialog.warning({
      title: '需要管理员权限',
      content: '运行 DISM 清理 WinSxS 组件存储需要管理员权限，是否立即通过 UAC 提权重启 GoPurgeDisk？',
      positiveText: '立即提权重启',
      negativeText: '取消',
      onPositiveClick: () => handleRestartAdmin(),
    })
    return
  }

  dialog.info({
    title: '确认执行 WinSxS 组件清理？',
    content: '将调用 Windows 原生 DISM 工具清理已取代的旧版系统组件，过程安全且可能需要数分钟，请耐心等待。',
    positiveText: '开始执行',
    negativeText: '取消',
    onPositiveClick: async () => {
      runningDism.value = true
      dismOutput.value = '正在调用 Dism.exe，请稍候...'
      try {
        const out = await backend.runWinSxSCleanup()
        dismOutput.value = out || 'DISM 执行完成。'
        message.success('WinSxS 组件清理完成')
        await appStore.refreshOverview()
      } catch (err: any) {
        dismOutput.value = String(err)
        message.error('WinSxS 清理失败: ' + String(err))
      } finally {
        runningDism.value = false
      }
    },
  })
}

onMounted(() => {
  appStore.refreshOverview()
})
</script>
