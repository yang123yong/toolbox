<!-- 数据表工具栏总装组件：汇聚刷新、增删改查动作、WHERE筛选器、自定义显示列、数据导出与快捷复制 -->
<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import TableWhereFilter from './TableWhereFilter.vue'

const colVisibilityFilterText = ref('')
const isColVisibilityOpen = ref(false)

function handleToggleColVisibility() {
  isColVisibilityOpen.value = !isColVisibilityOpen.value
  props.toggleColVisibilityDropdown?.(props.currentTab)
}

function handleGlobalClick(e) {
  if (isColVisibilityOpen.value && !e.target.closest('.col-visibility-wrap')) {
    isColVisibilityOpen.value = false
  }
}

onMounted(() => {
  window.addEventListener('click', handleGlobalClick)
})

onUnmounted(() => {
  window.removeEventListener('click', handleGlobalClick)
})

const props = defineProps({
  currentTab: { type: Object, required: true },
  fetchTableData: { type: Function, required: true },
  addNewDraftRow: { type: Function, required: true },
  getPendingChangeCount: { type: Function, required: true },
  submitAllChanges: { type: Function, required: true },
  discardAllChanges: { type: Function, required: true },
  copySelectedRowsData: { type: Function, required: true },
  openDeleteRowsModal: { type: Function, required: true },

  // Filter props
  getActiveFilterCount: { type: Function, required: true },
  toggleFilterPopover: { type: Function, required: true },
  clearFilter: { type: Function, required: true },
  onRuleColumnChange: { type: Function, required: true },
  isTimeField: { type: Function, required: true },
  toggleRuleDateComponent: { type: Function, required: true },
  toggleRuleDatePrecision: { type: Function, required: true },
  applyFilterRules: { type: Function, required: true },
  toggleRuleEnabled: { type: Function, required: true },
  removeFilterRule: { type: Function, required: true },
  addFilterRule: { type: Function, required: true },
  resetFilterRules: { type: Function, required: true },

  // Columns & actions
  activeColVisibilityTabId: { type: String, default: '' },
  activeInsertDropdownTabId: { type: String, default: '' },
  toggleColVisibilityDropdown: { type: Function, required: true },
  getDisplayedColumns: { type: Function, required: true },
  showAllColumns: { type: Function, required: true },
  hideAllOptionalColumns: { type: Function, required: true },
  toggleColumnVisible: { type: Function, required: true },
  openQueryForTable: { type: Function, required: true },
  exportDataAs: { type: Function, required: true },
  toggleInsertDropdown: { type: Function, required: true },
  handleCopyInsert: { type: Function, required: true },
  openTableSchemaTab: { type: Function, required: true },
})

function getColumnComment(col) {
  if (!props.currentTab || !col) return ''
  if (props.currentTab.columnComments && props.currentTab.columnComments[col]) {
    return props.currentTab.columnComments[col]
  }
  if (props.currentTab.schema && Array.isArray(props.currentTab.schema.columns)) {
    const colInfo = props.currentTab.schema.columns.find((c) => c.name === col || c.Name === col)
    if (colInfo && (colInfo.comment || colInfo.Comment)) {
      return colInfo.comment || colInfo.Comment
    }
  }
  return ''
}

function getColumnTooltip(col) {
  const comment = getColumnComment(col)
  return comment ? `${col} (${comment})` : col
}

const filteredColumns = computed(() => {
  if (!props.currentTab?.columns) return []
  const q = colVisibilityFilterText.value.trim().toLowerCase()
  if (!q) return props.currentTab.columns
  return props.currentTab.columns.filter((col) => {
    if (col.toLowerCase().includes(q)) return true
    const comment = getColumnComment(col)
    return comment && comment.toLowerCase().includes(q)
  })
})

function handleToolbarWheel(e) {
  const el = e.currentTarget
  if (!el) return
  if (e.deltaY !== 0) {
    el.scrollLeft += e.deltaY
  }
}
</script>

<template>
  <div class="pane-toolbar" @wheel.passive="handleToolbarWheel">
    <div class="tool-group">
      <button class="tb-btn" title="刷新数据" type="button" @click="fetchTableData(currentTab)">
        <IconBase name="refresh" :size="13" />
        <span>刷新</span>
      </button>
      <button class="tb-btn primary" title="在列表底部插入新行" type="button" @click="addNewDraftRow(currentTab)">
        <IconBase name="plus" :size="13" />
        <span>新增行</span>
      </button>
      <button
        v-if="getPendingChangeCount(currentTab) > 0"
        class="tb-btn success commit-btn"
        :title="`提交 ${getPendingChangeCount(currentTab)} 处未保存的变更到数据库`"
        :disabled="currentTab.loading"
        type="button"
        @click="submitAllChanges(currentTab)"
      >
        <IconBase name="save" :size="13" />
        <span>提交变更 ({{ getPendingChangeCount(currentTab) }})</span>
      </button>
      <button
        v-if="getPendingChangeCount(currentTab) > 0"
        class="tb-btn rollback-btn"
        title="放弃所有未保存修改与草稿行"
        :disabled="currentTab.loading"
        type="button"
        @click="discardAllChanges(currentTab)"
      >
        <IconBase name="undo" :size="13" />
        <span>放弃更改</span>
      </button>
      <button
        class="tb-btn"
        :disabled="!currentTab.selectedRows.length"
        title="复制选中的多行数据 (支持 Shift 连续多选，或直接使用快捷键 Ctrl+C)"
        type="button"
        @click="copySelectedRowsData(currentTab)"
      >
        <IconBase name="copy" :size="13" />
        <span>复制行 ({{ currentTab.selectedRows.length }})</span>
      </button>
      <button
        class="tb-btn danger"
        :disabled="!currentTab.selectedRows.length"
        title="删除选中行"
        type="button"
        @click="openDeleteRowsModal(currentTab)"
      >
        <IconBase name="trash" :size="13" />
        <span>删除 ({{ currentTab.selectedRows.length }})</span>
      </button>
    </div>

    <span class="tb-divider"></span>

    <!-- 组 2：数据筛选与显示设置 (WHERE + 显示列) -->
    <div class="tool-group">
      <!-- WHERE 筛选器子组件 -->
      <TableWhereFilter
        :current-tab="currentTab"
        :get-active-filter-count="getActiveFilterCount"
        :toggle-filter-popover="toggleFilterPopover"
        :clear-filter="clearFilter"
        :on-rule-column-change="onRuleColumnChange"
        :is-time-field="isTimeField"
        :toggle-rule-date-component="toggleRuleDateComponent"
        :toggle-rule-date-precision="toggleRuleDatePrecision"
        :apply-filter-rules="applyFilterRules"
        :toggle-rule-enabled="toggleRuleEnabled"
        :remove-filter-rule="removeFilterRule"
        :add-filter-rule="addFilterRule"
        :reset-filter-rules="resetFilterRules"
      />

      <!-- 列显示/隐藏筛选下拉卡片 -->
      <div class="col-visibility-wrap">
        <button
          class="tb-btn"
          :class="{ active: isColVisibilityOpen || activeColVisibilityTabId === currentTab.id }"
          :title="`设置列显示状态 (当前显示 ${getDisplayedColumns(currentTab).length}/${currentTab.columns.length} 列)`"
          type="button"
          @click.stop="handleToggleColVisibility"
        >
          <IconBase name="eye" :size="13" />
          <span>显示列 ({{ getDisplayedColumns(currentTab).length }}/{{ currentTab.columns.length }})</span>
          <span class="dropdown-caret">▾</span>
        </button>
        <div
          v-if="isColVisibilityOpen || activeColVisibilityTabId === currentTab.id"
          class="col-visibility-popover"
          @click.stop
        >
          <div class="col-vis-header">
            <span class="col-vis-title">自定义显示列</span>
            <div class="col-vis-quick-actions">
              <button class="col-vis-text-btn" type="button" @click="showAllColumns(currentTab)">全选</button>
              <span class="sep">|</span>
              <button class="col-vis-text-btn" type="button" @click="hideAllOptionalColumns(currentTab)">仅主键/核心</button>
            </div>
          </div>
          <div class="col-vis-search">
            <input
              v-model="colVisibilityFilterText"
              type="text"
              class="col-vis-search-input"
              placeholder="搜索字段名或列说明..."
            />
          </div>
          <div class="col-vis-list">
            <label
              v-for="col in filteredColumns"
              :key="col"
              class="col-vis-item"
              :class="{ 'is-pk': currentTab.primaryKeys.includes(col) }"
              :title="getColumnTooltip(col)"
            >
              <input
                type="checkbox"
                :checked="!currentTab.hiddenColumns?.includes(col)"
                :disabled="currentTab.primaryKeys.includes(col)"
                @change="toggleColumnVisible(currentTab, col)"
              />
              <IconBase v-if="currentTab.primaryKeys.includes(col)" name="key" :size="11" class="pk-icon" title="主键列默认常显" />
              <span class="col-name">{{ col }}</span>
              <span
                v-if="getColumnComment(col)"
                class="col-comment"
                :title="getColumnComment(col)"
              >
                {{ getColumnComment(col) }}
              </span>
            </label>
          </div>
        </div>
      </div>
    </div>

    <span class="tb-divider"></span>

    <!-- 组 3：高级操作、查询与导出 -->
    <div class="tool-group">
      <!-- 新建查询 (带筛选条件) -->
      <button
        class="tb-btn query-btn"
        :title="currentTab.filter ? `基于当前表与筛选条件 (${currentTab.filter}) 打开新建查询` : '基于当前表打开新建 SQL 查询'"
        type="button"
        @click="openQueryForTable(currentTab)"
      >
        <IconBase name="lightning" :size="13" />
        <span>新建查询</span>
      </button>

      <!-- 导出与复制 -->
      <button
        class="tb-btn"
        :title="currentTab.selectedRows?.length ? `导出选中的 ${currentTab.selectedRows.length} 条数据为 CSV` : '导出当前页全部数据为 CSV'"
        type="button"
        @click="exportDataAs(currentTab, 'csv')"
      >
        <IconBase name="download" :size="13" />
        <span>导出 CSV{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
      </button>
      <button
        class="tb-btn"
        :title="currentTab.selectedRows?.length ? `导出选中的 ${currentTab.selectedRows.length} 条数据为 JSON 文件` : '导出当前页全部数据为 JSON 文件'"
        type="button"
        @click="exportDataAs(currentTab, 'json')"
      >
        <IconBase name="file" :size="13" />
        <span>导出 JSON{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
      </button>

      <!-- 复制 INSERT 下拉菜单 -->
      <div class="insert-dropdown-wrap">
        <button
          class="tb-btn insert-dropdown-trigger"
          :title="currentTab.selectedRows?.length ? `复制选中的 ${currentTab.selectedRows.length} 条记录 INSERT 语句` : '复制当前页全部数据 INSERT 语句'"
          type="button"
          @click.stop="toggleInsertDropdown(currentTab)"
        >
          <IconBase name="copy" :size="13" />
          <span>复制 INSERT{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
          <span class="dropdown-caret">▾</span>
        </button>
        <div
          v-if="activeInsertDropdownTabId === currentTab.id"
          class="insert-dropdown-menu"
          @click.stop
        >
          <button class="dropdown-item" type="button" @click="handleCopyInsert(currentTab, true)">
            <IconBase name="key" :size="13" class="item-icon" />
            <div class="item-text">
              <span class="item-title">含主键 (完整备份)</span>
              <span class="item-desc">包含所有字段与主键值，适用于备份或克隆</span>
            </div>
          </button>
          <button class="dropdown-item" type="button" @click="handleCopyInsert(currentTab, false)">
            <IconBase name="lightning" :size="13" class="item-icon" />
            <div class="item-text">
              <span class="item-title">不含主键 (供自增插入)</span>
              <span class="item-desc">自动排除主键列，插入时由数据库自增生成</span>
            </div>
          </button>
        </div>
      </div>

      <!-- 表结构切换入口 -->
      <button
        class="tb-btn secondary"
        title="查看此表结构"
        type="button"
        @click="openTableSchemaTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, currentTab.table)"
      >
        <IconBase name="table" :size="13" />
        <span>表结构</span>
      </button>
    </div>
  </div>
</template>
