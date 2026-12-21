// useWsStatus.js: WebSocket 状态自适应轮询、实时心跳监测与数据流同步
import { ref, computed } from 'vue'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

// 与后端 maxLogs 保持一致，增量合并时裁剪历史日志
const MAX_LOGS = 500

export function useWsStatus({ silentRun, client, server, logs, autoScroll, scrollToBottom }) {
  let pollTimer = null
  let pollToken = 0
  let isFetching = false
  let isActiveRef = null
  let lastLogID = 0
  const visibilityGate = createVisibilityGate()

  const isBusy = computed(() => client.connected || server.running)

  function applyStatus(res, incremental = false) {
    if (!res) return

    // 1. 同步客户端状态
    if (res.client) {
      client.connected = res.client.connected
      client.targetUrl = res.client.targetUrl
      client.localAddr = res.client.localAddr
      client.handshakeLatencyMs = res.client.handshakeLatencyMs
      client.connectedAt = res.client.connectedAt
      client.rxBytes = res.client.rxBytes
      client.txBytes = res.client.txBytes
      client.rxCount = res.client.rxCount
      client.txCount = res.client.txCount
      client.lastError = res.client.lastError
    }

    // 2. 同步服务端状态
    if (res.server) {
      server.running = res.server.running
      server.listenAddr = res.server.listenAddr
      server.path = res.server.path
      server.clientCount = res.server.clientCount
      server.clients = res.server.clients || []
      server.rxBytes = res.server.rxBytes
      server.txBytes = res.server.txBytes
      server.rxCount = res.server.rxCount
      server.txCount = res.server.txCount
      server.lastError = res.server.lastError
    }

    // 3. 同步日志列表（增量响应仅合并新日志）
    if (res.logs) {
      const incoming = res.logs || []
      if (incremental) {
        const fresh = incoming.filter(l => l.id > lastLogID)
        if (fresh.length > 0) {
          const prevCount = logs.value.length
          const merged = logs.value.concat(fresh)
          logs.value = merged.length > MAX_LOGS ? merged.slice(merged.length - MAX_LOGS) : merged
          lastLogID = fresh[fresh.length - 1].id || lastLogID
          if (autoScroll.value && logs.value.length > prevCount) {
            scrollToBottom()
          }
        }
      } else {
        const lastOld = logs.value[logs.value.length - 1]
        const lastNew = incoming[incoming.length - 1]
        if (incoming.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
          const prevCount = logs.value.length
          logs.value = incoming
          if (autoScroll.value && incoming.length > prevCount) {
            scrollToBottom()
          }
        }
        lastLogID = incoming.length ? (incoming[incoming.length - 1].id || 0) : 0
      }
    }
  }

  async function fetchStatus() {
    if (isFetching) return null
    isFetching = true
    try {
      const sinceId = lastLogID
      const res = await silentRun({ action: 'status', sinceId })
      if (res) {
        applyStatus(res, sinceId > 0)
      }
      return res
    } finally {
      isFetching = false
    }
  }

  function scheduleNextPoll(expectedToken = pollToken) {
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }

    if (expectedToken !== pollToken || (isActiveRef && !isActiveRef.value)) {
      visibilityGate.dispose()
      return
    }

    if (isPageHidden()) {
      // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
      visibilityGate.pause(() => {
        if (expectedToken !== pollToken || (isActiveRef && !isActiveRef.value)) return
        void fetchStatus()
        scheduleNextPoll(expectedToken)
      })
      return
    }
    visibilityGate.dispose()

    // 当连接存活或服务端运行时，采用 350ms 高频感知；空闲时采用 1800ms 低频保活
    const interval = isBusy.value ? 350 : 1800

    pollTimer = setTimeout(async () => {
      pollTimer = null
      if (expectedToken !== pollToken || (isActiveRef && !isActiveRef.value)) return
      if (isPageHidden()) {
        scheduleNextPoll(expectedToken)
        return
      }
      await fetchStatus()
      scheduleNextPoll(expectedToken)
    }, interval)
  }

  function startPolling(activeCondition) {
    isActiveRef = activeCondition
    stopPolling()
    const token = pollToken
    scheduleNextPoll(token)
  }

  function stopPolling() {
    pollToken++
    visibilityGate.dispose()
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
  }

  return {
    isBusy,
    fetchStatus,
    startPolling,
    stopPolling,
    applyStatus,
  }
}

