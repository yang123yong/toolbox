// mqttClientPrefs.js: mqtt-client 连接配置、发布草稿及消息过滤偏好持久化（不存储密码明文，写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const MQTT_CLIENT_PREFS_STORAGE_KEY = 'toolbox.mqtt_client.prefs_v1'
export const MAX_SAVED_MQTT_PAYLOAD_LEN = 128 * 1024

const VALID_PROTOCOLS = new Set(['tcp', 'ssl', 'ws', 'wss'])
const VALID_FORMATS = new Set(['json', 'text', 'hex'])
const VALID_FILTER_DIRS = new Set(['all', 'rx', 'tx'])

export const DEFAULT_MQTT_PUBLISH_PAYLOAD = '{\n  "msg": "Hello MQTT Broker!"\n}'

export const DEFAULT_MQTT_CLIENT_PREFS = {
  connConfig: {
    broker: 'broker.emqx.io',
    port: 1883,
    protocol: 'tcp',
    clientId: '',
    username: '',
    keepAlive: 60,
    cleanSession: true,
    autoReconnect: true,
    tlsInsecure: false,
    willEnabled: false,
    willTopic: 'status/offline',
    willQoS: 0,
    willRetain: false,
    willPayload: '{"status":"unexpected_disconnect"}',
    showAdvancedConfig: false,
  },
  publish: {
    topic: 'test/topic',
    qos: 0,
    retained: false,
    format: 'json',
    payload: DEFAULT_MQTT_PUBLISH_PAYLOAD,
    intervalMs: 2000,
    repeatCount: 10,
  },
  messages: {
    filterDirection: 'all',
    filterTopic: '',
    filterKeyword: '',
    autoScroll: true,
  },
}

function normalizeQoS(raw, fallback = 0) {
  const n = Number(raw)
  return n === 0 || n === 1 || n === 2 ? n : fallback
}

export function normalizeMqttClientPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_MQTT_CLIENT_PREFS)
  }

  const cc = parsed.connConfig && typeof parsed.connConfig === 'object' ? parsed.connConfig : {}
  const pub = parsed.publish && typeof parsed.publish === 'object' ? parsed.publish : {}
  const msg = parsed.messages && typeof parsed.messages === 'object' ? parsed.messages : {}

  const port = Number(cc.port)
  const keepAlive = Number(cc.keepAlive)
  const intervalMs = Number(pub.intervalMs)
  const repeatCount = Number(pub.repeatCount)

  return {
    connConfig: {
      broker: typeof cc.broker === 'string' && cc.broker.trim()
        ? cc.broker.trim()
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.broker,
      port: Number.isInteger(port) && port >= 1 && port <= 65535
        ? port
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.port,
      protocol: VALID_PROTOCOLS.has(cc.protocol)
        ? cc.protocol
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.protocol,
      clientId: typeof cc.clientId === 'string' ? cc.clientId.trim().slice(0, 128) : '',
      username: typeof cc.username === 'string' ? cc.username.slice(0, 256) : '',
      keepAlive: Number.isFinite(keepAlive)
        ? Math.min(65535, Math.max(5, Math.round(keepAlive)))
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.keepAlive,
      cleanSession: typeof cc.cleanSession === 'boolean'
        ? cc.cleanSession
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.cleanSession,
      autoReconnect: typeof cc.autoReconnect === 'boolean'
        ? cc.autoReconnect
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.autoReconnect,
      tlsInsecure: typeof cc.tlsInsecure === 'boolean'
        ? cc.tlsInsecure
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.tlsInsecure,
      willEnabled: typeof cc.willEnabled === 'boolean'
        ? cc.willEnabled
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.willEnabled,
      willTopic: typeof cc.willTopic === 'string' && cc.willTopic.trim()
        ? cc.willTopic.trim().slice(0, 512)
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.willTopic,
      willQoS: normalizeQoS(cc.willQoS, DEFAULT_MQTT_CLIENT_PREFS.connConfig.willQoS),
      willRetain: typeof cc.willRetain === 'boolean'
        ? cc.willRetain
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.willRetain,
      willPayload: typeof cc.willPayload === 'string'
        ? cc.willPayload.slice(0, 4096)
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.willPayload,
      showAdvancedConfig: typeof cc.showAdvancedConfig === 'boolean'
        ? cc.showAdvancedConfig
        : DEFAULT_MQTT_CLIENT_PREFS.connConfig.showAdvancedConfig,
    },
    publish: {
      topic: typeof pub.topic === 'string' && pub.topic.trim()
        ? pub.topic.trim().slice(0, 512)
        : DEFAULT_MQTT_CLIENT_PREFS.publish.topic,
      qos: normalizeQoS(pub.qos, DEFAULT_MQTT_CLIENT_PREFS.publish.qos),
      retained: typeof pub.retained === 'boolean'
        ? pub.retained
        : DEFAULT_MQTT_CLIENT_PREFS.publish.retained,
      format: VALID_FORMATS.has(pub.format)
        ? pub.format
        : DEFAULT_MQTT_CLIENT_PREFS.publish.format,
      payload: typeof pub.payload === 'string'
        ? pub.payload.slice(0, MAX_SAVED_MQTT_PAYLOAD_LEN)
        : DEFAULT_MQTT_CLIENT_PREFS.publish.payload,
      intervalMs: Number.isFinite(intervalMs)
        ? Math.min(3600000, Math.max(200, Math.round(intervalMs)))
        : DEFAULT_MQTT_CLIENT_PREFS.publish.intervalMs,
      repeatCount: Number.isFinite(repeatCount)
        ? Math.min(100000, Math.max(0, Math.round(repeatCount)))
        : DEFAULT_MQTT_CLIENT_PREFS.publish.repeatCount,
    },
    messages: {
      filterDirection: VALID_FILTER_DIRS.has(msg.filterDirection)
        ? msg.filterDirection
        : DEFAULT_MQTT_CLIENT_PREFS.messages.filterDirection,
      filterTopic: typeof msg.filterTopic === 'string' ? msg.filterTopic.slice(0, 512) : '',
      filterKeyword: typeof msg.filterKeyword === 'string' ? msg.filterKeyword.slice(0, 256) : '',
      autoScroll: typeof msg.autoScroll === 'boolean'
        ? msg.autoScroll
        : DEFAULT_MQTT_CLIENT_PREFS.messages.autoScroll,
    },
  }
}

export function loadMqttClientPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(MQTT_CLIENT_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_MQTT_CLIENT_PREFS)
    return normalizeMqttClientPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_MQTT_CLIENT_PREFS)
  }
}

export function saveMqttClientPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadMqttClientPrefs()
  const merged = {
    ...current,
    ...patch,
    connConfig: patch.connConfig ? { ...current.connConfig, ...patch.connConfig } : current.connConfig,
    publish: patch.publish ? { ...current.publish, ...patch.publish } : current.publish,
    messages: patch.messages ? { ...current.messages, ...patch.messages } : current.messages,
  }
  const next = normalizeMqttClientPrefs(merged)
  writeStorage('mqtt-client', MQTT_CLIENT_PREFS_STORAGE_KEY, JSON.stringify(next))
}
