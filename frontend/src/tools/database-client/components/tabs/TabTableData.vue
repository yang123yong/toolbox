<!-- 数据表数据浏览标签页总装组件：汇聚工具栏、数据网格、分页统计底栏与就地修改/插入弹窗 -->
<script setup>
import TableDataToolbar from './table-data/TableDataToolbar.vue'
import TableDataGrid from './table-data/TableDataGrid.vue'
import TablePaginationBar from './table-data/TablePaginationBar.vue'
import TableModals from './table-data/TableModals.vue'

defineProps({
  currentTab: { type: Object, required: true },
  getConnectionById: { type: Function, required: true },

  tableColWidths: { type: Object, default: () => ({}) },
  inlineEditing: { type: Object, default: () => ({ tabId: '', rowIdx: -1, col: '', val: '' }) },
  activeColVisibilityTabId: { type: String, default: '' },
  activeInsertDropdownTabId: { type: String, default: '' },
  isTimeField: { type: Function, default: () => false },

  fetchTableData: { type: Function, default: () => {} },
  addNewDraftRow: { type: Function, default: () => {} },
  removeDraftRow: { type: Function, default: () => {} },
  getPendingChangeCount: { type: Function, default: () => 0 },
  submitAllChanges: { type: Function, default: () => {} },
  discardAllChanges: { type: Function, default: () => {} },
  copySelectedRowsData: { type: Function, default: () => {} },
  openDeleteRowsModal: { type: Function, default: () => {} },

  toggleFilterPopover: { type: Function, default: () => {} },
  getActiveFilterCount: { type: Function, default: () => 0 },
  clearFilter: { type: Function, default: () => {} },
  onRuleColumnChange: { type: Function, default: () => {} },
  applyFilterRules: { type: Function, default: () => {} },
  toggleRuleDateComponent: { type: Function, default: () => {} },
  toggleRuleDatePrecision: { type: Function, default: () => {} },
  toggleRuleEnabled: { type: Function, default: () => {} },
  removeFilterRule: { type: Function, default: () => {} },
  addFilterRule: { type: Function, default: () => {} },
  resetFilterRules: { type: Function, default: () => {} },

  toggleColVisibilityDropdown: { type: Function, default: () => {} },
  getDisplayedColumns: { type: Function, default: (tab) => tab?.columns || [] },
  showAllColumns: { type: Function, default: () => {} },
  hideAllOptionalColumns: { type: Function, default: () => {} },
  toggleColumnVisible: { type: Function, default: () => {} },
  startColResize: { type: Function, default: () => {} },
  resetColWidth: { type: Function, default: () => {} },

  openQueryForTable: { type: Function, default: () => {} },
  exportDataAs: { type: Function, default: () => {} },
  toggleInsertDropdown: { type: Function, default: () => {} },
  handleCopyInsert: { type: Function, default: () => {} },
  openTableSchemaTab: { type: Function, default: () => {} },

  handleSort: { type: Function, default: () => {} },
  handleRowClick: { type: Function, default: () => {} },
  handleRowCheckboxClick: { type: Function, default: () => {} },
  openRowContextMenu: { type: Function, default: () => {} },

  startCellEdit: { type: Function, default: () => {} },
  finishCellEdit: { type: Function, default: () => {} },
  saveCellEdit: { type: Function, default: () => {} },
  submitInsertRow: { type: Function, default: () => {} },
  getCellDisplayVal: { type: Function, default: (val) => String(val ?? '') },
  isCellDirty: { type: Function, default: () => false },
  openCellDetailModal: { type: Function, default: () => {} },

  handlePageSizeChange: { type: Function, default: () => {} },
  handlePageChange: { type: Function, default: () => {} },
})
</script>

<template>
  <div style="display: contents;">
    <div class="tab-pane table-data-pane">
      <!-- 1. 顶部数据工具栏 (含 WHERE 筛选器与自定义列) -->
      <TableDataToolbar
        :current-tab="currentTab"
        :fetch-table-data="fetchTableData"
        :add-new-draft-row="addNewDraftRow"
        :get-pending-change-count="getPendingChangeCount"
        :submit-all-changes="submitAllChanges"
        :discard-all-changes="discardAllChanges"
        :copy-selected-rows-data="copySelectedRowsData"
        :open-delete-rows-modal="openDeleteRowsModal"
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
        :active-col-visibility-tab-id="activeColVisibilityTabId"
        :active-insert-dropdown-tab-id="activeInsertDropdownTabId"
        :toggle-col-visibility-dropdown="toggleColVisibilityDropdown"
        :get-displayed-columns="getDisplayedColumns"
        :show-all-columns="showAllColumns"
        :hide-all-optional-columns="hideAllOptionalColumns"
        :toggle-column-visible="toggleColumnVisible"
        :open-query-for-table="openQueryForTable"
        :export-data-as="exportDataAs"
        :toggle-insert-dropdown="toggleInsertDropdown"
        :handle-copy-insert="handleCopyInsert"
        :open-table-schema-tab="openTableSchemaTab"
      />

      <!-- 2. 数据表格网格视口 -->
      <TableDataGrid
        :current-tab="currentTab"
        :get-displayed-columns="getDisplayedColumns"
        :table-col-widths="tableColWidths"
        :inline-editing="inlineEditing"
        :handle-sort="handleSort"
        :start-col-resize="startColResize"
        :reset-col-width="resetColWidth"
        :handle-row-click="handleRowClick"
        :handle-row-checkbox-click="handleRowCheckboxClick"
        :open-row-context-menu="openRowContextMenu"
        :start-cell-edit="startCellEdit"
        :finish-cell-edit="finishCellEdit"
        :get-cell-display-val="getCellDisplayVal"
        :is-cell-dirty="isCellDirty"
        :open-cell-detail-modal="openCellDetailModal"
        :remove-draft-row="removeDraftRow"
        :add-new-draft-row="addNewDraftRow"
      />

      <!-- 3. 分页与统计底栏 -->
      <TablePaginationBar
        :current-tab="currentTab"
        :handle-page-size-change="handlePageSizeChange"
        :handle-page-change="handlePageChange"
      />
    </div>

    <!-- 4. 单元格修改与插入新行弹窗 -->
    <TableModals
      :current-tab="currentTab"
      :save-cell-edit="saveCellEdit"
      :submit-insert-row="submitInsertRow"
    />
  </div>
</template>
