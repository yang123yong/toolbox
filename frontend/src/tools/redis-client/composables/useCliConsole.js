// Redis CLI 终端交互 Composable：执行 Redis 原始命令行指令、历史记录上下键切换与终端日志回显
import { nextTick, ref } from 'vue'

export function useCliConsole({
  silentRun,
  isConnected,
}) {
  const cliInput = ref('')
  const cliHistory = ref([])
  const cliHistoryIndex = ref(-1)
  const cliLogs = ref([])
  const cliOutputRef = ref(null)

  async function executeCliCmd() {
    const cmd = cliInput.value.trim()
    if (!cmd || !isConnected.value) return

    cliHistory.value.push(cmd)
    cliHistoryIndex.value = cliHistory.value.length
    cliInput.value = ''

    try {
      const res = await silentRun({ action: 'exec-cmd', command: cmd })
      const item = {
        time: new Date().toLocaleTimeString(),
        cmd,
        success: res?.success ?? false,
        result: res?.success ? res.result : (res?.error || '执行出错'),
        durationMs: res?.durationMs || 0,
      }
      cliLogs.value.push(item)

      nextTick(() => {
        if (cliOutputRef.value) {
          cliOutputRef.value.scrollTop = cliOutputRef.value.scrollHeight
        }
      })
    } catch (err) {
      cliLogs.value.push({
        time: new Date().toLocaleTimeString(),
        cmd,
        success: false,
        result: err?.message || String(err),
        durationMs: 0,
      })
    }
  }

  function handleCliKeydown(e) {
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      if (cliHistoryIndex.value > 0) {
        cliHistoryIndex.value--
        cliInput.value = cliHistory.value[cliHistoryIndex.value] || ''
      }
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      if (cliHistoryIndex.value < cliHistory.value.length - 1) {
        cliHistoryIndex.value++
        cliInput.value = cliHistory.value[cliHistoryIndex.value] || ''
      } else {
        cliHistoryIndex.value = cliHistory.value.length
        cliInput.value = ''
      }
    }
  }

  function clearCliLogs() {
    cliLogs.value = []
  }

  return {
    cliInput,
    cliHistory,
    cliHistoryIndex,
    cliLogs,
    cliOutputRef,
    executeCliCmd,
    handleCliKeydown,
    clearCliLogs,
  }
}
