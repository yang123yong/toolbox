// useSerialConnection.js: 串口连接参数配置、端口扫描、打开/关闭与硬件流控引脚管理。
import { reactive, ref } from 'vue'

export const baudRateOptions = [
  1200, 2400, 4800, 9600, 14400, 19200, 38400, 57600, 115200, 128000, 230400, 256000, 460800, 921600
]

export function useSerialConnection(runner) {
  const { run, silentRun } = runner

  const serialState = reactive({
    port: '',
    baudRate: 115200,
    dataBits: 8,
    stopBits: 1,
    parity: 'none',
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

  function applyStatus(res, onLogsUpdate) {
    if (!res) return
    serialState.connected = res.connected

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

    const newPorts = res.ports || []
    if (JSON.stringify(newPorts) !== JSON.stringify(serialState.ports)) {
      serialState.ports = newPorts
      if (!serialState.port && newPorts.length > 0) {
        serialState.port = newPorts[0]
      }
    }

    serialState.rxBytes = res.rxBytes || 0
    serialState.txBytes = res.txBytes || 0

    if (res.logs && typeof onLogsUpdate === 'function') {
      onLogsUpdate(res.logs)
    }
  }

  async function fetchStatus(onLogsUpdate) {
    const res = await silentRun({ action: 'status' })
    if (res) {
      applyStatus(res, onLogsUpdate)
    }
    return res
  }

  async function refreshPorts() {
    portError.value = ''
    actionLoading.value = true
    isRefreshingPorts.value = true
    try {
      const res = await run({ action: 'get-ports' }, '串口列表已刷新')
      if (res && Array.isArray(res.ports)) {
        serialState.ports = res.ports
        if (!serialState.port && res.ports.length > 0) {
          serialState.port = res.ports[0]
        }
      }
    } catch (err) {
      portError.value = String(err?.message || err)
    } finally {
      setTimeout(() => {
        isRefreshingPorts.value = false
      }, 400)
      actionLoading.value = false
    }
  }

  async function toggleConnection(onLogsUpdate, onDisconnected) {
    portError.value = ''
    actionLoading.value = true
    try {
      if (serialState.connected) {
        if (typeof onDisconnected === 'function') onDisconnected()
        stopPolling()
        const res = await run({ action: 'close' }, '串口已关闭')
        if (res) applyStatus(res, onLogsUpdate)
      } else {
        if (!serialState.port) {
          portError.value = '请选择要打开的 COM 端口'
          return
        }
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
        if (res) {
          applyStatus(res, onLogsUpdate)
          if (res.connected) {
            startPolling(onLogsUpdate)
          }
        }
      }
    } catch (err) {
      portError.value = String(err?.message || err)
    } finally {
      actionLoading.value = false
    }
  }

  async function toggleDTR() {
    if (serialState.connected) {
      await silentRun({ action: 'set-dtr', dtr: serialState.dtr })
    }
  }

  async function toggleRTS() {
    if (serialState.connected) {
      await silentRun({ action: 'set-rts', rts: serialState.rts })
    }
  }

  function startPolling(onLogsUpdate, isActiveCheck = () => true) {
    if (pollTimer) return
    pollTimer = setInterval(() => {
      if (serialState.connected && isActiveCheck()) {
        fetchStatus(onLogsUpdate)
      } else if (!serialState.connected) {
        stopPolling()
      }
    }, 1000)
  }

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  async function resetCounts(onLogsUpdate) {
    const res = await silentRun({ action: 'reset-counts' })
    if (res) {
      applyStatus(res, onLogsUpdate)
    }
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
