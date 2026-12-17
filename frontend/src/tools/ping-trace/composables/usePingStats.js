// 业务逻辑组合式函数：负责连续 Ping 定时轮询、RTT 统计指标计算、平滑贝塞尔波形计算、诊断报告复制与 CSV 导出
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { formatCsvCell, safeFilenamePart } from '../utils/pingTracePrefs.js'

export function usePingStats({ targetHost, protocol, tcpPort, timeoutMs, packetSize, initialPingInterval = 1000 }) {
  const { showToast } = useToast()
  const { copy } = useClipboard()

  const pingInterval = ref(initialPingInterval) // 毫秒
  const isPingRunning = ref(false)
  let pingTimer = null
  let pingToken = 0
  let nextSeq = 1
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

    const sent = list.length
    let received = 0
    const rtts = []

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

  // 执行单次 Ping 探测（带会话 token 校验，避免慢响应跨会话写入）
  async function executePingStep(sessionToken) {
    if (!isMounted || !isPingRunning.value || sessionToken !== pingToken) return
    const host = targetHost.value.trim()
    if (!host) {
      stopPing()
      showToast('请输入目标主机或 IP 地址', 'warn')
      return
    }

    const seq = nextSeq++
    try {
      const parsedPort = Math.min(65535, Math.max(1, Number(tcpPort.value) || 80))
      const payload = JSON.stringify({
        action: 'ping-once',
        host,
        protocol: protocol.value,
        port: parsedPort,
        timeoutMs: Number(timeoutMs.value) || 1200,
        packetSize: Number(packetSize.value) || 32,
      })

      const res = await RunTool('ping-trace', payload)
      if (!isMounted || !isPingRunning.value || sessionToken !== pingToken) return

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
      if (!isMounted || !isPingRunning.value || sessionToken !== pingToken) return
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
    nextSeq = 1
    if (hoveredIndex.value !== null) {
      hoveredIndex.value = null
    }
    if (showNotification) {
      showToast('已清空 Ping 历史记录', 'info')
    }
  }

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

    if (pingTimer) {
      clearTimeout(pingTimer)
      pingTimer = null
    }

    isPingRunning.value = true
    const sessionToken = ++pingToken

    // 串行异步循环：避免 timeoutMs > pingInterval 时请求堆积与乱序写入
    const runLoop = async () => {
      await executePingStep(sessionToken)
      if (!isMounted || !isPingRunning.value || sessionToken !== pingToken) return
      pingTimer = setTimeout(runLoop, Math.max(200, Number(pingInterval.value) || 1000))
    }

    runLoop()
  }

  function stopPing() {
    pingToken += 1
    isPingRunning.value = false
    if (pingTimer) {
      clearTimeout(pingTimer)
      pingTimer = null
    }
  }

  function togglePing() {
    if (isPingRunning.value) {
      stopPing()
      showToast('已暂停连续 Ping 探测', 'info')
    } else {
      startPing()
      if (isPingRunning.value) {
        showToast('已启动连续 Ping 探测', 'success')
      }
    }
  }

  // 复制统计报告
  async function copyPingReport() {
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

    await copy(report, '已复制 Ping 诊断统计报告到剪贴板')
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
      formatCsvCell(item.time),
      formatCsvCell(item.host),
      formatCsvCell(item.ip),
      item.rttMs,
      item.success ? '"成功"' : '"超时/失败"',
      item.ttl,
      item.bytes,
      formatCsvCell(item.error || ''),
    ])
    const csvContent = '\ufeff' + [headers.join(','), ...rows.map(r => r.join(','))].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `Ping_${safeFilenamePart(targetHost.value)}_${Date.now()}.csv`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
    showToast(`已导出 ${pingHistory.value.length} 条记录为 CSV`, 'success')
  }

  // 图表相关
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

    // 平滑三次贝塞尔曲线路径 (Cubic Bézier Smooth Spline)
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
    stopPing()
    if (resizeObserver) {
      resizeObserver.disconnect()
      resizeObserver = null
    }
  })

  return {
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
    // 图表数据与交互
    svgContainerRef,
    chartWidth,
    chartHeight,
    chartData,
    onChartMouseMove,
    onChartMouseLeave,
  }
}
