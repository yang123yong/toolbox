// useTcpLogs.js: TCP 交互日志流管理，支持客户端与服务端独立分流、偏好持久化、剪贴板复制与导出
import { ref, reactive, computed, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { loadTcpDebuggerPrefs, saveTcpDebuggerPrefs } from '../utils/tcpDebuggerPrefs.js'
import { formatTcpLogsForExport, sanitizeTcpFilename } from '../utils/tcpHelpers.js'

export function useTcpLogs({ activeMode, run, copy, applyStatus, stringToHex, hexToString }) {
  const { showToast } = useToast()
  const prefs = loadTcpDebuggerPrefs()

  // 保存全量后端日志
  const allLogs = ref([])

  // 客户端专属偏好设置（显示方式、方向筛选、自动滚动各自独立）
  const clientConfig = reactive({
    displayFormat: prefs.clientLogConfig.displayFormat,
    directionFilter: prefs.clientLogConfig.directionFilter,
    autoScroll: prefs.clientLogConfig.autoScroll,
  })

  // 服务端专属偏好设置（显示方式、方向筛选、自动滚动各自独立）
  const serverConfig = reactive({
    displayFormat: prefs.serverLogConfig.displayFormat,
    directionFilter: prefs.serverLogConfig.directionFilter,
    autoScroll: prefs.serverLogConfig.autoScroll,
  })

  watch(
    () => [clientConfig.displayFormat, clientConfig.directionFilter, clientConfig.autoScroll],
    ([displayFormat, directionFilter, autoScroll]) => {
      saveTcpDebuggerPrefs({ clientLogConfig: { displayFormat, directionFilter, autoScroll } })
    }
  )

  watch(
    () => [serverConfig.displayFormat, serverConfig.directionFilter, serverConfig.autoScroll],
    ([displayFormat, directionFilter, autoScroll]) => {
      saveTcpDebuggerPrefs({ serverLogConfig: { displayFormat, directionFilter, autoScroll } })
    }
  )

  // 当前模式的配置引用（自动响应 activeMode 切换）
  const currentConfig = computed(() => {
    return (activeMode ? activeMode.value : 'client') === 'server' ? serverConfig : clientConfig
  })

  // 显示格式: 'both' | 'text' | 'hex' (客户端与服务端各自独立设置)
  const displayFormat = computed({
    get: () => currentConfig.value.displayFormat,
    set: (val) => {
      currentConfig.value.displayFormat = val
    },
  })

  // 方向筛选: 'all' | 'rx' | 'tx' | 'sys' (客户端与服务端各自独立设置)
  const directionFilter = computed({
    get: () => currentConfig.value.directionFilter,
    set: (val) => {
      currentConfig.value.directionFilter = val
    },
  })

  // 自动滚动 (客户端与服务端各自独立设置)
  const autoScroll = computed({
    get: () => currentConfig.value.autoScroll,
    set: (val) => {
      currentConfig.value.autoScroll = val
    },
  })

  // 客户端专属日志
  const clientLogs = computed(() => allLogs.value.filter(l => l.mode === 'client'))

  // 服务端专属日志
  const serverLogs = computed(() => allLogs.value.filter(l => l.mode === 'server'))

  // 当前激活模式下的全量日志（按客户端/服务端完全隔离）
  const activeModeLogs = computed(() => {
    return (activeMode ? activeMode.value : 'client') === 'server' ? serverLogs.value : clientLogs.value
  })

  // 经过当前模式专属方向筛选后的视图日志
  const filteredLogs = computed(() => {
    const list = activeModeLogs.value
    const currentFilter = directionFilter.value
    if (currentFilter === 'all') {
      return list
    }
    return list.filter(l => l.direction === currentFilter)
  })

  // 只清空当前活跃模式下的交互日志（客户端清客户端，服务端清服务端）
  async function clearLogs() {
    const mode = activeMode ? activeMode.value : 'client'
    const res = await run({ action: 'clear-logs', mode }, `已清空${mode === 'server' ? '服务端' : '客户端'}日志`)
    if (!res) return false
    applyStatus(res)
    allLogs.value = allLogs.value.filter(l => l.mode !== mode)
    return true
  }

  function exportLogs() {
    const list = filteredLogs.value
    if (!list || list.length === 0) return
    const mode = activeMode ? activeMode.value : 'client'
    const content = formatTcpLogsForExport(list, displayFormat.value, getLogText, getLogHex)
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = sanitizeTcpFilename(mode)
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已导出 ${list.length} 条${mode === 'server' ? '服务端' : '客户端'}日志`, 'success')
  }

  function getLogText(log) {
    if (!log) return ''
    if (log.text) return log.text
    if (log.hex) return hexToString(log.hex)
    return ''
  }

  function getLogHex(log) {
    if (!log) return ''
    if (log.hex) return log.hex
    if (log.text) return stringToHex(log.text)
    return ''
  }

  function copyLog(log) {
    const val = displayFormat.value === 'hex' ? (getLogHex(log) || getLogText(log)) : (getLogText(log) || getLogHex(log))
    copy(val, '数据报文已复制到剪贴板')
  }

  return {
    allLogs,
    logs: allLogs, // 兼容 statusManager 接收
    clientLogs,
    serverLogs,
    clientConfig,
    serverConfig,
    activeModeLogs,
    filteredLogs,
    displayFormat,
    directionFilter,
    autoScroll,
    clearLogs,
    exportLogs,
    getLogText,
    getLogHex,
    copyLog,
  }
}

