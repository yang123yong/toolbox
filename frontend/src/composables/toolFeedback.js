import { reactive } from 'vue'

const feedback = new Map()
export function useToolFeedback(toolId = 'settings') {
  if (!feedback.has(toolId)) feedback.set(toolId, reactive({
    status: 'idle', statusText: '就绪', error: '', elapsed: 0, running: false,
    saveState: '', saveError: '', connection: '', connectionText: '',
  }))
  return feedback.get(toolId)
}

export function redactSensitiveText(text) {
  return String(text ?? '')
    .replace(/((?:authorization|proxy-authorization)["'\s]*[:=]["'\s]*)(?:Bearer|Basic)\s+[^\s,"'}]+/gi, '$1[已隐藏]')
    .replace(/(["']?(?:password|passphrase|private[_-]?key|api[_-]?key|authorization|token)["']?\s*[:=]\s*)(?:"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s,;"'}&]+)/gi, '$1[已隐藏]')
    .replace(/-----BEGIN [\s\S]*?PRIVATE KEY-----[\s\S]*?-----END [\s\S]*?PRIVATE KEY-----/g, '[私钥已隐藏]')
    .replace(/(\w+:\/\/[^\s:@/]+:)[^\s@/]+@/g, '$1[已隐藏]@')
}

export function errorMessage(error) {
  return redactSensitiveText(String(error?.message || error || '操作失败，请重试')).slice(0, 4000)
}

const diagnostics = []
export function recordToolError(toolId, action, error) {
  diagnostics.push({ time: new Date().toISOString(), tool: toolId, action, message: errorMessage(error) })
  if (diagnostics.length > 100) diagnostics.shift()
}
export function getDiagnostics() { return diagnostics.map(entry => ({ ...entry })) }
export function clearDiagnostics() { diagnostics.length = 0 }

export function updateConnection(toolId, payload, result) {
  const state = useToolFeedback(toolId)
  if (!result || typeof result !== 'object') return
  if (result.client || result.server) {
    const client = result.client?.connected
    const server = result.server?.running
    if (typeof client === 'boolean' || typeof server === 'boolean') {
      state.connection = client || server ? 'connected' : 'disconnected'
      state.connectionText = [client ? '客户端已连接' : '', server ? '服务运行中' : ''].filter(Boolean).join(' · ') || '未连接 / 服务已停止'
    }
  } else if (typeof result.connected === 'boolean' || typeof result.running === 'boolean') {
    const active = result.connected ?? result.running
    state.connection = active ? 'connected' : 'disconnected'
    state.connectionText = active ? (result.connected !== undefined ? '已连接' : '运行中') : (result.connected !== undefined ? '未连接' : '已停止')
  }
}
