import { writeStorage } from '../../../utils/storage.js'
// useBrowserModes.js 提供内嵌浏览器的常用视图模式控制（深色网页、移动端 UA 与菜单状态）
import { reactive } from 'vue'

export const STORAGE_KEY_FORCE_DARK = 'toolbox_webbrowser_force_dark'
export const STORAGE_KEY_MOBILE_MODE = 'toolbox_webbrowser_mobile_mode'

export function useBrowserModes({ onSyncDark, onRefreshCurrent }) {
  function loadForceDark() {
    try {
      return localStorage.getItem(STORAGE_KEY_FORCE_DARK) === 'true'
    } catch {
      return false
    }
  }

  function loadMobileMode() {
    try {
      return localStorage.getItem(STORAGE_KEY_MOBILE_MODE) === 'true'
    } catch {
      return false
    }
  }

  const modeState = reactive({
    forceDark: loadForceDark(),
    isMobileMode: loadMobileMode(),
    showMoreMenu: false,
  })

  function toggleForceDark() {
    modeState.forceDark = !modeState.forceDark
    try {
      writeStorage('web-browser', STORAGE_KEY_FORCE_DARK, modeState.forceDark ? 'true' : 'false')
    } catch {}
    if (typeof onSyncDark === 'function') {
      onSyncDark()
    }
  }

  function toggleMobileMode() {
    modeState.isMobileMode = !modeState.isMobileMode
    try {
      writeStorage('web-browser', STORAGE_KEY_MOBILE_MODE, modeState.isMobileMode ? 'true' : 'false')
    } catch {}
    if (typeof onRefreshCurrent === 'function') {
      onRefreshCurrent()
    }
  }

  function toggleMoreMenu() {
    modeState.showMoreMenu = !modeState.showMoreMenu
  }

  return {
    modeState,
    toggleForceDark,
    toggleMobileMode,
    toggleMoreMenu,
  }
}
