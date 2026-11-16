<!-- 数据表格网格渲染组件：负责数据表头排序与列宽拖拽、数据行复选、行内就地编辑、草稿行与脏数据标记 -->
<script setup>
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

function getColStyle(col) {
  const customW = props.tableColWidths[`${props.currentTab.id}_${col}`]
  if (customW) {
    return {
      width: `${customW}px`,
      minWidth: `${customW}px`,
      maxWidth: `${customW}px`,
    }
  }
  return {
    minWidth: '60px',
    maxWidth: `${DEFAULT_MAX_COL_WIDTH}px`,
  }
}

function isBitField(col, tab) {
  if (!col || !tab?.columnTypesMap) return false
  const t = (tab.columnTypesMap[col] || '').toUpperCase()
  return t === 'BIT' || t.startsWith('BIT')
}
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
            v-for="col in getDisplayedColumns(currentTab)"
            :key="col"
            class="col-header resizable-th"
            :class="{
              sorted: currentTab.sortCol === col,
              'has-custom-width': !!tableColWidths[`${currentTab.id}_${col}`],
            }"
            :style="getColStyle(col)"
            :title="currentTab.columnComments?.[col] ? `${col} (${currentTab.columnComments[col]})` : col"
            @click="handleSort(currentTab, col)"
          >
            <span class="col-title">
              <IconBase v-if="currentTab.primaryKeys.includes(col)" name="key" :size="11" class="pk-badge" title="主键" />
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
        <!-- 现有数据行 -->
        <tr
          v-for="(row, rowIdx) in currentTab.rows"
          :key="rowIdx"
          :class="{
            selected: currentTab.selectedRows.includes(rowIdx),
            'has-dirty-cells': currentTab.dirtyCells && currentTab.dirtyCells[rowIdx],
          }"
          @click="handleRowClick($event, currentTab, rowIdx)"
          @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')"
        >
          <td class="col-checkbox" @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')">
            <input
              type="checkbox"
              :checked="currentTab.selectedRows.includes(rowIdx)"
              @click.stop="handleRowCheckboxClick($event, currentTab, rowIdx)"
            />
          </td>
          <td
            v-for="col in getDisplayedColumns(currentTab)"
            :key="col"
            class="cell-val"
            :class="{ 'is-dirty': isCellDirty(currentTab, rowIdx, col) }"
            :style="getColStyle(col)"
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
            <!-- 正常或已修改展示状态 -->
            <template v-else>
              <span v-if="getCellDisplayVal(currentTab, rowIdx, col) === null || getCellDisplayVal(currentTab, rowIdx, col) === undefined" class="null-tag">NULL</span>
              <span v-else-if="getCellDisplayVal(currentTab, rowIdx, col) === ''" class="empty-str-tag">(空文本)</span>
              <!-- BIT(1)/BIT(n) 字段可视化徽标展示 -->
              <span
                v-else-if="isBitField(col, currentTab)"
                class="bit-badge"
                :class="Number(getCellDisplayVal(currentTab, rowIdx, col)) === 1 ? 'bit-one' : 'bit-zero'"
                :title="isCellDirty(currentTab, rowIdx, col) ? `[未提交修改] 原值: ${row[col] ?? 'NULL'}` : `BIT: ${row[col]}`"
              >
                {{ getCellDisplayVal(currentTab, rowIdx, col) }}
              </span>
              <span
                v-else
                class="cell-text"
                :title="isCellDirty(currentTab, rowIdx, col) ? `[未提交修改] 原值: ${row[col] ?? 'NULL'}` : String(row[col])"
              >
                {{ getCellDisplayVal(currentTab, rowIdx, col) }}
              </span>
              <span v-if="isCellDirty(currentTab, rowIdx, col)" class="dirty-marker" title="该单元格已修改，待提交"></span>
              <button
                class="cell-detail-hover-btn"
                title="查看/编辑大文本或格式化 JSON (也可双击单元格)"
                type="button"
                @click.stop="openCellDetailModal(currentTab, rowIdx, col)"
              >
                <IconBase name="search" :size="12" />
              </button>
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
            v-for="col in getDisplayedColumns(currentTab)"
            :key="col"
            class="cell-val draft-cell"
            :style="getColStyle(col)"
          >
            <input
              :id="'draft-input-' + dIdx + '-' + col"
              v-model="draftRow[col]"
              class="draft-cell-input"
              :placeholder="currentTab.primaryKeys.includes(col) ? '(自增/主键)' : '输入值...'"
              @keydown.enter="addNewDraftRow(currentTab)"
            />
          </td>
          <!-- 尾部弹性填充单元格 -->
          <td class="col-filler"></td>
        </tr>

        <tr v-if="currentTab.loading">
          <td :colspan="(getDisplayedColumns(currentTab).length || 4) + 2" class="loading-td">
            <span class="loading-content-wrap">
              <IconBase name="refresh" :size="14" class="spin-icon" />
              <span>正在查询数据库并加载行数据...</span>
            </span>
          </td>
        </tr>
        <tr v-else-if="!currentTab.rows.length && (!currentTab.newDraftRows || !currentTab.newDraftRows.length)">
          <td :colspan="(getDisplayedColumns(currentTab).length || 4) + 2" class="empty-td">
            暂无符合条件的数据行 (可点击上方“新增行”添加)
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
