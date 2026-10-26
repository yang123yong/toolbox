// 抓包核心运行状态、网卡嗅探通信与事件轮询 Composable
import { reactive, ref, onMounted, onUnmounted, watch } from 'vue'
import { RunTool, RelaunchAsAdmin } from '@wailsjs/go/main/App'

export function useSnifferState({ silentRun, isActive, onPacketsReceived, showToast }) {
  const status = reactive({
    running: false,
    isAdmin: false,
    selectedNic: '',
    selectedIP: '',
    startTime: '',
    totalPackets: 0,
    totalBytes: 0,
    displayedCount: 0,
    interfaces: [],
    errorMessage: '',
  })

  const chosenNicIP = ref('')
  const isRefreshing = ref(false)
  let pollTimer = null

  // 格式化内存/字节大小
  function formatBytes(bytes) {
    if (bytes <= 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
  }

  async function fetchStatus(manual = false) {
    const startTime = Date.now()
    if (manual) {
      isRefreshing.value = true
    }

    try {
      const res = await silentRun({ action: 'status' })
      if (!res) return

      status.running = res.running
      status.isAdmin = res.isAdmin
      status.selectedNic = res.selectedNic
      status.selectedIP = res.selectedIP
      status.startTime = res.startTime
      status.totalPackets = res.totalPackets || 0
      status.totalBytes = res.totalBytes || 0
      status.displayedCount = res.displayedCount || 0
      status.interfaces = res.interfaces || []
      status.errorMessage = res.errorMessage || ''

      if (!chosenNicIP.value && res.selectedIP) {
        chosenNicIP.value = res.selectedIP
      } else if (!chosenNicIP.value && status.interfaces.length > 0) {
        const activeNic = status.interfaces.find(n => n.supportsRaw) || status.interfaces[0]
        if (activeNic) chosenNicIP.value = activeNic.ipv4
      }

      if (res.packets && typeof onPacketsReceived === 'function') {
        onPacketsReceived(res.packets)
      }

      if (manual && typeof showToast === 'function') {
        const elapsed = Date.now() - startTime
        const delay = Math.max(0, 400 - elapsed)
        setTimeout(() => {
          showToast(`状态已更新：${status.running ? '正在抓包' : '空闲'}，已截获 ${status.totalPackets} 个包`, 'success')
        }, delay)
      }
    } catch (err) {
      console.error('获取抓包状态失败:', err)
      if (manual && typeof showToast === 'function') {
        showToast('获取抓包状态失败: ' + String(err), 'error')
      }
    } finally {
      if (manual) {
        const elapsed = Date.now() - startTime
        const delay = Math.max(0, 400 - elapsed)
        setTimeout(() => {
          isRefreshing.value = false
        }, delay)
      }
    }
  }

  function startPolling() {
    if (pollTimer) return
    pollTimer = setInterval(() => {
      if (status.running && (!isActive || isActive.value)) {
        fetchStatus()
      } else if (!status.running) {
        stopPolling()
      }
    }, 800)
  }

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  if (isActive) {
    watch(isActive, (active) => {
      if (active) {
        fetchStatus()
        if (status.running) {
          startPolling()
        }
      } else {
        stopPolling()
      }
    })
  }

  onMounted(async () => {
    await fetchStatus()
    if (status.running && (!isActive || isActive.value)) {
      startPolling()
    }
  })

  onUnmounted(() => {
    stopPolling()
  })

  // 启动抓包
  async function handleStart(filterConfig) {
    status.errorMessage = ''
    try {
      let nicName = ''
      if (chosenNicIP.value) {
        const nic = status.interfaces.find(i => i.ipv4 === chosenNicIP.value)
        if (nic) nicName = nic.name
      }

      const payload = {
        action: 'start',
        nicName: nicName,
        nicIP: chosenNicIP.value,
        filter: filterConfig || {},
      }

      let res = null
      if (window?.go?.main?.App?.RunTool) {
        res = await RunTool('socket-sniffer', JSON.stringify(payload))
      } else {
        res = await silentRun(payload)
      }

      if (res) {
        status.running = Boolean(res.running)
        status.errorMessage = res.errorMessage || ''
        if (res.running && (!isActive || isActive.value)) {
          startPolling()
        }
      }
    } catch (err) {
      status.errorMessage = String(err?.message || err)
    }
  }

  // 停止抓包
  async function handleStop() {
    try {
      const res = await silentRun({ action: 'stop' })
      if (res) {
        status.running = res.running
        stopPolling()
      }
    } catch (err) {
      console.error('停止抓包失败:', err)
    }
  }

  // 清空报文
  async function handleClear(callback) {
    try {
      const res = await silentRun({ action: 'clear' })
      if (res) {
        status.totalPackets = 0
        status.totalBytes = 0
        status.displayedCount = 0
        status.errorMessage = ''
        if (typeof callback === 'function') {
          callback()
        }
      }
    } catch (err) {
      console.error('清空失败:', err)
    }
  }

  // 注入测试仿真包
  async function handleInjectSample() {
    try {
      await silentRun({ action: 'inject-sample', sampleCount: 5 })
      await fetchStatus()
    } catch (err) {
      console.error('注入仿真包失败:', err)
    }
  }

  // 自动请求 Windows UAC 提权以管理员身份重启自身
  async function handleRelaunchAsAdmin() {
    try {
      await RelaunchAsAdmin()
    } catch (err) {
      status.errorMessage = '请求管理员权限重启失败: ' + String(err)
    }
  }

  return {
    status,
    chosenNicIP,
    isRefreshing,
    formatBytes,
    fetchStatus,
    startPolling,
    stopPolling,
    handleStart,
    handleStop,
    handleClear,
    handleInjectSample,
    handleRelaunchAsAdmin,
  }
}
