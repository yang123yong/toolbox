// websocketDebuggerPrefs.js: websocket-debugger 模式切换、客户端/服务端连接配置、发送草稿与日志过滤偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const WS_DEBUGGER_PREFS_STORAGE_KEY = 'toolbox.websocket_debugger.prefs_v1'
export const MAX_SAVED_WS_DATA_LEN = 128 * 1024
export const MAX_SAVED_WS_HISTORY = 10
export const MAX_SAVED_WS_HEADERS = 30

const VALID_MODES = new Set(['client', 'server'])
const VALID_HEARTBEATS = new Set(['none', 'ping', 'text'])
const VALID_DATA_TYPES = new Set(['text', 'hex'])
const VALID_FILTER_DIRS = new Set(['all', 'rx', 'tx', 'sys'])
const VALID_FILTER_TYPES = new Set(['all', 'text', 'binary', 'ping'])

export const DEFAULT_WS_CLIENT_DATA = '{\n  "action": "greeting",\n  "message": "Hello WebSocket Server!"\n}'
export const DEFAULT_WS_SERVER_DATA = '{\n  "event": "notify",\n  "message": "Broadcast from WebSocket Mock Server"\n}'

export const DEFAULT_WS_DEBUGGER_PREFS = {
  activeMode: 'client',
  clientConfig: {
    url: 'ws://127.0.0.1:8080/ws',
    headers: [],
    protocols: '',
    skipTLS: true,
    heartbeatType: 'none',
    heartbeatInterval: 10,
    heartbeatText: 'ping',
    autoReconnect: false,
  },
  clientSend: {
    data: DEFAULT_WS_CLIENT_DATA,
    dataType: 'text',
    autoClearOnSend: false,
    history: [],
  },
  serverConfig: {
    host: '0.0.0.0',
    port: 8080,
    path: '/ws',
  },
  serverSend: {
    targetClient: 'all',
    data: DEFAULT_WS_SERVER_DATA,
    dataType: 'text',
    autoClearOnSend: false,
  },
  clientLogConfig: {
    filterDir: 'all',
    filterType: 'all',
    searchQuery: '',
    autoScroll: true,
  },
  serverLogConfig: {
    filterDir: 'all',
    filterType: 'all',
    searchQuery: '',
    autoScroll: true,
  },
}

function normalizeHeaders(raw) {
  if (!Array.isArray(raw)) return []
  return raw
    .filter((h) => h && typeof h === 'object')
    .slice(0, MAX_SAVED_WS_HEADERS)
    .map((h) => ({
      key: typeof h.key === 'string' ? h.key.slice(0, 256) : '',
      value: typeof h.value === 'string' ? h.value.slice(0, 2048) : '',
    }))
}

function normalizeHistory(raw) {
  if (!Array.isArray(raw)) return []
  return raw
    .filter((item) => typeof item === 'string' && item.trim())
    .slice(0, MAX_SAVED_WS_HISTORY)
    .map((item) => item.slice(0, MAX_SAVED_WS_DATA_LEN))
}

function normalizeLogConfig(raw, fallback) {
  if (!raw || typeof raw !== 'object') return { ...fallback }
  return {
    filterDir: VALID_FILTER_DIRS.has(raw.filterDir) ? raw.filterDir : fallback.filterDir,
    filterType: VALID_FILTER_TYPES.has(raw.filterType) ? raw.filterType : fallback.filterType,
    searchQuery: typeof raw.searchQuery === 'string' ? raw.searchQuery.slice(0, 512) : '',
    autoScroll: typeof raw.autoScroll === 'boolean' ? raw.autoScroll : fallback.autoScroll,
  }
}

export function normalizeWebSocketDebuggerPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_WS_DEBUGGER_PREFS)
  }

  const cc = parsed.clientConfig && typeof parsed.clientConfig === 'object' ? parsed.clientConfig : {}
  const cs = parsed.clientSend && typeof parsed.clientSend === 'object' ? parsed.clientSend : {}
  const sc = parsed.serverConfig && typeof parsed.serverConfig === 'object' ? parsed.serverConfig : {}
  const ss = parsed.serverSend && typeof parsed.serverSend === 'object' ? parsed.serverSend : {}
  const legacyLc = parsed.logsConfig && typeof parsed.logsConfig === 'object' ? parsed.logsConfig : null
  const rawClientLc = parsed.clientLogConfig && typeof parsed.clientLogConfig === 'object' ? parsed.clientLogConfig : legacyLc
  const rawServerLc = parsed.serverLogConfig && typeof parsed.serverLogConfig === 'object' ? parsed.serverLogConfig : legacyLc

  const hbInterval = Number(cc.heartbeatInterval)
  const serverPort = Number(sc.port)

  return {
    activeMode: VALID_MODES.has(parsed.activeMode) ? parsed.activeMode : DEFAULT_WS_DEBUGGER_PREFS.activeMode,
    clientConfig: {
      url: typeof cc.url === 'string' && cc.url.trim()
        ? cc.url.trim()
        : DEFAULT_WS_DEBUGGER_PREFS.clientConfig.url,
      headers: normalizeHeaders(cc.headers),
      protocols: typeof cc.protocols === 'string' ? cc.protocols.slice(0, 1024) : '',
      skipTLS: typeof cc.skipTLS === 'boolean' ? cc.skipTLS : DEFAULT_WS_DEBUGGER_PREFS.clientConfig.skipTLS,
      heartbeatType: VALID_HEARTBEATS.has(cc.heartbeatType) ? cc.heartbeatType : DEFAULT_WS_DEBUGGER_PREFS.clientConfig.heartbeatType,
      heartbeatInterval: Number.isFinite(hbInterval)
        ? Math.min(86400, Math.max(1, Math.round(hbInterval)))
        : DEFAULT_WS_DEBUGGER_PREFS.clientConfig.heartbeatInterval,
      heartbeatText: typeof cc.heartbeatText === 'string'
        ? cc.heartbeatText.slice(0, 1024)
        : DEFAULT_WS_DEBUGGER_PREFS.clientConfig.heartbeatText,
      autoReconnect: typeof cc.autoReconnect === 'boolean' ? cc.autoReconnect : DEFAULT_WS_DEBUGGER_PREFS.clientConfig.autoReconnect,
    },
    clientSend: {
      data: typeof cs.data === 'string'
        ? cs.data.slice(0, MAX_SAVED_WS_DATA_LEN)
        : DEFAULT_WS_DEBUGGER_PREFS.clientSend.data,
      dataType: VALID_DATA_TYPES.has(cs.dataType) ? cs.dataType : DEFAULT_WS_DEBUGGER_PREFS.clientSend.dataType,
      autoClearOnSend: typeof cs.autoClearOnSend === 'boolean'
        ? cs.autoClearOnSend
        : DEFAULT_WS_DEBUGGER_PREFS.clientSend.autoClearOnSend,
      history: normalizeHistory(cs.history),
    },
    serverConfig: {
      host: typeof sc.host === 'string' && sc.host.trim()
        ? sc.host.trim()
        : DEFAULT_WS_DEBUGGER_PREFS.serverConfig.host,
      port: Number.isInteger(serverPort) && serverPort >= 1 && serverPort <= 65535
        ? serverPort
        : DEFAULT_WS_DEBUGGER_PREFS.serverConfig.port,
      path: typeof sc.path === 'string' && sc.path.trim()
        ? (sc.path.trim().startsWith('/') ? sc.path.trim() : `/${sc.path.trim()}`)
        : DEFAULT_WS_DEBUGGER_PREFS.serverConfig.path,
    },
    serverSend: {
      targetClient: typeof ss.targetClient === 'string' && ss.targetClient.trim()
        ? ss.targetClient.trim()
        : DEFAULT_WS_DEBUGGER_PREFS.serverSend.targetClient,
      data: typeof ss.data === 'string'
        ? ss.data.slice(0, MAX_SAVED_WS_DATA_LEN)
        : DEFAULT_WS_DEBUGGER_PREFS.serverSend.data,
      dataType: VALID_DATA_TYPES.has(ss.dataType) ? ss.dataType : DEFAULT_WS_DEBUGGER_PREFS.serverSend.dataType,
      autoClearOnSend: typeof ss.autoClearOnSend === 'boolean'
        ? ss.autoClearOnSend
        : DEFAULT_WS_DEBUGGER_PREFS.serverSend.autoClearOnSend,
    },
    clientLogConfig: normalizeLogConfig(rawClientLc, DEFAULT_WS_DEBUGGER_PREFS.clientLogConfig),
    serverLogConfig: normalizeLogConfig(rawServerLc, DEFAULT_WS_DEBUGGER_PREFS.serverLogConfig),
  }
}

export function loadWebSocketDebuggerPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(WS_DEBUGGER_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_WS_DEBUGGER_PREFS)
    return normalizeWebSocketDebuggerPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_WS_DEBUGGER_PREFS)
  }
}

export function saveWebSocketDebuggerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadWebSocketDebuggerPrefs()
  const merged = {
    ...current,
    ...patch,
    clientConfig: patch.clientConfig ? { ...current.clientConfig, ...patch.clientConfig } : current.clientConfig,
    clientSend: patch.clientSend ? { ...current.clientSend, ...patch.clientSend } : current.clientSend,
    serverConfig: patch.serverConfig ? { ...current.serverConfig, ...patch.serverConfig } : current.serverConfig,
    serverSend: patch.serverSend ? { ...current.serverSend, ...patch.serverSend } : current.serverSend,
    clientLogConfig: patch.clientLogConfig
      ? { ...current.clientLogConfig, ...patch.clientLogConfig }
      : current.clientLogConfig,
    serverLogConfig: patch.serverLogConfig
      ? { ...current.serverLogConfig, ...patch.serverLogConfig }
      : current.serverLogConfig,
  }
  const next = normalizeWebSocketDebuggerPrefs(merged)
  writeStorage('websocket-debugger', WS_DEBUGGER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
