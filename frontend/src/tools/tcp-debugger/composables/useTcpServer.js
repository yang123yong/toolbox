// useTcpServer.js: TCP 服务端响应式状态、服务启停监听、多客户端会话推送与连接剔除
import { reactive, ref } from 'vue'

export function useTcpServer({ run, runner, applyStatus, triggerQuickSync }) {
  const server = reactive({
    host: '0.0.0.0',
    port: 9000,
    running: false,
    localAddr: '',
    clients: [],
    targetClientId: 'all', // 'all' 或 特定 clientId
    rxBytes: 0,
    txBytes: 0,
    dataType: 'text', // 'text' 或 'hex'
    sendText: 'Welcome to TCP Server!',
    appendCrlf: true,
  })

  const serverError = ref('')
  const actionType = ref('')

  async function startServer() {
    serverError.value = ''
    actionType.value = 'start-server'
    try {
      const listenHost = server.host || '0.0.0.0'
      const listenPort = Number(server.port) || 9000
      const res = await run(
        {
          action: 'server-start',
          host: listenHost,
          port: listenPort,
        },
        'TCP 服务端开启成功'
      )
      if (res) {
        applyStatus(res)
        triggerQuickSync?.()
      } else if (runner.error) {
        serverError.value = runner.error
      }
    } catch (err) {
      serverError.value = String(err?.message || err)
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
      if (res) {
        applyStatus(res)
        triggerQuickSync?.()
      }
    } finally {
      actionType.value = ''
      triggerQuickSync?.()
    }
  }

  async function sendServerData() {
    if (!server.sendText) return
    serverError.value = ''
    const res = await run(
      {
        action: 'server-send',
        clientId: server.targetClientId,
        data: server.sendText,
        dataType: server.dataType,
        appendCrlf: server.appendCrlf,
      },
      '数据推送成功'
    )
    if (res) {
      applyStatus(res)
      triggerQuickSync?.()
    } else if (runner.error) {
      serverError.value = runner.error
    }
  }

  async function kickClient(clientId) {
    serverError.value = ''
    const res = await run({ action: 'server-kick', clientId: clientId }, '客户端已剔除')
    if (res) {
      applyStatus(res)
      triggerQuickSync?.()
    }
  }

  function loadTemplate(type, text) {
    server.dataType = type
    server.sendText = text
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
