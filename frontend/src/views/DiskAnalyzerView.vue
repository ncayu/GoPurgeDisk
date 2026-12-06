<template>
  <div class="h-full flex flex-col gap-3">
    <!-- 顶部选择与概览栏（WizTree 风格） -->
    <div
      class="rounded-xl border px-4 py-3 flex flex-wrap items-center justify-between gap-3"
      :class="appStore.darkMode ? 'bg-slate-900/80 border-slate-800' : 'bg-white border-slate-200'"
    >
      <div class="flex items-center gap-2 flex-wrap">
        <span class="text-xs font-medium opacity-75">选择目标：</span>
        <n-select
          v-model:value="targetPath"
          :options="driveOptions"
          filterable
          tag
          size="small"
          placeholder="选择磁盘或输入文件夹路径"
          class="w-64"
        />
        <n-button size="small" secondary @click="pickFolder">选择文件夹</n-button>
        <n-button
          v-if="!scanning"
          type="primary"
          size="small"
          @click="startAnalysis"
          :disabled="!targetPath"
        >
          开始扫描
        </n-button>
        <n-button v-else type="error" size="small" secondary @click="cancelAnalysis">
          停止扫描
        </n-button>
      </div>

      <!-- 扫描汇总信息 -->
      <div v-if="analysis" class="flex items-center gap-4 text-xs flex-wrap">
        <span>
          扫描耗时：<b class="text-emerald-400">{{ formatDuration(analysis.elapsedMs) }}</b>
        </span>
        <span>
          已统计大小：<b class="text-blue-400">{{ formatBytes(analysis.totalBytes) }}</b>
        </span>
        <span>
          文件：<b>{{ analysis.totalFiles.toLocaleString() }}</b>
        </span>
        <span>
          文件夹：<b>{{ analysis.totalDirs.toLocaleString() }}</b>
        </span>
        <n-button size="tiny" quaternary @click="showTreemap = !showTreemap">
          {{ showTreemap ? '隐藏矩形树图' : '显示矩形树图' }}
        </n-button>
      </div>
    </div>

    <!-- 实时扫描进度条 -->
    <n-card v-if="scanning" size="small" class="rounded-xl">
      <div class="flex items-center justify-between text-xs mb-1.5">
        <span class="truncate max-w-[65%] opacity-80">
          正在扫描：{{ scanProgress?.currentPath || targetPath }}
        </span>
        <span class="font-mono opacity-80">
          {{ (scanProgress?.scannedFiles || 0).toLocaleString() }} 文件 ·
          <b class="text-blue-400">{{ formatBytes(scanProgress?.matchedBytes || 0) }}</b> ·
          {{ formatDuration(scanProgress?.elapsedMs || 0) }}
        </span>
      </div>
      <n-progress type="line" :percentage="100" processing :show-indicator="false" :height="6" />
    </n-card>

    <!-- 中部主区域：严格上下分区，左右等高 100% 铺满不留白 -->
    <div class="flex-1 min-h-0 grid grid-cols-1 lg:grid-cols-12 gap-3 overflow-hidden">
      <!-- 左侧：树查看 & 文件查看 -->
      <div
        class="lg:col-span-8 rounded-xl border flex flex-col min-h-0 overflow-hidden p-2.5"
        :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 mb-2 shrink-0">
          <n-radio-group v-model:value="viewMode" size="small">
            <n-radio-button value="tree">树查看（按大小排序）</n-radio-button>
            <n-radio-button value="files">
              文件查看（Top {{ analysis ? analysis.topFiles.length.toLocaleString() : 0 }} 排行）
            </n-radio-button>
          </n-radio-group>

          <!-- 树查看排序控制 -->
          <div v-if="viewMode === 'tree'" class="flex items-center gap-2 text-xs">
            <span class="opacity-65">排序：</span>
            <n-select
              v-model:value="treeSortOrder"
              :options="[
                { label: '按大小从大到小', value: 'desc' },
                { label: '按大小从小到大', value: 'asc' },
              ]"
              size="tiny"
              class="w-36"
            />
          </div>

          <!-- 文件查看搜索与扩展名过滤 -->
          <div v-else class="flex items-center gap-2 flex-wrap">
            <n-input
              v-model:value="fileKeyword"
              size="tiny"
              clearable
              placeholder="搜索文件名或路径..."
              class="w-44"
            />
            <n-tag
              v-if="selectedExtFilter"
              size="small"
              closable
              type="info"
              @close="selectedExtFilter = ''"
            >
              扩展名: {{ selectedExtFilter }}
            </n-tag>
            <n-button
              v-if="checkedFilePaths.length > 0"
              size="tiny"
              type="warning"
              :loading="cleaning"
              @click="cleanCheckedFiles"
            >
              清理选中 ({{ checkedFilePaths.length }})
            </n-button>
          </div>
        </div>

        <!-- 视图 1：树查看（flex-height 自动 100% 撑满，底部绝不留空黑区） -->
        <div v-if="viewMode === 'tree'" class="flex-1 min-h-0 flex flex-col">
          <n-data-table
            v-if="treeTableData.length > 0"
            class="flex-1 min-h-0"
            flex-height
            size="small"
            :columns="treeColumns"
            :data="treeTableData"
            :row-key="(row: TreeRow) => row.rowKey"
            v-model:expanded-row-keys="expandedKeys"
            :bordered="false"
            :row-props="treeRowProps"
          />
          <div v-else class="flex-1 flex items-center justify-center text-xs opacity-50">
            请选择磁盘或文件夹并点击“开始扫描”
          </div>
        </div>

        <!-- 视图 2：文件查看（flex-height + 虚拟滚动，100% 撑满） -->
        <div v-else class="flex-1 min-h-0 flex flex-col">
          <n-data-table
            v-if="filteredTopFiles.length > 0"
            class="flex-1 min-h-0"
            flex-height
            size="small"
            :columns="fileColumns"
            :data="filteredTopFiles"
            :row-key="(row: RankedFileItem) => row.path"
            v-model:checked-row-keys="checkedFilePaths"
            virtual-scroll
            :bordered="false"
          />
          <div v-else class="flex-1 flex items-center justify-center text-xs opacity-50">
            {{ analysis ? '没有匹配当前筛选条件的文件' : '请先执行扫描' }}
          </div>
        </div>
      </div>

      <!-- 右侧：扩展名空间占比统计（与左侧面板严格等高） -->
      <div
        class="lg:col-span-4 rounded-xl border flex flex-col min-h-0 overflow-hidden"
        :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
      >
        <div
          class="px-3.5 py-2.5 border-b flex items-center justify-between shrink-0"
          :class="appStore.darkMode ? 'border-slate-800' : 'border-slate-200'"
        >
          <span class="text-sm font-semibold">扩展名占用排行</span>
          <span class="text-[11px] opacity-60">点击扩展名可筛选文件</span>
        </div>

        <div class="flex-1 min-h-0 overflow-y-auto p-2.5">
          <div v-if="analysis && analysis.extStats.length > 0" class="space-y-1.5">
            <div
              v-for="(item, idx) in analysis.extStats"
              :key="item.ext"
              class="px-2 py-1.5 rounded-lg border cursor-pointer transition-colors text-xs"
              :class="[
                selectedExtFilter === item.ext
                  ? 'border-blue-500 bg-blue-500/15'
                  : appStore.darkMode
                    ? 'border-slate-800/80 hover:border-slate-700 bg-slate-900/40'
                    : 'border-slate-200 hover:border-slate-300 bg-slate-50',
              ]"
              @click="filterByExt(item.ext)"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <span
                    class="w-2.5 h-2.5 rounded-sm shrink-0"
                    :style="{ backgroundColor: extPalette[idx % extPalette.length] }"
                  ></span>
                  <span class="font-mono font-semibold truncate">{{ item.ext }}</span>
                  <span class="opacity-55 shrink-0">{{ item.fileCount.toLocaleString() }} 个</span>
                </div>
                <div class="flex items-center gap-2 shrink-0 font-mono">
                  <span class="opacity-70">{{ item.percent.toFixed(1) }}%</span>
                  <span class="font-semibold">{{ formatBytes(item.totalBytes) }}</span>
                </div>
              </div>
              <div class="mt-1 h-1.5 rounded-full bg-slate-500/20 overflow-hidden">
                <div
                  class="h-full rounded-full"
                  :style="{
                    width: Math.min(100, Math.max(1.5, item.percent)) + '%',
                    backgroundColor: extPalette[idx % extPalette.length],
                  }"
                ></div>
              </div>
            </div>
          </div>
          <div v-else class="h-full flex items-center justify-center text-xs opacity-50">
            扫描后展示各文件类型占用统计
          </div>
        </div>
      </div>
    </div>

    <!-- 底部：联动 Treemap 矩形树图（支持滚轮缩放、高度切换与全屏放大） -->
    <div
      v-if="showTreemap && treemapNode"
      :class="
        treemapFullscreen
          ? 'fixed inset-3 z-50 rounded-2xl border shadow-2xl flex flex-col p-3 backdrop-blur-md ' +
            (appStore.darkMode ? 'bg-slate-950/95 border-slate-700' : 'bg-white/95 border-slate-300')
          : 'rounded-xl border shrink-0 flex flex-col p-2.5 ' +
            (appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200')
      "
      :style="
        treemapFullscreen
          ? undefined
          : { height: treemapTall ? 'clamp(460px, 60vh, 620px)' : 'clamp(340px, 46vh, 440px)' }
      "
    >
      <div class="flex flex-wrap items-center justify-between gap-2 mb-2 text-xs">
        <div class="flex items-center gap-1.5 flex-wrap min-w-0">
          <n-button size="tiny" secondary :disabled="treemapStack.length <= 1" @click="goBackTreemap">
            返回上级
          </n-button>
          <template v-for="(n, idx) in treemapStack" :key="n.path + idx">
            <span v-if="idx > 0" class="opacity-40">/</span>
            <button
              class="px-1.5 py-0.5 rounded hover:bg-blue-500/20 truncate max-w-[180px]"
              :class="idx === treemapStack.length - 1 ? 'font-semibold text-blue-400' : 'opacity-75'"
              @click="jumpTreemap(idx)"
            >
              {{ n.name }}
            </button>
          </template>
        </div>

        <div class="flex items-center gap-1.5 shrink-0">
          <span class="opacity-70 mr-1 hidden sm:inline">
            当前视图：<b>{{ formatBytes(treemapNode.size) }}</b>（滚轮缩放 · 拖拽平移 · 左键下钻）
          </span>
          <n-button size="tiny" secondary @click="treemapRef?.resetView()" title="重置缩放视角">
            重置
          </n-button>
          <n-button
            v-if="!treemapFullscreen"
            size="tiny"
            secondary
            @click="toggleTall"
          >
            {{ treemapTall ? '标准高度' : '加高视图' }}
          </n-button>
          <n-button
            size="tiny"
            type="primary"
            :secondary="!treemapFullscreen"
            @click="toggleFullscreen"
          >
            {{ treemapFullscreen ? '退出全屏 (Esc)' : '⛶ 全屏放大' }}
          </n-button>
        </div>
      </div>

      <div class="flex-1 min-h-0">
        <TreemapChart
          ref="treemapRef"
          :node="treemapNode"
          :dark-mode="appStore.darkMode"
          :expanded="treemapFullscreen || treemapTall"
          :fullscreen="treemapFullscreen"
          @drill="handleTreemapDrill"
          @open-explorer="openExplorer"
          @copy-path="copyPath"
          @delete-recycle="(n) => deleteSinglePath(n.path, n.name, n.size, true)"
          @delete-permanent="(n) => deleteSinglePath(n.path, n.name, n.size, false)"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, useDialog, useMessage, type DataTableColumns } from 'naive-ui'
import TreemapChart from '@/components/TreemapChart.vue'
import { backend, onEvent } from '@/api/backend'
import { useAppStore } from '@/stores/appStore'
import type { DiskAnalysisResult, FileNode, RankedFileItem, ScanProgress } from '@/types/models'
import { formatBytes, formatDuration, formatTimestamp } from '@/utils/format'

interface TreeRow {
  rowKey: string
  name: string
  path: string
  size: number
  isDir: boolean
  fileCount: number
  dirCount: number
  modTime: number
  parentPercent: number
  raw: FileNode
  children?: TreeRow[]
}

const extPalette = [
  '#3b82f6',
  '#10b981',
  '#f59e0b',
  '#8b5cf6',
  '#06b6d4',
  '#ec4899',
  '#ef4444',
  '#14b8a6',
  '#6366f1',
  '#84cc16',
]

const appStore = useAppStore()
const message = useMessage()
const dialog = useDialog()

const targetPath = ref('')
const scanning = ref(false)
const cleaning = ref(false)
const currentTaskId = ref('')
const scanProgress = ref<ScanProgress | null>(null)
const analysis = ref<DiskAnalysisResult | null>(null)

const viewMode = ref<'tree' | 'files'>('tree')
const treeSortOrder = ref<'desc' | 'asc'>('desc')
const expandedKeys = ref<string[]>([])

const fileKeyword = ref('')
const selectedExtFilter = ref('')
const checkedFilePaths = ref<string[]>([])

const showTreemap = ref(true)
const treemapTall = ref(false)
const treemapFullscreen = ref(false)
const treemapRef = ref<InstanceType<typeof TreemapChart> | null>(null)
const treemapStack = ref<FileNode[]>([])

const driveOptions = computed(() =>
  appStore.disks.map((d) => ({
    label: `[${d.drive}] ${d.label || '本地磁盘'} (已用 ${formatBytes(d.usedBytes)} / ${formatBytes(d.totalBytes)})`,
    value: `${d.drive}\\`,
  })),
)

const treemapNode = computed<FileNode | null>(() =>
  treemapStack.value.length > 0 ? treemapStack.value[treemapStack.value.length - 1] : null,
)

function buildTreeRows(node: FileNode, parentSize: number, order: 'desc' | 'asc', prefix = '0'): TreeRow {
  const pct = parentSize > 0 ? (node.size / parentSize) * 100 : 100
  let children: TreeRow[] | undefined
  if (node.children && node.children.length > 0) {
    const sorted = [...node.children].sort((a, b) =>
      order === 'desc' ? b.size - a.size : a.size - b.size,
    )
    children = sorted.map((c, idx) => buildTreeRows(c, node.size, order, `${prefix}-${idx}`))
  }
  return {
    rowKey: `${node.path}::${prefix}`,
    name: node.name,
    path: node.path,
    size: node.size,
    isDir: node.isDir,
    fileCount: node.fileCount,
    dirCount: node.dirCount || 0,
    modTime: node.modTime || 0,
    parentPercent: Math.min(100, Math.max(0, pct)),
    raw: node,
    children,
  }
}

const treeTableData = computed<TreeRow[]>(() => {
  if (!analysis.value?.root) return []
  return [buildTreeRows(analysis.value.root, analysis.value.root.size, treeSortOrder.value)]
})

const filteredTopFiles = computed<RankedFileItem[]>(() => {
  if (!analysis.value?.topFiles) return []
  const kw = fileKeyword.value.trim().toLowerCase()
  const ext = selectedExtFilter.value
  return analysis.value.topFiles.filter((f) => {
    if (ext && f.ext !== ext) return false
    if (kw && !f.name.toLowerCase().includes(kw) && !f.path.toLowerCase().includes(kw)) return false
    return true
  })
})

function renderPercentBar(pct: number) {
  return h('div', { class: 'flex items-center gap-1.5' }, [
    h('div', { class: 'w-14 h-2.5 rounded bg-slate-500/20 overflow-hidden shrink-0' }, [
      h('div', {
        class: 'h-full bg-blue-500 rounded',
        style: { width: `${Math.min(100, Math.max(pct > 0 ? 2 : 0, pct))}%` },
      }),
    ]),
    h('span', { class: 'text-[11px] font-mono opacity-80 w-10 text-right' }, `${pct.toFixed(1)}%`),
  ])
}

const treeColumns: DataTableColumns<TreeRow> = [
  {
    title: '文件夹 / 文件',
    key: 'name',
    ellipsis: { tooltip: true },
    render: (row) =>
      h('span', { class: 'font-medium' }, `${row.isDir ? '📁 ' : '📄 '}${row.name}`),
  },
  {
    title: '父级百分比',
    key: 'parentPercent',
    width: 118,
    render: (row) => renderPercentBar(row.parentPercent),
  },
  {
    title: '大小',
    key: 'size',
    width: 98,
    render: (row) => h('span', { class: 'font-mono font-semibold' }, formatBytes(row.size)),
  },
  {
    title: '文件数',
    key: 'fileCount',
    width: 82,
    render: (row) => row.fileCount.toLocaleString(),
  },
  {
    title: '文件夹',
    key: 'dirCount',
    width: 72,
    render: (row) => (row.isDir ? row.dirCount.toLocaleString() : '-'),
  },
  {
    title: '修改时间',
    key: 'modTime',
    width: 132,
    render: (row) => formatTimestamp(row.modTime),
  },
  {
    title: '操作',
    key: 'actions',
    width: 108,
    render: (row) => {
      if (row.name.startsWith('<其他')) return null
      return h('div', { class: 'flex items-center gap-1' }, [
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              openExplorer(row.path)
            },
          },
          { default: () => '定位' },
        ),
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            type: 'error',
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              deleteSinglePath(row.path, row.name, row.size, appStore.toRecycleBin)
            },
          },
          { default: () => '删除' },
        ),
      ])
    },
  },
]

const fileColumns: DataTableColumns<RankedFileItem> = [
  { type: 'selection' },
  {
    title: '文件名',
    key: 'name',
    width: 210,
    ellipsis: { tooltip: true },
    sorter: (a, b) => a.name.localeCompare(b.name),
  },
  {
    title: '占比',
    key: 'percent',
    width: 112,
    render: (row) => renderPercentBar(row.percent),
  },
  {
    title: '大小',
    key: 'size',
    width: 102,
    defaultSortOrder: 'descend',
    sorter: (a, b) => a.size - b.size,
    render: (row) => h('span', { class: 'font-mono font-semibold text-blue-400' }, formatBytes(row.size)),
  },
  {
    title: '完整路径',
    key: 'path',
    ellipsis: { tooltip: true },
  },
  {
    title: '修改时间',
    key: 'modTime',
    width: 132,
    sorter: (a, b) => a.modTime - b.modTime,
    render: (row) => formatTimestamp(row.modTime),
  },
  {
    title: '操作',
    key: 'actions',
    width: 70,
    render: (row) =>
      h(
        NButton,
        { size: 'tiny', quaternary: true, onClick: () => openExplorer(row.path) },
        { default: () => '定位' },
      ),
  },
]

function treeRowProps(row: TreeRow) {
  return {
    style: 'cursor: pointer;',
    onClick: () => {
      if (row.isDir && row.raw.children && row.raw.children.length > 0) {
        treemapStack.value = [analysis.value!.root, ...(row.raw.path === analysis.value!.root.path ? [] : [row.raw])]
      }
    },
  }
}

function filterByExt(ext: string) {
  if (selectedExtFilter.value === ext) {
    selectedExtFilter.value = ''
  } else {
    selectedExtFilter.value = ext
    viewMode.value = 'files'
  }
}

async function pickFolder() {
  try {
    const dir = await backend.selectDirectory('选择要扫描排序的文件夹')
    if (dir) targetPath.value = dir
  } catch (err: any) {
    message.error(String(err))
  }
}

async function startAnalysis() {
  if (!targetPath.value || scanning.value) return
  scanning.value = true
  scanProgress.value = null
  analysis.value = null
  treemapStack.value = []
  checkedFilePaths.value = []
  selectedExtFilter.value = ''
  try {
    currentTaskId.value = await backend.startDiskAnalysis(targetPath.value)
  } catch (err: any) {
    scanning.value = false
    message.error('启动扫描失败: ' + String(err))
  }
}

async function cancelAnalysis() {
  if (currentTaskId.value) await backend.cancelTask(currentTaskId.value)
}

function handleTreemapDrill(node: FileNode) {
  treemapStack.value = [...treemapStack.value, node]
}

function goBackTreemap() {
  if (treemapStack.value.length > 1) {
    treemapStack.value = treemapStack.value.slice(0, -1)
  }
}

function jumpTreemap(idx: number) {
  treemapStack.value = treemapStack.value.slice(0, idx + 1)
}

async function openExplorer(path: string) {
  try {
    await backend.openInExplorer(path)
  } catch (err: any) {
    message.error(String(err))
  }
}

async function copyPath(path: string) {
  try {
    await navigator.clipboard.writeText(path)
    message.success('已复制路径到剪贴板')
  } catch {
    message.info(path)
  }
}

function deleteSinglePath(path: string, name: string, size: number, toRecycleBin: boolean) {
  const mode = toRecycleBin ? '移至回收站（安全）' : '永久删除（不可恢复）'
  const fn = toRecycleBin ? dialog.warning : dialog.error
  fn({
    title: `确认${mode}？`,
    content: `目标：${path}（${formatBytes(size)}）。系统关键路径将被底层白名单自动拦截保护。`,
    positiveText: toRecycleBin ? '确认移至回收站' : '确认永久删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        const res = await backend.executeClean({
          taskType: 'analyzer',
          paths: [path],
          toRecycleBin,
          emptyRecycleBin: false,
          delayRebootOnLocked: appStore.delayRebootOnLocked,
        })
        if (res.successCount > 0) {
          message.success(`已清理 ${name}，释放 ${formatBytes(res.freedBytes || size)}`)
          await appStore.refreshOverview()
          await startAnalysis()
        } else {
          message.warning(res.errors?.[0] || '该目标被跳过或受白名单保护')
        }
      } catch (err: any) {
        message.error(String(err))
      }
    },
  })
}

function cleanCheckedFiles() {
  const paths = [...checkedFilePaths.value]
  if (paths.length === 0) return
  const toRecycleBin = appStore.toRecycleBin
  const fn = toRecycleBin ? dialog.warning : dialog.error
  fn({
    title: `确认清理选中的 ${paths.length} 个文件？`,
    content: `当前模式：${toRecycleBin ? '移至回收站（可恢复）' : '彻底永久删除（不可恢复）'}。`,
    positiveText: '确认清理',
    negativeText: '取消',
    onPositiveClick: async () => {
      cleaning.value = true
      try {
        const res = await backend.executeClean({
          taskType: 'analyzer',
          paths,
          toRecycleBin,
          emptyRecycleBin: false,
          delayRebootOnLocked: appStore.delayRebootOnLocked,
        })
        message.success(
          `清理完成：成功 ${res.successCount} 项，跳过 ${res.skippedCount} 项，释放 ${formatBytes(res.freedBytes)}`,
        )
        checkedFilePaths.value = []
        await appStore.refreshOverview()
        await startAnalysis()
      } catch (err: any) {
        message.error(String(err))
      } finally {
        cleaning.value = false
      }
    },
  })
}

const unsubs: Array<() => void> = []

function toggleTall() {
  treemapTall.value = !treemapTall.value
  setTimeout(() => {
    treemapRef.value?.resetView()
  }, 50)
}

function toggleFullscreen() {
  treemapFullscreen.value = !treemapFullscreen.value
  // 切换全屏后确保强制重置并重新计算布局，避免残留缩放或错乱
  setTimeout(() => {
    treemapRef.value?.resetView()
  }, 50)
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && treemapFullscreen.value) {
    toggleFullscreen()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  if (appStore.targetAnalyzeDrive) {
    targetPath.value = appStore.targetAnalyzeDrive
    appStore.targetAnalyzeDrive = ''
    startAnalysis()
  } else if (appStore.disks.length > 0 && !targetPath.value) {
    targetPath.value = `${appStore.disks[0].drive}\\`
  }

  unsubs.push(
    onEvent<ScanProgress>('scan:progress', (p) => {
      if (p.taskType === 'analyze' && p.taskId === currentTaskId.value) {
        scanProgress.value = p
      }
    }),
    onEvent<any>('scan:completed', (payload) => {
      if (payload.taskType !== 'analyze' || payload.taskId !== currentTaskId.value) return
      scanning.value = false
      if (payload.analysis) {
        analysis.value = payload.analysis as DiskAnalysisResult
        if (analysis.value.root) {
          treemapStack.value = [analysis.value.root]
          // 默认展开根节点，方便直接看到一级目录的大小排序
          expandedKeys.value = [`${analysis.value.root.path}::0`]
        }
      }
      if (payload.cancelled) {
        message.warning('空间分析已取消，以下为部分结果')
      } else if (payload.error) {
        message.error(payload.error)
      }
    }),
  )
})

watch(
  () => appStore.targetAnalyzeDrive,
  (v) => {
    if (v) {
      targetPath.value = v
      appStore.targetAnalyzeDrive = ''
      startAnalysis()
    }
  },
)

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  unsubs.forEach((f) => f())
})
</script>
