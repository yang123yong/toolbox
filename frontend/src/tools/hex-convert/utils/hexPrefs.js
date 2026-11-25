// hexPrefs.js: hex-convert 工具持久化偏好管理（同步写入 localStorage 与 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const HEX_PREFS_STORAGE_KEY = 'toolbox.hex_convert.prefs_v1'

export const DEFAULT_HEX_PREFS = {
  activeTab: 'bytes',
  endian: 'big',
  numType: 'uint32',
  base64HexFormat: 'space',
  base64Uppercase: true,
  base64UrlSafe: false,
  strEncoding: 'utf8',
  strHexFormat: 'space',
}

/** 读取已持久化的 hex-convert 偏好配置 */
export function loadHexPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(HEX_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_HEX_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_HEX_PREFS }
    return { ...DEFAULT_HEX_PREFS, ...parsed }
  } catch {
    return { ...DEFAULT_HEX_PREFS }
  }
}

/** 局部更新并持久化 hex-convert 偏好配置 */
export function saveHexPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadHexPrefs(), ...patch }
  writeStorage('hex-convert', HEX_PREFS_STORAGE_KEY, JSON.stringify(next))
}
