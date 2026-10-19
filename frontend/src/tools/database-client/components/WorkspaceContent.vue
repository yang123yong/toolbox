<!-- 工作区多标签页内容切换总装组件：根据当前激活 Tab 类型智能分发渲染概览、数据表格、表结构、表设计器与 SQL 控制台 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import TabDbOverview from './tabs/TabDbOverview.vue'
import TabTableData from './tabs/TabTableData.vue'
import TabTableSchema from './tabs/TabTableSchema.vue'
import TabTableDesign from './tabs/TabTableDesign.vue'
import TabSqlConsole from './tabs/TabSqlConsole.vue'

defineProps({
  currentTab: { type: Object, default: null },
  getConnState: { type: Function, required: true },
  getConnectionById: { type: Function, required: true },
  refreshDatabaseTables: { type: Function, required: true },
  openTableDataTab: { type: Function, required: true },
  openTableSchemaTab: { type: Function, required: true },
  openTableDesignTab: { type: Function, required: true },
  openTableContextMenu: { type: Function, required: true },
  openExecSqlScriptModal: { type: Function, required: true },
  openExportDatabaseSqlModal: { type: Function, required: true },
  openNewTableDesignTab: { type: Function, required: true },
  openSqlConsoleTab: { type: Function, required: true },

  // TableData props
  fetchTableData: { type: Function, required: true },
  addNewDraftRow: { type: Function, required: true },
  removeDraftRow: { type: Function, required: true },
  getPendingChangeCount: { type: Function, required: true },
  submitAllChanges: { type: Function, required: true },
  discardAllChanges: { type: Function, required: true },
  copySelectedRowsData: { type: Function, required: true },
  openDeleteRowsModal: { type: Function, required: true },
  toggleFilterPopover: { type: Function, required: true },
  getActiveFilterCount: { type: Function, required: true },
  clearFilter: { type: Function, required: true },
  isTimeField: { type: Function, required: true },
  inlineEditing: { type: Object, required: true },
  tableColWidths: { type: Object, required: true },
  activeColVisibilityTabId: { type: String, default: '' },
  activeInsertDropdownTabId: { type: String, default: '' },
  onRuleColumnChange: { type: Function, required: true },
  applyFilterRules: { type: Function, required: true },
  toggleRuleDateComponent: { type: Function, required: true },
  toggleRuleDatePrecision: { type: Function, required: true },
  toggleRuleEnabled: { type: Function, required: true },
  removeFilterRule: { type: Function, required: true },
  addFilterRule: { type: Function, required: true },
  resetFilterRules: { type: Function, required: true },
  toggleColVisibilityDropdown: { type: Function, required: true },
  getDisplayedColumns: { type: Function, required: true },
  showAllColumns: { type: Function, required: true },
  hideAllOptionalColumns: { type: Function, required: true },
  toggleColumnVisible: { type: Function, required: true },
  startColResize: { type: Function, required: true },
  resetColWidth: { type: Function, required: true },
  openQueryForTable: { type: Function, required: true },
  exportDataAs: { type: Function, required: true },
  toggleInsertDropdown: { type: Function, required: true },
  handleCopyInsert: { type: Function, required: true },
  handleSort: { type: Function, required: true },
  handleRowClick: { type: Function, required: true },
  handleRowCheckboxClick: { type: Function, required: true },
  handleRowContextMenu: { type: Function, required: true },
  startCellEdit: { type: Function, required: true },
  finishCellEdit: { type: Function, required: true },
  getCellDisplayVal: { type: Function, required: true },
  isCellDirty: { type: Function, required: true },
  openCellDetailModal: { type: Function, required: true },
  handlePageSizeChange: { type: Function, required: true },
  handlePageChange: { type: Function, required: true },

  // TableDesign props
  addDesignColumn: { type: Function, required: true },
  removeDesignColumn: { type: Function, required: true },
  moveDesignColumnUp: { type: Function, required: true },
  moveDesignColumnDown: { type: Function, required: true },
  addDesignIndex: { type: Function, required: true },
  removeDesignIndex: { type: Function, required: true },
  toggleIndexColumnSelection: { type: Function, required: true },
  handleSaveDesignTab: { type: Function, required: true },
  onDesignColumnNameChange: { type: Function, required: true },
  onDesignColTypeChange: { type: Function, required: true },
  handleDesignColPkChange: { type: Function, required: true },
  onDesignAutoIncChange: { type: Function, required: true },
  onDesignCharsetChange: { type: Function, required: true },
  refreshDesignModalSql: { type: Function, required: true },
  confirmExecuteDesignSql: { type: Function, required: true },

  // SqlConsole props
  executeSql: { type: Function, required: true },
  prettifySql: { type: Function, required: true },
  insertTemplate: { type: Function, required: true },
  updateSelectedSql: { type: Function, required: true },
  handleSqlKeydown: { type: Function, required: true },
  exportQueryResult: { type: Function, required: true },
  sqlEditorRefs: { type: Object, required: true },
  showSqlHistoryDrawer: { type: Boolean, default: false },
  globalSqlHistory: { type: Array, required: true },
  activeQueryResultInsertDropdownTabId: { type: String, default: '' },
  toggleQueryResultInsertDropdown: { type: Function, required: true },
  handleCopyQueryResultInsert: { type: Function, required: true },
  getExplainDiagnostic: { type: Function, required: true },
  openExplainGuide: { type: Function, required: true },

  copy: { type: Function, required: true },
  showToast: { type: Function, required: true },
})

const emit = defineEmits([
  'open-history',
  'toggle-history',
])
</script>

<template>
  <div class="tabs-content">
    <!-- 场景 0：无打开的 Tab 时的欢迎空状态 -->
    <div v-if="!currentTab" class="empty-workspace">
      <div class="empty-icon">
        <IconBase name="database" :size="48" />
      </div>
      <h3>欢迎使用 Toolbox 数据库工作台</h3>
      <p>请在左侧连接列表中选择一个表浏览数据，或点击上方「新建查询」执行 SQL 脚本。</p>
    </div>

    <!-- 场景 0.5：数据库概览 Tab -->
    <TabDbOverview
      v-else-if="currentTab.type === 'db-overview'"
      :current-tab="currentTab"
      :get-conn-state="getConnState"
      :get-connection-by-id="getConnectionById"
      :refresh-db-overview-tables="refreshDatabaseTables"
      :open-table-data-tab="openTableDataTab"
      :open-table-schema-tab="openTableSchemaTab"
      :open-table-design-tab="openTableDesignTab"
      :open-table-context-menu="openTableContextMenu"
      :open-exec-sql-script-modal="openExecSqlScriptModal"
      :open-export-database-sql-modal="openExportDatabaseSqlModal"
      :open-new-table-design-tab="openNewTableDesignTab"
      :open-sql-console-tab="openSqlConsoleTab"
    />

    <!-- 场景 1：数据浏览与操作 Tab -->
    <TabTableData
      v-else-if="currentTab.type === 'table-data'"
      :current-tab="currentTab"
      :get-connection-by-id="getConnectionById"
      :fetch-table-data="fetchTableData"
      :add-new-draft-row="addNewDraftRow"
      :remove-draft-row="removeDraftRow"
      :get-pending-change-count="getPendingChangeCount"
      :submit-all-changes="submitAllChanges"
      :discard-all-changes="discardAllChanges"
      :copy-selected-rows-data="copySelectedRowsData"
      :open-delete-rows-modal="openDeleteRowsModal"
      :toggle-filter-popover="toggleFilterPopover"
      :get-active-filter-count="getActiveFilterCount"
      :clear-filter="clearFilter"
      :is-time-field="isTimeField"
      :inline-editing="inlineEditing"
      :table-col-widths="tableColWidths"
      :active-col-visibility-tab-id="activeColVisibilityTabId"
      :active-insert-dropdown-tab-id="activeInsertDropdownTabId"
      :on-rule-column-change="onRuleColumnChange"
      :apply-filter-rules="applyFilterRules"
      :toggle-rule-date-component="toggleRuleDateComponent"
      :toggle-rule-date-precision="toggleRuleDatePrecision"
      :toggle-rule-enabled="toggleRuleEnabled"
      :remove-filter-rule="removeFilterRule"
      :add-filter-rule="addFilterRule"
      :reset-filter-rules="resetFilterRules"
      :toggle-col-visibility-dropdown="toggleColVisibilityDropdown"
      :get-displayed-columns="getDisplayedColumns"
      :show-all-columns="showAllColumns"
      :hide-all-optional-columns="hideAllOptionalColumns"
      :toggle-column-visible="toggleColumnVisible"
      :start-col-resize="startColResize"
      :reset-col-width="resetColWidth"
      :open-query-for-table="openQueryForTable"
      :export-data-as="exportDataAs"
      :toggle-insert-dropdown="toggleInsertDropdown"
      :handle-copy-insert="handleCopyInsert"
      :open-table-schema-tab="openTableSchemaTab"
      :handle-sort="handleSort"
      :handle-row-click="handleRowClick"
      :handle-row-checkbox-click="handleRowCheckboxClick"
      :open-row-context-menu="handleRowContextMenu"
      :start-cell-edit="startCellEdit"
      :finish-cell-edit="finishCellEdit"
      :save-cell-edit="(tab) => finishCellEdit(tab, true)"
      :submit-insert-row="submitAllChanges"
      :get-cell-display-val="getCellDisplayVal"
      :is-cell-dirty="isCellDirty"
      :open-cell-detail-modal="openCellDetailModal"
      :handle-page-size-change="handlePageSizeChange"
      :handle-page-change="handlePageChange"
    />

    <!-- 场景 2：表结构与 DDL Tab -->
    <TabTableSchema
      v-else-if="currentTab.type === 'table-schema'"
      :current-tab="currentTab"
      :copy="copy"
      :show-toast="showToast"
    />

    <!-- 场景 2.5：表结构与索引设计器 Tab -->
    <TabTableDesign
      v-else-if="currentTab.type === 'table-design'"
      :current-tab="currentTab"
      :add-design-column="addDesignColumn"
      :remove-design-column="removeDesignColumn"
      :move-design-column-up="moveDesignColumnUp"
      :move-design-column-down="moveDesignColumnDown"
      :add-design-index="addDesignIndex"
      :remove-design-index="removeDesignIndex"
      :toggle-index-column-selection="toggleIndexColumnSelection"
      :handle-save-design-tab="handleSaveDesignTab"
      :on-design-column-name-change="onDesignColumnNameChange"
      :on-design-col-type-change="onDesignColTypeChange"
      :handle-design-col-pk-change="handleDesignColPkChange"
      :on-design-auto-inc-change="onDesignAutoIncChange"
      :on-design-charset-change="onDesignCharsetChange"
      :refresh-design-modal-sql="refreshDesignModalSql"
      :confirm-execute-design-sql="confirmExecuteDesignSql"
      :copy="copy"
      :show-toast="showToast"
    />

    <!-- 场景 3：SQL 查询控制台 Tab -->
    <TabSqlConsole
      v-else-if="currentTab.type === 'sql-console'"
      :current-tab="currentTab"
      :get-connection-by-id="getConnectionById"
      :execute-sql="executeSql"
      :prettify-sql="prettifySql"
      :open-exec-sql-script-modal="openExecSqlScriptModal"
      :insert-template="insertTemplate"
      :update-selected-sql="updateSelectedSql"
      :handle-sql-keydown="handleSqlKeydown"
      :export-query-result="exportQueryResult"
      :sql-editor-refs="sqlEditorRefs"
      :show-sql-history-drawer="showSqlHistoryDrawer"
      :global-sql-history="globalSqlHistory"
      :active-query-result-insert-dropdown-tab-id="activeQueryResultInsertDropdownTabId"
      :toggle-query-result-insert-dropdown="toggleQueryResultInsertDropdown"
      :handle-copy-query-result-insert="handleCopyQueryResultInsert"
      :get-explain-diagnostic="getExplainDiagnostic"
      :open-explain-guide="openExplainGuide"
      :copy="copy"
      :show-toast="showToast"
      @open-history="emit('open-history')"
      @toggle-history="emit('toggle-history')"
    />
  </div>
</template>
