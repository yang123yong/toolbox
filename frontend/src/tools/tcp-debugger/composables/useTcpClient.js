// useTcpClient.js: TCP 客户端响应式状态、连接/断开网络操作、数据发送与定时循环发送器
import { reactive, ref, watch, onMounted, onUnmounted } from 'vue'
import { loadTcpDebuggerPrefs, saveTcpDebuggerPrefs } from '../utils/tcpDebuggerPrefs.js'
import { parseTcpHexInput, validateTcpPort } from '../utils/tcpHelpers.js'

export function useTcpClient({ run, silentRun, runner, subMode, applyStatus, triggerQuickSync }) {
  const prefs = loadTcpDebuggerPrefs().client

  const client = reactive({
    host: prefs.host,
    port: prefs.port,
    connected: false,
    targetAddr: '',
    localAddr: '',
    rxBytes: 0,
    txBytes: 0,
    dataType: prefs.dataType, // 'text' 或 'hex'
    sendText: prefs.sendText,
    appendCrlf: prefs.appendCrlf,
    autoSend: false,
    autoSendInterval: prefs.autoSendInterval,
  })

  const clientError = ref('')
  const actionType = ref('')
  let autoSendTimer = null
  let autoSendToken = 0
  let isSending = false
  let saveTextTimer = null
  let isUnmounted = false

  function cleanupOnClose() {
    if (subMode?.value === 'server') return
    stopAutoSend()
    if ((client.connected || actionType.value === 'connect') && typeof silentRun === 'function') {
      client.connected = false
      silentRun({ action: 'client-disconnect' }).catch(() => {})
    }
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
  })

  watch(
    () => [client.host, client.port, client.dataType, client.appendCrlf, client.autoSendInterval],
    ([host, port, dataType, appendCrlf, autoSendInterval]) => {
      saveTcpDebuggerPrefs({
        client: {
          host,
          port,
          dataType,
          appendCrlf,
          autoSendInterval,
        },
      })
    }
  )

  watch(
    () => client.sendText,
    (sendText) => {
      if (saveTextTimer) clearTimeout(saveTextTimer)
      saveTextTimer = setTimeout(() => {
        saveTcpDebuggerPrefs({ client: { sendText } })
        saveTextTimer = null
      }, 250)
    }
  )

  async function connectClient() {
    clientError.value = ''
    const targetHost = String(client.host || '').trim() || '127.0.0.1'
    const portCheck = validateTcpPort(client.port)
    if (!portCheck.ok) {
      clientError.value = portCheck.error
      return false
    }

    actionType.value = 'connect'
    try {
      const res = await run(
        {
          action: 'client-connect',
          host: targetHost,
          port: portCheck.port,
        },
        '连接建立成功'
      )
      if (isUnmounted) {
        if (res && typeof silentRun === 'function') {
          silentRun({ action: 'client-disconnect' }).catch(() => {})
        }
        return false
      }
      if (!res) {
        clientError.value = runner.error || `连接 ${targetHost}:${portCheck.port} 失败`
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

  async function disconnectClient() {
    stopAutoSend()
    clientError.value = ''
    actionType.value = 'disconnect'
    try {
      const res = await run({ action: 'client-disconnect' }, '已断开连接')
      if (!res) {
        clientError.value = runner.error || '断开连接失败'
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

  async function sendClientData() {
    if (isSending) return false
    clientError.value = ''
    if (!client.connected) {
      clientError.value = '客户端未连接，请先建立连接'
      return false
    }
    if (!client.sendText) {
      clientError.value = '发送内容不能为空'
      return false
    }
    if (client.dataType === 'hex') {
      const hexCheck = parseTcpHexInput(client.sendText)
      if (!hexCheck.ok) {
        clientError.value = hexCheck.error
        return false
      }
    }

    saveTcpDebuggerPrefs({ client: { sendText: client.sendText } })
    isSending = true
    try {
      const res = await run(
        {
          action: 'client-send',
          data: client.sendText,
          dataType: client.dataType,
          appendCrlf: client.dataType === 'hex' ? false : client.appendCrlf,
        },
        '数据发送成功'
      )
      if (!res) {
        clientError.value = runner.error || '数据发送失败'
        return false
      }
      applyStatus(res)
      triggerQuickSync?.()
      return true
    } finally {
      isSending = false
    }
  }

  function startAutoSend() {
    stopAutoSend()
    if (!client.connected) {
      clientError.value = '客户端未连接，无法开启定时发送'
      return
    }
    const interval = Math.min(3600000, Math.max(100, Number(client.autoSendInterval) || 1000))
    client.autoSendInterval = interval
    client.autoSend = true
    const token = ++autoSendToken

    const scheduleNext = () => {
      if (token !== autoSendToken || !client.connected || !client.autoSend) {
        if (token === autoSendToken) stopAutoSend()
        return
      }
      autoSendTimer = setTimeout(async () => {
        autoSendTimer = null
        if (token !== autoSendToken || !client.connected || !client.autoSend) {
          if (token === autoSendToken) stopAutoSend()
          return
        }
        const ok = await sendClientData()
        if (token !== autoSendToken) return
        if (!ok && (!client.connected || client.dataType === 'hex')) {
          stopAutoSend()
          return
        }
        if (client.autoSend && client.connected) {
          scheduleNext()
        } else {
          stopAutoSend()
        }
      }, interval)
    }

    scheduleNext()
  }

  function toggleAutoSend() {
    if (client.autoSend) {
      stopAutoSend()
    } else {
      startAutoSend()
    }
  }

  function stopAutoSend() {
    autoSendToken++
    if (autoSendTimer) {
      clearTimeout(autoSendTimer)
      autoSendTimer = null
    }
    if (saveTextTimer) {
      clearTimeout(saveTextTimer)
      saveTextTimer = null
      saveTcpDebuggerPrefs({ client: { sendText: client.sendText } })
    }
    client.autoSend = false
  }

  function loadTemplate(type, text) {
    clientError.value = ''
    client.dataType = type
    client.sendText = text
    client.appendCrlf = type === 'text'
  }

  onUnmounted(() => {
    isUnmounted = true
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  return {
    client,
    clientError,
    actionType,
    connectClient,
    disconnectClient,
    sendClientData,
    toggleAutoSend,
    stopAutoSend,
    loadTemplate,
  }
}
