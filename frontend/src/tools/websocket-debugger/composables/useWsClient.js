// useWsClient.js: WebSocket 客户端连接配置、收发调度与快捷预设
import { reactive, ref } from 'vue'

export function useWsClient({ run, silentRun, onAfterAction }) {
  const config = reactive({
    url: 'ws://127.0.0.1:8080/ws',
    headers: [], // [{ key: '', value: '' }]
    protocols: '',
    skipTLS: true,
    heartbeatType: 'none', // 'none' | 'ping' | 'text'
    heartbeatInterval: 10,
    heartbeatText: 'ping',
    autoReconnect: false,
  })

  const client = reactive({
    connected: false,
    targetUrl: '',
    localAddr: '',
    handshakeLatencyMs: 0,
    connectedAt: '',
    rxBytes: 0,
    txBytes: 0,
    rxCount: 0,
    txCount: 0,
    lastError: '',
  })

  const sendState = reactive({
    data: '{\n  "action": "greeting",\n  "message": "Hello WebSocket Server!"\n}',
    dataType: 'text', // 'text' | 'hex'
    autoClearOnSend: false,
    history: [],
  })

  const isConnecting = ref(false)
  const isSending = ref(false)

  // 常用 WebSocket 测试预设
  const presets = [
    { label: '本地调试 (8080/ws)', url: 'ws://127.0.0.1:8080/ws' },
    { label: '本地接口 (8000/api/ws)', url: 'ws://127.0.0.1:8000/api/ws' },
    { label: '公网 Echo 测试 (echo.websocket.org)', url: 'wss://echo.websocket.org' },
    { label: 'Postman Echo (ws)', url: 'wss://ws.postman-echo.com/raw' },
  ]

  function applyPreset(p) {
    if (!client.connected) {
      config.url = p.url
    }
  }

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

  // 连接
  async function connect() {
    if (!config.url.trim()) return
    isConnecting.value = true
    try {
      // 整理 Header
      const headerMap = {}
      for (const h of config.headers) {
        if (h.key && h.key.trim()) {
          headerMap[h.key.trim()] = h.value || ''
        }
      }

      // 整理 Subprotocols
      const protoList = config.protocols
        ? config.protocols.split(',').map((s) => s.trim()).filter(Boolean)
        : []

      const res = await run({
        action: 'client_connect',
        url: config.url.trim(),
        headers: headerMap,
        protocols: protoList,
        skipTLS: config.skipTLS,
        heartbeatType: config.heartbeatType,
        heartbeatInterval: Number(config.heartbeatInterval) || 10,
        heartbeatText: config.heartbeatText || 'ping',
        autoReconnect: config.autoReconnect,
      })

      if (onAfterAction) onAfterAction(res)
    } finally {
      isConnecting.value = false
    }
  }

  // 断开
  async function disconnect() {
    try {
      const res = await run({ action: 'client_disconnect' })
      if (onAfterAction) onAfterAction(res)
    } catch (e) {
      console.error(e)
    }
  }

  // 发送数据
  async function send() {
    if (!client.connected || !sendState.data.trim()) return
    isSending.value = true
    try {
      const res = await run({
        action: 'client_send',
        data: sendState.data,
        dataType: sendState.dataType,
        isPing: false,
      })

      // 存入最近发送历史
      const text = sendState.data.trim()
      if (text && !sendState.history.includes(text)) {
        sendState.history.unshift(text)
        if (sendState.history.length > 10) {
          sendState.history.pop()
        }
      }

      if (sendState.autoClearOnSend) {
        sendState.data = ''
      }

      if (onAfterAction) onAfterAction(res)
    } finally {
      isSending.value = false
    }
  }

  // 手动发送底层 Ping 帧
  async function sendPing() {
    if (!client.connected) return
    try {
      const res = await run({
        action: 'client_send',
        data: 'ping',
        isPing: true,
      })
      if (onAfterAction) onAfterAction(res)
    } catch (e) {
      console.error(e)
    }
  }

  return {
    config,
    client,
    sendState,
    isConnecting,
    isSending,
    presets,
    applyPreset,
    formatJson,
    compactJson,
    connect,
    disconnect,
    send,
    sendPing,
  }
}

