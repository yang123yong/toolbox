// useServerState.js: MQTT 服务端生命周期、参数配置与后台轮询
import { onMounted, onUnmounted, reactive, watch } from 'vue'

export function useServerState({ run, silentRun, isActive, showToast, onNewLogs }) {
  const state = reactive({
    running: false,
    uptime: 0,
    clientsCount: 0,
    totalRx: 0,
    totalTx: 0,
    config: {
      host: '0.0.0.0',
      port: 1883,
      enableWs: true,
      wsPort: 8083,
      allowAnonymous: true,
      authUser: 'admin',
      authPass: 'public',
    },
    clients: [],
    logs: [],
    retainedMessages: [],
    loading: false,
    autoScroll: true,
  })

  let pollTimer = null

  function startPolling() {
    if (pollTimer) return
    pollTimer = setInterval(() => {
      if (state.running && isActive.value) {
        fetchStatus()
      } else if (!state.running) {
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

  // 格式化运行时间 (秒 -> X时X分X秒)
  function formatUptime(seconds) {
    if (!seconds || seconds <= 0) return '0s'
    const h = Math.floor(seconds / 3600)
    const m = Math.floor((seconds % 3600) / 60)
    const s = seconds % 60
    if (h > 0) return `${h}h ${m}m ${s}s`
    if (m > 0) return `${m}m ${s}s`
    return `${s}s`
  }

  async function fetchStatus() {
    const res = await silentRun({ action: 'status' })
    if (res) {
      state.running = res.running
      state.uptime = res.uptime || 0
      state.clientsCount = res.clientsCount || 0
      state.totalRx = res.totalRx || 0
      state.totalTx = res.totalTx || 0

      if (res.config) {
        // 仅在未运行时从服务端恢复已保存配置，防止覆盖用户正在输入的草稿
        if (!state.running && !state.config.port) {
          Object.assign(state.config, res.config)
        }
      }

      state.clients = res.clients || []
      state.retainedMessages = res.retainedMessages || []

      const newLogs = res.logs || []
      const lastOldId = state.logs.length > 0 ? state.logs[state.logs.length - 1].id : null
      const lastNewId = newLogs.length > 0 ? newLogs[newLogs.length - 1].id : null

      if (newLogs.length !== state.logs.length || lastNewId !== lastOldId) {
        const isAppended = newLogs.length > state.logs.length || lastNewId !== lastOldId
        state.logs = newLogs
        if (isAppended && onNewLogs) {
          onNewLogs()
        }
      }

      if (state.running && isActive.value) {
        startPolling()
      } else if (!state.running) {
        stopPolling()
      }
    }
  }

  async function startServer() {
    state.loading = true
    try {
      const res = await run(
        {
          action: 'start',
          config: {
            host: state.config.host || '0.0.0.0',
            port: Number(state.config.port) || 1883,
            enableWs: Boolean(state.config.enableWs),
            wsPort: Number(state.config.wsPort) || 8083,
            allowAnonymous: Boolean(state.config.allowAnonymous),
            authUser: state.config.authUser,
            authPass: state.config.authPass,
          },
        },
        '启动 MQTT Broker'
      )
      if (res) {
        state.running = res.running
        state.uptime = res.uptime || 0
        state.clients = res.clients || []
        state.logs = res.logs || []
        state.retainedMessages = res.retainedMessages || []
        showToast('MQTT Broker 服务已成功启动！', 'success')
        if (state.running && isActive.value) {
          startPolling()
        }
      }
    } catch (err) {
      showToast(err?.message || '启动 MQTT 服务端失败', 'error')
    } finally {
      state.loading = false
    }
  }

  async function stopServer() {
    state.loading = true
    try {
      const res = await run({ action: 'stop' }, '停止 MQTT 服务端')
      if (res) {
        state.running = res.running
        state.clients = res.clients || []
        state.logs = res.logs || []
        state.retainedMessages = res.retainedMessages || []
        stopPolling()
        showToast('MQTT 服务端已停止', 'info')
      }
    } catch (err) {
      showToast(err?.message || '停止 MQTT 服务端失败', 'error')
    } finally {
      state.loading = false
    }
  }

  async function clearLogs() {
    const res = await run({ action: 'clear-logs' })
    if (res) {
      state.logs = []
      showToast('日志已清空', 'info')
    }
  }

  async function clearRetained(topic) {
    if (!topic) return
    try {
      const res = await run({ action: 'clear-retained', topic }, `清除保留消息 ${topic}`)
      if (res) {
        state.retainedMessages = res.retainedMessages || []
        showToast(`已成功清除主题 [${topic}] 的保留消息`, 'success')
      }
    } catch (err) {
      showToast(err?.message || '清除保留消息失败', 'error')
    }
  }

  watch(isActive, (active) => {
    if (active && state.running) {
      fetchStatus()
      startPolling()
    } else {
      stopPolling()
    }
  })

  onMounted(() => {
    fetchStatus()
  })

  onUnmounted(() => {
    stopPolling()
  })

  return {
    state,
    fetchStatus,
    startServer,
    stopServer,
    clearLogs,
    clearRetained,
    formatUptime,
  }
}
