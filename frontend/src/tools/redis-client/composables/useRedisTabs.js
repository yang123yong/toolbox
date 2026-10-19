// useRedisTabs.js: Redis 客户端多标签页生命周期、右键菜单与二次确认弹窗管理
import { computed, reactive, ref } from 'vue'

export function useRedisTabs() {
  // 右侧 ARDM 风格选项卡 (Tabs): [{ id, connId, type: 'info'|'key'|'cli', title, keyName, closable }]
  const openTabs = ref([])
  const activeRightTabId = ref('')
  const currentTabObj = computed(() => openTabs.value.find((t) => t.id === activeRightTabId.value))

  // 通用确认模态框状态
  const confirmModal = reactive({
    visible: false,
    title: '确认操作',
    message: '',
    confirmText: '确定',
    cancelText: '取消',
    type: 'danger',
    onConfirm: null,
  })

  function showConfirm({
    title = '确认操作',
    message,
    confirmText = '确定',
    cancelText = '取消',
    type = 'danger',
    onConfirm,
  }) {
    confirmModal.title = title
    confirmModal.message = message
    confirmModal.confirmText = confirmText
    confirmModal.cancelText = cancelText
    confirmModal.type = type
    confirmModal.onConfirm = onConfirm
    confirmModal.visible = true
  }

  // 标签页右键菜单状态
  const tabContextMenu = reactive({
    visible: false,
    x: 0,
    y: 0,
    tab: null,
  })

  function openTabContextMenu(e, tab) {
    e.preventDefault()
    e.stopPropagation()
    tabContextMenu.visible = true
    tabContextMenu.x = e.clientX
    tabContextMenu.y = e.clientY
    tabContextMenu.tab = tab
  }

  function closeTabContextMenu() {
    tabContextMenu.visible = false
    tabContextMenu.tab = null
  }

  function handleGlobalPointerDown() {
    if (tabContextMenu.visible) {
      closeTabContextMenu()
    }
  }

  function closeTab(tabId, onSelectKey, onClearActiveKey) {
    const idx = openTabs.value.findIndex((t) => t.id === tabId)
    if (idx < 0) return
    openTabs.value.splice(idx, 1)
    if (activeRightTabId.value === tabId) {
      if (openTabs.value.length > 0) {
        activeRightTabId.value = openTabs.value[Math.max(0, idx - 1)].id
        const nextTab = openTabs.value.find((t) => t.id === activeRightTabId.value)
        if (nextTab && nextTab.type === 'key') {
          onSelectKey?.(nextTab.keyName)
        }
      } else {
        activeRightTabId.value = ''
        onClearActiveKey?.()
      }
    }
    closeTabContextMenu()
  }

  function closeOtherTabs(targetTabId) {
    const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
    if (!id) return
    openTabs.value = openTabs.value.filter((t) => t.id === id)
    activeRightTabId.value = id
    closeTabContextMenu()
  }

  function closeTabsToRight(targetTabId) {
    const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
    const idx = openTabs.value.findIndex((t) => t.id === id)
    if (idx === -1) return
    const currentActiveIdx = openTabs.value.findIndex((t) => t.id === activeRightTabId.value)
    openTabs.value = openTabs.value.slice(0, idx + 1)
    if (currentActiveIdx > idx) {
      activeRightTabId.value = id
    }
    closeTabContextMenu()
  }

  function closeAllTabs(onClearActiveKey) {
    openTabs.value = []
    activeRightTabId.value = ''
    onClearActiveKey?.()
    closeTabContextMenu()
  }

  function openInfoTab(connLabel, connId) {
    const tabId = `info_${connLabel}`
    const title = connLabel
    const existing = openTabs.value.find((t) => t.id === tabId)
    if (!existing) {
      openTabs.value.unshift({
        id: tabId,
        connId,
        type: 'info',
        title,
        closable: true,
      })
    } else {
      existing.title = title
    }
    activeRightTabId.value = tabId
  }

  function openCliTab(connLabel, connId) {
    const tabId = `cli_${connLabel}`
    const title = `>_ Console | ${connLabel}`
    const existing = openTabs.value.find((t) => t.id === tabId)
    if (!existing) {
      openTabs.value.push({
        id: tabId,
        connId,
        type: 'cli',
        title,
        closable: true,
      })
    }
    activeRightTabId.value = tabId
  }

  return {
    openTabs,
    activeRightTabId,
    currentTabObj,
    confirmModal,
    showConfirm,
    tabContextMenu,
    openTabContextMenu,
    closeTabContextMenu,
    handleGlobalPointerDown,
    closeTab,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    openInfoTab,
    openCliTab,
  }
}
