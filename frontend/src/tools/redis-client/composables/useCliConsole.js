// Redis CLI 终端交互 Composable：执行 Redis 原始命令行指令、历史记录上下键切换与终端日志回显
import { nextTick, ref } from 'vue'
import { loadRedisClientPrefs, MAX_CLI_HISTORY, saveRedisClientPrefs } from '../utils/redisClientPrefs.js'

const MAX_CLI_LOGS = 500

export function useCliConsole({
  runner,
  silentRun,
  isConnected,
}) {
  const initialPrefs = loadRedisClientPrefs()
  const cliInput = ref('')
  const cliHistory = ref([...initialPrefs.cliHistory])
  const cliHistoryIndex = ref(cliHistory.value.length)
  const cliLogs = ref([])
  const cliOutputRef = ref(null)
  const isExecuting = ref(false)

  function pushCliLog(item) {
    cliLogs.value.push(item)
    if (cliLogs.value.length > MAX_CLI_LOGS) {
      cliLogs.value.splice(0, cliLogs.value.length - MAX_CLI_LOGS)
    }
  }

  async function executeCliCmd() {
    const cmd = cliInput.value.trim()
    if (!cmd || !isConnected.value || isExecuting.value) return

    cliHistory.value.push(cmd)
    if (cliHistory.value.length > MAX_CLI_HISTORY) {
      cliHistory.value.shift()
    }
    cliHistoryIndex.value = cliHistory.value.length
    cliInput.value = ''
    saveRedisClientPrefs({ cliHistory: cliHistory.value })

    isExecuting.value = true
    try {
      const res = await silentRun({ action: 'exec-cmd', command: cmd })
      const errMsg = res?.error || runner?.error || '执行出错'
      const item = {
        time: new Date().toLocaleTimeString(),
        cmd,
        success: res?.success ?? false,
        result: res?.success ? res.result : errMsg,
        durationMs: res?.durationMs || 0,
      }
      pushCliLog(item)

      nextTick(() => {
        if (cliOutputRef.value) {
          cliOutputRef.value.scrollTop = cliOutputRef.value.scrollHeight
        }
      })
    } catch (err) {
      pushCliLog({
        time: new Date().toLocaleTimeString(),
        cmd,
        success: false,
        result: err?.message || String(err),
        durationMs: 0,
      })
    } finally {
      isExecuting.value = false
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
