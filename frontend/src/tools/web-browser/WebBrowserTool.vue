<!-- WebBrowserTool.vue：内嵌网页浏览器主入口组件，整合导航栏、视口与书签管理 -->
<script setup>
import { writeStorage } from '../../utils/storage.js'

import { computed, inject, nextTick, onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'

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

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const isStandalone = inject('isStandalone', ref(false))
const isToolActive = useToolActive('web-browser')

const { state: runner, silentRun } = useToolRunner('web-browser')
const { copy } = useClipboard()
const { showToast } = useToast()
const { launchTool: launchStandaloneTool } = useStandaloneLauncher()

const { navState, pushHistory, navigateTo, goBack, goForward } = useBrowserNavigation()
const { bookmarkState, openAddBookmarkModal, saveNewBookmark, removeBookmark, resetBookmarks } = useBrowserBookmarks()

// 卸载会停止后端代理并丢失当前网页状态，存在浏览页面时禁止后台冷标签卸载
useTabDiscardGuard('web-browser', () => Boolean(navState.currentUrl))

const viewportRef = ref(null)
const iframeRef = computed(() => viewportRef.value?.iframeRef || null)

const {
  modeState,
  toggleForceDark,
  toggleMobileMode,
  toggleMoreMenu,
} = useBrowserModes({
  onSyncDark: () => syncDarkModeToIframe(iframeRef.value),
  onRefreshCurrent: () => refreshCurrent(),
})

const {
  proxyState,
  computedIframeSrc,
  refreshCurrent,
  toggleProxy,
  initProxy,
  stopProxy,
  syncDarkModeToIframe,
} = useBrowserProxy({
  silentRun,
  navState,
  modeState,
})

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
  modeState.showMoreMenu = false
  if (!navState.currentUrl) return
  const res = await silentRun({ action: 'open-external', url: navState.currentUrl })
  if (!res) {
    showToast(runner.error || '调用系统默认浏览器失败', 'error')
  }
}

function onIframeLoad() {
  navState.loading = false
  syncDarkModeToIframe(iframeRef.value)
}

function handleKeydown(e) {
  if (!isToolActive.value) return
  if (e.key === 'Escape') {
    if (modeState.showMoreMenu) modeState.showMoreMenu = false
    if (bookmarkState.showBookmarks) bookmarkState.showBookmarks = false
  }
}

function handleDocumentClick(e) {
  if (modeState.showMoreMenu && !e.target.closest('.more-menu-wrapper')) {
    modeState.showMoreMenu = false
  }
}

function handleWindowMessage(e) {
  // 仅接受来自内嵌视口 iframe 的导航同步消息，拒绝其他窗口/iframe 伪造
  if (!iframeRef.value || e.source !== iframeRef.value.contentWindow) return
  if (e.data && e.data.type === 'toolbox_web_nav' && e.data.url) {
    navState.inputUrl = e.data.url
    navState.currentUrl = e.data.url
    pushHistory(e.data.url)
    try {
      writeStorage('web-browser', STORAGE_KEY_LAST_URL, e.data.url)
    } catch {}
  }
}

onMounted(async () => {
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('message', handleWindowMessage)
  window.addEventListener('beforeunload', stopProxy)
  document.addEventListener('click', handleDocumentClick)

  await initProxy()

  const savedUrl = localStorage.getItem(STORAGE_KEY_LAST_URL)
  const initialUrl = savedUrl && /^https?:\/\//i.test(savedUrl) ? savedUrl : 'https://cn.bing.com/'
  navState.inputUrl = initialUrl
  navState.currentUrl = initialUrl
  pushHistory(initialUrl)
  proxyState.actualIframeSrc = computedIframeSrc.value
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('message', handleWindowMessage)
  window.removeEventListener('beforeunload', stopProxy)
  document.removeEventListener('click', handleDocumentClick)
  stopProxy()
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="web-browser-container">
      <BrowserNavbar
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
            @open-new-window="openInNewWindow"
            @open-system-browser="openInSystemBrowser"
          />
        </template>
      </BrowserNavbar>

      <BrowserBookmarksBar
        :bookmarks="bookmarkState.bookmarks"
        :current-url="navState.currentUrl"
        :show="bookmarkState.showBookmarks"
        @navigate="handleNavigate"
        @remove-bookmark="removeBookmark"
        @open-add-modal="() => openAddBookmarkModal(navState.currentUrl)"
        @reset-bookmarks="resetBookmarks"
      />

      <BrowserViewport
        ref="viewportRef"
        :mode-state="modeState"
        :actual-iframe-src="proxyState.actualIframeSrc"
        :loading="navState.loading"
        @iframe-load="onIframeLoad"
      />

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
