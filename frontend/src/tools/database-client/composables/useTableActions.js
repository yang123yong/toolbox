// 业务逻辑组合式函数：负责表级/库级右键交互逻辑、重命名/复制/清空/删除操作触发与全局快捷键分发
import { reactive } from 'vue'
import { formatSqlDateTimeString } from './useTableData.js'

export function useTableActions({
  silentRun,
  closeAllDropdowns,
  currentTab,
  showToast,
  copy,
  getConnState,
  getConnectionById,
  openTabs,
  activeRightTabId,
  closeTab,
  openSqlConsoleTab,
  openTableDesignTab,
  openNewTableDesignTab,
  refreshDatabaseTables,
  refreshDbOverviewTables,
  openDeleteRowsModal,
  deleteRowModal,
  exportSqlModalRef,
  cellDetailModalRef,
  getCellDisplayVal,
  loadDatabases,
  loadTables,
  fetchTableData,
  finishCellEdit,
  startCellEdit,
  getDisplayedColumns,
  setActiveCell,
  setCellRange,
  clearCellSelection,
  getCellRangeStats,
  moveActiveCell,
  extendCellRange,
  batchSetCellRangeValue,
  pushUndoSnapshot,
  undoLastChange,
  getLastCopiedRangeText,
  copyCellRangeData,
  pasteToCellRange,
  copySelectedRowsData,
  pasteRowsData,
  handleSaveDesignTab,
  submitAllChanges,
  showSqlHistoryDrawer,
  isActive,
  inlineEditing,
  activeColVisibilityTabId,
  activeInsertDropdownTabId,
  activeQueryResultInsertDropdownTabId,
}) {
// ==========================================
// 6. 表级右键菜单与快捷管理 (重命名 / 复制 / 清空 / 删除)
// ==========================================
const contextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  conn: null,
  database: '',
  table: '',
})

const renameModal = reactive({
  visible: false,
  conn: null,
  database: '',
  oldTable: '',
  newTable: '',
  loading: false,
})

const copyModal = reactive({
  visible: false,
  conn: null,
  database: '',
  sourceTable: '',
  targetTable: '',
  withData: true,
  loading: false,
})

const truncateModal = reactive({
  visible: false,
  conn: null,
  database: '',
  table: '',
  loading: false,
})

const dropModal = reactive({
  visible: false,
  conn: null,
  database: '',
  table: '',
  loading: false,
})

let lastContextMenuOpenTime = 0

function openTableContextMenu(e, conn, dbName, tableName) {
  if (e) {
    if (e.preventDefault) e.preventDefault()
    if (e.stopPropagation) e.stopPropagation()
  }
  lastContextMenuOpenTime = Date.now()

  const clientX = e?.clientX ?? (window.innerWidth / 2)
  const clientY = e?.clientY ?? (window.innerHeight / 2)
  const menuWidth = 180
  const menuHeight = 300
  const x = Math.min(clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(clientY, window.innerHeight - menuHeight - 10)

  contextMenu.x = Math.max(10, x)
  contextMenu.y = Math.max(10, y)
  contextMenu.conn = conn
  contextMenu.database = dbName
  contextMenu.table = tableName
  contextMenu.visible = true
}

function closeContextMenu() {
  contextMenu.visible = false
}

// ==========================================
// 6.2 数据行级右键菜单 (复制值 / 字段名 / INSERT / UPDATE / 删除行)
// ==========================================
const rowContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  tab: null,
  rowIdx: -1,
  row: null,
  col: '',
  cellVal: null,
  rangeStats: null,
})

let lastRowContextMenuOpenTime = 0

function openRowContextMenu(e, tab, rowIdx, col = '') {
  if (e) {
    if (e.preventDefault) e.preventDefault()
    if (e.stopPropagation) e.stopPropagation()
  }
  lastRowContextMenuOpenTime = Date.now()
  closeContextMenu()

  if (!tab) return
  const rowCount = tab.rows ? tab.rows.length : 0
  const isDraftRow = tab.newDraftRows && rowIdx >= rowCount
  const draftIdx = isDraftRow ? rowIdx - rowCount : -1
  const row = isDraftRow ? tab.newDraftRows[draftIdx] : tab.rows?.[rowIdx]
  if (!row) return

  // 如果右键点击的行未被选中，自动将其设为当前选中行
  if (!tab.selectedRows.includes(rowIdx)) {
    tab.selectedRows = [rowIdx]
    tab.lastSelectedRowIdx = rowIdx
  }

  // 若右键点击某单元格且不在已有框选区域内，自动把锚点定位到该格以便直接右键粘贴
  const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || [])
  const colIdx = col ? colsList.indexOf(col) : -1
  if (col && colIdx >= 0) {
    const r = tab.cellRange
    const inExistingRange = Boolean(
      r &&
      (r.endRow > r.startRow || r.endColIdx > r.startColIdx) &&
      rowIdx >= r.startRow &&
      rowIdx <= r.endRow &&
      colIdx >= r.startColIdx &&
      colIdx <= r.endColIdx
    )
    if (!inExistingRange) {
      setActiveCell?.(tab, rowIdx, col)
      setCellRange?.(tab, rowIdx, rowIdx, colIdx, colIdx)
    }
  }
  rowContextMenu.rangeStats = getCellRangeStats ? getCellRangeStats(tab) : null

  const clientX = e?.clientX ?? (window.innerWidth / 2)
  const clientY = e?.clientY ?? (window.innerHeight / 2)
  const menuWidth = 230
  const menuHeight = 280
  const x = Math.min(clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(clientY, window.innerHeight - menuHeight - 10)

  rowContextMenu.x = Math.max(10, x)
  rowContextMenu.y = Math.max(10, y)
  rowContextMenu.tab = tab
  rowContextMenu.rowIdx = rowIdx
  rowContextMenu.row = row
  rowContextMenu.col = col
  rowContextMenu.cellVal = col ? (getCellDisplayVal ? getCellDisplayVal(tab, rowIdx, col) : (tab.dirtyCells?.[rowIdx]?.[col] !== undefined ? tab.dirtyCells[rowIdx][col] : row[col])) : null
  rowContextMenu.visible = true
}

function closeRowContextMenu() {
  rowContextMenu.visible = false
}

// 复制单元格数据值
function copyRowCellValue() {
  const { cellVal, col } = rowContextMenu
  closeRowContextMenu()
  if (cellVal === null || cellVal === undefined) {
    copy('NULL')
    showToast(`已复制字段 [${col}] 的值: NULL`, 'success')
  } else {
    copy(String(cellVal))
    showToast(`已复制字段 [${col}] 的数据值到剪贴板`, 'success')
  }
}

// 复制字段名
function copyRowColumnName() {
  const { col } = rowContextMenu
  closeRowContextMenu()
  if (!col) return
  copy(col)
  showToast(`已复制字段名「${col}」到剪贴板`, 'success')
}

// 复制当前行的 INSERT (含主键 / 不含主键)
function copySingleRowInsert(includePk = true) {
  const { tab, row, rowIdx } = rowContextMenu
  closeRowContextMenu()
  if (!tab || !row) return

  let pks = tab.primaryKeys || []
  if (!pks.length && !includePk) {
    const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
    if (idCol) pks = [idCol]
  }

  const cols = includePk ? tab.columns : tab.columns.filter(c => !pks.includes(c))
  if (!cols.length) {
    showToast('排除主键后该表无剩余可用字段', 'warning')
    return
  }

  const vals = cols.map(c => {
    let val = getCellDisplayVal ? getCellDisplayVal(tab, rowIdx, c) : (tab.dirtyCells?.[rowIdx]?.[c] !== undefined ? tab.dirtyCells[rowIdx][c] : row[c])
    if (val === null || val === undefined) return 'NULL'
    if (typeof val === 'number') return val
    val = formatSqlDateTimeString(val)
    return `'${String(val).replace(/'/g, "''")}'`
  })

  const sql = `INSERT INTO \`${tab.table}\` (\`${cols.join('`, `')}\`) VALUES (${vals.join(', ')});`
  copy(sql)
  const pkTag = includePk ? ' (含主键)' : (pks.length ? ` (不含主键: ${pks.join(', ')})` : ' (不含主键)')
  showToast(`已复制第 ${rowIdx + 1} 行 INSERT 语句${pkTag}到剪贴板！`, 'success')
}

// 复制当前行的 UPDATE 语句 (基于主键条件生成)
function copyRowUpdate() {
  const { tab, row, rowIdx } = rowContextMenu
  closeRowContextMenu()
  if (!tab || !row) return

  let pks = tab.primaryKeys || []
  if (!pks.length) {
    const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
    if (idCol) pks = [idCol]
  }

  // SET 列：排除主键列，如果只有主键列则使用全部列
  let setCols = tab.columns.filter(c => !pks.includes(c))
  if (!setCols.length) {
    setCols = tab.columns
  }

  const formatVal = (v) => {
    if (v === null || v === undefined) return 'NULL'
    if (typeof v === 'number') return v
    return `'${String(formatSqlDateTimeString(v)).replace(/'/g, "''")}'`
  }

  const getColVal = (c) => {
    return getCellDisplayVal ? getCellDisplayVal(tab, rowIdx, c) : (tab.dirtyCells?.[rowIdx]?.[c] !== undefined ? tab.dirtyCells[rowIdx][c] : row[c])
  }

  const setClauses = setCols.map(c => `\`${c}\` = ${formatVal(getColVal(c))}`)

  // WHERE 条件：基于主键，若无主键则使用全部字段
  const whereCols = pks.length ? pks : tab.columns
  const whereClauses = whereCols.map(c => {
    const v = row[c]
    if (v === null || v === undefined) return `\`${c}\` IS NULL`
    return `\`${c}\` = ${formatVal(v)}`
  })

  const sql = `UPDATE \`${tab.table}\` SET ${setClauses.join(', ')} WHERE ${whereClauses.join(' AND ')};`
  copy(sql)
  showToast(`已复制第 ${rowIdx + 1} 行 UPDATE 语句到剪贴板！`, 'success')
}

// 右键菜单中快捷触发删除此行
function deleteRowFromContextMenu() {
  const { tab, rowIdx } = rowContextMenu
  closeRowContextMenu()
  if (!tab || rowIdx < 0) return
  if (tab.rows && rowIdx >= tab.rows.length) {
    const draftIdx = rowIdx - tab.rows.length
    if (tab.newDraftRows && tab.newDraftRows[draftIdx]) {
      tab.newDraftRows.splice(draftIdx, 1)
      tab.selectedRows = []
      showToast('已取消该新增草稿行', 'info')
      return
    }
  }
  tab.selectedRows = [rowIdx]
  openDeleteRowsModal(tab)
}

function handleGlobalPointerDown(e) {
  // 若刚打开不到 200ms，忽略，防止右键按键抬起或浏览器合成事件触发即刻关闭
  if (Date.now() - lastContextMenuOpenTime < 200 || Date.now() - lastRowContextMenuOpenTime < 200 || Date.now() - lastDbContextMenuOpenTime < 200) return
  if (e?.target?.closest && (e.target.closest('.db-context-menu') || e.target.closest('.db-row-context-menu') || e.target.closest('.db-node-context-menu'))) return
  closeContextMenu()
  closeRowContextMenu()
  closeDbContextMenu()

  // 若点击不在筛选浮窗内且不在触发按钮上，关闭筛选浮窗
  const isInsideWhere = Boolean(e?.target?.closest && (e.target.closest('.filter-popover-card') || e.target.closest('.where-filter-trigger')))
  if (!isInsideWhere && currentTab.value && currentTab.value.showFilterPopover) {
    currentTab.value.showFilterPopover = false
  }

  // 若点击不在列显示/插入下拉内，关闭下拉
  const isInsideDropdown = Boolean(e?.target?.closest && (
    e.target.closest('.insert-dropdown-wrap') ||
    e.target.closest('.insert-dropdown-menu') ||
    e.target.closest('.col-visibility-wrap') ||
    e.target.closest('.col-visibility-popover')
  ))
  if (!isInsideDropdown && closeAllDropdowns) {
    closeAllDropdowns()
  }
}

// 复制表名
function copyTableNameFromMenu() {
  const { table } = contextMenu
  closeContextMenu()
  if (!table) return
  copy(table)
  showToast(`已复制表名「${table}」到剪贴板`, 'success')
}

// 刷新当前表所在的数据库
function refreshDatabaseFromTableMenu() {
  const { conn, database } = contextMenu
  closeContextMenu()
  if (!conn || !database) return
  const connId = typeof conn === 'object' ? conn?.id : conn
  if (typeof loadTables === 'function') {
    loadTables(connId, database)
  } else if (typeof refreshDatabaseTables === 'function') {
    refreshDatabaseTables(connId, database)
  }
  showToast(`已刷新数据库「${database}」`, 'info')
}

// 折叠当前表所属的数据库节点
function collapseDatabaseFromTableMenu() {
  const { conn, database } = contextMenu
  closeContextMenu()
  if (!conn || !database || typeof getConnState !== 'function') return
  const connId = typeof conn === 'object' ? conn?.id : conn
  const state = getConnState(connId)
  if (!state) return
  if (!state.expandedDbs) state.expandedDbs = {}
  state.expandedDbs[database] = false
}

// 打开设计表结构 Tab
function openDesignTabFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  openTableDesignTab(conn, database, table)
}

// 打开重命名弹窗
function openRenameModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  renameModal.conn = conn
  renameModal.database = database
  renameModal.oldTable = table
  renameModal.newTable = table
  renameModal.loading = false
  renameModal.visible = true
}

// 提交重命名
async function submitRenameTable() {
  const newName = renameModal.newTable.trim()
  if (!newName) {
    showToast('请输入新表名', 'warning')
    return
  }
  if (newName === renameModal.oldTable) {
    showToast('新表名不能与原表名相同', 'warning')
    return
  }

  renameModal.loading = true
  try {
    const res = await silentRun({
      action: 'rename-table',
      connId: renameModal.conn.id,
      database: renameModal.database,
      table: renameModal.oldTable,
      newTable: newName,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${renameModal.oldTable}」已成功重命名为「${newName}」`, 'success')
      // 同步更新打开中的 Tab
      openTabs.value.forEach(tab => {
        if (tab.connId === renameModal.conn.id && tab.database === renameModal.database && tab.table === renameModal.oldTable) {
          tab.table = newName
          if (tab.type === 'table-data') tab.title = newName
          if (tab.type === 'table-schema') tab.title = `结构: ${newName}`
        }
      })
      // 重新加载表列表
      await loadTables(renameModal.conn.id, renameModal.database)
      renameModal.visible = false
    } else {
      showToast(`重命名失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`重命名异常: ${err?.message || err}`, 'error')
  } finally {
    renameModal.loading = false
  }
}

// 打开复制表弹窗
function openCopyModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  copyModal.conn = conn
  copyModal.database = database
  copyModal.sourceTable = table
  copyModal.targetTable = `${table}_copy`
  copyModal.withData = true
  copyModal.loading = false
  copyModal.visible = true
}

// 提交复制表
async function submitCopyTable() {
  const targetName = copyModal.targetTable.trim()
  if (!targetName) {
    showToast('请输入目标表名', 'warning')
    return
  }
  if (targetName === copyModal.sourceTable) {
    showToast('目标表名不能与原表名相同', 'warning')
    return
  }

  copyModal.loading = true
  try {
    const res = await silentRun({
      action: 'copy-table',
      connId: copyModal.conn.id,
      database: copyModal.database,
      table: copyModal.sourceTable,
      targetTable: targetName,
      withData: copyModal.withData,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${copyModal.sourceTable}」已成功复制为「${targetName}」`, 'success')
      await loadTables(copyModal.conn.id, copyModal.database)
      copyModal.visible = false
    } else {
      showToast(`复制表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`复制表异常: ${err?.message || err}`, 'error')
  } finally {
    copyModal.loading = false
  }
}

// 打开清空表二次确认弹窗
function openTruncateModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  truncateModal.conn = conn
  truncateModal.database = database
  truncateModal.table = table
  truncateModal.loading = false
  truncateModal.visible = true
}

// 提交清空表数据
async function submitTruncateTable() {
  const { conn, database, table } = truncateModal
  if (!conn || !database || !table) return

  truncateModal.loading = true
  try {
    const res = await silentRun({
      action: 'truncate-table',
      connId: conn.id,
      database,
      table,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${table}」数据已成功清空`, 'success')
      // 刷新列表和可能打开的表 Tab
      await loadTables(conn.id, database)
      openTabs.value.forEach(tab => {
        if (tab.connId === conn.id && tab.database === database && tab.table === table && tab.type === 'table-data') {
          fetchTableData(tab)
        }
      })
      truncateModal.visible = false
    } else {
      showToast(`清空表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`清空表异常: ${err?.message || err}`, 'error')
  } finally {
    truncateModal.loading = false
  }
}

// 打开删除表二次确认弹窗
function openDropModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  dropModal.conn = conn
  dropModal.database = database
  dropModal.table = table
  dropModal.loading = false
  dropModal.visible = true
}

// 提交彻底删除表
async function submitDropTable() {
  const { conn, database, table } = dropModal
  if (!conn || !database || !table) return

  dropModal.loading = true
  try {
    const res = await silentRun({
      action: 'drop-table',
      connId: conn.id,
      database,
      table,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${table}」已彻底删除`, 'success')
      // 移除关联的 Tabs
      const removedIds = openTabs.value
        .filter(t => t.connId === conn.id && t.database === database && t.table === table)
        .map(t => t.id)
      openTabs.value = openTabs.value.filter(t => !removedIds.includes(t.id))
      if (removedIds.includes(activeRightTabId.value)) {
        activeRightTabId.value = openTabs.value[0]?.id || ''
      }
      // 刷新表列表
      await loadTables(conn.id, database)
      dropModal.visible = false
    } else {
      showToast(`删除表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`删除表异常: ${err?.message || err}`, 'error')
  } finally {
    dropModal.loading = false
  }
}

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

// ==========================================
// 6.3 数据库节点右键菜单与库管理 (新建/删除库)
// ==========================================
let lastDbContextMenuOpenTime = 0
const dbContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  conn: null,
  database: '',
  isExpanded: false,
})

function openDbContextMenu(e, conn, dbName) {
  if (e) {
    if (e.preventDefault) e.preventDefault()
    if (e.stopPropagation) e.stopPropagation()
  }
  lastDbContextMenuOpenTime = Date.now()
  closeContextMenu()
  closeRowContextMenu()

  const clientX = e?.clientX ?? (window.innerWidth / 2)
  const clientY = e?.clientY ?? (window.innerHeight / 2)
  const menuWidth = 190
  const menuHeight = 290
  const x = Math.min(clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(clientY, window.innerHeight - menuHeight - 10)

  const connId = typeof conn === 'object' ? conn?.id : conn
  const state = typeof getConnState === 'function' ? getConnState(connId) : null

  dbContextMenu.x = Math.max(10, x)
  dbContextMenu.y = Math.max(10, y)
  dbContextMenu.conn = conn
  dbContextMenu.database = dbName
  dbContextMenu.isExpanded = Boolean(state?.expandedDbs?.[dbName])
  dbContextMenu.visible = true
}

function closeDbContextMenu() {
  dbContextMenu.visible = false
}

// 复制库名
function copyDatabaseNameFromMenu() {
  const { database } = dbContextMenu
  closeDbContextMenu()
  if (!database) return
  copy(database)
  showToast(`已复制数据库名「${database}」到剪贴板`, 'success')
}

// 刷新库
function refreshDatabaseFromMenu() {
  const { conn, database } = dbContextMenu
  closeDbContextMenu()
  if (!conn || !database) return
  loadTables(conn.id, database)
  showToast(`已刷新数据库「${database}」`, 'info')
}

// 折叠 / 展开当前数据库节点
function toggleDatabaseExpandFromMenu() {
  const { conn, database } = dbContextMenu
  closeDbContextMenu()
  if (!conn || !database || typeof getConnState !== 'function') return
  const connId = typeof conn === 'object' ? conn?.id : conn
  const state = getConnState(connId)
  if (!state) return
  if (!state.expandedDbs) state.expandedDbs = {}
  const next = !state.expandedDbs[database]
  state.expandedDbs[database] = next
  if (next && !state.tablesMap?.[database] && typeof loadTables === 'function') {
    loadTables(connId, database)
  }
}

// 收起该连接下全部已展开的数据库节点
function collapseAllDatabasesFromMenu() {
  const { conn } = dbContextMenu
  closeDbContextMenu()
  if (!conn || typeof getConnState !== 'function') return
  const connId = typeof conn === 'object' ? conn?.id : conn
  const state = getConnState(connId)
  if (!state) return
  state.expandedDbs = {}
}

// 新建数据库弹窗状态
const createDbModal = reactive({
  visible: false,
  conn: null,
  name: '',
  charset: 'utf8mb4',
  collation: 'utf8mb4_general_ci',
  submitting: false,
})

function openCreateDbModal(conn) {
  createDbModal.conn = conn
  createDbModal.name = ''
  createDbModal.charset = 'utf8mb4'
  createDbModal.collation = 'utf8mb4_general_ci'
  createDbModal.submitting = false
  createDbModal.visible = true
}

function onCharsetChange() {
  if (createDbModal.charset === 'utf8mb4') {
    createDbModal.collation = 'utf8mb4_general_ci'
  } else if (createDbModal.charset === 'utf8') {
    createDbModal.collation = 'utf8_general_ci'
  } else if (createDbModal.charset === 'gbk') {
    createDbModal.collation = 'gbk_chinese_ci'
  } else if (createDbModal.charset === 'latin1') {
    createDbModal.collation = 'latin1_swedish_ci'
  }
}

async function submitCreateDb() {
  const dbName = createDbModal.name.trim()
  if (!dbName) {
    showToast('请输入数据库名称', 'warning')
    return
  }
  createDbModal.submitting = true
  try {
    const res = await silentRun({
      action: 'create-database',
      connId: createDbModal.conn.id,
      database: dbName,
      charset: createDbModal.charset,
      collation: createDbModal.collation,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`数据库「${dbName}」创建成功！`, 'success')
      createDbModal.visible = false
      if (typeof loadDatabases === 'function') {
        await loadDatabases(createDbModal.conn.id)
      }
      const cState = getConnState(createDbModal.conn.id)
      if (!cState.expandedDbs) cState.expandedDbs = {}
      cState.expandedDbs[dbName] = true
      if (typeof loadTables === 'function') {
        await loadTables(createDbModal.conn.id, dbName)
      } else if (typeof refreshDatabaseTables === 'function') {
        await refreshDatabaseTables(createDbModal.conn.id, dbName)
      }
    } else {
      showToast(`创建数据库失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`创建数据库异常: ${err?.message || err}`, 'error')
  } finally {
    createDbModal.submitting = false
  }
}

// 删除数据库二次确认弹窗
const dropDbModal = reactive({
  visible: false,
  conn: null,
  database: '',
  inputName: '',
  loading: false,
})

function openDropDbModalFromMenu() {
  const { conn, database } = dbContextMenu
  closeDbContextMenu()
  if (!conn || !database) return
  dropDbModal.conn = conn
  dropDbModal.database = database
  dropDbModal.inputName = ''
  dropDbModal.loading = false
  dropDbModal.visible = true
}

async function submitDropDatabase() {
  const { conn, database, inputName } = dropDbModal
  if (!conn || !database) return
  if (inputName.trim() !== database) {
    showToast('输入的数据库名称不匹配，请重新输入', 'warning')
    return
  }

  dropDbModal.loading = true
  try {
    const res = await silentRun({
      action: 'drop-database',
      connId: conn.id,
      database,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`数据库「${database}」已彻底删除`, 'success')
      const cState = getConnState(conn.id)
      if (cState?.expandedDbs) {
        delete cState.expandedDbs[database]
      }
      const removedIds = openTabs.value
        .filter(t => t.connId === conn.id && t.database === database)
        .map(t => t.id)
      openTabs.value = openTabs.value.filter(t => !removedIds.includes(t.id))
      if (removedIds.includes(activeRightTabId.value)) {
        activeRightTabId.value = openTabs.value[0]?.id || ''
      }
      if (typeof loadDatabases === 'function') {
        await loadDatabases(conn.id)
      }
      dropDbModal.visible = false
    } else {
      showToast(`删除数据库失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`删除数据库异常: ${err?.message || err}`, 'error')
  } finally {
    dropDbModal.loading = false
  }
}


  function openExportDatabaseSqlModal(conn, database) {
    closeDbContextMenu()
    exportSqlModalRef.value?.openForDatabase(conn, database)
  }

  function openExportSqlModalForCurrentTable(tab) {
    if (!tab) return
    const conn = getConnectionById(tab.connId)
    exportSqlModalRef.value?.openForTable(conn, tab.database, tab.table)
  }

  function openExportSqlModalFromMenu() {
    if (!contextMenu.conn || !contextMenu.database || !contextMenu.table) return
    exportSqlModalRef.value?.openForTable(contextMenu.conn, contextMenu.database, contextMenu.table)
    contextMenu.visible = false
  }

  function openCellDetailFromMenu() {
    const { tab, rowIdx, col } = rowContextMenu
    if (!tab || !col) return
    const curVal = getCellDisplayVal(tab, rowIdx, col)
    cellDetailModalRef.value?.open({ tab, rowIdx, col, val: curVal })
    rowContextMenu.visible = false
  }


function handleRowContextMenu(e, tab, rowIdx, col = '') {
  openRowContextMenu(e, tab, rowIdx, col);
}

function setCellNullFromMenu() {
  const { tab, rowIdx, col } = rowContextMenu;
  closeRowContextMenu();
  if (!tab || rowIdx < 0 || !col) return;
  pushUndoSnapshot?.(tab);
  const rowCount = tab.rows ? tab.rows.length : 0;
  if (rowIdx < rowCount) {
    if (!tab.dirtyCells) tab.dirtyCells = {};
    if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {};
    tab.dirtyCells[rowIdx][col] = null;
    if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = null;
  } else if (tab.newDraftRows) {
    const draftIdx = rowIdx - rowCount;
    if (tab.newDraftRows[draftIdx]) {
      tab.newDraftRows[draftIdx][col] = null;
    }
  }
  showToast(`已将第 ${rowIdx + 1} 行「${col}」设为 NULL`, 'success');
}

function setCellEmptyStrFromMenu() {
  const { tab, rowIdx, col } = rowContextMenu;
  closeRowContextMenu();
  if (!tab || rowIdx < 0 || !col) return;
  pushUndoSnapshot?.(tab);
  const rowCount = tab.rows ? tab.rows.length : 0;
  if (rowIdx < rowCount) {
    if (!tab.dirtyCells) tab.dirtyCells = {};
    if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {};
    tab.dirtyCells[rowIdx][col] = '';
    if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = '';
  } else if (tab.newDraftRows) {
    const draftIdx = rowIdx - rowCount;
    if (tab.newDraftRows[draftIdx]) {
      tab.newDraftRows[draftIdx][col] = '';
    }
  }
  showToast(`已将第 ${rowIdx + 1} 行「${col}」设为空文本 ("")`, 'success');
}

function setCellBitValFromMenu(val) {
  const { tab, rowIdx, col } = rowContextMenu;
  closeRowContextMenu();
  if (!tab || rowIdx < 0 || !col) return;
  pushUndoSnapshot?.(tab);
  const targetVal = Number(val) === 1 ? 1 : 0;
  const rowCount = tab.rows ? tab.rows.length : 0;
  if (rowIdx < rowCount) {
    if (!tab.dirtyCells) tab.dirtyCells = {};
    if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {};
    tab.dirtyCells[rowIdx][col] = targetVal;
    if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = targetVal;
  } else if (tab.newDraftRows) {
    const draftIdx = rowIdx - rowCount;
    if (tab.newDraftRows[draftIdx]) {
      tab.newDraftRows[draftIdx][col] = targetVal;
    }
  }
  showToast(`已将第 ${rowIdx + 1} 行「${col}」设为 ${targetVal}`, 'success');
}

function setCellRangeNullFromMenu() {
  const { tab } = rowContextMenu;
  closeRowContextMenu();
  if (!tab) return;
  const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || []);
  batchSetCellRangeValue?.(tab, null, colsList, 'NULL');
}

function setCellRangeEmptyStrFromMenu() {
  const { tab } = rowContextMenu;
  closeRowContextMenu();
  if (!tab) return;
  const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || []);
  batchSetCellRangeValue?.(tab, '', colsList, '空文本 ("")');
}

function copyCellRangeFromMenu() {
  const { tab } = rowContextMenu;
  closeRowContextMenu();
  if (!tab) return;
  const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || []);
  copyCellRangeData?.(tab, colsList);
}

async function pasteToCellRangeFromMenu() {
  const { tab } = rowContextMenu;
  closeRowContextMenu();
  if (!tab) return;
  let clipText = '';
  try {
    if (navigator.clipboard?.readText) {
      clipText = await navigator.clipboard.readText();
    }
  } catch (e) {}
  const text = clipText || (getLastCopiedRangeText ? getLastCopiedRangeText() : '');
  if (!text) {
    showToast('剪贴板暂无可粘贴的表格数据', 'info');
    return;
  }
  const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || []);
  pasteToCellRange?.(tab, text, colsList);
}

  return {
    contextMenu,
    rowContextMenu,
    dbContextMenu,
    renameModal,
    copyModal,
    truncateModal,
    dropModal,
    createDbModal,
    dropDbModal,
    onCharsetChange,
    openTableContextMenu,
    copyTableNameFromMenu,
    refreshDatabaseFromTableMenu,
    collapseDatabaseFromTableMenu,
    openDesignTabFromMenu,
    openRenameModalFromMenu,
    submitRenameTable,
    openCopyModalFromMenu,
    submitCopyTable,
    openTruncateModalFromMenu,
    submitTruncateTable,
    openDropModalFromMenu,
    submitDropTable,
    handleRowContextMenu,
    openCellDetailFromMenu,
    setCellNullFromMenu,
    setCellEmptyStrFromMenu,
    setCellBitValFromMenu,
    setCellRangeNullFromMenu,
    setCellRangeEmptyStrFromMenu,
    copyRowCellValue,
    copyCellRangeFromMenu,
    pasteToCellRangeFromMenu,
    copyRowColumnName,
    copySingleRowInsert,
    copyRowUpdate,
    deleteRowFromContextMenu,
    openDbContextMenu,
    closeDbContextMenu,
    copyDatabaseNameFromMenu,
    refreshDatabaseFromMenu,
    toggleDatabaseExpandFromMenu,
    collapseAllDatabasesFromMenu,
    openCreateDbModal,
    submitCreateDb,
    openDropDbModalFromMenu,
    submitDropDatabase,
    openExportDatabaseSqlModal,
    openExportSqlModalForCurrentTable,
    openExportSqlModalFromMenu,
    handleGlobalPointerDown,
    handleTableKeyDown,
  }
}
