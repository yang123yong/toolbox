import { writeStorage } from '../../../utils/storage.js'
import { buildHistoryRows, parseHistoryPage } from '../../../utils/sqliteStore.js'
// 业务逻辑组合式函数：负责 SQL 脚本执行与中断调度、执行历史本地管理、词法单句解析切分与 EXPLAIN 性能诊断
import { ref, reactive, computed, markRaw, getCurrentInstance, onMounted, onUnmounted } from 'vue'
import { formatSqlDateTimeString } from './useTableData.js'
import { loadDatabaseClientPrefs, saveDatabaseClientPrefs } from '../utils/databaseClientPrefs.js'

export function useSqlConsole({ runner, silentRun, showToast, copy, getConnectionById, currentTab, exportDataAs }) {
// 智能词法拆分，获取光标所在单条 SQL
function findStatementAtCursor(sqlText, cursorPos) {
  if (!sqlText) return ''
  const len = sqlText.length
  let inSingleQuote = false
  let inDoubleQuote = false
  let inBacktick = false
  let inLineComment = false
  let inBlockComment = false

  const statements = []
  let stmtStart = 0

  for (let i = 0; i < len; i++) {
    const ch = sqlText[i]
    const next = i + 1 < len ? sqlText[i + 1] : ''

    if (inLineComment) {
      if (ch === '\n') inLineComment = false
      continue
    }
    if (inBlockComment) {
      if (ch === '*' && next === '/') {
        inBlockComment = false
        i++
      }
      continue
    }
    if (inSingleQuote) {
      if (ch === "'" && next === "'") { i++; continue }
      if (ch === '\\') { i++; continue }
      if (ch === "'") inSingleQuote = false
      continue
    }
    if (inDoubleQuote) {
      if (ch === '"' && next === '"') { i++; continue }
      if (ch === '\\') { i++; continue }
      if (ch === '"') inDoubleQuote = false
      continue
    }
    if (inBacktick) {
      if (ch === '`' && next === '`') { i++; continue }
      if (ch === '`') inBacktick = false
      continue
    }
    if (ch === '-' && next === '-') {
      inLineComment = true
      i++
      continue
    }
    if (ch === '/' && next === '*') {
      inBlockComment = true
      i++
      continue
    }
    if (ch === "'") { inSingleQuote = true; continue }
    if (ch === '"') { inDoubleQuote = true; continue }
    if (ch === '`') { inBacktick = true; continue }

    if (ch === ';') {
      statements.push({
        start: stmtStart,
        end: i + 1,
        sql: sqlText.substring(stmtStart, i + 1).trim(),
      })
      stmtStart = i + 1
    }
  }

  if (stmtStart < len) {
    const remaining = sqlText.substring(stmtStart).trim()
    if (remaining) {
      statements.push({
        start: stmtStart,
        end: len,
        sql: remaining,
      })
    }
  }

  if (!statements.length) return sqlText.trim()

  for (const s of statements) {
    if (cursorPos >= s.start && cursorPos <= s.end) {
      return s.sql
    }
  }

  return statements[statements.length - 1].sql
}

// EXPLAIN 诊断分析计算
function getExplainDiagnostic(result) {
  if (!result || !result.columns || !result.rows || !result.rows.length) return null
  const cols = result.columns.map(c => c.toLowerCase())
  const hasType = cols.includes('type')
  const hasKey = cols.includes('key')
  if (!hasType || !hasKey) return null

  let hasAll = false
  let hasFilesort = false
  let hasTempTable = false
  let noIndexRows = []

  result.rows.forEach(r => {
    const t = String(r.type || r.TYPE || '').toUpperCase()
    const extra = String(r.Extra || r.extra || '')

    if (t === 'ALL') {
      hasAll = true
      noIndexRows.push(r.table || r.TABLE || '未知表')
    }
    if (extra.includes('Using filesort')) hasFilesort = true
    if (extra.includes('Using temporary')) hasTempTable = true
  })

  let level = 'good'
  let title = '性能优异'
  let summary = '查询合理利用了索引，未检测到严重全表扫描或外部临时表瓶颈。'

  if (hasAll || hasFilesort || hasTempTable) {
    if (hasAll && (hasFilesort || hasTempTable)) {
      level = 'danger'
      title = '存在严重性能隐患'
      summary = `存在全表扫描 (${noIndexRows.join(', ')}) 且伴随外部排序/临时表，强烈建议为关联列或筛选列建立索引。`
    } else {
      level = 'warning'
      title = '存在优化空间'
      summary = hasAll ? `表 [${noIndexRows.join(', ')}] 进行了全表扫描 (ALL)，建议检查 WHERE/JOIN 条件是否有可用索引。` : '检测到 Using filesort / Using temporary，建议优化 ORDER BY 或 GROUP BY 字段索引。'
    }
  }

  return { level, title, summary, hasAll, hasFilesort, hasTempTable, noIndexRows }
}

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
const STORAGE_KEY_SQL_HISTORY = 'toolbox_db_sql_history'
const SQL_HISTORY_MODULE = 'sql_history'
const SQL_HISTORY_LIMIT = 500
const globalSqlHistory = ref([])
const showSqlHistoryDrawer = ref(false)
const sqlHistoryKeyword = ref('')

function appHistoryApi() {
  return globalThis.window?.go?.main?.App || null
}

function loadSqlHistoryFromLocal() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_SQL_HISTORY)
    if (raw) return JSON.parse(raw)
  } catch (e) {}
  return []
}

async function loadSqlHistory() {
  const api = appHistoryApi()
  if (api?.GetToolHistory) {
    try {
      const page = await api.GetToolHistory(SQL_HISTORY_MODULE, '', SQL_HISTORY_LIMIT, 0)
      globalSqlHistory.value = parseHistoryPage(page, { attachDbId: true })
      return
    } catch (e) {
      console.warn('读取 SQLite SQL 历史失败，使用本地缓存:', e)
    }
  }
  const localList = loadSqlHistoryFromLocal()
  globalSqlHistory.value = Array.isArray(localList) ? localList : []
}

function saveSqlHistoryLocalCache() {
  try {
    writeStorage('database-client', STORAGE_KEY_SQL_HISTORY, JSON.stringify(globalSqlHistory.value.slice(0, 100)))
  } catch (e) {}
}

function saveSqlHistory() {
  saveSqlHistoryLocalCache()
  const api = appHistoryApi()
  if (api?.ReplaceToolHistory) {
    const rows = buildHistoryRows(SQL_HISTORY_MODULE, globalSqlHistory.value, {
      limit: SQL_HISTORY_LIMIT,
      timestampField: 'timestamp',
      stripDbId: true,
    })
    Promise.resolve(api.ReplaceToolHistory(SQL_HISTORY_MODULE, rows)).catch((e) =>
      console.warn('同步 SQL 历史到 SQLite 失败:', e),
    )
  }
}

function clearSqlHistory() {
  globalSqlHistory.value = []
  saveSqlHistoryLocalCache()
  const api = appHistoryApi()
  if (api?.ClearToolHistory) {
    Promise.resolve(api.ClearToolHistory(SQL_HISTORY_MODULE)).catch(() => {})
  }
  showToast('已清空所有 SQL 执行历史', 'info')
}

function removeSqlHistoryItem(idx) {
  const [removed] = globalSqlHistory.value.splice(idx, 1)
  saveSqlHistoryLocalCache()
  const api = appHistoryApi()
  if (removed?._dbId && api?.DeleteToolHistoryItem) {
    Promise.resolve(api.DeleteToolHistoryItem(SQL_HISTORY_MODULE, removed._dbId)).catch(() => {})
  } else {
    saveSqlHistory()
  }
}

function applySqlHistory(sql, mode = 'replace') {
  if (!currentTab.value || currentTab.value.type !== 'sql-console') return
  if (mode === 'append' && currentTab.value.sqlText.trim()) {
    currentTab.value.sqlText = currentTab.value.sqlText.trim() + '\n\n' + sql
    showToast('已将历史 SQL 追加到编辑器末尾', 'success')
  } else {
    currentTab.value.sqlText = sql
    showToast('已将历史 SQL 填入编辑器', 'success')
  }
  updateSelectedSql(currentTab.value)
}

const filteredSqlHistory = computed(() => {
  const kw = sqlHistoryKeyword.value.trim().toLowerCase()
  if (!kw) return globalSqlHistory.value
  return globalSqlHistory.value.filter(item => {
    return (item.sql && item.sql.toLowerCase().includes(kw)) ||
      (item.connName && item.connName.toLowerCase().includes(kw)) ||
      (item.database && item.database.toLowerCase().includes(kw))
  })
})

// ------------------------------------------
// 5. SQL 一键格式化与美化 (SQL Formatter)
// ------------------------------------------
function formatSqlText(sql) {
  if (!sql) return ''
  const literals = []
  const placeholder = (idx) => `__LITERAL_${idx}__`

  // 提取并保护单引号/双引号/反引号字面量
  let processed = sql.replace(/('([^'\\]|\\.)*'|"([^"\\]|\\.)*"|`([^`\\]|\\.)*`)/g, (m) => {
    literals.push(m)
    return placeholder(literals.length - 1)
  })

  // 核心关键字大写替换列表
  const keywords = [
    'SELECT', 'DISTINCT', 'FROM', 'WHERE', 'AND', 'OR', 'NOT', 'IN', 'IS NULL', 'IS NOT NULL',
    'LIKE', 'BETWEEN', 'JOIN', 'LEFT JOIN', 'RIGHT JOIN', 'INNER JOIN', 'CROSS JOIN', 'FULL JOIN',
    'ON', 'GROUP BY', 'HAVING', 'ORDER BY', 'ASC', 'DESC', 'LIMIT', 'OFFSET', 'UNION ALL', 'UNION',
    'INSERT INTO', 'VALUES', 'UPDATE', 'SET', 'DELETE FROM', 'CREATE TABLE', 'ALTER TABLE', 'DROP TABLE',
    'TRUNCATE TABLE', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END', 'AS', 'COUNT', 'SUM', 'AVG', 'MIN', 'MAX',
    'EXPLAIN', 'SHOW TABLES', 'DESCRIBE', 'INDEX', 'KEY', 'PRIMARY KEY'
  ]

  keywords.sort((a, b) => b.length - a.length)
  for (const kw of keywords) {
    const reg = new RegExp(`\\b${kw.replace(/ /g, '\\s+')}\\b`, 'gi')
    processed = processed.replace(reg, kw)
  }

  // 格式化主要子句分行
  const majorClauses = ['SELECT', 'FROM', 'WHERE', 'GROUP BY', 'HAVING', 'ORDER BY', 'LIMIT', 'INSERT INTO', 'VALUES', 'UPDATE', 'SET', 'DELETE FROM']
  for (const clause of majorClauses) {
    const reg = new RegExp(`(?<!^)\\s+(${clause})\\b`, 'g')
    processed = processed.replace(reg, '\n$1')
  }

  // AND, OR 换行对齐缩进
  processed = processed.replace(/\s+(AND|OR)\s+/g, '\n  $1 ')

  // 还原字面量
  literals.forEach((lit, idx) => {
    processed = processed.replace(placeholder(idx), lit)
  })

  return processed.trim()
}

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

  function onMouseUp(upEvent) {
    isResizingCol = false
    if (rafId && typeof cancelAnimationFrame === 'function') {
      cancelAnimationFrame(rafId)
      rafId = 0
    }
    if (upEvent && typeof upEvent.clientX === 'number') {
      const delta = upEvent.clientX - startX
      tableColWidths[widthKey] = Math.max(60, Math.round(startW + delta))
    }
    saveDatabaseClientPrefs({ tableColWidths: { ...tableColWidths } })
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
  }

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

  tab.loading = true
  tab.result = null
  try {
    const res = await silentRun({
      action: 'exec-sql',
      connId: tab.connId,
      database: tab.database,
      sql: sqlToRun,
    })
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
    globalSqlHistory.value.unshift(historyItem)
    if (globalSqlHistory.value.length > SQL_HISTORY_LIMIT) {
      globalSqlHistory.value.length = SQL_HISTORY_LIMIT
    }
    saveSqlHistoryLocalCache()
    const api = appHistoryApi()
    if (api?.AppendToolHistory) {
      Promise.resolve(
        api.AppendToolHistory(SQL_HISTORY_MODULE, historyItem.id, JSON.stringify(historyItem), SQL_HISTORY_LIMIT),
      )
        .then((dbId) => {
          if (dbId) historyItem._dbId = dbId
        })
        .catch(() => {})
    }

    if (res?.error) {
      showToast(`执行报错: ${res.error}`, 'error')
    } else {
      showToast(`执行${isSelectedPart ? '选中' : ''}完成 (${res?.executionMs ?? 0} ms)`, 'success')
    }
  } catch (err) {
    tab.result = { error: err?.message || String(err) }
    showToast(`执行异常: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

function insertTemplate(tab, tplType) {
  const tbl = tab?.table || currentTab?.value?.table || ''
  const tblName = tbl ? `\`${tbl}\`` : '`table_name`'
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
      return `INSERT INTO \`${tableName}\` (\`${exportCols.join('`, `')}\`) VALUES (${vals.join(', ')});`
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
