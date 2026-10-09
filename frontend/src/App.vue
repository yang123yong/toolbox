<script setup>
import {computed, onMounted, onUnmounted, provide, ref, watch} from 'vue'
import SideBar from '@/components/SideBar.vue'
import TopBar from '@/components/TopBar.vue'
import TabBar from '@/components/TabBar.vue'
import TitleBar from '@/components/TitleBar.vue'
import ToolGrid from '@/components/ToolGrid.vue'
import WelcomeView from '@/components/WelcomeView.vue'
import ToolSettingsModal from '@/components/ToolSettingsModal.vue'
import DocViewerModal from '@/components/DocViewerModal.vue'
import {resolveToolComponent} from '@/tools/index.js'
import {useCatalog} from '@/composables/useCatalog.js'
import {usePreferences} from '@/composables/usePreferences.js'
import {useToast} from '@/composables/useToast.js'
import {useLicense} from '@/composables/useLicense.js'
import {GetStartupTool} from '@wailsjs/go/main/App'
import {WindowSetTitle} from '@wailsjs/runtime/runtime'

// 工具目录与用户偏好都是模块级单例，各组件共享同一份数据
const {allCatalog, catalog, navGroups, byId, error, load, search} = useCatalog()
const {favorites, recent, collapsed, isToolVisible, toggleFavorite, pushRecent, prune, toggleCollapsed} = usePreferences()
const {toastMessage, toastType, toastVisible, showToast} = useToast()
const {licenseStatus, loadLicenseStatus} = useLicense()

// 视图状态机：activeId 非空 -> 工具页；否则 home（欢迎页）| list（工具列表）
const activeId = ref('')
const view = ref('home')
const listMode = ref('all')          // all | favorites | recent | category
const activeCategory = ref('')
const paletteOpen = ref(false)
const paletteQuery = ref('')
const notice = ref('')
const settingsOpen = ref(false)
const settingsTab = ref('appearance') // 'appearance' | 'tools' | 'license'
const docViewerOpen = ref(false)
const currentDocPath = ref('')
const currentDocToolName = ref('')

function openSettings(tab = 'appearance') {
    settingsTab.value = tab
    settingsOpen.value = true
}

// 多标签页（Multi-Tabs）状态模型
const openTabs = ref([]) // 各项格式: { id, name, icon }
const activeTabId = ref('home') // 'home' | toolId

// 独立窗口模式状态，注入给下游组件（如 ToolLayout）使用
const isStandalone = ref(false)
provide('isStandalone', isStandalone)
provide('activeTabId', activeTabId)

// 工具列表由后端注册中心统一下发，前端只负责渲染与检索
onMounted(async () => {
    await loadLicenseStatus()
    await load()
    // 清理已下线工具遗留的收藏 / 最近记录
    prune(allCatalog.value.map((item) => item.id))

    // 检查是否为独立窗口模式启动
    try {
        if (window?.go?.main?.App?.GetStartupTool) {
            const startupToolId = await GetStartupTool()
            if (startupToolId && byId.value[startupToolId]) {
                isStandalone.value = true
                openTool(startupToolId)
                const toolMeta = byId.value[startupToolId]
                if (toolMeta?.name && window?.runtime?.WindowSetTitle) {
                    WindowSetTitle(`${toolMeta.name} - Toolbox`)
                }
            }
        }
    } catch (e) {
        console.error('获取启动工具参数失败:', e)
    }
})

const activeTool = computed(() => (activeId.value ? byId.value[activeId.value] || null : null))
const activeComponent = computed(() => resolveToolComponent(activeId.value))
const searchResults = computed(() => search(paletteQuery.value))

const windowTitle = computed(() => {
    if (isStandalone.value && activeTool.value) {
        return `${activeTool.value.name} - Toolbox`
    }
    if (activeTabId.value !== 'home' && byId.value[activeTabId.value]) {
        return `${byId.value[activeTabId.value].name} - Toolbox 工具箱`
    }
    return 'Toolbox 工具箱'
})

watch(windowTitle, (title) => {
    try {
        WindowSetTitle(title)
    } catch (e) {}
}, { immediate: true })

const favoriteTools = computed(() => favorites.value.map((id) => byId.value[id]).filter((tool) => tool && isToolVisible(tool.id)))
const recentTools = computed(() => recent.value.map((id) => byId.value[id]).filter((tool) => tool && isToolVisible(tool.id)))

const allCategories = computed(() => [...navGroups.value.general, ...navGroups.value.desktop])
const currentCategory = computed(() => allCategories.value.find((item) => item.key === activeCategory.value) || null)

const listTools = computed(() => {
    if (listMode.value === 'favorites') {
        return favoriteTools.value
    }
    if (listMode.value === 'recent') {
        return recentTools.value
    }
    if (listMode.value === 'category') {
        return currentCategory.value?.tools || []
    }
    return catalog.value
})

const listTitle = computed(() => {
    if (listMode.value === 'favorites') {
        return '收藏'
    }
    if (listMode.value === 'recent') {
        return '最近使用'
    }
    if (listMode.value === 'category') {
        return currentCategory.value?.name || '分类'
    }
    return '全部工具'
})

const listSubtitle = computed(() => {
    if (listMode.value === 'favorites') {
        return '在卡片右上角点击星标即可收藏常用工具'
    }
    if (listMode.value === 'recent') {
        return '按最近打开时间排序，最多保留 12 条'
    }
    if (listMode.value === 'category') {
        return currentCategory.value?.isDesktop ? '桌面端特有分类' : '通用分类'
    }
    return '点击卡片进入工具页'
})

const listEmptyText = computed(() => {
    if (listMode.value === 'favorites') {
        return '还没有收藏任何工具，点击卡片右上角的星标即可添加。'
    }
    if (listMode.value === 'recent') {
        return '暂无使用记录，打开任意工具后会自动记录。'
    }
    if (listMode.value === 'category') {
        return '该分类下暂无已注册的工具。'
    }
    return '暂无已注册的工具模块。'
})

function openTool(id) {
    if (!id || !byId.value[id]) {
        return
    }
    if (!licenseStatus.value.canUse) {
        openSettings('license')
        showToast('试用已结束，需导入有效许可证后方可使用', 'warn')
        return
    }
    const tool = byId.value[id]
    if (!openTabs.value.some((t) => t.id === id)) {
        openTabs.value.push({
            id: tool.id,
            name: tool.name,
            icon: tool.icon || 'box',
        })
    }
    activeTabId.value = id
    activeId.value = id
    pushRecent(id)
    paletteOpen.value = false
    paletteQuery.value = ''
    notice.value = ''
}

function selectTab(id) {
    if (id === 'home') {
        goHome()
    } else {
        activeTabId.value = id
        activeId.value = id
    }
}

function closeTab(id) {
    const idx = openTabs.value.findIndex((t) => t.id === id)
    if (idx === -1) return

    openTabs.value.splice(idx, 1)

    // 如果关闭的是当前活动标签，自动切换到相邻标签或主页
    if (activeTabId.value === id) {
        if (openTabs.value.length > 0) {
            const nextIdx = Math.min(idx, openTabs.value.length - 1)
            const nextTab = openTabs.value[nextIdx]
            activeTabId.value = nextTab.id
            activeId.value = nextTab.id
        } else {
            activeTabId.value = 'home'
            activeId.value = ''
        }
    }
}

function closeOthers(id) {
    openTabs.value = openTabs.value.filter((t) => t.id === id)
    activeTabId.value = id
    activeId.value = id
}

function closeAll() {
    openTabs.value = []
    activeTabId.value = 'home'
    activeId.value = ''
}

function openList(mode, key = '') {
    activeTabId.value = 'home'
    activeId.value = ''
    view.value = 'list'
    listMode.value = mode
    activeCategory.value = key
    paletteOpen.value = false
    notice.value = ''
}

function goHome() {
    if (isStandalone.value) {
        return
    }
    activeTabId.value = 'home'
    activeId.value = ''
    view.value = 'home'
    listMode.value = 'all'
    activeCategory.value = ''
    notice.value = ''
}

// SideBar 统一向上抛 {mode, key}，其中 mode 为 tool / all / favorites / recent / category
function handleSidebarSelect(payload) {
    if (!payload) {
        return
    }
    if (payload.mode === 'tool') {
        openTool(payload.key)
        return
    }
    openList(payload.mode, payload.key || '')
}

// 打开使用说明文档弹窗
function handleOpenDoc(path) {
    if (!path) return
    currentDocPath.value = path
    const tool = activeId.value ? byId.value[activeId.value] : null
    currentDocToolName.value = tool?.name || ''
    docViewerOpen.value = true
}

// 全局快捷键：Ctrl/Cmd + K 聚焦搜索；Ctrl/Cmd + W 关闭当前标签；Esc 返回或关闭标签
function onKeydown(event) {
    if (isStandalone.value) {
        return
    }
    const accel = event.ctrlKey || event.metaKey
    if (accel && String(event.key).toLowerCase() === 'k') {
        event.preventDefault()
        paletteOpen.value = true
        return
    }
    if (accel && String(event.key).toLowerCase() === 'w') {
        if (activeTabId.value !== 'home') {
            event.preventDefault()
            closeTab(activeTabId.value)
            return
        }
    }
    if (event.key !== 'Escape') {
        return
    }
    if (docViewerOpen.value) {
        docViewerOpen.value = false
        return
    }
    if (paletteOpen.value) {
        paletteOpen.value = false
        paletteQuery.value = ''
        return
    }
    if (activeTabId.value !== 'home') {
        closeTab(activeTabId.value)
        return
    }
    if (view.value === 'list') {
        goHome()
    }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="app-root">
    <TitleBar :title="windowTitle" />
    <div class="layout" :class="{ 'layout-standalone': isStandalone }">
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
        <TopBar
            v-if="!isStandalone"
            :open="paletteOpen"
            :query="paletteQuery"
            :results="searchResults"
            @select-tool="openTool"
            @update:open="paletteOpen = $event"
            @update:query="paletteQuery = $event"
            @open-license="openSettings('license')"
        />

        <TabBar
            v-if="!isStandalone"
            :tabs="openTabs"
            :active-id="activeTabId"
            @select="selectTab"
            @close="closeTab"
            @close-others="closeOthers"
            @close-all="closeAll"
        />

        <main class="content">
          <p v-if="error" class="tip tip-error">{{ error }}</p>
          <p v-else-if="notice" class="tip">{{ notice }}</p>

          <!-- 独立窗口模式：直接全屏渲染单一工具 -->
          <template v-if="isStandalone">
            <component
                :is="activeComponent"
                v-if="activeComponent"
                :tool="activeTool"
                @back="goHome"
                @open-doc="handleOpenDoc"
            />
          </template>

          <!-- 主窗口模式：主页与各打开工具通过 v-show 保活 -->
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

            <!-- 2. 工具标签多实例保活 -->
            <div
                v-for="tab in openTabs"
                :key="tab.id"
                v-show="activeTabId === tab.id"
                class="tool-tab-pane"
            >
              <component
                  :is="resolveToolComponent(tab.id)"
                  v-if="resolveToolComponent(tab.id)"
                  :tool="byId[tab.id]"
                  @back="closeTab(tab.id)"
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

    <!-- 系统设置弹窗（外观主题 / 工具展示 / 软件授权） -->
    <ToolSettingsModal
        v-if="!isStandalone"
        :open="settingsOpen || !licenseStatus.canUse"
        :default-tab="!licenseStatus.canUse ? 'license' : settingsTab"
        :force-block="!licenseStatus.canUse"
        @close="settingsOpen = false"
    />

    <!-- 使用说明文档阅览弹窗 -->
    <DocViewerModal
        :open="docViewerOpen"
        :doc-path="currentDocPath"
        :tool-name="currentDocToolName"
        @close="docViewerOpen = false"
    />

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

