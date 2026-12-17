// tableSelection.js: 行选择、单元格二维区域框选与区域复制/粘贴/批处理
import { nextTick } from 'vue'
import { isTimeField, formatSqlDateTimeString } from './tableFilter.js'

export function createTableSelection({ showToast, copy, getCellDisplayVal, pushUndoSnapshot, applyPersistedCellValue }) {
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

  return {
    handleRowClick,
    handleRowCheckboxClick,
    setActiveCell,
    setCellRange,
    clearCellSelection,
    getCellRangeStats,
    moveActiveCell,
    extendCellRange,
    batchSetCellRangeValue,
    getLastCopiedRangeText,
    copyCellRangeData,
    pasteToCellRange,
    copySelectedRowsData,
    pasteRowsData,
  }
}
