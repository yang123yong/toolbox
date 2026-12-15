<!-- App.vue: 工具箱前端主入口视图，组装标题栏、侧边栏导航、顶栏搜索、标签栏与各工具视图路由 -->
<script setup>
import {computed, onMounted, onUnmounted, provide, ref, watch} from 'vue'
import SideBar from '@/components/SideBar.vue'
import TitleBar from '@/components/TitleBar.vue'
import CommandPaletteModal from '@/components/CommandPaletteModal.vue'
import ToolGrid from '@/components/ToolGrid.vue'
import WelcomeView from '@/components/WelcomeView.vue'
import ToolSettingsModal from '@/components/ToolSettingsModal.vue'
import DocViewerModal from '@/components/DocViewerModal.vue'
import StandaloneLaunchOverlay from '@/components/StandaloneLaunchOverlay.vue'
import ShortcutPromptModal from '@/components/ShortcutPromptModal.vue'
import Pet from '@/pet/components/Pet.vue'
import {resolveToolComponent} from '@/tools/index.js'
import {useCatalog} from '@/composables/useCatalog.js'
import {reloadPreferences, usePreferences} from '@/composables/usePreferences.js'
import {useToast} from '@/composables/useToast.js'
import {useLicense} from '@/composables/useLicense.js'
import {bootstrapSQLiteStore, flushSQLiteWrites, refreshSQLiteSnapshot, syncKVToSQLite} from '@/utils/sqliteStore.js'
import {loadWorkspaceSession, persistWorkspaceSession} from '@/utils/sessionState.js'
import {CreateDesktopShortcut, GetStartupTool, HasDesktopShortcut} from '@wailsjs/go/main/App'
import {EventsOff, EventsOn, WindowSetTitle} from '@wailsjs/runtime/runtime'

// 工具目录与用户偏好都是模块级单例，各组件共享同一份数据
const {allCatalog, catalog, navGroups, byId, error, load, search} = useCatalog()
const {favorites, recent, collapsed, isToolVisible, toggleFavorite, pushRecent, prune, toggleCollapsed, compactHeader, restoreSession} = usePreferences()
const {toastMessage, toastType, toastVisible, showToast} = useToast()
const {licenseStatus, loadLicenseStatus} = useLicense()

const urlParams = typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null
const urlTool = urlParams ? (urlParams.get('tool') || urlParams.get('standalone') || '') : ''

function parseToolTarget(raw) {
    if (!raw) return { toolId: '', subMode: '' }
    const idx = raw.indexOf(':')
    if (idx !== -1) {
        return { toolId: raw.slice(0, idx), subMode: raw.slice(idx + 1) }
    }
    return { toolId: raw, subMode: '' }
}

const parsedInitial = parseToolTarget(urlTool)
const isPetMode = ref(parsedInitial.toolId === 'pet' || (urlParams && urlParams.get('pet') === '1'))
if (isPetMode.value && typeof document !== 'undefined') {
    document.documentElement.classList.add('pet-mode')
    document.body.classList.add('pet-mode')
    document.documentElement.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
    document.body.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
}
const subMode = ref(parsedInitial.subMode)
provide('subMode', subMode)

// 启动就绪状态：在确定为主窗口或独立窗口前不提前渲染主界面骨架，彻底杜绝闪现
const startupChecked = ref(false)
// 会话恢复栅栏：在启动恢复完成前阻止 watcher 覆盖上次退出前保留的工具窗口状态
const sessionRestored = ref(false)

// 视图状态机：activeId 非空 -> 工具页；否则 home（欢迎页）| list（工具列表）
const activeId = ref(parsedInitial.toolId)
const view = ref(parsedInitial.toolId ? 'tool' : 'home')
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
const activeTabId = ref(parsedInitial.toolId || 'home') // 'home' | toolId

// 独立窗口模式状态，注入给下游组件（如 ToolLayout）使用
const isStandalone = ref(Boolean(parsedInitial.toolId))
const hideTitleBar = ref(false)
provide('isStandalone', isStandalone)
provide('activeTabId', activeTabId)
provide('hideTitleBar', hideTitleBar)
provide('openTool', openTool)

// 首次启动桌面快捷方式引导状态机
const STORAGE_KEY_SHORTCUT_PROMPTED = 'toolbox.shortcut.prompted_v1'
const showShortcutModal = ref(false)
const creatingShortcut = ref(false)

async function checkDesktopShortcutOnStartup() {
    if (isStandalone.value) return
    try {
        const prompted = window.localStorage.getItem(STORAGE_KEY_SHORTCUT_PROMPTED)
        if (prompted) return

        if (window?.go?.main?.App?.HasDesktopShortcut) {
            const hasShortcut = await HasDesktopShortcut()
            if (!hasShortcut) {
                // 等主窗口加载稳妥后，延迟 800ms 弹出新手向导
                setTimeout(() => {
                    // 若存在全局授权未激活阻断，暂不抢占视觉焦点
                    if (!licenseStatus.value.canUse) return
                    showShortcutModal.value = true
                }, 800)
            } else {
                window.localStorage.setItem(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
                syncKVToSQLite(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
            }
        }
    } catch (e) {
        console.warn('检测桌面快捷方式状态失败:', e)
    }
}

async function handleConfirmCreateShortcut() {
    creatingShortcut.value = true
    try {
        if (window?.go?.main?.App?.CreateDesktopShortcut) {
            await CreateDesktopShortcut()
            showToast('桌面快捷方式已成功创建！', 'success')
        } else {
            showToast('当前环境不支持快捷方式生成', 'info')
        }
    } catch (e) {
        showToast(`创建快捷方式失败: ${e?.message || e}`, 'error')
    } finally {
        creatingShortcut.value = false
        showShortcutModal.value = false
        try {
            window.localStorage.setItem(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
            syncKVToSQLite(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
        } catch (e) {}
    }
}

function handleCancelShortcut() {
    showShortcutModal.value = false
    try {
        window.localStorage.setItem(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
        syncKVToSQLite(STORAGE_KEY_SHORTCUT_PROMPTED, 'true')
    } catch (e) {}
}


// 工具列表由后端注册中心统一下发，前端只负责渲染与检索
onMounted(async () => {
    try {
        // 先完成 toolbox.db 初始化与一次性迁移，确保跨窗口与备份迁移后的配置立即可用
        await bootstrapSQLiteStore()
        reloadPreferences()

        // 1. 优先探测是否为独立窗口启动（GetStartupTool 为毫秒级后端内存变量读取）
        let rawStartup = urlTool
        if (!rawStartup && window?.go?.main?.App?.GetStartupTool) {
            try {
                rawStartup = await GetStartupTool()
            } catch (err) {
                console.warn('获取 GetStartupTool 失败:', err)
            }
        }

        if (rawStartup === 'pet' || isPetMode.value) {
            isPetMode.value = true
            document.documentElement.classList.add('pet-mode')
            document.body.classList.add('pet-mode')
            document.documentElement.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
            document.body.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
            startupChecked.value = true
            return
        }

        if (rawStartup) {
            const { toolId, subMode: parsedSubMode } = parseToolTarget(rawStartup)
            isStandalone.value = true
            activeId.value = toolId
            activeTabId.value = toolId
            subMode.value = parsedSubMode

            // 并行加载工具目录与证书状态，确保挂载工具前工具元数据已就绪
            await Promise.all([load(), loadLicenseStatus()])
            startupChecked.value = true

            let targetTitle = ''
            if (toolId === 'tcp-debugger' && parsedSubMode === 'client') {
                targetTitle = 'TCP 客户端 - Toolbox'
            } else if (toolId === 'tcp-debugger' && parsedSubMode === 'server') {
                targetTitle = 'TCP 服务端 - Toolbox'
            } else if (toolId === 'websocket-debugger' && parsedSubMode === 'client') {
                targetTitle = 'WebSocket 客户端 - Toolbox'
            } else if (toolId === 'websocket-debugger' && parsedSubMode === 'server') {
                targetTitle = 'WebSocket 服务端 - Toolbox'
            } else {
                const toolMeta = byId.value[toolId]
                targetTitle = toolMeta?.name ? `${toolMeta.name} - Toolbox` : 'Toolbox'
            }
            if (window?.runtime?.WindowSetTitle) {
                WindowSetTitle(targetTitle)
            }
            return
        }

        // 2. 主窗口正常启动加载流程
        await Promise.all([load(), loadLicenseStatus()])
        prune(allCatalog.value.map((item) => item.id))
        restoreWorkspaceSessionIfNeeded()
        sessionRestored.value = true
        startupChecked.value = true
        checkDesktopShortcutOnStartup()
    } catch (e) {
        console.error('初始化失败:', e)
        sessionRestored.value = true
        startupChecked.value = true
    }
})

/**
 * 在主窗口启动阶段，按上次退出前保留的会话状态恢复已打开的工具标签与当前窗口视图。
 */
function restoreWorkspaceSessionIfNeeded() {
    if (isStandalone.value || isPetMode.value || !restoreSession.value) {
        return
    }
    const saved = loadWorkspaceSession(byId.value)
    if (!saved) {
        return
    }
    const validIds = saved.openTabIds.filter((id) => Boolean(byId.value[id] && resolveToolComponent(id)))
    if (validIds.length > 0) {
        openTabs.value = validIds.map((id) => {
            const tool = byId.value[id]
            return {
                id: tool.id,
                name: tool.name,
                icon: tool.icon || 'box',
            }
        })
    }
    view.value = saved.view
    listMode.value = saved.listMode
    activeCategory.value = saved.activeCategory
    if (saved.activeTabId !== 'home' && validIds.includes(saved.activeTabId)) {
        activeTabId.value = saved.activeTabId
        activeId.value = saved.activeTabId
    } else {
        activeTabId.value = 'home'
        activeId.value = ''
    }
}

const activeTool = computed(() => (activeId.value ? byId.value[activeId.value] || null : null))
const activeComponent = computed(() => resolveToolComponent(activeId.value))
const searchResults = computed(() => search(paletteQuery.value))

const windowTitle = computed(() => {
    if (isPetMode.value) {
        return 'Desktop Pet'
    }
    if (isStandalone.value) {
        if (activeId.value === 'tcp-debugger' && subMode.value === 'client') {
            return 'TCP 客户端 - Toolbox'
        }
        if (activeId.value === 'tcp-debugger' && subMode.value === 'server') {
            return 'TCP 服务端 - Toolbox'
        }
        if (activeId.value === 'websocket-debugger' && subMode.value === 'client') {
            return 'WebSocket 客户端 - Toolbox'
        }
        if (activeId.value === 'websocket-debugger' && subMode.value === 'server') {
            return 'WebSocket 服务端 - Toolbox'
        }
        if (activeTool.value) {
            return `${activeTool.value.name} - Toolbox`
        }
        return 'Toolbox'
    }
    return 'Toolbox 工具箱'
})

watch(windowTitle, (title) => {
    if (!startupChecked.value && !isPetMode.value) return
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
    const tool = activeId.value ? byId.value[activeId.value] : null
    const targetPath = path || tool?.docPath
    if (!targetPath) return
    currentDocPath.value = targetPath
    currentDocToolName.value = tool?.name || ''
    docViewerOpen.value = true
}

// 全局快捷键：Ctrl/Cmd + Tab 循环切标签；Ctrl + 1~9 直达标签；Ctrl + W 关标签；Ctrl + K 搜工具；Ctrl + B 折叠侧边栏；Esc 返回
function onKeydown(event) {
    if (isStandalone.value) {
        return
    }
    const accel = event.ctrlKey || event.metaKey

    // 1. Ctrl + Tab / Ctrl + Shift + Tab: 在已打开的多个工具标签页之间顺次/逆向循环切换
    if (accel && event.key === 'Tab') {
        event.preventDefault()
        const allTabIds = ['home', ...openTabs.value.map((t) => t.id)]
        if (allTabIds.length <= 1) return

        const currentIdx = allTabIds.indexOf(activeTabId.value)
        const direction = event.shiftKey ? -1 : 1
        const nextIdx = (currentIdx + direction + allTabIds.length) % allTabIds.length
        selectTab(allTabIds[nextIdx])
        return
    }

    // 2. Ctrl + 0 或 Ctrl + H: 快速切回主页
    if (accel && !event.shiftKey && !event.altKey && (event.key === '0' || event.key === 'h' || event.key === 'H')) {
        event.preventDefault()
        selectTab('home')
        return
    }

    // 3. Ctrl + 1 ~ 9: 直接跳转到对应第 1 到 9 个打开的标签页（Ctrl+9 跳转至最末尾标签）
    if (accel && !event.shiftKey && !event.altKey && event.key >= '1' && event.key <= '9') {
        event.preventDefault()
        if (openTabs.value.length === 0) {
            selectTab('home')
            return
        }
        const num = parseInt(event.key, 10)
        if (num === 9) {
            const lastTab = openTabs.value[openTabs.value.length - 1]
            if (lastTab) selectTab(lastTab.id)
            return
        }
        const targetTab = openTabs.value[num - 1]
        if (targetTab) {
            selectTab(targetTab.id)
        }
        return
    }

    // 4. Ctrl + K: 聚焦全局快捷命令面板
    if (accel && String(event.key).toLowerCase() === 'k') {
        event.preventDefault()
        paletteOpen.value = true
        return
    }

    // 5. Ctrl + B: 折叠/展开侧边栏
    if (accel && String(event.key).toLowerCase() === 'b') {
        event.preventDefault()
        toggleCollapsed()
        return
    }

    // 6. Ctrl + W: 关闭当前打开的工具标签页
    if (accel && String(event.key).toLowerCase() === 'w') {
        if (activeTabId.value !== 'home') {
            event.preventDefault()
            closeTab(activeTabId.value)
            return
        }
    }

    // 6.5 Alt + Q: 应用内快捷键保底触发框选截屏（全局热键被占用或非 Windows 时仍可用）
    if (event.altKey && !event.ctrlKey && !event.metaKey && !event.shiftKey && String(event.key).toLowerCase() === 'q') {
        if (!isPetMode.value) {
            event.preventDefault()
            triggerScreenshotHotkeyCapture()
            return
        }
    }

    // 7. Escape: 关闭弹层或让输入失焦
    if (event.key !== 'Escape') {
        return
    }
    // Escape 只用于关闭顶层弹层（文档、快捷指令面板、模态框）或让输入失焦，绝不关闭标签页（关闭标签页由 Ctrl+W 负责）
    if (docViewerOpen.value) {
        docViewerOpen.value = false
        return
    }
    if (paletteOpen.value) {
        paletteOpen.value = false
        paletteQuery.value = ''
        return
    }
    // 若焦点处于输入元素上，按 Esc 仅失焦
    const activeEl = document.activeElement
    if (activeEl && (activeEl.tagName === 'INPUT' || activeEl.tagName === 'TEXTAREA' || activeEl.isContentEditable)) {
        activeEl.blur()
        return
    }
    // 首页列表模式下返回主界面
    if (activeTabId.value === 'home' && view.value === 'list') {
        goHome()
    }
}

function handleDataRestored() {
    loadLicenseStatus()
    prune(allCatalog.value.map((item) => item.id))
}

async function handleWindowFocus() {
    if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return
    const { changedKeys } = await refreshSQLiteSnapshot()
    if (changedKeys.some((k) => k.startsWith('toolbox.preferences.') || k.startsWith('toolbox.nav.'))) {
        reloadPreferences()
    }
}

function triggerScreenshotHotkeyCapture() {
    if (isPetMode.value) return
    if (isStandalone.value && parsedInitial.toolId !== 'screenshot') return
    if (activeId.value !== 'screenshot') {
        openTool('screenshot')
    }
    window.__pendingScreenshotHotkeyAt = Date.now()
    window.dispatchEvent(new CustomEvent('toolbox:screenshot-hotkey', { detail: { mode: 'region' } }))
}

function saveCurrentWorkspaceSession() {
    if (!sessionRestored.value || isStandalone.value || isPetMode.value) return
    persistWorkspaceSession({
        openTabs: openTabs.value,
        activeTabId: activeTabId.value,
        view: view.value,
        listMode: listMode.value,
        activeCategory: activeCategory.value,
    })
}

watch(
    [openTabs, activeTabId, view, listMode, activeCategory],
    () => {
        saveCurrentWorkspaceSession()
    },
    { deep: true }
)

let resizeBoundsTimer = null
function handleWindowResizeSave() {
    if (!sessionRestored.value || isStandalone.value || isPetMode.value) return
    if (resizeBoundsTimer) clearTimeout(resizeBoundsTimer)
    resizeBoundsTimer = setTimeout(() => {
        try {
            window?.go?.main?.App?.SaveMainWindowBounds?.()
        } catch {}
    }, 450)
}

function handleBeforeUnload() {
    saveCurrentWorkspaceSession()
    try {
        window?.go?.main?.App?.SaveMainWindowBounds?.()
    } catch {}
    flushSQLiteWrites(200)
}

onMounted(() => {
    window.addEventListener('keydown', onKeydown)
    window.addEventListener('toolbox:data-restored', handleDataRestored)
    window.addEventListener('focus', handleWindowFocus)
    window.addEventListener('resize', handleWindowResizeSave)
    window.addEventListener('beforeunload', handleBeforeUnload)
    window.addEventListener('toolbox:before-quit', saveCurrentWorkspaceSession)
    window.addEventListener('toolbox:open-tool', (e) => { if (e.detail?.id) openTool(e.detail.id) })
    EventsOn?.('toolbox:hotkey-screenshot', triggerScreenshotHotkeyCapture)
})
onUnmounted(() => {
    if (resizeBoundsTimer) clearTimeout(resizeBoundsTimer)
    window.removeEventListener('keydown', onKeydown)
    window.removeEventListener('toolbox:data-restored', handleDataRestored)
    window.removeEventListener('focus', handleWindowFocus)
    window.removeEventListener('resize', handleWindowResizeSave)
    window.removeEventListener('beforeunload', handleBeforeUnload)
    window.removeEventListener('toolbox:before-quit', saveCurrentWorkspaceSession)
    EventsOff?.('toolbox:hotkey-screenshot')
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

