// useSerialConnection.js: 串口连接参数配置、端口扫描、打开/关闭与硬件流控引脚管理。
import { onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { loadSerialDebuggerPrefs, saveSerialDebuggerPrefs } from '../utils/serialDebuggerPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export const baudRateOptions = [
  1200, 2400, 4800, 9600, 14400, 19200, 38400, 57600, 115200, 128000, 230400, 256000, 460800, 921600
]

export function useSerialConnection(runner, { getLogSinceId } = {}) {
  const { state: runnerState, run, silentRun } = runner
  const prefs = loadSerialDebuggerPrefs()

  const serialState = reactive({
    port: prefs.port,
    baudRate: prefs.baudRate,
    dataBits: prefs.dataBits,
    stopBits: prefs.stopBits,
    parity: prefs.parity,
    dtr: false,
    rts: false,
    connected: false,
    ports: [],
    rxBytes: 0,
    txBytes: 0,
  })

  const portError = ref('')
  const actionLoading = ref(false)
  const isRefreshingPorts = ref(false)
  const showMoreSettings = ref(false)

  let pollTimer = null
  let pollToken = 0
  let isPollingInFlight = false
  let refreshSpinTimer = null
  let isOpening = false
  let isUnmounted = false
  const visibilityGate = createVisibilityGate()

  function cleanupOnClose() {
    stopPolling()
    if (serialState.connected || isOpening) {
      serialState.connected = false
      isOpening = false
      silentRun({ action: 'close' }).catch(() => {})
    }
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
  })

  onUnmounted(() => {
    isUnmounted = true
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  watch(
    () => [serialState.port, serialState.baudRate, serialState.dataBits, serialState.stopBits, serialState.parity],
    ([port, baudRate, dataBits, stopBits, parity]) => {
      saveSerialDebuggerPrefs({ port, baudRate, dataBits, stopBits, parity })
    }
  )

  function applyStatus(res, onLogsUpdate, incremental = false) {
    if (!res) return
    serialState.connected = Boolean(res.connected)

    if (res.config) {
      if (!serialState.port && res.config.port) {
        serialState.port = res.config.port
      }
      if (res.connected) {
        serialState.port = res.config.port
        serialState.baudRate = res.config.baudRate
        serialState.dataBits = res.config.dataBits
        serialState.stopBits = res.config.stopBits
        serialState.parity = res.config.parity
        if (typeof res.dtr === 'boolean') serialState.dtr = res.dtr
        if (typeof res.rts === 'boolean') serialState.rts = res.rts
      }
    }

    const newPorts = Array.isArray(res.ports) ? res.ports : []
    if (JSON.stringify(newPorts) !== JSON.stringify(serialState.ports)) {
      serialState.ports = newPorts
    }
    if (!serialState.connected && newPorts.length > 0 && (!serialState.port || !newPorts.includes(serialState.port))) {
      serialState.port = newPorts[0]
    }

    serialState.rxBytes = res.rxBytes || 0
    serialState.txBytes = res.txBytes || 0

    if (res.logs && typeof onLogsUpdate === 'function') {
      onLogsUpdate(res.logs, incremental)
    }
  }

  async function fetchStatus(onLogsUpdate) {
    const sinceId = typeof getLogSinceId === 'function' ? (getLogSinceId() || 0) : 0
    const res = await silentRun({ action: 'status', sinceId })
    if (res) {
      applyStatus(res, onLogsUpdate, sinceId > 0)
    }
    return res
  }

  async function refreshPorts() {
    if (actionLoading.value) return
    portError.value = ''
    actionLoading.value = true
    isRefreshingPorts.value = true
    if (refreshSpinTimer) {
      clearTimeout(refreshSpinTimer)
      refreshSpinTimer = null
    }
    try {
      const res = await run({ action: 'get-ports' }, '串口列表已刷新')
      if (!res) {
        portError.value = runnerState.error || '刷新串口列表失败'
        return
      }
      if (Array.isArray(res.ports)) {
        serialState.ports = res.ports
        if (!serialState.connected && res.ports.length > 0 && (!serialState.port || !res.ports.includes(serialState.port))) {
          serialState.port = res.ports[0]
        }
      }
    } finally {
      refreshSpinTimer = setTimeout(() => {
        isRefreshingPorts.value = false
        refreshSpinTimer = null
      }, 400)
      actionLoading.value = false
    }
  }

  async function toggleConnection(onLogsUpdate, onDisconnected, isActiveCheck = () => true) {
    if (actionLoading.value) return
    portError.value = ''
    actionLoading.value = true
    try {
      if (serialState.connected) {
        if (typeof onDisconnected === 'function') onDisconnected()
        stopPolling()
        const res = await run({ action: 'close' }, '串口已关闭')
        if (!res) {
          portError.value = runnerState.error || '关闭串口失败'
          const latest = await fetchStatus(onLogsUpdate)
          if (latest?.connected) {
            startPolling(onLogsUpdate, isActiveCheck)
          }
          return
        }
        applyStatus(res, onLogsUpdate)
      } else {
        if (!serialState.port) {
          portError.value = '请选择要打开的 COM 端口'
          return
        }
        isOpening = true
        const res = await run({
          action: 'open',
          port: serialState.port,
          baudRate: Number(serialState.baudRate) || 115200,
          dataBits: Number(serialState.dataBits) || 8,
          stopBits: Number(serialState.stopBits) || 1,
          parity: serialState.parity || 'none',
          dtr: Boolean(serialState.dtr),
          rts: Boolean(serialState.rts),
        }, `串口 ${serialState.port} 打开成功`)
        isOpening = false
        if (isUnmounted) {
          if (res) {
            silentRun({ action: 'close' }).catch(() => {})
          }
          return
        }
        if (!res) {
          portError.value = runnerState.error || `打开串口 ${serialState.port} 失败`
          return
        }
        applyStatus(res, onLogsUpdate)
        if (res.connected) {
          startPolling(onLogsUpdate, isActiveCheck)
        }
      }
    } finally {
      isOpening = false
      actionLoading.value = false
    }
  }

  async function toggleDTR() {
    portError.value = ''
    if (!serialState.connected) return
    const nextVal = Boolean(serialState.dtr)
    const res = await silentRun({ action: 'set-dtr', dtr: nextVal })
    if (!res) {
      serialState.dtr = !nextVal
      portError.value = runnerState.error || '设置 DTR 引脚失败'
    }
  }

  async function toggleRTS() {
    portError.value = ''
    if (!serialState.connected) return
    const nextVal = Boolean(serialState.rts)
    const res = await silentRun({ action: 'set-rts', rts: nextVal })
    if (!res) {
      serialState.rts = !nextVal
      portError.value = runnerState.error || '设置 RTS 引脚失败'
    }
  }

  function startPolling(onLogsUpdate, isActiveCheck = () => true) {
    if (pollTimer) return
    const token = ++pollToken

    const scheduleNext = () => {
      if (token !== pollToken || !serialState.connected || !isActiveCheck()) {
        stopPolling()
        return
      }
      if (isPageHidden()) {
        // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
        visibilityGate.pause(() => {
          if (token !== pollToken || !serialState.connected || !isActiveCheck()) return
          void fetchStatus(onLogsUpdate)
          scheduleNext()
        })
        return
      }
      visibilityGate.dispose()
      pollTimer = setTimeout(async () => {
        pollTimer = null
        if (token !== pollToken || !serialState.connected || !isActiveCheck()) {
          stopPolling()
          return
        }
        if (isPageHidden()) {
          scheduleNext()
          return
        }
        if (!isPollingInFlight) {
          isPollingInFlight = true
          try {
            await fetchStatus(onLogsUpdate)
          } finally {
            isPollingInFlight = false
          }
        }
        if (token === pollToken && serialState.connected && isActiveCheck()) {
          scheduleNext()
        } else {
          stopPolling()
        }
      }, 1000)
    }

    scheduleNext()
  }

  function stopPolling() {
    pollToken++
    visibilityGate.dispose()
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    if (refreshSpinTimer) {
      clearTimeout(refreshSpinTimer)
      refreshSpinTimer = null
      isRefreshingPorts.value = false
    }
  }

  async function resetCounts(onLogsUpdate) {
    portError.value = ''
    const res = await silentRun({ action: 'reset-counts' })
    if (!res) {
      portError.value = runnerState.error || '复位计数失败'
      return
    }
    applyStatus(res, onLogsUpdate)
  }

  return {
    serialState,
    portError,
    actionLoading,
    isRefreshingPorts,
    showMoreSettings,
    baudRateOptions,
    applyStatus,
    fetchStatus,
    refreshPorts,
    toggleConnection,
    toggleDTR,
    toggleRTS,
    startPolling,
    stopPolling,
    resetCounts,
  }
}
