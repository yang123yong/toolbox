// useBrowserProxy.js 提供内嵌浏览器的后端穿透代理连接、状态同步及 iframe URL 组装
import { computed, nextTick, reactive, ref } from 'vue'

export function useBrowserProxy({ silentRun, navState, modeState }) {
  const proxyState = reactive({
    useProxy: true,
    proxyRunning: false,
    proxyPort: 0,
    proxyBaseUrl: '',
    actualIframeSrc: '',
  })

  // 计算实际加载的目标 URL（代理模式 vs 直连模式，支持深色与移动端小屏）
  const computedIframeSrc = computed(() => {
    if (!navState.currentUrl) return ''
    if (proxyState.useProxy && proxyState.proxyBaseUrl) {
      const darkParam = modeState.forceDark ? '&dark=1' : ''
      const mobileParam = modeState.isMobileMode ? '&mobile=1' : ''
      const noScrollbarParam = modeState.hideScrollbar ? '&noscrollbar=1' : ''
      return `${proxyState.proxyBaseUrl}${encodeURIComponent(navState.currentUrl)}${darkParam}${mobileParam}${noScrollbarParam}`
    }
    return navState.currentUrl
  })

  // 刷新当前页面
  function refreshCurrent() {
    navState.loading = true
    const current = computedIframeSrc.value
    proxyState.actualIframeSrc = ''
    nextTick(() => {
      proxyState.actualIframeSrc = current
    })
  }

  // 切换代理穿透模式
  function toggleProxy() {
    proxyState.useProxy = !proxyState.useProxy
    refreshCurrent()
  }

  // 初始化与启动代理服务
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

  // 同步深色模式状态至 iframe
  function syncDarkModeToIframe(iframeRef) {
    try {
      if (iframeRef && iframeRef.value && iframeRef.value.contentWindow) {
        iframeRef.value.contentWindow.postMessage({
          type: 'toolbox_set_dark',
          dark: modeState.forceDark,
        }, '*')
      }
    } catch (e) {}
  }

  // 同步滚动条隐藏状态至 iframe
  function syncScrollbarToIframe(iframeRef) {
    try {
      if (iframeRef && iframeRef.value && iframeRef.value.contentWindow) {
        iframeRef.value.contentWindow.postMessage({
          type: 'toolbox_set_scrollbar',
          mode: modeState.hideScrollbar ? 'hidden' : 'thin',
        }, '*')
      }
    } catch (e) {}
  }

  return {
    proxyState,
    computedIframeSrc,
    refreshCurrent,
    toggleProxy,
    initProxy,
    syncDarkModeToIframe,
    syncScrollbarToIframe,
  }
}
