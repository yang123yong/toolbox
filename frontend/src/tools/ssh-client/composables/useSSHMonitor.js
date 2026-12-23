// useSSHMonitor.js: Linux 服务器实时性能监控数据采集与轮询状态管理
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { loadSshClientPrefs, saveSshClientPrefs } from '../utils/sshClientPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useSSHMonitor({ showToast }) {
  const prefs = loadSshClientPrefs()

  // 监控面板展开状态 (本地持久化记忆)
  const isDrawerOpen = ref(prefs.monitorDrawerOpen)

  const loading = ref(false)
  const error = ref('')
  const monitorData = ref(null)

  // 当前选中的网卡名称 ('all' | 'eth0' | 'lo' 等)
  const selectedIface = ref(prefs.monitorSelectedIface)

  // 进程列表排序依据 ('cpu' | 'mem')
  const processSortBy = ref(prefs.monitorProcessSortBy)

  watch([isDrawerOpen, selectedIface, processSortBy], ([open, iface, sort]) => {
    saveSshClientPrefs({
      monitorDrawerOpen: open,
      monitorSelectedIface: iface,
      monitorProcessSortBy: sort,
    })
  })

  // 系统硬件详情模态框可见性
  const isSysInfoModalOpen = ref(false)

  // 历史网络收发速率采样缓冲队列 (最多保留 40 组点，用于绘制动态波形图)
  const trafficHistory = ref([])

  // 历史延时采样队列 (保留最近 3 次)
  const latencyHistory = ref([0, 0, 0])

  // 轮询定时器句柄与请求防并发锁
  let pollTimer = null
  let pollToken = 0
  let currentPollingSessionId = ''
  let isFetching = false
  let fetchSeq = 0
  let consecutiveFailures = 0
  const visibilityGate = createVisibilityGate()

  // 切换监控抽屉展开/折叠
  function toggleDrawer() {
    isDrawerOpen.value = !isDrawerOpen.value
  }

  // 判断一次采集结果是否已过期：轮询请求需同时匹配 token 与会话；
  // 手动刷新（expectedToken 为 null）在轮询暂停后仍应被接受，但不得覆盖正在轮询的其他会话
  function isStaleFetch(sessionId, expectedToken) {
    if (!isDrawerOpen.value) return true
    if (expectedToken !== null) {
      return expectedToken !== pollToken || currentPollingSessionId !== sessionId
    }
    return Boolean(currentPollingSessionId) && currentPollingSessionId !== sessionId
  }

  // 手动拉取一次指标数据 (带防重入锁与 Token 防过期污染)
  async function fetchMonitorData(sessionId, expectedToken = null) {
    if (!sessionId) return
    if (isFetching) {
      return
    }

    isFetching = true
    const seq = ++fetchSeq
    try {
      const respStr = await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'get_sys_monitor',
          sessionId,
        })
      )

      // 若在异步采集过程中已切换会话、关闭抽屉或停止轮询，丢弃过期结果
      if (isStaleFetch(sessionId, expectedToken)) {
        return
      }

      const data = typeof respStr === 'string' ? JSON.parse(respStr) : respStr
      monitorData.value = data
      error.value = ''
      consecutiveFailures = 0

      // 更新延时历史 (保留最近 3 个样本)
      const lat = data.latencyMs || 0
      latencyHistory.value = [...latencyHistory.value.slice(-2), lat]

      // 更新选中网卡的收发速率并入队
      updateTrafficSample(data)

      // 因连续失败自动暂停轮询后，手动刷新成功时恢复定时轮询（下一次采集延后 2 秒，避免重复请求）
      if (expectedToken === null && !currentPollingSessionId && isDrawerOpen.value) {
        startPolling(sessionId, { skipInitialFetch: true })
      }
    } catch (err) {
      if (isStaleFetch(sessionId, expectedToken)) {
        return
      }
      const errMsg = (err?.message || String(err)).replace(/^错误:\s*/, '')
      // 如果只是防重入跳过提示，不污染主错误显示
      if (errMsg.includes('仍在进行中') || errMsg.includes('已自动跳过')) {
        return
      }
      consecutiveFailures++
      console.warn('获取服务器监控指标失败:', err)
      error.value = errMsg

      // 若连续失败超过 4 次，暂缓轮询，避免对断网或死机主机死循环发包
      if (consecutiveFailures >= 4) {
        stopPolling()
        error.value = `${errMsg} (已自动暂停轮询，请检查连接)`
      }
    } finally {
      // 仅由最新一次采集负责复位状态，避免旧请求的 finally 误清新请求的防重入标记
      if (seq === fetchSeq) {
        isFetching = false
        loading.value = false
      }
    }
  }

  // 采样并追加网络流量点
  function updateTrafficSample(data) {
    if (!data?.networks || data.networks.length === 0) return

    // 查找当前选中网卡，不存在则回退至 all 或首个网卡
    let target = data.networks.find((nw) => nw.name === selectedIface.value)
    if (!target) {
      target = data.networks[0]
      selectedIface.value = target.name
    }

    const rxRate = target.rxRate || 0
    const txRate = target.txRate || 0
    const peakRate = Math.max(rxRate, txRate)

    const now = Date.now()
    const point = {
      time: now,
      rxRate,
      txRate,
      peakRate,
    }

    const next = [...trafficHistory.value, point]
    if (next.length > 40) {
      next.shift()
    }
    trafficHistory.value = next
  }

  // 启动轮询（串行 setTimeout 防重入重叠）
  function startPolling(sessionId, { skipInitialFetch = false } = {}) {
    stopPolling()
    if (!sessionId || !isDrawerOpen.value) return

    const token = ++pollToken
    currentPollingSessionId = sessionId
    if (!skipInitialFetch) {
      loading.value = !monitorData.value
    }

    const runCycle = async () => {
      if (token !== pollToken || currentPollingSessionId !== sessionId || !isDrawerOpen.value) return
      if (isPageHidden()) {
        // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
        visibilityGate.pause(() => {
          if (token !== pollToken || currentPollingSessionId !== sessionId || !isDrawerOpen.value) return
          runCycle()
        })
        return
      }
      visibilityGate.dispose()
      await fetchMonitorData(sessionId, token)
      if (token !== pollToken || currentPollingSessionId !== sessionId || !isDrawerOpen.value) return
      pollTimer = setTimeout(runCycle, 2000)
    }

    if (skipInitialFetch) {
      pollTimer = setTimeout(runCycle, 2000)
    } else {
      runCycle()
    }
  }

  // 停止轮询
  function stopPolling() {
    pollToken++
    fetchSeq++
    visibilityGate.dispose()
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    currentPollingSessionId = ''
    isFetching = false
  }

  // 复制 IP 地址
  function copyIP(ip) {
    if (!ip) return
    navigator.clipboard?.writeText(ip).then(
      () => {
        showToast?.(`已复制服务器 IP: ${ip}`, 'success')
      },
      () => {
        showToast?.('复制失败，请手动选择复制', 'warn')
      }
    )
  }

  // 计算当前活动网卡指标
  const currentNetwork = computed(() => {
    if (!monitorData.value?.networks) return null
    return (
      monitorData.value.networks.find((n) => n.name === selectedIface.value) ||
      monitorData.value.networks[0] ||
      null
    )
  })

  // 可选网卡列表
  const networkOptions = computed(() => {
    if (!monitorData.value?.networks) return []
    return monitorData.value.networks.map((n) => n.name)
  })

  // 排序后的进程列表 (CPU / 内存双模式)
  const sortedProcesses = computed(() => {
    if (!monitorData.value) return []
    if (processSortBy.value === 'mem') {
      return monitorData.value.processesMem || []
    }
    return monitorData.value.processesCpu || []
  })

  onBeforeUnmount(() => {
    stopPolling()
  })

  return {
    isDrawerOpen,
    loading,
    error,
    monitorData,
    selectedIface,
    processSortBy,
    isSysInfoModalOpen,
    trafficHistory,
    latencyHistory,
    currentNetwork,
    networkOptions,
    sortedProcesses,
    toggleDrawer,
    fetchMonitorData,
    startPolling,
    stopPolling,
    copyIP,
  }
}

