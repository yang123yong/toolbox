// useBrowserProxy.js 提供内嵌浏览器的后端代理连接、状态同步及 iframe URL 组装
import { computed, nextTick, reactive } from 'vue'
import { loadWebBrowserPrefs, saveWebBrowserPrefs } from '../utils/webBrowserPrefs.js'

export function useBrowserProxy({ silentRun, navState, modeState }) {
  const prefs = loadWebBrowserPrefs()

  const proxyState = reactive({
    useProxy: prefs.useProxy,
    proxyRunning: false,
    proxyPort: 0,
    proxyBaseUrl: '',
    actualIframeSrc: '',
  })
  let isUnmounted = false
  let isStartingProxy = false

  const computedIframeSrc = computed(() => {
    if (!navState.currentUrl) return ''
    if (proxyState.useProxy && proxyState.proxyBaseUrl) {
      const darkParam = modeState.forceDark ? '&dark=1' : ''
      const mobileParam = modeState.isMobileMode ? '&mobile=1' : ''
      return `${proxyState.proxyBaseUrl}${encodeURIComponent(navState.currentUrl)}${darkParam}${mobileParam}`
    }
    return navState.currentUrl
  })

  function refreshCurrent() {
    navState.loading = true
    const current = computedIframeSrc.value
    proxyState.actualIframeSrc = ''
    nextTick(() => {
      proxyState.actualIframeSrc = current
    })
  }

  function toggleProxy() {
    proxyState.useProxy = !proxyState.useProxy
    saveWebBrowserPrefs({ useProxy: proxyState.useProxy })
    refreshCurrent()
  }

  async function initProxy() {
    isUnmounted = false
    const res = await silentRun({ action: 'status' })
    if (isUnmounted) return
    if (res) {
      proxyState.proxyRunning = res.running
      proxyState.proxyPort = res.port
      proxyState.proxyBaseUrl = res.proxyUrl || (res.port ? `http://127.0.0.1:${res.port}/proxy?url=` : '')
    }
    if (!proxyState.proxyRunning) {
      isStartingProxy = true
      try {
        const startRes = await silentRun({ action: 'start' })
        if (isUnmounted) {
          if (startRes?.running) {
            silentRun({ action: 'stop' }).catch(() => {})
          }
          return
        }
        if (startRes) {
          proxyState.proxyRunning = startRes.running
          proxyState.proxyPort = startRes.port
          proxyState.proxyBaseUrl =
            startRes.proxyUrl || (startRes.port ? `http://127.0.0.1:${startRes.port}/proxy?url=` : '')
        }
      } finally {
        isStartingProxy = false
      }
    }
  }

  function stopProxy() {
    isUnmounted = true
    if (proxyState.proxyRunning || isStartingProxy) {
      proxyState.proxyRunning = false
      silentRun({ action: 'stop' }).catch(() => {})
    }
  }

  function syncDarkModeToIframe(iframeRef) {
    try {
      if (iframeRef && iframeRef.value && iframeRef.value.contentWindow) {
        iframeRef.value.contentWindow.postMessage({
          type: 'toolbox_set_dark',
          dark: modeState.forceDark,
        }, '*')
      }
    } catch {}
  }

  return {
    proxyState,
    computedIframeSrc,
    refreshCurrent,
    toggleProxy,
    initProxy,
    stopProxy,
    syncDarkModeToIframe,
  }
}
