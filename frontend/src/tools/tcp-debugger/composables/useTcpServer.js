// useTcpServer.js: TCP 服务端响应式状态、服务启停监听、多客户端会话推送与连接剔除
import { reactive, ref, watch } from 'vue'
import { writeStorage } from '../../../utils/storage.js'

const STORAGE_KEY_SERVER_HOST = 'toolbox_tcp_server_host'
const STORAGE_KEY_SERVER_PORT = 'toolbox_tcp_server_port'

function getInitialServerPort() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY_SERVER_PORT)
    if (saved) {
      const p = parseInt(saved, 10)
      if (p > 0 && p <= 65535) return p
    }
  } catch (e) {}
  return 9000
}

function getInitialServerHost() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY_SERVER_HOST)
    if (saved) return saved
  } catch (e) {}
  return '0.0.0.0'
}

export function useTcpServer({ run, runner, applyStatus, triggerQuickSync }) {
  const server = reactive({
    host: getInitialServerHost(),
    port: getInitialServerPort(),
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

  watch(
    () => server.port,
    (val) => {
      const p = Number(val)
      if (p > 0 && p <= 65535) {
        try {
          writeStorage('tcp-debugger', STORAGE_KEY_SERVER_PORT, String(p))
        } catch (e) {}
      }
    }
  )

  watch(
    () => server.host,
    (val) => {
      if (val) {
        try {
          writeStorage('tcp-debugger', STORAGE_KEY_SERVER_HOST, String(val))
        } catch (e) {}
      }
    }
  )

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
