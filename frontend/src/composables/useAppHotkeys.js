// 应用全局快捷键：标签切换、快捷搜索、侧边栏折叠、关闭标签、Esc 关闭弹层
export function createAppKeydownHandler({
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
}) {
  return function onKeydown(event) {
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
}
