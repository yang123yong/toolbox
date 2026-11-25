// useBrowserProxy.js 提供内嵌浏览器的后端代理连接、状态同步及 iframe URL 组装
import { computed, nextTick, reactive } from 'vue'

export function useBrowserProxy({ silentRun, navState, modeState }) {
  const proxyState = reactive({
    useProxy: true,
    proxyRunning: false,
    proxyPort: 0,
    proxyBaseUrl: '',
    actualIframeSrc: '',
  })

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
    refreshCurrent()
  }

  async function initProxy() {
    try {
      const res = await silentRun({ action: 'status' })
      if (res) {
        proxyState.proxyRunning = res.running
        proxyState.proxyPort = res.port
        proxyState.proxyBaseUrl = res.proxyUrl || (res.port ? `http://127.0.0.1:${res.port}/proxy?url=` : '')
      }
      if (!proxyState.proxyRunning) {
        const startRes = await silentRun({ action: 'start' })
        if (startRes) {
          proxyState.proxyRunning = startRes.running
          proxyState.proxyPort = startRes.port
          proxyState.proxyBaseUrl = startRes.proxyUrl || (startRes.port ? `http://127.0.0.1:${startRes.port}/proxy?url=` : '')
        }
      }
    } catch (err) {
      console.error('初始化本地网页代理服务失败:', err)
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
    syncDarkModeToIframe,
  }
}
