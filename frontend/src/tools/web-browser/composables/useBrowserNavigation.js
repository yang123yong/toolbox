import { writeStorage } from '../../../utils/storage.js'
// useBrowserNavigation.js 提供内嵌浏览器的地址栏导航、前进/后退历史栈及搜索引擎处理
import { reactive, watch } from 'vue'
import { loadWebBrowserPrefs, saveWebBrowserPrefs } from '../utils/webBrowserPrefs.js'

export const STORAGE_KEY_LAST_URL = 'toolbox_webbrowser_last_url'

export function useBrowserNavigation() {
  const prefs = loadWebBrowserPrefs()

  const state = reactive({
    inputUrl: 'https://cn.bing.com/',
    currentUrl: 'https://cn.bing.com/',
    loading: false,
    historyStack: [],
    historyIndex: -1,
    searchEngine: prefs.searchEngine, // 'bing' | 'baidu' | 'google'
  })

  watch(
    () => state.searchEngine,
    (val) => saveWebBrowserPrefs({ searchEngine: val })
  )

  let isNavigatingHistory = false

  // 将 URL 推入历史栈
  function pushHistory(url) {
    if (!url || isNavigatingHistory) return
    if (state.historyIndex >= 0 && state.historyStack[state.historyIndex] === url) {
      return
    }
    state.historyStack = state.historyStack.slice(0, state.historyIndex + 1)
    state.historyStack.push(url)
    state.historyIndex = state.historyStack.length - 1
  }

  // 导航到指定目标（支持智能识别搜索引擎）
  function navigateTo(target, onAfterNavigate) {
    let url = (target || '').trim()
    if (!url) return

    // 智能识别：如果是搜索词，转换为搜索引擎
    const isDomainOrURL = /^https?:\/\//i.test(url) || /^([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}(:\d+)?(\/.*)?$/i.test(url)
    if (!isDomainOrURL) {
      const query = encodeURIComponent(url)
      if (state.searchEngine === 'bing') {
        url = `https://cn.bing.com/search?q=${query}`
      } else if (state.searchEngine === 'baidu') {
        url = `https://www.baidu.com/s?wd=${query}`
      } else {
        url = `https://www.google.com/search?q=${query}`
      }
    } else if (!/^https?:\/\//i.test(url)) {
      url = 'https://' + url
    }

    state.inputUrl = url
    state.currentUrl = url
    state.loading = true
    pushHistory(url)
    try {
      writeStorage('web-browser', STORAGE_KEY_LAST_URL, url)
    } catch (e) {}

    if (typeof onAfterNavigate === 'function') {
      onAfterNavigate(url)
    }
  }

  // 网页后退到上一页
  function goBack(iframeRef, onAfterBack) {
    if (state.historyIndex > 0) {
      state.historyIndex--
      const targetUrl = state.historyStack[state.historyIndex]
      isNavigatingHistory = true
      state.inputUrl = targetUrl
      state.currentUrl = targetUrl
      state.loading = true
      try {
        writeStorage('web-browser', STORAGE_KEY_LAST_URL, targetUrl)
      } catch (e) {}

      if (typeof onAfterBack === 'function') {
        onAfterBack(targetUrl)
      }
      setTimeout(() => {
        isNavigatingHistory = false
      }, 300)
    } else {
      try {
        if (iframeRef && iframeRef.value && iframeRef.value.contentWindow) {
          iframeRef.value.contentWindow.history.back()
        }
      } catch (e) {}
    }
  }

  // 网页前进到下一页
  function goForward(iframeRef, onAfterForward) {
    if (state.historyIndex < state.historyStack.length - 1) {
      state.historyIndex++
      const targetUrl = state.historyStack[state.historyIndex]
      isNavigatingHistory = true
      state.inputUrl = targetUrl
      state.currentUrl = targetUrl
      state.loading = true
      try {
        writeStorage('web-browser', STORAGE_KEY_LAST_URL, targetUrl)
      } catch (e) {}

      if (typeof onAfterForward === 'function') {
        onAfterForward(targetUrl)
      }
      setTimeout(() => {
        isNavigatingHistory = false
      }, 300)
    } else {
      try {
        if (iframeRef && iframeRef.value && iframeRef.value.contentWindow) {
          iframeRef.value.contentWindow.history.forward()
        }
      } catch (e) {}
    }
  }

  // 回到主页
  function goHome(onAfterNavigate) {
    navigateTo('https://cn.bing.com/', onAfterNavigate)
  }

  return {
    navState: state,
    pushHistory,
    navigateTo,
    goBack,
    goForward,
    goHome,
  }
}
