// useStorageDiagnostics.js: 设置弹窗 - 后端运行日志、前端错误记录与诊断报告导出
import { computed, ref } from 'vue'
import { getDiagnostics, clearDiagnostics } from './toolFeedback.js'
import { collectDiagnosticsReport, downloadDiagnosticsReport } from '../utils/diagnostics.js'

export function useStorageDiagnostics({ showToast }) {
  const diagInfo = ref({
    logPath: '',
    logDir: '',
    logExists: false,
    logSizeText: '',
    logUpdatedAt: '',
    rotatedCount: 0,
    rotatedSize: '',
  })
  const frontendErrors = ref([])
  const recentLogs = ref('')
  const diagLoading = ref(false)
  const logsLoading = ref(false)
  const exportingDiagnostics = ref(false)
  const showLogs = ref(false)

  const rotatedSummary = computed(() => {
    if (!diagInfo.value.rotatedCount) return '无'
    return `${diagInfo.value.rotatedCount} 份 · ${diagInfo.value.rotatedSize || '0 B'}`
  })

  function refreshFrontendErrors() {
    frontendErrors.value = getDiagnostics()
  }

  function formatErrorTime(time) {
    if (!time) return ''
    const date = new Date(time)
    return Number.isNaN(date.getTime()) ? String(time) : date.toLocaleString()
  }

  async function loadDiagnosticsInfo() {
    diagLoading.value = true
    try {
      const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
      if (appApi?.GetDiagnosticsInfo) {
        const data = await appApi.GetDiagnosticsInfo()
        if (data) diagInfo.value = { ...diagInfo.value, ...data }
      }
      refreshFrontendErrors()
      if (showLogs.value) await loadRecentLogs()
    } catch (err) {
      showToast(`获取诊断信息失败: ${err?.message || err}`, 'error')
    } finally {
      diagLoading.value = false
    }
  }

  async function loadRecentLogs() {
    const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
    if (!appApi?.ReadRecentLogs) {
      recentLogs.value = ''
      return
    }
    logsLoading.value = true
    try {
      recentLogs.value = (await appApi.ReadRecentLogs(120)) || ''
    } catch (err) {
      showToast(`读取运行日志失败: ${err?.message || err}`, 'error')
    } finally {
      logsLoading.value = false
    }
  }

  async function toggleLogs() {
    showLogs.value = !showLogs.value
    if (showLogs.value) await loadRecentLogs()
  }

  async function handleOpenLogDir() {
    try {
      const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
      if (appApi?.OpenLogDir) {
        await appApi.OpenLogDir()
      } else {
        showToast('当前环境不支持打开日志目录', 'warn')
      }
    } catch (err) {
      showToast(`打开日志目录失败: ${err?.message || err}`, 'error')
    }
  }

  function handleCopyLogPath() {
    if (!diagInfo.value.logPath) return
    try {
      navigator.clipboard.writeText(diagInfo.value.logPath)
      showToast('日志路径已复制到剪贴板', 'success')
    } catch {
      showToast('复制路径失败，请手动选取', 'warn')
    }
  }

  function handleClearErrors() {
    clearDiagnostics()
    refreshFrontendErrors()
    showToast('已清空前端错误记录', 'success')
  }

  async function handleExportDiagnostics() {
    if (exportingDiagnostics.value) return
    exportingDiagnostics.value = true
    try {
      const report = await collectDiagnosticsReport()
      downloadDiagnosticsReport(report)
      showToast('诊断报告已导出', 'success')
    } catch (err) {
      showToast(`导出诊断失败: ${err?.message || err}`, 'error')
    } finally {
      exportingDiagnostics.value = false
    }
  }

  return {
    diagInfo,
    frontendErrors,
    recentLogs,
    diagLoading,
    logsLoading,
    exportingDiagnostics,
    showLogs,
    rotatedSummary,
    formatErrorTime,
    loadDiagnosticsInfo,
    loadRecentLogs,
    toggleLogs,
    handleOpenLogDir,
    handleCopyLogPath,
    handleClearErrors,
    handleExportDiagnostics,
  }
}
