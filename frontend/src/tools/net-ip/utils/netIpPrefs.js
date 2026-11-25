// netIpPrefs.js: net-ip 输入历史与模式偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const NET_IP_PREFS_STORAGE_KEY = 'toolbox.net_ip.prefs_v1'

export const VALID_IPCONFIG_MODES = ['basic', 'all']
export const VALID_PING_COUNTS = [1, 4, 8, 10]

export const DEFAULT_NET_IP_PREFS = {
  ipconfigMode: 'basic',
  ipv4: '192.168.1.3',
  long: '3232235779',
  pingHost: '',
  pingCount: 4,
  domain: '',
  whoisTarget: '',
}

export function normalizeNetIpPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_NET_IP_PREFS }
  }
  const pingCount = Number(parsed.pingCount)
  return {
    ipconfigMode: VALID_IPCONFIG_MODES.includes(parsed.ipconfigMode)
      ? parsed.ipconfigMode
      : DEFAULT_NET_IP_PREFS.ipconfigMode,
    ipv4: typeof parsed.ipv4 === 'string' && parsed.ipv4 ? parsed.ipv4 : DEFAULT_NET_IP_PREFS.ipv4,
    long: typeof parsed.long === 'string' && parsed.long ? parsed.long : DEFAULT_NET_IP_PREFS.long,
    pingHost: typeof parsed.pingHost === 'string' ? parsed.pingHost : DEFAULT_NET_IP_PREFS.pingHost,
    pingCount: VALID_PING_COUNTS.includes(pingCount) ? pingCount : DEFAULT_NET_IP_PREFS.pingCount,
    domain: typeof parsed.domain === 'string' ? parsed.domain : DEFAULT_NET_IP_PREFS.domain,
    whoisTarget: typeof parsed.whoisTarget === 'string' ? parsed.whoisTarget : DEFAULT_NET_IP_PREFS.whoisTarget,
  }
}

export function loadNetIpPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(NET_IP_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_NET_IP_PREFS }
    return normalizeNetIpPrefs(JSON.parse(raw))
  } catch {
    return { ...DEFAULT_NET_IP_PREFS }
  }
}

export function saveNetIpPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeNetIpPrefs({ ...loadNetIpPrefs(), ...patch })
  writeStorage('net-ip', NET_IP_PREFS_STORAGE_KEY, JSON.stringify(next))
}
