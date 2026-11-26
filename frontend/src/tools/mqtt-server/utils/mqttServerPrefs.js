// mqttServerPrefs.js: mqtt-server 监听配置、发布草稿与抓包过滤偏好持久化（不存储密码明文，写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const MQTT_SERVER_PREFS_STORAGE_KEY = 'toolbox.mqtt_server.prefs_v1'
export const MAX_SAVED_SERVER_PAYLOAD_LEN = 128 * 1024

const VALID_TYPE_FILTERS = new Set(['all', 'publish', 'lifecycle', 'sub'])
const VALID_FORMAT_MODES = new Set(['utf8', 'json', 'hex'])
const VALID_PUB_FORMATS = new Set(['text', 'json', 'hex'])

export const DEFAULT_MQTT_SERVER_PREFS = {
  serverConfig: {
    host: '0.0.0.0',
    port: 1883,
    enableWs: true,
    wsPort: 8083,
    allowAnonymous: true,
    authUser: 'admin',
  },
  publish: {
    topic: 'test/topic',
    qos: 0,
    retained: false,
    format: 'text',
    payload: '{"msg": "hello from server"}',
  },
  clientsSearch: '',
  messages: {
    searchQuery: '',
    typeFilter: 'all',
    formatMode: 'utf8',
    autoScroll: true,
  },
}

function normalizePort(raw, fallback) {
  const n = Number(raw)
  return Number.isInteger(n) && n >= 1 && n <= 65535 ? n : fallback
}

function normalizeQoS(raw, fallback = 0) {
  const n = Number(raw)
  return n === 0 || n === 1 || n === 2 ? n : fallback
}

export function normalizeMqttServerPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_MQTT_SERVER_PREFS)
  }

  const sc = parsed.serverConfig && typeof parsed.serverConfig === 'object' ? parsed.serverConfig : {}
  const pub = parsed.publish && typeof parsed.publish === 'object' ? parsed.publish : {}
  const msg = parsed.messages && typeof parsed.messages === 'object' ? parsed.messages : {}

  return {
    serverConfig: {
      host: typeof sc.host === 'string' && sc.host.trim()
        ? sc.host.trim()
        : DEFAULT_MQTT_SERVER_PREFS.serverConfig.host,
      port: normalizePort(sc.port, DEFAULT_MQTT_SERVER_PREFS.serverConfig.port),
      enableWs: typeof sc.enableWs === 'boolean' ? sc.enableWs : DEFAULT_MQTT_SERVER_PREFS.serverConfig.enableWs,
      wsPort: normalizePort(sc.wsPort, DEFAULT_MQTT_SERVER_PREFS.serverConfig.wsPort),
      allowAnonymous: typeof sc.allowAnonymous === 'boolean'
        ? sc.allowAnonymous
        : DEFAULT_MQTT_SERVER_PREFS.serverConfig.allowAnonymous,
      authUser: typeof sc.authUser === 'string'
        ? sc.authUser.slice(0, 128)
        : DEFAULT_MQTT_SERVER_PREFS.serverConfig.authUser,
    },
    publish: {
      topic: typeof pub.topic === 'string' && pub.topic.trim()
        ? pub.topic.trim().slice(0, 512)
        : DEFAULT_MQTT_SERVER_PREFS.publish.topic,
      qos: normalizeQoS(pub.qos, DEFAULT_MQTT_SERVER_PREFS.publish.qos),
      retained: typeof pub.retained === 'boolean' ? pub.retained : DEFAULT_MQTT_SERVER_PREFS.publish.retained,
      format: VALID_PUB_FORMATS.has(pub.format) ? pub.format : DEFAULT_MQTT_SERVER_PREFS.publish.format,
      payload: typeof pub.payload === 'string'
        ? pub.payload.slice(0, MAX_SAVED_SERVER_PAYLOAD_LEN)
        : DEFAULT_MQTT_SERVER_PREFS.publish.payload,
    },
    clientsSearch: typeof parsed.clientsSearch === 'string' ? parsed.clientsSearch.slice(0, 256) : '',
    messages: {
      searchQuery: typeof msg.searchQuery === 'string' ? msg.searchQuery.slice(0, 256) : '',
      typeFilter: VALID_TYPE_FILTERS.has(msg.typeFilter)
        ? msg.typeFilter
        : DEFAULT_MQTT_SERVER_PREFS.messages.typeFilter,
      formatMode: VALID_FORMAT_MODES.has(msg.formatMode)
        ? msg.formatMode
        : DEFAULT_MQTT_SERVER_PREFS.messages.formatMode,
      autoScroll: typeof msg.autoScroll === 'boolean'
        ? msg.autoScroll
        : DEFAULT_MQTT_SERVER_PREFS.messages.autoScroll,
    },
  }
}

export function loadMqttServerPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(MQTT_SERVER_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_MQTT_SERVER_PREFS)
    return normalizeMqttServerPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_MQTT_SERVER_PREFS)
  }
}

export function saveMqttServerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadMqttServerPrefs()
  const merged = {
    ...current,
    ...patch,
    serverConfig: patch.serverConfig ? { ...current.serverConfig, ...patch.serverConfig } : current.serverConfig,
    publish: patch.publish ? { ...current.publish, ...patch.publish } : current.publish,
    messages: patch.messages ? { ...current.messages, ...patch.messages } : current.messages,
  }
  const next = normalizeMqttServerPrefs(merged)
  writeStorage('mqtt-server', MQTT_SERVER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
