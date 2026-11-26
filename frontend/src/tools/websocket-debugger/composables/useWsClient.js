// useWsClient.js: WebSocket 客户端连接配置、收发调度与快捷预设
import { onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { loadWebSocketDebuggerPrefs, saveWebSocketDebuggerPrefs } from '../utils/websocketDebuggerPrefs.js'
import { parseWsHexInput, validateWsUrl } from '../utils/wsHelpers.js'

export function useWsClient({ run, silentRun, runner, subMode, onAfterAction }) {
  const { showToast } = useToast()
  const prefs = loadWebSocketDebuggerPrefs()

  const config = reactive({
    url: prefs.clientConfig.url,
    headers: prefs.clientConfig.headers.map((h) => ({ ...h })), // [{ key: '', value: '' }]
    protocols: prefs.clientConfig.protocols,
    skipTLS: prefs.clientConfig.skipTLS,
    heartbeatType: prefs.clientConfig.heartbeatType, // 'none' | 'ping' | 'text'
    heartbeatInterval: prefs.clientConfig.heartbeatInterval,
    heartbeatText: prefs.clientConfig.heartbeatText,
    autoReconnect: prefs.clientConfig.autoReconnect,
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
    data: prefs.clientSend.data,
    dataType: prefs.clientSend.dataType, // 'text' | 'hex'
    autoClearOnSend: prefs.clientSend.autoClearOnSend,
    history: [...prefs.clientSend.history],
  })

  const isConnecting = ref(false)
  const isSending = ref(false)
  let saveDataTimer = null
  let isUnmounted = false

  function cleanupOnClose() {
    if (subMode?.value === 'server') return
    if ((client.connected || isConnecting.value) && typeof silentRun === 'function') {
      client.connected = false
      isConnecting.value = false
      silentRun({ action: 'client_disconnect' }).catch(() => {})
    }
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
  })

  watch(
    config,
    () => {
      saveWebSocketDebuggerPrefs({
        clientConfig: {
          url: config.url,
          headers: config.headers,
          protocols: config.protocols,
          skipTLS: config.skipTLS,
          heartbeatType: config.heartbeatType,
          heartbeatInterval: config.heartbeatInterval,
          heartbeatText: config.heartbeatText,
          autoReconnect: config.autoReconnect,
        },
      })
    },
    { deep: true }
  )

  watch(
    () => [sendState.dataType, sendState.autoClearOnSend],
    ([dataType, autoClearOnSend]) => {
      saveWebSocketDebuggerPrefs({ clientSend: { dataType, autoClearOnSend } })
    }
  )

  watch(
    () => sendState.data,
    (data) => {
      if (saveDataTimer) clearTimeout(saveDataTimer)
      saveDataTimer = setTimeout(() => {
        saveWebSocketDebuggerPrefs({ clientSend: { data } })
        saveDataTimer = null
      }, 250)
    }
  )

  onUnmounted(() => {
    isUnmounted = true
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    if (saveDataTimer) {
      clearTimeout(saveDataTimer)
      saveDataTimer = null
      saveWebSocketDebuggerPrefs({ clientSend: { data: sendState.data } })
    }
    cleanupOnClose()
  })

  // 常用 WebSocket 测试预设
  const presets = [
    { label: '本地调试 (8080/ws)', url: 'ws://127.0.0.1:8080/ws' },
    { label: '本地接口 (8000/api/ws)', url: 'ws://127.0.0.1:8000/api/ws' },
    { label: '公网 Echo 测试 (echo.websocket.org)', url: 'wss://echo.websocket.org' },
    { label: 'Postman Echo (ws)', url: 'wss://ws.postman-echo.com/raw' },
  ]

  function applyPreset(p) {
    if (!client.connected && p?.url) {
      config.url = p.url
    }
  }

  // 格式化 JSON
  function formatJson() {
    try {
      const parsed = JSON.parse(sendState.data)
      sendState.data = JSON.stringify(parsed, null, 2)
    } catch {
      showToast('当前内容不是有效的 JSON 格式，无法美化', 'error')
    }
  }

  // 压缩 JSON
  function compactJson() {
    try {
      const parsed = JSON.parse(sendState.data)
      sendState.data = JSON.stringify(parsed)
    } catch {
      showToast('当前内容不是有效的 JSON 格式，无法压缩', 'error')
    }
  }

  // 连接
  async function connect() {
    if (isConnecting.value) return false
    const urlCheck = validateWsUrl(config.url)
    if (!urlCheck.ok) {
      client.lastError = urlCheck.error
      showToast(urlCheck.error, 'error')
      return false
    }

    client.lastError = ''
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
        url: urlCheck.url,
        headers: headerMap,
        protocols: protoList,
        skipTLS: config.skipTLS,
        heartbeatType: config.heartbeatType,
        heartbeatInterval: Number(config.heartbeatInterval) || 10,
        heartbeatText: config.heartbeatText || 'ping',
        autoReconnect: config.autoReconnect,
      }, 'WebSocket 连接成功')

      if (isUnmounted) {
        if (res && typeof silentRun === 'function') {
          silentRun({ action: 'client_disconnect' }).catch(() => {})
        }
        return false
      }

      if (!res) {
        const msg = runner?.error || 'WebSocket 连接失败'
        client.lastError = msg
        showToast(msg, 'error')
        return false
      }
      if (onAfterAction) onAfterAction(res)
      return true
    } finally {
      isConnecting.value = false
    }
  }

  // 断开
  async function disconnect() {
    const res = await run({ action: 'client_disconnect' }, '连接已断开')
    if (!res) {
      showToast(runner?.error || '断开连接失败', 'error')
      return false
    }
    if (onAfterAction) onAfterAction(res)
    return true
  }

  // 发送数据
  async function send() {
    if (isSending.value) return false
    if (!client.connected) {
      showToast('客户端未连接，请先建立连接', 'warn')
      return false
    }
    if (!sendState.data.trim()) {
      showToast('发送内容不能为空', 'warn')
      return false
    }
    if (sendState.dataType === 'hex') {
      const hexCheck = parseWsHexInput(sendState.data)
      if (!hexCheck.ok) {
        client.lastError = hexCheck.error
        showToast(hexCheck.error, 'error')
        return false
      }
    }

    client.lastError = ''
    isSending.value = true
    try {
      const res = await run({
        action: 'client_send',
        data: sendState.data,
        dataType: sendState.dataType,
        isPing: false,
      }, '消息已发送')

      if (!res) {
        const msg = runner?.error || '消息发送失败'
        client.lastError = msg
        showToast(msg, 'error')
        return false
      }

      // 仅发送成功后存入最近发送历史，并根据设置决定是否清空输入框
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
      saveWebSocketDebuggerPrefs({
        clientSend: {
          data: sendState.data,
          history: sendState.history,
        },
      })

      if (onAfterAction) onAfterAction(res)
      return true
    } finally {
      isSending.value = false
    }
  }

  // 手动发送底层 Ping 帧
  async function sendPing() {
    if (!client.connected) return false
    const res = await run({
      action: 'client_send',
      data: 'ping',
      isPing: true,
    }, 'Ping 帧已发送')
    if (!res) {
      showToast(runner?.error || '发送 Ping 帧失败', 'error')
      return false
    }
    if (onAfterAction) onAfterAction(res)
    return true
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

