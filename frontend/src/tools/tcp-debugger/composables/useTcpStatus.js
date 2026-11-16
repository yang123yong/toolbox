// useTcpStatus.js: TCP 调试工具后端自适应高频轮询监控、状态双向即时同步与数据格式化工具方法
import { ref, computed } from 'vue'

export function useTcpStatus({ tool, runner, silentRun, client, server, logs, autoScroll, scrollToBottom }) {
  let pollTimer = null
  let isFetching = false
  let isActiveRef = null

  const isBusy = computed(() => client.connected || server.running)

  function applyStatus(res) {
    if (!res) return
    if (res.client) {
      client.connected = res.client.connected
      client.targetAddr = res.client.targetAddr
      client.localAddr = res.client.localAddr
      client.rxBytes = res.client.rxBytes
      client.txBytes = res.client.txBytes
      if (res.client.connected) {
        if (res.client.port && Number(res.client.port) > 0) {
          client.port = Number(res.client.port)
        } else if (res.client.targetAddr) {
          const lastColon = res.client.targetAddr.lastIndexOf(':')
          if (lastColon !== -1) {
            const parsed = parseInt(res.client.targetAddr.slice(lastColon + 1), 10)
            if (!isNaN(parsed) && parsed > 0) {
              client.port = parsed
            }
          }
        }
        if (res.client.host) {
          client.host = res.client.host
        }
      }
    }
    if (res.server) {
      server.running = res.server.running
      server.localAddr = res.server.localAddr
      if (res.server.running) {
        if (res.server.port && Number(res.server.port) > 0) {
          server.port = Number(res.server.port)
        } else if (res.server.localAddr) {
          const lastColon = res.server.localAddr.lastIndexOf(':')
          if (lastColon !== -1) {
            const parsed = parseInt(res.server.localAddr.slice(lastColon + 1), 10)
            if (!isNaN(parsed) && parsed > 0) {
              server.port = parsed
            }
          }
        }
        if (res.server.host) {
          server.host = res.server.host
        }
      }
      const newClients = res.server.clients || []
      if (newClients.length !== server.clients.length || JSON.stringify(newClients) !== JSON.stringify(server.clients)) {
        server.clients = newClients
      }
      server.rxBytes = res.server.rxBytes
      server.txBytes = res.server.txBytes
    }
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

  function scheduleNextPoll() {
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }

    const isCurrentActive = isActiveRef ? isActiveRef.value : true
    if (!isCurrentActive) return

    // 活跃状态（连接建立中或服务开启中）采用 200ms 高频感知，闲置待机采用 600ms 温和心跳，避免遗漏对端操作
    const delay = isBusy.value ? 200 : 600

    pollTimer = setTimeout(async () => {
      await fetchStatus()
      scheduleNextPoll()
    }, delay)
  }

  function startPolling(isActive) {
    isActiveRef = isActive
    scheduleNextPoll()
  }

  function stopPolling() {
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
  }

  // 关键操作完成后的即时补偿双向同步（0ms, 60ms, 180ms）
  function triggerQuickSync() {
    fetchStatus()
    setTimeout(() => fetchStatus(), 60)
    setTimeout(() => fetchStatus(), 180)
    scheduleNextPoll()
  }

  function formatBytes(bytes) {
    if (!bytes) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
  }

  function stringToHex(str) {
    if (!str) return ''
    try {
      const encoder = new TextEncoder()
      const bytes = encoder.encode(str)
      return Array.from(bytes).map(b => b.toString(16).padStart(2, '0').toUpperCase()).join(' ')
    } catch (e) {
      return ''
    }
  }

  function hexToString(hexStr) {
    if (!hexStr) return ''
    try {
      const clean = hexStr.replace(/\s+/g, '')
      const matches = clean.match(/.{1,2}/g)
      if (!matches) return ''
      const bytes = new Uint8Array(matches.map(byte => parseInt(byte, 16)))
      return new TextDecoder().decode(bytes)
    } catch (e) {
      return hexStr
    }
  }

  return {
    isBusy,
    applyStatus,
    fetchStatus,
    startPolling,
    stopPolling,
    triggerQuickSync,
    formatBytes,
    stringToHex,
    hexToString,
  }
}

