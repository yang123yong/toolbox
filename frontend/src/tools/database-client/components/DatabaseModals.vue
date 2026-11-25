<!-- 数据库客户端弹窗与浮层总装组件：编排连接配置、表级变更、右键快捷菜单、SQL导出运行与解释指南等全局弹窗 -->
<script setup>
import { ref } from 'vue'
import ConnectionModal from './modals/ConnectionModal.vue'
import TableActionModals from './modals/TableActionModals.vue'
import ContextMenuTeleports from './menus/ContextMenuTeleports.vue'
import ExportSqlModal from './modals/ExportSqlModal.vue'
import ExecSqlScriptModal from './modals/ExecSqlScriptModal.vue'
import CellDetailModal from './modals/CellDetailModal.vue'
import ExplainGuideModal from './modals/ExplainGuideModal.vue'

defineProps({
  silentRun: { type: Function, required: true },
  showToast: { type: Function, required: true },
  copy: { type: Function, required: true },
  getConnState: { type: Function, required: true },
  refreshDatabaseTables: { type: Function, required: true },

  // TableActionModals props
  renameModal: { type: Object, required: true },
  copyModal: { type: Object, required: true },
  truncateModal: { type: Object, required: true },
  dropModal: { type: Object, required: true },
  deleteRowModal: { type: Object, required: true },
  deleteConnModal: { type: Object, required: true },
  discardChangesModal: { type: Object, required: true },
  createDbModal: { type: Object, required: true },
  dropDbModal: { type: Object, required: true },
  onCharsetChange: { type: Function, required: true },
  submitRenameTable: { type: Function, required: true },
  submitCopyTable: { type: Function, required: true },
  submitTruncateTable: { type: Function, required: true },
  submitDropTable: { type: Function, required: true },
  confirmDeleteRows: { type: Function, required: true },
  confirmDeleteConn: { type: Function, required: true },
  confirmDiscardChanges: { type: Function, required: true },
  submitCreateDb: { type: Function, required: true },
  submitDropDatabase: { type: Function, required: true },

  // ContextMenuTeleports props
  contextMenu: { type: Object, required: true },
  rowContextMenu: { type: Object, required: true },
  dbContextMenu: { type: Object, required: true },
  showSqlHistoryDrawer: { type: Boolean, default: false },
  globalSqlHistory: { type: Array, required: true },
  sqlHistoryKeyword: { type: String, default: '' },
  filteredSqlHistory: { type: Array, required: true },
  copyTableNameFromMenu: { type: Function, required: true },
  refreshDatabaseFromTableMenu: { type: Function, default: () => {} },
  collapseDatabaseFromTableMenu: { type: Function, default: () => {} },
  openDesignTabFromMenu: { type: Function, required: true },
  openRenameModalFromMenu: { type: Function, required: true },
  openCopyModalFromMenu: { type: Function, required: true },
  openExportSqlModalFromMenu: { type: Function, required: true },
  openTruncateModalFromMenu: { type: Function, required: true },
  openDropModalFromMenu: { type: Function, required: true },
  openCellDetailFromMenu: { type: Function, required: true },
  setCellNullFromMenu: { type: Function, required: true },
  setCellEmptyStrFromMenu: { type: Function, required: true },
  setCellBitValFromMenu: { type: Function, default: () => {} },
  setCellRangeNullFromMenu: { type: Function, default: () => {} },
  setCellRangeEmptyStrFromMenu: { type: Function, default: () => {} },
  copyRowCellValue: { type: Function, required: true },
  copyCellRangeFromMenu: { type: Function, default: () => {} },
  pasteToCellRangeFromMenu: { type: Function, default: () => {} },
  copyRowColumnName: { type: Function, required: true },
  copySingleRowInsert: { type: Function, required: true },
  copyRowUpdate: { type: Function, required: true },
  deleteRowFromContextMenu: { type: Function, required: true },
  clearSqlHistory: { type: Function, required: true },
  applySqlHistory: { type: Function, required: true },
  removeSqlHistoryItem: { type: Function, required: true },
  copyDatabaseNameFromMenu: { type: Function, required: true },
  refreshDatabaseFromMenu: { type: Function, required: true },
  toggleDatabaseExpandFromMenu: { type: Function, default: () => {} },
  collapseAllDatabasesFromMenu: { type: Function, default: () => {} },
  closeDbContextMenu: { type: Function, required: true },
  openSqlConsoleTab: { type: Function, required: true },
  openExecSqlScriptModal: { type: Function, required: true },
  openExportDatabaseSqlModal: { type: Function, required: true },
  openNewTableDesignTab: { type: Function, required: true },
  openDropDbModalFromMenu: { type: Function, required: true },
  tabContextMenu: { type: Object, default: () => ({ visible: false }) },
  closeCurrentTabFromMenu: { type: Function, required: true },
  closeOtherTabsFromMenu: { type: Function, required: true },
  closeTabsToRightFromMenu: { type: Function, required: true },
  closeAllTabsFromMenu: { type: Function, required: true },
})

const emit = defineEmits([
  'save-connection',
  'exec-sql-success',
  'save-cell-detail',
  'update:showSqlHistoryDrawer',
  'update:sqlHistoryKeyword',
])

const connModalRef = ref(null)
const exportSqlModalRef = ref(null)
const execSqlScriptModalRef = ref(null)
const cellDetailModalRef = ref(null)
const explainGuideModalRef = ref(null)

defineExpose({
  connModalRef,
  exportSqlModalRef,
  execSqlScriptModalRef,
  cellDetailModalRef,
  explainGuideModalRef,
})
</script>

<template>
  <div class="database-modals-bundle">
    <!-- 连接配置模态框 -->
    <ConnectionModal
      ref="connModalRef"
      :silent-run="silentRun"
      :show-toast="showToast"
      @save="emit('save-connection', $event)"
    />

    <!-- 表动作与安全确认弹窗集合 -->
    <TableActionModals
      :rename-modal="renameModal"
      :copy-modal="copyModal"
      :truncate-modal="truncateModal"
      :drop-modal="dropModal"
      :delete-row-modal="deleteRowModal"
      :delete-conn-modal="deleteConnModal"
      :discard-changes-modal="discardChangesModal"
      :create-db-modal="createDbModal"
      :drop-db-modal="dropDbModal"
      :on-charset-change="onCharsetChange"
      :submit-rename-table="submitRenameTable"
      :submit-copy-table="submitCopyTable"
      :submit-truncate-table="submitTruncateTable"
      :submit-drop-table="submitDropTable"
      :confirm-delete-rows="confirmDeleteRows"
      :confirm-delete-conn="confirmDeleteConn"
      :confirm-discard-changes="confirmDiscardChanges"
      :submit-create-db="submitCreateDb"
      :submit-drop-database="submitDropDatabase"
    />

    <!-- 右键快捷菜单与历史记录抽屉 Teleport 集合 -->
    <ContextMenuTeleports
      :context-menu="contextMenu"
      :row-context-menu="rowContextMenu"
      :db-context-menu="dbContextMenu"
      :show-sql-history-drawer="showSqlHistoryDrawer"
      :global-sql-history="globalSqlHistory"
      :sql-history-keyword="sqlHistoryKeyword"
      :filtered-sql-history="filteredSqlHistory"
      :copy-table-name-from-menu="copyTableNameFromMenu"
      :refresh-database-from-table-menu="refreshDatabaseFromTableMenu"
      :collapse-database-from-table-menu="collapseDatabaseFromTableMenu"
      :open-design-tab-from-menu="openDesignTabFromMenu"
      :open-rename-modal-from-menu="openRenameModalFromMenu"
      :open-copy-modal-from-menu="openCopyModalFromMenu"
      :open-export-sql-modal-from-menu="openExportSqlModalFromMenu"
      :open-truncate-modal-from-menu="openTruncateModalFromMenu"
      :open-drop-modal-from-menu="openDropModalFromMenu"
      :open-cell-detail-from-menu="openCellDetailFromMenu"
      :set-cell-null-from-menu="setCellNullFromMenu"
      :set-cell-empty-str-from-menu="setCellEmptyStrFromMenu"
      :set-cell-bit-val-from-menu="setCellBitValFromMenu"
      :set-cell-range-null-from-menu="setCellRangeNullFromMenu"
      :set-cell-range-empty-str-from-menu="setCellRangeEmptyStrFromMenu"
      :copy-row-cell-value="copyRowCellValue"
      :copy-cell-range-from-menu="copyCellRangeFromMenu"
      :paste-to-cell-range-from-menu="pasteToCellRangeFromMenu"
      :copy-row-column-name="copyRowColumnName"
      :copy-single-row-insert="copySingleRowInsert"
      :copy-row-update="copyRowUpdate"
      :delete-row-from-context-menu="deleteRowFromContextMenu"
      :clear-sql-history="clearSqlHistory"
      :apply-sql-history="applySqlHistory"
      :remove-sql-history-item="removeSqlHistoryItem"
      :copy="copy"
      :show-toast="showToast"
      :copy-database-name-from-menu="copyDatabaseNameFromMenu"
      :refresh-database-from-menu="refreshDatabaseFromMenu"
      :toggle-database-expand-from-menu="toggleDatabaseExpandFromMenu"
      :collapse-all-databases-from-menu="collapseAllDatabasesFromMenu"
      :close-db-context-menu="closeDbContextMenu"
      :open-sql-console-tab="openSqlConsoleTab"
      :open-exec-sql-script-modal="openExecSqlScriptModal"
      :open-export-database-sql-modal="openExportDatabaseSqlModal"
      :open-new-table-design-tab="openNewTableDesignTab"
      :open-drop-db-modal-from-menu="openDropDbModalFromMenu"
      :tab-context-menu="tabContextMenu"
      :close-current-tab-from-menu="closeCurrentTabFromMenu"
      :close-other-tabs-from-menu="closeOtherTabsFromMenu"
      :close-tabs-to-right-from-menu="closeTabsToRightFromMenu"
      :close-all-tabs-from-menu="closeAllTabsFromMenu"
      @update:show-sql-history-drawer="emit('update:showSqlHistoryDrawer', $event)"
      @update:sql-history-keyword="emit('update:sqlHistoryKeyword', $event)"
    />

    <!-- 导出 SQL 脚本弹窗 -->
    <ExportSqlModal
      ref="exportSqlModalRef"
      :silent-run="silentRun"
      :get-conn-state="getConnState"
      :load-tables="refreshDatabaseTables"
    />

    <!-- 运行 SQL 脚本弹窗 -->
    <ExecSqlScriptModal
      ref="execSqlScriptModalRef"
      :silent-run="silentRun"
      :show-toast="showToast"
      :load-tables="refreshDatabaseTables"
      @success="emit('exec-sql-success', $event)"
    />

    <!-- 单元格详情查看与编辑模态框 -->
    <CellDetailModal
      ref="cellDetailModalRef"
      :copy="copy"
      :show-toast="showToast"
      @save="emit('save-cell-detail', $event)"
    />

    <!-- EXPLAIN 执行计划解读指南模态框 -->
    <ExplainGuideModal
      ref="explainGuideModalRef"
    />
  </div>
</template>
