import { useToolFeedback, errorMessage, recordToolError } from '../composables/toolFeedback.js'
import { useToast } from '../composables/useToast.js'

export const SECURE_KEYS = new Set(['toolbox.ssh.hosts_v1', 'toolbox_database_bookmarks', 'toolbox_redis_bookmarks'])
const pending = new Map()
const local = () => globalThis.localStorage || window.localStorage
const api = () => globalThis.window?.go?.main?.App

export async function readProfiles(key, fallback = []) {
  const raw = local().getItem(key)
  if (!raw) {
    // Recover a protected write whose renderer reference could not be persisted.
    if (api()?.LoadSecureProfiles) {
      const recovered = JSON.parse(await api().LoadSecureProfiles(key))
      if (!Array.isArray(recovered)) throw new Error('连接配置格式无效')
      if (recovered.length) return recovered
    }
    return fallback
  }
  const value = JSON.parse(raw)
  if (value?.secureRef === key) {
    if (!api()?.LoadSecureProfiles) throw new Error('请在桌面应用中读取已保护的连接配置')
    const profiles = JSON.parse(await api().LoadSecureProfiles(key))
    if (!Array.isArray(profiles)) throw new Error('连接配置格式无效')
    return profiles
  }
  if (!Array.isArray(value)) throw new Error('连接配置格式无效')
  // Old plaintext remains untouched until the protected file is successfully written.
  if (api()?.SaveSecureProfiles) await saveProfiles('settings', key, value)
  return value
}

export function saveProfiles(toolId, key, profiles) {
  const snapshot = JSON.stringify(profiles)
  const count = profiles.length
  const state = useToolFeedback(toolId)
  state.saveState = 'saving'
  const task = (pending.get(key) || Promise.resolve()).catch(() => {}).then(async () => {
    if (!api()?.SaveSecureProfiles) throw new Error('当前预览无法安全保存连接凭据，请在桌面应用中保存')
    await api().SaveSecureProfiles(key, snapshot)
    // Only an opaque reference enters renderer storage, never the credentials.
    local().setItem(key, JSON.stringify({version: 1, secureRef: key, count}))
  })
  pending.set(key, task)
  return task.then(() => {
    if (pending.get(key) === task) { state.saveState = 'saved'; state.saveError = ''; pending.delete(key) }
    return true
  }, error => {
    state.saveState = 'error'
    state.saveError = `保存失败：${errorMessage(error)}`
    recordToolError(toolId, 'save-profiles', error)
    useToast().showToast(state.saveError, 'error', 6000)
    throw error
  })
}

export function stripCredentials(profiles) {
  return profiles.map(profile => {
    const clean = {...profile}
    for (const field of ['password', 'privateKey', 'passphrase', 'token', 'credentialRef']) delete clean[field]
    return clean
  })
}
