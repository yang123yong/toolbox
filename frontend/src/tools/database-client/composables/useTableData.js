// 业务逻辑组合式函数：负责数据表格分页查询、排序分页与高级 WHERE 过滤入口，
// 具体实现按职责拆分在同目录 tableFilter / tableEditing / tableSelection / tableRowActions 中。
import { markRaw } from 'vue'
import { writeStorage } from '../../../utils/storage.js'
import {
  FILTER_OPERATORS,
  formatSqlDateTimeString,
  escapeSqlIdent,
  escapeSqlLiteral,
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
  buildWhereSql,
  getActiveFilterCount,
} from './tableFilter.js'
import { createTableEditing } from './tableEditing.js'
import { createTableSelection } from './tableSelection.js'
import { createTableRowActions } from './tableRowActions.js'

export { FILTER_OPERATORS, formatSqlDateTimeString, escapeSqlIdent, escapeSqlLiteral }

export function useTableData({ silentRun, executeToolAction, showToast, copy }) {
  const runAction = executeToolAction || silentRun
  // 每个数据表 Tab 独立的请求序号，避免快速翻页/排序/筛选时旧请求晚到覆盖新结果
  const fetchSeqMap = new WeakMap()

  async function fetchTableData(tab) {
    const seq = (fetchSeqMap.get(tab) || 0) + 1
    fetchSeqMap.set(tab, seq)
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
      const res = await runAction({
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
      if (fetchSeqMap.get(tab) !== seq) return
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
      if (fetchSeqMap.get(tab) !== seq) return
      showToast(`加载数据失败: ${err?.message || err}`, 'error')
    } finally {
      if (fetchSeqMap.get(tab) === seq) {
        tab.loading = false
      }
    }
  }

  // ==========================================
  // 4.1 可视化 WHERE 筛选器逻辑 (对标 Navicat / DBeaver)
  // ==========================================
  function clearFilter(tab) {
    resetFilterRules(tab)
    tab.filter = ''
    tab.showFilterPopover = false
    tab.page = 1
    fetchTableData(tab)
    showToast('已清除筛选条件', 'info')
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

  const editing = createTableEditing({ runAction, showToast, fetchTableData })
  const selection = createTableSelection({
    showToast,
    copy,
    getCellDisplayVal: editing.getCellDisplayVal,
    pushUndoSnapshot: editing.pushUndoSnapshot,
    applyPersistedCellValue: editing.applyPersistedCellValue,
  })
  const rowActions = createTableRowActions({ runAction, showToast, fetchTableData, copy })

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
    ...editing,
    ...selection,
    ...rowActions,
  }
}
