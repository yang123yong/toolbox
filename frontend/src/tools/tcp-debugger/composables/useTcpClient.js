// useTcpClient.js: TCP 客户端响应式状态、连接/断开网络操作、数据发送与定时循环发送器
import { reactive, ref, onUnmounted } from 'vue'

export function useTcpClient({ run, runner, applyStatus, triggerQuickSync }) {
  const client = reactive({
    host: '127.0.0.1',
    port: 9000,
    connected: false,
    targetAddr: '',
    localAddr: '',
    rxBytes: 0,
    txBytes: 0,
    dataType: 'text', // 'text' 或 'hex'
    sendText: 'Hello TCP Server!',
    appendCrlf: true,
    autoSend: false,
    autoSendInterval: 1000,
  })

  const clientError = ref('')
  const actionType = ref('')
  let autoSendTimer = null

  async function connectClient() {
    clientError.value = ''
    actionType.value = 'connect'
    try {
      const targetHost = client.host || '127.0.0.1'
      const targetPort = Number(client.port) || 8080
      const res = await run(
        {
          action: 'client-connect',
          host: targetHost,
          port: targetPort,
        },
        '连接建立成功'
      )
      if (res) {
        applyStatus(res)
        triggerQuickSync?.()
      } else if (runner.error) {
        clientError.value = runner.error
      }
    } catch (err) {
      clientError.value = String(err?.message || err)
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
      if (res) {
        applyStatus(res)
        triggerQuickSync?.()
      }
    } finally {
      actionType.value = ''
      triggerQuickSync?.()
    }
  }

  async function sendClientData() {
    if (!client.sendText) return
    clientError.value = ''
    const res = await run(
      {
        action: 'client-send',
        data: client.sendText,
        dataType: client.dataType,
        appendCrlf: client.appendCrlf,
      },
      '数据发送成功'
    )
    if (res) {
      applyStatus(res)
      triggerQuickSync?.()
    } else if (runner.error) {
      clientError.value = runner.error
    }
  }

  function toggleAutoSend() {
    if (client.autoSend) {
      stopAutoSend()
      client.autoSend = false
    } else {
      client.autoSend = true
      const interval = Math.max(100, client.autoSendInterval || 1000)
      autoSendTimer = setInterval(() => {
        if (client.connected) {
          sendClientData()
        } else {
          stopAutoSend()
        }
      }, interval)
    }
  }

  function stopAutoSend() {
    if (autoSendTimer) {
      clearInterval(autoSendTimer)
      autoSendTimer = null
    }
    client.autoSend = false
  }

  function loadTemplate(type, text) {
    client.dataType = type
    client.sendText = text
  }

  onUnmounted(() => {
    stopAutoSend()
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
