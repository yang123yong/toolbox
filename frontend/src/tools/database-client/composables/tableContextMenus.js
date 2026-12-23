// 表/行/库右键菜单状态与菜单项操作：负责三类菜单的定位、打开/关闭、行级复制与单元格快捷设置
import { reactive } from 'vue'
import { formatSqlDateTimeString, escapeSqlIdent } from './tableFilter.js'

export function createTableContextMenus({
  showToast,
  copy,
  currentTab,
  closeAllDropdowns,
  getConnState,
  getConnectionById,
  exportSqlModalRef,
  cellDetailModalRef,
  getCellDisplayVal,
  getDisplayedColumns,
  setActiveCell,
  setCellRange,
  getCellRangeStats,
  openDeleteRowsModal,
  pushUndoSnapshot,
  batchSetCellRangeValue,
  getLastCopiedRangeText,
  copyCellRangeData,
  pasteToCellRange,
}) {
  const contextMenu = reactive({
    visible: false,
    x: 0,
    y: 0,
    conn: null,
    database: '',
    table: '',
  })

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

  const dbContextMenu = reactive({
    visible: false,
    x: 0,
    y: 0,
    conn: null,
    database: '',
    isExpanded: false,
  })

  let lastContextMenuOpenTime = 0
  let lastRowContextMenuOpenTime = 0
  let lastDbContextMenuOpenTime = 0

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

  function handleRowContextMenu(e, tab, rowIdx, col = '') {
    openRowContextMenu(e, tab, rowIdx, col)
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

    const sql = `INSERT INTO ${escapeSqlIdent(tab.table)} (${cols.map(c => escapeSqlIdent(c)).join(', ')}) VALUES (${vals.join(', ')});`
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

    const setClauses = setCols.map(c => `${escapeSqlIdent(c)} = ${formatVal(getColVal(c))}`)

    // WHERE 条件：基于主键，若无主键则使用全部字段
    const whereCols = pks.length ? pks : tab.columns
    const whereClauses = whereCols.map(c => {
      const v = row[c]
      if (v === null || v === undefined) return `${escapeSqlIdent(c)} IS NULL`
      return `${escapeSqlIdent(c)} = ${formatVal(v)}`
    })

    const sql = `UPDATE ${escapeSqlIdent(tab.table)} SET ${setClauses.join(', ')} WHERE ${whereClauses.join(' AND ')};`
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

  function setCellNullFromMenu() {
    const { tab, rowIdx, col } = rowContextMenu
    closeRowContextMenu()
    if (!tab || rowIdx < 0 || !col) return
    pushUndoSnapshot?.(tab)
    const rowCount = tab.rows ? tab.rows.length : 0
    if (rowIdx < rowCount) {
      if (!tab.dirtyCells) tab.dirtyCells = {}
      if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
      tab.dirtyCells[rowIdx][col] = null
      if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = null
    } else if (tab.newDraftRows) {
      const draftIdx = rowIdx - rowCount
      if (tab.newDraftRows[draftIdx]) {
        tab.newDraftRows[draftIdx][col] = null
      }
    }
    showToast(`已将第 ${rowIdx + 1} 行「${col}」设为 NULL`, 'success')
  }

  function setCellEmptyStrFromMenu() {
    const { tab, rowIdx, col } = rowContextMenu
    closeRowContextMenu()
    if (!tab || rowIdx < 0 || !col) return
    pushUndoSnapshot?.(tab)
    const rowCount = tab.rows ? tab.rows.length : 0
    if (rowIdx < rowCount) {
      if (!tab.dirtyCells) tab.dirtyCells = {}
      if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
      tab.dirtyCells[rowIdx][col] = ''
      if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = ''
    } else if (tab.newDraftRows) {
      const draftIdx = rowIdx - rowCount
      if (tab.newDraftRows[draftIdx]) {
        tab.newDraftRows[draftIdx][col] = ''
      }
    }
    showToast(`已将第 ${rowIdx + 1} 行「${col}」设为空文本 ("")`, 'success')
  }

  function setCellBitValFromMenu(val) {
    const { tab, rowIdx, col } = rowContextMenu
    closeRowContextMenu()
    if (!tab || rowIdx < 0 || !col) return
    pushUndoSnapshot?.(tab)
    const targetVal = Number(val) === 1 ? 1 : 0
    const rowCount = tab.rows ? tab.rows.length : 0
    if (rowIdx < rowCount) {
      if (!tab.dirtyCells) tab.dirtyCells = {}
      if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
      tab.dirtyCells[rowIdx][col] = targetVal
      if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = targetVal
    } else if (tab.newDraftRows) {
      const draftIdx = rowIdx - rowCount
      if (tab.newDraftRows[draftIdx]) {
        tab.newDraftRows[draftIdx][col] = targetVal
      }
    }
    showToast(`已将第 ${rowIdx + 1} 行「${col}」设为 ${targetVal}`, 'success')
  }

  function setCellRangeNullFromMenu() {
    const { tab } = rowContextMenu
    closeRowContextMenu()
    if (!tab) return
    const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || [])
    batchSetCellRangeValue?.(tab, null, colsList, 'NULL')
  }

  function setCellRangeEmptyStrFromMenu() {
    const { tab } = rowContextMenu
    closeRowContextMenu()
    if (!tab) return
    const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || [])
    batchSetCellRangeValue?.(tab, '', colsList, '空文本 ("")')
  }

  function copyCellRangeFromMenu() {
    const { tab } = rowContextMenu
    closeRowContextMenu()
    if (!tab) return
    const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || [])
    copyCellRangeData?.(tab, colsList)
  }

  async function pasteToCellRangeFromMenu() {
    const { tab } = rowContextMenu
    closeRowContextMenu()
    if (!tab) return
    let clipText = ''
    try {
      if (navigator.clipboard?.readText) {
        clipText = await navigator.clipboard.readText()
      }
    } catch (e) {}
    const text = clipText || (getLastCopiedRangeText ? getLastCopiedRangeText() : '')
    if (!text) {
      showToast('剪贴板暂无可粘贴的表格数据', 'info')
      return
    }
    const colsList = getDisplayedColumns ? getDisplayedColumns(tab) : (tab.columns || [])
    pasteToCellRange?.(tab, text, colsList)
  }

  function openCellDetailFromMenu() {
    const { tab, rowIdx, col } = rowContextMenu
    if (!tab || !col) return
    const curVal = getCellDisplayVal(tab, rowIdx, col)
    cellDetailModalRef.value?.open({ tab, rowIdx, col, val: curVal })
    rowContextMenu.visible = false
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

  // ==========================================
  // 6.3 数据库节点右键菜单 (新建/删除库等操作由 databaseManagement 提供)
  // ==========================================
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

  return {
    contextMenu,
    rowContextMenu,
    dbContextMenu,
    openTableContextMenu,
    closeContextMenu,
    handleRowContextMenu,
    closeRowContextMenu,
    copyRowCellValue,
    copyRowColumnName,
    copySingleRowInsert,
    copyRowUpdate,
    deleteRowFromContextMenu,
    setCellNullFromMenu,
    setCellEmptyStrFromMenu,
    setCellBitValFromMenu,
    setCellRangeNullFromMenu,
    setCellRangeEmptyStrFromMenu,
    copyCellRangeFromMenu,
    pasteToCellRangeFromMenu,
    openCellDetailFromMenu,
    openDbContextMenu,
    closeDbContextMenu,
    openExportDatabaseSqlModal,
    openExportSqlModalForCurrentTable,
    openExportSqlModalFromMenu,
    handleGlobalPointerDown,
  }
}
