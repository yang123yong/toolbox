// httpClientPrefs.js: http-client 侧边栏与请求/响应视图标签页偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const HTTP_CLIENT_PREFS_STORAGE_KEY = 'toolbox.http_client.prefs_v1'

const VALID_SIDEBAR_TABS = new Set(['tree', 'history'])
const VALID_REQ_TABS = new Set(['params', 'body', 'headers', 'auth', 'settings'])
const VALID_RESP_TABS = new Set(['body', 'headers', 'cookies', 'timeline'])
const VALID_BODY_VIEWS = new Set(['pretty', 'raw', 'preview'])

export const DEFAULT_HTTP_CLIENT_PREFS = {
  sidebarTab: 'tree',
  activeReqTab: 'params',
  responseTab: 'body',
  responseBodyView: 'pretty',
}

export function normalizeHttpClientPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_HTTP_CLIENT_PREFS }
  }
  return {
    sidebarTab: VALID_SIDEBAR_TABS.has(parsed.sidebarTab) ? parsed.sidebarTab : DEFAULT_HTTP_CLIENT_PREFS.sidebarTab,
    activeReqTab: VALID_REQ_TABS.has(parsed.activeReqTab) ? parsed.activeReqTab : DEFAULT_HTTP_CLIENT_PREFS.activeReqTab,
    responseTab: VALID_RESP_TABS.has(parsed.responseTab) ? parsed.responseTab : DEFAULT_HTTP_CLIENT_PREFS.responseTab,
    responseBodyView: VALID_BODY_VIEWS.has(parsed.responseBodyView) ? parsed.responseBodyView : DEFAULT_HTTP_CLIENT_PREFS.responseBodyView,
  }
}

export function loadHttpClientPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(HTTP_CLIENT_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_HTTP_CLIENT_PREFS }
    return normalizeHttpClientPrefs(JSON.parse(raw))
  } catch {
    return { ...DEFAULT_HTTP_CLIENT_PREFS }
  }
}

export function saveHttpClientPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeHttpClientPrefs({ ...loadHttpClientPrefs(), ...patch })
  writeStorage('http-client', HTTP_CLIENT_PREFS_STORAGE_KEY, JSON.stringify(next))
}
