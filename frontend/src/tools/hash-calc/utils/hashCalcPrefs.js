// hashCalcPrefs.js: hash-calc 偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const HASH_CALC_PREFS_STORAGE_KEY = 'toolbox.hash_calc.prefs_v1'

export const VALID_SALT_MODES = ['none', 'prefix', 'suffix', 'hmac']

export const DEFAULT_HASH_CALC_PREFS = {
  activeTab: 'text',
  isUppercase: false,
  saltPos: 'none',
}

export function loadHashCalcPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(HASH_CALC_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_HASH_CALC_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_HASH_CALC_PREFS }
    return {
      activeTab: parsed.activeTab === 'file' ? 'file' : 'text',
      isUppercase: Boolean(parsed.isUppercase),
      saltPos: VALID_SALT_MODES.includes(parsed.saltPos) ? parsed.saltPos : 'none',
    }
  } catch {
    return { ...DEFAULT_HASH_CALC_PREFS }
  }
}

export function saveHashCalcPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadHashCalcPrefs(), ...patch }
  writeStorage('hash-calc', HASH_CALC_PREFS_STORAGE_KEY, JSON.stringify(next))
}
