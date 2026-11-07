// useWsServer.js: WebSocket Mock 服务端控制、客户端连接池管理与广播调度
import { reactive, ref } from 'vue'

export function useWsServer({ run, onAfterAction }) {
  const config = reactive({
    host: '0.0.0.0',
    port: 8080,
    path: '/ws',
  })

  const server = reactive({
    running: false,
    listenAddr: '',
    path: '',
    clientCount: 0,
    clients: [],
    rxBytes: 0,
    txBytes: 0,
    rxCount: 0,
    txCount: 0,
    lastError: '',
  })

  const sendState = reactive({
    targetClient: 'all',
    data: '{\n  "event": "notify",\n  "message": "Broadcast from WebSocket Mock Server"\n}',
    dataType: 'text', // 'text' | 'hex'
    autoClearOnSend: false,
  })

  const isStarting = ref(false)
  const isSending = ref(false)

  // 格式化 JSON
  function formatJson() {
    try {
      const parsed = JSON.parse(sendState.data)
      sendState.data = JSON.stringify(parsed, null, 2)
    } catch (e) {
      // 保持原样
    }
  }

  // 压缩 JSON
  function compactJson() {
    try {
      const parsed = JSON.parse(sendState.data)
      sendState.data = JSON.stringify(parsed)
    } catch (e) {
      // 保持原样
    }
  }

  // 启动服务
  async function start() {
    isStarting.value = true
    try {
      const res = await run({
        action: 'server_start',
        host: config.host.trim() || '0.0.0.0',
        port: Number(config.port) || 8080,
        path: config.path.trim() || '/ws',
      })
      if (onAfterAction) onAfterAction(res)
    } finally {
      isStarting.value = false
    }
  }

  // 停止服务
  async function stop() {
    try {
      const res = await run({ action: 'server_stop' })
      if (onAfterAction) onAfterAction(res)
    } catch (e) {
      console.error(e)
    }
  }

  // 服务端发送 / 广播
  async function send() {
    if (!server.running || !sendState.data.trim()) return
    isSending.value = true
    try {
      const res = await run({
        action: 'server_send',
        clientId: sendState.targetClient,
        data: sendState.data,
        dataType: sendState.dataType,
      })

      if (sendState.autoClearOnSend) {
        sendState.data = ''
      }

      if (onAfterAction) onAfterAction(res)
    } finally {
      isSending.value = false
    }
  }

  // 踢出指定客户端
  async function kick(clientId) {
    if (!clientId) return
    try {
      const res = await run({
        action: 'server_kick',
        clientId: clientId,
      })
      if (onAfterAction) onAfterAction(res)
    } catch (e) {
      console.error(e)
    }
  }

  return {
    config,
    server,
    sendState,
    isStarting,
    isSending,
    formatJson,
    compactJson,
    start,
    stop,
    send,
    kick,
  }
}

