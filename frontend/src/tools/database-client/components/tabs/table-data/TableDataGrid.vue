<!-- 数据表格网格渲染组件：负责数据表头排序与列宽拖拽、数据行复选、行内就地编辑、草稿行与脏数据标记 -->
<script setup>
import { computed, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  currentTab: { type: Object, required: true },
  getDisplayedColumns: { type: Function, required: true },
  tableColWidths: { type: Object, default: () => ({}) },
  inlineEditing: { type: Object, default: () => ({ tabId: '', rowIdx: -1, col: '', val: '' }) },
  handleSort: { type: Function, required: true },
  startColResize: { type: Function, required: true },
  resetColWidth: { type: Function, required: true },
  handleRowClick: { type: Function, required: true },
  handleRowCheckboxClick: { type: Function, required: true },
  openRowContextMenu: { type: Function, required: true },
  startCellEdit: { type: Function, required: true },
  finishCellEdit: { type: Function, required: true },
  getCellDisplayVal: { type: Function, required: true },
  isCellDirty: { type: Function, required: true },
  openCellDetailModal: { type: Function, required: true },
  removeDraftRow: { type: Function, required: true },
  addNewDraftRow: { type: Function, required: true },
})

const DEFAULT_MAX_COL_WIDTH = 360
const DEFAULT_COL_STYLE = { minWidth: '60px', maxWidth: `${DEFAULT_MAX_COL_WIDTH}px` }

const displayedCols = computed(() => props.getDisplayedColumns(props.currentTab))
const selectedRowsSet = computed(() => new Set(props.currentTab.selectedRows || []))
const primaryKeysSet = computed(() => new Set(props.currentTab.primaryKeys || []))

const colStylesMap = computed(() => {
  const tabId = props.currentTab.id
  const map = {}
  for (const col of displayedCols.value) {
    const customW = props.tableColWidths[`${tabId}_${col}`]
    if (customW) {
      map[col] = {
        width: `${customW}px`,
        minWidth: `${customW}px`,
        maxWidth: `${customW}px`,
      }
    } else {
      map[col] = DEFAULT_COL_STYLE
    }
  }
  return map
})

const bitColsMap = computed(() => {
  const typesMap = props.currentTab?.columnTypesMap || {}
  const map = {}
  for (const col of displayedCols.value) {
    const t = (typesMap[col] || '').toUpperCase()
    map[col] = t === 'BIT' || t.startsWith('BIT')
  }
  return map
})

function resolveCellView(row, rowIdx, col) {
  const dirty = props.isCellDirty(props.currentTab, rowIdx, col)
  const val = props.getCellDisplayVal(props.currentTab, rowIdx, col)
  return {
    dirty,
    val,
    isNull: val === null || val === undefined,
    isEmpty: val === '',
    title: dirty ? `[未提交修改] 原值: ${row[col] ?? 'NULL'}` : (bitColsMap.value[col] ? `BIT: ${row[col]}` : String(val)),
  }
}

function getRowRangeKey(rowIdx) {
  const tab = props.currentTab
  const r = tab?.cellRange
  const a = tab?.activeCell
  const activeKey = a && a.rowIdx === rowIdx ? a.col : ''
  if (!r || rowIdx < r.startRow || rowIdx > r.endRow) {
    return activeKey ? `a:${activeKey}` : ''
  }
  const edgeFlags = (rowIdx === r.startRow ? 'T' : '') + (rowIdx === r.endRow ? 'B' : '')
  return `${r.startColIdx}-${r.endColIdx}:${edgeFlags}:${activeKey}`
}

function getCellSelectionClasses(rowIdx, colIdx, col) {
  const tab = props.currentTab
  const a = tab?.activeCell
  const r = tab?.cellRange
  const isActive = Boolean(a && a.rowIdx === rowIdx && a.col === col)
  if (!r || rowIdx < r.startRow || rowIdx > r.endRow || colIdx < r.startColIdx || colIdx > r.endColIdx) {
    return isActive ? { 'is-active-cell': true } : null
  }
  const isMulti = r.endRow > r.startRow || r.endColIdx > r.startColIdx
  return {
    'is-active-cell': isActive,
    'in-cell-range': isMulti,
    'range-edge-top': isMulti && rowIdx === r.startRow,
    'range-edge-bottom': isMulti && rowIdx === r.endRow,
    'range-edge-left': isMulti && colIdx === r.startColIdx,
    'range-edge-right': isMulti && colIdx === r.endColIdx,
  }
}

let activeRangeCleanup = null

function updateCellRangeNormalized(tab, r1, r2, c1, c2) {
  tab.cellRange = {
    startRow: Math.min(r1, r2),
    endRow: Math.max(r1, r2),
    startColIdx: Math.min(c1, c2),
    endColIdx: Math.max(c1, c2),
  }
}

function onCellMouseDown(e, rowIdx, col, colIdx) {
  if (e.button !== 0) return
  const tab = props.currentTab
  if (!tab) return
  if (props.inlineEditing.tabId === tab.id && props.inlineEditing.rowIdx === rowIdx && props.inlineEditing.col === col) {
    return
  }

  if (!e.shiftKey) {
    tab.activeCell = { rowIdx, col }
    tab.rangeFocus = { rowIdx, colIdx }
    updateCellRangeNormalized(tab, rowIdx, rowIdx, colIdx, colIdx)
    return
  }

  // 按住 Shift + 鼠标：阻止原生文本高亮，支持 Shift+点击扩选 与 Shift+拖拽框选矩形区域
  e.preventDefault()
  const cols = displayedCols.value
  const prevAnchor = tab.activeCell
  const prevAnchorColIdx = prevAnchor ? cols.indexOf(prevAnchor.col) : -1
  const hasValidAnchor = prevAnchor && prevAnchorColIdx >= 0

  const dragOrigin = { rowIdx, colIdx, col }
  if (hasValidAnchor) {
    tab.rangeFocus = { rowIdx, colIdx }
    updateCellRangeNormalized(tab, prevAnchor.rowIdx, rowIdx, prevAnchorColIdx, colIdx)
  } else {
    tab.activeCell = { rowIdx, col }
    tab.rangeFocus = { rowIdx, colIdx }
    updateCellRangeNormalized(tab, rowIdx, rowIdx, colIdx, colIdx)
  }

  let hasDragged = false
  let pendingClientX = e.clientX
  let pendingClientY = e.clientY
  let rafId = 0

  function applyHoverTarget() {
    rafId = 0
    const el = document.elementFromPoint(pendingClientX, pendingClientY)
    const td = el?.closest?.('td[data-row-idx]')
    if (!td) return
    const targetRow = Number(td.dataset.rowIdx)
    const targetColIdx = Number(td.dataset.colIdx)
    if (Number.isNaN(targetRow) || Number.isNaN(targetColIdx)) return
    const targetCol = cols[targetColIdx]
    if (!targetCol) return

    if (targetRow !== dragOrigin.rowIdx || targetColIdx !== dragOrigin.colIdx) {
      if (!hasDragged) {
        hasDragged = true
        tab.activeCell = { rowIdx: dragOrigin.rowIdx, col: dragOrigin.col }
      }
      tab.rangeFocus = { rowIdx: targetRow, colIdx: targetColIdx }
      updateCellRangeNormalized(tab, dragOrigin.rowIdx, targetRow, dragOrigin.colIdx, targetColIdx)
    } else if (hasDragged) {
      tab.rangeFocus = { rowIdx: dragOrigin.rowIdx, colIdx: dragOrigin.colIdx }
      updateCellRangeNormalized(tab, dragOrigin.rowIdx, dragOrigin.rowIdx, dragOrigin.colIdx, dragOrigin.colIdx)
    }
  }

  function onMouseMove(moveEv) {
    pendingClientX = moveEv.clientX
    pendingClientY = moveEv.clientY
    if (!rafId) {
      rafId = requestAnimationFrame(applyHoverTarget)
    }
  }

  function cleanup() {
    if (rafId) {
      cancelAnimationFrame(rafId)
      rafId = 0
    }
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
    activeRangeCleanup = null
  }

  function onMouseUp() {
    if (rafId) {
      cancelAnimationFrame(rafId)
      rafId = 0
      applyHoverTarget()
    }
    cleanup()
    tab.suppressNextRowClick = true
    setTimeout(() => {
      if (tab.suppressNextRowClick) tab.suppressNextRowClick = false
    }, 60)
  }

  if (activeRangeCleanup) activeRangeCleanup()
  activeRangeCleanup = cleanup
  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
}

onUnmounted(() => {
  if (activeRangeCleanup) activeRangeCleanup()
})
</script>

<template>
  <div class="data-grid-wrap">
    <table class="db-data-table">
      <thead>
        <tr>
          <th class="col-checkbox">
            <input
              type="checkbox"
              :checked="currentTab.selectedRows.length === currentTab.rows.length && currentTab.rows.length > 0"
              @change="e => {
                if (e.target.checked) {
                  currentTab.selectedRows = currentTab.rows.map((_, i) => i)
                } else {
                  currentTab.selectedRows = []
                }
              }"
            />
          </th>
          <th
            v-for="col in displayedCols"
            :key="col"
            class="col-header resizable-th"
            :class="{
              sorted: currentTab.sortCol === col,
              'has-custom-width': !!tableColWidths[`${currentTab.id}_${col}`],
            }"
            :style="colStylesMap[col]"
            :title="currentTab.columnComments?.[col] ? `${col} (${currentTab.columnComments[col]})` : col"
            @click="handleSort(currentTab, col)"
          >
            <span class="col-title">
              <IconBase v-if="primaryKeysSet.has(col)" name="key" :size="11" class="pk-badge" title="主键" />
              {{ col }}
            </span>
            <span v-if="currentTab.sortCol === col" class="sort-icon">
              <IconBase :name="currentTab.sortDir === 'ASC' ? 'arrow-up' : 'arrow-down'" :size="11" />
            </span>
            <span
              class="col-resizer"
              title="拖拽调节列宽，双击恢复默认"
              @click.stop
              @mousedown.stop.prevent="startColResize($event, currentTab, col)"
              @dblclick.stop="resetColWidth(currentTab, col)"
            ></span>
          </th>
          <!-- 尾部弹性填充列：吸收表格横向剩余空间，防止真实数据列被异常拉伸 -->
          <th class="col-filler"></th>
        </tr>
      </thead>
      <tbody>
        <!-- 现有数据行（v-memo 隔离未变更行，点选/编辑单格不再重绘整张表） -->
        <tr
          v-for="(row, rowIdx) in currentTab.rows"
          :key="rowIdx"
          v-memo="[
            row,
            selectedRowsSet.has(rowIdx),
            currentTab.dirtyCells?.[rowIdx] ? JSON.stringify(currentTab.dirtyCells[rowIdx]) : '',
            inlineEditing.tabId === currentTab.id && inlineEditing.rowIdx === rowIdx ? `${inlineEditing.col}:${inlineEditing.val}` : '',
            getRowRangeKey(rowIdx),
            displayedCols,
            colStylesMap,
            bitColsMap
          ]"
          :class="{
            selected: selectedRowsSet.has(rowIdx),
            'has-dirty-cells': currentTab.dirtyCells && currentTab.dirtyCells[rowIdx],
          }"
          @click="handleRowClick($event, currentTab, rowIdx)"
          @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')"
        >
          <td class="col-checkbox" @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')">
            <input
              type="checkbox"
              :checked="selectedRowsSet.has(rowIdx)"
              @click.stop="handleRowCheckboxClick($event, currentTab, rowIdx)"
            />
          </td>
          <td
            v-for="(col, colIdx) in displayedCols"
            :key="col"
            :data-row-idx="rowIdx"
            :data-col-idx="colIdx"
            class="cell-val"
            :class="[
              { 'is-dirty': isCellDirty(currentTab, rowIdx, col) },
              getCellSelectionClasses(rowIdx, colIdx, col)
            ]"
            :style="colStylesMap[col]"
            @mousedown="onCellMouseDown($event, rowIdx, col, colIdx)"
            @dblclick.stop="startCellEdit(currentTab, rowIdx, col)"
            @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, col)"
          >
            <!-- 行内编辑输入状态 -->
            <input
              v-if="inlineEditing.tabId === currentTab.id && inlineEditing.rowIdx === rowIdx && inlineEditing.col === col"
              :id="'inline-input-' + rowIdx + '-' + col"
              v-model="inlineEditing.val"
              class="inline-cell-input"
              @click.stop
              @blur="finishCellEdit(currentTab, true)"
              @keydown.enter.prevent="finishCellEdit(currentTab, true)"
              @keydown.esc.prevent="finishCellEdit(currentTab, false)"
            />
            <!-- 正常或已修改展示状态（单次计算复用，消除同一格重复计算） -->
            <template v-else>
              <template v-for="(cell, cellIdx) in [resolveCellView(row, rowIdx, col)]" :key="`${col}-${cellIdx}`">
                <span v-if="cell.isNull" class="null-tag">NULL</span>
                <span v-else-if="cell.isEmpty" class="empty-str-tag">(空文本)</span>
                <span
                  v-else-if="bitColsMap[col]"
                  class="bit-badge"
                  :class="Number(cell.val) === 1 ? 'bit-one' : 'bit-zero'"
                  :title="cell.title"
                >
                  {{ cell.val }}
                </span>
                <span
                  v-else
                  class="cell-text"
                  :title="cell.title"
                >
                  {{ cell.val }}
                </span>
                <span v-if="cell.dirty" class="dirty-marker" title="该单元格已修改，待提交"></span>
                <button
                  class="cell-detail-hover-btn"
                  title="查看/编辑大文本或格式化 JSON (也可双击单元格)"
                  type="button"
                  @click.stop="openCellDetailModal(currentTab, rowIdx, col)"
                >
                  <IconBase name="search" :size="12" />
                </button>
              </template>
            </template>
          </td>
          <!-- 尾部弹性填充单元格 -->
          <td class="col-filler"></td>
        </tr>

        <!-- 列表下方的新增草稿行 (Draft Rows) -->
        <tr
          v-for="(draftRow, dIdx) in currentTab.newDraftRows"
          :key="draftRow._draftId"
          class="draft-new-row"
        >
          <td class="col-checkbox draft-lead-col">
            <button
              class="del-draft-btn"
              title="移除此未提交的新增行"
              type="button"
              @click.stop="removeDraftRow(currentTab, dIdx)"
            >
              <IconBase name="close" :size="10" />
            </button>
          </td>
          <td
            v-for="(col, colIdx) in displayedCols"
            :key="col"
            :data-row-idx="currentTab.rows.length + dIdx"
            :data-col-idx="colIdx"
            class="cell-val draft-cell"
            :class="getCellSelectionClasses(currentTab.rows.length + dIdx, colIdx, col)"
            :style="colStylesMap[col]"
            @mousedown="onCellMouseDown($event, currentTab.rows.length + dIdx, col, colIdx)"
          >
            <input
              :id="'draft-input-' + dIdx + '-' + col"
              v-model="draftRow[col]"
              class="draft-cell-input"
              :placeholder="primaryKeysSet.has(col) ? '(自增/主键)' : '输入值...'"
              @keydown.enter="addNewDraftRow(currentTab)"
            />
          </td>
          <!-- 尾部弹性填充单元格 -->
          <td class="col-filler"></td>
        </tr>

        <tr v-if="currentTab.loading">
          <td :colspan="(displayedCols.length || 4) + 2" class="loading-td">
            <span class="loading-content-wrap">
              <IconBase name="refresh" :size="14" class="spin-icon" />
              <span>正在查询数据库并加载行数据...</span>
            </span>
          </td>
        </tr>
        <tr v-else-if="!currentTab.rows.length && (!currentTab.newDraftRows || !currentTab.newDraftRows.length)">
          <td :colspan="(displayedCols.length || 4) + 2" class="empty-td">
            暂无符合条件的数据行 (可点击上方“新增行”添加)
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
