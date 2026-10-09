<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const { showToast } = useToast()

// 工作模式：ping (连续图形化 Ping) | trace (WinMTR 路由跳点追踪)
const activeTab = ref('ping')

// 通用配置
const targetHost = ref('223.5.5.5')
const protocol = ref('icmp') // icmp | tcp
const tcpPort = ref(80)
const pingInterval = ref(1000) // 毫秒
const timeoutMs = ref(1200)
const packetSize = ref(32)

// 常用推荐目标
const quickPresets = [
  { label: '阿里 DNS', host: '223.5.5.5' },
  { label: '百度 (Web)', host: 'baidu.com' },
  { label: '腾讯 DNS', host: '119.29.29.29' },
  { label: '114 DNS', host: '114.114.114.114' },
  { label: 'Google DNS', host: '8.8.8.8' },
  { label: '本地网关', host: '127.0.0.1' },
]

// =================== 1. 连续 Ping 状态管理 ===================
const isPingRunning = ref(false)
let pingTimer = null
let isMounted = true

const pingHistory = ref([]) // 历史流水记录列表
const maxHistoryLength = 120
const hoveredIndex = ref(null)

// Ping 核心指标统计
const stats = computed(() => {
  const list = pingHistory.value
  if (list.length === 0) {
    return {
      sent: 0,
      received: 0,
      lost: 0,
      lossRate: '0.0',
      minRTT: 0,
      avgRTT: 0,
      maxRTT: 0,
      lastRTT: 0,
      jitter: 0,
      lastStatus: 'idle',
    }
  }

  let sent = list.length
  let received = 0
  let rtts = []

  for (const item of list) {
    if (item.success) {
      received++
      rtts.push(item.rttMs)
    }
  }

  const lost = sent - received
  const lossRate = ((lost / sent) * 100).toFixed(1)

  let minRTT = 0
  let maxRTT = 0
  let avgRTT = 0
  let jitter = 0
  const lastItem = list[list.length - 1]
  const lastRTT = lastItem?.success ? lastItem.rttMs : 0
  const lastStatus = lastItem ? (lastItem.success ? 'ok' : 'timeout') : 'idle'

  if (rtts.length > 0) {
    minRTT = Math.min(...rtts)
    maxRTT = Math.max(...rtts)
    const sum = rtts.reduce((acc, v) => acc + v, 0)
    avgRTT = +(sum / rtts.length).toFixed(1)

    // Jitter: 相邻点差值的平均绝对值
    if (rtts.length > 1) {
      let diffSum = 0
      for (let i = 1; i < rtts.length; i++) {
        diffSum += Math.abs(rtts[i] - rtts[i - 1])
      }
      jitter = +(diffSum / (rtts.length - 1)).toFixed(1)
    }
  }

  return {
    sent,
    received,
    lost,
    lossRate,
    minRTT: +minRTT.toFixed(1),
    avgRTT,
    maxRTT: +maxRTT.toFixed(1),
    lastRTT: +lastRTT.toFixed(1),
    jitter,
    lastStatus,
  }
})

// 执行单次 Ping 探测
async function executePingStep() {
  if (!isMounted || !isPingRunning.value) return
  const host = targetHost.value.trim()
  if (!host) {
    stopPing()
    showToast('请输入目标主机或 IP 地址', 'warn')
    return
  }

  const seq = pingHistory.value.length + 1
  try {
    const payload = JSON.stringify({
      action: 'ping-once',
      host,
      protocol: protocol.value,
      port: Number(tcpPort.value) || 80,
      timeoutMs: Number(timeoutMs.value) || 1200,
      packetSize: Number(packetSize.value) || 32,
    })

    const res = await RunTool('ping-trace', payload)
    if (!isMounted || !isPingRunning.value) return

    const record = {
      seq,
      time: res?.time || new Date().toTimeString().slice(0, 8),
      host,
      ip: res?.ip || host,
      success: !!res?.success,
      rttMs: res?.success ? +(res.rttMs || 0).toFixed(1) : 0,
      ttl: res?.ttl || 0,
      bytes: res?.bytes || packetSize.value,
      error: res?.error || '',
    }

    pingHistory.value.push(record)
    if (pingHistory.value.length > maxHistoryLength) {
      pingHistory.value.shift()
    }
  } catch (err) {
    if (!isMounted || !isPingRunning.value) return
    pingHistory.value.push({
      seq,
      time: new Date().toTimeString().slice(0, 8),
      host,
      ip: host,
      success: false,
      rttMs: 0,
      ttl: 0,
      bytes: packetSize.value,
      error: err?.message || String(err),
    })
  }
}

let lastProbedTarget = ''

function getTargetSignature() {
  const h = targetHost.value.trim()
  return `${h}_${protocol.value}_${protocol.value === 'tcp' ? tcpPort.value : 'icmp'}`
}

function clearPingHistory(showNotification = true) {
  pingHistory.value = []
  if (hoveredIndex) {
    hoveredIndex.value = null
  }
  if (showNotification) {
    showToast('已清空 Ping 历史记录', 'info')
  }
}

// 监听目标主机变更：用户手动输入变更时暂停当前运行，避免对不完整 IP 持续探测
watch(targetHost, (newHost, oldHost) => {
  if (newHost !== oldHost) {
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

function startPing() {
  const host = targetHost.value.trim()
  if (!host) {
    showToast('请输入目标域名或 IP 地址', 'warn')
    return
  }
  const sig = getTargetSignature()
  if (lastProbedTarget && lastProbedTarget !== sig) {
    clearPingHistory(false)
  }
  lastProbedTarget = sig

  isPingRunning.value = true
  executePingStep()
  if (pingTimer) clearInterval(pingTimer)
  pingTimer = setInterval(() => {
    executePingStep()
  }, pingInterval.value)
}

function stopPing() {
  isPingRunning.value = false
  if (pingTimer) {
    clearInterval(pingTimer)
    pingTimer = null
  }
}

function togglePing() {
  if (isPingRunning.value) {
    stopPing()
    showToast('已暂停连续 Ping 探测', 'info')
  } else {
    startPing()
    showToast('已启动连续 Ping 探测', 'success')
  }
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

// 复制统计报告
function copyPingReport() {
  if (pingHistory.value.length === 0) {
    showToast('暂无探测数据可复制', 'warn')
    return
  }
  const s = stats.value
  const report = [
    `=== Ping 探测诊断报告 ===`,
    `目标主机: ${targetHost.value} (${protocol.value.toUpperCase()}${protocol.value === 'tcp' ? ':' + tcpPort.value : ''})`,
    `发送数据包: ${s.sent} 次 | 成功接收: ${s.received} 次`,
    `丢包率: ${s.lossRate}% | 往返抖动: ${s.jitter} ms`,
    `最小延时: ${s.minRTT} ms | 平均延时: ${s.avgRTT} ms | 最大延时: ${s.maxRTT} ms`,
    `生成时间: ${new Date().toLocaleString()}`,
  ].join('\n')

  navigator.clipboard.writeText(report).then(() => {
    showToast('已复制 Ping 诊断统计报告到剪贴板', 'success')
  }).catch(() => {
    showToast('复制失败', 'error')
  })
}

// 导出 CSV
function exportPingCSV() {
  if (pingHistory.value.length === 0) {
    showToast('暂无数据可导出', 'warn')
    return
  }
  const headers = ['序号', '时间戳', '目标主机', '响应IP', '时延(ms)', '状态', 'TTL', '字节数', '错误描述']
  const rows = pingHistory.value.map(item => [
    item.seq,
    `"${item.time}"`,
    `"${item.host}"`,
    `"${item.ip}"`,
    item.rttMs,
    item.success ? '"成功"' : '"超时/失败"',
    item.ttl,
    item.bytes,
    `"${(item.error || '').replace(/"/g, '""')}"`,
  ])
  const csvContent = '\ufeff' + [headers.join(','), ...rows.map(r => r.join(','))].join('\r\n')
  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `Ping_${targetHost.value}_${Date.now()}.csv`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  showToast(`已导出 ${pingHistory.value.length} 条记录为 CSV`, 'success')
}

const svgContainerRef = ref(null)
const chartWidth = ref(800)
const chartHeight = 130
let resizeObserver = null

function onChartMouseMove(e) {
  const n = chartData.value.points.length
  if (n === 0) {
    hoveredIndex.value = null
    return
  }
  const rect = e.currentTarget.getBoundingClientRect()
  const mouseX = e.clientX - rect.left
  const ratio = Math.max(0, Math.min(1, mouseX / rect.width))
  hoveredIndex.value = Math.max(0, Math.min(n - 1, Math.round(ratio * (n - 1))))
}

function onChartMouseLeave() {
  hoveredIndex.value = null
}

const chartData = computed(() => {
  const list = pingHistory.value
  if (list.length === 0) return { points: [], maxVal: 50, avgY: 0, pathD: '', areaD: '' }

  let maxVal = 20
  for (const item of list) {
    if (item.success && item.rttMs > maxVal) {
      maxVal = item.rttMs
    }
  }
  maxVal = Math.ceil(maxVal * 1.25)
  if (maxVal < 30) maxVal = 30

  const n = list.length
  const w = chartWidth.value
  const stepX = n > 1 ? w / (n - 1) : w / 2

  const points = list.map((item, idx) => {
    const x = +(idx * stepX).toFixed(1)
    let y = chartHeight - 12
    if (item.success) {
      const ratio = Math.min(item.rttMs / maxVal, 1)
      y = +(chartHeight - 14 - ratio * (chartHeight - 32)).toFixed(1)
    }
    return {
      x,
      y,
      rttMs: item.rttMs,
      success: item.success,
      seq: item.seq,
      time: item.time,
      error: item.error,
    }
  })

  // 平滑三次贝塞尔曲线路径 (Cubic Bézier Smooth Spline，平滑流动效果)
  let pathD = ''
  let areaD = ''
  if (points.length === 1) {
    pathD = `M ${points[0].x} ${points[0].y}`
    areaD = `M ${points[0].x} ${chartHeight} L ${points[0].x} ${points[0].y} L ${points[0].x} ${chartHeight} Z`
  } else if (points.length > 1) {
    const tension = 0.2
    pathD = `M ${points[0].x} ${points[0].y}`
    areaD = `M ${points[0].x} ${chartHeight} L ${points[0].x} ${points[0].y}`

    for (let i = 0; i < points.length - 1; i++) {
      const p0 = i > 0 ? points[i - 1] : points[i]
      const p1 = points[i]
      const p2 = points[i + 1]
      const p3 = i < points.length - 2 ? points[i + 2] : p2

      const cp1x = +(p1.x + (p2.x - p0.x) * tension).toFixed(1)
      const cp1y = +(p1.y + (p2.y - p0.y) * tension).toFixed(1)
      const cp2x = +(p2.x - (p3.x - p1.x) * tension).toFixed(1)
      const cp2y = +(p2.y - (p3.y - p1.y) * tension).toFixed(1)

      const seg = ` C ${cp1x} ${cp1y}, ${cp2x} ${cp2y}, ${p2.x} ${p2.y}`
      pathD += seg
      areaD += seg
    }

    areaD += ` L ${points[points.length - 1].x} ${chartHeight} Z`
  }

  // 均线 Y 坐标
  const avgVal = stats.value.avgRTT
  const avgRatio = Math.min(avgVal / maxVal, 1)
  const avgY = +(chartHeight - 14 - avgRatio * (chartHeight - 32)).toFixed(1)

  return { points, maxVal, avgY, pathD, areaD }
})

// =================== 3. 路由跳点追踪 (Traceroute / MTR) ===================
const isTraceRunning = ref(false)
const maxHops = ref(30)
const traceTargetIP = ref('')
const mtrHops = ref([]) // 路由跳点数据列表
const traceProgress = ref(0) // 探测进度百分比

// 发起 WinMTR 逐跳探测
async function startTraceroute() {
  const host = targetHost.value.trim()
  if (!host) {
    showToast('请输入目标域名或 IP 地址', 'warn')
    return
  }

  isTraceRunning.value = true
  mtrHops.value = []
  traceTargetIP.value = ''
  traceProgress.value = 5

  try {
    const limit = Number(maxHops.value) || 30
    for (let h = 1; h <= limit; h++) {
      if (!isMounted || !isTraceRunning.value) break

      const payload = JSON.stringify({
        action: 'trace-hop',
        host,
        hop: h,
        timeoutMs: Number(timeoutMs.value) || 1200,
        packetSize: 32,
      })

      traceProgress.value = Math.round((h / limit) * 90)
      const res = await RunTool('ping-trace', payload)
      if (!isMounted || !isTraceRunning.value) break

      if (res) {
        const item = {
          hop: res.hop || h,
          ip: res.ip || '*',
          hostname: res.hostname || '',
          rttMs: res.rttMs ? +(res.rttMs).toFixed(1) : 0,
          status: res.status || 'TIMEOUT',
          isFinal: !!res.isFinal,
          sent: 1,
          recv: res.status === 'TIMEOUT' ? 0 : 1,
          lossRate: res.status === 'TIMEOUT' ? '100.0' : '0.0',
          best: res.status === 'TIMEOUT' ? '-' : `${(+res.rttMs).toFixed(1)}ms`,
          worst: res.status === 'TIMEOUT' ? '-' : `${(+res.rttMs).toFixed(1)}ms`,
          avg: res.status === 'TIMEOUT' ? '-' : `${(+res.rttMs).toFixed(1)}ms`,
        }
        mtrHops.value.push(item)

        if (item.isFinal || item.status === 'SUCCESS') {
          traceTargetIP.value = item.ip
          break
        }
      }
    }
    traceProgress.value = 100
    showToast(`路由探测完成，共检测到 ${mtrHops.value.length} 个中间跳点`, 'success')
  } catch (err) {
    showToast(`路由探测中断: ${err?.message || err}`, 'error')
  } finally {
    if (isMounted) {
      isTraceRunning.value = false
    }
  }
}

function stopTraceroute() {
  isTraceRunning.value = false
  showToast('已停止路由追踪', 'info')
}

// 点击某一跳的 IP 一键切换到 Ping 模式探测
function switchToPingHop(ip) {
  if (!ip || ip === '*') return
  targetHost.value = ip
  activeTab.value = 'ping'
  clearPingHistory()
  startPing()
  showToast(`已切换至节点 ${ip} 进行连续 Ping 探测`, 'info')
}

// 复制某一跳 IP
function copyHopIP(ip) {
  if (!ip || ip === '*') return
  navigator.clipboard.writeText(ip).then(() => {
    showToast(`已复制节点 IP: ${ip}`)
  })
}

// 生命周期
onMounted(() => {
  isMounted = true
  if (svgContainerRef.value) {
    chartWidth.value = Math.max(300, Math.round(svgContainerRef.value.clientWidth || 800))
    resizeObserver = new ResizeObserver((entries) => {
      for (const entry of entries) {
        if (entry.contentRect.width > 0) {
          chartWidth.value = Math.round(entry.contentRect.width)
        }
      }
    })
    resizeObserver.observe(svgContainerRef.value)
  }
})

onUnmounted(() => {
  isMounted = false
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (pingTimer) {
    clearInterval(pingTimer)
    pingTimer = null
  }
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div class="ping-trace-container">
      <!-- 顶部控制与配置卡片 -->
      <section class="control-panel">
        <div class="control-row">
          <!-- 目标主机输入 -->
          <div class="host-input-wrap">
            <span class="input-prefix">目标主机:</span>
            <input
              v-model="targetHost"
              type="text"
              placeholder="输入 IP 或域名，如 223.5.5.5 或 baidu.com"
              class="host-input font-mono"
              @keydown.enter="activeTab === 'ping' ? togglePing() : startTraceroute()"
            />
          </div>

          <!-- 模式切换：Ping / Traceroute -->
          <div class="tab-pill-group">
            <button
              type="button"
              :class="['tab-pill-btn', { active: activeTab === 'ping' }]"
              @click="activeTab = 'ping'"
            >
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M22 12h-4l-3 9L9 3l-3 9H2"></path>
              </svg>
              <span>Ping</span>
            </button>
            <button
              type="button"
              :class="['tab-pill-btn', { active: activeTab === 'trace' }]"
              @click="activeTab = 'trace'"
            >
              <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="10"></circle>
                <polygon points="16.24 7.76 14.12 14.12 7.76 16.24 9.88 9.88 16.24 7.76"></polygon>
              </svg>
              <span>路由追踪</span>
            </button>
          </div>

          <!-- 协议选择 -->
          <div class="segment-group">
            <button
              type="button"
              :class="['segment-btn', { active: protocol === 'icmp' }]"
              title="ICMP 原生 Ping 探测"
              @click="protocol = 'icmp'"
            >
              ICMP
            </button>
            <button
              type="button"
              :class="['segment-btn', { active: protocol === 'tcp' }]"
              title="TCP 端口连接时延探测（适用于主机禁 ping 场景）"
              @click="protocol = 'tcp'"
            >
              TCP
            </button>
          </div>

          <!-- TCP 端口输入 -->
          <div v-if="protocol === 'tcp'" class="port-input-wrap">
            <span class="sub-label">端口:</span>
            <input
              v-model.number="tcpPort"
              placeholder="端口"
              class="port-input font-mono"
            />
          </div>

          <!-- Ping 间隔选择 -->
          <div v-if="activeTab === 'ping'" class="option-select-wrap">
            <span class="sub-label">间隔:</span>
            <select v-model.number="pingInterval" class="option-select">
              <option :value="500">0.5秒</option>
              <option :value="1000">1.0秒</option>
              <option :value="2000">2.0秒</option>
              <option :value="3000">3.0秒</option>
            </select>
          </div>

          <!-- 超时设置 -->
          <div class="option-select-wrap">
            <span class="sub-label">超时:</span>
            <select v-model.number="timeoutMs" class="option-select">
              <option :value="800">800ms</option>
              <option :value="1200">1.2s</option>
              <option :value="2000">2.0s</option>
              <option :value="3000">3.0s</option>
            </select>
          </div>

          <!-- 操作按钮组 -->
          <div class="action-buttons">
            <!-- Ping 模式按钮 -->
            <template v-if="activeTab === 'ping'">
              <button
                type="button"
                :class="['btn-action-primary', { running: isPingRunning }]"
                @click="togglePing"
              >
                <span v-if="isPingRunning" class="btn-pulse-dot"></span>
                <span>{{ isPingRunning ? '暂停探测' : '开始探测' }}</span>
              </button>
              <button
                type="button"
                class="btn-action-ghost"
                title="清空历史探测数据"
                @click="clearPingHistory"
              >
                清空
              </button>
              <button
                type="button"
                class="btn-action-ghost"
                title="复制诊断报告到剪贴板"
                :disabled="pingHistory.length === 0"
                @click="copyPingReport"
              >
                复制
              </button>
              <button
                type="button"
                class="btn-action-ghost"
                title="导出 CSV 文件"
                :disabled="pingHistory.length === 0"
                @click="exportPingCSV"
              >
                导出
              </button>
            </template>

            <!-- Traceroute 模式按钮 -->
            <template v-else>
              <button
                v-if="!isTraceRunning"
                type="button"
                class="btn-action-primary"
                @click="startTraceroute"
              >
                发起追踪
              </button>
              <button
                v-else
                type="button"
                class="btn-action-danger"
                @click="stopTraceroute"
              >
                停止追踪
              </button>
            </template>
          </div>
        </div>

        <!-- 常用预设目标快速点击行 -->
        <div class="presets-row">
          <span class="preset-label">快捷目标:</span>
          <div class="preset-chips">
            <button
              v-for="p in quickPresets"
              :key="p.host"
              type="button"
              :class="['preset-chip', { active: targetHost.trim() === p.host }]"
              @click="applyPreset(p)"
            >
              {{ p.label }} ({{ p.host }})
            </button>
          </div>
        </div>
      </section>

      <!-- =================== 模式一：图形化连续 Ping =================== -->
      <section v-if="activeTab === 'ping'" class="ping-view-section">
        <!-- 核心统计指标卡片 Grid -->
        <div class="kpi-grid">
          <div class="kpi-card highlight">
            <div class="kpi-header">
              <span class="kpi-title">最新延迟 (Last)</span>
              <span
                :class="['kpi-status-badge', {
                  ok: stats.lastStatus === 'ok' && stats.lastRTT <= 60,
                  medium: stats.lastStatus === 'ok' && stats.lastRTT > 60 && stats.lastRTT <= 150,
                  bad: stats.lastStatus === 'ok' && stats.lastRTT > 150,
                  loss: stats.lastStatus === 'timeout'
                }]"
              >
                {{ stats.lastStatus === 'timeout' ? '超时' : stats.lastRTT <= 60 ? '极佳' : stats.lastRTT <= 150 ? '良好' : '偏高' }}
              </span>
            </div>
            <div class="kpi-val font-mono">
              <span class="val-num">{{ stats.lastStatus === 'timeout' ? '-' : stats.lastRTT }}</span>
              <span class="val-unit">ms</span>
            </div>
          </div>

          <div class="kpi-card">
            <div class="kpi-header">
              <span class="kpi-title">平均延迟 (Avg)</span>
            </div>
            <div class="kpi-val font-mono">
              <span class="val-num">{{ stats.avgRTT }}</span>
              <span class="val-unit">ms</span>
            </div>
          </div>

          <div class="kpi-card">
            <div class="kpi-header">
              <span class="kpi-title">极值区间 (Min / Max)</span>
            </div>
            <div class="kpi-val font-mono">
              <span class="val-sub">{{ stats.minRTT }}ms</span>
              <span class="val-sep">/</span>
              <span class="val-sub">{{ stats.maxRTT }}ms</span>
            </div>
          </div>

          <div class="kpi-card">
            <div class="kpi-header">
              <span class="kpi-title">网络抖动 (Jitter)</span>
            </div>
            <div class="kpi-val font-mono">
              <span class="val-num">{{ stats.jitter }}</span>
              <span class="val-unit">ms</span>
            </div>
          </div>

          <div class="kpi-card" :class="{ danger: Number(stats.lossRate) > 0 }">
            <div class="kpi-header">
              <span class="kpi-title">丢包率 (Packet Loss)</span>
              <span class="kpi-count-hint">{{ stats.received }}/{{ stats.sent }}</span>
            </div>
            <div class="kpi-val font-mono">
              <span class="val-num">{{ stats.lossRate }}</span>
              <span class="val-unit">%</span>
            </div>
          </div>
        </div>

        <!-- 实时 RTT 动态波动折线走势图 -->
        <div class="chart-panel">
          <div class="chart-header">
            <div class="chart-title-wrap">
              <span class="chart-title">实时往返时延 (RTT) 波动曲线</span>
              <span class="chart-subtitle">实时监控最近 {{ pingHistory.length }} 次发包时延与网络链路抖动</span>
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
            <div v-if="pingHistory.length === 0" class="chart-empty">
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
              v-if="hoveredIndex !== null && chartData.points[hoveredIndex]"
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

        <!-- 详细流水记录列表 -->
        <div class="history-table-card">
          <div class="history-table-wrap">
            <table class="ping-table">
              <thead>
                <tr>
                  <th style="width: 65px; text-align: center;">#序号</th>
                  <th style="width: 110px;">时间</th>
                  <th style="width: 160px;">目标 IP / 域名</th>
                  <th style="width: 120px;">响应延时</th>
                  <th style="width: 95px; text-align: center;">状态</th>
                  <th style="width: 80px; text-align: center;">TTL</th>
                  <th style="width: 90px; text-align: center;">数据包</th>
                  <th>诊断详细信息</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="pingHistory.length === 0">
                  <td colspan="8" class="empty-table-cell">
                    暂无探测流水，点击上方「开始探测」启动连续监控
                  </td>
                </tr>
                <tr
                  v-for="item in [...pingHistory].reverse()"
                  :key="item.seq"
                  :class="['ping-row', { 'row-lost': !item.success }]"
                >
                  <td style="text-align: center;" class="font-mono text-dim">#{{ item.seq }}</td>
                  <td class="font-mono text-dim">{{ item.time }}</td>
                  <td class="font-mono text-highlight">{{ item.ip }}</td>
                  <td>
                    <span
                      v-if="item.success"
                      :class="['rtt-badge font-mono', {
                        fast: item.rttMs <= 50,
                        normal: item.rttMs > 50 && item.rttMs <= 150,
                        slow: item.rttMs > 150
                      }]"
                    >
                      {{ item.rttMs }} ms
                    </span>
                    <span v-else class="rtt-badge timeout font-mono">-</span>
                  </td>
                  <td style="text-align: center;">
                    <span :class="['status-chip', item.success ? 'ok' : 'lost']">
                      {{ item.success ? '成功' : '超时' }}
                    </span>
                  </td>
                  <td style="text-align: center;" class="font-mono text-dim">
                    {{ item.success && item.ttl > 0 ? item.ttl : '-' }}
                  </td>
                  <td style="text-align: center;" class="font-mono text-dim">
                    {{ item.bytes }} B
                  </td>
                  <td class="info-cell text-dim">
                    {{ item.error || '正常往返响应' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <!-- =================== 模式二：路由跳点追踪 (Traceroute / MTR) =================== -->
      <section v-else class="trace-view-section">
        <!-- 进度与摘要条 -->
        <div class="trace-status-bar">
          <div class="trace-summary-info">
            <span>目标主机: <strong class="font-mono text-highlight">{{ targetHost }}</strong></span>
            <span v-if="traceTargetIP">目标解析 IP: <strong class="font-mono text-accent">{{ traceTargetIP }}</strong></span>
            <span>已探测跳数: <strong>{{ mtrHops.length }}</strong> 跳</span>
          </div>

          <!-- 进度条 -->
          <div v-if="isTraceRunning" class="trace-progress-wrap">
            <div class="progress-bar-bg">
              <div class="progress-bar-fill" :style="{ width: `${traceProgress}%` }"></div>
            </div>
            <span class="progress-text font-mono">{{ traceProgress }}% 探测中...</span>
          </div>
        </div>

        <!-- MTR 跳点表格 -->
        <div class="trace-table-card">
          <div class="trace-table-wrap">
            <table class="mtr-table">
              <thead>
                <tr>
                  <th style="width: 70px; text-align: center;">跳数</th>
                  <th style="width: 220px;">节点 IP 地址</th>
                  <th style="width: 200px;">反查主机名 / 域名</th>
                  <th style="width: 110px; text-align: center;">丢包率 (Loss)</th>
                  <th style="width: 100px;">当前延时</th>
                  <th style="width: 90px;">最优 (Min)</th>
                  <th style="width: 90px;">最差 (Max)</th>
                  <th style="width: 100px; text-align: center;">状态</th>
                  <th style="width: 130px; text-align: center;">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="mtrHops.length === 0">
                  <td colspan="9" class="empty-table-cell">
                    {{ isTraceRunning ? '正在逐跳探测网络路径节点...' : '点击上方「发起路由追踪」开始检测各跳节点时延与丢包率' }}
                  </td>
                </tr>
                <tr
                  v-for="hop in mtrHops"
                  :key="hop.hop"
                  :class="['mtr-row', { final: hop.isFinal, timeout: hop.status === 'TIMEOUT' }]"
                >
                  <!-- 跳数 -->
                  <td style="text-align: center;">
                    <span class="hop-badge font-mono">{{ hop.hop }}</span>
                  </td>

                  <!-- IP 地址 -->
                  <td>
                    <div class="ip-cell font-mono">
                      <span :class="{ 'text-danger': hop.ip === '*', 'text-highlight': hop.ip !== '*' }">
                        {{ hop.ip === '*' ? '* (节点无响应/禁ICMP)' : hop.ip }}
                      </span>
                    </div>
                  </td>

                  <!-- 主机名 -->
                  <td class="hostname-cell text-dim font-mono">
                    {{ hop.hostname || '-' }}
                  </td>

                  <!-- 丢包率 -->
                  <td style="text-align: center;">
                    <div class="loss-cell font-mono">
                      <span :class="['loss-text', { danger: Number(hop.lossRate) > 0 }]">
                        {{ hop.lossRate }}%
                      </span>
                    </div>
                  </td>

                  <!-- 当前延时 -->
                  <td class="font-mono">
                    <span
                      v-if="hop.rttMs > 0"
                      :class="['rtt-chip', {
                        fast: hop.rttMs <= 50,
                        normal: hop.rttMs > 50 && hop.rttMs <= 150,
                        slow: hop.rttMs > 150
                      }]"
                    >
                      {{ hop.rttMs }}ms
                    </span>
                    <span v-else class="text-dim">-</span>
                  </td>

                  <!-- 最优 -->
                  <td class="font-mono text-dim">{{ hop.best }}</td>

                  <!-- 最差 -->
                  <td class="font-mono text-dim">{{ hop.worst }}</td>

                  <!-- 状态徽章 -->
                  <td style="text-align: center;">
                    <span v-if="hop.isFinal" class="status-chip final">目标节点</span>
                    <span v-else-if="hop.status === 'TIMEOUT'" class="status-chip timeout">节点超时</span>
                    <span v-else class="status-chip ok">正常路由</span>
                  </td>

                  <!-- 快捷操作 -->
                  <td style="text-align: center;">
                    <div class="action-btn-row">
                      <button
                        v-if="hop.ip !== '*'"
                        type="button"
                        class="btn-icon-sub"
                        title="复制该节点 IP"
                        @click="copyHopIP(hop.ip)"
                      >
                        复制
                      </button>
                      <button
                        v-if="hop.ip !== '*'"
                        type="button"
                        class="btn-icon-sub ping"
                        title="针对该中间跳点开启连续 Ping"
                        @click="switchToPingHop(hop.ip)"
                      >
                        Ping该点
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>
    </div>
  </ToolLayout>
</template>

<style scoped>
.ping-trace-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 12px;
  overflow: hidden;
  padding: 4px;
}

/* 顶部配置面板 */
.control-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px 16px;
  background-color: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
}

.control-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: nowrap;
}

.host-input-wrap {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 0 1 200px;
  min-width: 140px;
  max-width: 240px;
}

.input-prefix {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-dim);
  white-space: nowrap;
}

.host-input {
  flex: 1;
  min-width: 80px;
  height: 30px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background-color: var(--bg-card);
  color: var(--text);
  font-size: 12.5px;
  outline: none;
  transition: border-color 0.15s;
}

.host-input:focus {
  border-color: var(--accent);
}

/* 模式切换胶囊按钮 */
.tab-pill-group {
  display: inline-flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
  flex-shrink: 0;
}

.tab-pill-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.tab-pill-btn:hover {
  color: var(--text);
}

.tab-pill-btn.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 500;
}

/* 分段按钮组 */
.segment-group {
  display: inline-flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
  flex-shrink: 0;
}

.segment-btn {
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 11.5px;
  padding: 3px 8px;
  border-radius: 4px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.segment-btn:hover {
  color: var(--text);
}

.segment-btn.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 500;
}

.port-input-wrap,
.option-select-wrap {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.sub-label {
  font-size: 11.5px;
  color: var(--text-dim);
  white-space: nowrap;
}

.port-input {
  width: 48px;
  height: 30px;
  padding: 0 4px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-card);
  color: var(--text);
  font-size: 12px;
  text-align: center;
  outline: none;
  -moz-appearance: textfield;
}

.port-input::-webkit-outer-spin-button,
.port-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.option-select {
  height: 30px;
  padding: 0 4px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-card);
  color: var(--text);
  font-size: 11.5px;
  outline: none;
  cursor: pointer;
}

/* 操作按钮 */
.action-buttons {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
  flex-shrink: 0;
}

.btn-action-primary {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 12px;
  border-radius: 6px;
  border: none;
  background: var(--accent);
  color: #ffffff;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.btn-action-primary:hover {
  opacity: 0.9;
}

.btn-action-primary.running {
  background: #d97706;
}

.btn-action-danger {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 12px;
  border-radius: 6px;
  border: none;
  background: #f85149;
  color: #ffffff;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}

.btn-pulse-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #ffffff;
  animation: pulse 1s infinite alternate;
}

@keyframes pulse {
  from { opacity: 0.4; }
  to { opacity: 1; transform: scale(1.2); }
}

.btn-action-ghost {
  height: 30px;
  padding: 0 8px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text);
  border-radius: 6px;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}

.btn-action-ghost:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-action-ghost:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

@media (max-width: 640px) {
  .control-row {
    flex-wrap: wrap;
  }
}

/* 预设目标行 */
.presets-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  border-top: 1px dashed var(--border);
  padding-top: 8px;
}

.preset-label {
  color: var(--text-dim);
  white-space: nowrap;
}

.preset-chips {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.preset-chip {
  background: var(--bg-card);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.15s;
}

.preset-chip:hover {
  color: var(--text);
  border-color: var(--accent);
}

.preset-chip.active {
  background: rgba(59, 130, 246, 0.12);
  color: var(--accent);
  border-color: var(--accent);
}

/* =================== Ping 视图样式 =================== */
.ping-view-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

/* KPI 卡片 Grid */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 10px;
}

.kpi-card {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.kpi-card.highlight {
  border-color: var(--accent);
  background: rgba(59, 130, 246, 0.04);
}

.kpi-card.danger {
  border-color: rgba(248, 81, 73, 0.4);
}

.kpi-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.kpi-title {
  font-size: 12px;
  color: var(--text-dim);
}

.kpi-count-hint {
  font-size: 11px;
  color: var(--text-dim);
}

.kpi-status-badge {
  font-size: 10.5px;
  padding: 1px 6px;
  border-radius: 10px;
  font-weight: 500;
}

.kpi-status-badge.ok {
  background: rgba(63, 185, 80, 0.15);
  color: #3fb950;
}

.kpi-status-badge.medium {
  background: rgba(88, 166, 255, 0.15);
  color: #58a6ff;
}

.kpi-status-badge.bad {
  background: rgba(210, 153, 34, 0.15);
  color: #d29922;
}

.kpi-status-badge.loss {
  background: rgba(248, 81, 73, 0.15);
  color: #f85149;
}

.kpi-val {
  display: flex;
  align-items: baseline;
  gap: 4px;
}

.val-num {
  font-size: 20px;
  font-weight: 700;
  color: var(--text);
}

.val-unit {
  font-size: 12px;
  color: var(--text-dim);
}

.val-sub {
  font-size: 14px;
  font-weight: 600;
  color: var(--text);
}

.val-sep {
  color: var(--text-dim);
  font-size: 12px;
}

/* 曲线图面板 */
.chart-panel {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.chart-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.chart-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}

.chart-subtitle {
  font-size: 11.5px;
  color: var(--text-dim);
  margin-left: 8px;
}

.chart-legend {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 11.5px;
  color: var(--text-dim);
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.legend-item .dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
}

.legend-item .dot.green { background: #3fb950; }
.legend-item .dot.blue { background: #58a6ff; }
.legend-item .dot.red { background: #f85149; }
.legend-item .line.dashed {
  width: 14px;
  height: 1px;
  border-top: 1px dashed var(--accent);
}

.svg-container {
  position: relative;
  width: 100%;
  height: 130px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow: hidden;
  cursor: crosshair;
}

.chart-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  font-size: 13px;
  color: var(--text-dim);
}

.rtt-svg {
  width: 100%;
  height: 100%;
  display: block;
}

.chart-node {
  pointer-events: none;
  transition: r 0.1s ease;
}

.chart-node.ok { fill: #3fb950; }
.chart-node.medium { fill: #58a6ff; }
.chart-node.high { fill: #d29922; }
.chart-node.lost { fill: #f85149; }

.chart-node.active {
  stroke: #ffffff;
  stroke-width: 1.5;
}

.chart-tooltip {
  position: absolute;
  top: 10px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.25);
  border-radius: 4px;
  padding: 4px 8px;
  font-size: 11px;
  pointer-events: none;
  z-index: 10;
  white-space: nowrap;
  transition: left 0.05s ease-out;
}

.tooltip-val.ok { color: #3fb950; font-weight: 600; }
.tooltip-val.lost { color: #f85149; font-weight: 600; }

/* 流水表格 */
.history-table-card {
  flex: 1;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: 160px;
}

.history-table-wrap,
.trace-table-wrap {
  flex: 1;
  overflow-x: hidden;
  overflow-y: auto;
}

.ping-table,
.mtr-table {
  width: 100%;
  table-layout: fixed;
  border-collapse: collapse;
  text-align: left;
  font-size: 12.5px;
}

.ping-table th,
.mtr-table th {
  position: sticky;
  top: 0;
  background-color: var(--bg-card);
  color: var(--text-dim);
  font-weight: 500;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  z-index: 2;
  white-space: nowrap;
}

.ping-table td,
.mtr-table td {
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
  color: var(--text);
  vertical-align: middle;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ping-row:hover,
.mtr-row:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

html[data-theme="light"] .ping-row:hover,
html[data-theme="light"] .mtr-row:hover {
  background-color: rgba(0, 0, 0, 0.02);
}

.ping-row.row-lost {
  background-color: rgba(248, 81, 73, 0.05);
}

.rtt-badge {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11.5px;
  font-weight: 600;
}

.rtt-badge.fast {
  background: rgba(63, 185, 80, 0.15);
  color: #3fb950;
}

.rtt-badge.normal {
  background: rgba(88, 166, 255, 0.15);
  color: #58a6ff;
}

.rtt-badge.slow {
  background: rgba(210, 153, 34, 0.15);
  color: #d29922;
}

.rtt-badge.timeout {
  color: #f85149;
}

.status-chip {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 10px;
  font-size: 11px;
}

.status-chip.ok {
  background: rgba(63, 185, 80, 0.15);
  color: #3fb950;
}

.status-chip.lost,
.status-chip.timeout {
  background: rgba(248, 81, 73, 0.15);
  color: #f85149;
}

.status-chip.final {
  background: rgba(59, 130, 246, 0.15);
  color: var(--accent);
  font-weight: 600;
}

.text-dim { color: var(--text-dim); }
.text-highlight { color: var(--text); font-weight: 500; }
.text-danger { color: #f85149; }
.text-accent { color: var(--accent); }

.empty-table-cell {
  text-align: center;
  padding: 40px !important;
  color: var(--text-dim);
}

/* =================== MTR 路由追踪视图样式 =================== */
.trace-view-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.trace-status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 16px;
  font-size: 13px;
  gap: 16px;
  flex-wrap: wrap;
}

.trace-summary-info {
  display: flex;
  align-items: center;
  gap: 16px;
}

.trace-progress-wrap {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 220px;
}

.progress-bar-bg {
  flex: 1;
  height: 8px;
  border-radius: 4px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  overflow: hidden;
}

.progress-bar-fill {
  height: 100%;
  background: var(--accent);
  transition: width 0.2s ease;
}

.progress-text {
  font-size: 11.5px;
  color: var(--accent);
  white-space: nowrap;
}

.trace-table-card {
  flex: 1;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.hop-badge {
  background: var(--bg-card);
  border: 1px solid var(--border);
  padding: 2px 7px;
  border-radius: 4px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--text);
}

.loss-text.danger {
  color: #f85149;
  font-weight: 600;
}

.action-btn-row {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  justify-content: center;
}

.btn-icon-sub {
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-icon-sub:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-icon-sub.ping:hover {
  border-color: #3fb950;
  color: #3fb950;
  background: rgba(63, 185, 80, 0.1);
}
</style>
