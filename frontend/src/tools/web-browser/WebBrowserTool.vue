<!-- WebBrowserTool.vue：内嵌网页浏览器主入口组件，整合导航栏、视口与书签管理 -->
<script setup>
import { writeStorage } from '../../utils/storage.js'

import { computed, inject, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'
import { WindowSetMinSize } from '@wailsjs/runtime/runtime'

import './styles/web-browser.css'
import { STORAGE_KEY_LAST_URL, useBrowserNavigation } from './composables/useBrowserNavigation.js'
import { useBrowserBookmarks } from './composables/useBrowserBookmarks.js'
import { useBrowserModes } from './composables/useBrowserModes.js'
import { useBrowserProxy } from './composables/useBrowserProxy.js'

import BrowserNavbar from './components/BrowserNavbar.vue'
import BrowserFeatureControls from './components/BrowserFeatureControls.vue'
import BrowserBookmarksBar from './components/BrowserBookmarksBar.vue'
import BrowserViewport from './components/BrowserViewport.vue'
import BrowserAddBookmarkModal from './components/BrowserAddBookmarkModal.vue'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const isStandalone = inject('isStandalone', ref(false))
const hideTitleBar = inject('hideTitleBar', ref(false))

const { silentRun } = useToolRunner('web-browser')
const { copy } = useClipboard()
const { launchTool: launchStandaloneTool } = useStandaloneLauncher()

// 1. 导航与历史栈
const { navState, pushHistory, navigateTo, goBack, goForward, goHome } = useBrowserNavigation()

// 2. 书签收藏夹
const { bookmarkState, openAddBookmarkModal, saveNewBookmark, removeBookmark, resetBookmarks } = useBrowserBookmarks()

const viewportRef = ref(null)
const iframeRef = computed(() => viewportRef.value?.iframeRef || null)

// 3. 模式控制
const {
  modeState,
  toggleForceDark,
  toggleMobileMode,
  toggleHideScrollbar,
  toggleMoreMenu,
  toggleImmersive,
  toggleBossMode,
  handleAutoRefreshChange,
} = useBrowserModes({
  isStandalone,
  onSyncDark: () => syncDarkModeToIframe(iframeRef.value),
  onSyncScrollbar: () => syncScrollbarToIframe(iframeRef.value),
  onRefreshCurrent: () => refreshCurrent(),
})

// 4. 穿透代理通信
const {
  proxyState,
  computedIframeSrc,
  refreshCurrent,
  toggleProxy,
  initProxy,
  syncDarkModeToIframe,
  syncScrollbarToIframe,
} = useBrowserProxy({
  silentRun,
  navState,
  modeState,
})

// 沉浸全屏时，独立窗口中隐藏原生顶栏
watch(
  () => modeState.isImmersive,
  (val) => {
    if (isStandalone.value) {
      hideTitleBar.value = Boolean(val)
    }
  },
  { immediate: true }
)

function handleNavigate(url) {
  navigateTo(url, () => {
    nextTick(() => {
      proxyState.actualIframeSrc = computedIframeSrc.value
    })
  })
}

function handleGoBack() {
  goBack(iframeRef.value, () => {
    nextTick(() => {
      proxyState.actualIframeSrc = computedIframeSrc.value
    })
  })
}

function handleGoForward() {
  goForward(iframeRef.value, () => {
    nextTick(() => {
      proxyState.actualIframeSrc = computedIframeSrc.value
    })
  })
}

async function openInNewWindow() {
  await launchStandaloneTool('web-browser', '内嵌网页浏览器')
}

async function openInSystemBrowser() {
  if (!navState.currentUrl) return
  try {
    await silentRun({ action: 'open-external', url: navState.currentUrl })
  } catch (err) {
    console.error('调用系统默认浏览器失败:', err)
  }
  modeState.showMoreMenu = false
}

function onIframeLoad() {
  navState.loading = false
  syncScrollbarToIframe(iframeRef.value)
  syncDarkModeToIframe(iframeRef.value)
}

function handleKeydown(e) {
  if (e.key === 'Escape') {
    if (modeState.isImmersive) {
      modeState.isImmersive = false
      return
    }
    if (modeState.showMoreMenu) modeState.showMoreMenu = false
    if (bookmarkState.showBookmarks) bookmarkState.showBookmarks = false
  }
  if (e.key === 'F11') {
    e.preventDefault()
    toggleImmersive()
  }
}

function handleDocumentClick(e) {
  if (modeState.showMoreMenu && !e.target.closest('.more-menu-wrapper')) {
    modeState.showMoreMenu = false
  }
}

function handleWindowMessage(e) {
  if (e.data && e.data.type === 'toolbox_web_nav' && e.data.url) {
    navState.inputUrl = e.data.url
    navState.currentUrl = e.data.url
    pushHistory(e.data.url)
    try {
      writeStorage('web-browser', STORAGE_KEY_LAST_URL, e.data.url)
    } catch (err) {}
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
  if (savedUrl && !savedUrl.includes('tophub.today') && !savedUrl.includes('biquge')) {
    navState.inputUrl = savedUrl
    navState.currentUrl = savedUrl
    pushHistory(savedUrl)
  } else {
    navState.inputUrl = 'https://cn.bing.com/'
    navState.currentUrl = 'https://cn.bing.com/'
    pushHistory(navState.currentUrl)
  }
  proxyState.actualIframeSrc = computedIframeSrc.value
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('message', handleWindowMessage)
  document.removeEventListener('click', handleDocumentClick)
  if (hideTitleBar.value) hideTitleBar.value = false
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :hide-header="modeState.hideHeaderCard"
    :hide-footer="modeState.isImmersive"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div
      class="web-browser-container"
      :class="{ 'is-immersive-fullscreen': modeState.isImmersive }"
    >
      <!-- 主导航控制栏 -->
      <BrowserNavbar
        v-show="!modeState.isImmersive"
        :nav-state="navState"
        :is-standalone="isStandalone"
        :is-mobile-mode="modeState.isMobileMode"
        @back="handleGoBack"
        @forward="handleGoForward"
        @refresh="refreshCurrent"
        @home="() => handleNavigate('https://cn.bing.com/')"
        @navigate="handleNavigate"
        @copy-url="(url) => copy(url, '已复制当前网页链接')"
      >
        <template #controls>
          <BrowserFeatureControls
            :mode-state="modeState"
            :use-proxy="proxyState.useProxy"
            :show-bookmarks="bookmarkState.showBookmarks"
            @toggle-mobile="toggleMobileMode"
            @toggle-dark="toggleForceDark"
            @toggle-more-menu="toggleMoreMenu"
            @close-more-menu="modeState.showMoreMenu = false"
            @go-home="() => handleNavigate('https://cn.bing.com/')"
            @toggle-bookmarks="bookmarkState.showBookmarks = !bookmarkState.showBookmarks"
            @toggle-proxy="toggleProxy"
            @toggle-immersive="toggleImmersive"
            @open-new-window="openInNewWindow"
            @open-system-browser="openInSystemBrowser"
            @toggle-scrollbar="toggleHideScrollbar"
            @toggle-boss="toggleBossMode"
            @toggle-header-card="modeState.hideHeaderCard = !modeState.hideHeaderCard"
            @auto-refresh-change="handleAutoRefreshChange"
          />
        </template>
      </BrowserNavbar>

      <!-- 书签栏 -->
      <BrowserBookmarksBar
        :bookmarks="bookmarkState.bookmarks"
        :current-url="navState.currentUrl"
        :show="bookmarkState.showBookmarks"
        @navigate="handleNavigate"
        @remove-bookmark="removeBookmark"
        @open-add-modal="() => openAddBookmarkModal(navState.currentUrl)"
        @reset-bookmarks="resetBookmarks"
      />

      <!-- 浏览视口与伪装终端 -->
      <BrowserViewport
        ref="viewportRef"
        :mode-state="modeState"
        :actual-iframe-src="proxyState.actualIframeSrc"
        :loading="navState.loading"
        @toggle-immersive="toggleImmersive"
        @toggle-boss="toggleBossMode"
        @iframe-load="onIframeLoad"
      />

      <!-- 添加书签模态框 -->
      <BrowserAddBookmarkModal
        :show="bookmarkState.showAddBookmarkModal"
        :new-bookmark="bookmarkState.newBookmark"
        @close="bookmarkState.showAddBookmarkModal = false"
        @save="saveNewBookmark"
      />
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
</style>
