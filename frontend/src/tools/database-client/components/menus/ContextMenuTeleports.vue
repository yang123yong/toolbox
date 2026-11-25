<!-- 右键快捷菜单与抽屉浮层总装组件：编排表右键、数据行右键、数据库节点右键、标签页右键与 SQL 执行历史抽屉 -->
<script setup>
import TableContextMenu from './TableContextMenu.vue'
import RowContextMenu from './RowContextMenu.vue'
import DbContextMenu from './DbContextMenu.vue'
import TabContextMenu from './TabContextMenu.vue'
import SqlHistoryDrawer from './SqlHistoryDrawer.vue'

defineProps({
  contextMenu: {
    type: Object,
    required: true,
  },
  rowContextMenu: {
    type: Object,
    required: true,
  },
  dbContextMenu: {
    type: Object,
    required: true,
  },
  showSqlHistoryDrawer: {
    type: Boolean,
    default: false,
  },
  globalSqlHistory: {
    type: Array,
    required: true,
  },
  sqlHistoryKeyword: {
    type: String,
    default: '',
  },
  filteredSqlHistory: {
    type: Array,
    required: true,
  },
  copyTableNameFromMenu: {
    type: Function,
    required: true,
  },
  refreshDatabaseFromTableMenu: {
    type: Function,
    default: () => {},
  },
  collapseDatabaseFromTableMenu: {
    type: Function,
    default: () => {},
  },
  openDesignTabFromMenu: {
    type: Function,
    required: true,
  },
  openRenameModalFromMenu: {
    type: Function,
    required: true,
  },
  openCopyModalFromMenu: {
    type: Function,
    required: true,
  },
  openExportSqlModalFromMenu: {
    type: Function,
    required: true,
  },
  openTruncateModalFromMenu: {
    type: Function,
    required: true,
  },
  openDropModalFromMenu: {
    type: Function,
    required: true,
  },
  openCellDetailFromMenu: {
    type: Function,
    required: true,
  },
  setCellNullFromMenu: {
    type: Function,
    required: true,
  },
  setCellEmptyStrFromMenu: {
    type: Function,
    required: true,
  },
  setCellBitValFromMenu: {
    type: Function,
    default: () => {},
  },
  setCellRangeNullFromMenu: {
    type: Function,
    default: () => {},
  },
  setCellRangeEmptyStrFromMenu: {
    type: Function,
    default: () => {},
  },
  copyRowCellValue: {
    type: Function,
    required: true,
  },
  copyCellRangeFromMenu: {
    type: Function,
    default: () => {},
  },
  pasteToCellRangeFromMenu: {
    type: Function,
    default: () => {},
  },
  copyRowColumnName: {
    type: Function,
    required: true,
  },
  copySingleRowInsert: {
    type: Function,
    required: true,
  },
  copyRowUpdate: {
    type: Function,
    required: true,
  },
  deleteRowFromContextMenu: {
    type: Function,
    required: true,
  },
  clearSqlHistory: {
    type: Function,
    required: true,
  },
  applySqlHistory: {
    type: Function,
    required: true,
  },
  removeSqlHistoryItem: {
    type: Function,
    required: true,
  },
  copy: {
    type: Function,
    required: true,
  },
  showToast: {
    type: Function,
    required: true,
  },
  copyDatabaseNameFromMenu: {
    type: Function,
    required: true,
  },
  refreshDatabaseFromMenu: {
    type: Function,
    required: true,
  },
  toggleDatabaseExpandFromMenu: {
    type: Function,
    default: () => {},
  },
  collapseAllDatabasesFromMenu: {
    type: Function,
    default: () => {},
  },
  closeDbContextMenu: {
    type: Function,
    required: true,
  },
  openSqlConsoleTab: {
    type: Function,
    required: true,
  },
  openExecSqlScriptModal: {
    type: Function,
    required: true,
  },
  openExportDatabaseSqlModal: {
    type: Function,
    required: true,
  },
  openNewTableDesignTab: {
    type: Function,
    required: true,
  },
  openDropDbModalFromMenu: {
    type: Function,
    required: true,
  },
  tabContextMenu: {
    type: Object,
    default: () => ({ visible: false }),
  },
  closeCurrentTabFromMenu: {
    type: Function,
    required: true,
  },
  closeOtherTabsFromMenu: {
    type: Function,
    required: true,
  },
  closeTabsToRightFromMenu: {
    type: Function,
    required: true,
  },
  closeAllTabsFromMenu: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:showSqlHistoryDrawer',
  'update:sqlHistoryKeyword',
])
</script>

<template>
  <div class="context-menus-container">
    <!-- 1. 表右键快捷操作菜单 -->
    <TableContextMenu
      :context-menu="contextMenu"
      @copy-table-name="copyTableNameFromMenu"
      @refresh-database="refreshDatabaseFromTableMenu"
      @collapse-database="collapseDatabaseFromTableMenu"
      @open-design-tab="openDesignTabFromMenu"
      @open-rename-modal="openRenameModalFromMenu"
      @open-copy-modal="openCopyModalFromMenu"
      @open-export-sql-modal="openExportSqlModalFromMenu"
      @open-truncate-modal="openTruncateModalFromMenu"
      @open-drop-modal="openDropModalFromMenu"
    />

    <!-- 2. 数据行右键快捷操作菜单 -->
    <RowContextMenu
      :row-context-menu="rowContextMenu"
      @open-cell-detail="openCellDetailFromMenu"
      @set-cell-null="setCellNullFromMenu"
      @set-cell-empty-str="setCellEmptyStrFromMenu"
      @set-cell-bit-val="setCellBitValFromMenu"
      @set-range-null="setCellRangeNullFromMenu"
      @set-range-empty-str="setCellRangeEmptyStrFromMenu"
      @copy-cell-value="copyRowCellValue"
      @copy-cell-range="copyCellRangeFromMenu"
      @paste-cell-range="pasteToCellRangeFromMenu"
      @copy-column-name="copyRowColumnName"
      @copy-single-row-insert="(keepPk) => copySingleRowInsert(keepPk)"
      @copy-row-update="copyRowUpdate"
      @delete-row="deleteRowFromContextMenu"
    />

    <!-- 3. 数据库节点右键快捷操作菜单 -->
    <DbContextMenu
      :db-context-menu="dbContextMenu"
      @copy-database-name="copyDatabaseNameFromMenu"
      @refresh-database="refreshDatabaseFromMenu"
      @toggle-database-expand="toggleDatabaseExpandFromMenu"
      @collapse-all-databases="collapseAllDatabasesFromMenu"
      @open-sql-console="() => { closeDbContextMenu(); openSqlConsoleTab(dbContextMenu.conn, dbContextMenu.database); }"
      @open-exec-sql-script="() => { closeDbContextMenu(); openExecSqlScriptModal(dbContextMenu.conn, dbContextMenu.database); }"
      @open-export-database-sql="() => { closeDbContextMenu(); openExportDatabaseSqlModal(dbContextMenu.conn, dbContextMenu.database); }"
      @open-new-table-design="() => { closeDbContextMenu(); openNewTableDesignTab(dbContextMenu.conn, dbContextMenu.database); }"
      @open-drop-db-modal="openDropDbModalFromMenu"
    />

    <!-- 4. 标签页右键菜单 -->
    <TabContextMenu
      :tab-context-menu="tabContextMenu"
      @close-current="closeCurrentTabFromMenu"
      @close-others="closeOtherTabsFromMenu"
      @close-to-right="closeTabsToRightFromMenu"
      @close-all="closeAllTabsFromMenu"
    />

    <!-- 5. SQL 执行历史记录抽屉 -->
    <SqlHistoryDrawer
      :show="showSqlHistoryDrawer"
      :global-sql-history="globalSqlHistory"
      :sql-history-keyword="sqlHistoryKeyword"
      :filtered-sql-history="filteredSqlHistory"
      @update:show="emit('update:showSqlHistoryDrawer', $event)"
      @update:sql-history-keyword="emit('update:sqlHistoryKeyword', $event)"
      @clear-history="clearSqlHistory"
      @apply-sql="(sql, mode) => applySqlHistory(sql, mode)"
      @copy-sql="(sql) => { copy(sql); showToast('已复制 SQL 到剪贴板', 'success'); }"
      @remove-item="(idx) => removeSqlHistoryItem(idx)"
    />
  </div>
</template>
