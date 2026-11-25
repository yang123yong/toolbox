// webBrowserPrefs.js: web-browser 偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const WEB_BROWSER_PREFS_STORAGE_KEY = 'toolbox.web_browser.prefs_v1'

const VALID_ENGINES = ['bing', 'baidu', 'google']

export const DEFAULT_WEB_BROWSER_PREFS = {
  searchEngine: 'bing',
  useProxy: true,
}

export function loadWebBrowserPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(WEB_BROWSER_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_WEB_BROWSER_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_WEB_BROWSER_PREFS }
    return {
      searchEngine: VALID_ENGINES.includes(parsed.searchEngine) ? parsed.searchEngine : 'bing',
      useProxy: typeof parsed.useProxy === 'boolean' ? parsed.useProxy : true,
    }
  } catch {
    return { ...DEFAULT_WEB_BROWSER_PREFS }
  }
}

export function saveWebBrowserPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadWebBrowserPrefs(), ...patch }
  writeStorage('web-browser', WEB_BROWSER_PREFS_STORAGE_KEY, JSON.stringify(next))
}
