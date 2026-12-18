// useSerialLogs.js: 串口接收数据包流管理、HEX显示切换、时间戳分包、导出与清空日志。
import { nextTick, reactive, ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { formatLogsForExport, sanitizePortFilename } from '../utils/serialHelpers.js'
import { loadSerialDebuggerPrefs, saveSerialDebuggerPrefs } from '../utils/serialDebuggerPrefs.js'

export function useSerialLogs(runner) {
  const { run } = runner
  const { showToast } = useToast()
  const prefs = loadSerialDebuggerPrefs()

  const logs = ref([])
  const logsContainerEl = ref(null)
  // 与后端 maxSerialLogs 保持一致；记录最新日志 ID 用于增量轮询
  const MAX_LOGS = 500
  let lastLogID = 0

  const receiveConfig = reactive({
    hexDisplay: prefs.hexDisplay,
    showTimestamp: prefs.showTimestamp,
    autoScroll: prefs.autoScroll,
  })

  watch(
    () => [receiveConfig.hexDisplay, receiveConfig.showTimestamp, receiveConfig.autoScroll],
    ([hexDisplay, showTimestamp, autoScroll]) => {
      saveSerialDebuggerPrefs({ hexDisplay, showTimestamp, autoScroll })
    }
  )

  function updateLogs(newLogs, incremental = false) {
    if (!newLogs) return
    if (incremental) {
      // 增量响应：仅合并 ID 更新的新日志，并按上限裁剪
      const fresh = newLogs.filter((l) => l.id > lastLogID)
      if (fresh.length === 0) return
      const prevCount = logs.value.length
      const merged = logs.value.concat(fresh)
      logs.value = merged.length > MAX_LOGS ? merged.slice(merged.length - MAX_LOGS) : merged
      lastLogID = fresh[fresh.length - 1].id || lastLogID
      if (receiveConfig.autoScroll && logs.value.length > prevCount) {
        scrollToBottom()
      }
      return
    }
    const lastOld = logs.value[logs.value.length - 1]
    const lastNew = newLogs[newLogs.length - 1]
    if (newLogs.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
      const prevCount = logs.value.length
      logs.value = newLogs
      if (receiveConfig.autoScroll && newLogs.length > prevCount) {
        scrollToBottom()
      }
    }
    lastLogID = newLogs.length ? (newLogs[newLogs.length - 1].id || 0) : 0
  }

  function getLastLogId() {
    return lastLogID
  }

  function scrollToBottom() {
    nextTick(() => {
      if (logsContainerEl.value) {
        logsContainerEl.value.scrollTop = logsContainerEl.value.scrollHeight
      }
    })
  }

  async function clearLogs(onStatusApplied) {
    const res = await run({ action: 'clear-logs' }, '接收区日志已清空')
    if (!res) return false
    logs.value = []
    if (typeof onStatusApplied === 'function') {
      onStatusApplied(res)
    }
    return true
  }

  function exportLogs(portName) {
    if (logs.value.length === 0) return
    const content = formatLogsForExport(logs.value, receiveConfig.hexDisplay)
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `serial_logs_${sanitizePortFilename(portName)}_${Date.now()}.txt`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已导出 ${logs.value.length} 条串口日志`, 'success')
  }

  function formatBytes(bytes) {
    if (!bytes) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
  }

  return {
    logs,
    logsContainerEl,
    receiveConfig,
    updateLogs,
    getLastLogId,
    scrollToBottom,
    clearLogs,
    exportLogs,
    formatBytes,
  }
}
