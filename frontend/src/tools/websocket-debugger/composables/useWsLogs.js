// useWsLogs.js: WebSocket 消息日志过滤、搜索、详情弹窗与导出
import { computed, ref } from 'vue'

export function useWsLogs({ run, onAfterAction }) {
  const logs = ref([])
  const filterDir = ref('all') // 'all' | 'rx' | 'tx' | 'sys'
  const filterType = ref('all') // 'all' | 'text' | 'binary' | 'ping'
  const searchQuery = ref('')
  const autoScroll = ref(true)
  const activeDetailMsg = ref(null)

  // 格式化数据大小
  function formatBytes(bytes) {
    if (!bytes || bytes <= 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  // 根据当前主模式 (client/server) 和各过滤条件筛选
  function getFilteredLogs(currentMode) {
    const q = searchQuery.value.trim().toLowerCase()
    const dir = filterDir.value
    const typ = filterType.value

    return logs.value.filter((item) => {
      // 1. 模式过滤
      if (item.mode !== currentMode) return false

      // 2. 方向过滤
      if (dir !== 'all' && item.direction !== dir) return false

      // 3. 类型过滤
      if (typ !== 'all') {
        if (typ === 'ping' && item.type !== 'ping' && item.type !== 'pong') return false
        if (typ !== 'ping' && item.type !== typ) return false
      }

      // 4. 关键字检索
      if (q) {
        const text = (item.data || '') + ' ' + (item.remoteAddr || '') + ' ' + (item.clientId || '')
        if (!text.toLowerCase().includes(q)) return false
      }

      return true
    })
  }

  // 清空日志
  async function clearLogs(mode) {
    try {
      const res = await run({ action: 'clear_logs', mode })
      if (onAfterAction) onAfterAction(res)
    } catch (e) {
      console.error(e)
    }
  }

  // 导出日志
  function exportLogs(currentMode) {
    const list = getFilteredLogs(currentMode)
    if (list.length === 0) return

    const lines = list.map((item) => {
      const dirTag = item.direction.toUpperCase()
      const typeTag = item.type.toUpperCase()
      const sender = item.clientId ? `[${item.clientId}] ` : ''
      return `[${item.time}] [${dirTag}] [${typeTag}] ${sender}${item.data}`
    })

    const content = lines.join('\n')
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `websocket-${currentMode}-logs-${Date.now()}.txt`
    a.click()
    URL.revokeObjectURL(url)
  }

  return {
    logs,
    filterDir,
    filterType,
    searchQuery,
    autoScroll,
    activeDetailMsg,
    formatBytes,
    getFilteredLogs,
    clearLogs,
    exportLogs,
  }
}

