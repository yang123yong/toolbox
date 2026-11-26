// pingTracePrefs.js: ping-trace 常用诊断参数持久化（写入 toolbox.db）与 CSV 安全工具
import { writeStorage } from '../../../utils/storage.js'

export const PING_TRACE_PREFS_STORAGE_KEY = 'toolbox.ping_trace.prefs_v1'

export const VALID_ACTIVE_TABS = ['ping', 'trace']
export const VALID_PROTOCOLS = ['icmp', 'tcp']
export const VALID_PING_INTERVALS = [500, 1000, 2000, 3000]
export const VALID_TIMEOUT_MS = [800, 1200, 2000, 3000]

export const DEFAULT_PING_TRACE_PREFS = {
  activeTab: 'ping',
  targetHost: '223.5.5.5',
  protocol: 'icmp',
  tcpPort: 80,
  pingInterval: 1000,
  timeoutMs: 1200,
  packetSize: 32,
  maxHops: 30,
}

function clampInt(val, min, max, fallback) {
  const n = Number(val)
  if (!Number.isFinite(n)) return fallback
  const r = Math.trunc(n)
  if (r < min || r > max) return fallback
  return r
}

export function normalizePingTracePrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_PING_TRACE_PREFS }
  }
  const interval = Number(parsed.pingInterval)
  const timeout = Number(parsed.timeoutMs)
  return {
    activeTab: VALID_ACTIVE_TABS.includes(parsed.activeTab) ? parsed.activeTab : DEFAULT_PING_TRACE_PREFS.activeTab,
    targetHost: typeof parsed.targetHost === 'string' && parsed.targetHost.trim()
      ? parsed.targetHost.trim()
      : DEFAULT_PING_TRACE_PREFS.targetHost,
    protocol: VALID_PROTOCOLS.includes(parsed.protocol) ? parsed.protocol : DEFAULT_PING_TRACE_PREFS.protocol,
    tcpPort: clampInt(parsed.tcpPort, 1, 65535, DEFAULT_PING_TRACE_PREFS.tcpPort),
    pingInterval: VALID_PING_INTERVALS.includes(interval) ? interval : DEFAULT_PING_TRACE_PREFS.pingInterval,
    timeoutMs: VALID_TIMEOUT_MS.includes(timeout) ? timeout : DEFAULT_PING_TRACE_PREFS.timeoutMs,
    packetSize: clampInt(parsed.packetSize, 1, 1472, DEFAULT_PING_TRACE_PREFS.packetSize),
    maxHops: clampInt(parsed.maxHops, 1, 64, DEFAULT_PING_TRACE_PREFS.maxHops),
  }
}

export function loadPingTracePrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(PING_TRACE_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_PING_TRACE_PREFS }
    return normalizePingTracePrefs(JSON.parse(raw))
  } catch {
    return { ...DEFAULT_PING_TRACE_PREFS }
  }
}

export function savePingTracePrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizePingTracePrefs({ ...loadPingTracePrefs(), ...patch })
  writeStorage('ping-trace', PING_TRACE_PREFS_STORAGE_KEY, JSON.stringify(next))
}

export function formatCsvCell(raw) {
  let str = String(raw ?? '')
  const trimmed = str.trim()
  if (trimmed && trimmed !== '-' && /^[=+\-@\t\r]/.test(trimmed)) {
    str = `'${str}`
  }
  return `"${str.replace(/"/g, '""')}"`
}

export function safeFilenamePart(raw, fallback = 'target') {
  const cleaned = String(raw ?? '')
    .trim()
    .replace(/[<>:"/\\|?*\x00-\x1f\s]+/g, '_')
    .replace(/^_+|_+$/g, '')
  return cleaned || fallback
}
