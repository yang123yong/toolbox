// useWsServer.js: WebSocket Mock 服务端控制、客户端连接池管理与广播调度
import { onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { loadWebSocketDebuggerPrefs, saveWebSocketDebuggerPrefs } from '../utils/websocketDebuggerPrefs.js'
import { parseWsHexInput, validateWsPort } from '../utils/wsHelpers.js'

export function useWsServer({ run, silentRun, runner, subMode, onAfterAction }) {
  const { showToast } = useToast()
  const prefs = loadWebSocketDebuggerPrefs()

  const config = reactive({
    host: prefs.serverConfig.host,
    port: prefs.serverConfig.port,
    path: prefs.serverConfig.path,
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
    targetClient: prefs.serverSend.targetClient,
    data: prefs.serverSend.data,
    dataType: prefs.serverSend.dataType, // 'text' | 'hex'
    autoClearOnSend: prefs.serverSend.autoClearOnSend,
  })

  const isStarting = ref(false)
  const isSending = ref(false)
  let saveDataTimer = null
  let isUnmounted = false

  function cleanupOnClose() {
    if (subMode?.value === 'client') return
    if ((server.running || isStarting.value) && typeof silentRun === 'function') {
      server.running = false
      isStarting.value = false
      silentRun({ action: 'server_stop' }).catch(() => {})
    }
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
  })

  watch(
    () => [config.host, config.port, config.path],
    ([host, port, path]) => {
      saveWebSocketDebuggerPrefs({ serverConfig: { host, port, path } })
    }
  )

  watch(
    () => [sendState.targetClient, sendState.dataType, sendState.autoClearOnSend],
    ([targetClient, dataType, autoClearOnSend]) => {
      saveWebSocketDebuggerPrefs({ serverSend: { targetClient, dataType, autoClearOnSend } })
    }
  )

  watch(
    () => sendState.data,
    (data) => {
      if (saveDataTimer) clearTimeout(saveDataTimer)
      saveDataTimer = setTimeout(() => {
        saveWebSocketDebuggerPrefs({ serverSend: { data } })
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
      saveWebSocketDebuggerPrefs({ serverSend: { data: sendState.data } })
    }
    cleanupOnClose()
  })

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

  // 启动服务
  async function start() {
    if (isStarting.value) return false
    const portCheck = validateWsPort(config.port)
    if (!portCheck.ok) {
      server.lastError = portCheck.error
      showToast(portCheck.error, 'error')
      return false
    }

    server.lastError = ''
    isStarting.value = true
    try {
      const res = await run({
        action: 'server_start',
        host: config.host.trim() || '0.0.0.0',
        port: portCheck.port,
        path: config.path.trim() || '/ws',
      }, 'Mock 服务端启动成功')
      if (isUnmounted) {
        if (res && typeof silentRun === 'function') {
          silentRun({ action: 'server_stop' }).catch(() => {})
        }
        return false
      }
      if (!res) {
        const msg = runner?.error || '启动服务端失败'
        server.lastError = msg
        showToast(msg, 'error')
        return false
      }
      if (onAfterAction) onAfterAction(res)
      return true
    } finally {
      isStarting.value = false
    }
  }

  // 停止服务
  async function stop() {
    const res = await run({ action: 'server_stop' }, 'Mock 服务端已停止')
    if (!res) {
      showToast(runner?.error || '停止服务端失败', 'error')
      return false
    }
    if (onAfterAction) onAfterAction(res)
    return true
  }

  // 服务端发送 / 广播
  async function send() {
    if (isSending.value) return false
    if (!server.running) {
      showToast('服务端尚未启动', 'warn')
      return false
    }
    if (!sendState.data.trim()) {
      showToast('推送内容不能为空', 'warn')
      return false
    }
    if (sendState.dataType === 'hex') {
      const hexCheck = parseWsHexInput(sendState.data)
      if (!hexCheck.ok) {
        server.lastError = hexCheck.error
        showToast(hexCheck.error, 'error')
        return false
      }
    }

    server.lastError = ''
    isSending.value = true
    try {
      const res = await run({
        action: 'server_send',
        clientId: sendState.targetClient,
        data: sendState.data,
        dataType: sendState.dataType,
      }, '消息推送成功')

      if (!res) {
        const msg = runner?.error || '消息推送失败'
        server.lastError = msg
        showToast(msg, 'error')
        return false
      }

      if (sendState.autoClearOnSend) {
        sendState.data = ''
      }
      saveWebSocketDebuggerPrefs({ serverSend: { data: sendState.data } })

      if (onAfterAction) onAfterAction(res)
      return true
    } finally {
      isSending.value = false
    }
  }

  // 踢出指定客户端
  async function kick(clientId) {
    if (!clientId) return false
    const res = await run({
      action: 'server_kick',
      clientId,
    }, `已踢出客户端 ${clientId}`)
    if (!res) {
      showToast(runner?.error || '踢出客户端失败', 'error')
      return false
    }
    if (onAfterAction) onAfterAction(res)
    return true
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

