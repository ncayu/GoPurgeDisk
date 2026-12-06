<template>
  <div class="h-full flex flex-col gap-4">
    <!-- 顶部 Hero 控制栏 -->
    <div
      class="rounded-2xl border p-4 transition-all"
      :class="
        appStore.darkMode
          ? 'bg-gradient-to-r from-slate-900 via-slate-900 to-indigo-950/70 border-slate-800/90 shadow-lg shadow-black/25'
          : 'bg-gradient-to-r from-white via-blue-50/40 to-indigo-50/80 border-slate-200/90 shadow-sm'
      "
    >
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div class="flex items-center gap-3.5">
          <div
            class="w-11 h-11 rounded-xl flex items-center justify-center text-xl shadow-md shrink-0 transition-all"
            :class="
              activeTab === 'large'
                ? 'bg-gradient-to-br from-blue-500 to-cyan-500 text-white shadow-blue-500/20'
                : 'bg-gradient-to-br from-violet-500 to-fuchsia-500 text-white shadow-violet-500/20'
            "
          >
            {{ activeTab === 'large' ? '📦' : '🧬' }}
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h1 class="text-lg font-bold tracking-tight">大文件去重中心</h1>
              <n-tag size="tiny" round :bordered="false" :type="activeTab === 'large' ? 'info' : 'success'">
                {{ activeTab === 'large' ? '大体积定位' : '三阶段哈希查重' }}
              </n-tag>
            </div>
            <p class="text-xs opacity-65 mt-0.5">
              {{
                activeTab === 'large'
                  ? '极速定位占用磁盘空间的视频、镜像、压缩包与日志，支持按类型胶囊精准筛选清理'
                  : '大小分组 → 首尾 4KB xxHash64 → 全量 SHA-256 精确校验，100% 识别重复副本并智能保留正本'
              }}
            </p>
          </div>
        </div>

        <!-- 目标路径选择胶囊 -->
        <div
          class="flex items-center gap-2 p-1.5 rounded-xl border"
          :class="appStore.darkMode ? 'bg-slate-950/75 border-slate-800' : 'bg-white/90 border-slate-200'"
        >
          <span class="text-xs opacity-60 pl-2">扫描范围</span>
          <n-select
            v-model:value="targetPath"
            :options="driveOptions"
            filterable
            tag
            size="small"
            placeholder="选择磁盘或目录"
            class="w-56"
          />
          <n-button size="small" secondary @click="pickFolder">浏览目录</n-button>
        </div>
      </div>

      <!-- 模式切换与阈值分段栏 -->
      <div
        class="flex flex-wrap items-center justify-between gap-3 mt-4 pt-3 border-t"
        :class="appStore.darkMode ? 'border-slate-800/80' : 'border-slate-200/80'"
      >
        <div
          class="inline-flex p-1 rounded-xl border"
          :class="appStore.darkMode ? 'bg-slate-950/80 border-slate-800' : 'bg-slate-100 border-slate-200'"
        >
          <button
            class="px-4 py-1.5 rounded-lg text-xs font-semibold transition-all flex items-center gap-1.5"
            :class="
              activeTab === 'large'
                ? 'bg-gradient-to-r from-blue-600 to-cyan-600 text-white shadow-sm'
                : appStore.darkMode
                  ? 'text-slate-400 hover:text-slate-200'
                  : 'text-slate-600 hover:text-slate-900'
            "
            @click="activeTab = 'large'"
          >
            <span>📊 大文件查找</span>
            <span
              v-if="largeFiles.length > 0"
              class="px-1.5 py-0.2 rounded-full text-[10px]"
              :class="activeTab === 'large' ? 'bg-white/20 text-white' : 'bg-slate-500/20'"
            >
              {{ largeFiles.length }}
            </span>
          </button>
          <button
            class="px-4 py-1.5 rounded-lg text-xs font-semibold transition-all flex items-center gap-1.5"
            :class="
              activeTab === 'duplicate'
                ? 'bg-gradient-to-r from-violet-600 to-fuchsia-600 text-white shadow-sm'
                : appStore.darkMode
                  ? 'text-slate-400 hover:text-slate-200'
                  : 'text-slate-600 hover:text-slate-900'
            "
            @click="activeTab = 'duplicate'"
          >
            <span>🧬 重复文件去重</span>
            <span
              v-if="dupGroups.length > 0"
              class="px-1.5 py-0.2 rounded-full text-[10px]"
              :class="activeTab === 'duplicate' ? 'bg-white/20 text-white' : 'bg-slate-500/20'"
            >
              {{ dupGroups.length }} 组
            </span>
          </button>
        </div>

        <!-- 右侧阈值与扫描按钮 -->
        <div v-if="activeTab === 'large'" class="flex items-center gap-2.5 flex-wrap">
          <div class="flex items-center gap-1">
            <span class="text-xs opacity-65 mr-1">体积阈值:</span>
            <button
              v-for="opt in largeThresholdOptions"
              :key="opt.value"
              class="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors border"
              :class="
                largeMinMB === opt.value
                  ? 'border-blue-500 bg-blue-500/15 text-blue-400'
                  : appStore.darkMode
                    ? 'border-slate-800 text-slate-400 hover:border-slate-700'
                    : 'border-slate-200 text-slate-600 hover:border-slate-300'
              "
              @click="largeMinMB = opt.value"
            >
              {{ opt.label }}
            </button>
          </div>
          <n-button
            v-if="!scanningLarge"
            type="primary"
            size="small"
            class="px-4 font-semibold"
            @click="startLargeScan"
            :disabled="!targetPath"
          >
            开始扫描大文件
          </n-button>
          <n-button v-else type="error" size="small" secondary @click="cancelLarge">
            停止扫描
          </n-button>
        </div>

        <div v-else class="flex items-center gap-2.5 flex-wrap">
          <div class="flex items-center gap-1">
            <span class="text-xs opacity-65 mr-1">最小体积:</span>
            <button
              v-for="opt in dupThresholdOptions"
              :key="opt.value"
              class="px-2.5 py-1 rounded-lg text-xs font-medium transition-colors border"
              :class="
                dupMinMB === opt.value
                  ? 'border-violet-500 bg-violet-500/15 text-violet-400'
                  : appStore.darkMode
                    ? 'border-slate-800 text-slate-400 hover:border-slate-700'
                    : 'border-slate-200 text-slate-600 hover:border-slate-300'
              "
              @click="dupMinMB = opt.value"
            >
              {{ opt.label }}
            </button>
          </div>
          <n-button
            v-if="!scanningDup"
            color="#7c3aed"
            size="small"
            class="px-4 font-semibold"
            @click="startDupScan"
            :disabled="!targetPath"
          >
            开始三阶段查重
          </n-button>
          <n-button v-else type="error" size="small" secondary @click="cancelDup">
            停止查重
          </n-button>
        </div>
      </div>
    </div>

    <!-- ==================== Tab 1: 大文件查找 ==================== -->
    <template v-if="activeTab === 'large'">
      <!-- 扫描进度卡片 -->
      <div
        v-if="scanningLarge"
        class="rounded-2xl border p-4"
        :class="appStore.darkMode ? 'bg-slate-900/80 border-blue-500/40' : 'bg-blue-50/60 border-blue-200'"
      >
        <div class="flex items-center justify-between text-xs mb-2">
          <div class="flex items-center gap-2 min-w-0">
            <span class="inline-block w-2.5 h-2.5 rounded-full bg-blue-500 animate-ping"></span>
            <span class="font-medium truncate max-w-[460px]">
              正在扫描：{{ largeProgress?.currentPath || targetPath }}
            </span>
          </div>
          <div class="font-mono shrink-0 flex items-center gap-3">
            <span>已遍历 <b>{{ (largeProgress?.scannedFiles || 0).toLocaleString() }}</b></span>
            <span class="text-blue-400">
              命中 <b>{{ (largeProgress?.matchedFiles || 0).toLocaleString() }}</b> ({{ formatBytes(largeProgress?.matchedBytes || 0) }})
            </span>
            <span class="opacity-65">{{ formatDuration(largeProgress?.elapsedMs || 0) }}</span>
          </div>
        </div>
        <n-progress type="line" :percentage="100" processing :show-indicator="false" :height="6" border-radius="4px" />
      </div>

      <!-- 大文件 KPI 概览条 -->
      <div v-if="largeFiles.length > 0" class="grid grid-cols-2 lg:grid-cols-4 gap-3">
        <div
          class="rounded-xl border px-4 py-3 relative overflow-hidden"
          :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
        >
          <div class="absolute top-0 left-0 w-1 h-full bg-blue-500"></div>
          <div class="text-[11px] opacity-60">发现大文件</div>
          <div class="text-xl font-bold mt-0.5">
            {{ largeFiles.length.toLocaleString() }} <span class="text-xs font-normal opacity-60">个</span>
          </div>
        </div>
        <div
          class="rounded-xl border px-4 py-3 relative overflow-hidden"
          :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
        >
          <div class="absolute top-0 left-0 w-1 h-full bg-cyan-500"></div>
          <div class="text-[11px] opacity-60">大文件总占用</div>
          <div class="text-xl font-bold text-cyan-400 mt-0.5">{{ formatBytes(totalLargeBytes) }}</div>
        </div>
        <div
          class="rounded-xl border px-4 py-3 relative overflow-hidden"
          :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
        >
          <div class="absolute top-0 left-0 w-1 h-full bg-amber-500"></div>
          <div class="text-[11px] opacity-60">最大单文件</div>
          <div class="text-xl font-bold text-amber-400 mt-0.5">{{ formatBytes(maxLargeFileBytes) }}</div>
        </div>
        <div
          class="rounded-xl border px-4 py-3 relative overflow-hidden"
          :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
        >
          <div class="absolute top-0 left-0 w-1 h-full bg-emerald-500"></div>
          <div class="text-[11px] opacity-60">已勾选预计释放</div>
          <div class="text-xl font-bold text-emerald-400 mt-0.5">{{ formatBytes(selectedLargeBytes) }}</div>
        </div>
      </div>

      <!-- 分类胶囊筛选 + 搜索栏 -->
      <div v-if="largeFiles.length > 0" class="flex flex-wrap items-center justify-between gap-2.5">
        <div class="flex items-center gap-1.5 flex-wrap">
          <button
            v-for="cat in categoryPills"
            :key="cat.value"
            class="px-3 py-1.5 rounded-full text-xs font-medium transition-all flex items-center gap-1.5 border"
            :class="
              largeCategoryFilter === cat.value
                ? 'border-blue-500 bg-blue-600 text-white shadow-sm'
                : appStore.darkMode
                  ? 'border-slate-800 bg-slate-900/70 text-slate-300 hover:border-slate-700'
                  : 'border-slate-200 bg-white text-slate-700 hover:border-slate-300'
            "
            @click="largeCategoryFilter = cat.value"
          >
            <span>{{ cat.icon }}</span>
            <span>{{ cat.label }}</span>
            <span
              class="text-[10px] px-1.5 rounded-full"
              :class="largeCategoryFilter === cat.value ? 'bg-white/20 text-white' : 'bg-slate-500/20 opacity-80'"
            >
              {{ cat.count }}
            </span>
          </button>
        </div>

        <div class="flex items-center gap-2">
          <n-button size="tiny" secondary @click="toggleSelectAllFilteredLarge">
            {{ allFilteredLargeSelected ? '取消全选' : '全选当前列表' }}
          </n-button>
          <n-input
            v-model:value="largeSearchKeyword"
            size="small"
            clearable
            placeholder="搜索文件名或路径..."
            class="w-52"
          />
        </div>
      </div>

      <!-- 大文件虚拟滚动列表 / 精致引导态 -->
      <div
        class="flex-1 min-h-0 rounded-2xl border overflow-hidden flex flex-col"
        :class="appStore.darkMode ? 'bg-slate-900/60 border-slate-800' : 'bg-white border-slate-200'"
      >
        <n-data-table
          v-if="filteredLargeFiles.length > 0"
          size="small"
          :columns="largeColumns"
          :data="filteredLargeFiles"
          :row-key="(row: LargeFileItem) => row.path"
          v-model:checked-row-keys="selectedLargePaths"
          :max-height="390"
          virtual-scroll
          :bordered="false"
        />

        <!-- 精致大文件空状态引导 -->
        <div v-else-if="!scanningLarge" class="flex-1 flex flex-col items-center justify-center p-8">
          <template v-if="largeFiles.length === 0">
            <div class="text-center max-w-2xl">
              <div
                class="w-14 h-14 mx-auto rounded-2xl bg-gradient-to-br from-blue-500/20 to-cyan-500/20 border border-blue-500/30 flex items-center justify-center text-3xl mb-3"
              >
                📦
              </div>
              <h2 class="text-base font-bold">快速定位磁盘中的大体积文件</h2>
              <p class="text-xs opacity-65 mt-1">
                多线程并发扫描指定磁盘或文件夹，自动按文件类型归类并从大到小排列
              </p>

              <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 mt-6 text-left">
                <div
                  v-for="card in largeIntroCards"
                  :key="card.title"
                  class="rounded-xl border p-3"
                  :class="appStore.darkMode ? 'bg-slate-950/60 border-slate-800/90' : 'bg-slate-50 border-slate-200'"
                >
                  <div class="text-xl mb-1">{{ card.icon }}</div>
                  <div class="text-xs font-semibold">{{ card.title }}</div>
                  <div class="text-[11px] opacity-60 mt-0.5">{{ card.desc }}</div>
                </div>
              </div>

              <div class="mt-6">
                <n-button
                  type="primary"
                  size="large"
                  class="px-8 font-semibold rounded-xl"
                  :disabled="!targetPath"
                  @click="startLargeScan"
                >
                  立即扫描 {{ targetPath || '磁盘' }}（&gt; {{ largeMinMB }}MB）
                </n-button>
              </div>
            </div>
          </template>
          <template v-else>
            <div class="text-3xl mb-2">📭</div>
            <div class="text-sm font-semibold">当前筛选条件下暂无匹配文件</div>
            <p class="text-xs opacity-60 mt-1">尝试切换其他分类胶囊或清空搜索关键词</p>
          </template>
        </div>
      </div>

      <!-- 底部批量操作栏 -->
      <div
        v-if="largeFiles.length > 0"
        class="rounded-xl border px-4 py-2.5 flex flex-wrap items-center justify-between gap-3"
        :class="appStore.darkMode ? 'bg-slate-900/90 border-slate-800' : 'bg-white border-slate-200'"
      >
        <div class="flex items-center gap-4 text-xs">
          <span>
            已勾选 <b class="text-sm text-blue-400">{{ selectedLargePaths.length }}</b> 个文件，预计释放
            <b class="text-sm text-emerald-400">{{ formatBytes(selectedLargeBytes) }}</b>
          </span>
          <n-switch v-model:value="appStore.toRecycleBin" size="small">
            <template #checked>安全模式：移至回收站</template>
            <template #unchecked>彻底永久删除</template>
          </n-switch>
        </div>
        <n-button
          type="warning"
          size="small"
          class="px-4 font-semibold"
          :disabled="selectedLargePaths.length === 0 || cleaning"
          :loading="cleaning"
          @click="cleanSelected(selectedLargePaths, 'large_file')"
        >
          清理选中大文件 ({{ selectedLargePaths.length }})
        </n-button>
      </div>
    </template>

    <!-- ==================== Tab 2: 重复文件去重 ==================== -->
    <template v-else>
      <!-- 三阶段查重进度卡片 -->
      <div
        v-if="scanningDup"
        class="rounded-2xl border p-4"
        :class="appStore.darkMode ? 'bg-slate-900/80 border-violet-500/40' : 'bg-violet-50/60 border-violet-200'"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 mb-2.5">
          <div class="flex items-center gap-2 text-xs">
            <span
              v-for="(step, idx) in dupSteps"
              :key="step"
              class="px-2.5 py-1 rounded-full font-medium transition-all"
              :class="
                currentDupStepIndex === idx
                  ? 'bg-violet-600 text-white shadow-sm'
                  : currentDupStepIndex > idx
                    ? 'bg-emerald-500/20 text-emerald-400'
                    : 'bg-slate-500/15 opacity-55'
              "
            >
              {{ currentDupStepIndex > idx ? '✓ ' : '' }}{{ step }}
            </span>
          </div>
          <span class="text-xs font-mono opacity-75">
            {{ (dupProgress?.scannedFiles || 0).toLocaleString() }} 文件 · {{ formatDuration(dupProgress?.elapsedMs || 0) }}
          </span>
        </div>
        <div class="text-xs opacity-75 truncate mb-2">
          当前处理：{{ dupProgress?.currentPath || targetPath }}
        </div>
        <n-progress type="line" :percentage="100" color="#8b5cf6" processing :show-indicator="false" :height="6" border-radius="4px" />
      </div>

      <!-- 重复文件 KPI 概览 + 智能策略栏 -->
      <template v-if="dupGroups.length > 0">
        <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
          <div
            class="rounded-xl border px-4 py-2.5 relative overflow-hidden"
            :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
          >
            <div class="absolute top-0 left-0 w-1 h-full bg-violet-500"></div>
            <div class="text-[11px] opacity-60">重复文件组</div>
            <div class="text-lg font-bold mt-0.5">{{ dupGroups.length }} <span class="text-xs font-normal opacity-60">组</span></div>
          </div>
          <div
            class="rounded-xl border px-4 py-2.5 relative overflow-hidden"
            :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
          >
            <div class="absolute top-0 left-0 w-1 h-full bg-fuchsia-500"></div>
            <div class="text-[11px] opacity-60">冗余副本数</div>
            <div class="text-lg font-bold text-fuchsia-400 mt-0.5">{{ totalDupRedundantCount }} <span class="text-xs font-normal opacity-60">个</span></div>
          </div>
          <div
            class="rounded-xl border px-4 py-2.5 relative overflow-hidden"
            :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
          >
            <div class="absolute top-0 left-0 w-1 h-full bg-emerald-500"></div>
            <div class="text-[11px] opacity-60">总计可释放空间</div>
            <div class="text-lg font-bold text-emerald-400 mt-0.5">{{ formatBytes(totalDupReclaimableBytes) }}</div>
          </div>
          <div
            class="rounded-xl border px-4 py-2.5 relative overflow-hidden"
            :class="appStore.darkMode ? 'bg-slate-900/75 border-slate-800' : 'bg-white border-slate-200'"
          >
            <div class="absolute top-0 left-0 w-1 h-full bg-amber-500"></div>
            <div class="text-[11px] opacity-60">当前已勾选释放</div>
            <div class="text-lg font-bold text-amber-400 mt-0.5">{{ formatBytes(selectedDupBytes) }}</div>
          </div>
        </div>

        <!-- 智能选择与排序工具栏 -->
        <div class="flex flex-wrap items-center justify-between gap-2.5">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="text-xs opacity-65">智能去重策略：</span>
            <n-button size="tiny" secondary type="info" @click="smartSelectDuplicates('newest')">
              ✨ 保留最新一份
            </n-button>
            <n-button size="tiny" secondary @click="smartSelectDuplicates('oldest')">
              保留最旧一份
            </n-button>
            <n-button size="tiny" secondary @click="smartSelectDuplicates('shortest')">
              保留最短路径
            </n-button>
            <n-button v-if="selectedDupPaths.length > 0" size="tiny" quaternary @click="selectedDupPaths = []">
              清空勾选
            </n-button>
          </div>

          <div class="flex items-center gap-2 flex-wrap">
            <n-select
              v-model:value="dupSortBy"
              size="tiny"
              class="w-36"
              :options="[
                { label: '按可释放空间排序', value: 'reclaimable' },
                { label: '按单文件大小排序', value: 'size' },
                { label: '按副本数量排序', value: 'count' },
              ]"
            />
            <n-input
              v-model:value="dupSearchKeyword"
              size="tiny"
              clearable
              placeholder="过滤文件名或路径..."
              class="w-44"
            />
          </div>
        </div>
      </template>

      <!-- 重复文件分组卡片列表 / 精致漏斗引导态 -->
      <div class="flex-1 min-h-0 overflow-y-auto pr-1 space-y-3">
        <template v-if="filteredDupGroups.length > 0">
          <div
            v-for="(g, idx) in filteredDupGroups"
            :key="g.hash"
            class="rounded-2xl border overflow-hidden transition-all"
            :class="
              appStore.darkMode
                ? 'bg-slate-900/75 border-slate-800 hover:border-violet-500/40'
                : 'bg-white border-slate-200 hover:border-violet-300 shadow-sm'
            "
          >
            <!-- 组头部 -->
            <div
              class="px-4 py-2.5 flex flex-wrap items-center justify-between gap-2 border-b"
              :class="appStore.darkMode ? 'bg-slate-950/60 border-slate-800/80' : 'bg-slate-50 border-slate-200/80'"
            >
              <div class="flex items-center gap-2.5 text-xs flex-wrap min-w-0">
                <span class="px-2 py-0.5 rounded-md bg-violet-500/20 text-violet-400 font-bold">
                  #{{ idx + 1 }}
                </span>
                <span class="font-semibold text-sm truncate max-w-[260px]" :title="g.files[0]?.name">
                  {{ g.files[0]?.name }}
                </span>
                <n-tag size="tiny" :bordered="false" type="info">
                  单文件 {{ formatBytes(g.size) }} × {{ g.count }} 份
                </n-tag>
                <button
                  class="opacity-55 hover:opacity-100 font-mono text-[11px] transition-opacity"
                  :title="'点击复制完整 SHA-256: ' + g.hash"
                  @click="copyHash(g.hash)"
                >
                  SHA256: {{ g.hash.slice(0, 14) }}… 📋
                </button>
              </div>
              <div class="flex items-center gap-2 shrink-0">
                <span class="text-xs px-2.5 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 font-semibold">
                  可释放 {{ formatBytes(g.reclaimableBytes) }}
                </span>
                <n-button size="tiny" secondary type="warning" @click="selectGroupRedundant(g)">
                  勾选本组副本
                </n-button>
              </div>
            </div>

            <!-- 组内重复文件列表 -->
            <div class="divide-y" :class="appStore.darkMode ? 'divide-slate-800/60' : 'divide-slate-100'">
              <div
                v-for="f in g.files"
                :key="f.path"
                class="px-4 py-2.5 flex items-center justify-between gap-3 transition-colors"
                :class="[
                  selectedDupPaths.includes(f.path)
                    ? appStore.darkMode
                      ? 'bg-amber-500/10'
                      : 'bg-amber-50'
                    : appStore.darkMode
                      ? 'hover:bg-slate-800/40'
                      : 'hover:bg-slate-50',
                ]"
              >
                <div class="flex items-start gap-3 min-w-0 flex-1">
                  <n-checkbox
                    class="mt-0.5"
                    :checked="selectedDupPaths.includes(f.path)"
                    @update:checked="(v: boolean) => toggleDupPath(f.path, v)"
                  />
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2 flex-wrap">
                      <span class="text-xs font-semibold truncate">{{ f.name }}</span>
                      <n-tag v-if="f.recommendedKeep" size="tiny" type="success" round :bordered="false">
                        ★ 建议保留
                      </n-tag>
                      <n-tag v-else size="tiny" type="warning" round :bordered="false">
                        重复副本
                      </n-tag>
                    </div>
                    <div class="text-[11px] opacity-60 font-mono truncate mt-0.5" :title="f.path">
                      {{ f.path }}
                    </div>
                  </div>
                </div>

                <div class="flex items-center gap-3 shrink-0 text-xs">
                  <span class="opacity-60 font-mono">{{ formatTimestamp(f.modTime) }}</span>
                  <n-button size="tiny" secondary @click="backend.openInExplorer(f.path)">
                    定位
                  </n-button>
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- 重复文件精致引导空状态（三阶段漏斗可视化） -->
        <div
          v-else-if="!scanningDup"
          class="h-full min-h-[340px] rounded-2xl border flex flex-col items-center justify-center p-8"
          :class="
            appStore.darkMode
              ? 'bg-gradient-to-b from-slate-900/70 to-slate-950/80 border-slate-800'
              : 'bg-gradient-to-b from-white to-slate-50 border-slate-200'
          "
        >
          <template v-if="dupGroups.length === 0">
            <div class="text-center max-w-3xl w-full">
              <div
                class="w-14 h-14 mx-auto rounded-2xl bg-gradient-to-br from-violet-500/20 to-fuchsia-500/20 border border-violet-500/30 flex items-center justify-center text-3xl mb-3"
              >
                🧬
              </div>
              <h2 class="text-base font-bold">三阶段漏斗高精度文件去重</h2>
              <p class="text-xs opacity-65 mt-1">
                毫秒级过滤海量非重复文件，仅对疑似重复项执行精确校验，兼顾极致速度与 100% 零误判
              </p>

              <!-- 三阶段可视化卡片 -->
              <div class="grid grid-cols-1 md:grid-cols-3 gap-3 mt-6 text-left">
                <div
                  v-for="stage in dupFunnelCards"
                  :key="stage.step"
                  class="rounded-xl border p-4 relative overflow-hidden"
                  :class="appStore.darkMode ? 'bg-slate-950/70 border-slate-800' : 'bg-white border-slate-200 shadow-sm'"
                >
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-xs font-bold px-2 py-0.5 rounded-md" :class="stage.badgeClass">
                      {{ stage.step }}
                    </span>
                    <span class="text-lg">{{ stage.icon }}</span>
                  </div>
                  <div class="text-sm font-semibold">{{ stage.title }}</div>
                  <p class="text-[11px] opacity-65 mt-1 leading-relaxed">{{ stage.desc }}</p>
                </div>
              </div>

              <div class="mt-6 flex items-center justify-center gap-3">
                <n-button
                  color="#7c3aed"
                  size="large"
                  class="px-8 font-semibold rounded-xl"
                  :disabled="!targetPath"
                  @click="startDupScan"
                >
                  立即开始查重（{{ targetPath || '请选择路径' }} · ≥ {{ dupMinMB }}MB）
                </n-button>
              </div>
            </div>
          </template>
          <template v-else>
            <div class="text-3xl mb-2">🔍</div>
            <div class="text-sm font-semibold">没有匹配当前关键词的重复文件组</div>
          </template>
        </div>
      </div>

      <!-- 底部重复文件批量清理栏 -->
      <div
        v-if="dupGroups.length > 0"
        class="rounded-xl border px-4 py-2.5 flex flex-wrap items-center justify-between gap-3"
        :class="appStore.darkMode ? 'bg-slate-900/90 border-slate-800' : 'bg-white border-slate-200'"
      >
        <div class="flex items-center gap-4 text-xs">
          <span>
            已勾选 <b class="text-sm text-violet-400">{{ selectedDupPaths.length }}</b> 个重复副本，将释放
            <b class="text-sm text-emerald-400">{{ formatBytes(selectedDupBytes) }}</b>
          </span>
          <n-switch v-model:value="appStore.toRecycleBin" size="small">
            <template #checked>安全模式：移至回收站</template>
            <template #unchecked>彻底永久删除</template>
          </n-switch>
        </div>
        <n-button
          type="warning"
          size="small"
          class="px-4 font-semibold"
          :disabled="selectedDupPaths.length === 0 || cleaning"
          :loading="cleaning"
          @click="cleanSelected(selectedDupPaths, 'duplicate')"
        >
          清理选中重复副本 ({{ selectedDupPaths.length }})
        </n-button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref } from 'vue'
import { NButton, NTag, useDialog, useMessage, type DataTableColumns } from 'naive-ui'
import { backend, onEvent } from '@/api/backend'
import { useAppStore } from '@/stores/appStore'
import type { DuplicateGroup, LargeFileItem, ScanProgress } from '@/types/models'
import { categoryLabel, formatBytes, formatDuration, formatTimestamp } from '@/utils/format'

const appStore = useAppStore()
const message = useMessage()
const dialog = useDialog()

const activeTab = ref<'large' | 'duplicate'>('large')
const targetPath = ref('')
const cleaning = ref(false)

// 大文件状态
const largeMinMB = ref(100)
const largeCategoryFilter = ref('all')
const largeSearchKeyword = ref('')
const scanningLarge = ref(false)
const largeTaskId = ref('')
const largeProgress = ref<ScanProgress | null>(null)
const largeFiles = ref<LargeFileItem[]>([])
const selectedLargePaths = ref<string[]>([])

// 重复文件状态
const dupMinMB = ref(10)
const dupSearchKeyword = ref('')
const dupSortBy = ref<'reclaimable' | 'size' | 'count'>('reclaimable')
const scanningDup = ref(false)
const dupTaskId = ref('')
const dupProgress = ref<ScanProgress | null>(null)
const dupGroups = ref<DuplicateGroup[]>([])
const selectedDupPaths = ref<string[]>([])

const dupSteps = ['1. 大小分组', '2. 首尾 4KB xxHash64', '3. 全量 SHA-256']
const currentDupStepIndex = computed(() => {
  const ph = dupProgress.value?.phase || ''
  if (ph.includes('3/3')) return 2
  if (ph.includes('2/3')) return 1
  return 0
})

const largeIntroCards = [
  { icon: '🎬', title: '高清视频', desc: 'MP4 / MKV / MOV 等大体积媒体' },
  { icon: '📦', title: '压缩归档', desc: 'ZIP / RAR / 7Z 历史打包文件' },
  { icon: '💿', title: '系统镜像', desc: 'ISO / VHDX / VMDK 虚拟机磁盘' },
  { icon: '📜', title: '日志与转储', desc: 'LOG / DMP / BAK 长期堆积日志' },
]

const dupFunnelCards = [
  {
    step: '阶段 01',
    icon: '⚖️',
    title: '按字节大小分组',
    desc: '并发扫描文件元数据，直接剔除体积唯一的文件，瞬间过滤 90%+ 非重复项。',
    badgeClass: 'bg-blue-500/20 text-blue-400',
  },
  {
    step: '阶段 02',
    icon: '⚡',
    title: '首尾 4KB 快速哈希',
    desc: '对同体积候选文件仅采样首尾 4KB 计算 xxHash64，极低磁盘 I/O 快速去伪。',
    badgeClass: 'bg-violet-500/20 text-violet-400',
  },
  {
    step: '阶段 03',
    icon: '🛡️',
    title: '全量 SHA-256 校验',
    desc: '对碰撞文件执行完整 SHA-256 指纹核验，确保 100% 字节级一致后智能保留正本。',
    badgeClass: 'bg-emerald-500/20 text-emerald-400',
  },
]

const driveOptions = computed(() =>
  appStore.disks.map((d) => ({
    label: `[${d.drive}] ${d.label || '本地磁盘'} (可用 ${formatBytes(d.freeBytes)})`,
    value: `${d.drive}\\`,
  })),
)

const largeThresholdOptions = [
  { label: '> 50MB', value: 50 },
  { label: '> 100MB', value: 100 },
  { label: '> 500MB', value: 500 },
  { label: '> 1GB', value: 1024 },
]

const dupThresholdOptions = [
  { label: '≥ 1MB', value: 1 },
  { label: '≥ 10MB', value: 10 },
  { label: '≥ 50MB', value: 50 },
  { label: '≥ 100MB', value: 100 },
]

const categoryMeta: Record<string, { icon: string; color: string }> = {
  video: { icon: '🎬', color: '#ec4899' },
  archive: { icon: '📦', color: '#f59e0b' },
  image: { icon: '💿', color: '#8b5cf6' },
  installer: { icon: '⚙️', color: '#06b6d4' },
  log: { icon: '📜', color: '#ef4444' },
  document: { icon: '📑', color: '#10b981' },
  other: { icon: '📄', color: '#64748b' },
}

const categoryPills = computed(() => {
  const counts: Record<string, number> = {}
  for (const f of largeFiles.value) {
    counts[f.category] = (counts[f.category] || 0) + 1
  }
  const defs = [
    { value: 'all', label: '全部', icon: '✨', count: largeFiles.value.length },
    { value: 'video', label: '视频', icon: '🎬', count: counts.video || 0 },
    { value: 'archive', label: '压缩包', icon: '📦', count: counts.archive || 0 },
    { value: 'image', label: '镜像', icon: '💿', count: counts.image || 0 },
    { value: 'installer', label: '安装包', icon: '⚙️', count: counts.installer || 0 },
    { value: 'log', label: '日志', icon: '📜', count: counts.log || 0 },
    { value: 'document', label: '文档', icon: '📑', count: counts.document || 0 },
    { value: 'other', label: '其他', icon: '📄', count: counts.other || 0 },
  ]
  return defs.filter((d) => d.value === 'all' || d.count > 0)
})

const filteredLargeFiles = computed(() => {
  const kw = largeSearchKeyword.value.trim().toLowerCase()
  return largeFiles.value.filter((f) => {
    if (largeCategoryFilter.value !== 'all' && f.category !== largeCategoryFilter.value) return false
    if (kw && !f.name.toLowerCase().includes(kw) && !f.path.toLowerCase().includes(kw)) return false
    return true
  })
})

const allFilteredLargeSelected = computed(() => {
  if (filteredLargeFiles.value.length === 0) return false
  const set = new Set(selectedLargePaths.value)
  return filteredLargeFiles.value.every((f) => set.has(f.path))
})

function toggleSelectAllFilteredLarge() {
  if (allFilteredLargeSelected.value) {
    const filteredSet = new Set(filteredLargeFiles.value.map((f) => f.path))
    selectedLargePaths.value = selectedLargePaths.value.filter((p) => !filteredSet.has(p))
  } else {
    const merged = new Set([...selectedLargePaths.value, ...filteredLargeFiles.value.map((f) => f.path)])
    selectedLargePaths.value = Array.from(merged)
  }
}

const totalLargeBytes = computed(() => largeFiles.value.reduce((s, f) => s + f.size, 0))
const maxLargeFileBytes = computed(() => (largeFiles.value.length > 0 ? largeFiles.value[0].size : 0))

const selectedLargeBytes = computed(() => {
  const set = new Set(selectedLargePaths.value)
  return largeFiles.value.reduce((s, f) => (set.has(f.path) ? s + f.size : s), 0)
})

const totalDupReclaimableBytes = computed(() =>
  dupGroups.value.reduce((s, g) => s + g.reclaimableBytes, 0),
)

const totalDupRedundantCount = computed(() =>
  dupGroups.value.reduce((s, g) => s + Math.max(0, g.count - 1), 0),
)

const filteredDupGroups = computed(() => {
  const kw = dupSearchKeyword.value.trim().toLowerCase()
  const base = kw
    ? dupGroups.value.filter((g) =>
        g.files.some((f) => f.name.toLowerCase().includes(kw) || f.path.toLowerCase().includes(kw)),
      )
    : [...dupGroups.value]

  base.sort((a, b) => {
    if (dupSortBy.value === 'size') return b.size - a.size
    if (dupSortBy.value === 'count') return b.count - a.count
    return b.reclaimableBytes - a.reclaimableBytes
  })
  return base
})

const selectedDupBytes = computed(() => {
  const set = new Set(selectedDupPaths.value)
  let total = 0
  for (const g of dupGroups.value) {
    for (const f of g.files) {
      if (set.has(f.path)) total += f.size
    }
  }
  return total
})

const largeColumns: DataTableColumns<LargeFileItem> = [
  { type: 'selection' },
  {
    title: '文件',
    key: 'name',
    width: 260,
    ellipsis: { tooltip: true },
    render: (row) => {
      const meta = categoryMeta[row.category] || categoryMeta.other
      return h('div', { class: 'flex items-center gap-2 min-w-0' }, [
        h('span', { class: 'text-base shrink-0' }, meta.icon),
        h('span', { class: 'font-medium truncate' }, row.name),
      ])
    },
  },
  {
    title: '分类',
    key: 'category',
    width: 88,
    render: (row) =>
      h(
        NTag,
        { size: 'tiny', round: true, bordered: false, type: 'info' },
        { default: () => categoryLabel(row.category) },
      ),
  },
  {
    title: '占用大小',
    key: 'size',
    width: 155,
    defaultSortOrder: 'descend',
    sorter: (a, b) => a.size - b.size,
    render: (row) => {
      const pct = maxLargeFileBytes.value > 0 ? Math.max(4, (row.size / maxLargeFileBytes.value) * 100) : 0
      const meta = categoryMeta[row.category] || categoryMeta.other
      return h('div', { class: 'flex flex-col gap-1' }, [
        h('span', { class: 'font-mono font-semibold text-xs' }, formatBytes(row.size)),
        h('div', { class: 'w-24 h-1.5 rounded-full bg-slate-500/20 overflow-hidden' }, [
          h('div', {
            class: 'h-full rounded-full',
            style: { width: `${pct}%`, backgroundColor: meta.color },
          }),
        ]),
      ])
    },
  },
  {
    title: '所在路径',
    key: 'path',
    ellipsis: { tooltip: true },
    render: (row) => h('span', { class: 'text-xs font-mono opacity-70' }, row.path),
  },
  {
    title: '修改时间',
    key: 'modTime',
    width: 136,
    sorter: (a, b) => a.modTime - b.modTime,
    render: (row) => h('span', { class: 'text-xs font-mono opacity-75' }, formatTimestamp(row.modTime)),
  },
  {
    title: '操作',
    key: 'actions',
    width: 112,
    render: (row) =>
      h('div', { class: 'flex items-center gap-1' }, [
        h(
          NButton,
          { size: 'tiny', quaternary: true, onClick: () => backend.openInExplorer(row.path) },
          { default: () => '定位' },
        ),
        h(
          NButton,
          {
            size: 'tiny',
            quaternary: true,
            type: 'error',
            onClick: () => cleanSelected([row.path], 'large_file'),
          },
          { default: () => '删除' },
        ),
      ]),
  },
]

async function pickFolder() {
  try {
    const dir = await backend.selectDirectory('选择扫描目录')
    if (dir) targetPath.value = dir
  } catch (err: any) {
    message.error(String(err))
  }
}

async function copyHash(hash: string) {
  try {
    await navigator.clipboard.writeText(hash)
    message.success('已复制完整 SHA-256 指纹')
  } catch {
    message.info(hash)
  }
}

async function startLargeScan() {
  if (!targetPath.value) return
  scanningLarge.value = true
  largeFiles.value = []
  selectedLargePaths.value = []
  largeCategoryFilter.value = 'all'
  largeProgress.value = null
  try {
    largeTaskId.value = await backend.startLargeFileScan(targetPath.value, largeMinMB.value)
  } catch (err: any) {
    scanningLarge.value = false
    message.error(String(err))
  }
}

async function cancelLarge() {
  if (largeTaskId.value) await backend.cancelTask(largeTaskId.value)
}

async function startDupScan() {
  if (!targetPath.value) return
  scanningDup.value = true
  dupGroups.value = []
  selectedDupPaths.value = []
  dupProgress.value = null
  try {
    dupTaskId.value = await backend.startDuplicateScan(targetPath.value, dupMinMB.value)
  } catch (err: any) {
    scanningDup.value = false
    message.error(String(err))
  }
}

async function cancelDup() {
  if (dupTaskId.value) await backend.cancelTask(dupTaskId.value)
}

function toggleDupPath(path: string, checked: boolean) {
  if (checked) {
    if (!selectedDupPaths.value.includes(path)) selectedDupPaths.value.push(path)
  } else {
    selectedDupPaths.value = selectedDupPaths.value.filter((p) => p !== path)
  }
}

function selectGroupRedundant(g: DuplicateGroup) {
  const keepIdx = g.files.findIndex((f) => f.recommendedKeep)
  const keep = keepIdx >= 0 ? keepIdx : 0
  const merged = new Set(selectedDupPaths.value)
  g.files.forEach((f, idx) => {
    if (idx !== keep) merged.add(f.path)
  })
  selectedDupPaths.value = Array.from(merged)
}

function smartSelectDuplicates(mode: 'newest' | 'oldest' | 'shortest') {
  const picks: string[] = []
  for (const g of dupGroups.value) {
    const sorted = [...g.files].sort((a, b) => {
      if (mode === 'newest') return b.modTime - a.modTime
      if (mode === 'oldest') return a.modTime - b.modTime
      return a.path.length - b.path.length
    })
    for (let i = 1; i < sorted.length; i++) {
      picks.push(sorted[i].path)
    }
  }
  selectedDupPaths.value = picks
  const label = mode === 'newest' ? '最新' : mode === 'oldest' ? '最旧' : '路径最短'
  message.success(`已智能勾选 ${picks.length} 个重复副本（每组保留${label}一份）`)
}

function cleanSelected(paths: string[], taskType: 'large_file' | 'duplicate') {
  const modeText = appStore.toRecycleBin ? '移至回收站（安全可恢复）' : '彻底永久删除（不可恢复）'
  const fn = appStore.toRecycleBin ? dialog.warning : dialog.error
  fn({
    title: `确认清理选中的 ${paths.length} 个文件？`,
    content: `当前模式：${modeText}。受保护的系统路径与白名单将自动拦截。`,
    positiveText: '确认清理',
    negativeText: '取消',
    onPositiveClick: async () => {
      cleaning.value = true
      try {
        const res = await backend.executeClean({
          taskType,
          paths,
          toRecycleBin: appStore.toRecycleBin,
          emptyRecycleBin: false,
          delayRebootOnLocked: appStore.delayRebootOnLocked,
        })
        message.success(
          `清理完成：成功 ${res.successCount} 项，跳过 ${res.skippedCount} 项，释放 ${formatBytes(res.freedBytes)}`,
        )
        await appStore.refreshOverview()
        const deletedSet = new Set(paths)
        if (taskType === 'large_file') {
          largeFiles.value = largeFiles.value.filter((f) => !deletedSet.has(f.path))
          selectedLargePaths.value = selectedLargePaths.value.filter((p) => !deletedSet.has(p))
        } else {
          selectedDupPaths.value = []
          await startDupScan()
        }
      } catch (err: any) {
        message.error(String(err))
      } finally {
        cleaning.value = false
      }
    },
  })
}

const unsubs: Array<() => void> = []

onMounted(() => {
  if (appStore.disks.length > 0 && !targetPath.value) {
    targetPath.value = `${appStore.disks[0].drive}\\`
  }

  unsubs.push(
    onEvent<ScanProgress>('scan:progress', (p) => {
      if (p.taskType === 'large' && p.taskId === largeTaskId.value) largeProgress.value = p
      if (p.taskType === 'duplicate' && p.taskId === dupTaskId.value) dupProgress.value = p
    }),
    onEvent<any>('scan:completed', (payload) => {
      if (payload.taskType === 'large' && payload.taskId === largeTaskId.value) {
        scanningLarge.value = false
        largeFiles.value = payload.items || []
        if (payload.cancelled) message.warning('大文件扫描已取消')
      }
      if (payload.taskType === 'duplicate' && payload.taskId === dupTaskId.value) {
        scanningDup.value = false
        dupGroups.value = payload.groups || []
        if (payload.cancelled) message.warning('重复文件扫描已取消')
        else if (dupGroups.value.length === 0) message.info('扫描完成，未发现完全相同的重复文件')
      }
    }),
  )
})

onBeforeUnmount(() => unsubs.forEach((f) => f()))
</script>
