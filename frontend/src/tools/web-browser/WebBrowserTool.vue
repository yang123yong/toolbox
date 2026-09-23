<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { OpenToolInNewWindow } from '@wailsjs/go/main/App'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, silentRun } = useToolRunner('web-browser')
const { copied, copy } = useClipboard()

// 预设常用常刷网站列表
const DEFAULT_BOOKMARKS = [
  { name: '今日热榜', url: 'https://tophub.today/', icon: '🔥' },
  { name: '知乎日报', url: 'https://daily.zhihu.com/', icon: '📰' },
  { name: 'V2EX', url: 'https://v2ex.com/', icon: '💬' },
  { name: '掘金', url: 'https://juejin.cn/', icon: '💎' },
  { name: '36氪', url: 'https://36kr.com/', icon: '🚀' },
  { name: '少数派', url: 'https://sspai.com/', icon: '⚡' },
  { name: '微博热搜', url: 'https://s.weibo.com/top/summary', icon: '👀' },
  { name: 'GitHub 趋势', url: 'https://github.com/trending', icon: '🐙' },
  { name: '必应搜索', url: 'https://cn.bing.com/', icon: '🔍' },
  { name: '百度一下', url: 'https://www.baidu.com/', icon: '🐾' },
  { name: 'Go 语言文档', url: 'https://pkg.go.dev/', icon: '🐹' },
  { name: 'MDN Web', url: 'https://developer.mozilla.org/zh-CN/', icon: '🌐' },
]

const STORAGE_KEY_BOOKMARKS = 'toolbox_webbrowser_bookmarks'
const STORAGE_KEY_LAST_URL = 'toolbox_webbrowser_last_url'

// 读取本地书签
function loadBookmarks() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_BOOKMARKS)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed) && parsed.length > 0) return parsed
    }
  } catch (e) {
    console.error('加载书签失败:', e)
  }
  return DEFAULT_BOOKMARKS
}

const state = reactive({
  // 浏览地址状态
  inputUrl: 'https://tophub.today/',
  currentUrl: 'https://tophub.today/',
  actualIframeSrc: '',
  loading: false,

  // 模式控制
  useProxy: true,            // 默认开启智能穿透代理（解除 X-Frame-Options 与防嵌入拦截）
  viewport: 'full',          // 默认一律满屏铺满，不留任何死边框
  opacity: 100,              // 透明度 20 ~ 100
  showOpacitySlider: false,  // 是否展开透明度调节滑块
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

  // 快捷搜索引擎
  searchEngine: 'bing',      // 'bing' | 'baidu' | 'google'
})

const iframeRef = ref(null)
let autoRefreshTimer = null
let countdownTimer = null

// 计算实际加载的目标 URL（代理模式 vs 直连模式）
const computedIframeSrc = computed(() => {
  if (!state.currentUrl) return ''
  if (state.useProxy && state.proxyBaseUrl) {
    return `${state.proxyBaseUrl}${encodeURIComponent(state.currentUrl)}`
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

// 切换沉浸全屏模式
function toggleImmersive() {
  state.isImmersive = !state.isImmersive
}

// 在独立小窗口中打开（可以随意缩小拖到角落）
async function openInNewWindow() {
  try {
    await OpenToolInNewWindow('web-browser')
  } catch (err) {
    console.error('弹出独立窗口失败:', err)
  }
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

// iframe 加载完成回调
function onIframeLoad() {
  state.loading = false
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

onMounted(async () => {
  window.addEventListener('keydown', handleKeydown)
  await initProxy()
  const savedUrl = localStorage.getItem(STORAGE_KEY_LAST_URL)
  if (savedUrl) {
    state.inputUrl = savedUrl
    state.currentUrl = savedUrl
  }
  state.actualIframeSrc = computedIframeSrc.value
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  if (autoRefreshTimer) clearInterval(autoRefreshTimer)
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :hide-header="state.hideHeaderCard"
    :hide-footer="state.isImmersive"
    @back="emit('back')"
    @open-doc="emit('open-doc')"
  >
    <div
      class="web-browser-container"
      :class="{ 'is-immersive-fullscreen': state.isImmersive }"
    >
      <!-- 主导航控制栏（保证所有按钮都有清晰可见的文字与高对比度） -->
      <div class="browser-navbar">
        <!-- 导航基础动作组 -->
        <div class="nav-btn-group">
          <button class="txt-btn" title="返回工具列表" @click="emit('back')">
            ← 返回
          </button>
          <button class="txt-btn" title="回到主页" @click="goHome">
            ⌂ 主页
          </button>
          <button class="txt-btn" :class="{ rotating: state.loading }" title="刷新页面" @click="refreshCurrent">
            ⟳ 刷新
          </button>
          <button
            class="txt-btn info-btn"
            :class="{ active: !state.hideHeaderCard }"
            :title="state.hideHeaderCard ? '展开工具箱说明卡片' : '折叠工具箱说明卡片（推荐折叠，获得最大视野）'"
            @click="state.hideHeaderCard = !state.hideHeaderCard"
          >
            {{ state.hideHeaderCard ? 'ℹ 展开说明' : '▲ 折叠说明' }}
          </button>
        </div>

        <!-- 智能地址栏 -->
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
        </div>

        <!-- 右侧核心功能组（全部带清晰文字！） -->
        <div class="feature-controls">
          <!-- 穿透代理开关 -->
          <button
            class="txt-btn mode-btn"
            :class="{ 'is-active': state.useProxy }"
            :title="state.useProxy ? '已开启穿透代理（解除目标网站防嵌入限制并智能代理翻页）' : '原网直连模式'"
            @click="toggleProxy"
          >
            {{ state.useProxy ? '🚀 穿透中' : '🔗 直连' }}
          </button>

          <!-- 书签抽屉开关 -->
          <button
            class="txt-btn"
            :class="{ 'is-active': state.showBookmarks }"
            title="常用网址书签栏"
            @click="state.showBookmarks = !state.showBookmarks"
          >
            🔖 书签
          </button>

          <!-- 摸鱼透明度 -->
          <button
            class="txt-btn"
            :class="{ 'is-active': state.showOpacitySlider }"
            title="调节摸鱼透明度"
            @click="state.showOpacitySlider = !state.showOpacitySlider"
          >
            🕶️ 隐身{{ state.opacity < 100 ? ` (${state.opacity}%)` : '' }}
          </button>

          <div v-if="state.showOpacitySlider" class="opacity-popover">
            <span class="popover-label">{{ state.opacity }}%</span>
            <input
              v-model.number="state.opacity"
              type="range"
              min="20"
              max="100"
              step="5"
              class="opacity-slider"
            />
          </div>

          <!-- 自动定时刷新 -->
          <select
            class="refresh-select"
            :value="state.autoRefreshInterval"
            title="自动定时刷新"
            @change="handleAutoRefreshChange"
          >
            <option :value="0">⏱️ 不刷新</option>
            <option :value="15">15秒</option>
            <option :value="30">30秒</option>
            <option :value="60">1分钟</option>
          </select>

          <!-- ⚡ 老板键 -->
          <button
            class="txt-btn boss-btn"
            :class="{ 'is-active': state.isBossMode }"
            title="⚡ 一键紧急伪装成控制台，再次点击恢复"
            @click="toggleBossMode"
          >
            ⚡ {{ state.isBossMode ? '恢复' : '伪装' }}
          </button>

          <!-- ⛶ 沉浸全屏（看小说神器） -->
          <button
            class="txt-btn fullscreen-btn"
            :class="{ 'is-active': state.isImmersive }"
            :title="state.isImmersive ? '退出沉浸全屏 (按 Esc)' : '开启沉浸全屏 (按 F11)，100% 满屏看网页！'"
            @click="toggleImmersive"
          >
            {{ state.isImmersive ? '⛶ 退出全屏' : '⛶ 全屏沉浸' }}
          </button>

          <!-- 🗗 独立小窗口（摸鱼随意拖放） -->
          <button
            class="txt-btn popout-btn"
            title="弹出为独立小窗口（可以缩得很小拖到桌面任意角落）"
            @click="openInNewWindow"
          >
            🗗 独立小窗
          </button>
        </div>
      </div>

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
              v-if="item.category === '我的收藏'"
              class="b-del"
              title="删除此收藏"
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

        <!-- 纯净网页浏览视口 -->
        <div v-else class="browser-viewport-frame">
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
  overflow-x: auto;
  white-space: nowrap;
  transition: background-color 0.2s, border-color 0.2s;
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

/* 浮动透明度调节条 */
.opacity-popover {
  position: absolute;
  top: 34px;
  right: 180px;
  background: var(--bg-card, #ffffff);
  border: 1px solid var(--border-strong, #cbd5e1);
  border-radius: 6px;
  padding: 6px 10px;
  box-shadow: var(--shadow, 0 8px 16px rgba(0,0,0,0.15));
  display: flex;
  align-items: center;
  gap: 6px;
  z-index: 100;
}
.popover-label {
  font-size: 11px;
  color: var(--text-dim, #475569);
  min-width: 36px;
}
.opacity-slider {
  width: 80px;
  height: 4px;
  accent-color: var(--accent, #3b82f6);
  cursor: pointer;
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
  font-size: 12px;
  margin-left: 2px;
  color: #94a3b8;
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
