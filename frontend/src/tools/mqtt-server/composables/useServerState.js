// useServerState.js: MQTT 服务端生命周期、参数配置与后台轮询
import { onMounted, onUnmounted, reactive, watch } from 'vue'
import { validateMqttServerConfig } from '../utils/mqttServerHelpers.js'
import { loadMqttServerPrefs, saveMqttServerPrefs } from '../utils/mqttServerPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useServerState({ runner, run, silentRun, isActive, showToast, onNewLogs }) {
  const initialPrefs = loadMqttServerPrefs()

  const state = reactive({
    running: false,
    uptime: 0,
    clientsCount: 0,
    totalRx: 0,
    totalTx: 0,
    config: {
      ...initialPrefs.serverConfig,
      // 认证密码仅保留于当前会话内存，不持久化明文
      authPass: 'public',
    },
    clients: [],
    logs: [],
    retainedMessages: [],
    loading: false,
    autoScroll: true,
  })

  let pollTimer = null
  let pollToken = 0
  let isFetching = false
  let isUnmounted = false
  // 与后端 maxLogs 保持一致；记录最新日志 ID 用于增量轮询
  const MAX_LOGS = 800
  let lastLogID = 0
  const visibilityGate = createVisibilityGate()

  function scheduleNextPoll(delay = 1000) {
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    if (isUnmounted || !state.running || !isActive.value) {
      visibilityGate.dispose()
      return
    }
    const currentToken = pollToken
    if (isPageHidden()) {
      // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
      visibilityGate.pause(() => {
        if (currentToken !== pollToken || isUnmounted || !state.running || !isActive.value) return
        void fetchStatus()
        scheduleNextPoll(1000)
      })
      return
    }
    visibilityGate.dispose()
    pollTimer = setTimeout(async () => {
      pollTimer = null
      if (currentToken !== pollToken || isUnmounted || !state.running || !isActive.value) return
      if (isPageHidden()) {
        scheduleNextPoll(1000)
        return
      }
      await fetchStatus()
      if (currentToken === pollToken && !isUnmounted && state.running && isActive.value) {
        scheduleNextPoll(1000)
      }
    }, delay)
  }

  function startPolling() {
    if (pollTimer || isUnmounted || !state.running || !isActive.value) return
    scheduleNextPoll(1000)
  }

  function stopPolling() {
    visibilityGate.dispose()
    if (pollTimer) {
      clearTimeout(pollTimer)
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

  function applyStatus(res, { syncConfig = false, incremental = false } = {}) {
    if (!res) return
    state.running = Boolean(res.running)
    state.uptime = res.uptime || 0
    state.clientsCount = res.clientsCount || 0
    state.totalRx = res.totalRx || 0
    state.totalTx = res.totalTx || 0

    if (syncConfig && res.config && state.running) {
      // 运行中同步当前生效监听参数（不包含被服务端脱敏/省略的密码）
      state.config.host = res.config.host || state.config.host
      state.config.port = Number(res.config.port) || state.config.port
      state.config.enableWs = Boolean(res.config.enableWs)
      state.config.wsPort = Number(res.config.wsPort) || state.config.wsPort
      state.config.allowAnonymous = Boolean(res.config.allowAnonymous)
      if (typeof res.config.authUser === 'string' && res.config.authUser) {
        state.config.authUser = res.config.authUser
      }
    }

    if (Array.isArray(res.clients)) {
      state.clients = res.clients
    }
    if (Array.isArray(res.retainedMessages)) {
      state.retainedMessages = res.retainedMessages
    }
    if (Array.isArray(res.logs)) {
      const newLogs = res.logs
      if (incremental) {
        // 增量响应：仅合并 ID 更新的新日志，并按上限裁剪
        const fresh = newLogs.filter((l) => l.id > lastLogID)
        if (fresh.length > 0) {
          const merged = state.logs.concat(fresh)
          state.logs = merged.length > MAX_LOGS ? merged.slice(merged.length - MAX_LOGS) : merged
          lastLogID = fresh[fresh.length - 1].id || lastLogID
          if (onNewLogs) {
            onNewLogs()
          }
        }
      } else {
        const lastOldId = state.logs.length > 0 ? state.logs[state.logs.length - 1].id : null
        const lastNewId = newLogs.length > 0 ? newLogs[newLogs.length - 1].id : null

        if (newLogs.length !== state.logs.length || lastNewId !== lastOldId) {
          const isAppended = newLogs.length > state.logs.length || lastNewId !== lastOldId
          state.logs = newLogs
          if (isAppended && onNewLogs) {
            onNewLogs()
          }
        }
        lastLogID = lastNewId || 0
      }
    }
  }

  async function fetchStatus() {
    if (isFetching || isUnmounted) return
    isFetching = true
    try {
      const sinceId = lastLogID
      const res = await silentRun({ action: 'status', sinceId })
      if (res && !isUnmounted) {
        applyStatus(res, { syncConfig: true, incremental: sinceId > 0 })
        if (state.running && isActive.value) {
          startPolling()
        } else {
          pollToken++
          stopPolling()
        }
      }
    } finally {
      isFetching = false
    }
  }

  async function startServer() {
    const check = validateMqttServerConfig(state.config)
    if (!check.ok) {
      showToast(check.error, 'warning')
      return
    }

    state.loading = true
    try {
      const res = await run(
        {
          action: 'start',
          config: {
            host: check.host,
            port: check.port,
            enableWs: Boolean(state.config.enableWs),
            wsPort: Number(state.config.wsPort) || 8083,
            allowAnonymous: Boolean(state.config.allowAnonymous),
            authUser: state.config.authUser,
            authPass: state.config.authPass,
          },
        },
        '启动 MQTT Broker'
      )
      if (isUnmounted) {
        if (res) {
          silentRun({ action: 'stop' }).catch(() => {})
        }
        return
      }
      if (res) {
        applyStatus(res, { syncConfig: true })
        showToast('MQTT Broker 服务已成功启动！', 'success')
        if (state.running && isActive.value) {
          pollToken++
          startPolling()
        }
      } else {
        showToast(runner?.error || '启动 MQTT 服务端失败', 'error')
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
      pollToken++
      stopPolling()
      const res = await run({ action: 'stop' }, '停止 MQTT 服务端')
      if (res) {
        applyStatus(res)
        showToast('MQTT 服务端已停止', 'info')
      } else {
        showToast(runner?.error || '停止 MQTT 服务端失败', 'error')
      }
    } catch (err) {
      showToast(err?.message || '停止 MQTT 服务端失败', 'error')
    } finally {
      state.loading = false
    }
  }

  async function clearLogs() {
    try {
      const res = await run({ action: 'clear-logs' }, '清空抓包日志')
      if (res) {
        state.logs = []
        showToast('日志已清空', 'info')
      } else {
        showToast(runner?.error || '清空日志失败', 'error')
      }
    } catch (err) {
      showToast(err?.message || '清空日志失败', 'error')
    }
  }

  async function clearRetained(topic) {
    if (!topic) return
    try {
      const res = await run({ action: 'clear-retained', topic }, `清除保留消息 ${topic}`)
      if (res) {
        applyStatus(res)
        showToast(`已成功清除主题 [${topic}] 的保留消息`, 'success')
      } else {
        showToast(runner?.error || '清除保留消息失败', 'error')
      }
    } catch (err) {
      showToast(err?.message || '清除保留消息失败', 'error')
    }
  }

  watch(
    () => [
      state.config.host,
      state.config.port,
      state.config.enableWs,
      state.config.wsPort,
      state.config.allowAnonymous,
      state.config.authUser,
    ],
    ([host, port, enableWs, wsPort, allowAnonymous, authUser]) => {
      saveMqttServerPrefs({
        serverConfig: {
          host,
          port,
          enableWs,
          wsPort,
          allowAnonymous,
          authUser,
        },
      })
    }
  )

  watch(isActive, (active) => {
    if (active && state.running) {
      pollToken++
      fetchStatus()
      startPolling()
    } else {
      pollToken++
      stopPolling()
    }
  })

  function cleanupOnClose() {
    pollToken++
    stopPolling()
    if (state.running || state.loading) {
      state.running = false
      silentRun({ action: 'stop' }).catch(() => {})
    }
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
    fetchStatus()
  })

  onUnmounted(() => {
    isUnmounted = true
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  return {
    state,
    applyStatus,
    fetchStatus,
    startServer,
    stopServer,
    clearLogs,
    clearRetained,
    formatUptime,
  }
}
