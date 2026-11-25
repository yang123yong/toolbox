// lanIpScanPrefs.js: lan-ip-scan 扫描参数与视图偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const LAN_IP_SCAN_PREFS_STORAGE_KEY = 'toolbox.lan_ip_scan.prefs_v1'

export const VALID_LAN_VIEW_MODES = ['grid', 'list']

export const DEFAULT_LAN_IP_SCAN_PREFS = {
  prefix: '',
  viewMode: 'grid',
  intervalSec: 5,
  singleStartPort: 1,
  singleEndPort: 65535,
  singlePortsList: '80, 443',
  tcpTimeoutMs: 50,
  rangePorts: '25, 80, 443',
}

function clampInt(val, min, max, fallback) {
  const n = Number(val)
  if (!Number.isFinite(n)) return fallback
  const r = Math.trunc(n)
  if (r < min || r > max) return fallback
  return r
}

export function normalizeLanIpScanPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_LAN_IP_SCAN_PREFS }
  }
  const interval = Number(parsed.intervalSec)
  const startPort = clampInt(parsed.singleStartPort, 1, 65535, DEFAULT_LAN_IP_SCAN_PREFS.singleStartPort)
  const endPort = clampInt(parsed.singleEndPort, 1, 65535, DEFAULT_LAN_IP_SCAN_PREFS.singleEndPort)
  return {
    prefix: typeof parsed.prefix === 'string' ? parsed.prefix.replace(/\.+$/, '').trim() : '',
    viewMode: VALID_LAN_VIEW_MODES.includes(parsed.viewMode) ? parsed.viewMode : 'grid',
    intervalSec: Number.isFinite(interval) && interval >= 0.1 && interval <= 3600 ? interval : 5,
    singleStartPort: startPort,
    singleEndPort: endPort,
    singlePortsList: typeof parsed.singlePortsList === 'string' && parsed.singlePortsList.trim()
      ? parsed.singlePortsList
      : DEFAULT_LAN_IP_SCAN_PREFS.singlePortsList,
    tcpTimeoutMs: clampInt(parsed.tcpTimeoutMs, 10, 10000, DEFAULT_LAN_IP_SCAN_PREFS.tcpTimeoutMs),
    rangePorts: typeof parsed.rangePorts === 'string' && parsed.rangePorts.trim()
      ? parsed.rangePorts
      : DEFAULT_LAN_IP_SCAN_PREFS.rangePorts,
  }
}

export function loadLanIpScanPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(LAN_IP_SCAN_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_LAN_IP_SCAN_PREFS }
    return normalizeLanIpScanPrefs(JSON.parse(raw))
  } catch {
    return { ...DEFAULT_LAN_IP_SCAN_PREFS }
  }
}

export function saveLanIpScanPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeLanIpScanPrefs({ ...loadLanIpScanPrefs(), ...patch })
  writeStorage('lan-ip-scan', LAN_IP_SCAN_PREFS_STORAGE_KEY, JSON.stringify(next))
}
