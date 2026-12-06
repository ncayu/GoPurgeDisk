<template>
  <div class="h-full flex flex-col gap-4">
    <div>
      <h1 class="text-lg font-bold">清理日志与安全设置</h1>
      <p class="text-xs opacity-65 mt-0.5">
        所有清理操作均持久化记录于 SQLite (%APPDATA%\GoPurgeDisk\data.db)，支持审计追溯与自定义白名单防护
      </p>
    </div>

    <n-tabs type="line" animated class="flex-1 min-h-0">
      <!-- Tab 1: 清理历史与审计日志 -->
      <n-tab-pane name="logs" tab="清理历史与审计明细">
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
          <n-card size="small" title="清理历史记录" class="lg:col-span-5 rounded-xl">
            <template #header-extra>
              <n-button size="tiny" secondary @click="loadHistory">刷新</n-button>
            </template>
            <div v-if="historyList.length > 0" class="space-y-2 max-h-[460px] overflow-y-auto">
              <div
                v-for="h in historyList"
                :key="h.id"
                class="p-2.5 rounded-lg border cursor-pointer transition-colors"
                :class="
                  selectedHistoryId === h.id
                    ? 'border-blue-500 bg-blue-500/10'
                    : appStore.darkMode
                      ? 'border-slate-800 hover:border-slate-700'
                      : 'border-slate-200 hover:border-slate-300'
                "
                @click="selectHistory(h.id)"
              >
                <div class="flex items-center justify-between text-xs">
                  <div class="flex items-center gap-1.5">
                    <n-tag size="tiny" type="info">{{ categoryLabel(h.taskType) }}</n-tag>
                    <n-tag size="tiny" :type="h.deleteMode === 'recycle_bin' ? 'success' : 'error'">
                      {{ h.deleteMode === 'recycle_bin' ? '回收站' : '彻底删除' }}
                    </n-tag>
                  </div>
                  <span class="font-semibold text-emerald-400">{{ formatBytes(h.freedBytes) }}</span>
                </div>
                <div class="flex items-center justify-between text-[11px] opacity-65 mt-1.5">
                  <span>成功 {{ h.fileCount }} · 跳过 {{ h.skippedCount }}</span>
                  <span>{{ h.createdAt }}</span>
                </div>
              </div>
            </div>
            <div v-else class="py-12 text-center text-xs opacity-50">暂无清理历史记录</div>
          </n-card>

          <n-card size="small" title="操作审计明细（保留最近 30 天）" class="lg:col-span-7 rounded-xl">
            <n-data-table
              v-if="logList.length > 0"
              size="small"
              :columns="logColumns"
              :data="logList"
              :max-height="440"
              virtual-scroll
            />
            <div v-else class="py-16 text-center text-xs opacity-50">
              点击左侧清理历史查看对应文件的审计明细
            </div>
          </n-card>
        </div>
      </n-tab-pane>

      <!-- Tab 2: 白名单与安全策略 -->
      <n-tab-pane name="settings" tab="安全策略与白名单防护">
        <div class="space-y-4 max-w-4xl">
          <n-card size="small" title="删除策略" class="rounded-xl">
            <div class="space-y-3 text-sm">
              <div class="flex items-center justify-between">
                <div>
                  <div class="font-medium">默认移至回收站（安全模式）</div>
                  <div class="text-xs opacity-65">开启后所有删除均调用 Shell API 移至回收站，支持误删恢复</div>
                </div>
                <n-switch v-model:value="appStore.toRecycleBin" />
              </div>
              <n-divider style="margin: 8px 0" />
              <div class="flex items-center justify-between">
                <div>
                  <div class="font-medium">被占用文件标记为“下次重启时删除”</div>
                  <div class="text-xs opacity-65">
                    遇到 ERROR_SHARING_VIOLATION 时调用 MoveFileEx(MOVEFILE_DELAY_UNTIL_REBOOT)，需管理员权限
                  </div>
                </div>
                <n-switch v-model:value="appStore.delayRebootOnLocked" />
              </div>
            </div>
          </n-card>

          <n-card size="small" title="用户自定义白名单（扫描与清理均自动跳过）" class="rounded-xl">
            <div class="flex flex-wrap gap-2 mb-3">
              <n-input v-model:value="newWhitePath" placeholder="输入受保护目录或文件路径" class="flex-1 min-w-[240px]" />
              <n-button secondary @click="pickWhiteFolder">浏览</n-button>
              <n-input v-model:value="newWhiteNote" placeholder="备注（可选）" class="w-44" />
              <n-button type="primary" @click="handleAddWhitelist">添加白名单</n-button>
            </div>

            <div v-if="userWhitelist.length > 0" class="space-y-1.5">
              <div
                v-for="item in userWhitelist"
                :key="item.id"
                class="flex items-center justify-between text-xs p-2 rounded border"
                :class="appStore.darkMode ? 'border-slate-800' : 'border-slate-200'"
              >
                <div class="min-w-0">
                  <div class="font-mono truncate">{{ item.path }}</div>
                  <div v-if="item.note" class="opacity-60">{{ item.note }}</div>
                </div>
                <n-button size="tiny" type="error" quaternary @click="handleRemoveWhitelist(item.id)">
                  移除
                </n-button>
              </div>
            </div>
            <div v-else class="text-xs opacity-50 py-3">暂未添加自定义白名单</div>
          </n-card>

          <n-card size="small" title="内置硬编码系统核心保护白名单（不可修改）" class="rounded-xl">
            <div class="flex flex-wrap gap-2">
              <n-tag v-for="p in hardcodedWhitelist" :key="p" size="small" type="success" :bordered="false">
                🛡 {{ p }}
              </n-tag>
            </div>
          </n-card>
        </div>
      </n-tab-pane>
    </n-tabs>
  </div>
</template>

<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import { NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { backend } from '@/api/backend'
import { useAppStore } from '@/stores/appStore'
import type { CleanHistory, CleanLog, WhitelistItem } from '@/types/models'
import { categoryLabel, formatBytes } from '@/utils/format'

const appStore = useAppStore()
const message = useMessage()

const historyList = ref<CleanHistory[]>([])
const selectedHistoryId = ref<number | null>(null)
const logList = ref<CleanLog[]>([])

const hardcodedWhitelist = ref<string[]>([])
const userWhitelist = ref<WhitelistItem[]>([])
const newWhitePath = ref('')
const newWhiteNote = ref('')

const logColumns: DataTableColumns<CleanLog> = [
  {
    title: '状态',
    key: 'status',
    width: 96,
    render: (row) => {
      const map: Record<string, { label: string; type: 'success' | 'warning' | 'error' | 'info' }> = {
        deleted: { label: '已清理', type: 'success' },
        skipped: { label: '已跳过', type: 'warning' },
        failed: { label: '失败', type: 'error' },
        reboot_scheduled: { label: '重启删除', type: 'info' },
      }
      const cfg = map[row.status] || { label: row.status, type: 'info' }
      return h(NTag, { size: 'tiny', type: cfg.type, bordered: false }, { default: () => cfg.label })
    },
  },
  {
    title: '文件路径',
    key: 'filePath',
    ellipsis: { tooltip: true },
  },
  {
    title: '大小',
    key: 'fileSize',
    width: 95,
    render: (row) => formatBytes(row.fileSize),
  },
  {
    title: '说明',
    key: 'errorMsg',
    width: 180,
    ellipsis: { tooltip: true },
  },
]

async function loadHistory() {
  try {
    historyList.value = (await backend.getCleanHistory(50)) || []
    if (historyList.value.length > 0 && !selectedHistoryId.value) {
      await selectHistory(historyList.value[0].id)
    }
  } catch (err: any) {
    message.error(String(err))
  }
}

async function selectHistory(id: number) {
  selectedHistoryId.value = id
  try {
    logList.value = (await backend.getCleanLogs(id)) || []
  } catch (err: any) {
    message.error(String(err))
  }
}

async function loadWhitelists() {
  try {
    const [hc, uw] = await Promise.all([backend.getHardcodedWhitelist(), backend.listWhitelist()])
    hardcodedWhitelist.value = hc || []
    userWhitelist.value = uw || []
  } catch (err: any) {
    console.error(err)
  }
}

async function pickWhiteFolder() {
  try {
    const dir = await backend.selectDirectory('选择要加入白名单的目录')
    if (dir) newWhitePath.value = dir
  } catch (err: any) {
    message.error(String(err))
  }
}

async function handleAddWhitelist() {
  if (!newWhitePath.value.trim()) {
    message.warning('请输入或选择要保护的路径')
    return
  }
  try {
    await backend.addWhitelist(newWhitePath.value.trim(), newWhiteNote.value.trim())
    newWhitePath.value = ''
    newWhiteNote.value = ''
    message.success('已添加至自定义白名单')
    await loadWhitelists()
  } catch (err: any) {
    message.error(String(err))
  }
}

async function handleRemoveWhitelist(id: number) {
  try {
    await backend.removeWhitelist(id)
    message.success('已移除白名单项')
    await loadWhitelists()
  } catch (err: any) {
    message.error(String(err))
  }
}

onMounted(() => {
  loadHistory()
  loadWhitelists()
})
</script>
