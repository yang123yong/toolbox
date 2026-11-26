// useWsLogs.js: WebSocket 消息日志过滤（客户端与服务端各自独立记忆）、搜索、详情弹窗与导出
import { computed, reactive, ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { loadWebSocketDebuggerPrefs, saveWebSocketDebuggerPrefs } from '../utils/websocketDebuggerPrefs.js'
import { formatWsLogsForExport } from '../utils/wsHelpers.js'

export function useWsLogs({ activeMode, run, runner, onAfterAction }) {
  const { showToast } = useToast()
  const prefs = loadWebSocketDebuggerPrefs()

  const logs = ref([])
  const activeDetailMsg = ref(null)

  // 客户端与服务端各自独立的日志过滤配置（方向、类型、搜索关键词、自动滚动）
  const clientConfig = reactive({ ...prefs.clientLogConfig })
  const serverConfig = reactive({ ...prefs.serverLogConfig })

  watch(
    () => [clientConfig.filterDir, clientConfig.filterType, clientConfig.searchQuery, clientConfig.autoScroll],
    ([filterDir, filterType, searchQuery, autoScroll]) => {
      saveWebSocketDebuggerPrefs({
        clientLogConfig: { filterDir, filterType, searchQuery, autoScroll },
      })
    }
  )

  watch(
    () => [serverConfig.filterDir, serverConfig.filterType, serverConfig.searchQuery, serverConfig.autoScroll],
    ([filterDir, filterType, searchQuery, autoScroll]) => {
      saveWebSocketDebuggerPrefs({
        serverLogConfig: { filterDir, filterType, searchQuery, autoScroll },
      })
    }
  )

  const currentConfig = computed(() => {
    return (activeMode ? activeMode.value : 'client') === 'server' ? serverConfig : clientConfig
  })

  const filterDir = computed({
    get: () => currentConfig.value.filterDir,
    set: (val) => {
      currentConfig.value.filterDir = val
    },
  })

  const filterType = computed({
    get: () => currentConfig.value.filterType,
    set: (val) => {
      currentConfig.value.filterType = val
    },
  })

  const searchQuery = computed({
    get: () => currentConfig.value.searchQuery,
    set: (val) => {
      currentConfig.value.searchQuery = val
    },
  })

  const autoScroll = computed({
    get: () => currentConfig.value.autoScroll,
    set: (val) => {
      currentConfig.value.autoScroll = val
    },
  })

  // 格式化数据大小
  function formatBytes(bytes) {
    if (!bytes || bytes <= 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  }

  // 根据当前主模式 (client/server) 和对应模式的独立过滤条件筛选
  function getFilteredLogs(currentMode) {
    const mode = currentMode || (activeMode ? activeMode.value : 'client')
    const cfg = mode === 'server' ? serverConfig : clientConfig
    const q = (cfg.searchQuery || '').trim().toLowerCase()
    const dir = cfg.filterDir
    const typ = cfg.filterType

    return logs.value.filter((item) => {
      // 1. 模式过滤
      if (item.mode !== mode) return false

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

