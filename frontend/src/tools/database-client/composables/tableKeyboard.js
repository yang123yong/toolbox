// 数据库工具全局快捷键分发：Ctrl+S 保存、Ctrl+W 关闭标签、Esc 逐层关闭浮层/弹窗/选区与表格键盘导航
export function createTableKeyboard({
  currentTab,
  closeTab,
  activeRightTabId,
  isActive,
  inlineEditing,
  showSqlHistoryDrawer,
  activeColVisibilityTabId,
  activeInsertDropdownTabId,
  activeQueryResultInsertDropdownTabId,
  deleteRowModal,
  contextMenu,
  rowContextMenu,
  dbContextMenu,
  dropModal,
  truncateModal,
  copyModal,
  renameModal,
  closeContextMenu,
  closeRowContextMenu,
  getDisplayedColumns,
  handleSaveDesignTab,
  submitAllChanges,
  finishCellEdit,
  startCellEdit,
  moveActiveCell,
  extendCellRange,
  clearCellSelection,
  undoLastChange,
  copyCellRangeData,
  copySelectedRowsData,
  getLastCopiedRangeText,
  pasteToCellRange,
  pasteRowsData,
  batchSetCellRangeValue,
}) {
  function handleTableKeyDown(e) {
    if (isActive && !isActive.value) return

    // 支持 Ctrl + S 快捷保存表设计结构或数据变更
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
      if (currentTab.value?.type === 'table-design') {
        e.preventDefault()
        handleSaveDesignTab?.(currentTab.value)
        return
      }
      if (currentTab.value?.type === 'table-data' || (!currentTab.value?.type && currentTab.value?.table)) {
        e.preventDefault()
        submitAllChanges?.(currentTab.value)
        return
      }
    }

    // 支持 Ctrl + W 快捷关闭当前活跃标签页
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'w') {
      if (activeRightTabId.value) {
        e.preventDefault()
        closeTab(activeRightTabId.value)
        return
      }
    }

    // 按 Escape 优先逐层关闭弹窗、右键菜单、筛选弹层、单元格就地编辑、空白草稿行或输入失焦，彻底防止意外退出数据库工具
    if (e.key === 'Escape') {
      if (currentTab.value?.previewModal?.visible) {
        currentTab.value.previewModal.visible = false
      } else if (showSqlHistoryDrawer?.value) {
        showSqlHistoryDrawer.value = false
      } else if (activeColVisibilityTabId?.value) {
        activeColVisibilityTabId.value = ''
      } else if (activeInsertDropdownTabId?.value || activeQueryResultInsertDropdownTabId?.value) {
        if (activeInsertDropdownTabId) activeInsertDropdownTabId.value = ''
        if (activeQueryResultInsertDropdownTabId) activeQueryResultInsertDropdownTabId.value = ''
      } else if (contextMenu.visible) {
        closeContextMenu()
      } else if (rowContextMenu.visible) {
        closeRowContextMenu()
      } else if (currentTab.value?.filterPopover?.visible) {
        currentTab.value.filterPopover.visible = false
      } else if (deleteRowModal.visible) {
        deleteRowModal.visible = false
      } else if (dropModal.visible) {
        dropModal.visible = false
      } else if (truncateModal.visible) {
        truncateModal.visible = false
      } else if (copyModal.visible) {
        copyModal.visible = false
      } else if (renameModal.visible) {
        renameModal.visible = false
      } else if (currentTab.value?.insertModal?.visible) {
        currentTab.value.insertModal.visible = false
      } else if (currentTab.value?.editCellModal?.visible) {
        currentTab.value.editCellModal.visible = false
      } else if (inlineEditing && inlineEditing.rowIdx >= 0) {
        finishCellEdit?.(currentTab.value, false)
      } else if (currentTab.value?.cellRange || currentTab.value?.activeCell) {
        clearCellSelection?.(currentTab.value)
      } else if (currentTab.value?.newDraftRows?.length) {
        // 若最后一行是未填写内容的空草稿行，按 Esc 自动撤销/移除该空行
        const drafts = currentTab.value.newDraftRows
        const lastDraft = drafts[drafts.length - 1]
        const isEmpty = (currentTab.value.columns || []).every(c => !lastDraft[c])
        if (isEmpty) {
          drafts.pop()
        }
      }

      const activeEl = document.activeElement
      if (activeEl && (activeEl.tagName === 'INPUT' || activeEl.tagName === 'TEXTAREA')) {
        activeEl.blur()
      }

      // 只要处于数据库工具内，所有 Esc 事件一律在此拦截消费，绝不向外层冒泡退出工具
      e.preventDefault()
      e.stopPropagation()
      return
    }

    if (!currentTab.value || currentTab.value.type !== 'table-data') return
    const tab = currentTab.value
    const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || [])
    const activeEl = document.activeElement
    const isEditingInline = Boolean(inlineEditing && inlineEditing.tabId === tab.id && inlineEditing.rowIdx >= 0)
    const isTextInputFocused = Boolean(
      activeEl && (activeEl.tagName === 'INPUT' || activeEl.tagName === 'TEXTAREA' || activeEl.tagName === 'SELECT' || activeEl.isContentEditable)
    )
    const hasBlockingDialog = Boolean(
      contextMenu.visible ||
      rowContextMenu.visible ||
      dbContextMenu.visible ||
      deleteRowModal.visible ||
      dropModal.visible ||
      truncateModal.visible ||
      copyModal.visible ||
      renameModal.visible ||
      tab.insertModal?.visible ||
      tab.editCellModal?.visible
    )

    function scrollCellIntoView(pos) {
      if (!pos) return
      const td = document.querySelector?.(`td[data-row-idx="${pos.rowIdx}"][data-col-idx="${pos.colIdx}"]`)
      td?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
    }

    // 行内编辑状态下支持 Tab / Shift+Tab 自动提交当前格并跳到相邻格
    if (isEditingInline && e.key === 'Tab') {
      e.preventDefault()
      finishCellEdit?.(tab, true)
      const pos = moveActiveCell?.(tab, 0, e.shiftKey ? -1 : 1, colsList, { wrap: true })
      scrollCellIntoView(pos)
      return
    }

    // Ctrl+Z / Cmd+Z: 未处于输入框打字时，撤销上一步网格暂存变更
    if ((e.ctrlKey || e.metaKey) && !e.shiftKey && e.key.toLowerCase() === 'z') {
      if (!isTextInputFocused && !hasBlockingDialog && undoLastChange) {
        if (undoLastChange(tab)) {
          e.preventDefault()
        }
        return
      }
    }

    // Ctrl+C / Cmd+C: 优先复制框选单元格区域；若未框选单元格则复制选中整行
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'c') {
      if (isTextInputFocused && activeEl.selectionStart !== activeEl.selectionEnd) {
        return // 用户正在选中文本框内的局部文本，保留系统原生复制
      }
      if (tab.cellRange && copyCellRangeData) {
        e.preventDefault()
        copyCellRangeData(tab, colsList)
        return
      }
      if (tab.selectedRows && tab.selectedRows.length > 0) {
        e.preventDefault()
        copySelectedRowsData(tab)
      }
      return
    }

    // Ctrl+V / Cmd+V: 若当前选中了目标单元格/区域则原地粘贴到对应位置，否则追加为下方新草稿行
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'v') {
      // 如果正在行内编辑单个 input，保留输入框原生粘贴
      if (activeEl && activeEl.classList.contains('inline-cell-input')) {
        return
      }
      // 如果焦点在普通的非表格单元格输入框中（且不是表格的 draft-cell-input），不拦截
      if (isTextInputFocused && !activeEl.classList.contains('draft-cell-input')) {
        return
      }
      e.preventDefault()
      const readTextPromise = navigator.clipboard?.readText
        ? navigator.clipboard.readText().catch(() => '')
        : Promise.resolve('')
      readTextPromise.then(clipText => {
        const text = clipText || (getLastCopiedRangeText ? getLastCopiedRangeText() : '')
        if (!text) return
        if ((tab.activeCell || tab.cellRange) && pasteToCellRange) {
          pasteToCellRange(tab, text, colsList)
        } else if (text.includes('\n') || text.includes('\t')) {
          pasteRowsData(tab, text)
        }
      }).catch(() => {})
      return
    }

    // 非输入框聚焦且无弹窗遮挡时，启用数据表格键盘导航与快捷批处理
    if (!isTextInputFocused && !isEditingInline && !hasBlockingDialog) {
      const arrowMap = {
        ArrowUp: [-1, 0],
        ArrowDown: [1, 0],
        ArrowLeft: [0, -1],
        ArrowRight: [0, 1],
      }
      if (arrowMap[e.key] && !e.ctrlKey && !e.metaKey && !e.altKey) {
        const [dRow, dCol] = arrowMap[e.key]
        if (tab.activeCell || tab.cellRange || tab.rows?.length) {
          e.preventDefault()
          const pos = e.shiftKey
            ? extendCellRange?.(tab, dRow, dCol, colsList)
            : moveActiveCell?.(tab, dRow, dCol, colsList)
          scrollCellIntoView(pos)
        }
        return
      }

      if (e.key === 'Tab' && !e.ctrlKey && !e.metaKey && !e.altKey && (tab.activeCell || tab.cellRange)) {
        e.preventDefault()
        const pos = moveActiveCell?.(tab, 0, e.shiftKey ? -1 : 1, colsList, { wrap: true })
        scrollCellIntoView(pos)
        return
      }

      if ((e.key === 'Enter' || e.key === 'F2') && tab.activeCell && !e.ctrlKey && !e.metaKey && !e.altKey) {
        if (activeEl && (activeEl.tagName === 'BUTTON' || activeEl.tagName === 'A')) return
        e.preventDefault()
        const rowCount = tab.rows ? tab.rows.length : 0
        if (tab.activeCell.rowIdx < rowCount) {
          startCellEdit?.(tab, tab.activeCell.rowIdx, tab.activeCell.col)
        } else {
          const draftIdx = tab.activeCell.rowIdx - rowCount
          const draftInput = document.getElementById?.(`draft-input-${draftIdx}-${tab.activeCell.col}`)
          draftInput?.focus?.()
        }
        return
      }

      if (e.key === 'Delete' && (tab.cellRange || tab.activeCell) && !e.ctrlKey && !e.metaKey && !e.altKey) {
        e.preventDefault()
        batchSetCellRangeValue?.(tab, null, colsList, 'NULL')
      }
    }
  }

  return { handleTableKeyDown }
}
