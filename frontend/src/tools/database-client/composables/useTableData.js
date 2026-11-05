// 业务逻辑组合式函数：负责数据表格分页查询、高级 WHERE 过滤拼装、单元格就地编辑、草稿变更批量提交与 CSV/JSON 导出
import { ref, reactive, nextTick } from 'vue'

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
      tab.rows = res.rows || res.result?.rows || []
      tab.totalRows = res.totalRows ?? res.result?.totalRows ?? 0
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
  tab.pageSize = Number(newSize)
  tab.page = 1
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

// 结束就地编辑并记录为未提交修改
function finishCellEdit(tab, save) {
  if (inlineEditing.tabId !== tab.id || inlineEditing.rowIdx < 0 || !inlineEditing.col) return
  if (save) {
    const { rowIdx, col, val } = inlineEditing
    const originalVal = tab.rows[rowIdx]?.[col]
    const origStr = originalVal === null || originalVal === undefined ? '' : String(originalVal)
    const formattedOrig = formatSqlDateTimeString(origStr)
    if (val !== origStr && val !== formattedOrig) {
      if (!tab.dirtyCells) tab.dirtyCells = {}
      if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
      tab.dirtyCells[rowIdx][col] = val
    } else {
      if (tab.dirtyCells?.[rowIdx]) {
        delete tab.dirtyCells[rowIdx][col]
        if (Object.keys(tab.dirtyCells[rowIdx]).length === 0) {
          delete tab.dirtyCells[rowIdx]
        }
      }
    }
  }
  inlineEditing.tabId = ''
  inlineEditing.rowIdx = -1
  inlineEditing.col = ''
  inlineEditing.val = ''
}

// 获取单元格当前展示值 (若已修改展示修改后的新值，时间字段均格式化为标准 SQL 格式)
function getCellDisplayVal(tab, rowIdx, col) {
  let val
  if (tab.dirtyCells?.[rowIdx] && col in tab.dirtyCells[rowIdx]) {
    val = tab.dirtyCells[rowIdx][col]
  } else {
    val = tab.rows[rowIdx]?.[col]
  }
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
  tab.newDraftRows.splice(draftIdx, 1)
}

// 获取未提交变更总数 (修改行数 + 草稿新增行数)
function getPendingChangeCount(tab) {
  if (!tab) return 0
  const dirtyCount = Object.keys(tab.dirtyCells || {}).length
  const draftCount = (tab.newDraftRows || []).length
  return dirtyCount + draftCount
}


// 批量提交所有未提交变更 (UPDATE + INSERT)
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

  tab.loading = true
  let updateSuccess = 0
  let insertSuccess = 0
  let errorMsg = ''

  try {
    // 1. 提交已有行的 UPDATE
    for (const rIdxStr of dirtyRowIndices) {
      const rowIdx = Number(rIdxStr)
      const origRow = tab.rows[rowIdx]
      if (!origRow) continue
      const pkValues = {}
      tab.primaryKeys.forEach(pk => {
        pkValues[pk] = origRow[pk]
      })
      const modifiedFields = { ...tab.dirtyCells[rowIdx] }
      // 对 BIT / BOOLEAN 列进行数值规范化 (防范 '0' / '1' 字符串在 MySQL prepared 语句中被解析为 ASCII 48/49 导致错误)
      for (const col of Object.keys(modifiedFields)) {
        const colType = (tab.columnTypesMap?.[col] || '').toUpperCase()
        if (colType === 'BIT' || colType.startsWith('BIT')) {
          const raw = modifiedFields[col]
          if (raw === '1' || raw === 1 || raw === true || raw === 'true' || raw === "b'1'") {
            modifiedFields[col] = 1
          } else if (raw === '0' || raw === 0 || raw === false || raw === 'false' || raw === "b'0'") {
            modifiedFields[col] = 0
          }
        }
      }
      try {
        const res = await runAction({
          action: 'update-row',
          connId: tab.connId,
          database: tab.database,
          table: tab.table,
          pkValues,
          rowData: modifiedFields,
        })
        if (res && (res.ok || res.affectedRows !== undefined)) {
          updateSuccess++
        } else {
          errorMsg = res?.error || `第 ${rowIdx + 1} 行更新失败`
          break
        }
      } catch (err) {
        errorMsg = `第 ${rowIdx + 1} 行更新失败: ${err?.message || err}`
        break
      }
    }

    // 2. 提交新增草稿行的 INSERT
    if (!errorMsg && tab.newDraftRows && tab.newDraftRows.length) {
      for (let i = 0; i < tab.newDraftRows.length; i++) {
        const draft = tab.newDraftRows[i]
        const rowData = {}
        tab.columns.forEach(col => {
          let val = draft[col]
          // 主键处理：若为空则不传给后端，交由数据库自增生成，防止 Duplicate entry 冲突
          if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
            if (val === '' || val === null || val === undefined || val === '(自动递增)') {
              return
            }
          }
          if (val !== '' && val !== null && val !== undefined) {
            // 时间字段 ISO 格式容错
            if (typeof val === 'string' && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/i.test(val)) {
              val = val.replace('T', ' ').replace(/(\.\d+)?Z?$/i, '')
            }
            // BIT 字段数值规范化
            const colType = (tab.columnTypesMap?.[col] || '').toUpperCase()
            if (colType === 'BIT' || colType.startsWith('BIT')) {
              if (val === '1' || val === 1 || val === true || val === 'true' || val === "b'1'") {
                val = 1
              } else if (val === '0' || val === 0 || val === false || val === 'false' || val === "b'0'") {
                val = 0
              }
            }
            rowData[col] = val
          }
        })

        if (Object.keys(rowData).length === 0) {
          continue
        }

        try {
          const res = await runAction({
            action: 'insert-row',
            connId: tab.connId,
            database: tab.database,
            table: tab.table,
            rowData,
          })
          if (res && (res.ok || res.affectedRows >= 1 || res.lastInsertId !== undefined)) {
            insertSuccess++
          } else {
            errorMsg = res?.error || `第 ${i + 1} 条新增行插入失败`
            break
          }
        } catch (err) {
          errorMsg = `第 ${i + 1} 条新增行插入失败: ${err?.message || err}`
          break
        }
      }
    }

    if (errorMsg) {
      showToast(`保存中断: ${errorMsg} (已提交更新 ${updateSuccess} 条, 新增 ${insertSuccess} 条)`, 'error')
      await fetchTableData(tab)
    } else {
      showToast(`已成功保存变更 (更新: ${updateSuccess} 条, 新增: ${insertSuccess} 条)`, 'success')
      tab.dirtyCells = {}
      tab.newDraftRows = []
      await fetchTableData(tab)
    }
  } catch (err) {
    showToast(`提交保存异常: ${err?.message || err}`, 'error')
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
