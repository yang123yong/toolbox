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

  function updateLogs(newLogs) {
    if (!newLogs) return
    const lastOld = logs.value[logs.value.length - 1]
    const lastNew = newLogs[newLogs.length - 1]
    if (newLogs.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
      const prevCount = logs.value.length
      logs.value = newLogs
      if (receiveConfig.autoScroll && newLogs.length > prevCount) {
        scrollToBottom()
      }
    }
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
    scrollToBottom,
    clearLogs,
    exportLogs,
    formatBytes,
  }
}
