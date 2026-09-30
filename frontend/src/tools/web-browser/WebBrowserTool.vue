<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { OpenToolInNewWindow } from '@wailsjs/go/main/App'
import { WindowSetMinSize, WindowSetSize } from '@wailsjs/runtime/runtime'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, silentRun } = useToolRunner('web-browser')
const { copied, copy } = useClipboard()

const isStandalone = inject('isStandalone', ref(false))

// 预设精简常用网站列表（精简高频稳定站点，移除无法访问与反爬受限站点）
const DEFAULT_BOOKMARKS = [
  { name: '笔趣阁', url: 'https://www.biquge.tw/', icon: '📖' },
  { name: '必应搜索', url: 'https://cn.bing.com/', icon: '🔍' },
  { name: '百度一下', url: 'https://www.baidu.com/', icon: '🐾' },
]

const STORAGE_KEY_BOOKMARKS = 'toolbox_webbrowser_bookmarks_v2'
const STORAGE_KEY_LAST_URL = 'toolbox_webbrowser_last_url'
const STORAGE_KEY_FORCE_DARK = 'toolbox_webbrowser_force_dark'
const STORAGE_KEY_MOBILE_MODE = 'toolbox_webbrowser_mobile_mode'
const STORAGE_KEY_HIDE_SCROLLBAR = 'toolbox_webbrowser_hide_scrollbar'

// 读取强制深色模式配置
function loadForceDark() {
  try {
    return localStorage.getItem(STORAGE_KEY_FORCE_DARK) === 'true'
  } catch (e) {
    return false
  }
}

// 读取滚动条隐藏配置（默认显示极细半透明滚动条）
function loadHideScrollbar() {
  try {
    return localStorage.getItem(STORAGE_KEY_HIDE_SCROLLBAR) === 'true'
  } catch (e) {
    return false
  }
}

// 读取小屏模式配置（独立窗口或窄屏时默认优先小屏）
function loadMobileMode() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY_MOBILE_MODE)
    if (saved !== null) {
      return saved === 'true'
    }
  } catch (e) {}
  return isStandalone.value || (typeof window !== 'undefined' && window.innerWidth < 680)
}

// 读取本地书签
function loadBookmarks() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_BOOKMARKS)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed) && parsed.length > 0) {
        const filtered = parsed.filter(b => !b.url?.includes('tophub.today'))
        if (filtered.length > 0) return filtered
      }
    }
  } catch (e) {
    console.error('加载书签失败:', e)
  }
  return DEFAULT_BOOKMARKS
}

const state = reactive({
  // 浏览地址状态
  inputUrl: 'https://www.biquge.tw/',
  currentUrl: 'https://www.biquge.tw/',
  actualIframeSrc: '',
  loading: false,

  // 模式控制
  useProxy: true,            // 默认开启智能穿透代理（解除 X-Frame-Options 与防嵌入拦截）
  forceDark: loadForceDark(), // 强制深色夜间模式（彻底改变刺眼的白色网页背景）
  internalDarkApplied: false, // 代理内部深色模式是否已确认生效
  isMobileMode: loadMobileMode(), // 📱 小屏模式（移动端UA + 单栏清爽排版）
  hideScrollbar: loadHideScrollbar(), // 📜 隐藏滚动条模式（纯滚轮/按键翻页）
  viewport: 'full',          // 默认一律满屏铺满，不留任何死边框
  opacity: 100,              // 透明度 20 ~ 100
  showOpacitySlider: false,  // 是否展开透明度调节滑块
  showMoreMenu: false,       // ⋯ 更多操作下拉菜单
  isBossMode: false,         // 老板键伪装模式
  isImmersive: false,        // 沉浸全屏模式（完全铺满整个窗口）
  showBookmarks: false,      // 是否展开书签栏（默认折叠省空间）
  hideHeaderCard: true,      // 默认折叠工具箱大介绍卡片，节省高度

  // 自动刷新
  autoRefreshInterval: 0,    // 0 为关闭，秒
  autoRefreshCountdown: 0,

  // 本地代理后端状态
  proxyRunning: false,
  proxyPort: 0,
  proxyBaseUrl: '',

  // 书签管理
  bookmarks: loadBookmarks(),
  showAddBookmarkModal: false,
  newBookmark: { name: '', url: '', icon: '🔖' },

  // 历史栈记录（支持真实浏览器后退与前进）
  historyStack: [],
  historyIndex: -1,

  // 快捷搜索引擎
  searchEngine: 'bing',      // 'bing' | 'baidu' | 'google'
})

const iframeRef = ref(null)
let autoRefreshTimer = null
let countdownTimer = null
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

// 网页后退到上一页（绝对可靠，遇错页随时可退）
function goBack() {
  if (state.historyIndex > 0) {
    state.historyIndex--
    const targetUrl = state.historyStack[state.historyIndex]
    isNavigatingHistory = true
    state.inputUrl = targetUrl
    state.currentUrl = targetUrl
    state.loading = true
    try {
      localStorage.setItem(STORAGE_KEY_LAST_URL, targetUrl)
    } catch (e) {}
    nextTick(() => {
      state.actualIframeSrc = computedIframeSrc.value
      setTimeout(() => {
        isNavigatingHistory = false
      }, 300)
    })
  } else {
    try {
      if (iframeRef.value && iframeRef.value.contentWindow) {
        iframeRef.value.contentWindow.history.back()
      }
    } catch (e) {}
    // 如果无历史记录，安全后退至主页
    goHome()
  }
}

// 网页前进到下一页
function goForward() {
  if (state.historyIndex < state.historyStack.length - 1) {
    state.historyIndex++
    const targetUrl = state.historyStack[state.historyIndex]
    isNavigatingHistory = true
    state.inputUrl = targetUrl
    state.currentUrl = targetUrl
    state.loading = true
    try {
      localStorage.setItem(STORAGE_KEY_LAST_URL, targetUrl)
    } catch (e) {}
    nextTick(() => {
      state.actualIframeSrc = computedIframeSrc.value
      setTimeout(() => {
        isNavigatingHistory = false
      }, 300)
    })
  } else {
    try {
      if (iframeRef.value && iframeRef.value.contentWindow) {
        iframeRef.value.contentWindow.history.forward()
      }
    } catch (e) {}
  }
}

// 计算实际加载的目标 URL（代理模式 vs 直连模式，支持深色与移动端小屏）
const computedIframeSrc = computed(() => {
  if (!state.currentUrl) return ''
  if (state.useProxy && state.proxyBaseUrl) {
    const darkParam = state.forceDark ? '&dark=1' : ''
    const mobileParam = state.isMobileMode ? '&mobile=1' : ''
    const noScrollbarParam = state.hideScrollbar ? '&noscrollbar=1' : ''
    return `${state.proxyBaseUrl}${encodeURIComponent(state.currentUrl)}${darkParam}${mobileParam}${noScrollbarParam}`
  }
  return state.currentUrl
})

// 初始化与启动代理服务
async function initProxy() {
  const res = await silentRun({ action: 'status' })
  if (res) {
    state.proxyRunning = res.running
    state.proxyPort = res.port
    state.proxyBaseUrl = res.proxyUrl || (res.port ? `http://127.0.0.1:${res.port}/proxy?url=` : '')
  }
  // 如果后端代理未运行，触发启动
  if (!state.proxyRunning) {
    const startRes = await silentRun({ action: 'start' })
    if (startRes) {
      state.proxyRunning = startRes.running
      state.proxyPort = startRes.port
      state.proxyBaseUrl = startRes.proxyUrl || (startRes.port ? `http://127.0.0.1:${startRes.port}/proxy?url=` : '')
    }
  }
}

// 导航到指定 URL
function navigateTo(target) {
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
  localStorage.setItem(STORAGE_KEY_LAST_URL, url)

  // 刷新 iframe 源
  nextTick(() => {
    state.actualIframeSrc = computedIframeSrc.value
  })
}

// 刷新当前页面
function refreshCurrent() {
  state.loading = true
  const current = computedIframeSrc.value
  state.actualIframeSrc = ''
  nextTick(() => {
    state.actualIframeSrc = current
  })
}

// 回到主页
function goHome() {
  navigateTo('https://tophub.today/')
}

// 切换代理穿透模式
function toggleProxy() {
  state.useProxy = !state.useProxy
  refreshCurrent()
}

// 同步深色模式状态至 iframe（0ms 响应，零重载）
function syncDarkModeToIframe() {
  try {
    if (iframeRef.value && iframeRef.value.contentWindow) {
      iframeRef.value.contentWindow.postMessage({
        type: 'toolbox_set_dark',
        dark: state.forceDark
      }, '*')
    }
  } catch (e) {}
}

// 切换强制深色模式（0ms 即时全黑，纯深黑背景与清晰雪白字，坚决拒绝发灰蒙层）
function toggleForceDark() {
  state.forceDark = !state.forceDark
  try {
    localStorage.setItem(STORAGE_KEY_FORCE_DARK, state.forceDark ? 'true' : 'false')
  } catch (e) {}
  if (!state.forceDark) {
    state.internalDarkApplied = false
  }
  syncDarkModeToIframe()
}

// 切换小屏/宽屏模式（移动端UA + 手机版极简排版）
function toggleMobileMode() {
  state.isMobileMode = !state.isMobileMode
  try {
    localStorage.setItem(STORAGE_KEY_MOBILE_MODE, state.isMobileMode ? 'true' : 'false')
  } catch (e) {}
  if (state.useProxy) {
    refreshCurrent()
  }
}

// 切换更多菜单
function toggleMoreMenu() {
  state.showMoreMenu = !state.showMoreMenu
}

// 切换沉浸全屏模式
function toggleImmersive() {
  state.isImmersive = !state.isImmersive
}

// 调整原生窗口尺寸（快捷预设）
function setCustomWindowSize(width, height) {
  try {
    WindowSetSize(width, height)
  } catch (err) {
    console.error('调整窗口尺寸失败:', err)
  }
  state.showMoreMenu = false
}

// 在独立小窗口中打开（可以随意缩小拖到角落）
async function openInNewWindow() {
  try {
    await OpenToolInNewWindow('web-browser')
  } catch (err) {
    console.error('弹出独立窗口失败:', err)
  }
}

// 在系统默认浏览器中打开当前网址
async function openInSystemBrowser() {
  if (!state.currentUrl) return
  try {
    await silentRun({ action: 'open-external', url: state.currentUrl })
  } catch (err) {
    console.error('调用系统默认浏览器失败:', err)
  }
  state.showMoreMenu = false
}

// 切换老板键伪装模式
function toggleBossMode() {
  state.isBossMode = !state.isBossMode
}

// 自动刷新处理
function handleAutoRefreshChange(e) {
  const seconds = Number(e.target.value)
  state.autoRefreshInterval = seconds
  state.autoRefreshCountdown = seconds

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
      if (state.autoRefreshCountdown > 1) {
        state.autoRefreshCountdown--
      } else {
        state.autoRefreshCountdown = seconds
      }
    }, 1000)

    autoRefreshTimer = setInterval(() => {
      refreshCurrent()
    }, seconds * 1000)
  }
}

// 同步滚动条隐藏状态至 iframe（0ms 动态响应，无需刷新网页）
function syncScrollbarToIframe() {
  try {
    if (iframeRef.value && iframeRef.value.contentWindow) {
      iframeRef.value.contentWindow.postMessage({
        type: 'toolbox_set_scrollbar',
        mode: state.hideScrollbar ? 'hidden' : 'thin'
      }, '*')
    }
  } catch (e) {}
}

// 切换滚动条隐藏/极细显示
function toggleHideScrollbar() {
  state.hideScrollbar = !state.hideScrollbar
  try {
    localStorage.setItem(STORAGE_KEY_HIDE_SCROLLBAR, state.hideScrollbar ? 'true' : 'false')
  } catch (e) {}
  syncScrollbarToIframe()
}

// iframe 加载完成回调
function onIframeLoad() {
  state.loading = false
  // 每次加载新页面先重置状态，等待内部代理回传就绪标记
  state.internalDarkApplied = false
  syncScrollbarToIframe()
  syncDarkModeToIframe()
}

// 添加自定义书签
function openAddBookmarkModal() {
  state.newBookmark = {
    name: '',
    url: state.currentUrl,
    icon: '🔖',
  }
  state.showAddBookmarkModal = true
}

function saveNewBookmark() {
  if (!state.newBookmark.name || !state.newBookmark.url) return
  let url = state.newBookmark.url.trim()
  if (!/^https?:\/\//i.test(url)) url = 'https://' + url

  state.bookmarks.push({
    name: state.newBookmark.name.trim(),
    url,
    icon: state.newBookmark.icon || '🔖',
    category: '我的收藏',
  })
  localStorage.setItem(STORAGE_KEY_BOOKMARKS, JSON.stringify(state.bookmarks))
  state.showAddBookmarkModal = false
}

function removeBookmark(index) {
  state.bookmarks.splice(index, 1)
  localStorage.setItem(STORAGE_KEY_BOOKMARKS, JSON.stringify(state.bookmarks))
}

// 一键恢复精简预设书签
function resetBookmarks() {
  state.bookmarks = [...DEFAULT_BOOKMARKS]
  localStorage.setItem(STORAGE_KEY_BOOKMARKS, JSON.stringify(state.bookmarks))
}

// 监听按键：Esc 退出沉浸全屏，F11 切换全屏
function handleKeydown(e) {
  if (e.key === 'Escape' && state.isImmersive) {
    state.isImmersive = false
  }
  if (e.key === 'F11') {
    e.preventDefault()
    toggleImmersive()
  }
}

// 点击外部关闭更多菜单
function handleDocumentClick(e) {
  if (state.showMoreMenu && !e.target.closest('.more-menu-wrapper')) {
    state.showMoreMenu = false
  }
}

// 监听来自 iframe 代理的 URL 变动同步消息与暗黑模式就绪反馈
function handleWindowMessage(e) {
  if (e.data && e.data.type === 'toolbox_web_nav' && e.data.url) {
    state.inputUrl = e.data.url
    state.currentUrl = e.data.url
    pushHistory(e.data.url)
    try {
      localStorage.setItem(STORAGE_KEY_LAST_URL, e.data.url)
    } catch (err) {}
  }
  if (e.data && e.data.type === 'toolbox_dark_applied') {
    state.internalDarkApplied = !!e.data.applied
  }
}

onMounted(async () => {
  if (isStandalone.value) {
    try {
      WindowSetMinSize(240, 160)
    } catch (e) {}
  }
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('message', handleWindowMessage)
  document.addEventListener('click', handleDocumentClick)
  await initProxy()
  const savedUrl = localStorage.getItem(STORAGE_KEY_LAST_URL)
  if (savedUrl && !savedUrl.includes('tophub.today')) {
    state.inputUrl = savedUrl
    state.currentUrl = savedUrl
    pushHistory(savedUrl)
  } else {
    state.inputUrl = 'https://www.biquge.tw/'
    state.currentUrl = 'https://www.biquge.tw/'
    pushHistory(state.currentUrl)
  }
  state.actualIframeSrc = computedIframeSrc.value
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('message', handleWindowMessage)
  document.removeEventListener('click', handleDocumentClick)
  if (autoRefreshTimer) clearInterval(autoRefreshTimer)
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :hide-header="state.hideHeaderCard"
    :hide-footer="isStandalone || state.isImmersive"
    @back="emit('back')"
    @open-doc="emit('open-doc')"
  >
    <div
      class="web-browser-container"
      :class="{ 'is-immersive-fullscreen': state.isImmersive }"
    >
      <!-- 主导航控制栏（沉浸模式下彻底隐藏，100%纯净只有网页） -->
      <div v-show="!state.isImmersive" class="browser-navbar" :class="{ 'is-mobile-ui': state.isMobileMode }">
        <!-- 导航基础动作组（支持真实浏览器上一页/下一页） -->
        <div class="nav-btn-group">
          <button
            class="txt-btn nav-icon-btn"
            title="后退到上一页"
            @click="goBack"
          >
            <span class="btn-icon">◀</span><span class="btn-text">后退</span>
          </button>
          <button
            class="txt-btn nav-icon-btn"
            :disabled="state.historyIndex >= state.historyStack.length - 1"
            title="前进到下一页"
            @click="goForward"
          >
            <span class="btn-icon">▶</span>
          </button>
          <button
            class="txt-btn nav-icon-btn"
            :class="{ rotating: state.loading }"
            title="刷新当前页面"
            @click="refreshCurrent"
          >
            <span class="btn-icon">⟳</span>
          </button>
          <button
            class="txt-btn nav-icon-btn"
            title="回到常用热榜主页"
            @click="goHome"
          >
            <span class="btn-icon">🏠</span>
          </button>
          <button
            v-if="!isStandalone"
            class="txt-btn nav-icon-btn exit-tool-btn"
            title="退出网页浏览器，返回工具箱列表"
            @click="emit('back')"
          >
            <span class="btn-icon">✕</span><span class="btn-text">退出</span>
          </button>
        </div>

        <!-- 智能地址栏（弹性自适应填充） -->
        <div class="address-bar-wrap">
          <select v-model="state.searchEngine" class="engine-select" title="选择默认搜索引擎">
            <option value="bing">必应</option>
            <option value="baidu">百度</option>
            <option value="google">谷歌</option>
          </select>

          <input
            v-model="state.inputUrl"
            type="text"
            class="address-input"
            placeholder="输入网址或搜索词，回车前往…"
            @keyup.enter="navigateTo(state.inputUrl)"
          />

          <button v-if="state.inputUrl" class="clear-btn" title="清空输入" @click="state.inputUrl = ''">
            ✕
          </button>

          <button class="go-btn" title="立即前往" @click="navigateTo(state.inputUrl)">
            前往
          </button>

          <button class="txt-btn nav-icon-btn" title="复制当前网页链接" @click="copy(state.currentUrl, '已复制当前网页链接')">
            <span class="btn-icon">📋</span>
          </button>
        </div>

        <!-- 右侧核心功能组（响应式折叠，小窗口友好） -->
        <div class="feature-controls">
          <!-- 📱 小屏/宽屏一键切换（移动端UA+极简排版，小窗口摸鱼神器） -->
          <button
            class="txt-btn mobile-mode-btn"
            :class="{ 'is-active': state.isMobileMode }"
            :title="state.isMobileMode ? '当前为小屏模式（移动端UA/单栏排版），点击切回宽屏' : '切换为小屏模式（移动端单栏版面，适合独立小窗口与摸鱼阅读）'"
            @click="toggleMobileMode"
          >
            {{ state.isMobileMode ? '📱 小屏' : '💻 宽屏' }}
          </button>

          <!-- 🌙 强制深色开关（看小说/防刺眼神器） -->
          <button
            class="txt-btn dark-btn"
            :class="{ 'is-active': state.forceDark }"
            :title="state.forceDark ? '强制深色已开启（点击恢复原网页浅色）' : '强制深色：彻底改变刺眼的网页白色背景，转为舒适深色夜间模式'"
            @click="toggleForceDark"
          >
            {{ state.forceDark ? '🌙 深色' : '🌙 深色' }}
          </button>

          <!-- 摸鱼透明度（内联控制条，绝不被任何容器截断） -->
          <div class="opacity-control-wrap">
            <button
              class="txt-btn"
              :class="{ 'is-active': state.showOpacitySlider || state.opacity < 100 }"
              title="调节摸鱼透明度"
              @click="state.showOpacitySlider = !state.showOpacitySlider"
            >
              <span class="btn-icon">🕶️</span><span class="btn-text"> 隐身{{ state.opacity < 100 ? ` (${state.opacity}%)` : '' }}</span>
            </button>

            <div v-if="state.showOpacitySlider" class="inline-opacity-panel">
              <span class="opacity-val-badge">{{ state.opacity }}%</span>
              <input
                v-model.number="state.opacity"
                type="range"
                min="20"
                max="100"
                step="5"
                class="opacity-slider"
                title="拖动调节透明度"
              />
              <button
                v-if="state.opacity < 100"
                class="opacity-quick-btn"
                title="一键恢复 100% 不透明"
                @click="state.opacity = 100"
              >
                100%
              </button>
            </div>
          </div>

          <!-- 宽屏时展示的快捷按钮（窗口缩小后自动收纳进更多菜单） -->
          <button
            class="txt-btn desktop-only-btn"
            :class="{ 'is-active': state.useProxy }"
            :title="state.useProxy ? '已开启穿透代理（解除目标网站防嵌入限制并智能代理翻页）' : '原网直连模式'"
            @click="toggleProxy"
          >
            {{ state.useProxy ? '🚀 穿透中' : '🔗 直连' }}
          </button>

          <button
            class="txt-btn desktop-only-btn"
            :class="{ 'is-active': state.showBookmarks }"
            title="常用网址书签栏"
            @click="state.showBookmarks = !state.showBookmarks"
          >
            🔖 书签
          </button>

          <button
            class="txt-btn fullscreen-btn desktop-only-btn"
            :class="{ 'is-active': state.isImmersive }"
            :title="state.isImmersive ? '退出沉浸全屏 (按 Esc)' : '开启沉浸全屏 (按 F11)'"
            @click="toggleImmersive"
          >
            {{ state.isImmersive ? '⛶ 退出' : '⛶ 全屏' }}
          </button>

          <!-- ⋯ 更多操作菜单（解决“标签多了 窗口缩小之后不好操作”痛点） -->
          <div class="more-menu-wrapper">
            <button
              class="txt-btn more-btn"
              :class="{ 'is-active': state.showMoreMenu }"
              title="展开更多操作（主页、书签、独立小窗、系统浏览器打开等）"
              @click.stop="toggleMoreMenu"
            >
              ⋯ 更多
            </button>

            <!-- 浮层透明点击拦截遮罩，防止点击被 iframe 捕获 -->
            <div
              v-if="state.showMoreMenu"
              class="more-menu-backdrop"
              @click.stop="state.showMoreMenu = false"
            ></div>

            <!-- 更多功能下拉面板 -->
            <div v-if="state.showMoreMenu" class="more-dropdown-panel" @click.stop>
              <div class="dropdown-item" @click="goHome(); state.showMoreMenu = false">
                <span class="d-icon">⌂</span>
                <span class="d-text">回到主页</span>
              </div>
              <div class="dropdown-item" @click="state.showBookmarks = !state.showBookmarks; state.showMoreMenu = false">
                <span class="d-icon">🔖</span>
                <span class="d-text">{{ state.showBookmarks ? '收起书签栏' : '展开书签栏' }}</span>
              </div>
              <div class="dropdown-item" @click="toggleProxy(); state.showMoreMenu = false">
                <span class="d-icon">{{ state.useProxy ? '🚀' : '🔗' }}</span>
                <span class="d-text">{{ state.useProxy ? '切换为直连模式' : '开启穿透代理模式' }}</span>
              </div>
              <div class="dropdown-item" @click="toggleImmersive(); state.showMoreMenu = false">
                <span class="d-icon">⛶</span>
                <span class="d-text">{{ state.isImmersive ? '退出沉浸全屏' : '开启沉浸全屏 (F11)' }}</span>
              </div>
              <div class="dropdown-item" @click="openInNewWindow(); state.showMoreMenu = false">
                <span class="d-icon">🗗</span>
                <span class="d-text">弹出为独立小窗口</span>
              </div>
              <div class="dropdown-item" @click="openInSystemBrowser">
                <span class="d-icon">🌐</span>
                <span class="d-text">在系统浏览器中打开</span>
              </div>
              <div class="dropdown-item" @click="setCustomWindowSize(390, 720)">
                <span class="d-icon">📱</span>
                <span class="d-text">缩为手机竖屏 (390×720)</span>
              </div>
              <div class="dropdown-item" @click="setCustomWindowSize(320, 500)">
                <span class="d-icon">📟</span>
                <span class="d-text">缩为极窄便签 (320×500)</span>
              </div>
              <div class="dropdown-item" @click="setCustomWindowSize(820, 620)">
                <span class="d-icon">💻</span>
                <span class="d-text">缩为平板窗口 (820×620)</span>
              </div>
              <div class="dropdown-item" @click="setCustomWindowSize(1080, 720)">
                <span class="d-icon">🖥️</span>
                <span class="d-text">恢复宽屏桌面 (1080×720)</span>
              </div>
              <div class="dropdown-item" @click="toggleHideScrollbar(); state.showMoreMenu = false">
                <span class="d-icon">📜</span>
                <span class="d-text">{{ state.hideScrollbar ? '显示极细滚动条' : '完全隐藏滚动条 (纯滚轮)' }}</span>
              </div>
              <div class="dropdown-divider"></div>
              <div class="dropdown-item" @click="toggleBossMode(); state.showMoreMenu = false">
                <span class="d-icon">⚡</span>
                <span class="d-text">{{ state.isBossMode ? '恢复正常界面' : '老板键一键伪装' }}</span>
              </div>
              <div class="dropdown-item" @click="state.hideHeaderCard = !state.hideHeaderCard; state.showMoreMenu = false">
                <span class="d-icon">ℹ</span>
                <span class="d-text">{{ state.hideHeaderCard ? '展开顶部说明卡片' : '折叠顶部说明卡片' }}</span>
              </div>
              <div class="dropdown-item refresh-dropdown-item">
                <span class="d-icon">⏱️</span>
                <span class="d-text">自动刷新:</span>
                <select
                  class="dropdown-select"
                  :value="state.autoRefreshInterval"
                  @change="handleAutoRefreshChange"
                >
                  <option :value="0">关闭</option>
                  <option :value="15">15秒</option>
                  <option :value="30">30秒</option>
                  <option :value="60">1分钟</option>
                </select>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 🌟 沉浸模式：平时100%只有纯网页，鼠标移到屏幕最顶端自动滑出控制栏 -->
      <div v-if="state.isImmersive" class="immersive-top-bar">
        <div class="immersive-controls-pill">
          <button class="pill-btn exit-pill-btn" title="退出沉浸模式 (按 Esc 或 F11)" @click="toggleImmersive">
            ✕ 退出沉浸 (Esc)
          </button>
          <button class="pill-btn" :class="{ active: state.forceDark }" title="切换深色模式" @click="toggleForceDark">
            🌙 深色
          </button>
          <button class="pill-btn" :class="{ active: state.isMobileMode }" title="切换小屏/宽屏排版" @click="toggleMobileMode">
            📱 {{ state.isMobileMode ? '小屏' : '宽屏' }}
          </button>
          <button
            class="pill-btn"
            :class="{ active: state.hideScrollbar }"
            :title="state.hideScrollbar ? '显示极细半透明滚动条' : '完全隐藏滚动条 (纯滚轮翻页)'"
            @click="toggleHideScrollbar"
          >
            📜 {{ state.hideScrollbar ? '显示细条' : '隐藏滚动条' }}
          </button>
          <button class="pill-btn" :disabled="state.historyIndex <= 0" title="后退到上一页" @click="goBack">
            ◀ 后退
          </button>
          <button class="pill-btn" :disabled="state.historyIndex >= state.historyStack.length - 1" title="前进到下一页" @click="goForward">
            ▶ 前进
          </button>
          <button class="pill-btn" title="刷新页面" @click="refreshCurrent">
            ⟳ 刷新
          </button>
          <button class="pill-btn" title="回到主页" @click="goHome">
            ⌂ 主页
          </button>
        </div>
      </div>

      <!-- 沉浸模式下右下角极简半透明退出微型角标 -->
      <button
        v-if="state.isImmersive"
        class="immersive-exit-corner-btn"
        title="退出沉浸模式 (按 Esc)"
        @click="toggleImmersive"
      >
        ✕
      </button>

      <!-- 可收起/展开的常用书签栏 -->
      <div v-show="state.showBookmarks" class="bookmarks-bar">
        <div class="bookmarks-scroll">
          <button
            v-for="(item, idx) in state.bookmarks"
            :key="idx"
            class="bookmark-chip"
            :class="{ active: state.currentUrl === item.url }"
            :title="item.url"
            @click="navigateTo(item.url)"
          >
            <span class="b-icon">{{ item.icon }}</span>
            <span class="b-name">{{ item.name }}</span>
            <span
              class="b-del"
              title="删除此书签"
              @click.stop="removeBookmark(idx)"
            >
              ×
            </span>
          </button>
        </div>

        <div class="bookmarks-ops">
          <button class="add-bookmark-btn" title="收藏当前网址" @click="openAddBookmarkModal">
            + 收藏当前
          </button>
          <button class="reset-bookmark-btn" title="恢复精简预设书签" @click="resetBookmarks">
            ↺ 恢复预设
          </button>
        </div>
      </div>

      <!-- 主浏览视口区域（100% 自适应充满，不留任何黑边或多余边框） -->
      <div class="browser-viewport-wrapper" :style="{ opacity: state.opacity / 100 }">
        <!-- ⚡ 老板键伪装覆盖界面 -->
        <div v-if="state.isBossMode" class="boss-camouflage-view" @click="toggleBossMode">
          <div class="cam-terminal-header">
            <span class="cam-dot red"></span>
            <span class="cam-dot yellow"></span>
            <span class="cam-dot green"></span>
            <span class="cam-title">Administrator: Windows PowerShell (toolbox worker daemon)</span>
          </div>
          <div class="cam-terminal-body">
            <p class="cam-line">[INFO] 2026-09-22 - Loading core runtime pipeline...</p>
            <p class="cam-line">[INFO] Initializing RPC connection to cluster node [127.0.0.1:9040]</p>
            <p class="cam-line">[OK] Memory pool allocated: 256MB heap, 16 worker goroutines active.</p>
            <p class="cam-line">[DEBUG] Socket protocol verified. Network telemetry streaming...</p>
            <p class="cam-line">[INFO] Building dependency tree: 147 assets compiled in 218ms.</p>
            <p class="cam-line prompt">&gt; System diagnostic task running normally... <span class="blink">_</span></p>
          </div>
          <div class="cam-hint">（已启用一键紧急伪装，点击任意位置或右上角“恢复”切回）</div>
        </div>

        <!-- 纯净网页浏览视口（支持强制深色与小屏模式） -->
        <div
          v-else
          class="browser-viewport-frame"
          :class="{
            'force-dark': state.forceDark,
            'mobile-viewport-mode': state.isMobileMode
          }"
        >
          <!-- 加载指示条 -->
          <div v-if="state.loading" class="browser-loading-bar">
            <div class="loading-progress"></div>
          </div>

          <!-- 网页主 iframe -->
          <iframe
            v-if="state.actualIframeSrc"
            ref="iframeRef"
            :src="state.actualIframeSrc"
            class="embedded-iframe"
            sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-downloads allow-modals"
            @load="onIframeLoad"
          ></iframe>

          <div v-else class="empty-browser-placeholder">
            <div class="empty-icon">🌐</div>
            <div class="empty-title">在上方输入网址或点击书签开始浏览</div>
            <div class="empty-sub">
              智能穿透代理已准备就绪，已自动解除各大网站的 X-Frame-Options 限制并支持平滑翻页。
            </div>
          </div>
        </div>
      </div>

      <!-- 添加书签模态框 -->
      <div v-if="state.showAddBookmarkModal" class="bookmark-modal-overlay" @click.self="state.showAddBookmarkModal = false">
        <div class="bookmark-modal">
          <div class="modal-title">添加网址收藏</div>
          <div class="modal-form">
            <div class="form-item">
              <label>网站名称</label>
              <input v-model="state.newBookmark.name" type="text" placeholder="例如：笔趣阁书架" />
            </div>
            <div class="form-item">
              <label>网址 (URL)</label>
              <input v-model="state.newBookmark.url" type="text" placeholder="https://..." />
            </div>
          </div>
          <div class="modal-actions">
            <button class="modal-cancel-btn" @click="state.showAddBookmarkModal = false">取消</button>
            <button class="modal-confirm-btn" :disabled="!state.newBookmark.name || !state.newBookmark.url" @click="saveNewBookmark">保存</button>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
:deep(.tool-page) {
  gap: 0 !important;
  height: 100% !important;
  overflow: hidden !important;
}
:deep(.tool-body) {
  padding: 0 !important;
  gap: 0 !important;
  overflow: hidden !important;
  height: 100% !important;
}

.web-browser-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  background: var(--bg-card, #ffffff);
  color: var(--text, #090d16);
  overflow: hidden;
  position: relative;
  transition: background-color 0.2s ease, color 0.2s ease;
}

/* 🌟 沉浸全屏模式 */
.web-browser-container.is-immersive-fullscreen {
  position: fixed !important;
  inset: 0 !important;
  z-index: 99999 !important;
  width: 100vw !important;
  height: 100vh !important;
  background: var(--bg-card, #ffffff) !important;
}

/* 主控制栏：完全跟随工具箱主题 */
.browser-navbar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  background: var(--bg-panel, #f8fafc);
  border-bottom: 1px solid var(--border, #e2e8f0);
  flex-shrink: 0;
  overflow: visible !important; /* 确保下拉菜单浮层可以畅通向下穿透显示，绝不被裁剪 */
  position: relative;
  z-index: 100;
  white-space: nowrap;
  --wails-draggable: drag;
  -webkit-app-region: drag;
  transition: background-color 0.2s, border-color 0.2s;
}

.browser-navbar button,
.browser-navbar input,
.browser-navbar select,
.browser-navbar a {
  --wails-draggable: no-drag;
  -webkit-app-region: no-drag;
}

.browser-navbar::-webkit-scrollbar {
  height: 3px;
}
.browser-navbar::-webkit-scrollbar-thumb {
  background: var(--border, #cbd5e1);
  border-radius: 2px;
}

.nav-btn-group {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

/* 统一中文文字按钮：完美适配浅色/深色主题 */
.txt-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 28px;
  padding: 0 8px;
  border-radius: 5px;
  border: 1px solid var(--border-strong, #cbd5e1);
  background: var(--bg-elevated, #ffffff);
  color: var(--text, #1e293b);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  flex-shrink: 0;
  transition: all 0.15s ease;
  user-select: none;
}
.txt-btn:hover {
  border-color: var(--accent, #3b82f6);
  color: var(--accent, #3b82f6);
}
.txt-btn.is-active {
  background: var(--btn-active-bg, rgba(59, 130, 246, 0.15));
  border-color: var(--accent, #3b82f6);
  color: var(--accent, #2563eb);
  font-weight: 600;
}
.txt-btn.rotating {
  color: var(--accent, #3b82f6);
  font-weight: bold;
}
.txt-btn:disabled,
.pill-btn:disabled {
  opacity: 0.35 !important;
  cursor: not-allowed !important;
  border-color: var(--border, #cbd5e1) !important;
  color: var(--text-muted, #94a3b8) !important;
  pointer-events: none !important;
}

.exit-tool-btn {
  color: #64748b;
  margin-left: 2px;
}
.exit-tool-btn:hover {
  border-color: #ef4444 !important;
  color: #ef4444 !important;
  background: rgba(239, 68, 68, 0.08) !important;
}

/* 全屏沉浸按钮与小窗按钮 */
.fullscreen-btn {
  border-color: #22c55e;
  color: #16a34a;
  font-weight: 600;
}
.fullscreen-btn:hover {
  background: rgba(34, 197, 94, 0.15);
  border-color: #22c55e;
}
.fullscreen-btn.is-active {
  background: #ef4444;
  border-color: #ef4444;
  color: #ffffff;
}

/* 老板键按钮 */
.boss-btn {
  border-color: #f59e0b;
  color: #d97706;
  font-weight: 600;
}
.boss-btn:hover {
  background: rgba(245, 158, 11, 0.15);
}
.boss-btn.is-active {
  background: #ef4444;
  border-color: #ef4444;
  color: #ffffff;
}

/* 地址栏 */
.address-bar-wrap {
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 160px;
  max-width: 500px;
  height: 28px;
  background: var(--bg-input, #ffffff);
  border: 1px solid var(--border, #cbd5e1);
  border-radius: 5px;
  padding: 0 3px 0 6px;
  flex-shrink: 1;
  transition: border-color 0.2s, box-shadow 0.2s, background-color 0.2s;
}
.address-bar-wrap:focus-within {
  border-color: var(--accent, #3b82f6);
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.15);
}

.engine-select {
  border: none;
  background: transparent;
  color: var(--text-dim, #475569);
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  outline: none;
  padding-right: 2px;
}

.address-input {
  flex: 1;
  min-width: 60px;
  border: none;
  background: transparent;
  color: var(--text, #0f172a);
  font-size: 12px;
  outline: none;
}
.address-input::placeholder {
  color: var(--text-dim, #94a3b8);
  font-size: 11px;
}

.clear-btn {
  border: none;
  background: transparent;
  color: var(--text-dim, #94a3b8);
  font-size: 11px;
  cursor: pointer;
  padding: 0 4px;
}
.clear-btn:hover {
  color: var(--text, #0f172a);
}

.go-btn {
  height: 22px;
  padding: 0 8px;
  border-radius: 4px;
  border: none;
  background: var(--accent, #3b82f6);
  color: #ffffff;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}
.go-btn:hover {
  opacity: 0.88;
}

/* 右侧控制区 */
.feature-controls {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
  position: relative;
}

.refresh-select {
  height: 28px;
  border-radius: 5px;
  border: 1px solid var(--border-strong, #cbd5e1);
  background: var(--bg-elevated, #ffffff);
  color: var(--text, #1e293b);
  font-size: 11px;
  padding: 0 4px;
  cursor: pointer;
}

/* 摸鱼透明度内联控制条 */
.opacity-control-wrap {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.inline-opacity-panel {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 8px;
  background: var(--bg-card, #ffffff);
  border: 1px solid var(--border-strong, #cbd5e1);
  border-radius: 5px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
  animation: fadeInOpacity 0.15s ease-out;
}

@keyframes fadeInOpacity {
  from {
    opacity: 0;
    transform: scaleX(0.85);
  }
  to {
    opacity: 1;
    transform: scaleX(1);
  }
}

.opacity-val-badge {
  font-size: 11px;
  font-weight: 600;
  color: var(--accent, #3b82f6);
  min-width: 32px;
  text-align: center;
}

.opacity-slider {
  width: 75px;
  height: 4px;
  accent-color: var(--accent, #3b82f6);
  cursor: pointer;
}

.opacity-quick-btn {
  border: none;
  background: var(--bg-panel, #f1f5f9);
  color: var(--text-dim, #64748b);
  font-size: 10px;
  padding: 2px 5px;
  border-radius: 3px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}
.opacity-quick-btn:hover {
  background: var(--accent, #3b82f6);
  color: #ffffff;
}

/* 书签栏 */
.bookmarks-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 10px;
  background: var(--bg-panel, #ffffff);
  border-bottom: 1px solid var(--border, #e2e8f0);
  flex-shrink: 0;
  gap: 8px;
}
.bookmarks-scroll {
  display: flex;
  align-items: center;
  gap: 5px;
  overflow-x: auto;
}
.bookmark-chip {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 2px 7px;
  border-radius: 10px;
  border: 1px solid #cbd5e1;
  background: #f8fafc;
  color: #1e293b;
  font-size: 11px;
  cursor: pointer;
  white-space: nowrap;
}
.bookmark-chip:hover {
  border-color: #3b82f6;
  background: #eff6ff;
  color: #1d4ed8;
}
.bookmark-chip.active {
  background: #3b82f6;
  color: #fff;
  border-color: #3b82f6;
}
.b-del {
  font-size: 13px;
  margin-left: 3px;
  color: #94a3b8;
  border-radius: 50%;
  width: 14px;
  height: 14px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
  line-height: 1;
}
.b-del:hover {
  background: #ef4444;
  color: #ffffff;
}
.bookmarks-ops {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}
.add-bookmark-btn {
  border: none;
  background: transparent;
  color: #2563eb;
  font-size: 11px;
  cursor: pointer;
  white-space: nowrap;
  font-weight: 500;
}
.add-bookmark-btn:hover {
  color: #1d4ed8;
}
.reset-bookmark-btn {
  border: none;
  background: transparent;
  color: #64748b;
  font-size: 11px;
  cursor: pointer;
  white-space: nowrap;
}
.reset-bookmark-btn:hover {
  color: #ef4444;
}

/* 主浏览视口区域（100% 充满，不留任何边隙） */
.browser-viewport-wrapper {
  flex: 1;
  display: flex;
  width: 100%;
  height: 100%;
  background: #ffffff;
  overflow: hidden;
  position: relative;
  transition: opacity 0.2s;
}

.browser-viewport-frame {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  position: relative;
  background: #ffffff;
}


/* 强制深色按钮高亮状态 */
.dark-btn.is-active {
  background: #312e81 !important;
  border-color: #6366f1 !important;
  color: #c7d2fe !important;
  font-weight: 600;
  box-shadow: 0 0 8px rgba(99, 102, 241, 0.4);
}

/* 📱 小屏模式切换按钮高亮 */
.mobile-mode-btn.is-active {
  background: rgba(16, 185, 129, 0.15) !important;
  border-color: #10b981 !important;
  color: #059669 !important;
  font-weight: 600;
}

/* ⋯ 更多操作菜单浮层 */
.more-menu-wrapper {
  position: relative;
  display: inline-flex;
}

/* 浮层透明点击拦截遮罩：防止点击被 iframe 捕获，点击任意空白顺畅收起 */
.more-menu-backdrop {
  position: fixed;
  inset: 0;
  z-index: 998;
  background: transparent;
}

.more-dropdown-panel {
  position: absolute;
  top: calc(100% + 5px);
  right: 0;
  width: 195px;
  background: var(--bg-card, #ffffff);
  border: 1px solid var(--border-strong, #cbd5e1);
  border-radius: 8px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.22);
  padding: 6px;
  z-index: 1000;
  display: flex;
  flex-direction: column;
  gap: 2px;
  animation: dropdownAnim 0.15s ease-out;
}

@keyframes dropdownAnim {
  from {
    opacity: 0;
    transform: translateY(-6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.dropdown-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: 5px;
  font-size: 12px;
  color: var(--text, #1e293b);
  cursor: pointer;
  transition: background 0.12s, color 0.12s;
  user-select: none;
}

.dropdown-item:hover {
  background: var(--bg-panel, #f1f5f9);
  color: var(--accent, #3b82f6);
}

.d-icon {
  font-size: 13px;
  min-width: 16px;
  text-align: center;
}

.dropdown-divider {
  height: 1px;
  background: var(--border, #e2e8f0);
  margin: 4px 0;
}

.refresh-dropdown-item {
  cursor: default;
}
.refresh-dropdown-item:hover {
  background: transparent;
  color: inherit;
}

.dropdown-select {
  height: 22px;
  border-radius: 4px;
  border: 1px solid var(--border-strong, #cbd5e1);
  background: var(--bg-elevated, #ffffff);
  color: var(--text, #1e293b);
  font-size: 11px;
  padding: 0 4px;
  margin-left: auto;
  cursor: pointer;
}

/* 📱 无论何种模式，网页始终 100% 严丝合缝贴合窗口，窗口多大网页就多大，绝无多余黑边！ */
.browser-viewport-wrapper {
  flex: 1;
  height: 100%;
  width: 100%;
  overflow: hidden !important;
  position: relative;
}

.browser-viewport-frame,
.browser-viewport-frame.mobile-viewport-mode {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  position: relative;
  background: #ffffff;
  overflow: hidden !important;
}

.browser-viewport-frame.force-dark {
  background: #21252b !important;
}

.embedded-iframe,
.browser-viewport-frame.mobile-viewport-mode .embedded-iframe {
  flex: 1;
  width: 100% !important;
  max-width: 100% !important;
  height: 100% !important;
  border: none !important;
  margin: 0 !important;
  box-shadow: none !important;
  background: #21252b !important;
  overflow-x: hidden !important;
}

.browser-viewport-frame.force-dark .embedded-iframe {
  background: #21252b !important;
  filter: none !important;
}

/* 🌟 沉浸模式：顶部鼠标触碰智能感应滑出栏与极简悬浮胶囊 */
.immersive-top-bar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 48px;
  z-index: 100000;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  pointer-events: none;
}

.immersive-controls-pill {
  pointer-events: none;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  padding: 4px 8px;
  background: rgba(15, 23, 42, 0.95);
  backdrop-filter: blur(12px);
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 20px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
  transform: translateY(-100%);
  opacity: 0;
  transition: all 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}

.immersive-top-bar:hover .immersive-controls-pill,
.immersive-controls-pill:hover {
  pointer-events: auto;
  transform: translateY(0);
  opacity: 1;
}

.pill-btn {
  border: none;
  background: rgba(255, 255, 255, 0.1);
  color: #f1f5f9;
  font-size: 11px;
  font-weight: 500;
  padding: 3px 9px;
  border-radius: 12px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s ease;
}

.pill-btn:hover {
  background: rgba(255, 255, 255, 0.25);
  color: #ffffff;
}

.pill-btn.active {
  background: #3b82f6;
  color: #ffffff;
}

.exit-pill-btn {
  background: #ef4444;
  color: #ffffff;
  font-weight: 600;
}
.exit-pill-btn:hover {
  background: #dc2626;
}

/* 沉浸模式极简半透明右下角退出微型角标 */
.immersive-exit-corner-btn {
  position: fixed;
  bottom: 12px;
  right: 12px;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.15);
  background: rgba(0, 0, 0, 0.25);
  backdrop-filter: blur(8px);
  color: rgba(255, 255, 255, 0.5);
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  z-index: 99999;
  opacity: 0.12;
  transition: all 0.2s ease;
  user-select: none;
}
.immersive-exit-corner-btn:hover {
  background: #ef4444;
  color: #ffffff;
  opacity: 1;
  transform: scale(1.1);
}

/* 响应式适配：窗口缩小后自动收纳次要按钮，保证好操作 */
@media (max-width: 900px) {
  .desktop-only-btn {
    display: none !important;
  }
}

@media (max-width: 640px) {
  .btn-text {
    display: none !important;
  }
  .nav-icon-btn,
  .txt-btn {
    padding: 0 6px !important;
  }
  .engine-select {
    display: none !important;
  }
  .address-bar-wrap {
    min-width: 110px !important;
  }
}

@media (max-width: 440px) {
  .browser-navbar {
    padding: 4px 6px;
    gap: 4px;
  }
  .feature-controls {
    gap: 3px;
  }
}

/* 主 iframe：彻底撑满整个屏幕宽度与高度，原色真实渲染 */
.embedded-iframe {
  flex: 1;
  width: 100%;
  height: 100%;
  border: none;
  background: #ffffff;
}

/* 加载指示条 */
.browser-loading-bar {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: rgba(59, 130, 246, 0.2);
  z-index: 10;
  overflow: hidden;
}
.loading-progress {
  width: 40%;
  height: 100%;
  background: #3b82f6;
  animation: progressAnim 1.2s infinite ease-in-out;
}
@keyframes progressAnim {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(300%); }
}

/* 空状态 */
.empty-browser-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #64748b;
  padding: 20px;
  text-align: center;
}
.empty-icon {
  font-size: 48px;
  margin-bottom: 8px;
}
.empty-title {
  font-size: 15px;
  font-weight: 600;
  color: #1e293b;
  margin-bottom: 4px;
}
.empty-sub {
  font-size: 12px;
  color: #64748b;
  max-width: 380px;
  line-height: 1.5;
}

/* 老板键伪装控制台 */
.boss-camouflage-view {
  position: absolute;
  inset: 0;
  background: #0c1021;
  color: #10b981;
  font-family: 'Consolas', 'Courier New', monospace;
  padding: 16px;
  display: flex;
  flex-direction: column;
  z-index: 99;
  cursor: pointer;
  user-select: none;
}
.cam-terminal-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-bottom: 10px;
  border-bottom: 1px solid #1e293b;
  margin-bottom: 10px;
}
.cam-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
}
.cam-dot.red { background: #ef4444; }
.cam-dot.yellow { background: #f59e0b; }
.cam-dot.green { background: #10b981; }
.cam-title {
  font-size: 11px;
  color: #94a3b8;
  margin-left: 6px;
}
.cam-terminal-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12px;
  line-height: 1.5;
}
.cam-line.prompt {
  color: #38bdf8;
  margin-top: 8px;
}
.blink {
  animation: blinkAnim 0.8s infinite;
}
@keyframes blinkAnim {
  50% { opacity: 0; }
}
.cam-hint {
  font-size: 11px;
  color: #475569;
  text-align: right;
}

/* 书签弹窗 */
.bookmark-modal-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}
.bookmark-modal {
  width: 340px;
  background: #ffffff;
  border: 1px solid #cbd5e1;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.2);
}
.modal-title {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 12px;
  color: #0f172a;
}
.modal-form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.form-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.form-item label {
  font-size: 11px;
  color: #64748b;
}
.form-item input {
  height: 30px;
  border: 1px solid #cbd5e1;
  border-radius: 5px;
  background: #ffffff;
  color: #0f172a;
  padding: 0 8px;
  font-size: 12px;
  outline: none;
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
}
.modal-cancel-btn {
  padding: 5px 12px;
  border: 1px solid #cbd5e1;
  border-radius: 5px;
  background: transparent;
  color: #64748b;
  cursor: pointer;
  font-size: 11px;
}
.modal-confirm-btn {
  padding: 5px 14px;
  border: none;
  border-radius: 5px;
  background: #3b82f6;
  color: #fff;
  cursor: pointer;
  font-size: 11px;
}
</style>
