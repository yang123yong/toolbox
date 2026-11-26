// useWsStatus.js: WebSocket 状态自适应轮询、实时心跳监测与数据流同步
import { ref, computed } from 'vue'

export function useWsStatus({ silentRun, client, server, logs, autoScroll, scrollToBottom }) {
  let pollTimer = null
  let pollToken = 0
  let isFetching = false
  let isActiveRef = null

  const isBusy = computed(() => client.connected || server.running)

  function applyStatus(res) {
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

    // 3. 同步日志列表
    if (res.logs) {
      const newLogs = res.logs || []
      const lastOld = logs.value[logs.value.length - 1]
      const lastNew = newLogs[newLogs.length - 1]
      if (newLogs.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
        const prevCount = logs.value.length
        logs.value = newLogs
        if (autoScroll.value && newLogs.length > prevCount) {
          scrollToBottom()
        }
      }
    }
  }

  async function fetchStatus() {
    if (isFetching) return null
    isFetching = true
    try {
      const res = await silentRun({ action: 'status' })
      if (res) {
        applyStatus(res)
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
      return
    }

    // 当连接存活或服务端运行时，采用 350ms 高频感知；空闲时采用 1800ms 低频保活
    const interval = isBusy.value ? 350 : 1800

    pollTimer = setTimeout(async () => {
      pollTimer = null
      if (expectedToken !== pollToken || (isActiveRef && !isActiveRef.value)) return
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

