// diagnostics.js: 统一前端错误记录与后端日志信息的诊断报告构建与下载工具
import { getDiagnostics, errorMessage, redactSensitiveText } from '../composables/toolFeedback.js'

// buildDiagnosticsReport 组合前端错误与后端日志信息，形成统一的诊断导出结构。
export function buildDiagnosticsReport(backend = {}) {
  const safeBackend = backend && typeof backend === 'object' ? { ...backend } : {}
  return {
    exportedAt: new Date().toISOString(),
    backend: safeBackend,
    frontendErrors: getDiagnostics(),
  }
}

// collectDiagnosticsReport 读取后端日志位置与末尾日志，并汇总前端内存错误。
// 后端接口不可用时降级为仅包含前端错误，不阻断导出。
export async function collectDiagnosticsReport() {
  const backend = {}
  const appApi = typeof window !== 'undefined' ? window?.go?.main?.App : null
  if (appApi?.GetDiagnosticsInfo) {
    try {
      const info = await appApi.GetDiagnosticsInfo()
      if (info && typeof info === 'object') Object.assign(backend, info)
    } catch (err) {
      backend.infoError = errorMessage(err)
    }
  }
  if (appApi?.ReadRecentLogs) {
    try {
      backend.recentLogs = redactSensitiveText((await appApi.ReadRecentLogs(120)) ?? '')
    } catch (err) {
      backend.logError = errorMessage(err)
    }
  }
  return buildDiagnosticsReport(backend)
}

export function downloadDiagnosticsReport(report, filename = 'toolbox-diagnostics.json') {
  const blob = new Blob([JSON.stringify(report, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}
