<!-- DatabaseClientTool.vue: 数据库客户端顶层容器组件，负责布局骨架、标签页调度与各子模块总线串联 -->
<script setup>
import { computed, inject, onMounted, onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { RunTool } from '@wailsjs/go/main/App'

// 导入拆分的子组件
import SidebarConnections from './components/SidebarConnections.vue'
import WorkspaceTabBar from './components/WorkspaceTabBar.vue'
import TabDbOverview from './components/tabs/TabDbOverview.vue'
import TabTableData from './components/tabs/TabTableData.vue'
import TabTableSchema from './components/tabs/TabTableSchema.vue'
import TabTableDesign from './components/tabs/TabTableDesign.vue'
import TabSqlConsole from './components/tabs/TabSqlConsole.vue'

import ConnectionModal from './components/modals/ConnectionModal.vue'
import TableActionModals from './components/modals/TableActionModals.vue'
import ContextMenuTeleports from './components/menus/ContextMenuTeleports.vue'
import ExportSqlModal from './components/modals/ExportSqlModal.vue'
import ExecSqlScriptModal from './components/modals/ExecSqlScriptModal.vue'
import CellDetailModal from './components/modals/CellDetailModal.vue'
import ExplainGuideModal from './components/modals/ExplainGuideModal.vue'

// 导入拆分的组合式逻辑
import { useConnectionTree } from './composables/useConnectionTree.js'
import { useWorkspaceTabs } from './composables/useWorkspaceTabs.js'
import { useTableDesigner } from './composables/useTableDesigner.js'
import { useTableData } from './composables/useTableData.js'
import { useSqlConsole } from './composables/useSqlConsole.js'
import { useTableActions } from './composables/useTableActions.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { silentRun } = useToolRunner('database-client')
const { copy } = useClipboard()
const { showToast } = useToast()

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'database-client'))

async function executeToolAction(payload) {
  let raw
  if (window?.go?.main?.App?.RunTool) {
    raw = await RunTool('database-client', JSON.stringify(payload))
  } else {
    const r = await silentRun(payload)
    if (!r) {
      throw new Error('未连接后端环境或请求失败')
    }
    raw = r
  }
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

const connModalRef = ref(null)
const exportSqlModalRef = ref(null)
const execSqlScriptModalRef = ref(null)
const cellDetailModalRef = ref(null)
const explainGuideModalRef = ref(null)

function openExplainGuide() {
  explainGuideModalRef.value?.open()
}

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
  toggleDbExpand,
  loadDatabases,
  loadTables,
  refreshDatabaseTables,
  toggleConnExpand,
  filteredConnections,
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
// 5. 表结构与 DDL 查询
// ==========================================
async function fetchTableSchema(tab) {
  tab.loading = true
  try {
    const res = await silentRun({
      action: 'get-table-schema',
      connId: tab.connId,
      database: tab.database,
      table: tab.table,
    })
    if (res) {
      tab.schema = res
    }
  } catch (err) {
    showToast(`获取表结构失败: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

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
  silentRun,
  showToast,
  copy,
  getConnectionById,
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
  copyRowCellValue,
  copyRowColumnName,
  copySingleRowInsert,
  copyRowUpdate,
  deleteRowFromContextMenu,
  openDbContextMenu,
  closeDbContextMenu,
  copyDatabaseNameFromMenu,
  refreshDatabaseFromMenu,
  openCreateDbModal,
  submitCreateDb,
  openDropDbModalFromMenu,
  submitDropDatabase,
  openExportDatabaseSqlModal,
  openExportSqlModalFromMenu,
  handleGlobalPointerDown,
  handleTableKeyDown,
} = useTableActions({
  silentRun,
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

function handleExecSqlSuccess(database) {
  if (activeConnId.value && database) {
    const state = getConnState(activeConnId.value)
    if (state.isConnected) {
      refreshDatabaseTables(getConnectionById(activeConnId.value), database)
    }
  }
}

function handleSaveCellDetail({ tab, col, rowIdx, val }) {
  if (!tab.dirtyCells) tab.dirtyCells = {}
  if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
  tab.dirtyCells[rowIdx][col] = val
  showToast(`已暂存字段「${col}」的修改`, 'info')
}

function openCellDetailModal(tab, rowIdx, col) {
  let val = tab?.rows?.[rowIdx]?.[col]
  if (tab?.dirtyCells?.[rowIdx] && tab.dirtyCells[rowIdx][col] !== undefined) {
    val = tab.dirtyCells[rowIdx][col]
  }
  cellDetailModalRef.value?.open(tab, rowIdx, col, val)
}

function openAddConnModal(type = 'mysql') {
  connModalRef.value?.openAdd(type)
}

function openEditConnModal(conn) {
  connModalRef.value?.openEdit(conn)
}

function openExecSqlScriptModal(conn, database) {
  closeDbContextMenu?.()
  execSqlScriptModalRef.value?.open(conn, database)
}

function handleSaveConnection({ payload, isEditing }) {
  if (isEditing) {
    const idx = connections.value.findIndex((c) => c.id === payload.id)
    if (idx !== -1) connections.value[idx] = payload
  } else {
    connections.value.push(payload)
  }
  saveConnections()
  showToast('连接已保存，正在尝试连接...', 'info')
  connectConn(payload)
}

onMounted(() => {
  loadConnections()
  loadSqlHistory()
  window.addEventListener('pointerdown', handleGlobalClickForTabs)
  window.addEventListener('pointerdown', handleGlobalPointerDown)
  window.addEventListener('click', handleGlobalPointerDown)
  window.addEventListener('contextmenu', handleGlobalPointerDown)
  window.addEventListener('keydown', handleTableKeyDown, true)
})

onUnmounted(() => {
  window.removeEventListener('pointerdown', handleGlobalClickForTabs)
  window.removeEventListener('pointerdown', handleGlobalPointerDown)
  window.removeEventListener('click', handleGlobalPointerDown)
  window.removeEventListener('contextmenu', handleGlobalPointerDown)
  window.removeEventListener('keydown', handleTableKeyDown, true)
  connections.value.forEach((c) => {
    if (connStates[c.id]?.isConnected) {
      silentRun({ action: 'disconnect', connId: c.id }).catch(() => {})
    }
  })
})
</script>

<template>
  <ToolLayout
    :tool="props.tool"
    hide-footer
    class="db-client-root"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="db-client-container">
      <div class="db-body">
        <!-- 左侧连接与库表树 -->
        <SidebarConnections
          v-model:connectionFilter="connectionFilter"
          :filteredConnections="filteredConnections"
          :activeConnId="activeConnId"
          :connectingConnId="connectingConnId"
          :getConnState="getConnState"
          :isDbExpanded="isDbExpanded"
          :isDbActive="isDbActive"
          :isTableActive="isTableActive"
          :openAddConnModal="openAddConnModal"
          :toggleConnExpand="toggleConnExpand"
          :openCreateDbModal="openCreateDbModal"
          :openSqlConsoleTab="openSqlConsoleTab"
          :disconnectConn="disconnectConn"
          :openEditConnModal="openEditConnModal"
          :deleteConn="deleteConn"
          :handleDbNodeClick="handleDbNodeClick"
          :openDbContextMenu="openDbContextMenu"
          :toggleDbExpand="toggleDbExpand"
          :openNewTableDesignTab="openNewTableDesignTab"
          :handleTableClick="handleTableClick"
          :openTableContextMenu="openTableContextMenu"
          :openTableSchemaTab="openTableSchemaTab"
          :openTableDesignTab="openTableDesignTab"
        />

        <!-- 右侧主工作区：多 Tab 切换 -->
        <div class="db-main">
          <!-- 标签页栏 -->
          <WorkspaceTabBar
            ref="tabsBarRef"
            :openTabs="openTabs"
            :activeRightTabId="activeRightTabId"
            @select="activeRightTabId = $event"
            @close="closeTab"
            @contextmenu="openTabContextMenu"
            @wheel="handleTabsWheel"
            @close-other="closeOtherTabs"
            @close-all="closeAllTabs"
          />

          <!-- 标签页内容体 -->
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
              :currentTab="currentTab"
              :getConnState="getConnState"
              :getConnectionById="getConnectionById"
              :refreshDbOverviewTables="refreshDatabaseTables"
              :openTableDataTab="openTableDataTab"
              :openTableSchemaTab="openTableSchemaTab"
              :openTableDesignTab="openTableDesignTab"
              :openTableContextMenu="openTableContextMenu"
              :openExecSqlScriptModal="openExecSqlScriptModal"
              :openExportDatabaseSqlModal="openExportDatabaseSqlModal"
              :openNewTableDesignTab="openNewTableDesignTab"
              :openSqlConsoleTab="openSqlConsoleTab"
            />

            <!-- 场景 1：数据浏览与操作 Tab -->
            <TabTableData
              v-else-if="currentTab.type === 'table-data'"
              :currentTab="currentTab"
              :getConnectionById="getConnectionById"
              :fetchTableData="fetchTableData"
              :addNewDraftRow="addNewDraftRow"
              :removeDraftRow="removeDraftRow"
              :getPendingChangeCount="getPendingChangeCount"
              :submitAllChanges="submitAllChanges"
              :discardAllChanges="discardAllChanges"
              :copySelectedRowsData="copySelectedRowsData"
              :openDeleteRowsModal="openDeleteRowsModal"
              :toggleFilterPopover="toggleFilterPopover"
              :getActiveFilterCount="getActiveFilterCount"
              :clearFilter="clearFilter"
              :isTimeField="isTimeField"
              :inlineEditing="inlineEditing"
              :tableColWidths="tableColWidths"
              :activeColVisibilityTabId="activeColVisibilityTabId"
              :activeInsertDropdownTabId="activeInsertDropdownTabId"
              :onRuleColumnChange="onRuleColumnChange"
              :applyFilterRules="applyFilterRules"
              :toggleRuleDateComponent="toggleRuleDateComponent"
              :toggleRuleDatePrecision="toggleRuleDatePrecision"
              :toggleRuleEnabled="toggleRuleEnabled"
              :removeFilterRule="removeFilterRule"
              :addFilterRule="addFilterRule"
              :resetFilterRules="resetFilterRules"
              :toggleColVisibilityDropdown="toggleColVisibilityDropdown"
              :getDisplayedColumns="getDisplayedColumns"
              :showAllColumns="showAllColumns"
              :hideAllOptionalColumns="hideAllOptionalColumns"
              :toggleColumnVisible="toggleColumnVisible"
              :startColResize="startColResize"
              :resetColWidth="resetColWidth"
              :openQueryForTable="openQueryForTable"
              :exportDataAs="exportDataAs"
              :toggleInsertDropdown="toggleInsertDropdown"
              :handleCopyInsert="handleCopyInsert"
              :openTableSchemaTab="openTableSchemaTab"
              :handleSort="handleSort"
              :handleRowClick="handleRowClick"
              :handleRowCheckboxClick="handleRowCheckboxClick"
              :openRowContextMenu="handleRowContextMenu"
              :startCellEdit="startCellEdit"
              :finishCellEdit="finishCellEdit"
              :saveCellEdit="(tab) => finishCellEdit(tab, true)"
              :submitInsertRow="submitAllChanges"
              :getCellDisplayVal="getCellDisplayVal"
              :isCellDirty="isCellDirty"
              :openCellDetailModal="openCellDetailModal"
              :handlePageSizeChange="handlePageSizeChange"
              :handlePageChange="handlePageChange"
            />

            <!-- 场景 2：表结构与 DDL Tab -->
            <TabTableSchema
              v-else-if="currentTab.type === 'table-schema'"
              :currentTab="currentTab"
              :copy="copy"
              :showToast="showToast"
            />

            <!-- 场景 2.5：表结构与索引设计器 Tab -->
            <TabTableDesign
              v-else-if="currentTab.type === 'table-design'"
              :currentTab="currentTab"
              :addDesignColumn="addDesignColumn"
              :removeDesignColumn="removeDesignColumn"
              :moveDesignColumnUp="moveDesignColumnUp"
              :moveDesignColumnDown="moveDesignColumnDown"
              :addDesignIndex="addDesignIndex"
              :removeDesignIndex="removeDesignIndex"
              :toggleIndexColumnSelection="toggleIndexColumnSelection"
              :handleSaveDesignTab="handleSaveDesignTab"
              :onDesignColumnNameChange="onDesignColumnNameChange"
              :onDesignColTypeChange="onDesignColTypeChange"
              :handleDesignColPkChange="handleDesignColPkChange"
              :onDesignAutoIncChange="onDesignAutoIncChange"
              :onDesignCharsetChange="onDesignCharsetChange"
              :refreshDesignModalSql="refreshDesignModalSql"
              :confirmExecuteDesignSql="confirmExecuteDesignSql"
              :copy="copy"
              :showToast="showToast"
            />

            <!-- 场景 3：SQL 查询控制台 Tab -->
            <TabSqlConsole
              v-else-if="currentTab.type === 'sql-console'"
              :currentTab="currentTab"
              :getConnectionById="getConnectionById"
              :executeSql="executeSql"
              :prettifySql="prettifySql"
              :openExecSqlScriptModal="openExecSqlScriptModal"
              :insertTemplate="insertTemplate"
              :updateSelectedSql="updateSelectedSql"
              :handleSqlKeydown="handleSqlKeydown"
              :exportQueryResult="exportQueryResult"
              :sqlEditorRefs="sqlEditorRefs"
              :showSqlHistoryDrawer="showSqlHistoryDrawer"
              :globalSqlHistory="globalSqlHistory"
              :activeQueryResultInsertDropdownTabId="activeQueryResultInsertDropdownTabId"
              :toggleQueryResultInsertDropdown="toggleQueryResultInsertDropdown"
              :handleCopyQueryResultInsert="handleCopyQueryResultInsert"
              :getExplainDiagnostic="getExplainDiagnostic"
              :openExplainGuide="openExplainGuide"
              :copy="copy"
              :showToast="showToast"
              @openHistory="showSqlHistoryDrawer = true"
              @toggleHistory="showSqlHistoryDrawer = !showSqlHistoryDrawer"
            />
          </div>
        </div>
      </div>

      <!-- 模态弹窗与浮层组件 -->
      <ConnectionModal
        ref="connModalRef"
        :silentRun="silentRun"
        :showToast="showToast"
        @save="handleSaveConnection"
      />

      <TableActionModals
        :renameModal="renameModal"
        :copyModal="copyModal"
        :truncateModal="truncateModal"
        :dropModal="dropModal"
        :deleteRowModal="deleteRowModal"
        :deleteConnModal="deleteConnModal"
        :discardChangesModal="discardChangesModal"
        :createDbModal="createDbModal"
        :dropDbModal="dropDbModal"
        :onCharsetChange="onCharsetChange"
        :submitRenameTable="submitRenameTable"
        :submitCopyTable="submitCopyTable"
        :submitTruncateTable="submitTruncateTable"
        :submitDropTable="submitDropTable"
        :confirmDeleteRows="confirmDeleteRows"
        :confirmDeleteConn="confirmDeleteConn"
        :confirmDiscardChanges="confirmDiscardChanges"
        :submitCreateDb="submitCreateDb"
        :submitDropDatabase="submitDropDatabase"
      />

      <ContextMenuTeleports
        :contextMenu="contextMenu"
        :rowContextMenu="rowContextMenu"
        :dbContextMenu="dbContextMenu"
        v-model:showSqlHistoryDrawer="showSqlHistoryDrawer"
        :globalSqlHistory="globalSqlHistory"
        v-model:sqlHistoryKeyword="sqlHistoryKeyword"
        :filteredSqlHistory="filteredSqlHistory"
        :copyTableNameFromMenu="copyTableNameFromMenu"
        :openDesignTabFromMenu="openDesignTabFromMenu"
        :openRenameModalFromMenu="openRenameModalFromMenu"
        :openCopyModalFromMenu="openCopyModalFromMenu"
        :openExportSqlModalFromMenu="openExportSqlModalFromMenu"
        :openTruncateModalFromMenu="openTruncateModalFromMenu"
        :openDropModalFromMenu="openDropModalFromMenu"
        :openCellDetailFromMenu="openCellDetailFromMenu"
        :setCellNullFromMenu="setCellNullFromMenu"
        :setCellEmptyStrFromMenu="setCellEmptyStrFromMenu"
        :copyRowCellValue="copyRowCellValue"
        :copyRowColumnName="copyRowColumnName"
        :copySingleRowInsert="copySingleRowInsert"
        :copyRowUpdate="copyRowUpdate"
        :deleteRowFromContextMenu="deleteRowFromContextMenu"
        :clearSqlHistory="clearSqlHistory"
        :applySqlHistory="applySqlHistory"
        :removeSqlHistoryItem="removeSqlHistoryItem"
        :copy="copy"
        :showToast="showToast"
        :copyDatabaseNameFromMenu="copyDatabaseNameFromMenu"
        :refreshDatabaseFromMenu="refreshDatabaseFromMenu"
        :closeDbContextMenu="closeDbContextMenu"
        :openSqlConsoleTab="openSqlConsoleTab"
        :openExecSqlScriptModal="openExecSqlScriptModal"
        :openExportDatabaseSqlModal="openExportDatabaseSqlModal"
        :openNewTableDesignTab="openNewTableDesignTab"
        :openDropDbModalFromMenu="openDropDbModalFromMenu"
        :tabContextMenu="tabContextMenu"
        :closeCurrentTabFromMenu="() => { if (tabContextMenu.tab) closeTab(tabContextMenu.tab.id); closeTabContextMenu(); }"
        :closeOtherTabsFromMenu="() => closeOtherTabs(tabContextMenu.tab?.id)"
        :closeTabsToRightFromMenu="() => closeTabsToRight(tabContextMenu.tab?.id)"
        :closeAllTabsFromMenu="closeAllTabs"
      />

      <ExportSqlModal
        ref="exportSqlModalRef"
        :silentRun="silentRun"
        :getConnState="getConnState"
        :loadTables="refreshDatabaseTables"
      />

      <ExecSqlScriptModal
        ref="execSqlScriptModalRef"
        :silentRun="silentRun"
        :showToast="showToast"
        :loadTables="refreshDatabaseTables"
        @success="handleExecSqlSuccess"
      />

      <CellDetailModal
        ref="cellDetailModalRef"
        :copy="copy"
        :showToast="showToast"
        @save="handleSaveCellDetail"
      />

      <ExplainGuideModal
        ref="explainGuideModalRef"
      />
    </div>
  </ToolLayout>
</template>

<style src="./database-client.css"></style>
