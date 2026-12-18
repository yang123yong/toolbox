<!-- Ping 与路由追踪工具：顶层主容器，负责配置输入、连续 Ping 与 WinMTR 路由追踪模式切换及子组件协同 -->
<script setup>
import { computed, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToast } from '@/composables/useToast.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'
import './styles/ping-trace.css'

import { usePingStats } from './composables/usePingStats.js'
import { useTraceroute } from './composables/useTraceroute.js'
import { loadPingTracePrefs, savePingTracePrefs } from './utils/pingTracePrefs.js'

import PingConfigCard from './components/PingConfigCard.vue'
import PingMetricsBar from './components/PingMetricsBar.vue'
import PingChartPanel from './components/PingChartPanel.vue'
import PingLogStream from './components/PingLogStream.vue'
import TracerouteTable from './components/TracerouteTable.vue'

const props = defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const { showToast } = useToast()
const initialPrefs = loadPingTracePrefs()

// 工作模式：ping (连续图形化 Ping) | trace (WinMTR 路由跳点追踪)
const activeTab = ref(initialPrefs.activeTab)

// 通用配置
const targetHost = ref(initialPrefs.targetHost)
const protocol = ref(initialPrefs.protocol) // icmp | tcp
const tcpPort = ref(initialPrefs.tcpPort)
const timeoutMs = ref(initialPrefs.timeoutMs)
const packetSize = ref(initialPrefs.packetSize)

// 常用推荐目标
const quickPresets = [
  { label: '阿里 DNS', host: '223.5.5.5' },
  { label: '百度 (Web)', host: 'baidu.com' },
  { label: '腾讯 DNS', host: '119.29.29.29' },
  { label: '114 DNS', host: '114.114.114.114' },
  { label: 'Google DNS', host: '8.8.8.8' },
]

// 业务 Composable: 连续 Ping
const {
  pingInterval,
  isPingRunning,
  pingHistory,
  hoveredIndex,
  stats,
  startPing,
  stopPing,
  togglePing,
  clearPingHistory,
  copyPingReport,
  exportPingCSV,
  chartWidth,
  chartHeight,
  chartData,
} = usePingStats({
  targetHost,
  protocol,
  tcpPort,
  timeoutMs,
  packetSize,
  initialPingInterval: initialPrefs.pingInterval,
})

// 业务 Composable: Traceroute 路由追踪
const {
  isTraceRunning,
  maxHops,
  traceTargetIP,
  mtrHops,
  traceProgress,
  startTraceroute,
  stopTraceroute,
  copyHopIP,
} = useTraceroute({
  targetHost,
  timeoutMs,
  initialMaxHops: initialPrefs.maxHops,
})

// 连续 Ping 或路由追踪运行中时保留实例，避免冷标签卸载中断任务
useTabDiscardGuard(props.tool?.id || 'ping-trace', () => Boolean(isPingRunning.value || isTraceRunning.value))

// 持久化常用配置到 toolbox.db
watch(
  [activeTab, targetHost, protocol, tcpPort, pingInterval, timeoutMs, packetSize, maxHops],
  ([tab, host, proto, port, interval, timeout, size, hops]) => {
    savePingTracePrefs({
      activeTab: tab,
      targetHost: host,
      protocol: proto,
      tcpPort: port,
      pingInterval: interval,
      timeoutMs: timeout,
      packetSize: size,
      maxHops: hops,
    })
  }
)

// 监听目标主机变更（同时停止进行中的 Ping 或路由追踪，避免串台）
watch(targetHost, (newHost, oldHost) => {
  if (newHost !== oldHost) {
    if (isTraceRunning.value) {
      stopTraceroute(true)
    }
    mtrHops.value = []
    traceTargetIP.value = ''
    traceProgress.value = 0
    if (isPingRunning.value) {
      stopPing()
    }
  }
})

// 监听协议与端口变更
watch([protocol, tcpPort], () => {
  clearPingHistory(false)
  if (isPingRunning.value) {
    stopPing()
    startPing()
  }
})

// 同步 ToolLayout 状态栏与 Ctrl+Enter 快捷启停
const toolStatusLevel = computed(() => {
  if (isPingRunning.value || isTraceRunning.value) return 'running'
  if (activeTab.value === 'ping' && stats.value.sent > 0) {
    return stats.value.lastStatus === 'timeout' ? 'error' : 'ok'
  }
  if (activeTab.value === 'trace' && mtrHops.value.length > 0) return 'ok'
  return 'idle'
})

const toolStatusText = computed(() => {
  if (activeTab.value === 'trace') {
    if (isTraceRunning.value) return `路由追踪中 (${traceProgress.value}%)`
    if (mtrHops.value.length > 0) return `路由追踪完成 (${mtrHops.value.length} 跳)`
    return '就绪'
  }
  if (isPingRunning.value) {
    return stats.value.sent > 0
      ? `探测中 · 已发 ${stats.value.sent} · 丢包 ${stats.value.lossRate}% · 最新 ${stats.value.lastRTT}ms`
      : '探测启动中...'
  }
  if (stats.value.sent > 0) {
    return `已发送 ${stats.value.sent} 次 · 平均 ${stats.value.avgRTT}ms · 丢包 ${stats.value.lossRate}%`
  }
  return '就绪'
})

function onToolRun() {
  if (activeTab.value === 'trace') {
    if (isTraceRunning.value) {
      stopTraceroute()
    } else {
      startTraceroute()
    }
    return
  }
  togglePing()
}

// 快速应用推荐目标
function applyPreset(item) {
  targetHost.value = item.host
  clearPingHistory(false)
  mtrHops.value = []
  traceTargetIP.value = ''
  traceProgress.value = 0
  startPing()
}

// 从 Traceroute 表格某跳一键跳转 Ping 探测
function handleSwitchToPingHop(ip) {
  if (!ip || ip === '*') return
  targetHost.value = ip
  activeTab.value = 'ping'
  clearPingHistory(false)
  startPing()
  showToast(`已切换至节点 ${ip} 进行连续 Ping 探测`, 'info')
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="toolStatusText"
    :status-level="toolStatusLevel"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
    @run="onToolRun"
  >
    <div class="ping-trace-container">
      <!-- 顶部配置与控制卡片 -->
      <PingConfigCard
        v-model:target-host="targetHost"
        v-model:active-tab="activeTab"
        v-model:protocol="protocol"
        v-model:tcp-port="tcpPort"
        v-model:ping-interval="pingInterval"
        v-model:timeout-ms="timeoutMs"
        :is-ping-running="isPingRunning"
        :is-trace-running="isTraceRunning"
        :ping-history-length="pingHistory.length"
        :quick-presets="quickPresets"
        @toggle-ping="togglePing"
        @clear-ping="clearPingHistory"
        @copy-ping-report="copyPingReport"
        @export-ping-csv="exportPingCSV"
        @start-trace="startTraceroute"
        @stop-trace="stopTraceroute"
        @apply-preset="applyPreset"
      />

      <!-- 模式一：图形化连续 Ping -->
      <template v-if="activeTab === 'ping'">
        <section class="ping-view-section">
          <!-- KPI 指标概览条 -->
          <PingMetricsBar :stats="stats" />

          <!-- 实时 RTT 折线波形图 -->
          <PingChartPanel
            v-model:chart-width="chartWidth"
            v-model:hovered-index="hoveredIndex"
            :chart-data="chartData"
            :stats="stats"
            :history-length="pingHistory.length"
            :chart-height="chartHeight"
          />

          <!-- 详细报文流水表 -->
          <PingLogStream :ping-history="pingHistory" />
        </section>
      </template>

      <!-- 模式二：路由跳点追踪 (Traceroute / MTR) -->
      <template v-else>
        <TracerouteTable
          :target-host="targetHost"
          :trace-target-ip="traceTargetIP"
          :mtr-hops="mtrHops"
          :is-trace-running="isTraceRunning"
          :trace-progress="traceProgress"
          @switch-to-ping="handleSwitchToPingHop"
          @copy-ip="copyHopIP"
        />
      </template>
    </div>
  </ToolLayout>
</template>
