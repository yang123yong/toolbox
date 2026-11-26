// 业务逻辑组合式函数：负责 WinMTR 逐跳路由诊断调度、多轮跳点统计收集、进度计算与链路中止控制
import { ref, onMounted, onUnmounted } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

const MTR_ROUNDS = 3

export function useTraceroute({ targetHost, timeoutMs, initialMaxHops = 30 }) {
  const { showToast } = useToast()
  const { copy } = useClipboard()

  const isTraceRunning = ref(false)
  const maxHops = ref(initialMaxHops)
  const traceTargetIP = ref('')
  const mtrHops = ref([]) // 路由跳点数据列表
  const traceProgress = ref(0) // 探测进度百分比
  let isMounted = true
  let traceToken = 0

  function mergeHopSample(existing, res) {
    const timedOut = !res || res.status === 'TIMEOUT' || res.status === 'ERROR'
    const rtt = !timedOut && Number.isFinite(res.rttMs) ? +Number(res.rttMs).toFixed(1) : 0

    existing.sent += 1
    if (!timedOut) {
      existing.recv += 1
      existing.rttMs = rtt
      existing.sumRTT += rtt
      existing.minRTT = existing.minRTT === null ? rtt : Math.min(existing.minRTT, rtt)
      existing.maxRTT = existing.maxRTT === null ? rtt : Math.max(existing.maxRTT, rtt)
      if (res.ip && res.ip !== '*' && existing.ip === '*') {
        existing.ip = res.ip
      }
      if (res.hostname && !existing.hostname) {
        existing.hostname = res.hostname
      }
      if (res.status) {
        existing.status = res.status
      }
      if (res.isFinal) {
        existing.isFinal = true
      }
    } else if (existing.recv === 0) {
      existing.status = res?.status || 'TIMEOUT'
      existing.rttMs = 0
    }

    existing.lossRate = (((existing.sent - existing.recv) / existing.sent) * 100).toFixed(1)
    if (existing.recv > 0 && existing.minRTT !== null) {
      existing.best = `${existing.minRTT.toFixed(1)}ms`
      existing.worst = `${existing.maxRTT.toFixed(1)}ms`
      existing.avg = `${(existing.sumRTT / existing.recv).toFixed(1)}ms`
    } else {
      existing.best = '-'
      existing.worst = '-'
      existing.avg = '-'
    }
  }

  // 发起 WinMTR 多轮逐跳探测
  async function startTraceroute() {
    const host = targetHost.value.trim()
    if (!host) {
      showToast('请输入目标域名或 IP 地址', 'warn')
      return
    }

    const sessionToken = ++traceToken
    isTraceRunning.value = true
    mtrHops.value = []
    traceTargetIP.value = ''
    traceProgress.value = 5

    try {
      const limit = Number(maxHops.value) || 30
      let discoveredCount = 0

      // 第 1 轮：发现路径跳数直至目标节点
      for (let h = 1; h <= limit; h++) {
        if (!isMounted || !isTraceRunning.value || sessionToken !== traceToken) return

        traceProgress.value = Math.min(45, Math.round((h / limit) * 45))
        const res = await RunTool('ping-trace', JSON.stringify({
          action: 'trace-hop',
          host,
          hop: h,
          timeoutMs: Number(timeoutMs.value) || 1200,
          packetSize: 32,
        }))
        if (!isMounted || !isTraceRunning.value || sessionToken !== traceToken) return

        const item = {
          hop: res?.hop || h,
          ip: res?.ip || '*',
          hostname: res?.hostname || '',
          rttMs: 0,
          status: res?.status || 'TIMEOUT',
          isFinal: !!res?.isFinal,
          sent: 0,
          recv: 0,
          sumRTT: 0,
          minRTT: null,
          maxRTT: null,
          lossRate: '0.0',
          best: '-',
          worst: '-',
          avg: '-',
        }
        mergeHopSample(item, res)
        mtrHops.value.push(item)
        discoveredCount = mtrHops.value.length

        if (item.isFinal || item.status === 'SUCCESS') {
          traceTargetIP.value = item.ip
          break
        }
      }

      // 第 2..MTR_ROUNDS 轮：按已发现路径逐跳采样计算真实丢包率与抖动范围
      for (let round = 2; round <= MTR_ROUNDS; round++) {
        for (let idx = 0; idx < discoveredCount; idx++) {
          if (!isMounted || !isTraceRunning.value || sessionToken !== traceToken) return
          const hopRow = mtrHops.value[idx]
          if (!hopRow) continue

          const stepIndex = (round - 2) * discoveredCount + idx + 1
          const totalExtra = Math.max(1, (MTR_ROUNDS - 1) * discoveredCount)
          traceProgress.value = Math.min(98, 45 + Math.round((stepIndex / totalExtra) * 53))

          const res = await RunTool('ping-trace', JSON.stringify({
            action: 'trace-hop',
            host,
            hop: hopRow.hop,
            timeoutMs: Number(timeoutMs.value) || 1200,
            packetSize: 32,
          }))
          if (!isMounted || !isTraceRunning.value || sessionToken !== traceToken) return

          mergeHopSample(hopRow, res)
          if (hopRow.isFinal && hopRow.ip !== '*' && !traceTargetIP.value) {
            traceTargetIP.value = hopRow.ip
          }
        }
      }

      if (isMounted && sessionToken === traceToken && isTraceRunning.value) {
        traceProgress.value = 100
        showToast(`路由探测完成，共检测到 ${mtrHops.value.length} 跳 (${MTR_ROUNDS} 轮采样)`, 'success')
      }
    } catch (err) {
      if (isMounted && sessionToken === traceToken) {
        showToast(`路由探测中断: ${err?.message || err}`, 'error')
      }
    } finally {
      if (isMounted && sessionToken === traceToken) {
        isTraceRunning.value = false
      }
    }
  }

  function stopTraceroute(silent = false) {
    traceToken += 1
    const wasRunning = isTraceRunning.value
    isTraceRunning.value = false
    if (!silent && wasRunning) {
      showToast('已停止路由追踪', 'info')
    }
  }

  // 复制某一跳 IP
  async function copyHopIP(ip) {
    if (!ip || ip === '*') return
    await copy(ip, `已复制节点 IP: ${ip}`)
  }

  onMounted(() => {
    isMounted = true
  })

  onUnmounted(() => {
    isMounted = false
    traceToken += 1
    isTraceRunning.value = false
  })

  return {
    isTraceRunning,
    maxHops,
    traceTargetIP,
    mtrHops,
    traceProgress,
    startTraceroute,
    stopTraceroute,
    copyHopIP,
  }
}
