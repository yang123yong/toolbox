<!-- SSHServerMonitorDrawer.vue: 远程 Linux 服务器实时性能监控侧边面板 (FinalShell 风格) -->
<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  sessionId: { type: String, required: true },
  session: { type: Object, default: () => null },
  monitor: { type: Object, required: true },
})

const emit = defineEmits(['close', 'open-sysinfo'])

// 绘图 Canvas 引用
const canvasRef = ref(null)

// 监听流量历史更新并重绘波形图
watch(
  () => props.monitor.trafficHistory.value,
  () => {
    drawWaveform()
  },
  { deep: true }
)

// Y 轴刻度动态计算
const yAxisTicks = computed(() => {
  const history = props.monitor.trafficHistory.value || []
  let max = 1024
  for (const pt of history) {
    if (pt.peakRate > max) {
      max = pt.peakRate
    }
  }
  return {
    top: formatRate(max),
    mid: formatRate(max * 0.66),
    low: formatRate(max * 0.33),
    maxVal: max,
  }
})

// 绘制网络吞吐波形直方图 (高 DPI 支持)
function drawWaveform() {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const dpr = window.devicePixelRatio || 1
  const rect = canvas.getBoundingClientRect()
  if (rect.width === 0 || rect.height === 0) return

  canvas.width = rect.width * dpr
  canvas.height = rect.height * dpr
  ctx.scale(dpr, dpr)

  const width = rect.width
  const height = rect.height

  ctx.clearRect(0, 0, width, height)

  const history = props.monitor.trafficHistory.value || []
  if (history.length === 0) return

  const maxVal = yAxisTicks.value.maxVal || 1024
  const slotCount = Math.max(30, history.length)
  const barWidth = Math.max(2, (width / slotCount) - 1.5)

  // 绘制柱状波形直方图 (参考图片经典的棕褐色调 #cca86b)
  ctx.fillStyle = '#cca86b'
  for (let i = 0; i < history.length; i++) {
    const pt = history[i]
    const rate = pt.peakRate || 0
    const ratio = Math.min(1, rate / maxVal)
    const barHeight = Math.max(2, ratio * (height - 4))
    const x = i * (width / slotCount)
    const y = height - barHeight

    ctx.fillRect(x, y, barWidth, barHeight)
  }
}

// 格式化速率
function formatRate(b) {
  if (!b || b <= 0) return '0B'
  if (b >= 1024 * 1024) {
    return (b / (1024 * 1024)).toFixed(0) + 'M'
  }
  if (b >= 1024) {
    return (b / 1024).toFixed(0) + 'K'
  }
  return Math.round(b) + 'B'
}

// 当前进程列表排序模式 ('cpu' | 'mem')
const currentSort = computed(() => props.monitor.processSortBy?.value || 'cpu')

function setSort(mode) {
  if (props.monitor?.processSortBy) {
    props.monitor.processSortBy.value = mode
  }
}

// 响应式进程列表数据
const processList = computed(() => {
  const data = props.monitor.monitorData?.value
  if (!data) return []
  if (currentSort.value === 'mem') {
    return data.processesMem || []
  }
  return data.processesCpu || []
})

// 计算用于相对比例条渲染的动态最大值，保障低负载与高负载均有直观视觉反馈
const maxMemBytes = computed(() => {
  let max = 1024 * 1024
  for (const p of processList.value) {
    if (p.rssBytes > max) max = p.rssBytes
  }
  return max
})

const maxCpuPercent = computed(() => {
  let max = 5.0
  for (const p of processList.value) {
    if (p.cpuPercent > max) max = p.cpuPercent
  }
  return max
})

onMounted(() => {
  drawWaveform()
})
</script>

<template>
  <aside class="ssh-server-monitor-drawer">
    <!-- 顶部抽屉把手栏 -->
    <div class="monitor-drawer-topbar">
      <div class="topbar-title">
        <IconBase name="activity" :size="13" />
        <span>服务器监控</span>
      </div>
      <div class="topbar-actions">
        <button
          class="topbar-icon-btn"
          type="button"
          title="刷新指标"
          @click="monitor.fetchMonitorData(sessionId)"
        >
          <IconBase name="refresh" :size="12" />
        </button>
        <button
          class="topbar-icon-btn"
          type="button"
          title="收起监控面板"
          @click="emit('close')"
        >
          <IconBase name="close" :size="12" />
        </button>
      </div>
    </div>

    <!-- 加载中或未就绪状态 -->
    <div v-if="monitor.loading.value && !monitor.monitorData.value" class="monitor-loading-state">
      <span class="monitor-spinner"></span>
      <span>正在采集系统实时指标...</span>
    </div>

    <!-- 错误状态提示 -->
    <div v-else-if="monitor.error.value && !monitor.monitorData.value" class="monitor-error-state">
      <IconBase name="warn" :size="24" />
      <p class="err-text">{{ monitor.error.value }}</p>
      <button
        class="retry-btn"
        type="button"
        @click="monitor.fetchMonitorData(sessionId)"
      >
        重试
      </button>
    </div>

    <!-- 核心指标面板 (完全匹配截图 FinalShell 布局) -->
    <div v-else-if="monitor.monitorData.value" class="monitor-content-scroll">
      <!-- 1. IP 与系统信息 -->
      <div class="monitor-section ip-section">
        <div class="ip-row">
          <span class="ip-label-val">
            <span class="ip-prefix">IP</span>
            <span class="ip-text">{{ monitor.monitorData.value.ip }}</span>
          </span>
          <button
            class="copy-ip-link"
            type="button"
            title="复制 IP 地址"
            @click="monitor.copyIP(monitor.monitorData.value.ip)"
          >
            复制
          </button>
        </div>

        <button
          class="sysinfo-btn"
          type="button"
          @click="emit('open-sysinfo')"
        >
          系统信息
        </button>

        <div class="uptime-row">
          {{ monitor.monitorData.value.uptimeText }}
        </div>

        <div class="load-row">
          负载 {{ monitor.monitorData.value.loadAvg?.load1 }}, {{ monitor.monitorData.value.loadAvg?.load5 }}, {{ monitor.monitorData.value.loadAvg?.load15 }}
        </div>
      </div>

      <!-- 2. CPU / 内存 / 交换 进度槽条 -->
      <div class="monitor-section gauges-section">
        <!-- CPU 条 -->
        <div class="gauge-row">
          <span class="gauge-name">CPU</span>
          <div class="gauge-bar-track">
            <div
              class="gauge-bar-fill cpu-fill"
              :class="{
                'is-high': (monitor.monitorData.value.cpu?.percent || 0) >= 80 && (monitor.monitorData.value.cpu?.percent || 0) < 90,
                'is-critical': (monitor.monitorData.value.cpu?.percent || 0) >= 90
              }"
              :style="{ width: `${Math.min(100, Math.max(0, monitor.monitorData.value.cpu?.percent || 0))}%` }"
            ></div>
            <span class="gauge-val-overlay">{{ monitor.monitorData.value.cpu?.percent || 0 }}%</span>
          </div>
        </div>

        <!-- 内存条 -->
        <div class="gauge-row">
          <span class="gauge-name">内存</span>
          <div class="gauge-bar-track">
            <div
              class="gauge-bar-fill mem-fill"
              :class="{
                'is-critical': (monitor.monitorData.value.memory?.percent || 0) >= 90
              }"
              :style="{ width: `${Math.min(100, Math.max(0, monitor.monitorData.value.memory?.percent || 0))}%` }"
            ></div>
            <div class="gauge-split-text">
              <span class="pct">{{ monitor.monitorData.value.memory?.percent || 0 }}%</span>
              <span class="detail">{{ monitor.monitorData.value.memory?.usedFormatted }}/{{ monitor.monitorData.value.memory?.totalFormatted }}</span>
            </div>
          </div>
        </div>

        <!-- 交换条 -->
        <div class="gauge-row">
          <span class="gauge-name">交换</span>
          <div class="gauge-bar-track">
            <div
              class="gauge-bar-fill swap-fill"
              :class="{
                'is-critical': (monitor.monitorData.value.swap?.percent || 0) >= 90
              }"
              :style="{ width: `${Math.min(100, Math.max(0, monitor.monitorData.value.swap?.percent || 0))}%` }"
            ></div>
            <div class="gauge-split-text">
              <span class="pct">{{ monitor.monitorData.value.swap?.percent || 0 }}%</span>
              <span class="detail">
                {{ monitor.monitorData.value.swap?.totalFormatted === '0' ? '0/0' : `${monitor.monitorData.value.swap?.usedFormatted}/${monitor.monitorData.value.swap?.totalFormatted}` }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- 3. Top 进程列表表格 (支持内存/CPU 切换排序) -->
      <div class="monitor-section processes-section">
        <div class="process-table-header">
          <button
            class="th-btn"
            :class="{ 'is-active': currentSort === 'mem' }"
            type="button"
            title="点击按物理内存排序"
            @click="setSort('mem')"
          >
            内存
          </button>
          <button
            class="th-btn"
            :class="{ 'is-active': currentSort === 'cpu' }"
            type="button"
            title="点击按 CPU 占用排序"
            @click="setSort('cpu')"
          >
            CPU
          </button>
          <span class="th-label">命令</span>
        </div>

        <div class="process-table-body">
          <div
            v-for="proc in processList"
            :key="`${currentSort}-${proc.pid}`"
            class="process-row"
            :title="`PID: ${proc.pid}\n内存: ${proc.rss} (${proc.memPercent}%)\nCPU: ${proc.cpuPercent}%\n命令: ${proc.command}`"
          >
            <div class="col-mem">
              <div
                class="mini-bar mem-bar"
                :style="{ width: `${Math.min(100, Math.max(3, (proc.rssBytes / maxMemBytes) * 100))}%` }"
              ></div>
              <span class="text">{{ proc.rss }}</span>
            </div>

            <div class="col-cpu">
              <div
                class="mini-bar cpu-bar"
                :style="{ width: `${proc.cpuPercent > 0 ? Math.min(100, Math.max(5, (proc.cpuPercent / maxCpuPercent) * 100)) : 0}%` }"
              ></div>
              <span class="text">{{ proc.cpuPercent }}</span>
            </div>

            <div class="col-cmd">
              <span class="text">{{ proc.command }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 4. 网络上下行速率与波形历史 -->
      <div class="monitor-section network-section">
        <div class="network-header-row">
          <div class="rates-left">
            <span class="rate-item up" title="实时上传速率">
              <span class="arrow">↑</span>
              <span class="val">{{ monitor.currentNetwork.value?.txRateFormatted || '0B' }}</span>
            </span>
            <span class="rate-item down" title="实时下载速率">
              <span class="arrow">↓</span>
              <span class="val">{{ monitor.currentNetwork.value?.rxRateFormatted || '0B' }}</span>
            </span>
          </div>

          <div class="iface-selector-wrap">
            <select
              v-model="monitor.selectedIface.value"
              class="iface-select"
              title="切换监听网卡"
            >
              <option
                v-for="iface in monitor.networkOptions.value"
                :key="iface"
                :value="iface"
              >
                {{ iface }}
              </option>
            </select>
          </div>
        </div>

        <!-- 波形图与刻度 -->
        <div class="waveform-container">
          <div class="y-axis-labels">
            <span>{{ yAxisTicks.top }}</span>
            <span>{{ yAxisTicks.mid }}</span>
            <span>{{ yAxisTicks.low }}</span>
          </div>
          <canvas ref="canvasRef" class="waveform-canvas"></canvas>
        </div>
      </div>

      <!-- 5. 延时与连通性 -->
      <div class="monitor-section latency-section">
        <div class="latency-header-row">
          <span class="latency-ms">{{ monitor.monitorData.value.latencyMs }}ms</span>
          <span class="latency-target">{{ monitor.monitorData.value.latencyLabel }}</span>
        </div>

        <div class="latency-grid-lines">
          <div
            v-for="(val, idx) in monitor.latencyHistory.value"
            :key="idx"
            class="latency-grid-row"
          >
            <span class="grid-num">{{ val }}</span>
          </div>
        </div>
      </div>
    </div>
  </aside>
</template>

