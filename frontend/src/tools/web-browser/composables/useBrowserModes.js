import { writeStorage } from '../../../utils/storage.js'
// useBrowserModes.js 提供内嵌浏览器的模式控制：深色模式、小屏模式、透明度隐身、沉浸全屏及老板键
import { onUnmounted, reactive } from 'vue'

export const STORAGE_KEY_FORCE_DARK = 'toolbox_webbrowser_force_dark'
export const STORAGE_KEY_MOBILE_MODE = 'toolbox_webbrowser_mobile_mode'
export const STORAGE_KEY_HIDE_SCROLLBAR = 'toolbox_webbrowser_hide_scrollbar'

export function useBrowserModes({ isStandalone, onSyncDark, onSyncScrollbar, onRefreshCurrent }) {
  function loadForceDark() {
    try {
      return localStorage.getItem(STORAGE_KEY_FORCE_DARK) === 'true'
    } catch (e) {
      return false
    }
  }

  function loadHideScrollbar() {
    try {
      return localStorage.getItem(STORAGE_KEY_HIDE_SCROLLBAR) === 'true'
    } catch (e) {
      return false
    }
  }

  function loadMobileMode() {
    try {
      const saved = localStorage.getItem(STORAGE_KEY_MOBILE_MODE)
      if (saved !== null) {
        return saved === 'true'
      }
    } catch (e) {}
    return isStandalone.value || (typeof window !== 'undefined' && window.innerWidth < 680)
  }

  const modeState = reactive({
    forceDark: loadForceDark(),
    isMobileMode: loadMobileMode(),
    hideScrollbar: loadHideScrollbar(),
    opacity: 100,
    showOpacitySlider: false,
    showMoreMenu: false,
    isBossMode: false,
    isImmersive: false,
    hideHeaderCard: true,
    autoRefreshInterval: 0,
    autoRefreshCountdown: 0,
  })

  let autoRefreshTimer = null
  let countdownTimer = null

  // 切换深色模式
  function toggleForceDark() {
    modeState.forceDark = !modeState.forceDark
    try {
      writeStorage('web-browser', STORAGE_KEY_FORCE_DARK, modeState.forceDark ? 'true' : 'false')
    } catch (e) {}
    if (typeof onSyncDark === 'function') {
      onSyncDark()
    }
  }

  // 切换小屏/宽屏模式
  function toggleMobileMode() {
    modeState.isMobileMode = !modeState.isMobileMode
    try {
      writeStorage('web-browser', STORAGE_KEY_MOBILE_MODE, modeState.isMobileMode ? 'true' : 'false')
    } catch (e) {}
    if (typeof onRefreshCurrent === 'function') {
      onRefreshCurrent()
    }
  }

  // 切换滚动条显示/隐藏
  function toggleHideScrollbar() {
    modeState.hideScrollbar = !modeState.hideScrollbar
    try {
      writeStorage('web-browser', STORAGE_KEY_HIDE_SCROLLBAR, modeState.hideScrollbar ? 'true' : 'false')
    } catch (e) {}
    if (typeof onSyncScrollbar === 'function') {
      onSyncScrollbar()
    }
  }

  // 切换更多菜单
  function toggleMoreMenu() {
    modeState.showMoreMenu = !modeState.showMoreMenu
  }

  // 切换沉浸模式
  function toggleImmersive() {
    modeState.isImmersive = !modeState.isImmersive
  }

  // 切换老板键伪装模式
  function toggleBossMode() {
    modeState.isBossMode = !modeState.isBossMode
  }

  // 自动刷新处理
  function handleAutoRefreshChange(e) {
    const seconds = Number(e.target.value)
    modeState.autoRefreshInterval = seconds
    modeState.autoRefreshCountdown = seconds

    if (autoRefreshTimer) {
      clearInterval(autoRefreshTimer)
      autoRefreshTimer = null
    }
    if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }

    if (seconds > 0) {
      countdownTimer = setInterval(() => {
        if (modeState.autoRefreshCountdown > 1) {
          modeState.autoRefreshCountdown--
        } else {
          modeState.autoRefreshCountdown = seconds
        }
      }, 1000)

      autoRefreshTimer = setInterval(() => {
        if (typeof onRefreshCurrent === 'function') {
          onRefreshCurrent()
        }
      }, seconds * 1000)
    }
  }

  function clearTimers() {
    if (autoRefreshTimer) {
      clearInterval(autoRefreshTimer)
      autoRefreshTimer = null
    }
    if (countdownTimer) {
      clearInterval(countdownTimer)
      countdownTimer = null
    }
  }

  onUnmounted(() => {
    clearTimers()
  })

  return {
    modeState,
    toggleForceDark,
    toggleMobileMode,
    toggleHideScrollbar,
    toggleMoreMenu,
    toggleImmersive,
    toggleBossMode,
    handleAutoRefreshChange,
    clearTimers,
  }
}
