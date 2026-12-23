// useDatabaseClientController.js: 数据库客户端顶层状态总线与全生命周期控制器组合式函数
import { computed, inject, ref } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

import { useConnectionTree } from './useConnectionTree.js'
import { useWorkspaceTabs } from './useWorkspaceTabs.js'
import { useTableDesigner } from './useTableDesigner.js'
import { useTableData } from './useTableData.js'
import { useSqlConsole } from './useSqlConsole.js'
import { useTableSchema } from './useTableSchema.js'
import { useTableActions } from './useTableActions.js'
import { createDatabaseClientHandlers } from './databaseClientHandlers.js'
import { setupDatabaseClientLifecycle } from './databaseClientLifecycle.js'
import { buildWorkspaceContentProps, buildDatabaseModalsProps } from './databaseClientProps.js'

export function useDatabaseClientController(props) {
  const { state: runner, silentRun } = useToolRunner('database-client')
  const { copy } = useClipboard()
  const { showToast } = useToast()

  const activeTabId = inject('activeTabId', ref(''))
  const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'database-client'))

  async function executeToolAction(payload) {
    const raw = await silentRun(payload, {throwOnError: true})
    let res = raw
    if (typeof raw === 'string') {
      try {
        res = JSON.parse(raw)
      } catch {}
    }
    if (res && res.error) {
      throw new Error(res.error)
    }
    return res
  }

  // 标签栏 DOM 引用与子组件 Modal 引用
  const tabsBarRef = ref(null)
  const tabsListRef = computed(() => tabsBarRef.value?.tabsListEl)

  const dbModalsRef = ref(null)
  const connModalRef = computed(() => dbModalsRef.value?.connModalRef)
  const exportSqlModalRef = computed(() => dbModalsRef.value?.exportSqlModalRef)
  const execSqlScriptModalRef = computed(() => dbModalsRef.value?.execSqlScriptModalRef)
  const cellDetailModalRef = computed(() => dbModalsRef.value?.cellDetailModalRef)
  const explainGuideModalRef = computed(() => dbModalsRef.value?.explainGuideModalRef)

  function openExplainGuide() {
    explainGuideModalRef.value?.open()
  }

  // ==========================================
  // 表结构与 DDL 查询
  // ==========================================
  const { fetchTableSchema } = useTableSchema({ silentRun: executeToolAction, showToast })

  // ==========================================
  // 1. 多 Tab 工作区状态管理
  // ==========================================
  const {
    openTabs,
    activeRightTabId,
    currentTab,
    selectedTreeKey,
    handleTabsWheel,
    isTableActive,
    isDbActive,
    handleTableClick,
    openTableDataTab,
    openTableSchemaTab,
    openDbOverviewTab,
    handleDbNodeClick,
    openSqlConsoleTab,
    openQueryForTable,
    closeTab,
    tabContextMenu,
    openTabContextMenu,
    closeTabContextMenu,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    handleGlobalClickForTabs,
  } = useWorkspaceTabs({
    tabsListRef,
    fetchTableData: (tab) => fetchTableData(tab),
    fetchTableSchema: (tab) => fetchTableSchema(tab),
    loadTables: (connId, db) => loadTables(connId, db),
    getConnState: (connId) => getConnState(connId),
    showToast,
  })

  // ==========================================
  // 2. 连接管理与持久化 (LocalStorage)
  // ==========================================
  const {
    connections,
    activeConnId,
    connectionFilter,
    connectingConnId,
    connStates,
    getConnState,
    getConnectionById,
    loadConnections,
    saveConnections,
    deleteConnModal,
    deleteConn,
    confirmDeleteConn,
    connectConn,
    disconnectConn,
    isDbExpanded,
    isConnExpanded,
    getFilteredDatabases,
    getFilteredTables,
    toggleDbExpand,
    loadDatabases,
    loadTables,
    refreshDatabaseTables,
    toggleConnExpand,
    filteredConnections,
    cleanupAllConnections,
  } = useConnectionTree({
    silentRun,
    showToast,
    openTabs,
  })

  // ==========================================
  // 3. 表设计器组合式函数
  // ==========================================
  const {
    openNewTableDesignTab,
    openTableDesignTab,
    addDesignColumn,
    removeDesignColumn,
    moveDesignColumnUp,
    moveDesignColumnDown,
    addDesignIndex,
    removeDesignIndex,
    toggleIndexColumnSelection,
    handleSaveDesignTab,
    onDesignColumnNameChange,
    onDesignColTypeChange,
    handleDesignColPkChange,
    onDesignAutoIncChange,
    onDesignCharsetChange,
    refreshDesignModalSql,
    confirmExecuteDesignSql,
  } = useTableDesigner({
    openTabs,
    activeRightTabId,
    silentRun,
    executeToolAction,
    loadTables,
    selectedTreeKey,
    showToast,
    getConnState,
  })

  // ==========================================
  // 4. 数据表格操作组合式函数
  // ==========================================
  const {
    fetchTableData,
    isTimeField,
    onRuleColumnChange,
    toggleRuleDateComponent,
    toggleRuleDatePrecision,
    toggleFilterPopover,
    addFilterRule,
    removeFilterRule,
    toggleRuleEnabled,
    resetFilterRules,
    clearFilter,
    applyFilterRules,
    getActiveFilterCount,
    handleSort,
    handlePageChange,
    handlePageSizeChange,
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
    handleRowClick,
    handleRowCheckboxClick,
    setActiveCell,
    setCellRange,
    clearCellSelection,
    getCellRangeStats,
    moveActiveCell,
    extendCellRange,
    batchSetCellRangeValue,
    pushUndoSnapshot,
    undoLastChange,
    getLastCopiedRangeText,
    copyCellRangeData,
    pasteToCellRange,
    copySelectedRowsData,
    pasteRowsData,
    openDeleteRowsModal,
    confirmDeleteRows,
    exportDataAs,
    deleteRowModal,
    discardChangesModal,
    inlineEditing,
  } = useTableData({
    silentRun,
    executeToolAction,
    showToast,
    copy,
  })

  // ==========================================
  // 5. 表结构与 DDL 查询由 useTableSchema 提供
  // ==========================================

  // ==========================================
  // 6. SQL 控制台组合式函数
  // ==========================================
  const {
    closeAllDropdowns,
    sqlEditorRefs,
    updateSelectedSql,
    globalSqlHistory,
    showSqlHistoryDrawer,
    sqlHistoryKeyword,
    filteredSqlHistory,
    loadSqlHistory,
    clearSqlHistory,
    removeSqlHistoryItem,
    applySqlHistory,
    prettifySql,
    tableColWidths,
    startColResize,
    resetColWidth,
    activeColVisibilityTabId,
    toggleColVisibilityDropdown,
    getDisplayedColumns,
    toggleColumnVisible,
    showAllColumns,
    hideAllOptionalColumns,
    executeSql,
    insertTemplate,
    handleSqlKeydown,
    activeInsertDropdownTabId,
    activeQueryResultInsertDropdownTabId,
    toggleInsertDropdown,
    toggleQueryResultInsertDropdown,
    handleCopyInsert,
    handleCopyQueryResultInsert,
    exportQueryResult,
    getExplainDiagnostic,
  } = useSqlConsole({
    runner,
    silentRun,
    showToast,
    copy,
    currentTab,
    exportDataAs,
  })

  // ==========================================
  // 7. 表与数据库右键/弹窗操作组合式函数
  // ==========================================
  const {
    contextMenu,
    rowContextMenu,
    dbContextMenu,
    renameModal,
    copyModal,
    truncateModal,
    dropModal,
    createDbModal,
    dropDbModal,
    onCharsetChange,
    openTableContextMenu,
    copyTableNameFromMenu,
    refreshDatabaseFromTableMenu,
    collapseDatabaseFromTableMenu,
    openDesignTabFromMenu,
    openRenameModalFromMenu,
    submitRenameTable,
    openCopyModalFromMenu,
    submitCopyTable,
    openTruncateModalFromMenu,
    submitTruncateTable,
    openDropModalFromMenu,
    submitDropTable,
    handleRowContextMenu,
    openCellDetailFromMenu,
    setCellNullFromMenu,
    setCellEmptyStrFromMenu,
    setCellBitValFromMenu,
    setCellRangeNullFromMenu,
    setCellRangeEmptyStrFromMenu,
    copyRowCellValue,
    copyCellRangeFromMenu,
    pasteToCellRangeFromMenu,
    copyRowColumnName,
    copySingleRowInsert,
    copyRowUpdate,
    deleteRowFromContextMenu,
    openDbContextMenu,
    closeDbContextMenu,
    copyDatabaseNameFromMenu,
    refreshDatabaseFromMenu,
    toggleDatabaseExpandFromMenu,
    collapseAllDatabasesFromMenu,
    openCreateDbModal,
    submitCreateDb,
    openDropDbModalFromMenu,
    submitDropDatabase,
    openExportDatabaseSqlModal,
    openExportSqlModalFromMenu,
    handleGlobalPointerDown,
    handleTableKeyDown,
  } = useTableActions({
    silentRun: executeToolAction,
    closeAllDropdowns,
    currentTab,
    showToast,
    copy,
    getConnState,
    getConnectionById,
    openTabs,
    activeRightTabId,
    closeTab,
    openSqlConsoleTab,
    openTableDesignTab,
    openNewTableDesignTab,
    refreshDatabaseTables,
    refreshDbOverviewTables: (tab) => refreshDatabaseTables(tab?.connId, tab?.database),
    openDeleteRowsModal,
    deleteRowModal,
    exportSqlModalRef,
    cellDetailModalRef,
    getCellDisplayVal,
    loadDatabases,
    loadTables,
    fetchTableData,
    finishCellEdit,
    startCellEdit,
    getDisplayedColumns,
    setActiveCell,
    setCellRange,
    clearCellSelection,
    getCellRangeStats,
    moveActiveCell,
    extendCellRange,
    batchSetCellRangeValue,
    pushUndoSnapshot,
    undoLastChange,
    getLastCopiedRangeText,
    copyCellRangeData,
    pasteToCellRange,
    copySelectedRowsData,
    pasteRowsData,
    handleSaveDesignTab,
    submitAllChanges,
    showSqlHistoryDrawer,
    isActive,
    inlineEditing,
    activeColVisibilityTabId,
    activeInsertDropdownTabId,
    activeQueryResultInsertDropdownTabId,
  })

  const {
    handleExecSqlSuccess,
    handleSaveCellDetail,
    openCellDetailModal,
    openAddConnModal,
    openEditConnModal,
    openExecSqlScriptModal,
    handleSaveConnection,
  } = createDatabaseClientHandlers({
    connections,
    saveConnections,
    connModalRef,
    showToast,
    connectConn,
    activeConnId,
    getConnState,
    refreshDatabaseTables,
    getConnectionById,
    cellDetailModalRef,
    closeDbContextMenu,
    execSqlScriptModalRef,
  })

  setupDatabaseClientLifecycle({
    loadConnections,
    loadSqlHistory,
    handleGlobalClickForTabs,
    handleGlobalPointerDown,
    handleTableKeyDown,
    cleanupAllConnections,
  })

  const api = {
    // 基础工具与状态
    runner,
    silentRun,
    copy,
    showToast,
    tabsBarRef,
    dbModalsRef,

    // 侧边栏
    connectionFilter,
    filteredConnections,
    activeConnId,
    connectingConnId,
    getConnState,
    getConnectionById,
    isDbExpanded,
    isConnExpanded,
    getFilteredDatabases,
    getFilteredTables,
    isDbActive,
    isTableActive,
    openAddConnModal,
    toggleConnExpand,
    openCreateDbModal,
    openSqlConsoleTab,
    disconnectConn,
    openEditConnModal,
    deleteConn,
    handleDbNodeClick,
    openDbContextMenu,
    toggleDbExpand,
    openNewTableDesignTab,
    handleTableClick,
    openTableContextMenu,
    openTableSchemaTab,
    openTableDesignTab,

    // 标签页栏
    openTabs,
    activeRightTabId,
    closeTab,
    openTabContextMenu,
    handleTabsWheel,
    closeOtherTabs,
    closeAllTabs,

    // 工作区内容
    currentTab,
    refreshDatabaseTables,
    openTableDataTab,
    openExecSqlScriptModal,
    openExportDatabaseSqlModal,
    fetchTableData,
    addNewDraftRow,
    removeDraftRow,
    getPendingChangeCount,
    submitAllChanges,
    discardAllChanges,
    copySelectedRowsData,
    openDeleteRowsModal,
    toggleFilterPopover,
    getActiveFilterCount,
    clearFilter,
    isTimeField,
    inlineEditing,
    tableColWidths,
    activeColVisibilityTabId,
    activeInsertDropdownTabId,
    onRuleColumnChange,
    applyFilterRules,
    toggleRuleDateComponent,
    toggleRuleDatePrecision,
    toggleRuleEnabled,
    removeFilterRule,
    addFilterRule,
    resetFilterRules,
    toggleColVisibilityDropdown,
    getDisplayedColumns,
    showAllColumns,
    hideAllOptionalColumns,
    toggleColumnVisible,
    startColResize,
    resetColWidth,
    openQueryForTable,
    exportDataAs,
    toggleInsertDropdown,
    handleCopyInsert,
    handleSort,
    handleRowClick,
    handleRowCheckboxClick,
    handleRowContextMenu,
    startCellEdit,
    finishCellEdit,
    getCellDisplayVal,
    isCellDirty,
    openCellDetailModal,
    handlePageSizeChange,
    handlePageChange,
    addDesignColumn,
    removeDesignColumn,
    moveDesignColumnUp,
    moveDesignColumnDown,
    addDesignIndex,
    removeDesignIndex,
    toggleIndexColumnSelection,
    handleSaveDesignTab,
    onDesignColumnNameChange,
    onDesignColTypeChange,
    handleDesignColPkChange,
    onDesignAutoIncChange,
    onDesignCharsetChange,
    refreshDesignModalSql,
    confirmExecuteDesignSql,
    executeSql,
    prettifySql,
    insertTemplate,
    updateSelectedSql,
    handleSqlKeydown,
    exportQueryResult,
    sqlEditorRefs,
    showSqlHistoryDrawer,
    globalSqlHistory,
    activeQueryResultInsertDropdownTabId,
    toggleQueryResultInsertDropdown,
    handleCopyQueryResultInsert,
    getExplainDiagnostic,
    openExplainGuide,

    // 弹窗与右键菜单
    renameModal,
    copyModal,
    truncateModal,
    dropModal,
    deleteRowModal,
    deleteConnModal,
    discardChangesModal,
    createDbModal,
    dropDbModal,
    onCharsetChange,
    submitRenameTable,
    submitCopyTable,
    submitTruncateTable,
    submitDropTable,
    confirmDeleteRows,
    confirmDeleteConn,
    confirmDiscardChanges,
    submitCreateDb,
    submitDropDatabase,
    contextMenu,
    rowContextMenu,
    dbContextMenu,
    sqlHistoryKeyword,
    filteredSqlHistory,
    copyTableNameFromMenu,
    refreshDatabaseFromTableMenu,
    collapseDatabaseFromTableMenu,
    openDesignTabFromMenu,
    openRenameModalFromMenu,
    openCopyModalFromMenu,
    openExportSqlModalFromMenu,
    openTruncateModalFromMenu,
    openDropModalFromMenu,
    openCellDetailFromMenu,
    setCellNullFromMenu,
    setCellEmptyStrFromMenu,
    setCellBitValFromMenu,
    setCellRangeNullFromMenu,
    setCellRangeEmptyStrFromMenu,
    copyRowCellValue,
    copyCellRangeFromMenu,
    pasteToCellRangeFromMenu,
    copyRowColumnName,
    copySingleRowInsert,
    copyRowUpdate,
    deleteRowFromContextMenu,
    clearSqlHistory,
    applySqlHistory,
    removeSqlHistoryItem,
    copyDatabaseNameFromMenu,
    refreshDatabaseFromMenu,
    toggleDatabaseExpandFromMenu,
    collapseAllDatabasesFromMenu,
    closeDbContextMenu,
    openDropDbModalFromMenu,
    tabContextMenu,
    closeTabContextMenu,
    closeTabsToRight,
    handleSaveConnection,
    handleExecSqlSuccess,
    handleSaveCellDetail,
  }

  const workspaceContentProps = computed(() => buildWorkspaceContentProps(api, { openCellDetailModal }))
  const databaseModalsProps = computed(() => buildDatabaseModalsProps(api))

  return {
    ...api,
    workspaceContentProps,
    databaseModalsProps,
  }
}
