// tableEditing.js: 表格行内就地编辑、草稿新增行、撤销栈与批量变更提交
import { reactive, nextTick } from 'vue'
import { isTimeField, formatSqlDateTimeString } from './tableFilter.js'

// ==========================================
// 4.2 表格行内就地编辑、草稿新增行与批量变更提交
// ==========================================
export function createTableEditing({ runAction, showToast, fetchTableData }) {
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

  return {
    inlineEditing,
    discardChangesModal,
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
    pushUndoSnapshot,
    undoLastChange,
    applyPersistedCellValue,
  }
}
