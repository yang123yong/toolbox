// staticServerPrefs.js: static-server 配置偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const STATIC_SERVER_PREFS_STORAGE_KEY = 'toolbox.static_server.prefs_v1'

export const DEFAULT_STATIC_SERVER_PREFS = {
  dir: '',
  port: 8080,
  enableCors: true,
  enableDirList: true,
  enableSpa: false,
  autoScroll: true,
}

export function loadStaticServerPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(STATIC_SERVER_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_STATIC_SERVER_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_STATIC_SERVER_PREFS }
    const portNum = Number(parsed.port)
    return {
      dir: typeof parsed.dir === 'string' ? parsed.dir : '',
      port: Number.isInteger(portNum) && portNum >= 1 && portNum <= 65535 ? portNum : 8080,
      enableCors: typeof parsed.enableCors === 'boolean' ? parsed.enableCors : true,
      enableDirList: typeof parsed.enableDirList === 'boolean' ? parsed.enableDirList : true,
      enableSpa: Boolean(parsed.enableSpa),
      autoScroll: typeof parsed.autoScroll === 'boolean' ? parsed.autoScroll : true,
    }
  } catch {
    return { ...DEFAULT_STATIC_SERVER_PREFS }
  }
}

export function saveStaticServerPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadStaticServerPrefs(), ...patch }
  writeStorage('static-server', STATIC_SERVER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
