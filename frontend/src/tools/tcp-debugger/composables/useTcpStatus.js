// useTcpStatus.js: TCP 调试工具后端自适应高频轮询监控、状态双向即时同步与数据格式化工具方法
import { computed } from 'vue'
import { extractPortFromAddr } from '../utils/tcpHelpers.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

// 与后端 maxLogs 保持一致，增量合并时裁剪历史日志
const MAX_LOGS = 300

export function useTcpStatus({ tool, runner, silentRun, client, server, logs, autoScroll, scrollToBottom }) {
  let pollTimer = null
  let pollToken = 0
  let isFetching = false
  let isActiveRef = null
  let lastLogID = 0
  const quickSyncTimers = new Set()
  const visibilityGate = createVisibilityGate()

  const isBusy = computed(() => client.connected || server.running)

  function applyStatus(res, incremental = false) {
    if (!res) return
    if (res.client) {
      client.connected = res.client.connected
      client.targetAddr = res.client.targetAddr
      client.localAddr = res.client.localAddr
      client.rxBytes = res.client.rxBytes
      client.txBytes = res.client.txBytes
      if (res.client.connected) {
        const parsedPort = extractPortFromAddr(res.client.targetAddr)
        if (res.client.port && Number(res.client.port) > 0) {
          client.port = Number(res.client.port)
        } else if (parsedPort > 0) {
          client.port = parsedPort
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
        const parsedPort = extractPortFromAddr(res.server.localAddr)
        if (res.server.port && Number(res.server.port) > 0) {
          server.port = Number(res.server.port)
        } else if (parsedPort > 0) {
          server.port = parsedPort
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
      const incoming = res.logs || []
      if (incremental) {
        // 增量响应：只合并 ID 更新的新日志，并按上限裁剪，避免每次轮询重复传输/重建整份日志
        const fresh = incoming.filter(l => l.id > lastLogID)
        if (fresh.length > 0) {
          const prevCount = logs.value.length
          const merged = logs.value.concat(fresh)
          logs.value = merged.length > MAX_LOGS ? merged.slice(merged.length - MAX_LOGS) : merged
          lastLogID = fresh[fresh.length - 1].id || lastLogID
          if (autoScroll.value && logs.value.length > prevCount) {
            scrollToBottom?.()
          }
        }
      } else {
        const lastOld = logs.value[logs.value.length - 1]
        const lastNew = incoming[incoming.length - 1]
        if (incoming.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
          const prevCount = logs.value.length
          logs.value = incoming
          if (autoScroll.value && incoming.length > prevCount) {
            scrollToBottom?.()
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

    const isCurrentActive = isActiveRef ? isActiveRef.value : true
    if (!isCurrentActive || expectedToken !== pollToken) {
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

    // 活跃状态（连接建立中或服务开启中）采用 200ms 高频感知，闲置待机采用 600ms 温和心跳，避免遗漏对端操作
    const delay = isBusy.value ? 200 : 600

    pollTimer = setTimeout(async () => {
      pollTimer = null
      if (expectedToken !== pollToken || (isActiveRef && !isActiveRef.value)) return
      if (isPageHidden()) {
        scheduleNextPoll(expectedToken)
        return
      }
      await fetchStatus()
      scheduleNextPoll(expectedToken)
    }, delay)
  }

  function startPolling(isActive) {
    isActiveRef = isActive
    const token = ++pollToken
    scheduleNextPoll(token)
  }

  function stopPolling() {
    pollToken++
    visibilityGate.dispose()
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    for (const timer of quickSyncTimers) {
      clearTimeout(timer)
    }
    quickSyncTimers.clear()
  }

  // 关键操作完成后的即时补偿双向同步（0ms, 60ms, 180ms）
  function triggerQuickSync() {
    if (isActiveRef && !isActiveRef.value) return
    const token = pollToken
    fetchStatus()
    for (const delay of [60, 180]) {
      const t = setTimeout(() => {
        quickSyncTimers.delete(t)
        if (token !== pollToken || (isActiveRef && !isActiveRef.value) || isPageHidden()) return
        fetchStatus()
      }, delay)
      quickSyncTimers.add(t)
    }
    scheduleNextPoll(token)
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

