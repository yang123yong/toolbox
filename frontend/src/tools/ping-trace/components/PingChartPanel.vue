<!-- 实时往返时延 (RTT) 波动曲线组件：采用 SVG 绘制三次贝塞尔平滑波形、渐变面积、基准线与十字悬浮 Tooltip -->
<script setup>
import { onMounted, onUnmounted, ref } from 'vue'

const props = defineProps({
  chartData: {
    type: Object,
    required: true,
  },
  stats: {
    type: Object,
    required: true,
  },
  historyLength: {
    type: Number,
    default: 0,
  },
  hoveredIndex: {
    type: Number,
    default: null,
  },
  chartHeight: {
    type: Number,
    default: 130,
  },
  chartWidth: {
    type: Number,
    default: 800,
  },
})

const emit = defineEmits(['update:chartWidth', 'update:hoveredIndex'])

const svgContainerRef = ref(null)
let resizeObserver = null

function onChartMouseMove(e) {
  const n = props.chartData.points?.length || 0
  if (n === 0) {
    emit('update:hoveredIndex', null)
    return
  }
  const rect = e.currentTarget.getBoundingClientRect()
  const mouseX = e.clientX - rect.left
  const ratio = Math.max(0, Math.min(1, mouseX / rect.width))
  const idx = Math.max(0, Math.min(n - 1, Math.round(ratio * (n - 1))))
  emit('update:hoveredIndex', idx)
}

function onChartMouseLeave() {
  emit('update:hoveredIndex', null)
}

onMounted(() => {
  if (svgContainerRef.value) {
    const w = Math.max(300, Math.round(svgContainerRef.value.clientWidth || 800))
    emit('update:chartWidth', w)

    resizeObserver = new ResizeObserver((entries) => {
      for (const entry of entries) {
        if (entry.contentRect.width > 0) {
          emit('update:chartWidth', Math.round(entry.contentRect.width))
        }
      }
    })
    resizeObserver.observe(svgContainerRef.value)
  }
})

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
})
</script>

<template>
  <div class="chart-panel">
    <div class="chart-header">
      <div class="chart-title-wrap">
        <span class="chart-title">实时往返时延 (RTT) 波动曲线</span>
        <span class="chart-subtitle">实时监控最近 {{ historyLength }} 次发包时延与网络链路抖动</span>
      </div>
      <div class="chart-legend">
        <span class="legend-item"><span class="dot green"></span> &lt;50ms 极佳</span>
        <span class="legend-item"><span class="dot blue"></span> 50-150ms 良好</span>
        <span class="legend-item"><span class="dot red"></span> &gt;150ms / 丢包</span>
        <span class="legend-item"><span class="line dashed"></span> 平均基准</span>
      </div>
    </div>

    <div
      ref="svgContainerRef"
      class="svg-container"
      @mousemove="onChartMouseMove"
      @mouseleave="onChartMouseLeave"
    >
      <!-- 空状态 -->
      <div v-if="historyLength === 0" class="chart-empty">
        <span>点击「开始探测」实时绘制网络波动曲线</span>
      </div>

      <svg
        v-else
        class="rtt-svg"
        :viewBox="`0 0 ${chartWidth} ${chartHeight}`"
        preserveAspectRatio="none"
      >
        <!-- 背景渐变与曲线光晕定义 -->
        <defs>
          <linearGradient id="rttAreaGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="var(--accent)" stop-opacity="0.32"></stop>
            <stop offset="70%" stop-color="var(--accent)" stop-opacity="0.06"></stop>
            <stop offset="100%" stop-color="var(--accent)" stop-opacity="0.0"></stop>
          </linearGradient>
          <filter id="rttGlow" x="-10%" y="-10%" width="120%" height="120%">
            <feDropShadow dx="0" dy="2" stdDeviation="2.5" flood-color="var(--accent)" flood-opacity="0.3" />
          </filter>
        </defs>

        <!-- 水平参考刻度网格线 -->
        <line x1="0" y1="20" :x2="chartWidth" y2="20" stroke="var(--border)" stroke-dasharray="3,3" opacity="0.4" />
        <line x1="0" y1="65" :x2="chartWidth" y2="65" stroke="var(--border)" stroke-dasharray="3,3" opacity="0.4" />
        <line x1="0" y1="110" :x2="chartWidth" y2="110" stroke="var(--border)" stroke-dasharray="3,3" opacity="0.4" />

        <!-- 平均线 -->
        <line
          v-if="stats.avgRTT > 0"
          x1="0"
          :y1="chartData.avgY"
          :x2="chartWidth"
          :y2="chartData.avgY"
          stroke="var(--accent)"
          stroke-dasharray="4,4"
          stroke-width="1.2"
          opacity="0.75"
        />

        <!-- 面积渐变填充 -->
        <path
          v-if="chartData.areaD"
          :d="chartData.areaD"
          fill="url(#rttAreaGrad)"
        />

        <!-- 丝滑平滑曲线 -->
        <path
          v-if="chartData.pathD"
          :d="chartData.pathD"
          fill="none"
          stroke="var(--accent)"
          stroke-width="2.2"
          stroke-linecap="round"
          stroke-linejoin="round"
          filter="url(#rttGlow)"
        />

        <!-- 垂直跟随十字虚线 (Crosshair) -->
        <line
          v-if="hoveredIndex !== null && chartData.points[hoveredIndex]"
          :x1="chartData.points[hoveredIndex].x"
          y1="0"
          :x2="chartData.points[hoveredIndex].x"
          :y2="chartHeight"
          stroke="var(--accent)"
          stroke-width="1.2"
          stroke-dasharray="2,2"
          opacity="0.8"
        />

        <!-- 数据点圆点 -->
        <circle
          v-for="(p, i) in chartData.points"
          :key="i"
          :cx="p.x"
          :cy="p.y"
          :r="hoveredIndex === i ? 4.5 : (p.success ? 2.8 : 4)"
          :class="['chart-node', {
            ok: p.success && p.rttMs <= 60,
            medium: p.success && p.rttMs > 60 && p.rttMs <= 150,
            high: p.success && p.rttMs > 150,
            lost: !p.success,
            active: hoveredIndex === i
          }]"
        />

        <!-- 选中点高亮外光晕环 -->
        <circle
          v-if="hoveredIndex !== null && chartData.points[hoveredIndex]"
          :cx="chartData.points[hoveredIndex].x"
          :cy="chartData.points[hoveredIndex].y"
          r="6.5"
          fill="none"
          stroke="var(--accent)"
          stroke-width="1.5"
          opacity="0.9"
        />
      </svg>

      <!-- 悬浮数据节点浮层 Tooltip -->
      <div
        v-if="hoveredIndex !== null && chartData.points && chartData.points[hoveredIndex]"
        class="chart-tooltip font-mono"
        :style="{
          left: `${(chartData.points[hoveredIndex].x / chartWidth) * 100}%`,
          transform: chartData.points[hoveredIndex].x > chartWidth * 0.75
            ? 'translateX(-95%)'
            : chartData.points[hoveredIndex].x < chartWidth * 0.25
              ? 'translateX(0%)'
              : 'translateX(-50%)'
        }"
      >
        <div class="tooltip-time">{{ chartData.points[hoveredIndex].time }} (#{{ chartData.points[hoveredIndex].seq }})</div>
        <div v-if="chartData.points[hoveredIndex].success" class="tooltip-val ok">
          RTT: {{ chartData.points[hoveredIndex].rttMs }} ms
        </div>
        <div v-else class="tooltip-val lost">
          请求超时 (丢包)
        </div>
      </div>
    </div>
  </div>
</template>
