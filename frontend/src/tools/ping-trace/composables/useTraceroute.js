// 业务逻辑组合式函数：负责 WinMTR 逐跳路由诊断调度、跳点结果收集、进度计算与链路中止控制
import { ref, onMounted, onUnmounted } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

export function useTraceroute({ targetHost, timeoutMs }) {
  const { showToast } = useToast()

  const isTraceRunning = ref(false)
  const maxHops = ref(30)
  const traceTargetIP = ref('')
  const mtrHops = ref([]) // 路由跳点数据列表
  const traceProgress = ref(0) // 探测进度百分比
  let isMounted = true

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

  // 复制某一跳 IP
  function copyHopIP(ip) {
    if (!ip || ip === '*') return
    navigator.clipboard.writeText(ip).then(() => {
      showToast(`已复制节点 IP: ${ip}`)
    })
  }

  onMounted(() => {
    isMounted = true
  })

  onUnmounted(() => {
    isMounted = false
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
