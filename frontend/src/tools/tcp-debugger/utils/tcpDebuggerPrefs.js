// tcpDebuggerPrefs.js: tcp-debugger 模式切换、客户端/服务端参数及日志流偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const TCP_DEBUGGER_PREFS_STORAGE_KEY = 'toolbox.tcp_debugger.prefs_v1'
export const MAX_SAVED_SEND_TEXT_LEN = 128 * 1024

const LEGACY_KEYS = {
  clientHost: 'toolbox_tcp_client_host',
  clientPort: 'toolbox_tcp_client_port',
  serverHost: 'toolbox_tcp_server_host',
  serverPort: 'toolbox_tcp_server_port',
}

const VALID_MODES = new Set(['client', 'server'])
const VALID_DATA_TYPES = new Set(['text', 'hex'])
const VALID_DISPLAY_FORMATS = new Set(['both', 'text', 'hex'])
const VALID_DIRECTION_FILTERS = new Set(['all', 'rx', 'tx', 'sys'])

export const DEFAULT_TCP_DEBUGGER_PREFS = {
  activeMode: 'client',
  client: {
    host: '127.0.0.1',
    port: 8080,
    dataType: 'text',
    appendCrlf: true,
    sendText: 'Hello TCP Server!',
    autoSendInterval: 1000,
  },
  server: {
    host: '0.0.0.0',
    port: 9000,
    dataType: 'text',
    appendCrlf: true,
    sendText: 'Welcome to TCP Server!',
  },
  clientLogConfig: {
    displayFormat: 'both',
    directionFilter: 'all',
    autoScroll: true,
  },
  serverLogConfig: {
    displayFormat: 'both',
    directionFilter: 'all',
    autoScroll: true,
  },
}

function normalizePort(raw, fallback) {
  const n = Number(raw)
  return Number.isInteger(n) && n >= 1 && n <= 65535 ? n : fallback
}

function normalizeLogConfig(raw, fallback) {
  if (!raw || typeof raw !== 'object') return { ...fallback }
  return {
    displayFormat: VALID_DISPLAY_FORMATS.has(raw.displayFormat) ? raw.displayFormat : fallback.displayFormat,
    directionFilter: VALID_DIRECTION_FILTERS.has(raw.directionFilter) ? raw.directionFilter : fallback.directionFilter,
    autoScroll: typeof raw.autoScroll === 'boolean' ? raw.autoScroll : fallback.autoScroll,
  }
}

export function normalizeTcpDebuggerPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_TCP_DEBUGGER_PREFS)
  }

  const rawClient = parsed.client && typeof parsed.client === 'object' ? parsed.client : {}
  const rawServer = parsed.server && typeof parsed.server === 'object' ? parsed.server : {}
  const rawInterval = Number(rawClient.autoSendInterval)

  return {
    activeMode: VALID_MODES.has(parsed.activeMode) ? parsed.activeMode : DEFAULT_TCP_DEBUGGER_PREFS.activeMode,
    client: {
      host: typeof rawClient.host === 'string' && rawClient.host.trim()
        ? rawClient.host.trim()
        : DEFAULT_TCP_DEBUGGER_PREFS.client.host,
      port: normalizePort(rawClient.port, DEFAULT_TCP_DEBUGGER_PREFS.client.port),
      dataType: VALID_DATA_TYPES.has(rawClient.dataType) ? rawClient.dataType : DEFAULT_TCP_DEBUGGER_PREFS.client.dataType,
      appendCrlf: typeof rawClient.appendCrlf === 'boolean' ? rawClient.appendCrlf : DEFAULT_TCP_DEBUGGER_PREFS.client.appendCrlf,
      sendText: typeof rawClient.sendText === 'string'
        ? rawClient.sendText.slice(0, MAX_SAVED_SEND_TEXT_LEN)
        : DEFAULT_TCP_DEBUGGER_PREFS.client.sendText,
      autoSendInterval: Number.isFinite(rawInterval)
        ? Math.min(3600000, Math.max(100, Math.round(rawInterval)))
        : DEFAULT_TCP_DEBUGGER_PREFS.client.autoSendInterval,
    },
    server: {
      host: typeof rawServer.host === 'string' && rawServer.host.trim()
        ? rawServer.host.trim()
        : DEFAULT_TCP_DEBUGGER_PREFS.server.host,
      port: normalizePort(rawServer.port, DEFAULT_TCP_DEBUGGER_PREFS.server.port),
      dataType: VALID_DATA_TYPES.has(rawServer.dataType) ? rawServer.dataType : DEFAULT_TCP_DEBUGGER_PREFS.server.dataType,
      appendCrlf: typeof rawServer.appendCrlf === 'boolean' ? rawServer.appendCrlf : DEFAULT_TCP_DEBUGGER_PREFS.server.appendCrlf,
      sendText: typeof rawServer.sendText === 'string'
        ? rawServer.sendText.slice(0, MAX_SAVED_SEND_TEXT_LEN)
        : DEFAULT_TCP_DEBUGGER_PREFS.server.sendText,
    },
    clientLogConfig: normalizeLogConfig(parsed.clientLogConfig, DEFAULT_TCP_DEBUGGER_PREFS.clientLogConfig),
    serverLogConfig: normalizeLogConfig(parsed.serverLogConfig, DEFAULT_TCP_DEBUGGER_PREFS.serverLogConfig),
  }
}

function readLegacyHostPort(storage) {
  try {
    return {
      client: {
        host: storage.getItem(LEGACY_KEYS.clientHost) || DEFAULT_TCP_DEBUGGER_PREFS.client.host,
        port: normalizePort(storage.getItem(LEGACY_KEYS.clientPort), DEFAULT_TCP_DEBUGGER_PREFS.client.port),
      },
      server: {
        host: storage.getItem(LEGACY_KEYS.serverHost) || DEFAULT_TCP_DEBUGGER_PREFS.server.host,
        port: normalizePort(storage.getItem(LEGACY_KEYS.serverPort), DEFAULT_TCP_DEBUGGER_PREFS.server.port),
      },
    }
  } catch {
    return null
  }
}

export function loadTcpDebuggerPrefs() {
  const storage = globalThis.localStorage || window.localStorage
  try {
    const raw = storage.getItem(TCP_DEBUGGER_PREFS_STORAGE_KEY)
    if (raw) {
      return normalizeTcpDebuggerPrefs(JSON.parse(raw))
    }
    const migrated = readLegacyHostPort(storage)
    return normalizeTcpDebuggerPrefs(migrated)
  } catch {
    return structuredClone(DEFAULT_TCP_DEBUGGER_PREFS)
  }
}

export function saveTcpDebuggerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadTcpDebuggerPrefs()
  const merged = {
    ...current,
    ...patch,
    client: patch.client ? { ...current.client, ...patch.client } : current.client,
    server: patch.server ? { ...current.server, ...patch.server } : current.server,
    clientLogConfig: patch.clientLogConfig
      ? { ...current.clientLogConfig, ...patch.clientLogConfig }
      : current.clientLogConfig,
    serverLogConfig: patch.serverLogConfig
      ? { ...current.serverLogConfig, ...patch.serverLogConfig }
      : current.serverLogConfig,
  }
  const next = normalizeTcpDebuggerPrefs(merged)
  writeStorage('tcp-debugger', TCP_DEBUGGER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
