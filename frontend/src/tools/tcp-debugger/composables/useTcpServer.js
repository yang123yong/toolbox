// useTcpServer.js: TCP 服务端响应式状态、服务启停监听、多客户端会话推送与连接剔除
import { onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { loadTcpDebuggerPrefs, saveTcpDebuggerPrefs } from '../utils/tcpDebuggerPrefs.js'
import { parseTcpHexInput, validateTcpPort } from '../utils/tcpHelpers.js'

export function useTcpServer({ run, silentRun, runner, subMode, applyStatus, triggerQuickSync }) {
  const prefs = loadTcpDebuggerPrefs().server

  const server = reactive({
    host: prefs.host,
    port: prefs.port,
    running: false,
    localAddr: '',
    clients: [],
    targetClientId: 'all', // 'all' 或 特定 clientId
    rxBytes: 0,
    txBytes: 0,
    dataType: prefs.dataType, // 'text' 或 'hex'
    sendText: prefs.sendText,
    appendCrlf: prefs.appendCrlf,
  })

  const serverError = ref('')
  const actionType = ref('')
  let saveTextTimer = null
  let isUnmounted = false

  function cleanupOnClose() {
    if (subMode?.value === 'client') return
    if ((server.running || actionType.value === 'start-server') && typeof silentRun === 'function') {
      server.running = false
      silentRun({ action: 'server-stop' }).catch(() => {})
    }
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
  })

  watch(
    () => [server.host, server.port, server.dataType, server.appendCrlf],
    ([host, port, dataType, appendCrlf]) => {
      saveTcpDebuggerPrefs({
        server: {
          host,
          port,
          dataType,
          appendCrlf,
        },
      })
    }
  )

  watch(
    () => server.sendText,
    (sendText) => {
      if (saveTextTimer) clearTimeout(saveTextTimer)
      saveTextTimer = setTimeout(() => {
        saveTcpDebuggerPrefs({ server: { sendText } })
        saveTextTimer = null
      }, 250)
    }
  )

  onUnmounted(() => {
    isUnmounted = true
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    if (saveTextTimer) {
      clearTimeout(saveTextTimer)
      saveTextTimer = null
      saveTcpDebuggerPrefs({ server: { sendText: server.sendText } })
    }
    cleanupOnClose()
  })

  async function startServer() {
    serverError.value = ''
    const listenHost = String(server.host || '').trim() || '0.0.0.0'
    const portCheck = validateTcpPort(server.port)
    if (!portCheck.ok) {
      serverError.value = portCheck.error
      return false
    }

    actionType.value = 'start-server'
    try {
      const res = await run(
        {
          action: 'server-start',
          host: listenHost,
          port: portCheck.port,
        },
        'TCP 服务端开启成功'
      )
      if (isUnmounted) {
        if (res && typeof silentRun === 'function') {
          silentRun({ action: 'server-stop' }).catch(() => {})
        }
        return false
      }
      if (!res) {
        serverError.value = runner.error || `启动服务 ${listenHost}:${portCheck.port} 失败`
        return false
      }
      applyStatus(res)
      triggerQuickSync?.()
      return true
    } finally {
      actionType.value = ''
      triggerQuickSync?.()
    }
  }

  async function stopServer() {
    serverError.value = ''
    actionType.value = 'stop-server'
    try {
      const res = await run({ action: 'server-stop' }, 'TCP 服务端已停止')
      if (!res) {
        serverError.value = runner.error || '停止 TCP 服务端失败'
        return false
      }
      applyStatus(res)
      triggerQuickSync?.()
      return true
    } finally {
      actionType.value = ''
      triggerQuickSync?.()
    }
  }

  async function sendServerData() {
    serverError.value = ''
    if (!server.running) {
      serverError.value = '服务端未启动'
      return false
    }
    if (!server.sendText) {
      serverError.value = '推送数据不能为空'
      return false
    }
    if (server.dataType === 'hex') {
      const hexCheck = parseTcpHexInput(server.sendText)
      if (!hexCheck.ok) {
        serverError.value = hexCheck.error
        return false
      }
    }

    saveTcpDebuggerPrefs({ server: { sendText: server.sendText } })
    const res = await run(
      {
        action: 'server-send',
        clientId: server.targetClientId,
        data: server.sendText,
        dataType: server.dataType,
        appendCrlf: server.dataType === 'hex' ? false : server.appendCrlf,
      },
      '数据推送成功'
    )
    if (!res) {
      serverError.value = runner.error || '推送数据失败'
      return false
    }
    applyStatus(res)
    triggerQuickSync?.()
    return true
  }

  async function kickClient(clientId) {
    serverError.value = ''
    const res = await run({ action: 'server-kick', clientId }, '客户端已剔除')
    if (!res) {
      serverError.value = runner.error || '剔除客户端失败'
      return false
    }
    applyStatus(res)
    triggerQuickSync?.()
    return true
  }

  function loadTemplate(type, text) {
    serverError.value = ''
    server.dataType = type
    server.sendText = text
    server.appendCrlf = type === 'text'
  }

  return {
    server,
    serverError,
    actionType,
    startServer,
    stopServer,
    sendServerData,
    kickClient,
    loadTemplate,
  }
}
