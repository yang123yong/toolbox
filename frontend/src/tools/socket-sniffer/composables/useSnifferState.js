// 抓包核心运行状态、网卡嗅探通信与事件轮询 Composable
import { reactive, ref, onMounted, onUnmounted, watch } from 'vue'
import { RelaunchAsAdmin } from '@wailsjs/go/main/App'
import { loadSocketSnifferPrefs, saveSocketSnifferPrefs } from '../utils/socketSnifferPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useSnifferState({ silentRun, isActive, onPacketsReceived, showToast }) {
  const initialPrefs = loadSocketSnifferPrefs()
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

  const chosenNicIP = ref(initialPrefs.chosenNicIP)
  const isRefreshing = ref(false)
  let pollTimer = null
  let pollToken = 0
  let unmounted = false
  let isStarting = false
  const visibilityGate = createVisibilityGate()

  function cleanupOnClose() {
    unmounted = true
    stopPolling()
    if ((status.running || isStarting) && typeof silentRun === 'function') {
      status.running = false
      silentRun({ action: 'stop' }).catch(() => {})
    }
  }

  watch(chosenNicIP, (ip) => {
    saveSocketSnifferPrefs({ chosenNicIP: ip || '' })
  })

  // 格式化内存/字节大小
  function formatBytes(bytes) {
    if (bytes <= 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
  }

  function applyStatusPayload(res) {
    status.running = Boolean(res.running)
    status.isAdmin = Boolean(res.isAdmin)
    status.selectedNic = res.selectedNic || ''
    status.selectedIP = res.selectedIP || ''
    status.startTime = res.startTime || ''
    status.totalPackets = res.totalPackets || 0
    status.totalBytes = res.totalBytes || 0
    status.displayedCount = res.displayedCount || 0
    status.interfaces = res.interfaces || []
    status.errorMessage = res.errorMessage || ''

    const hasChosenInList = chosenNicIP.value && status.interfaces.some(n => n.ipv4 === chosenNicIP.value)
    if (!hasChosenInList && res.selectedIP) {
      chosenNicIP.value = res.selectedIP
    } else if (!hasChosenInList && status.interfaces.length > 0) {
      const activeNic = status.interfaces.find(n => n.supportsRaw) || status.interfaces[0]
      if (activeNic) chosenNicIP.value = activeNic.ipv4
    }

    if (res.packets && typeof onPacketsReceived === 'function') {
      onPacketsReceived(res.packets)
    }
  }

  async function fetchStatus(manual = false) {
    const startTime = Date.now()
    if (manual) {
      isRefreshing.value = true
    }

    try {
      const res = await silentRun({ action: 'status' })
      if (!res || unmounted) return null
      applyStatusPayload(res)

      if (manual && typeof showToast === 'function') {
        const elapsed = Date.now() - startTime
        const delay = Math.max(0, 400 - elapsed)
        setTimeout(() => {
          if (!unmounted) {
            showToast(`状态已更新：${status.running ? '正在抓包' : '空闲'}，已截获 ${status.totalPackets} 个包`, 'success')
          }
        }, delay)
      }
      return res
    } catch (err) {
      if (!unmounted && manual && typeof showToast === 'function') {
        showToast('获取抓包状态失败: ' + String(err), 'error')
      }
      return null
    } finally {
      if (manual) {
        const elapsed = Date.now() - startTime
        const delay = Math.max(0, 400 - elapsed)
        setTimeout(() => {
          if (!unmounted) {
            isRefreshing.value = false
          }
        }, delay)
      }
    }
  }

  function startPolling() {
    if (pollTimer || unmounted) return
    const token = ++pollToken

    const scheduleNext = () => {
      if (unmounted || token !== pollToken) return
      if (isPageHidden()) {
        // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
        visibilityGate.pause(() => {
          if (unmounted || token !== pollToken) return
          if (status.running && (!isActive || isActive.value)) {
            void fetchStatus()
            scheduleNext()
          }
        })
        return
      }
      visibilityGate.dispose()
      pollTimer = setTimeout(async () => {
        pollTimer = null
        if (unmounted || token !== pollToken) return
        if (isPageHidden()) {
          scheduleNext()
          return
        }
        if (status.running && (!isActive || isActive.value)) {
          await fetchStatus()
        }
        if (status.running && !unmounted && token === pollToken && (!isActive || isActive.value)) {
          scheduleNext()
        } else {
          stopPolling()
        }
      }, 800)
    }

    scheduleNext()
  }

  function stopPolling() {
    visibilityGate.dispose()
    pollToken += 1
    if (pollTimer) {
      clearTimeout(pollTimer)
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
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
    await fetchStatus()
    if (status.running && (!isActive || isActive.value)) {
      startPolling()
    }
  })

  onUnmounted(() => {
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  // 启动抓包
  async function handleStart(filterConfig) {
    status.errorMessage = ''
    isStarting = true
    try {
      let nicName = ''
      if (chosenNicIP.value) {
        const nic = status.interfaces.find(i => i.ipv4 === chosenNicIP.value)
        if (nic) nicName = nic.name
      }

      const payload = {
        action: 'start',
        nicName,
        nicIP: chosenNicIP.value,
        hasFilter: true,
        filter: filterConfig || {},
      }

      const res = await silentRun(payload)
      if (unmounted) {
        if (res?.running && typeof silentRun === 'function') {
          silentRun({ action: 'stop' }).catch(() => {})
        }
        return
      }
      if (res) {
        applyStatusPayload(res)
        if (res.errorMessage && typeof showToast === 'function') {
          showToast(res.errorMessage, 'error')
        }
        if (res.running && (!isActive || isActive.value)) {
          startPolling()
        }
      }
    } catch (err) {
      status.errorMessage = String(err?.message || err)
    } finally {
      isStarting = false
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
