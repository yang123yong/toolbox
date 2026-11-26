// useWsLogs.js: WebSocket 消息日志过滤、搜索、详情弹窗、偏好持久化与导出
import { ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { loadWebSocketDebuggerPrefs, saveWebSocketDebuggerPrefs } from '../utils/websocketDebuggerPrefs.js'
import { formatWsLogsForExport } from '../utils/wsHelpers.js'

export function useWsLogs({ run, runner, onAfterAction }) {
  const { showToast } = useToast()
  const prefs = loadWebSocketDebuggerPrefs().logsConfig

  const logs = ref([])
  const filterDir = ref(prefs.filterDir) // 'all' | 'rx' | 'tx' | 'sys'
  const filterType = ref(prefs.filterType) // 'all' | 'text' | 'binary' | 'ping'
  const searchQuery = ref(prefs.searchQuery)
  const autoScroll = ref(prefs.autoScroll)
  const activeDetailMsg = ref(null)

  watch([filterDir, filterType, searchQuery, autoScroll], ([dir, typ, q, scroll]) => {
    saveWebSocketDebuggerPrefs({
      logsConfig: {
        filterDir: dir,
        filterType: typ,
        searchQuery: q,
        autoScroll: scroll,
      },
    })
  })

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
    const res = await run({ action: 'clear_logs', mode }, `已清空${mode === 'server' ? '服务端' : '客户端'}日志`)
    if (!res) {
      showToast(runner?.error || '清空日志失败', 'error')
      return false
    }
    if (onAfterAction) onAfterAction(res)
    return true
  }

  // 导出日志
  function exportLogs(currentMode) {
    const list = getFilteredLogs(currentMode)
    if (list.length === 0) return

    const content = formatWsLogsForExport(list)
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `websocket-${currentMode}-logs-${Date.now()}.txt`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已导出 ${list.length} 条 WebSocket 日志`, 'success')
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

