<!-- App.vue: 工具箱前端主入口视图，组装标题栏、侧边栏导航、顶栏搜索、标签栏与各工具视图路由 -->
<script setup>
import {computed, defineAsyncComponent, onMounted, provide, ref, watch} from 'vue'
import SideBar from '@/components/SideBar.vue'
import TitleBar from '@/components/TitleBar.vue'
import CommandPaletteModal from '@/components/CommandPaletteModal.vue'
import ToolGrid from '@/components/ToolGrid.vue'
import WelcomeView from '@/components/WelcomeView.vue'
import StandaloneLaunchOverlay from '@/components/StandaloneLaunchOverlay.vue'
import ShortcutPromptModal from '@/components/ShortcutPromptModal.vue'
// 桌宠、设置弹窗与文档弹窗仅在对应场景使用，改为异步组件按需加载，减小主窗口首屏包体
const ToolSettingsModal = defineAsyncComponent(() => import('@/components/ToolSettingsModal.vue'))
const DocViewerModal = defineAsyncComponent(() => import('@/components/DocViewerModal.vue'))
const Pet = defineAsyncComponent(() => import('@/pet/components/Pet.vue'))
import {resolveToolComponent} from '@/tools/index.js'
import {useCatalog} from '@/composables/useCatalog.js'
import {usePreferences} from '@/composables/usePreferences.js'
import {useToast} from '@/composables/useToast.js'
import {useLicense} from '@/composables/useLicense.js'
import {WindowSetTitle} from '@wailsjs/runtime/runtime'
import {enablePetModeDocument, parseToolTarget, resolveStandaloneWindowTitle, runAppStartup} from '@/composables/appStartup.js'
import {useAppNavigation} from '@/composables/useAppNavigation.js'
import {useTabKeepAlive} from '@/composables/useTabKeepAlive.js'
import {useAppSession} from '@/composables/useAppSession.js'
import {useAppCatalogViews} from '@/composables/useAppCatalogViews.js'
import {createAppKeydownHandler} from '@/composables/useAppHotkeys.js'
import {useAppSystemEvents} from '@/composables/useAppSystemEvents.js'
import {useShortcutPrompt} from '@/composables/useShortcutPrompt.js'
import {useGlobalFileDrop} from '@/composables/useGlobalFileDrop.js'

// 工具目录与用户偏好都是模块级单例，各组件共享同一份数据
const {allCatalog, catalog, navGroups, byId, error, load, search} = useCatalog()
const {favorites, recent, collapsed, isToolVisible, toggleFavorite, pushRecent, prune, toggleCollapsed, compactHeader, restoreSession} = usePreferences()
const {toastMessage, toastType, toastVisible, showToast} = useToast()
const {licenseStatus, loadLicenseStatus} = useLicense()

const urlParams = typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null
const urlTool = urlParams ? (urlParams.get('tool') || urlParams.get('standalone') || '') : ''
const parsedInitial = parseToolTarget(urlTool)
const isPetMode = ref(parsedInitial.toolId === 'pet' || (urlParams && urlParams.get('pet') === '1'))
if (isPetMode.value) {
    enablePetModeDocument()
}
const subMode = ref(parsedInitial.subMode)
provide('subMode', subMode)

// 启动就绪状态：在确定为主窗口或独立窗口前不提前渲染主界面骨架，彻底杜绝闪现
const startupChecked = ref(false)
// 会话恢复栅栏：在启动恢复完成前阻止 watcher 覆盖上次退出前保留的工具窗口状态
const sessionRestored = ref(false)

// 独立窗口模式状态，注入给下游组件（如 ToolLayout）使用
const isStandalone = ref(Boolean(parsedInitial.toolId))
const hideTitleBar = ref(false)

const {
    activeId,
    view,
    listMode,
    activeCategory,
    paletteOpen,
    paletteQuery,
    notice,
    settingsOpen,
    settingsTab,
    docViewerOpen,
    currentDocPath,
    currentDocToolName,
    openTabs,
    activeTabId,
    previousTool,
    openSettings,
    openTool,
    selectTab,
    closeTab,
    closeOthers,
    closeRight,
    closeAll,
    openList,
    goHome,
    goBack,
    handleSidebarSelect,
    handleOpenDoc,
} = useAppNavigation({parsedInitial, byId, licenseStatus, pushRecent, showToast, isStandalone})

provide('isStandalone', isStandalone)
provide('activeTabId', activeTabId)
provide('hideTitleBar', hideTitleBar)
provide('openTool', openTool)
provide('previousTool', previousTool)

// 标签保活策略：仅保留最近激活的有限数量工具实例，存在活跃连接/未保存内容的标签由守卫保护
const {visibleTabs, registerGuard} = useTabKeepAlive({openTabs, activeTabId})
provide('tabDiscardRegistry', {register: registerGuard})

// 首次启动桌面快捷方式引导状态机
const {
    showShortcutModal,
    creatingShortcut,
    checkDesktopShortcutOnStartup,
    handleConfirmCreateShortcut,
    handleCancelShortcut,
} = useShortcutPrompt({isStandalone, licenseStatus, showToast})

const {
    restoreWorkspaceSessionIfNeeded,
    saveCurrentWorkspaceSession,
    handleWindowResizeSave,
    handleBeforeUnload,
    cleanupSessionTimers,
} = useAppSession({
    openTabs,
    activeTabId,
    view,
    listMode,
    activeCategory,
    activeId,
    isStandalone,
    isPetMode,
    sessionRestored,
    byId,
    restoreSession,
})

const {
    activeTool,
    activeComponent,
    searchResults,
    favoriteTools,
    recentTools,
    listTools,
    listTitle,
    listSubtitle,
    listEmptyText,
} = useAppCatalogViews({
    favorites,
    recent,
    isToolVisible,
    navGroups,
    catalog,
    byId,
    activeId,
    listMode,
    activeCategory,
    paletteQuery,
    search,
    resolveToolComponent,
})

const windowTitle = computed(() => {
    if (isPetMode.value) {
        return 'Desktop Pet'
    }
    if (isStandalone.value) {
        return resolveStandaloneWindowTitle(activeId.value, subMode.value, activeTool.value)
    }
    return 'Toolbox 工具箱'
})

watch(windowTitle, (title) => {
    if (!startupChecked.value && !isPetMode.value) return
    try {
        WindowSetTitle(title)
    } catch (e) {}
}, {immediate: true})

function triggerScreenshotHotkeyCapture() {
    if (isPetMode.value) return
    if (isStandalone.value && parsedInitial.toolId !== 'screenshot') return
    if (activeId.value !== 'screenshot') {
        openTool('screenshot')
    }
    window.__pendingScreenshotHotkeyAt = Date.now()
    window.dispatchEvent(new CustomEvent('toolbox:screenshot-hotkey', {detail: {mode: 'region'}}))
}

function handleDataRestored() {
    loadLicenseStatus()
    prune(allCatalog.value.map((item) => item.id))
}

const onKeydown = createAppKeydownHandler({
    isStandalone,
    isPetMode,
    openTabs,
    activeTabId,
    selectTab,
    closeTab,
    paletteOpen,
    paletteQuery,
    docViewerOpen,
    view,
    goHome,
    toggleCollapsed,
    triggerScreenshotHotkeyCapture,
})

useAppSystemEvents({
    openTool,
    onKeydown,
    triggerScreenshotHotkeyCapture,
    handleWindowResizeSave,
    handleBeforeUnload,
    saveCurrentWorkspaceSession,
    cleanupSessionTimers,
    handleDataRestored,
})

// 统一注册 Wails 文件拖放（全局单例），由需要文件绝对路径的工具监听 toolbox:file-drop 事件
useGlobalFileDrop()

// 工具列表由后端注册中心统一下发，前端只负责渲染与检索
onMounted(() => {
    runAppStartup({
        urlTool,
        isPetMode,
        isStandalone,
        activeId,
        activeTabId,
        subMode,
        startupChecked,
        sessionRestored,
        allCatalog,
        byId,
        load,
        loadLicenseStatus,
        prune,
        restoreWorkspaceSessionIfNeeded,
        checkDesktopShortcutOnStartup,
    })
})
</script>

<template>
  <Pet v-if="isPetMode" />
  <div v-else-if="startupChecked" class="app-root" :class="{ 'immersive-frameless': hideTitleBar }">
    <TitleBar
        v-if="!hideTitleBar"
        :title="windowTitle"
        :tabs="openTabs"
        :active-tab-id="activeTabId"
        :sidebar-collapsed="collapsed"
        @toggle-sidebar="toggleCollapsed"
        @select-tab="selectTab"
        @close-tab="closeTab"
        @close-others-tabs="closeOthers"
        @close-right-tabs="closeRight"
        @close-all-tabs="closeAll"
        @open-palette="paletteOpen = true"
        @open-license="openSettings('license')"
    />
    <div v-if="startupChecked" class="layout" :class="{ 'layout-standalone': isStandalone }">
      <SideBar
          v-if="!isStandalone"
          :active-category="activeCategory"
          :active-id="activeId"
          :collapsed="collapsed"
          :favorites="favoriteTools"
          :list-mode="listMode"
          :mode="view === 'list' ? 'list' : 'home'"
          :nav-groups="navGroups"
          :recent="recentTools"
          @go-home="goHome"
          @open-doc="handleOpenDoc"
          @select="handleSidebarSelect"
          @toggle-collapse="toggleCollapsed"
          @open-settings="openSettings('appearance')"
      />

      <div class="main">
        <main class="content" :class="{ 'compact-mode': compactHeader }">
          <p v-if="error" class="tip tip-error">{{ error }}</p>
          <p v-else-if="notice" class="tip">{{ notice }}</p>

          <!-- 独立窗口模式：直接全屏渲染单一工具 -->
          <template v-if="isStandalone">
            <component
                :is="activeComponent"
                v-if="activeComponent && activeTool"
                :tool="activeTool"
                @back="goHome"
                @open-doc="handleOpenDoc"
            />
            <div v-else-if="!activeComponent" class="tip tip-error">
              未找到对应工具组件：{{ activeId }}
            </div>
          </template>

          <!-- 主窗口模式：主页常驻，工具标签按 LRU 上限保活（冷标签卸载释放内存，活跃连接/未保存内容受守卫保护） -->
          <template v-else>
            <!-- 1. 主页/列表页 -->
            <div v-show="activeTabId === 'home'" class="tab-pane-home">
              <ToolGrid
                  v-if="view === 'list'"
                  :empty-text="listEmptyText"
                  :favorites="favorites"
                  :subtitle="listSubtitle"
                  :title="listTitle"
                  :tools="listTools"
                  @select="openTool"
                  @toggle-favorite="toggleFavorite"
              />
              <WelcomeView
                  v-else
                  :favorites="favoriteTools"
                  :nav-groups="navGroups"
                  :recent="recentTools"
                  :tools="catalog"
                  @open-category="openList('category', $event)"
                  @open-mode="openList($event)"
                  @select-tool="openTool"
              />
            </div>

            <!-- 2. 工具标签多实例保活（仅渲染保活列表内的标签） -->
            <div
                v-for="tab in visibleTabs"
                :key="tab.id"
                v-show="activeTabId === tab.id"
                class="tool-tab-pane"
            >
              <component
                  :is="resolveToolComponent(tab.id)"
                  v-if="resolveToolComponent(tab.id)"
                  :tool="byId[tab.id]"
                  @back="goBack"
                  @open-doc="handleOpenDoc"
              />
              <section v-else class="tool-missing">
                <h2>{{ tab.name }}</h2>
                <p>后端工具模块（ID：<code>{{ tab.id }}</code>）已注册，但前端尚未登记对应的页面组件。</p>
                <button class="ghost" type="button" @click="closeTab(tab.id)">关闭标签</button>
              </section>
            </div>
          </template>
        </main>
      </div>
    </div>

    <!-- 独立窗口初始化加载过渡动效（防止冷启动等待时的空白错觉） -->
    <div v-else-if="isStandalone" class="standalone-startup-splash">
      <div class="splash-card">
        <div class="splash-spinner-orbit"></div>
        <div class="splash-text-group">
          <span class="splash-title">{{ windowTitle }}</span>
          <span class="splash-sub">正在准备独立运行环境...</span>
        </div>
      </div>
    </div>

    <!-- 系统设置弹窗（外观主题 / 工具展示 / 软件授权），仅打开或授权受限时按需加载 -->
    <ToolSettingsModal
        v-if="!isStandalone && (settingsOpen || !licenseStatus.canUse)"
        :open="settingsOpen || !licenseStatus.canUse"
        :default-tab="!licenseStatus.canUse ? 'license' : settingsTab"
        :force-block="!licenseStatus.canUse"
        @close="settingsOpen = false"
    />

    <!-- 使用说明文档阅览弹窗，仅打开时按需加载 -->
    <DocViewerModal
        v-if="docViewerOpen"
        :open="docViewerOpen"
        :doc-path="currentDocPath"
        :tool-name="currentDocToolName"
        @close="docViewerOpen = false"
    />

    <!-- 全局快捷搜索与命令浮动面板 (Raycast / Spotlight 风格) -->
    <CommandPaletteModal
        v-if="!isStandalone"
        :open="paletteOpen"
        :query="paletteQuery"
        :results="searchResults"
        @update:open="paletteOpen = $event"
        @update:query="paletteQuery = $event"
        @select-tool="openTool"
    />

    
    <!-- 首次启动引导创建桌面快捷方式弹窗 -->
    <ShortcutPromptModal
        :visible="showShortcutModal"
        :loading="creatingShortcut"
        @confirm="handleConfirmCreateShortcut"
        @cancel="handleCancelShortcut"
    />

    <!-- 独立窗口启动动态卡片浮层（启动加载流光动画反馈） -->
    <StandaloneLaunchOverlay />

    <!-- 全局悬浮反馈 Toast -->
    <transition name="app-toast-fade">
      <div v-if="toastVisible" class="app-global-toast" :class="`toast-${toastType}`">
        <span class="toast-indicator">
          <svg v-if="toastType === 'success'" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>
          <svg v-else-if="toastType === 'error'" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>
          <svg v-else-if="toastType === 'warn'" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>
          <svg v-else width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
        </span>
        <span class="toast-content">{{ toastMessage }}</span>
      </div>
    </transition>
  </div>
</template>

