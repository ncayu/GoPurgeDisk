<template>
  <div class="h-full flex flex-col gap-4">
    <!-- 顶部控制栏 -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-lg font-bold">系统与软件垃圾清理</h1>
        <p class="text-xs opacity-65 mt-0.5">
          基于内置规则引擎扫描系统临时文件、浏览器缓存与开发者构建缓存，所有操作受白名单保护
        </p>
      </div>
      <div class="flex items-center gap-2.5">
        <n-button
          v-if="!scanning"
          type="primary"
          @click="startScan"
          :disabled="cleaning || selectedRuleIds.length === 0"
        >
          开始扫描 ({{ selectedRuleIds.length }} 项规则)
        </n-button>
        <n-button v-else type="error" secondary @click="cancelScan">
          停止扫描
        </n-button>
      </div>
    </div>

    <!-- 扫描进度条 -->
    <n-card v-if="scanning || scanProgress" size="small" class="rounded-xl">
      <div class="flex items-center justify-between text-xs mb-1.5">
        <span class="truncate max-w-[68%] opacity-80">
          {{ scanning ? '正在扫描：' + (scanProgress?.currentPath || '初始化...') : '扫描已完成' }}
        </span>
        <span class="font-mono opacity-80">
          已扫描 {{ (scanProgress?.scannedFiles || 0).toLocaleString() }} 个文件 · 发现
          <b class="text-blue-400">{{ formatBytes(scanProgress?.matchedBytes || 0) }}</b>
          · {{ formatDuration(scanProgress?.elapsedMs || 0) }}
        </span>
      </div>
      <n-progress
        type="line"
        :percentage="scanning ? 100 : 100"
        :processing="scanning"
        :status="scanning ? 'info' : 'success'"
        :show-indicator="false"
        :height="6"
      />
    </n-card>

    <!-- 主体：左侧分类规则，右侧文件明细预览 -->
    <div class="flex-1 min-h-0 grid grid-cols-1 lg:grid-cols-12 gap-4">
      <!-- 左侧规则分类列表 -->
      <div class="lg:col-span-6 overflow-y-auto pr-1 space-y-4">
        <div v-for="group in groupedRules" :key="group.key" class="space-y-2">
          <div class="flex items-center justify-between px-1">
            <span class="text-xs font-semibold uppercase tracking-wider opacity-70">
              {{ group.label }}
            </span>
            <n-button text size="tiny" @click="toggleCategory(group.key)">
              全选 / 取消
            </n-button>
          </div>

          <div
            v-for="rule in group.rules"
            :key="rule.id"
            class="rounded-xl border p-3 transition-colors cursor-pointer"
            :class="[
              activeRuleId === rule.id
                ? 'border-blue-500/80 bg-blue-500/10'
                : appStore.darkMode
                  ? 'border-slate-800 bg-slate-900/60 hover:border-slate-700'
                  : 'border-slate-200 bg-white hover:border-slate-300',
            ]"
            @click="activeRuleId = rule.id"
          >
            <div class="flex items-start gap-2.5">
              <n-checkbox
                :checked="selectedRuleIds.includes(rule.id)"
                @update:checked="(v: boolean) => toggleRule(rule.id, v)"
                @click.stop
              />
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-1.5 flex-wrap">
                    <span class="font-medium text-sm">{{ rule.name }}</span>
                    <n-tag
                      size="tiny"
                      :type="rule.risk_level === 'safe' ? 'success' : 'warning'"
                      :bordered="false"
                    >
                      {{ rule.risk_level === 'safe' ? '安全' : '谨慎' }}
                    </n-tag>
                    <n-tag v-if="rule.require_admin" size="tiny" type="error" :bordered="false">
                      需管理员
                    </n-tag>
                  </div>
                  <div class="text-right shrink-0">
                    <template v-if="resultMap[rule.id]">
                      <div class="text-sm font-semibold text-blue-400">
                        {{ formatBytes(resultMap[rule.id].totalBytes) }}
                      </div>
                      <div class="text-[11px] opacity-60">
                        {{ resultMap[rule.id].fileCount.toLocaleString() }} 项
                      </div>
                    </template>
                    <span v-else class="text-xs opacity-45">未扫描</span>
                  </div>
                </div>
                <p class="text-xs opacity-65 mt-1">{{ rule.description }}</p>
                <p
                  v-if="resultMap[rule.id]?.warning"
                  class="text-xs text-amber-400 mt-1"
                >
                  ⚠ {{ resultMap[rule.id].warning }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧明细预览（虚拟滚动表格） -->
      <n-card
        size="small"
        class="lg:col-span-6 rounded-xl flex flex-col min-h-0"
        content-style="display:flex;flex-direction:column;height:100%;min-height:0;"
      >
        <template #header>
          <div class="flex items-center justify-between">
            <span class="text-sm font-semibold">
              {{ activeResult ? `${activeResult.name} — 明细预览` : '点击左侧规则查看待清理明细' }}
            </span>
            <span v-if="activeResult" class="text-xs opacity-70">
              {{ activeResult.fileCount.toLocaleString() }} 项 · {{ formatBytes(activeResult.totalBytes) }}
            </span>
          </div>
        </template>

        <div v-if="activeResult?.specialAction === 'recycle_bin'" class="p-6 text-center opacity-75 text-sm">
          回收站将通过 Win32 原生 <code>SHEmptyRecycleBinW</code> 接口直接安全清空。<br />
          当前回收站包含 <b>{{ activeResult.fileCount }}</b> 个项目，共
          <b>{{ formatBytes(activeResult.totalBytes) }}</b>。
        </div>

        <n-data-table
          v-else-if="activeResult && activeResult.items.length > 0"
          size="small"
          :columns="detailColumns"
          :data="activeResult.items"
          :max-height="420"
          virtual-scroll
          :bordered="false"
        />

        <div v-else class="flex-1 flex items-center justify-center text-xs opacity-50">
          {{ hasScanned ? '该分类下暂无可清理文件' : '请先点击右上角“开始扫描”' }}
        </div>
      </n-card>
    </div>

    <!-- 底部安全清理操作栏 -->
    <n-card size="small" class="rounded-xl">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-4 flex-wrap">
          <div class="text-sm">
            已选中可释放：
            <b class="text-lg text-emerald-400">{{ formatBytes(selectedTotalBytes) }}</b>
            <span class="text-xs opacity-65 ml-1.5">({{ selectedFileCount.toLocaleString() }} 项)</span>
          </div>
          <n-switch v-model:value="appStore.toRecycleBin">
            <template #checked>安全模式：移至回收站</template>
            <template #unchecked>彻底删除：不可恢复</template>
          </n-switch>
        </div>

        <n-button
          type="success"
          size="medium"
          :loading="cleaning"
          :disabled="scanning || (!selectedEmptyRecycleBin && selectedPaths.length === 0)"
          @click="confirmAndClean"
        >
          {{ cleaning ? `正在清理 (${cleanProgressText})` : '执行安全清理' }}
        </n-button>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, useDialog, useMessage, type DataTableColumns } from 'naive-ui'
import { backend, onEvent } from '@/api/backend'
import { useAppStore } from '@/stores/appStore'
import type { CleanProgress, CleanRule, JunkCategoryResult, JunkItem, ScanProgress } from '@/types/models'
import { formatBytes, formatDuration } from '@/utils/format'

const appStore = useAppStore()
const message = useMessage()
const dialog = useDialog()

const rules = ref<CleanRule[]>([])
const selectedRuleIds = ref<string[]>([])
const activeRuleId = ref<string>('')
const results = ref<JunkCategoryResult[]>([])
const hasScanned = ref(false)

const scanning = ref(false)
const currentTaskId = ref('')
const scanProgress = ref<ScanProgress | null>(null)

const cleaning = ref(false)
const cleanProgress = ref<CleanProgress | null>(null)

const resultMap = computed<Record<string, JunkCategoryResult>>(() => {
  const m: Record<string, JunkCategoryResult> = {}
  for (const r of results.value) m[r.ruleId] = r
  return m
})

const activeResult = computed(() => (activeRuleId.value ? resultMap.value[activeRuleId.value] : null))

const groupedRules = computed(() => {
  const defs = [
    { key: 'system', label: '系统垃圾与临时文件' },
    { key: 'browser', label: '浏览器缓存（保留 Cookies 与密码）' },
    { key: 'developer', label: '开发者构建缓存' },
  ]
  return defs
    .map((d) => ({
      ...d,
      rules: rules.value.filter((r) => r.category === d.key),
    }))
    .filter((g) => g.rules.length > 0)
})

const selectedPaths = computed(() => {
  const paths: string[] = []
  for (const r of results.value) {
    if (!selectedRuleIds.value.includes(r.ruleId)) continue
    if (r.specialAction === 'recycle_bin') continue
    for (const item of r.items) paths.push(item.path)
  }
  return paths
})

const selectedEmptyRecycleBin = computed(() => {
  const rb = resultMap.value['sys_recycle_bin']
  return Boolean(rb && selectedRuleIds.value.includes('sys_recycle_bin') && (rb.fileCount > 0 || rb.totalBytes > 0))
})

const selectedTotalBytes = computed(() =>
  results.value
    .filter((r) => selectedRuleIds.value.includes(r.ruleId))
    .reduce((sum, r) => sum + r.totalBytes, 0),
)

const selectedFileCount = computed(() =>
  results.value
    .filter((r) => selectedRuleIds.value.includes(r.ruleId))
    .reduce((sum, r) => sum + r.fileCount, 0),
)

const cleanProgressText = computed(() => {
  if (!cleanProgress.value || cleanProgress.value.totalCount === 0) return '准备中'
  return `${cleanProgress.value.processedCount}/${cleanProgress.value.totalCount}`
})

const detailColumns: DataTableColumns<JunkItem> = [
  {
    title: '文件路径',
    key: 'path',
    ellipsis: { tooltip: true },
  },
  {
    title: '大小',
    key: 'size',
    width: 100,
    render: (row) => formatBytes(row.size),
  },
  {
    title: '操作',
    key: 'actions',
    width: 72,
    render: (row) =>
      h(
        NButton,
        {
          size: 'tiny',
          quaternary: true,
          onClick: () => backend.openInExplorer(row.path),
        },
        { default: () => '定位' },
      ),
  },
]

function toggleRule(id: string, checked: boolean) {
  if (checked) {
    if (!selectedRuleIds.value.includes(id)) selectedRuleIds.value.push(id)
  } else {
    selectedRuleIds.value = selectedRuleIds.value.filter((x) => x !== id)
  }
}

function toggleCategory(cat: string) {
  const catIds = rules.value.filter((r) => r.category === cat).map((r) => r.id)
  const allSelected = catIds.every((id) => selectedRuleIds.value.includes(id))
  if (allSelected) {
    selectedRuleIds.value = selectedRuleIds.value.filter((id) => !catIds.includes(id))
  } else {
    const s = new Set([...selectedRuleIds.value, ...catIds])
    selectedRuleIds.value = Array.from(s)
  }
}

async function startScan() {
  if (scanning.value) return
  scanning.value = true
  results.value = []
  scanProgress.value = null
  try {
    currentTaskId.value = await backend.startJunkScan(selectedRuleIds.value)
  } catch (err: any) {
    scanning.value = false
    message.error('启动扫描失败: ' + String(err))
  }
}

async function cancelScan() {
  if (currentTaskId.value) {
    await backend.cancelTask(currentTaskId.value)
  }
}

function confirmAndClean() {
  const modeLabel = appStore.toRecycleBin ? '移至回收站（可恢复）' : '彻底永久删除（不可恢复！）'
  const doClean = async () => {
    cleaning.value = true
    cleanProgress.value = null
    try {
      const res = await backend.executeClean({
        taskType: 'junk',
        paths: selectedPaths.value,
        toRecycleBin: appStore.toRecycleBin,
        emptyRecycleBin: selectedEmptyRecycleBin.value,
        delayRebootOnLocked: appStore.delayRebootOnLocked,
      })
      message.success(
        `清理完成：成功 ${res.successCount} 项，跳过 ${res.skippedCount} 项，释放 ${formatBytes(res.freedBytes)}`,
      )
      await appStore.refreshOverview()
      await startScan()
    } catch (err: any) {
      message.error('清理失败: ' + String(err))
    } finally {
      cleaning.value = false
    }
  }

  if (!appStore.toRecycleBin) {
    dialog.error({
      title: '高危确认：彻底永久删除',
      content: `即将永久删除 ${selectedFileCount.value.toLocaleString()} 个项目（共 ${formatBytes(selectedTotalBytes.value)}），删除后无法从回收站恢复。确定继续吗？`,
      positiveText: '确认永久删除',
      negativeText: '取消',
      onPositiveClick: doClean,
    })
  } else {
    dialog.info({
      title: '确认执行安全清理',
      content: `清理模式：${modeLabel}。即将处理 ${selectedFileCount.value.toLocaleString()} 个项目（共 ${formatBytes(selectedTotalBytes.value)}）。`,
      positiveText: '开始清理',
      negativeText: '取消',
      onPositiveClick: doClean,
    })
  }
}

const unsubs: Array<() => void> = []

onMounted(async () => {
  try {
    rules.value = await backend.getRules()
    // 默认勾选所有 safe 级别规则
    selectedRuleIds.value = rules.value.filter((r) => r.risk_level === 'safe').map((r) => r.id)
    if (rules.value.length > 0) activeRuleId.value = rules.value[0].id
  } catch (err) {
    console.error(err)
  }

  unsubs.push(
    onEvent<ScanProgress>('scan:progress', (p) => {
      if (p.taskType === 'junk' && p.taskId === currentTaskId.value) {
        scanProgress.value = p
      }
    }),
    onEvent<any>('scan:completed', (payload) => {
      if (payload.taskType !== 'junk' || payload.taskId !== currentTaskId.value) return
      scanning.value = false
      hasScanned.value = true
      results.value = payload.results || []
      if (payload.cancelled) {
        message.warning('垃圾扫描已取消')
      } else if (payload.error) {
        message.error('扫描出错: ' + payload.error)
      }
    }),
    onEvent<CleanProgress>('clean:progress', (p) => {
      cleanProgress.value = p
    }),
  )

  if (appStore.triggerQuickScan) {
    appStore.triggerQuickScan = false
    startScan()
  }
})

watch(
  () => appStore.triggerQuickScan,
  (v) => {
    if (v) {
      appStore.triggerQuickScan = false
      startScan()
    }
  },
)

onBeforeUnmount(() => {
  unsubs.forEach((fn) => fn())
})
</script>
