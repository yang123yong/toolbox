<!-- SSHServerMonitorDrawer.vue: 远程 Linux 服务器实时性能监控侧边面板 (遵循工具箱统一视觉规范与卡片化设计) -->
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

// 绘制网络吞吐波形直方图 (统一采用工具箱主题蓝微渐变与高 DPI 适配)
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

  // 检测暗色模式
  const isDark = document.documentElement.getAttribute('data-theme') === 'dark'

  for (let i = 0; i < history.length; i++) {
    const pt = history[i]
    const rate = pt.peakRate || 0
    const ratio = Math.min(1, rate / maxVal)
    const barHeight = Math.max(2, ratio * (height - 6))
    const x = i * (width / slotCount) + 1
    const y = height - barHeight - 2

    const grad = ctx.createLinearGradient(0, y, 0, height)
    if (isDark) {
      grad.addColorStop(0, '#58a6ff')
      grad.addColorStop(1, 'rgba(56, 139, 253, 0.25)')
    } else {
      grad.addColorStop(0, '#3b82f6')
      grad.addColorStop(1, 'rgba(59, 130, 246, 0.2)')
    }
    ctx.fillStyle = grad

    const r = Math.min(2, barWidth / 2)
    ctx.beginPath()
    if (ctx.roundRect) {
      ctx.roundRect(x, y, barWidth, barHeight, [r, r, 0, 0])
    } else {
      ctx.rect(x, y, barWidth, barHeight)
    }
    ctx.fill()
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
    <!-- 顶部抽屉把手栏 (高度 38px，与左侧主终端顶栏保持统一基准线) -->
    <div class="monitor-drawer-topbar">
      <div class="topbar-title">
        <IconBase name="activity" :size="13" class="title-icon" />
        <span>服务器监控</span>
        <span class="live-status-pill">
          <span class="live-dot"></span>
          <span>实时</span>
        </span>
      </div>
      <div class="topbar-actions">
        <button
          class="topbar-icon-btn"
          :class="{ 'is-loading': monitor.loading.value }"
          type="button"
          title="立即刷新指标"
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
      <span>正在采集系统实时指标…</span>
    </div>

    <!-- 错误状态提示 -->
    <div v-else-if="monitor.error.value && !monitor.monitorData.value" class="monitor-error-state">
      <IconBase name="close" :size="24" class="err-icon" />
      <p class="err-text">{{ monitor.error.value }}</p>
      <button
        class="retry-btn"
        type="button"
        @click="monitor.fetchMonitorData(sessionId)"
      >
        重试
      </button>
    </div>

    <!-- 核心指标面板 (完全融入工具箱卡片化风格) -->
    <div v-else-if="monitor.monitorData.value" class="monitor-content-scroll">
      <!-- 1. 主机与系统概况卡片 -->
      <div class="monitor-card overview-card">
        <!-- 顶部 IP 与操作按钮 -->
        <div class="card-header-compact">
          <div class="host-ip-pill" :title="`远程主机 IP: ${monitor.monitorData.value.ip}`">
            <IconBase name="globe" :size="12" class="ip-icon" />
            <span class="ip-text mono">{{ monitor.monitorData.value.ip }}</span>
          </div>

          <div class="card-actions-compact">
            <button
              class="card-pill-btn"
              type="button"
              title="复制主机 IP 地址"
              @click="monitor.copyIP(monitor.monitorData.value.ip)"
            >
              <IconBase name="copy" :size="11" />
              <span>复制</span>
            </button>
            <button
              class="card-pill-btn primary"
              type="button"
              title="查看服务器完整硬件规格与详细配置"
              @click="emit('open-sysinfo')"
            >
              <IconBase name="server" :size="11" />
              <span>系统信息</span>
            </button>
          </div>
        </div>

        <!-- 概况状态指标条 -->
        <div class="stat-chips-grid">
          <!-- 运行时间 -->
          <div class="stat-chip" :title="`系统已运行: ${monitor.monitorData.value.uptimeText}`">
            <IconBase name="clock" :size="12" class="chip-icon" />
            <div class="chip-info">
              <span class="chip-label">运行时间</span>
              <span class="chip-val">{{ monitor.monitorData.value.uptimeText }}</span>
            </div>
          </div>

          <!-- 系统负载 -->
          <div
            class="stat-chip"
            :title="`1/5/15 分钟系统负载: ${monitor.monitorData.value.loadAvg?.load1}, ${monitor.monitorData.value.loadAvg?.load5}, ${monitor.monitorData.value.loadAvg?.load15}`"
          >
            <IconBase name="cpu" :size="12" class="chip-icon" />
            <div class="chip-info">
              <span class="chip-label">系统负载 (1/5/15m)</span>
              <span class="chip-val mono">
                {{ monitor.monitorData.value.loadAvg?.load1 }} · {{ monitor.monitorData.value.loadAvg?.load5 }} · {{ monitor.monitorData.value.loadAvg?.load15 }}
              </span>
            </div>
          </div>

          <!-- 连接延时 -->
          <div class="stat-chip latency-chip" :title="`终端往返延时: ${monitor.monitorData.value.latencyMs}ms (${monitor.monitorData.value.latencyLabel || '直连'})`">
            <span class="latency-dot"></span>
            <div class="chip-info">
              <span class="chip-label">连接延时</span>
              <span class="chip-val mono">
                {{ monitor.monitorData.value.latencyMs }}ms
                <span class="chip-sub">({{ monitor.monitorData.value.latencyLabel || '直连' }})</span>
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- 2. CPU / 内存 / Swap 核心资源卡片 -->
      <div class="monitor-card gauges-card">
        <div class="card-section-title">
          <IconBase name="activity" :size="12" />
          <span>核心计算与内存</span>
        </div>

        <div class="gauge-items-list">
          <!-- CPU 条 -->
          <div class="gauge-item">
            <div class="gauge-item-header">
              <span class="gauge-title">
                <span class="gauge-dot cpu"></span>
                <span>CPU 使用率</span>
              </span>
              <span class="gauge-val-text mono font-semibold">
                {{ monitor.monitorData.value.cpu?.percent || 0 }}%
              </span>
            </div>
            <div class="gauge-track">
              <div
                class="gauge-fill cpu-fill"
                :class="{
                  'is-warn': (monitor.monitorData.value.cpu?.percent || 0) >= 70 && (monitor.monitorData.value.cpu?.percent || 0) < 85,
                  'is-critical': (monitor.monitorData.value.cpu?.percent || 0) >= 85
                }"
                :style="{ width: `${Math.min(100, Math.max(0, monitor.monitorData.value.cpu?.percent || 0))}%` }"
              ></div>
            </div>
          </div>

          <!-- 内存条 -->
          <div class="gauge-item">
            <div class="gauge-item-header">
              <span class="gauge-title">
                <span class="gauge-dot mem"></span>
                <span>物理内存</span>
              </span>
              <div class="gauge-meta mono">
                <span class="gauge-pct font-semibold">{{ monitor.monitorData.value.memory?.percent || 0 }}%</span>
                <span class="gauge-detail">{{ monitor.monitorData.value.memory?.usedFormatted }}/{{ monitor.monitorData.value.memory?.totalFormatted }}</span>
              </div>
            </div>
            <div class="gauge-track">
              <div
                class="gauge-fill mem-fill"
                :class="{
                  'is-warn': (monitor.monitorData.value.memory?.percent || 0) >= 75 && (monitor.monitorData.value.memory?.percent || 0) < 90,
                  'is-critical': (monitor.monitorData.value.memory?.percent || 0) >= 90
                }"
                :style="{ width: `${Math.min(100, Math.max(0, monitor.monitorData.value.memory?.percent || 0))}%` }"
              ></div>
            </div>
          </div>

          <!-- Swap 交换分区条 -->
          <div class="gauge-item">
            <div class="gauge-item-header">
              <span class="gauge-title">
                <span class="gauge-dot swap"></span>
                <span>Swap 交换区</span>
              </span>
              <div class="gauge-meta mono">
                <span class="gauge-pct font-semibold">{{ monitor.monitorData.value.swap?.percent || 0 }}%</span>
                <span class="gauge-detail">
                  {{ monitor.monitorData.value.swap?.totalFormatted === '0' ? '0/0' : `${monitor.monitorData.value.swap?.usedFormatted}/${monitor.monitorData.value.swap?.totalFormatted}` }}
                </span>
              </div>
            </div>
            <div class="gauge-track">
              <div
                class="gauge-fill swap-fill"
                :class="{
                  'is-critical': (monitor.monitorData.value.swap?.percent || 0) >= 80
                }"
                :style="{ width: `${Math.min(100, Math.max(0, monitor.monitorData.value.swap?.percent || 0))}%` }"
              ></div>
            </div>
          </div>
        </div>
      </div>

      <!-- 3. Top 进程列表卡片 (现代分段式排序与数据表格) -->
      <div class="monitor-card processes-card">
        <div class="card-header-compact with-border">
          <div class="card-section-title">
            <IconBase name="terminal" :size="12" />
            <span>Top 进程</span>
          </div>

          <!-- 分段式排序切换器 (完全遵循工具箱设计标准规范) -->
          <div class="segmented-control">
            <button
              class="seg-btn"
              :class="{ 'is-active': currentSort === 'mem' }"
              type="button"
              title="按物理内存占用从大到小排序"
              @click="setSort('mem')"
            >
              内存优先
            </button>
            <button
              class="seg-btn"
              :class="{ 'is-active': currentSort === 'cpu' }"
              type="button"
              title="按 CPU 使用率从大到小排序"
              @click="setSort('cpu')"
            >
              CPU 优先
            </button>
          </div>
        </div>

        <div class="proc-table-wrap">
          <div class="proc-table-head">
            <span class="col-head col-mem">内存</span>
            <span class="col-head col-cpu">CPU</span>
            <span class="col-head col-cmd">命令 / 进程名</span>
          </div>

          <div class="proc-table-body">
            <div
              v-for="proc in processList"
              :key="`${currentSort}-${proc.pid}`"
              class="proc-row"
              :title="`PID: ${proc.pid}\n内存占用: ${proc.rss} (${proc.memPercent}%)\nCPU 占用: ${proc.cpuPercent}%\n完整命令: ${proc.command}`"
            >
              <div class="col-cell col-mem">
                <div
                  class="cell-mini-bar mem-bar"
                  :style="{ width: `${Math.min(100, Math.max(3, (proc.rssBytes / maxMemBytes) * 100))}%` }"
                ></div>
                <span class="cell-val mono">{{ proc.rss }}</span>
              </div>

              <div class="col-cell col-cpu">
                <div
                  class="cell-mini-bar cpu-bar"
                  :style="{ width: `${proc.cpuPercent > 0 ? Math.min(100, Math.max(4, (proc.cpuPercent / maxCpuPercent) * 100)) : 0}%` }"
                ></div>
                <span class="cell-val mono">{{ proc.cpuPercent }}%</span>
              </div>

              <div class="col-cell col-cmd">
                <span class="cell-cmd-name">{{ proc.command }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 4. 网络吞吐与动态流向图卡片 -->
      <div class="monitor-card network-card">
        <div class="card-header-compact">
          <div class="card-section-title">
            <IconBase name="network" :size="12" />
            <span>网络吞吐</span>
          </div>

          <div class="iface-picker">
            <select
              v-model="monitor.selectedIface.value"
              class="iface-select-clean"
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

        <!-- 实时收发速率微胶囊 -->
        <div class="traffic-chips-row">
          <div class="traffic-chip up" title="实时上传发送速率">
            <span class="traffic-arrow">↑</span>
            <span class="traffic-label">上行</span>
            <span class="traffic-val mono">{{ monitor.currentNetwork.value?.txRateFormatted || '0B/s' }}</span>
          </div>
          <div class="traffic-chip down" title="实时下载接收速率">
            <span class="traffic-arrow">↓</span>
            <span class="traffic-label">下行</span>
            <span class="traffic-val mono">{{ monitor.currentNetwork.value?.rxRateFormatted || '0B/s' }}</span>
          </div>
        </div>

        <!-- 波形直方图与刻度 -->
        <div class="waveform-box">
          <div class="waveform-y-axis">
            <span class="y-tick mono">{{ yAxisTicks.top }}</span>
            <span class="y-tick mono">{{ yAxisTicks.mid }}</span>
            <span class="y-tick mono">{{ yAxisTicks.low }}</span>
          </div>
          <canvas ref="canvasRef" class="waveform-canvas-element"></canvas>
        </div>
      </div>
    </div>
  </aside>
</template>