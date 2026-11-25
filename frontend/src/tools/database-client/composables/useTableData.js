// 业务逻辑组合式函数：负责数据表格分页查询、高级 WHERE 过滤拼装、单元格就地编辑、草稿变更批量提交与 CSV/JSON 导出
import { ref, reactive, nextTick, markRaw } from 'vue'
import { writeStorage } from '../../../utils/storage.js'

export const FILTER_OPERATORS = [
  { value: '=', label: '等于' },
  { value: '!=', label: '不等于' },
  { value: '>', label: '大于' },
  { value: '>=', label: '大于等于' },
  { value: '<', label: '小于' },
  { value: '<=', label: '小于等于' },
  { value: 'BETWEEN', label: '介于 (BETWEEN)' },
  { value: 'LIKE', label: '包含' },
  { value: 'START_WITH', label: '开头是' },
  { value: 'END_WITH', label: '结尾是' },
  { value: 'IS NULL', label: '为空' },
  { value: 'IS NOT NULL', label: '不为空' },
  { value: 'IN', label: '在列表 (IN)' },
]

// 将各种格式的日期时间字符串规范化为标准 SQL 格式 'YYYY-MM-DD HH:mm:ss' 或 'YYYY-MM-DD'
export function formatSqlDateTimeString(val) {
  if (val === null || val === undefined || val === '') return val
  const str = String(val).trim()

  // 匹配 RFC3339 / ISO 格式: 2025-09-02T14:16:29Z, 2025-09-02T14:16:29+08:00, 2025-09-02T14:16:29.000Z
  const match = str.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2}:\d{2})(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})?$/i)
  if (match) {
    return `${match[1]} ${match[2]}`
  }

  // 匹配无秒数 ISO 格式: 2025-09-02T14:16
  const matchNoSec = str.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})$/i)
  if (matchNoSec) {
    return `${matchNoSec[1]} ${matchNoSec[2]}:00`
  }

  return str
}

export function useTableData({ silentRun, executeToolAction, showToast, copy }) {
  const runAction = executeToolAction || silentRun
async function fetchTableData(tab) {
  tab.loading = true
  tab.selectedRows = []
  tab.lastSelectedRowIdx = null
  tab.activeCell = null
  tab.cellRange = null
  tab.rangeFocus = null
  tab.undoStack = []
  tab.newDraftRows = []
  tab.dirtyCells = {}
  try {
    const res = await silentRun({
      action: 'get-table-data',
      connId: tab.connId,
      database: tab.database,
      table: tab.table,
      page: tab.page,
      pageSize: tab.pageSize,
      sortCol: tab.sortCol,
      sortDir: tab.sortDir,
      filter: tab.filter,
    })
    if (res) {
      tab.columns = res.columns || res.result?.columns || []
      tab.columnTypes = res.columnTypes || res.result?.columnTypes || []
      tab.columnComments = res.columnComments || res.result?.columnComments || {}
      const typesMap = {}
      if (Array.isArray(tab.columns) && Array.isArray(tab.columnTypes)) {
        tab.columns.forEach((c, idx) => {
          typesMap[c] = (tab.columnTypes[idx] || '').toUpperCase()
        })
      }
      tab.columnTypesMap = typesMap
      tab.primaryKeys = res.primaryKeys || res.result?.primaryKeys || []
      const rawRows = res.rows || res.result?.rows || []
      // 使用 markRaw 跳过对只读结果行数组的深度 Proxy 代理包装，并在加载时预格式化时间字段，渲染期 O(1) 读取
      const timeColSet = new Set(tab.columns.filter(col => isTimeField(col, tab)))
      const formattedRows = rawRows.map((row) => {
        const out = {}
        for (let i = 0; i < tab.columns.length; i++) {
          const col = tab.columns[i]
          let val = row?.[col]
          if (val !== null && val !== undefined && val !== '') {
            if (timeColSet.has(col) || (typeof val === 'string' && val.includes('T'))) {
              val = formatSqlDateTimeString(val)
            }
          }
          out[col] = val
        }
        return out
      })
      tab.rows = markRaw(rawRows)
      tab.formattedRows = markRaw(formattedRows)
      tab.totalRows = res.totalRows ?? res.result?.totalRows ?? 0
      tab.totalRowsEstimated = Boolean(res.totalRowsEstimated ?? res.result?.totalRowsEstimated)
      tab.executionMs = res.executionMs ?? res.result?.executionMs ?? 0
      if (tab.columns.length && (!tab.filterRules || !tab.filterRules.length)) {
        tab.filterRules = [createDefaultRule(tab, tab.columns[0])]
      }
      if (res.error) {
        showToast(`加载数据失败: ${res.error}`, 'error')
      }
    }
  } catch (err) {
    showToast(`加载数据失败: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

// ==========================================
// 4.1 可视化 WHERE 筛选器逻辑 (对标 Navicat / DBeaver)
// ==========================================

function isTimeField(colName, tab) {
  if (!colName) return false
  const rawType = tab?.columnTypesMap?.[colName] || ''
  if (rawType && /DATETIME|TIMESTAMP|DATE|TIME|YEAR/.test(rawType)) {
    return true
  }
  const name = colName.toLowerCase()
  return (
    /(time|date|timestamp|datetime|created_at|updated_at|addtime|updatetime|modtime|expire|birth)/.test(name) ||
    name.endsWith('_at') ||
    name.endsWith('_time') ||
    name.endsWith('_date')
  )
}

function createDefaultRule(tab, col) {
  const column = col || tab?.columns?.[0] || 'id'
  const isTime = isTimeField(column, tab)
  return {
    id: Date.now() + Math.random(),
    column,
    operator: '=',
    value: '',
    valueTo: '',
    useDateComponent: isTime,
    dateMode: 'datetime', // 'datetime' (带时分秒) | 'date' (仅年月日)
    enabled: true,
  }
}

function onRuleColumnChange(rule, tab) {
  const isTime = isTimeField(rule.column, tab)
  rule.useDateComponent = isTime
  if (isTime && !rule.dateMode) {
    rule.dateMode = 'datetime'
  }
}

function toggleRuleDateComponent(rule) {
  rule.useDateComponent = !rule.useDateComponent
  if (rule.useDateComponent && !rule.dateMode) {
    rule.dateMode = 'datetime'
  }
}

function toggleRuleDatePrecision(rule) {
  rule.dateMode = rule.dateMode === 'date' ? 'datetime' : 'date'
  if (rule.value && rule.dateMode === 'date' && rule.value.includes('T')) {
    rule.value = rule.value.split('T')[0]
  }
  if (rule.valueTo && rule.dateMode === 'date' && rule.valueTo.includes('T')) {
    rule.valueTo = rule.valueTo.split('T')[0]
  }
}

function formatSqlDateTime(val, dateMode) {
  if (!val) return ''
  let str = String(val).trim()
  if (str.includes('T')) {
    str = str.replace('T', ' ')
    // 如果没有秒数，补上 :00
    if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/.test(str)) {
      str += ':00'
    }
  }
  return str
}

function toggleFilterPopover(tab) {
  tab.showFilterPopover = !tab.showFilterPopover
  if (tab.showFilterPopover) {
    if (!tab.filterRules || !tab.filterRules.length) {
      tab.filterRules = [createDefaultRule(tab)]
    }
  }
}

function addFilterRule(tab) {
  if (!tab.filterRules) tab.filterRules = []
  tab.filterRules.push(createDefaultRule(tab))
}

function removeFilterRule(tab, index) {
  tab.filterRules.splice(index, 1)
  if (!tab.filterRules.length) {
    addFilterRule(tab)
  }
}

function toggleRuleEnabled(rule) {
  rule.enabled = !rule.enabled
}

function resetFilterRules(tab) {
  tab.filterRules = [createDefaultRule(tab)]
}

function clearFilter(tab) {
  resetFilterRules(tab)
  tab.filter = ''
  tab.showFilterPopover = false
  tab.page = 1
  fetchTableData(tab)
  showToast('已清除筛选条件', 'info')
}

function buildWhereSql(tab) {
  if (!tab.filterRules || !tab.filterRules.length) return ''
  const activeRules = tab.filterRules.filter(r => r.enabled && r.column)
  if (!activeRules.length) return ''

  const parts = []
  for (const r of activeRules) {
    const colName = r.column
    const colRef = `\`${colName.replace(/`/g, '``')}\``
    const op = r.operator
    let val = (r.value ?? '').toString().trim()
    let valTo = (r.valueTo ?? '').toString().trim()

    if (r.useDateComponent) {
      val = formatSqlDateTime(val, r.dateMode)
      valTo = formatSqlDateTime(valTo, r.dateMode)
    }

    if (op === 'IS NULL') {
      parts.push(`${colRef} IS NULL`)
    } else if (op === 'IS NOT NULL') {
      parts.push(`${colRef} IS NOT NULL`)
    } else if (op === 'BETWEEN') {
      if (val !== '' && valTo !== '') {
        const esc1 = val.replace(/'/g, "\\'")
        const esc2 = valTo.replace(/'/g, "\\'")
        parts.push(`${colRef} BETWEEN '${esc1}' AND '${esc2}'`)
      } else if (val !== '') {
        parts.push(`${colRef} >= '${val.replace(/'/g, "\\'")}'`)
      } else if (valTo !== '') {
        parts.push(`${colRef} <= '${valTo.replace(/'/g, "\\'")}'`)
      }
    } else if (op === 'LIKE') {
      if (val !== '') {
        const escaped = val.replace(/'/g, "\\'")
        parts.push(`${colRef} LIKE '%${escaped}%'`)
      }
    } else if (op === 'START_WITH') {
      if (val !== '') {
        const escaped = val.replace(/'/g, "\\'")
        parts.push(`${colRef} LIKE '${escaped}%'`)
      }
    } else if (op === 'END_WITH') {
      if (val !== '') {
        const escaped = val.replace(/'/g, "\\'")
        parts.push(`${colRef} LIKE '%${escaped}'`)
      }
    } else if (op === 'IN') {
      if (val !== '') {
        const items = val.split(',').map(s => s.trim()).filter(Boolean)
        const inVals = items.map(item => {
          if (!r.useDateComponent && /^-?\d+(\.\d+)?$/.test(item)) return item
          return `'${item.replace(/'/g, "\\'")}'`
        }).join(', ')
        if (inVals) {
          parts.push(`${colRef} IN (${inVals})`)
        }
      }
    } else {
      // =, !=, >, >=, <, <=
      if (val !== '') {
        const colType = (tab.columnTypesMap?.[colName] || '').toUpperCase()
        const isBit = colType === 'BIT' || colType.startsWith('BIT')
        if (isBit) {
          const lowerVal = val.toLowerCase()
          if (lowerVal === '1' || lowerVal === 'true' || lowerVal === "b'1'") {
            parts.push(`${colRef} ${op} 1`)
          } else if (lowerVal === '0' || lowerVal === 'false' || lowerVal === "b'0'") {
            parts.push(`${colRef} ${op} 0`)
          } else {
            parts.push(`${colRef} ${op} ${val}`)
          }
        } else if (!r.useDateComponent && /^-?\d+(\.\d+)?$/.test(val)) {
          parts.push(`${colRef} ${op} ${val}`)
        } else {
          const escaped = val.replace(/'/g, "\\'")
          parts.push(`${colRef} ${op} '${escaped}'`)
        }
      }
    }
  }

  return parts.join(' AND ')
}

function applyFilterRules(tab) {
  const whereClause = buildWhereSql(tab)
  tab.filter = whereClause
  tab.showFilterPopover = false
  tab.page = 1
  fetchTableData(tab)
  if (whereClause) {
    showToast(`筛选已生效: ${whereClause}`, 'success')
  } else {
    showToast('已应用筛选 (展示全部)', 'info')
  }
}

function getActiveFilterCount(tab) {
  if (!tab || !tab.filterRules) return 0
  return tab.filterRules.filter(r => r.enabled && (r.value?.toString().trim() || ['IS NULL', 'IS NOT NULL'].includes(r.operator))).length
}

function handleSort(tab, colName) {
  if (tab.sortCol === colName) {
    if (tab.sortDir === 'ASC') {
      tab.sortDir = 'DESC'
    } else {
      tab.sortCol = ''
      tab.sortDir = 'ASC'
    }
  } else {
    tab.sortCol = colName
    tab.sortDir = 'ASC'
  }
  tab.page = 1
  fetchTableData(tab)
}

function handlePageChange(tab, newPage) {
  const maxPage = Math.ceil(tab.totalRows / tab.pageSize) || 1
  if (newPage < 1 || newPage > maxPage) return
  tab.page = newPage
  fetchTableData(tab)
}

function handlePageSizeChange(tab, newSize) {
  const parsed = Number(newSize)
  tab.pageSize = parsed
  tab.page = 1
  try {
    if (globalThis.localStorage && Number.isFinite(parsed) && parsed >= 10 && parsed <= 2000) {
      writeStorage('database-client', 'toolbox_db_table_page_size', String(parsed))
    }
  } catch {}
  fetchTableData(tab)
}

// ==========================================
// 4.2 表格行内就地编辑、草稿新增行与批量变更提交
// ==========================================

// 行内当前正在编辑的单元格
const inlineEditing = reactive({
  tabId: '',
  rowIdx: -1,
  col: '',
  val: '',
})

// 开启已有行单元格的就地编辑
function startCellEdit(tab, rowIdx, col) {
  let currentVal = tab.dirtyCells?.[rowIdx]?.[col] !== undefined
    ? tab.dirtyCells[rowIdx][col]
    : (tab.rows[rowIdx]?.[col] === null || tab.rows[rowIdx]?.[col] === undefined ? '' : String(tab.rows[rowIdx][col]))

  if (isTimeField(col, tab) || (typeof currentVal === 'string' && currentVal.includes('T'))) {
    currentVal = formatSqlDateTimeString(currentVal)
  }

  inlineEditing.tabId = tab.id
  inlineEditing.rowIdx = rowIdx
  inlineEditing.col = col
  inlineEditing.val = currentVal

  nextTick(() => {
    const input = document.getElementById(`inline-input-${rowIdx}-${col}`)
    if (input) {
      input.focus()
      input.select()
    }
  })
}

const MAX_UNDO_STEPS = 50

function clonePlainObjectMap(obj) {
  if (!obj) return {}
  const out = {}
  for (const k of Object.keys(obj)) {
    out[k] = obj[k] && typeof obj[k] === 'object' ? { ...obj[k] } : obj[k]
  }
  return out
}

function cloneDraftRows(rows) {
  if (!Array.isArray(rows) || !rows.length) return []
  return rows.map(r => ({ ...r }))
}

function pushUndoSnapshot(tab) {
  if (!tab) return
  if (!Array.isArray(tab.undoStack)) tab.undoStack = []
  tab.undoStack.push({
    dirtyCells: clonePlainObjectMap(tab.dirtyCells),
    newDraftRows: cloneDraftRows(tab.newDraftRows),
  })
  if (tab.undoStack.length > MAX_UNDO_STEPS) {
    tab.undoStack.shift()
  }
}

function undoLastChange(tab) {
  if (!tab || !Array.isArray(tab.undoStack) || tab.undoStack.length === 0) {
    return false
  }
  const snap = tab.undoStack.pop()
  inlineEditing.tabId = ''
  inlineEditing.rowIdx = -1
  inlineEditing.col = ''
  inlineEditing.val = ''
  tab.dirtyCells = snap.dirtyCells || {}
  tab.newDraftRows = snap.newDraftRows || []
  showToast(`已撤销上一步变更 (剩余可撤销 ${tab.undoStack.length} 步)`, 'info')
  return true
}

function applyPersistedCellValue(tab, rowIdx, col, nextVal) {
  const originalVal = tab.rows[rowIdx]?.[col]
  if (nextVal === null) {
    if (originalVal === null || originalVal === undefined) {
      if (tab.dirtyCells?.[rowIdx]) {
        delete tab.dirtyCells[rowIdx][col]
        if (Object.keys(tab.dirtyCells[rowIdx]).length === 0) delete tab.dirtyCells[rowIdx]
      }
      return false
    }
    if (!tab.dirtyCells) tab.dirtyCells = {}
    if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
    tab.dirtyCells[rowIdx][col] = null
    return true
  }
  const origStr = originalVal === null || originalVal === undefined ? '' : String(originalVal)
  const formattedOrig = formatSqlDateTimeString(origStr)
  const changed = originalVal === null || originalVal === undefined || (nextVal !== origStr && nextVal !== formattedOrig)
  if (changed) {
    if (!tab.dirtyCells) tab.dirtyCells = {}
    if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
    tab.dirtyCells[rowIdx][col] = nextVal
    return true
  }
  if (tab.dirtyCells?.[rowIdx]) {
    delete tab.dirtyCells[rowIdx][col]
    if (Object.keys(tab.dirtyCells[rowIdx]).length === 0) {
      delete tab.dirtyCells[rowIdx]
    }
  }
  return false
}

// 结束就地编辑并记录为未提交修改
function finishCellEdit(tab, save) {
  if (inlineEditing.tabId !== tab.id || inlineEditing.rowIdx < 0 || !inlineEditing.col) return
  if (save) {
    const { rowIdx, col, val } = inlineEditing
    const curDisplay = getCellDisplayVal(tab, rowIdx, col)
    const curStr = curDisplay === null || curDisplay === undefined ? '' : String(curDisplay)
    const wasNull = curDisplay === null || curDisplay === undefined
    if (val !== curStr || wasNull) {
      pushUndoSnapshot(tab)
      applyPersistedCellValue(tab, rowIdx, col, val)
    }
  }
  inlineEditing.tabId = ''
  inlineEditing.rowIdx = -1
  inlineEditing.col = ''
  inlineEditing.val = ''
}

// 获取单元格当前展示值 (若已修改展示修改后的新值，未修改时优先 O(1) 读取预格式化缓存)
function getCellDisplayVal(tab, rowIdx, col) {
  if (tab.dirtyCells?.[rowIdx] && col in tab.dirtyCells[rowIdx]) {
    const val = tab.dirtyCells[rowIdx][col]
    if (val !== null && val !== undefined && val !== '') {
      if (isTimeField(col, tab) || (typeof val === 'string' && val.includes('T'))) {
        return formatSqlDateTimeString(val)
      }
    }
    return val
  }
  if (tab.formattedRows?.[rowIdx] && col in tab.formattedRows[rowIdx]) {
    return tab.formattedRows[rowIdx][col]
  }
  const val = tab.rows?.[rowIdx]?.[col]
  if (val !== null && val !== undefined && val !== '') {
    if (isTimeField(col, tab) || (typeof val === 'string' && val.includes('T'))) {
      return formatSqlDateTimeString(val)
    }
  }
  return val
}

// 检查单元格是否已被行内修改
function isCellDirty(tab, rowIdx, col) {
  return !!(tab?.dirtyCells?.[rowIdx] && col in tab.dirtyCells[rowIdx])
}

// 1. 在列表下方新增一行草稿
function addNewDraftRow(tab) {
  if (!tab.newDraftRows) tab.newDraftRows = []
  pushUndoSnapshot(tab)
  const newRow = { _draftId: 'draft_' + Date.now() + Math.random().toString(36).slice(2, 6) }
  ;(tab.columns || []).forEach(c => {
    newRow[c] = ''
  })
  tab.newDraftRows.push(newRow)
  nextTick(() => {
    const grid = document.querySelector('.data-grid-wrap')
    if (grid) grid.scrollTop = grid.scrollHeight
    // 自动聚焦新添加行的第一个非主键列
    const targetCol = tab.columns.find(c => !tab.primaryKeys.includes(c)) || tab.columns[0]
    if (targetCol) {
      const idx = tab.newDraftRows.length - 1
      const input = document.getElementById(`draft-input-${idx}-${targetCol}`)
      if (input) input.focus()
    }
  })
}

// 移除指定的草稿行
function removeDraftRow(tab, draftIdx) {
  if (!tab.newDraftRows) return
  pushUndoSnapshot(tab)
  tab.newDraftRows.splice(draftIdx, 1)
}

// 获取未提交变更总数 (修改行数 + 草稿新增行数)
function getPendingChangeCount(tab) {
  if (!tab) return 0
  const dirtyCount = Object.keys(tab.dirtyCells || {}).length
  const draftCount = (tab.newDraftRows || []).length
  return dirtyCount + draftCount
}

function normalizeBitForSubmit(tab, col, val) {
  const colType = (tab.columnTypesMap?.[col] || '').toUpperCase()
  if (colType === 'BIT' || colType.startsWith('BIT')) {
    if (val === '1' || val === 1 || val === true || val === 'true' || val === "b'1'") return 1
    if (val === '0' || val === 0 || val === false || val === 'false' || val === "b'0'") return 0
  }
  return val
}

// 批量提交所有未提交变更 (单事务原子 batch-commit：UPDATE + INSERT 一次落库，失败整体回滚)
async function submitAllChanges(tab) {
  const pendingCount = getPendingChangeCount(tab)
  if (pendingCount === 0) {
    showToast('当前没有待提交的修改', 'info')
    return
  }

  const dirtyRowIndices = Object.keys(tab.dirtyCells || {})
  if (dirtyRowIndices.length > 0 && !tab.primaryKeys.length) {
    showToast('该表未定义主键，无法执行精准修改，请通过 SQL 控制台执行 UPDATE', 'warning')
    return
  }

  const updates = []
  for (const rIdxStr of dirtyRowIndices) {
    const rowIdx = Number(rIdxStr)
    const origRow = tab.rows[rowIdx]
    if (!origRow) continue
    const pkValues = {}
    tab.primaryKeys.forEach(pk => {
      pkValues[pk] = origRow[pk]
    })
    const modifiedFields = { ...tab.dirtyCells[rowIdx] }
    for (const col of Object.keys(modifiedFields)) {
      modifiedFields[col] = normalizeBitForSubmit(tab, col, modifiedFields[col])
    }
    updates.push({ pkValues, rowData: modifiedFields })
  }

  const inserts = []
  if (tab.newDraftRows && tab.newDraftRows.length) {
    for (let i = 0; i < tab.newDraftRows.length; i++) {
      const draft = tab.newDraftRows[i]
      const rowData = {}
      tab.columns.forEach(col => {
        let val = draft[col]
        if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
          if (val === '' || val === null || val === undefined || val === '(自动递增)') {
            return
          }
        }
        if (val !== '' && val !== null && val !== undefined) {
          if (typeof val === 'string' && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/i.test(val)) {
            val = val.replace('T', ' ').replace(/(\.\d+)?Z?$/i, '')
          }
          val = normalizeBitForSubmit(tab, col, val)
          rowData[col] = val
        }
      })
      if (Object.keys(rowData).length > 0) {
        inserts.push(rowData)
      }
    }
  }

  if (!updates.length && !inserts.length) {
    showToast('没有有效的待提交变更', 'info')
    return
  }

  tab.loading = true
  try {
    const res = await runAction({
      action: 'batch-commit',
      connId: tab.connId,
      database: tab.database,
      table: tab.table,
      updates,
      inserts,
    })
    if (res && res.ok) {
      const uCnt = res.updatedCount ?? updates.length
      const iCnt = res.insertedCount ?? inserts.length
      showToast(`已单事务保存全部变更 (更新: ${uCnt} 条, 新增: ${iCnt} 条)`, 'success')
      tab.dirtyCells = {}
      tab.newDraftRows = []
      tab.undoStack = []
      await fetchTableData(tab)
    } else {
      showToast(`提交失败（已整批回滚，未修改任何数据）: ${res?.error || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`提交失败（已整批回滚）: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

const discardChangesModal = reactive({
  visible: false,
  tab: null,
  count: 0,
})

// 放弃所有未保存修改
function discardAllChanges(tab) {
  const count = getPendingChangeCount(tab)
  if (count === 0) return
  discardChangesModal.tab = tab
  discardChangesModal.count = count
  discardChangesModal.visible = true
}

function confirmDiscardChanges() {
  const tab = discardChangesModal.tab
  if (tab) {
    tab.dirtyCells = {}
    tab.newDraftRows = []
    tab.undoStack = []
    inlineEditing.rowIdx = -1
    inlineEditing.col = ''
    showToast('已放弃所有未保存修改', 'info')
  }
  discardChangesModal.visible = false
  discardChangesModal.tab = null
}

// 行点击与 Shift 连续选择
function handleRowClick(event, tab, rowIdx) {
  if (event.target.tagName === 'INPUT' && event.target.type !== 'checkbox') return
  if (tab.suppressNextRowClick) {
    tab.suppressNextRowClick = false
    return
  }

  if (event.shiftKey && tab.lastSelectedRowIdx !== null && tab.lastSelectedRowIdx !== undefined) {
    const start = Math.min(tab.lastSelectedRowIdx, rowIdx)
    const end = Math.max(tab.lastSelectedRowIdx, rowIdx)
    const sel = new Set(tab.selectedRows || [])
    for (let i = start; i <= end; i++) {
      sel.add(i)
    }
    tab.selectedRows = Array.from(sel)
  } else if (event.ctrlKey || event.metaKey) {
    const idx = tab.selectedRows.indexOf(rowIdx)
    if (idx > -1) {
      tab.selectedRows.splice(idx, 1)
    } else {
      tab.selectedRows.push(rowIdx)
    }
    tab.lastSelectedRowIdx = rowIdx
  } else {
    tab.selectedRows = [rowIdx]
    tab.lastSelectedRowIdx = rowIdx
  }
}

// 复选框点击与 Shift 连续勾选
function handleRowCheckboxClick(event, tab, rowIdx) {
  tab.activeCell = null
  tab.cellRange = null
  tab.rangeFocus = null
  if (event.shiftKey && tab.lastSelectedRowIdx !== null && tab.lastSelectedRowIdx !== undefined) {
    const start = Math.min(tab.lastSelectedRowIdx, rowIdx)
    const end = Math.max(tab.lastSelectedRowIdx, rowIdx)
    const sel = new Set(tab.selectedRows || [])
    for (let i = start; i <= end; i++) {
      sel.add(i)
    }
    tab.selectedRows = Array.from(sel)
  } else {
    const idx = tab.selectedRows.indexOf(rowIdx)
    if (idx > -1) {
      tab.selectedRows.splice(idx, 1)
    } else {
      tab.selectedRows.push(rowIdx)
    }
    tab.lastSelectedRowIdx = rowIdx
  }
}

// ==========================================
// 4.3 单元格二维矩形区域框选 (Shift + 鼠标/键盘导航) 与区域复制/粘贴/批处理
// ==========================================
let lastCopiedRange = null

function setActiveCell(tab, rowIdx, col, colIdx = -1) {
  if (!tab) return
  tab.activeCell = { rowIdx, col }
  if (colIdx >= 0) {
    tab.rangeFocus = { rowIdx, colIdx }
  }
}

function setCellRange(tab, startRow, endRow, startColIdx, endColIdx) {
  if (!tab) return
  tab.cellRange = {
    startRow: Math.min(startRow, endRow),
    endRow: Math.max(startRow, endRow),
    startColIdx: Math.min(startColIdx, endColIdx),
    endColIdx: Math.max(startColIdx, endColIdx),
  }
}

function clearCellSelection(tab) {
  if (!tab) return
  tab.activeCell = null
  tab.cellRange = null
  tab.rangeFocus = null
}

function getCellRangeStats(tab) {
  const r = tab?.cellRange
  if (!r) return null
  const rows = r.endRow - r.startRow + 1
  const cols = r.endColIdx - r.startColIdx + 1
  return { rows, cols, count: rows * cols, isMulti: rows * cols > 1 }
}

function moveActiveCell(tab, dRow, dCol, displayedCols, { wrap = false } = {}) {
  if (!tab) return null
  const colsList = Array.isArray(displayedCols) && displayedCols.length ? displayedCols : (tab.columns || [])
  const totalCols = colsList.length
  const existingRows = tab.rows ? tab.rows.length : 0
  const totalRows = existingRows + (tab.newDraftRows ? tab.newDraftRows.length : 0)
  if (!totalCols || !totalRows) return null

  const curRow = tab.activeCell?.rowIdx ?? 0
  const curColIdx = tab.activeCell ? Math.max(0, colsList.indexOf(tab.activeCell.col)) : 0

  let nextRow = curRow
  let nextColIdx = curColIdx
  if (wrap) {
    const pos = Math.max(0, Math.min(totalRows * totalCols - 1, curRow * totalCols + curColIdx + dCol))
    nextRow = Math.floor(pos / totalCols)
    nextColIdx = pos % totalCols
  } else {
    nextRow = Math.max(0, Math.min(totalRows - 1, curRow + dRow))
    nextColIdx = Math.max(0, Math.min(totalCols - 1, curColIdx + dCol))
  }

  const nextCol = colsList[nextColIdx]
  setActiveCell(tab, nextRow, nextCol, nextColIdx)
  setCellRange(tab, nextRow, nextRow, nextColIdx, nextColIdx)
  if (nextRow < existingRows) {
    tab.selectedRows = [nextRow]
    tab.lastSelectedRowIdx = nextRow
  }
  return { rowIdx: nextRow, colIdx: nextColIdx, col: nextCol }
}

function extendCellRange(tab, dRow, dCol, displayedCols) {
  if (!tab) return null
  const colsList = Array.isArray(displayedCols) && displayedCols.length ? displayedCols : (tab.columns || [])
  const totalCols = colsList.length
  const totalRows = (tab.rows ? tab.rows.length : 0) + (tab.newDraftRows ? tab.newDraftRows.length : 0)
  if (!totalCols || !totalRows) return null

  if (!tab.activeCell) {
    setActiveCell(tab, 0, colsList[0], 0)
  }
  const anchorRow = tab.activeCell.rowIdx
  const anchorColIdx = Math.max(0, colsList.indexOf(tab.activeCell.col))

  const curFocusRow = tab.rangeFocus?.rowIdx ?? anchorRow
  const curFocusColIdx = tab.rangeFocus?.colIdx ?? anchorColIdx
  const nextFocusRow = Math.max(0, Math.min(totalRows - 1, curFocusRow + dRow))
  const nextFocusColIdx = Math.max(0, Math.min(totalCols - 1, curFocusColIdx + dCol))

  tab.rangeFocus = { rowIdx: nextFocusRow, colIdx: nextFocusColIdx }
  setCellRange(tab, anchorRow, nextFocusRow, anchorColIdx, nextFocusColIdx)
  return { rowIdx: nextFocusRow, colIdx: nextFocusColIdx }
}

// 批量将当前选中区域（或焦点单元格）设为指定值（如 null / ''），统一暂存为 dirtyCells 并支持 Ctrl+Z 撤销
function batchSetCellRangeValue(tab, targetVal, displayedCols, label = '') {
  if (!tab) return 0
  const colsList = Array.isArray(displayedCols) && displayedCols.length ? displayedCols : (tab.columns || [])
  if (!colsList.length) return 0

  let range = tab.cellRange
  if (!range && tab.activeCell) {
    const cIdx = colsList.indexOf(tab.activeCell.col)
    if (cIdx >= 0) {
      range = {
        startRow: tab.activeCell.rowIdx,
        endRow: tab.activeCell.rowIdx,
        startColIdx: cIdx,
        endColIdx: cIdx,
      }
    }
  }
  if (!range) return 0

  const existingRowCount = tab.rows ? tab.rows.length : 0
  const maxRowIdx = existingRowCount + (tab.newDraftRows ? tab.newDraftRows.length : 0) - 1
  const startRow = Math.max(0, range.startRow)
  const endRow = Math.min(maxRowIdx, range.endRow)
  const startColIdx = Math.max(0, range.startColIdx)
  const endColIdx = Math.min(colsList.length - 1, range.endColIdx)
  if (endRow < startRow || endColIdx < startColIdx) return 0

  pushUndoSnapshot(tab)
  let updatedCells = 0
  for (let r = startRow; r <= endRow; r++) {
    for (let c = startColIdx; c <= endColIdx; c++) {
      const col = colsList[c]
      if (r < existingRowCount) {
        applyPersistedCellValue(tab, r, col, targetVal)
      } else {
        const draftIdx = r - existingRowCount
        if (tab.newDraftRows?.[draftIdx]) {
          tab.newDraftRows[draftIdx][col] = targetVal
        }
      }
      updatedCells++
    }
  }

  if (updatedCells > 0) {
    const desc = label || (targetVal === null ? 'NULL' : (targetVal === '' ? '空文本 ("")' : String(targetVal)))
    showToast(`已将选中的 ${updatedCells} 个单元格设为 ${desc} (Ctrl+Z 可撤销)`, 'success')
  }
  return updatedCells
}

function getLastCopiedRangeText() {
  return lastCopiedRange?.text || ''
}

function parseClipboardMatrix(text) {
  if (text === undefined || text === null || text === '') return []
  if (lastCopiedRange && lastCopiedRange.text === text && Array.isArray(lastCopiedRange.matrix)) {
    return lastCopiedRange.matrix
  }
  const normalized = String(text).replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  const trimmed = normalized.endsWith('\n') ? normalized.slice(0, -1) : normalized
  if (trimmed === '') return [['']]
  return trimmed.split('\n').map(line => line.split('\t'))
}

// 复制当前二维选中区域（兼容 TSV 与内部精确矩阵缓存）
async function copyCellRangeData(tab, displayedCols) {
  if (!tab) return false
  const colsList = Array.isArray(displayedCols) && displayedCols.length ? displayedCols : (tab.columns || [])
  if (!colsList.length) return false

  let range = tab.cellRange
  if (!range && tab.activeCell) {
    const colIdx = colsList.indexOf(tab.activeCell.col)
    if (colIdx >= 0) {
      range = {
        startRow: tab.activeCell.rowIdx,
        endRow: tab.activeCell.rowIdx,
        startColIdx: colIdx,
        endColIdx: colIdx,
      }
    }
  }
  if (!range) return false

  const rowCount = tab.rows ? tab.rows.length : 0
  const maxRowIdx = rowCount + (tab.newDraftRows ? tab.newDraftRows.length : 0) - 1
  const startRow = Math.max(0, range.startRow)
  const endRow = Math.min(maxRowIdx, range.endRow)
  const startColIdx = Math.max(0, range.startColIdx)
  const endColIdx = Math.min(colsList.length - 1, range.endColIdx)
  if (endRow < startRow || endColIdx < startColIdx) return false

  const matrix = []
  const lines = []
  for (let r = startRow; r <= endRow; r++) {
    const rowVals = []
    for (let c = startColIdx; c <= endColIdx; c++) {
      const col = colsList[c]
      let val
      if (r < rowCount) {
        val = getCellDisplayVal(tab, r, col)
      } else {
        val = tab.newDraftRows?.[r - rowCount]?.[col]
      }
      const strVal = (val === null || val === undefined) ? '' : String(val)
      rowVals.push(strVal)
    }
    matrix.push(rowVals)
    lines.push(rowVals.join('\t'))
  }

  const text = lines.join('\n')
  lastCopiedRange = { text, matrix }

  try {
    await navigator.clipboard.writeText(text)
  } catch (e) {
    copy(text)
  }

  const rCount = endRow - startRow + 1
  const cCount = endColIdx - startColIdx + 1
  showToast(
    rCount * cCount > 1
      ? `已复制选中区域 (${rCount} 行 × ${cCount} 列，共 ${rCount * cCount} 格)`
      : `已复制单元格「${colsList[startColIdx]}」的值`,
    'success'
  )
  return true
}

// 将剪贴板矩阵/值按锚点或选区原地粘贴到数据表任意目标区域
function pasteToCellRange(tab, text, displayedCols) {
  if (!tab) return 0
  const colsList = Array.isArray(displayedCols) && displayedCols.length ? displayedCols : (tab.columns || [])
  if (!colsList.length) return 0

  const matrix = parseClipboardMatrix(text)
  if (!matrix.length) return 0

  let anchorRow = tab.cellRange?.startRow ?? tab.activeCell?.rowIdx ?? -1
  let anchorColIdx = tab.cellRange?.startColIdx ?? (tab.activeCell ? colsList.indexOf(tab.activeCell.col) : -1)
  if (anchorRow < 0 || anchorColIdx < 0 || anchorColIdx >= colsList.length) {
    return 0
  }

  const existingRowCount = tab.rows ? tab.rows.length : 0
  let fillMatrix = matrix

  // 若剪贴板为单值 (1x1) 且目标选中了多格区域，则按 Excel 逻辑自动填充整个目标选区
  const range = tab.cellRange
  if (
    matrix.length === 1 &&
    matrix[0].length === 1 &&
    range &&
    (range.endRow > range.startRow || range.endColIdx > range.startColIdx)
  ) {
    const scalar = matrix[0][0]
    const targetRows = range.endRow - range.startRow + 1
    const targetCols = Math.min(colsList.length - 1, range.endColIdx) - range.startColIdx + 1
    fillMatrix = Array.from({ length: targetRows }, () => Array(targetCols).fill(scalar))
    anchorRow = range.startRow
    anchorColIdx = range.startColIdx
  }

  let pastedCount = 0
  let maxWrittenColIdx = anchorColIdx
  const maxWrittenRowIdx = anchorRow + fillMatrix.length - 1
  pushUndoSnapshot(tab)

  for (let rOffset = 0; rOffset < fillMatrix.length; rOffset++) {
    const targetRowIdx = anchorRow + rOffset
    const rowCells = fillMatrix[rOffset]

    // 若粘贴超出当前现有行与草稿行末尾，自动追加新草稿行承接
    while (targetRowIdx >= existingRowCount + (tab.newDraftRows ? tab.newDraftRows.length : 0)) {
      if (!tab.newDraftRows) tab.newDraftRows = []
      const newDraft = { _draftId: 'draft_' + Date.now() + Math.random().toString(36).slice(2, 6) }
      ;(tab.columns || []).forEach(c => {
        newDraft[c] = ''
      })
      tab.newDraftRows.push(newDraft)
    }

    for (let cOffset = 0; cOffset < rowCells.length; cOffset++) {
      const targetColIdx = anchorColIdx + cOffset
      if (targetColIdx >= colsList.length) break
      if (targetColIdx > maxWrittenColIdx) maxWrittenColIdx = targetColIdx

      const col = colsList[targetColIdx]
      let nextVal = rowCells[cOffset] ?? ''
      if (nextVal !== '' && (isTimeField(col, tab) || /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/i.test(nextVal))) {
        nextVal = formatSqlDateTimeString(nextVal)
      }

      if (targetRowIdx < existingRowCount) {
        applyPersistedCellValue(tab, targetRowIdx, col, nextVal)
      } else {
        const draftIdx = targetRowIdx - existingRowCount
        if (tab.newDraftRows?.[draftIdx]) {
          tab.newDraftRows[draftIdx][col] = nextVal
        }
      }
      pastedCount++
    }
  }

  if (pastedCount > 0) {
    setActiveCell(tab, anchorRow, colsList[anchorColIdx], anchorColIdx)
    setCellRange(tab, anchorRow, maxWrittenRowIdx, anchorColIdx, maxWrittenColIdx)
    tab.rangeFocus = { rowIdx: maxWrittenRowIdx, colIdx: maxWrittenColIdx }
    showToast(`已粘贴 ${pastedCount} 个单元格到目标区域，核对蓝色标记后点击「提交」保存`, 'success')
  } else if (Array.isArray(tab.undoStack) && tab.undoStack.length) {
    tab.undoStack.pop()
  }
  return pastedCount
}

// 复制选中的多行数据 (TSV 格式，兼容 Excel / 其他表格)
async function copySelectedRowsData(tab) {
  if (!tab || !tab.selectedRows || !tab.selectedRows.length) {
    showToast('请先选择要复制的行', 'info')
    return
  }
  const sortedIndices = [...tab.selectedRows].sort((a, b) => a - b)
  const lines = []
  sortedIndices.forEach(idx => {
    const row = tab.rows[idx]
    if (row) {
      const lineVals = (tab.columns || []).map(col => {
        const val = getCellDisplayVal(tab, idx, col)
        if (val === null || val === undefined) return ''
        return String(val)
      })
      lines.push(lineVals.join('\t'))
    }
  })
  const text = lines.join('\n')
  try {
    await navigator.clipboard.writeText(text)
    showToast(`已复制 ${sortedIndices.length} 行数据到剪贴板`, 'success')
  } catch (e) {
    copy(text)
    showToast(`已复制 ${sortedIndices.length} 行数据`, 'success')
  }
}

// 粘贴多行数据到列表下方成为待提交草稿
function pasteRowsData(tab, text) {
  if (!text || !tab || !tab.columns || !tab.columns.length) return
  const rawLines = text.split(/\r?\n/).filter(line => line.trim().length > 0)
  if (!rawLines.length) return

  let linesToParse = rawLines
  const firstCols = rawLines[0].split('\t').map(c => c.trim().toLowerCase())
  const hasHeader = firstCols.some(c => tab.columns.some(col => col.toLowerCase() === c))
  if (hasHeader && rawLines.length > 1) {
    linesToParse = rawLines.slice(1)
  }

  if (!tab.newDraftRows) tab.newDraftRows = []
  pushUndoSnapshot(tab)
  let addedCount = 0

  linesToParse.forEach(line => {
    const cells = line.includes('\t') ? line.split('\t') : line.split(',')
    const draft = { _draftId: 'draft_' + Date.now() + Math.random().toString(36).slice(2, 6) }
    tab.columns.forEach((col, cIdx) => {
      let rawVal = cells[cIdx] !== undefined ? cells[cIdx].trim() : ''
      // 关键防冲突：若该列为主键，复制粘贴为全新行时默认留空，由数据库自增生成，防止 Duplicate entry PRIMARY 冲突！
      if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
        rawVal = ''
      } else {
        // 如果是时间字段格式 (如 2025-09-02T14:16:29Z)，规范化为 MySQL 支持的标准日期时间
        if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/i.test(rawVal)) {
          rawVal = rawVal.replace('T', ' ').replace(/(\.\d+)?Z?$/i, '')
        }
      }
      draft[col] = rawVal
    })
    tab.newDraftRows.push(draft)
    addedCount++
  })

  if (addedCount > 0) {
    showToast(`已粘贴 ${addedCount} 行数据至列表下方 (主键已自动留空供自增)，核对后点击“提交”`, 'success')
    nextTick(() => {
      const grid = document.querySelector('.data-grid-wrap')
      if (grid) grid.scrollTop = grid.scrollHeight
    })
  }
}

// 行批量删除状态
const deleteRowModal = reactive({
  visible: false,
  tab: null,
  count: 0,
  loading: false,
})

function openDeleteRowsModal(tab) {
  if (!tab || !tab.selectedRows || !tab.selectedRows.length) return
  const rowCount = tab.rows ? tab.rows.length : 0
  const draftIndices = tab.selectedRows.filter(idx => idx >= rowCount)
  const persistedIndices = tab.selectedRows.filter(idx => idx < rowCount)

  // 如果选中的全部是新增未保存的草稿行，直接移除草稿，无需后端 DELETE 请求
  if (persistedIndices.length === 0 && draftIndices.length > 0) {
    const sortedDraftIdxs = draftIndices.map(idx => idx - rowCount).sort((a, b) => b - a)
    sortedDraftIdxs.forEach(dIdx => {
      if (tab.newDraftRows) tab.newDraftRows.splice(dIdx, 1)
    })
    tab.selectedRows = []
    tab.lastSelectedRowIdx = null
    showToast(`已移除 ${draftIndices.length} 个新增草稿行`, 'info')
    return
  }

  if (!tab.primaryKeys || !tab.primaryKeys.length) {
    showToast('该表未定义主键，不支持精准安全删除', 'warning')
    return
  }
  deleteRowModal.tab = tab
  deleteRowModal.count = persistedIndices.length
  deleteRowModal.loading = false
  deleteRowModal.visible = true
}

async function confirmDeleteRows() {
  const tab = deleteRowModal.tab
  if (!tab || !tab.selectedRows || !tab.selectedRows.length) {
    deleteRowModal.visible = false
    return
  }

  deleteRowModal.loading = true
  const rowCount = tab.rows ? tab.rows.length : 0
  const pkList = []
  const draftIndices = []

  tab.selectedRows.forEach(idx => {
    if (idx < rowCount) {
      const row = tab.rows[idx]
      const pks = {}
      tab.primaryKeys.forEach(pk => {
        pks[pk] = row[pk]
      })
      pkList.push(pks)
    } else {
      draftIndices.push(idx - rowCount)
    }
  })

  try {
    let ok = true
    let deletedCount = 0
    if (pkList.length > 0) {
      const res = await runAction({
        action: 'delete-rows',
        connId: tab.connId,
        database: tab.database,
        table: tab.table,
        pkList,
      })
      deletedCount = res?.deletedCount ?? res?.affectedRows ?? (res?.ok ? pkList.length : 0)
      ok = Boolean(res && (res.ok || deletedCount >= 0))
      if (!ok) {
        showToast(`删除失败: ${res?.error || '未影响任何行'}`, 'error')
      }
    }

    if (ok) {
      if (draftIndices.length > 0 && tab.newDraftRows) {
        const sorted = draftIndices.sort((a, b) => b - a)
        sorted.forEach(dIdx => tab.newDraftRows.splice(dIdx, 1))
      }
      const totalRemoved = deletedCount + draftIndices.length
      showToast(`已成功删除 ${totalRemoved || tab.selectedRows.length} 条记录`, 'success')
      deleteRowModal.visible = false
      tab.selectedRows = []
      tab.lastSelectedRowIdx = null
      await fetchTableData(tab)
    }
  } catch (e) {
    showToast(`删除异常: ${e?.message || e}`, 'error')
  } finally {
    deleteRowModal.loading = false
  }
}

// 数据导出 (CSV / SQL INSERT / JSON)
function exportDataAs(tab, format, includePk = true) {
  if (!tab.rows || !tab.rows.length) {
    showToast('暂无数据可导出', 'warning')
    return
  }

  // 优先导出选中的行，若没有选中则导出当前页全部行
  const hasSelected = tab.selectedRows && tab.selectedRows.length > 0
  const targetIndices = hasSelected
    ? [...tab.selectedRows].sort((a, b) => a - b)
    : tab.rows.map((_, i) => i)

  const targetRows = targetIndices.map(i => tab.rows[i]).filter(Boolean)
  if (!targetRows.length) {
    showToast('未找到有效数据行', 'warning')
    return
  }

  if (format === 'csv') {
    const headers = tab.columns.join(',')
    const lines = targetRows.map(r => {
      return tab.columns.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return ''
        val = formatSqlDateTimeString(val)
        val = String(val).replace(/"/g, '""')
        return `"${val}"`
      }).join(',')
    })
    const csvContent = '\uFEFF' + [headers, ...lines].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${tab.table}_${hasSelected ? `selected_${targetRows.length}` : 'all'}_${Date.now()}.csv`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${targetRows.length} 条数据${hasSelected ? ' (选中的行)' : ''} 为 CSV 文件`, 'success')
  } else if (format === 'json') {
    const jsonStr = JSON.stringify(targetRows, null, 2)
    const blob = new Blob([jsonStr], { type: 'application/json;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${tab.table}_${hasSelected ? `selected_${targetRows.length}` : 'all'}_${Date.now()}.json`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${targetRows.length} 条数据${hasSelected ? ' (选中的行)' : ''} 为 JSON 文件`, 'success')
  } else if (format === 'sql') {
    // 处理主键包含与排除
    let pks = tab.primaryKeys || []
    if (!pks.length && !includePk) {
      // 容错：若未设置显式主键但包含名为 id 的字段，视为默认候选主键
      const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
      if (idCol) pks = [idCol]
    }

    const cols = includePk ? tab.columns : tab.columns.filter(c => !pks.includes(c))
    if (!cols.length) {
      showToast('排除主键后该表无剩余可用字段', 'warning')
      return
    }

    const lines = targetRows.map((r, rowIdxInTarget) => {
      const origRowIdx = targetIndices[rowIdxInTarget]
      const vals = cols.map(c => {
        let val = (tab.dirtyCells?.[origRowIdx] && c in tab.dirtyCells[origRowIdx])
          ? tab.dirtyCells[origRowIdx][c]
          : r[c]
        if (val === null || val === undefined) return 'NULL'
        if (typeof val === 'number') return val
        val = formatSqlDateTimeString(val)
        return `'${String(val).replace(/'/g, "''")}'`
      })
      return `INSERT INTO \`${tab.table}\` (\`${cols.join('`, `')}\`) VALUES (${vals.join(', ')});`
    })
    const sqlContent = lines.join('\n')
    copy(sqlContent)

    const pkTag = includePk ? ' (含主键)' : (pks.length ? ` (不含主键: ${pks.join(', ')})` : ' (不含主键)')
    showToast(
      hasSelected
        ? `已复制选中的 ${targetRows.length} 条记录 INSERT 语句${pkTag}到剪贴板！`
        : `已复制全部 ${targetRows.length} 条记录 INSERT 语句${pkTag}到剪贴板！`,
      'success'
    )
  }
}

  return {
    FILTER_OPERATORS,
    fetchTableData,
    isTimeField,
    createDefaultRule,
    onRuleColumnChange,
    toggleRuleDateComponent,
    toggleRuleDatePrecision,
    formatSqlDateTime,
    toggleFilterPopover,
    addFilterRule,
    removeFilterRule,
    toggleRuleEnabled,
    resetFilterRules,
    clearFilter,
    buildWhereSql,
    applyFilterRules,
    getActiveFilterCount,
    handleSort,
    handlePageChange,
    handlePageSizeChange,
    startCellEdit,
    finishCellEdit,
    getCellDisplayVal,
    isCellDirty,
    addNewDraftRow,
    removeDraftRow,
    getPendingChangeCount,
    submitAllChanges,
    discardAllChanges,
    confirmDiscardChanges,
    handleRowClick,
    handleRowCheckboxClick,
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
    openDeleteRowsModal,
    confirmDeleteRows,
    exportDataAs,
    deleteRowModal,
    discardChangesModal,
    inlineEditing,
  }
}
