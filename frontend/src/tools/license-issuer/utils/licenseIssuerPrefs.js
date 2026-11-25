// licenseIssuerPrefs.js: license-issuer 非敏感表单偏好持久化（写入 toolbox.db）与本地日期格式化
import { writeStorage } from '../../../utils/storage.js'

export const LICENSE_ISSUER_PREFS_STORAGE_KEY = 'toolbox.license_issuer.prefs_v1'

const VALID_TIERS = ['enterprise', 'standard', 'pro', 'trial']

export const DEFAULT_LICENSE_ISSUER_PREFS = {
  tier: 'enterprise',
  isPermanent: true,
  days: 365,
  maxVersion: '*',
  keyMode: 'builtin',
}

export function loadLicenseIssuerPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(LICENSE_ISSUER_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_LICENSE_ISSUER_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_LICENSE_ISSUER_PREFS }
    const days = Number(parsed.days)
    return {
      tier: VALID_TIERS.includes(parsed.tier) ? parsed.tier : DEFAULT_LICENSE_ISSUER_PREFS.tier,
      isPermanent:
        typeof parsed.isPermanent === 'boolean'
          ? parsed.isPermanent
          : DEFAULT_LICENSE_ISSUER_PREFS.isPermanent,
      days: Number.isFinite(days) && days >= 1 && days <= 3650 ? Math.round(days) : 365,
      maxVersion:
        typeof parsed.maxVersion === 'string' && parsed.maxVersion.trim()
          ? parsed.maxVersion.trim()
          : '*',
      keyMode: parsed.keyMode === 'custom' ? 'custom' : 'builtin',
    }
  } catch {
    return { ...DEFAULT_LICENSE_ISSUER_PREFS }
  }
}

export function saveLicenseIssuerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadLicenseIssuerPrefs(), ...patch }
  writeStorage('license-issuer', LICENSE_ISSUER_PREFS_STORAGE_KEY, JSON.stringify(next))
}

export function formatLocalExpireDate(daysInput, now = new Date()) {
  const days = Math.max(1, Math.min(3650, Math.round(Number(daysInput) || 365)))
  const target = new Date(now.getTime())
  target.setDate(target.getDate() + days)
  const y = target.getFullYear()
  const m = String(target.getMonth() + 1).padStart(2, '0')
  const d = String(target.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}
