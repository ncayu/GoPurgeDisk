<template>
  <div class="h-full flex flex-col gap-3">
    <!-- 顶部极速搜索栏（Everything 风格） -->
    <div
      class="rounded-2xl border p-3.5 space-y-3 shrink-0"
      :style="{
        backgroundColor: appStore.currentTheme.cardBg,
        borderColor: appStore.currentTheme.borderColor,
      }"
    >
      <!-- 第一行：超大实时搜索框 + 索引操作 -->
      <div class="flex flex-wrap items-center gap-2.5">
        <div class="flex-1 min-w-[260px]">
          <n-input
            ref="searchInputRef"
            v-model:value="query"
            size="large"
            clearable
            placeholder="输入文件名即可毫秒检索（支持空格多词 AND、-排除词、*.mp4 通配符）"
            @keyup.enter="runSearch"
          >
            <template #prefix>
              <n-icon :size="18" :component="SearchOutline" class="opacity-60" />
            </template>
          </n-input>
        </div>

        <!-- 盘符筛选 -->
        <n-select
          v-model:value="selectedDrive"
          :options="driveFilterOptions"
          size="medium"
          class="w-36"
          @update:value="runSearch"
        />

        <!-- 排序选择 -->
        <n-select
          v-model:value="sortKey"
          :options="sortOptions"
          size="medium"
          class="w-36"
          @update:value="runSearch"
        />

        <!-- 建立 / 重建索引 -->
        <n-button
          v-if="!indexStatus.indexing"
          type="primary"
          size="medium"
          @click="openIndexModal"
        >
          {{ indexStatus.indexed ? '重建索引' : '一键建立全盘索引' }}
        </n-button>
        <n-button v-else type="error" secondary size="medium" @click="cancelIndexing">
          停止索引
        </n-button>
      </div>

      <!-- 第二行：类型胶囊筛选 + 选项开关 + 索引状态 -->
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
        <div class="flex items-center gap-1.5 flex-wrap">
          <button
            v-for="ft in filterTypes"
            :key="ft.value"
            class="px-2.5 py-1 rounded-full font-medium transition-all border"
            :style="
              filterType === ft.value
                ? {
                    backgroundColor: appStore.currentTheme.accent,
                    borderColor: appStore.currentTheme.accent,
                    color: '#ffffff',
                  }
                : {
                    borderColor: appStore.currentTheme.borderColor,
                  }
            "
            @click="setFilterType(ft.value)"
          >
            {{ ft.label }}
          </button>
        </div>

        <div class="flex items-center gap-3 flex-wrap">
          <n-checkbox v-model:checked="matchPath" size="small" @update:checked="runSearch">
            匹配路径
          </n-checkbox>
          <n-checkbox v-model:checked="caseSensitive" size="small" @update:checked="runSearch">
            区分大小写
          </n-checkbox>
          <span v-if="indexStatus.indexed" class="opacity-65 font-mono">
            已索引 {{ indexStatus.totalItems.toLocaleString() }} 项 · 更新于 {{ indexStatus.lastIndexedAt }}
          </span>
        </div>
      </div>

      <!-- 索引构建实时进度条 -->
      <div v-if="indexStatus.indexing" class="pt-1">
        <div class="flex items-center justify-between text-xs mb-1">
          <span class="truncate max-w-[68%] opacity-80">
            正在建立索引：{{ indexProgress?.currentPath || '准备扫描磁盘...' }}
          </span>
          <span class="font-mono">
            已索引 <b class="text-blue-400">{{ (indexProgress?.indexedItems || 0).toLocaleString() }}</b> 项 ·
            {{ formatDuration(indexProgress?.elapsedMs || 0) }}
          </span>
        </div>
        <n-progress type="line" :percentage="100" processing :show-indicator="false" :height="5" />
      </div>
    </div>

    <!-- 中部：Everything 风格极速结果表（flex-height + 虚拟滚动） -->
    <div
      class="flex-1 min-h-0 rounded-2xl border flex flex-col overflow-hidden"
      :style="{
        backgroundColor: appStore.currentTheme.cardBg,
        borderColor: appStore.currentTheme.borderColor,
      }"
    >
      <n-data-table
        v-if="indexStatus.indexed && results.length > 0"
        class="flex-1 min-h-0"
        flex-height
        size="small"
        :columns="columns"
        :data="results"
        :row-key="(row: FileSearchItem) => row.path"
        virtual-scroll
        :bordered="false"
        :row-props="rowProps"
      />

      <!-- 未建索引引导态 -->
      <div
        v-else-if="!indexStatus.indexed && !indexStatus.indexing"
        class="flex-1 flex flex-col items-center justify-center p-10 text-center"
      >
        <div
          class="w-16 h-16 rounded-2xl flex items-center justify-center text-3xl mb-3 border"
          :style="{
            backgroundColor: appStore.currentTheme.accentSoft,
            borderColor: appStore.currentTheme.borderColor,
          }"
        >
          ⚡
        </div>
        <h2 class="text-base font-bold">首次使用请先建立本地文件索引</h2>
        <p class="text-xs opacity-65 mt-1 max-w-lg leading-relaxed">
          建立内存索引后，输入任意关键词即可在 <b>10 毫秒内</b> 瞬时检索全盘文件，并自动缓存至本地，下次启动秒开即搜。
        </p>
        <div class="mt-5 flex items-center gap-3">
          <n-button type="primary" size="large" class="px-6 font-semibold" @click="startIndexAllDrives">
            一键索引全部本地磁盘
          </n-button>
          <n-button size="large" secondary @click="openIndexModal">
            自定义选择盘符
          </n-button>
        </div>
      </div>

      <!-- 已建索引但无匹配结果 -->
      <div v-else-if="!indexStatus.indexing" class="flex-1 flex flex-col items-center justify-center p-10 text-center opacity-60">
        <div class="text-3xl mb-2">🔍</div>
        <div class="text-sm font-medium">未找到与 “{{ query }}” 匹配的文件或文件夹</div>
        <div class="text-xs mt-1">试试缩短关键词、勾选“匹配路径”或切换文件类型筛选</div>
      </div>

      <!-- 索引中占位 -->
      <div v-else class="flex-1 flex flex-col items-center justify-center p-10 text-center opacity-75">
        <n-spin size="medium" />
        <div class="text-sm font-medium mt-3">正在极速构建全盘文件索引，请稍候...</div>
        <div class="text-xs opacity-65 mt-1">
          已索引 {{ (indexProgress?.indexedItems || 0).toLocaleString() }} 个对象（完成后将自动缓存到本地）
        </div>
      </div>
    </div>

    <!-- 底部：Everything 风格状态栏 -->
    <div
      class="rounded-xl border px-3.5 py-2 flex flex-wrap items-center justify-between gap-2 text-xs shrink-0"
      :style="{
        backgroundColor: appStore.currentTheme.cardBg,
        borderColor: appStore.currentTheme.borderColor,
      }"
    >
      <div class="truncate max-w-[68%] opacity-80">
        <template v-if="activeItem">
          <span>
            {{ activeItem.isDir ? '文件夹' : `大小: ${formatBytes(activeItem.size)}` }} ·
            修改时间: {{ formatTimestamp(activeItem.modTime) }} ·
            路径: <span class="font-mono">{{ activeItem.path }}</span>
          </span>
        </template>
        <template v-else>
          <span class="opacity-65">提示：双击任意行直接打开文件/目录 · 右侧操作按钮可快速定位或复制路径</span>
        </template>
      </div>
      <div class="font-mono shrink-0 flex items-center gap-3">
        <span>
          匹配 <b>{{ totalMatched.toLocaleString() }}</b> 个对象
          <template v-if="totalMatched > results.length">（显示前 {{ results.length }} 项）</template>
        </span>
        <span class="opacity-70">耗时 {{ searchElapsedMs }} ms</span>
      </div>
    </div>

    <!-- 行右键菜单（仿 Everything） -->
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="ctxMenuX"
      :y="ctxMenuY"
      :options="ctxMenuOptions"
      :show="showCtxMenu"
      :on-clickoutside="() => (showCtxMenu = false)"
      @select="handleCtxMenuSelect"
    />

    <!-- 选择建索引范围弹窗 -->
    <n-modal v-model:show="showIndexModal" preset="card" title="选择要建立索引的磁盘范围" class="max-w-md">
      <div class="space-y-3">
        <p class="text-xs opacity-70">
          勾选需要纳入全局检索的磁盘分区（首次扫描后将自动缓存至本地，重启软件无需重扫）：
        </p>
        <n-checkbox-group v-model:value="selectedIndexDrives">
          <div class="space-y-2">
            <div
              v-for="d in appStore.disks"
              :key="d.drive"
              class="p-2 rounded-lg border flex items-center justify-between text-xs"
              :style="{ borderColor: appStore.currentTheme.borderColor }"
            >
              <n-checkbox :value="d.drive + '\\'">
                <span class="font-semibold">{{ d.drive }}\</span>
                <span class="opacity-70 ml-1.5">{{ d.label || '本地磁盘' }}</span>
              </n-checkbox>
              <span class="font-mono opacity-65">
                已用 {{ formatBytes(d.usedBytes) }} / {{ formatBytes(d.totalBytes) }}
              </span>
            </div>
          </div>
        </n-checkbox-group>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <n-button size="small" @click="showIndexModal = false">取消</n-button>
          <n-button
            type="primary"
            size="small"
            :disabled="selectedIndexDrives.length === 0"
            @click="confirmStartIndex"
          >
            开始建立索引 ({{ selectedIndexDrives.length }} 个分区)
          </n-button>
        </div>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, useDialog, useMessage, type DataTableColumns } from 'naive-ui'
import { SearchOutline } from '@vicons/ionicons5'
import { backend, onEvent } from '@/api/backend'
import { useAppStore } from '@/stores/appStore'
import type { FileSearchItem, SearchIndexProgress, SearchIndexStatus } from '@/types/models'
import { formatBytes, formatDuration, formatTimestamp } from '@/utils/format'

const appStore = useAppStore()
const message = useMessage()
const dialog = useDialog()

const query = ref('')
const selectedDrive = ref('')
const filterType = ref('all')
const matchPath = ref(false)
const caseSensitive = ref(false)
const sortKey = ref('size:desc')

const results = ref<FileSearchItem[]>([])
const totalMatched = ref(0)
const searchElapsedMs = ref(0)
const activeItem = ref<FileSearchItem | null>(null)

const indexStatus = ref<SearchIndexStatus>({
  indexed: false,
  indexing: false,
  totalItems: 0,
  totalFiles: 0,
  totalDirs: 0,
  indexedDrives: [],
  lastIndexedAt: '',
  elapsedMs: 0,
})
const currentIndexTaskId = ref('')
const indexProgress = ref<SearchIndexProgress | null>(null)

const showIndexModal = ref(false)
const selectedIndexDrives = ref<string[]>([])

// 右键菜单状态
const showCtxMenu = ref(false)
const ctxMenuX = ref(0)
const ctxMenuY = ref(0)
const ctxTarget = ref<FileSearchItem | null>(null)

const ctxMenuOptions = [
  { label: '打开', key: 'open' },
  { label: '打开文件路径（资源管理器定位）', key: 'open-path' },
  { type: 'divider', key: 'd1' },
  { label: '复制完整路径', key: 'copy-path' },
  { label: '复制所在目录', key: 'copy-dir' },
  { label: '复制文件名', key: 'copy-name' },
  { type: 'divider', key: 'd2' },
  { label: '移至回收站（安全）', key: 'delete-recycle' },
  { label: '永久删除（不可恢复）', key: 'delete-permanent' },
]

function handleCtxMenuSelect(key: string) {
  showCtxMenu.value = false
  const target = ctxTarget.value
  if (!target) return
  if (key === 'open') {
    openItem(target)
  } else if (key === 'open-path') {
    backend.openInExplorer(target.path)
  } else if (key === 'copy-path') {
    copyText(target.path, '已复制完整路径')
  } else if (key === 'copy-dir') {
    copyText(target.dir, '已复制所在目录路径')
  } else if (key === 'copy-name') {
    copyText(target.name, '已复制文件名')
  } else if (key === 'delete-recycle') {
    deleteItem(target, true)
  } else if (key === 'delete-permanent') {
    deleteItem(target, false)
  }
}

const filterTypes = [
  { label: '全部', value: 'all' },
  { label: '📁 文件夹', value: 'folder' },
  { label: '📄 文件', value: 'file' },
  { label: '🎬 视频', value: 'video' },
  { label: '📑 文档', value: 'document' },
  { label: '🖼️ 图片', value: 'image' },
  { label: '📦 压缩包', value: 'archive' },
  { label: '⚙️ 程序', value: 'executable' },
  { label: '🎵 音频', value: 'audio' },
]

const sortOptions = [
  { label: '大小：从大到小', value: 'size:desc' },
  { label: '大小：从小到大', value: 'size:asc' },
  { label: '修改时间：最新', value: 'modTime:desc' },
  { label: '修改时间：最旧', value: 'modTime:asc' },
  { label: '名称：A → Z', value: 'name:asc' },
  { label: '名称：Z → A', value: 'name:desc' },
]

const driveFilterOptions = computed(() => [
  { label: '全部已索引磁盘', value: '' },
  ...appStore.disks.map((d) => ({
    label: `${d.drive}\\ (${d.label || '本地磁盘'})`,
    value: `${d.drive}\\`,
  })),
])

function getFileIcon(item: FileSearchItem): string {
  if (item.isDir) return '📁'
  const ext = item.ext
  if (['.mp4', '.mkv', '.avi', '.mov', '.wmv', '.flv', '.webm'].includes(ext)) return '🎬'
  if (['.zip', '.rar', '.7z', '.tar', '.gz', '.tgz', '.iso'].includes(ext)) return '📦'
  if (['.exe', '.msi', '.bat', '.cmd', '.ps1'].includes(ext)) return '⚙️'
  if (['.jpg', '.jpeg', '.png', '.gif', '.webp', '.svg', '.bmp'].includes(ext)) return '🖼️'
  if (['.mp3', '.flac', '.wav', '.aac', '.m4a'].includes(ext)) return '🎵'
  if (['.pdf', '.doc', '.docx', '.xls', '.xlsx', '.ppt', '.pptx', '.md', '.txt'].includes(ext)) return '📑'
  return '📄'
}

// 将搜索关键词在文件名中加粗高亮（还原 Everything 效果）
function renderHighlightedName(name: string) {
  const rawTokens = query.value
    .trim()
    .split(/\s+/)
    .filter((t) => t && !t.startsWith('-') && !t.includes('*') && !t.includes('?'))

  if (rawTokens.length === 0) {
    return h('span', { class: 'truncate' }, name)
  }

  const escaped = rawTokens.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  const regex = new RegExp(`(${escaped.join('|')})`, caseSensitive.value ? 'g' : 'gi')
  const parts = name.split(regex)

  return h(
    'span',
    { class: 'truncate' },
    parts.map((part) => {
      if (!part) return null
      const isMatch = rawTokens.some((t) =>
        caseSensitive.value ? part === t : part.toLowerCase() === t.toLowerCase(),
      )
      if (isMatch) {
        return h(
          'mark',
          {
            style: {
              backgroundColor: 'transparent',
              color: appStore.currentTheme.accent,
              fontWeight: '700',
            },
          },
          part,
        )
      }
      return part
    }),
  )
}

const columns: DataTableColumns<FileSearchItem> = [
  {
    title: '名称',
    key: 'name',
    width: 320,
    ellipsis: { tooltip: true },
    render: (row) =>
      h('div', { class: 'flex items-center gap-2 min-w-0' }, [
        h('span', { class: 'shrink-0 text-sm' }, getFileIcon(row)),
        renderHighlightedName(row.name),
      ]),
  },
  {
    title: '路径',
    key: 'dir',
    ellipsis: { tooltip: true },
    render: (row) => h('span', { class: 'text-xs font-mono opacity-75' }, row.dir),
  },
  {
    title: '大小',
    key: 'size',
    width: 105,
    align: 'right',
    render: (row) =>
      h(
        'span',
        { class: 'font-mono text-xs font-medium' },
        row.isDir ? '' : formatBytes(row.size),
      ),
  },
  {
    title: '修改时间',
    key: 'modTime',
    width: 138,
    render: (row) =>
      h('span', { class: 'font-mono text-xs opacity-75' }, formatTimestamp(row.modTime)),
  },
  {
    title: '操作',
    key: 'actions',
    width: 168,
    render: (row) =>
      h('div', { class: 'flex items-center gap-1' }, [
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            type: 'primary',
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              openItem(row)
            },
          },
          { default: () => '打开' },
        ),
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              backend.openInExplorer(row.path)
            },
          },
          { default: () => '定位' },
        ),
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              copyPath(row.path)
            },
          },
          { default: () => '复制' },
        ),
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            type: 'error',
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              deleteItem(row)
            },
          },
          { default: () => '删除' },
        ),
      ]),
  },
]

function rowProps(row: FileSearchItem) {
  const isSelected = activeItem.value?.path === row.path
  return {
    style: isSelected
      ? `cursor: pointer; background-color: ${appStore.currentTheme.accentSoft};`
      : 'cursor: pointer;',
    onClick: () => {
      showCtxMenu.value = false
      activeItem.value = row
    },
    onDblclick: () => {
      showCtxMenu.value = false
      openItem(row)
    },
    onContextmenu: (e: MouseEvent) => {
      e.preventDefault()
      activeItem.value = row
      ctxTarget.value = row
      showCtxMenu.value = false
      ctxMenuX.value = e.clientX
      ctxMenuY.value = e.clientY
      setTimeout(() => {
        showCtxMenu.value = true
      }, 0)
    },
  }
}

async function openItem(row: FileSearchItem) {
  try {
    await backend.openFile(row.path)
  } catch (err: any) {
    message.error('打开失败: ' + String(err))
  }
}

async function copyText(text: string, tip: string) {
  try {
    await navigator.clipboard.writeText(text)
    message.success(tip)
  } catch {
    message.info(text)
  }
}

async function copyPath(path: string) {
  await copyText(path, '已复制完整路径')
}

function deleteItem(row: FileSearchItem, forceRecycle?: boolean) {
  const toRecycle = forceRecycle !== undefined ? forceRecycle : appStore.toRecycleBin
  const fn = toRecycle ? dialog.warning : dialog.error
  fn({
    title: `确认${toRecycle ? '移至回收站' : '永久删除'}？`,
    content: `目标：${row.path}。系统受保护路径将被底层白名单自动拦截。`,
    positiveText: '确认删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        const res = await backend.executeClean({
          taskType: 'analyzer',
          paths: [row.path],
          toRecycleBin: toRecycle,
          emptyRecycleBin: false,
          delayRebootOnLocked: appStore.delayRebootOnLocked,
        })
        if (res.successCount > 0) {
          message.success(`已删除 ${row.name}`)
          results.value = results.value.filter((x) => x.path !== row.path)
          if (activeItem.value?.path === row.path) activeItem.value = null
          await appStore.refreshOverview()
        } else {
          message.warning(res.errors?.[0] || '该目标被跳过或受白名单保护')
        }
      } catch (err: any) {
        message.error(String(err))
      }
    },
  })
}

async function runSearch() {
  if (!indexStatus.value.indexed) return
  const [sortBy, sortOrder] = sortKey.value.split(':') as ['size' | 'modTime' | 'name', 'desc' | 'asc']
  try {
    const resp = await backend.searchFiles({
      query: query.value,
      drive: selectedDrive.value,
      filterType: filterType.value,
      matchPath: matchPath.value,
      caseSensitive: caseSensitive.value,
      sortBy,
      sortOrder,
      limit: 500,
    })
    results.value = resp.items || []
    totalMatched.value = resp.totalMatched || 0
    searchElapsedMs.value = resp.elapsedMs || 0
  } catch (err: any) {
    console.error('检索失败:', err)
  }
}

let debounceTimer: ReturnType<typeof setTimeout> | null = null
watch(query, () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    runSearch()
  }, 80)
})

function setFilterType(val: string) {
  filterType.value = val
  runSearch()
}

function openIndexModal() {
  if (selectedIndexDrives.value.length === 0) {
    selectedIndexDrives.value = appStore.disks
      .filter((d) => d.driveType === 'Fixed')
      .map((d) => `${d.drive}\\`)
  }
  showIndexModal.value = true
}

async function startIndexAllDrives() {
  const roots = appStore.disks
    .filter((d) => d.driveType === 'Fixed')
    .map((d) => `${d.drive}\\`)
  await launchIndexing(roots)
}

async function confirmStartIndex() {
  showIndexModal.value = false
  await launchIndexing([...selectedIndexDrives.value])
}

async function launchIndexing(roots: string[]) {
  indexStatus.value.indexing = true
  indexProgress.value = null
  try {
    currentIndexTaskId.value = await backend.startSearchIndexing(roots)
  } catch (err: any) {
    indexStatus.value.indexing = false
    message.error('启动索引失败: ' + String(err))
  }
}

async function cancelIndexing() {
  if (currentIndexTaskId.value) {
    await backend.cancelTask(currentIndexTaskId.value)
  }
}

const unsubs: Array<() => void> = []

onMounted(async () => {
  if (appStore.disks.length === 0) {
    await appStore.refreshOverview()
  }
  try {
    indexStatus.value = await backend.getSearchIndexStatus()
    if (indexStatus.value.indexed) {
      await runSearch()
    }
  } catch (err) {
    console.error(err)
  }

  unsubs.push(
    onEvent<SearchIndexProgress>('search:index_progress', (p) => {
      indexProgress.value = p
    }),
    onEvent<any>('search:index_completed', async (payload) => {
      if (payload.status) {
        indexStatus.value = payload.status
      } else {
        indexStatus.value.indexing = false
      }
      if (payload.cancelled) {
        message.warning('索引构建已取消')
      } else {
        message.success(
          `索引完成！共索引 ${indexStatus.value.totalItems.toLocaleString()} 个对象，耗时 ${formatDuration(indexStatus.value.elapsedMs)}`,
        )
        await runSearch()
      }
    }),
  )
})

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  unsubs.forEach((f) => f())
})
</script>
