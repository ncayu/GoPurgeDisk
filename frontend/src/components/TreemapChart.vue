<template>
  <div ref="wrapperRef" class="relative w-full h-full min-h-0 overflow-hidden">
    <div ref="chartRef" class="w-full h-full"></div>
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="menuX"
      :y="menuY"
      :options="menuOptions"
      :show="showMenu"
      :on-clickoutside="() => (showMenu = false)"
      @select="handleMenuSelect"
    />
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'
import type { FileNode } from '@/types/models'
import { formatBytes } from '@/utils/format'

const props = defineProps<{
  node: FileNode | null
  darkMode: boolean
  expanded?: boolean
  fullscreen?: boolean
}>()

const emit = defineEmits<{
  (e: 'drill', node: FileNode): void
  (e: 'open-explorer', path: string): void
  (e: 'copy-path', path: string): void
  (e: 'delete-recycle', node: FileNode): void
  (e: 'delete-permanent', node: FileNode): void
}>()

const wrapperRef = ref<HTMLElement | null>(null)
const chartRef = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null
let resizeObserver: ResizeObserver | null = null
let resizeTimer: ReturnType<typeof setTimeout> | null = null
let lastWidth = 0
let lastHeight = 0

const showMenu = ref(false)
const menuX = ref(0)
const menuY = ref(0)
const contextNode = ref<FileNode | null>(null)

const menuOptions = [
  { label: '在资源管理器中定位', key: 'explorer' },
  { label: '复制完整路径', key: 'copy' },
  { type: 'divider', key: 'd1' },
  { label: '移至回收站（安全）', key: 'recycle' },
  { label: '永久删除（不可恢复）', key: 'permanent' },
]

function toChartData(node: FileNode): any[] {
  if (!node.children || node.children.length === 0) {
    return [
      {
        name: node.name,
        value: node.size,
        rawNode: node,
      },
    ]
  }
  const subLimit = props.fullscreen ? 48 : props.expanded ? 32 : 20
  return node.children
    .filter((c) => c.size > 0)
    .map((c) => ({
      name: c.name,
      value: c.size,
      rawNode: c,
      children:
        c.isDir && c.children && c.children.length > 0
          ? c.children
              .filter((g) => g.size > 0)
              .slice(0, subLimit)
              .map((g) => ({
                name: g.name,
                value: g.size,
                rawNode: g,
              }))
          : undefined,
    }))
}

function escapeHtml(str: string): string {
  return str
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

function renderChart() {
  if (!chart || !props.node) return
  const data = toChartData(props.node)
  const borderColor = props.darkMode ? '#0f172a' : '#f8fafc'

  chart.setOption(
    {
      animation: true,
      animationDuration: 260,
      backgroundColor: 'transparent',
      tooltip: {
        confine: true,
        backgroundColor: props.darkMode ? 'rgba(15, 23, 42, 0.96)' : 'rgba(255,255,255,0.98)',
        borderColor: props.darkMode ? '#334155' : '#cbd5e1',
        textStyle: { color: props.darkMode ? '#f1f5f9' : '#0f172a', fontSize: 12 },
        extraCssText:
          'max-width: 360px; white-space: normal !important; word-break: break-all; overflow-wrap: anywhere; border-radius: 10px; padding: 10px 12px; box-shadow: 0 10px 28px rgba(0, 0, 0, 0.22);',
        formatter: (info: any) => {
          const raw: FileNode | undefined = info.data?.rawNode
          const name = escapeHtml(raw?.name || info.name || '')
          const size = formatBytes(info.value || 0)
          const path = escapeHtml(raw?.path || '')
          const count = raw?.isDir ? `<div>文件数：<b>${raw.fileCount.toLocaleString()}</b></div>` : ''
          return `<div style="max-width:336px;white-space:normal;word-break:break-all;overflow-wrap:anywhere;line-height:1.5;">
            <div style="font-weight:700;margin-bottom:4px;">${name}</div>
            <div>大小：<b>${size}</b></div>
            ${count}
            <div style="opacity:0.72;font-size:11px;margin-top:4px;">${path}</div>
            <div style="opacity:0.55;font-size:11px;margin-top:4px;padding-top:4px;border-top:1px solid rgba(148,163,184,0.25);">滚轮缩放 · 拖拽平移 · 左键下钻 · 右键菜单</div>
          </div>`
        },
      },
      series: [
        {
          id: 'disk-treemap',
          type: 'treemap',
          left: 0,
          right: 0,
          top: 0,
          bottom: 0,
          width: '100%',
          height: '100%',
          roam: true,
          scaleLimit: { min: 1, max: 16 },
          nodeClick: false,
          breadcrumb: { show: false },
          leafDepth: 2,
          visibleMin: props.fullscreen ? 160 : props.expanded ? 220 : 280,
          childrenVisibleMin: props.fullscreen ? 360 : 520,
          color: [
            '#3b82f6',
            '#10b981',
            '#f59e0b',
            '#8b5cf6',
            '#06b6d4',
            '#ec4899',
            '#ef4444',
            '#14b8a6',
            '#6366f1',
          ],
          label: {
            show: true,
            position: 'inside',
            align: 'center',
            verticalAlign: 'middle',
            padding: 4,
            color: '#ffffff',
            textShadowColor: 'rgba(0, 0, 0, 0.35)',
            textShadowBlur: 2,
            formatter: (params: any) => {
              const sz = formatBytes(params.value || 0, 1)
              return `${params.name}\n${sz}`
            },
            fontSize: props.fullscreen ? 13 : 11,
            lineHeight: props.fullscreen ? 18 : 15,
            overflow: 'truncate',
            ellipsis: '…',
          },
          upperLabel: {
            show: true,
            height: props.fullscreen ? 26 : 22,
            color: '#f8fafc',
            fontWeight: 600,
            fontSize: props.fullscreen ? 12 : 11,
            padding: [0, 6],
            verticalAlign: 'middle',
            overflow: 'truncate',
            ellipsis: '…',
            backgroundColor: 'transparent',
            textShadowColor: 'rgba(0, 0, 0, 0.5)',
            textShadowBlur: 2,
            formatter: (params: any) => `${params.name}  (${formatBytes(params.value || 0, 1)})`,
          },
          itemStyle: {
            borderColor,
            borderWidth: 2,
            gapWidth: 2,
          },
          levels: [
            {
              itemStyle: {
                borderColor: props.darkMode ? '#1e293b' : '#cbd5e1',
                borderWidth: 2,
                gapWidth: 3,
              },
              upperLabel: {
                show: false,
              },
            },
            {
              colorSaturation: [0.42, 0.68],
              itemStyle: {
                borderColor: props.darkMode ? '#334155' : '#94a3b8',
                borderWidth: 2,
                gapWidth: 2,
              },
              upperLabel: {
                show: true,
              },
            },
            {
              colorSaturation: [0.45, 0.72],
              itemStyle: {
                borderColor,
                borderWidth: 1,
                gapWidth: 1,
              },
            },
          ],
          data,
        },
      ],
    },
    true,
  )
}

// 彻底重建布局：等待 DOM 尺寸生效后 clear + resize + 全新渲染，确保全屏/退出全屏绝不错乱
async function resetView() {
  if (!chart) return
  await nextTick()
  requestAnimationFrame(() => {
    if (!chart || !wrapperRef.value) return
    const w = wrapperRef.value.clientWidth
    const h = wrapperRef.value.clientHeight
    if (w <= 0 || h <= 0) return
    lastWidth = w
    lastHeight = h
    chart.clear()
    chart.resize({ width: w, height: h })
    renderChart()
  })
}

function dispatchZoom(zoomInFlag: boolean) {
  if (!chart || !chartRef.value) return
  const canvas = chartRef.value.querySelector('canvas')
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  const cx = rect.left + rect.width / 2
  const cy = rect.top + rect.height / 2
  const evt = new WheelEvent('wheel', {
    deltaY: zoomInFlag ? -240 : 240,
    deltaMode: 0,
    clientX: cx,
    clientY: cy,
    bubbles: true,
    cancelable: true,
  })
  canvas.dispatchEvent(evt)
}

function zoomIn() {
  dispatchZoom(true)
}

function zoomOut() {
  dispatchZoom(false)
}

defineExpose({ zoomIn, zoomOut, resetView })

function handleMenuSelect(key: string) {
  showMenu.value = false
  const target = contextNode.value
  if (!target) return
  if (key === 'explorer') emit('open-explorer', target.path)
  else if (key === 'copy') emit('copy-path', target.path)
  else if (key === 'recycle') emit('delete-recycle', target)
  else if (key === 'permanent') emit('delete-permanent', target)
}

onMounted(() => {
  if (!chartRef.value) return
  chart = echarts.init(chartRef.value)

  chart.on('click', (params: any) => {
    showMenu.value = false
    const raw: FileNode | undefined = params.data?.rawNode
    if (raw && raw.isDir && raw.children && raw.children.length > 0) {
      emit('drill', raw)
    }
  })

  chart.on('contextmenu', (params: any) => {
    params.event?.event?.preventDefault?.()
    const raw: FileNode | undefined = params.data?.rawNode
    if (!raw || raw.name.startsWith('<其他')) return
    contextNode.value = raw
    menuX.value = params.event.event.clientX
    menuY.value = params.event.event.clientY
    showMenu.value = true
  })

  chartRef.value.addEventListener('contextmenu', (e) => e.preventDefault())

  if (wrapperRef.value) {
    resizeObserver = new ResizeObserver((entries) => {
      const rect = entries[0]?.contentRect
      if (!rect || rect.width <= 0 || rect.height <= 0) return
      if (Math.abs(rect.width - lastWidth) < 2 && Math.abs(rect.height - lastHeight) < 2) return
      if (resizeTimer) clearTimeout(resizeTimer)
      // 容器尺寸变化后防抖重建布局，保证铺满且不发生偏移错乱
      resizeTimer = setTimeout(() => {
        resetView()
      }, 60)
    })
    resizeObserver.observe(wrapperRef.value)
  }

  resetView()
})

watch(
  () => [props.node, props.darkMode, props.expanded, props.fullscreen],
  () => {
    resetView()
  },
  { deep: false },
)

onBeforeUnmount(() => {
  if (resizeTimer) clearTimeout(resizeTimer)
  resizeObserver?.disconnect()
  chart?.dispose()
  chart = null
})
</script>
