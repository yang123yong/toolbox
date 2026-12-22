// 应用导航状态：标签页、主页/列表视图、弹窗开关与工具打开逻辑
import { ref } from 'vue'

export function useAppNavigation({ parsedInitial, byId, licenseStatus, pushRecent, showToast, isStandalone }) {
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

  // 多标签页（Multi-Tabs）状态模型
  const openTabs = ref([]) // 各项格式: { id, name, icon }
  const activeTabId = ref(parsedInitial.toolId || 'home') // 'home' | toolId

  function openSettings(tab = 'appearance') {
    settingsTab.value = tab
    settingsOpen.value = true
  }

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
    if (!openTabs.value.some((t) => t.id === id)) return
    openTabs.value = openTabs.value.filter((t) => t.id === id)
    activeTabId.value = id
    activeId.value = id
  }

  function closeRight(id) {
    const idx = openTabs.value.findIndex((t) => t.id === id)
    if (idx === -1) return
    const removed = openTabs.value.slice(idx + 1)
    if (removed.length === 0) return
    openTabs.value = openTabs.value.slice(0, idx + 1)
    if (removed.some((t) => t.id === activeTabId.value)) {
      activeTabId.value = id
      activeId.value = id
    }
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

  return {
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
    openSettings,
    openTool,
    selectTab,
    closeTab,
    closeOthers,
    closeRight,
    closeAll,
    openList,
    goHome,
    handleSidebarSelect,
    handleOpenDoc,
  }
}
