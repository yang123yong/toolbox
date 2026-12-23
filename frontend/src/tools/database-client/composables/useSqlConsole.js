import { ref, reactive, markRaw, getCurrentInstance, onMounted, onUnmounted } from 'vue'
import { formatSqlDateTimeString, escapeSqlIdent } from './useTableData.js'
import { loadDatabaseClientPrefs, saveDatabaseClientPrefs } from '../utils/databaseClientPrefs.js'
import { findStatementAtCursor, getExplainDiagnostic, formatSqlText } from '../utils/sqlConsoleHelpers.js'
import { useSqlConsoleHistory } from './useSqlConsoleHistory.js'
// 业务逻辑组合式函数：负责 SQL 脚本执行与中断调度、执行历史本地管理、词法单句解析切分与 EXPLAIN 性能诊断

export function useSqlConsole({ runner, silentRun, showToast, copy, currentTab, exportDataAs }) {
// ------------------------------------------
// 1. 选中执行与 SQL 编辑器引用 (Run Selected SQL)
// ------------------------------------------
const sqlEditorRefs = ref({})
function updateSelectedSql(tab) {
  const el = sqlEditorRefs.value[tab.id]
  if (el && el.selectionStart !== el.selectionEnd) {
    const sel = tab.sqlText.substring(el.selectionStart, el.selectionEnd).trim()
    tab.selectedSql = sel
  } else {
    tab.selectedSql = ''
  }
}

// ------------------------------------------
// 2. SQL 执行历史记录持久化与抽屉控制 (Query History)
// ------------------------------------------
const {
  globalSqlHistory,
  showSqlHistoryDrawer,
  sqlHistoryKeyword,
  filteredSqlHistory,
  loadSqlHistory,
  saveSqlHistory,
  clearSqlHistory,
  removeSqlHistoryItem,
  applySqlHistory,
  appendSqlHistoryItem,
} = useSqlConsoleHistory({ showToast, currentTab, updateSelectedSql })

// ------------------------------------------
// 5. SQL 一键格式化与美化 (SQL Formatter)
// ------------------------------------------
function prettifySql(tab) {
  if (!tab || !tab.sqlText || !tab.sqlText.trim()) {
    showToast('当前编辑器内容为空，无需美化', 'info')
    return
  }
  const formatted = formatSqlText(tab.sqlText)
  tab.sqlText = formatted
  showToast('已成功美化 SQL 语句', 'success')
  updateSelectedSql(tab)
}

// ------------------------------------------
// 3. 数据表格列宽自由拖拽 (Resizable Columns)
// ------------------------------------------
const initialPrefs = loadDatabaseClientPrefs()
const tableColWidths = reactive({ ...initialPrefs.tableColWidths })
let isResizingCol = false
let activeColResizeCleanup = null

function startColResize(e, tab, col) {
  const th = e.target.closest('th')
  if (!th) return
  isResizingCol = true
  const startX = e.clientX
  const startW = th.getBoundingClientRect().width
  const widthKey = `${tab.id}_${col}`
  let pendingClientX = startX
  let rafId = 0

  function applyWidth() {
    rafId = 0
    if (!isResizingCol) return
    const delta = pendingClientX - startX
    tableColWidths[widthKey] = Math.max(60, Math.round(startW + delta))
  }

  function onMouseMove(moveEvent) {
    if (!isResizingCol) return
    pendingClientX = moveEvent.clientX
    if (!rafId && typeof requestAnimationFrame === 'function') {
      rafId = requestAnimationFrame(applyWidth)
    } else if (typeof requestAnimationFrame !== 'function') {
      applyWidth()
    }
  }

  function cleanup() {
    if (rafId && typeof cancelAnimationFrame === 'function') {
      cancelAnimationFrame(rafId)
      rafId = 0
    }
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
    if (activeColResizeCleanup === cleanup) activeColResizeCleanup = null
  }

  function onMouseUp(upEvent) {
    isResizingCol = false
    if (upEvent && typeof upEvent.clientX === 'number') {
      const delta = upEvent.clientX - startX
      tableColWidths[widthKey] = Math.max(60, Math.round(startW + delta))
    }
    saveDatabaseClientPrefs({ tableColWidths: { ...tableColWidths } })
    cleanup()
  }

  if (activeColResizeCleanup) activeColResizeCleanup()
  activeColResizeCleanup = cleanup
  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
}

function resetColWidth(tab, col) {
  delete tableColWidths[`${tab.id}_${col}`]
  saveDatabaseClientPrefs({ tableColWidths: { ...tableColWidths } })
  showToast(`已重置列「${col}」的宽度`, 'info')
}

// ------------------------------------------
// 4. 数据表格列显示/隐藏筛选 (Column Visibility)
// ------------------------------------------
const activeColVisibilityTabId = ref('')
const colVisibilityFilterText = ref('')

function toggleColVisibilityDropdown(tab) {
  if (activeColVisibilityTabId.value === tab.id) {
    activeColVisibilityTabId.value = ''
  } else {
    activeColVisibilityTabId.value = tab.id
    colVisibilityFilterText.value = ''
    activeInsertDropdownTabId.value = ''
  }
}

function getDisplayedColumns(tab) {
  if (!tab || !tab.columns) return []
  if (!tab.hiddenColumns) tab.hiddenColumns = []
  return tab.columns.filter(c => !tab.hiddenColumns.includes(c))
}

function toggleColumnVisible(tab, col) {
  if (!tab.hiddenColumns) tab.hiddenColumns = []
  if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
    showToast('主键列不可隐藏，以保留行数据标识与操作', 'warning')
    return
  }
  const idx = tab.hiddenColumns.indexOf(col)
  if (idx >= 0) {
    tab.hiddenColumns.splice(idx, 1)
  } else {
    if (getDisplayedColumns(tab).length <= 1) {
      showToast('至少保留显示一个列字段', 'warning')
      return
    }
    tab.hiddenColumns.push(col)
  }
}

function showAllColumns(tab) {
  tab.hiddenColumns = []
  showToast('已显示所有字段', 'success')
}

function hideAllOptionalColumns(tab) {
  if (!tab.columns) return
  const pks = tab.primaryKeys || []
  const keepCols = pks.length ? pks : [tab.columns[0]]
  tab.hiddenColumns = tab.columns.filter(c => !keepCols.includes(c))
  showToast('已仅保留主键/核心字段', 'info')
}

// 执行 SQL（支持划选局部执行与全局执行）
const sqlExecSeqMap = new WeakMap()
async function executeSql(tab) {
  if (!tab || tab.loading) return
  const el = sqlEditorRefs.value[tab.id]
  let sqlToRun = tab.sqlText.trim()
  let isSelectedPart = false

  if (el && el.selectionStart !== el.selectionEnd) {
    const selected = tab.sqlText.substring(el.selectionStart, el.selectionEnd).trim()
    if (selected) {
      sqlToRun = selected
      isSelectedPart = true
    }
  }

  if (!sqlToRun) {
    showToast('请输入要执行的 SQL 语句', 'warning')
    return
  }

  const seq = (sqlExecSeqMap.get(tab) || 0) + 1
  sqlExecSeqMap.set(tab, seq)
  tab.loading = true
  tab.result = null
  try {
    const res = await silentRun({
      action: 'exec-sql',
      connId: tab.connId,
      database: tab.database,
      sql: sqlToRun,
    })
    if (sqlExecSeqMap.get(tab) !== seq) return
    if (!res) {
      const errMsg = runner?.error || '执行未返回有效结果或服务连接断开'
      tab.result = { error: errMsg }
      showToast(errMsg, 'error')
      return
    }
    if (Array.isArray(res.rows)) {
      res.rows = markRaw(res.rows)
    }
    tab.result = res

    const historyItem = {
      id: 'h_' + Date.now() + '_' + Math.random().toString(36).substr(2, 5),
      time: new Date().toLocaleTimeString(),
      timestamp: Date.now(),
      connName: tab.connName || '连接',
      database: tab.database || '',
      sql: sqlToRun,
      isSelection: isSelectedPart,
      success: !res?.error,
      executionMs: res?.executionMs || 0,
      totalRows: res?.totalRows,
      affectedRows: res?.affectedRows,
    }

    // 加入当前 Tab 历史
    if (!tab.history) tab.history = []
    tab.history.unshift(historyItem)
    if (tab.history.length > 30) tab.history.pop()

    // 加入全局持久化历史（SQLite 单行追加，避免大 JSON 重复序列化重写）
    appendSqlHistoryItem(historyItem)

    if (res?.error) {
      showToast(`执行报错: ${res.error}`, 'error')
    } else {
      showToast(`执行${isSelectedPart ? '选中' : ''}完成 (${res?.executionMs ?? 0} ms)`, 'success')
    }
  } catch (err) {
    if (sqlExecSeqMap.get(tab) !== seq) return
    tab.result = { error: err?.message || String(err) }
    showToast(`执行异常: ${err?.message || err}`, 'error')
  } finally {
    if (sqlExecSeqMap.get(tab) === seq) {
      tab.loading = false
    }
  }
}

function insertTemplate(tab, tplType) {
  const tbl = tab?.table || currentTab?.value?.table || ''
  const tblName = tbl ? escapeSqlIdent(tbl) : '`table_name`'
  if (tplType === 'select') {
    tab.sqlText = `SELECT * FROM ${tblName} LIMIT 100;`
  } else if (tplType === 'count') {
    tab.sqlText = `SELECT COUNT(*) AS total FROM ${tblName};`
  } else if (tplType === 'explain') {
    tab.sqlText = `EXPLAIN SELECT * FROM ${tblName} LIMIT 10;`
  }
  updateSelectedSql(tab)
}

function handleSqlKeydown(e, tab) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    executeSql(tab)
  }
}

// 复制 INSERT 下拉菜单状态控制
const activeInsertDropdownTabId = ref('')
const activeQueryResultInsertDropdownTabId = ref('')

function toggleInsertDropdown(tab) {
  if (activeInsertDropdownTabId.value === tab.id) {
    activeInsertDropdownTabId.value = ''
  } else {
    activeInsertDropdownTabId.value = tab.id
    activeQueryResultInsertDropdownTabId.value = ''
  }
}

function toggleQueryResultInsertDropdown(tab) {
  if (activeQueryResultInsertDropdownTabId.value === tab.id) {
    activeQueryResultInsertDropdownTabId.value = ''
  } else {
    activeQueryResultInsertDropdownTabId.value = tab.id
    activeInsertDropdownTabId.value = ''
  }
}

function handleCopyInsert(tab, includePk) {
  activeInsertDropdownTabId.value = ''
  exportDataAs(tab, 'sql', includePk)
}

function handleCopyQueryResultInsert(tab, includePk) {
  activeQueryResultInsertDropdownTabId.value = ''
  exportQueryResult(tab, 'sql', includePk)
}

// 导出 SQL 查询控制台的结果数据 (CSV / SQL INSERT / JSON)
function exportQueryResult(tab, format = 'csv', includePk = true) {
  const result = tab?.result
  if (!result || !result.rows || !result.rows.length) {
    showToast('当前查询结果无数据可导出', 'warning')
    return
  }

  const columns = result.columns || Object.keys(result.rows[0] || {})
  const rows = result.rows
  const dbName = tab.database || 'query'
  const timeStr = Date.now()

  if (format === 'csv') {
    const headers = columns.join(',')
    const lines = rows.map(r => {
      return columns.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return ''
        val = formatSqlDateTimeString(val)
        let strVal = String(val)
        const trimmedVal = strVal.trim()
        if (trimmedVal && trimmedVal !== '-' && /^[=+\-@\t\r]/.test(trimmedVal)) {
          strVal = `'${strVal}`
        }
        return `"${strVal.replace(/"/g, '""')}"`
      }).join(',')
    })
    const csvContent = '\uFEFF' + [headers, ...lines].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `query_result_${dbName}_${timeStr}.csv`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${rows.length} 条查询结果为 CSV 文件`, 'success')
  } else if (format === 'sql') {
    let tableName = 'query_result'
    if (tab.sqlText) {
      const match = tab.sqlText.match(/FROM\s+[`"']?([a-zA-Z0-9_]+)[`"']?/i)
      if (match && match[1]) {
        tableName = match[1]
      }
    }

    // 智能识别候选主键列 (如 id) 进行排除
    let exportCols = columns
    let excludedPkName = ''
    if (!includePk) {
      const pkCandidates = ['id', 'id_', 'row_id', `${tableName.toLowerCase()}_id`]
      const foundPk = columns.find(c => pkCandidates.includes(c.toLowerCase())) || columns[0]
      if (foundPk) {
        exportCols = columns.filter(c => c !== foundPk)
        excludedPkName = foundPk
      }
    }
    if (!exportCols.length) {
      exportCols = columns
    }

    const lines = rows.map(r => {
      const vals = exportCols.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return 'NULL'
        if (typeof val === 'number') return val
        val = formatSqlDateTimeString(val)
        return `'${String(val).replace(/'/g, "''")}'`
      })
      return `INSERT INTO ${escapeSqlIdent(tableName)} (${exportCols.map(c => escapeSqlIdent(c)).join(', ')}) VALUES (${vals.join(', ')});`
    })
    const sqlContent = lines.join('\n')
    copy(sqlContent)

    const pkTag = includePk ? ' (含主键)' : (excludedPkName ? ` (不含主键: ${excludedPkName})` : ' (不含主键)')
    showToast(`已将 ${rows.length} 条查询结果转换为 INSERT 语句${pkTag}并复制到剪贴板！`, 'success')
  } else if (format === 'json') {
    const jsonStr = JSON.stringify(rows, null, 2)
    const blob = new Blob([jsonStr], { type: 'application/json;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `query_result_${dbName}_${timeStr}.json`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${rows.length} 条查询结果为 JSON 文件`, 'success')
  }
}



function closeAllDropdowns() {
  activeInsertDropdownTabId.value = '';
  activeQueryResultInsertDropdownTabId.value = '';
  activeColVisibilityTabId.value = '';
}

  if (getCurrentInstance() && typeof window !== 'undefined') {
    const handleDataRestored = () => {
      loadSqlHistory()
    }
    onMounted(() => {
      window.addEventListener('toolbox:data-restored', handleDataRestored)
    })
    onUnmounted(() => {
      window.removeEventListener('toolbox:data-restored', handleDataRestored)
      if (activeColResizeCleanup) activeColResizeCleanup()
    })
  }

  return {
    closeAllDropdowns,
    sqlEditorRefs,
    updateSelectedSql,
    globalSqlHistory,
    showSqlHistoryDrawer,
    sqlHistoryKeyword,
    filteredSqlHistory,
    loadSqlHistory,
    saveSqlHistory,
    clearSqlHistory,
    removeSqlHistoryItem,
    applySqlHistory,
    formatSqlText,
    prettifySql,
    startColResize,
    resetColWidth,
    toggleColVisibilityDropdown,
    getDisplayedColumns,
    toggleColumnVisible,
    showAllColumns,
    hideAllOptionalColumns,
    executeSql,
    insertTemplate,
    handleSqlKeydown,
    toggleInsertDropdown,
    toggleQueryResultInsertDropdown,
    handleCopyInsert,
    handleCopyQueryResultInsert,
    tableColWidths,
    activeColVisibilityTabId,
    colVisibilityFilterText,
    activeInsertDropdownTabId,
    activeQueryResultInsertDropdownTabId,
    exportQueryResult,
    findStatementAtCursor,
    getExplainDiagnostic,
  }
}
