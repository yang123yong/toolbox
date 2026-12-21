// 代码编辑器标签关闭与未保存确认逻辑：单删/批量关闭/未保存弹窗选择
export function useCodeEditorTabClose({
  tabs,
  activeTabId,
  activeTab,
  unsavedModal,
  setStatus,
  newTab,
  saveActiveFile,
  reloadActiveFile,
}) {
  function startBatchClose(queueIds, pendingAction, keepTabId = '') {
    for (let i = 0; i < queueIds.length; i++) {
      const targetId = queueIds[i]
      const tab = tabs.value.find((t) => t.id === targetId)
      if (!tab) continue
      if (!tab.isDirty) {
        doCloseTab(targetId)
        continue
      }
      unsavedModal.value = {
        visible: true,
        tab,
        pendingAction,
        remainingIds: queueIds.slice(i + 1),
        keepTabId,
      }
      return
    }
    if (keepTabId && tabs.value.some((t) => t.id === keepTabId)) {
      activeTabId.value = keepTabId
    }
  }

  function requestCloseTab(tabId) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab) return

    if (tab.isDirty) {
      unsavedModal.value = {
        visible: true,
        tab,
        pendingAction: 'close',
        remainingIds: [],
        keepTabId: '',
      }
      return
    }

    doCloseTab(tabId)
  }

  function doCloseTab(tabId) {
    const idx = tabs.value.findIndex((t) => t.id === tabId)
    if (idx === -1) return

    tabs.value.splice(idx, 1)

    // 如果关闭的是当前激活页
    if (activeTabId.value === tabId) {
      if (tabs.value.length > 0) {
        const nextIdx = Math.min(idx, tabs.value.length - 1)
        activeTabId.value = tabs.value[nextIdx].id
      } else {
        // 如果全部关掉了，重置为一个新的空白页
        newTab()
      }
    }
  }

  // 关闭其他标签页
  function closeOtherTabs(tabId) {
    const toClose = tabs.value.filter((t) => t.id !== tabId).map((t) => t.id)
    startBatchClose(toClose, 'closeOther', tabId)
  }

  // 关闭右侧所有标签页
  function closeTabsToRight(tabId) {
    const idx = tabs.value.findIndex((t) => t.id === tabId)
    if (idx === -1) return
    const toClose = tabs.value.slice(idx + 1).map((t) => t.id)
    startBatchClose(toClose, 'closeRight', tabId)
  }

  // 关闭所有标签页
  function closeAllTabs() {
    const toClose = tabs.value.map((t) => t.id)
    startBatchClose(toClose, 'closeAll', '')
  }

  // 处理未保存关闭弹窗选择
  async function handleUnsavedModalChoice(choice) {
    const { tab, pendingAction, remainingIds = [], keepTabId = '' } = unsavedModal.value
    unsavedModal.value.visible = false
    unsavedModal.value.remainingIds = []
    unsavedModal.value.keepTabId = ''
    if (!tab) return

    if (choice === 'cancel') {
      return
    }

    if (choice === 'save') {
      activeTabId.value = tab.id
      if (tab.readOnly) {
        tab.readOnly = false
      }
      const ok = await saveActiveFile()
      if (!ok) return // 保存失败则中止关闭
    }

    if (pendingAction === 'reload') {
      tab.isDirty = false
      await reloadActiveFile()
      return
    }

    doCloseTab(tab.id)
    if (remainingIds.length > 0) {
      startBatchClose(remainingIds, pendingAction, keepTabId)
    } else if (keepTabId && tabs.value.some((t) => t.id === keepTabId)) {
      activeTabId.value = keepTabId
    }
  }

  function toggleActiveTabReadOnly() {
    const tab = activeTab.value
    if (!tab) return false
    tab.readOnly = !tab.readOnly
    setStatus(tab.readOnly ? '已开启只读保护模式' : '已解除只读限制，允许编辑')
    return tab.readOnly
  }

  return {
    requestCloseTab,
    doCloseTab,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    handleUnsavedModalChoice,
    toggleActiveTabReadOnly,
  }
}
