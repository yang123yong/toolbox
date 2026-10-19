// useServerLogs.js: HTTP 请求访问日志记录、自动滚动与状态码/方法高亮样式计算
import { nextTick, ref } from 'vue'

export function useServerLogs({ run, state }) {
  const logsContainerEl = ref(null)

  function scrollToBottom() {
    nextTick(() => {
      if (logsContainerEl.value) {
        logsContainerEl.value.scrollTop = logsContainerEl.value.scrollHeight
      }
    })
  }

  async function clearLogs() {
    await run({ action: 'clear-logs' }, '已清空日志')
    state.logs = []
  }

  function getStatusBadgeClass(status) {
    if (status >= 200 && status < 300) return 'status-2xx'
    if (status >= 300 && status < 400) return 'status-3xx'
    if (status >= 400 && status < 500) return 'status-4xx'
    return 'status-5xx'
  }

  function getMethodBadgeClass(method) {
    switch (method) {
      case 'GET':
        return 'method-get'
      case 'POST':
        return 'method-post'
      case 'OPTIONS':
        return 'method-options'
      default:
        return 'method-other'
    }
  }

  return {
    logsContainerEl,
    scrollToBottom,
    clearLogs,
    getStatusBadgeClass,
    getMethodBadgeClass,
  }
}
