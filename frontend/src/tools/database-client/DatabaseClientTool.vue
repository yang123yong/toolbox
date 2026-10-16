<!-- 数据库管理工具：顶层容器主组件，负责全局布局调度、多标签页切换与各子模块总线串联 -->
<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { RunTool } from '@wailsjs/go/main/App'
import IconBase from '@/components/IconBase.vue'

// 导入拆分的子组件
import SidebarConnections from './components/SidebarConnections.vue'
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
import { useTableDesigner } from './composables/useTableDesigner.js'
import { useTableData } from './composables/useTableData.js'
import { useSqlConsole } from './composables/useSqlConsole.js'
import { useTableActions } from './composables/useTableActions.js'
import { useConnectionTree } from './composables/useConnectionTree.js'


const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('database-client')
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

// ==========================================
// 1. 多 Tab 工作区状态管理
// ==========================================
// Tab 结构: { id, connId, connName, type: 'table-data'|'table-schema'|'sql-console', title, database, table, state }
const openTabs = ref([])
const activeRightTabId = ref('')

const currentTab = computed(() => {
  return openTabs.value.find(t => t.id === activeRightTabId.value) || null
})

// Tab 栏 DOM 引用与自动滚动处理
const tabsListRef = ref(null)

function scrollToActiveTab() {
  nextTick(() => {
    if (!tabsListRef.value || !activeRightTabId.value) return
    const activeEl = tabsListRef.value.querySelector(`[data-tab-id="${CSS.escape(activeRightTabId.value)}"]`) ||
      tabsListRef.value.querySelector('.tab-item.active')
    if (activeEl) {
      activeEl.scrollIntoView({
        behavior: 'smooth',
        block: 'nearest',
        inline: 'nearest',
      })
    }
  })
}

// 监听当前活跃 Tab 的变化，平滑自动滚动到视图区域
watch(activeRightTabId, () => {
  scrollToActiveTab()
})

// 监听打开标签页数量变化（如新开 Tab）
watch(() => openTabs.value.length, () => {
  scrollToActiveTab()
})

// 支持鼠标滚轮在 Tab 栏横向平滑滚动
function handleTabsWheel(e) {
  if (!tabsListRef.value) return
  if (e.deltaY !== 0) {
    e.preventDefault()
    tabsListRef.value.scrollLeft += e.deltaY
  }
}

// 树节点选中高亮状态
const selectedTreeKey = ref('')

// 子组件 Modal 引用 (置顶声明，避免 TDZ 错误)
const connModalRef = ref(null)
const exportSqlModalRef = ref(null)
const execSqlScriptModalRef = ref(null)
const cellDetailModalRef = ref(null)
const explainGuideModalRef = ref(null)

function openExplainGuide() {
  explainGuideModalRef.value?.open()
}

// 子组件 Modal 引用 (置顶声明，避免 TDZ 错误)
// ==========================================
// 2. 连接管理与持久化 (LocalStorage)
// ==========================================
const {
  STORAGE_KEY,
  connections,
  activeConnId,
  connectionFilter,
  connectingConnId,
  isTestingConn,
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

// 同步当前激活标签页到树高亮选中状态
watch(
  () => currentTab.value,
  (tab) => {
    if (!tab) {
      selectedTreeKey.value = ''
      return
    }
    const table = tab.table || tab.originalTableName
    if (tab.connId && tab.database && table) {
      selectedTreeKey.value = `${tab.connId}:${tab.database}:${table}`
    } else if (tab.connId && tab.database) {
      selectedTreeKey.value = `${tab.connId}:${tab.database}`
    } else {
      selectedTreeKey.value = ''
    }
  },
  { immediate: true }
)

function isTableActive(connId, dbName, tableName) {
  if (!currentTab.value) return false
  const t = currentTab.value
  if (t.connId === connId && t.database === dbName) {
    const activeTable = t.table || t.originalTableName
    return Boolean(activeTable && activeTable === tableName)
  }
  return false
}

function isDbActive(connId, dbName) {
  if (!currentTab.value) return false
  const t = currentTab.value
  return t.connId === connId && t.database === dbName
}


function handleTableClick(conn, dbName, tableName) {
  selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
  openTableDataTab(conn, dbName, tableName)
}

function openTableDataTab(conn, dbName, tableName) {
  selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
  const tabId = `data_${conn.id}_${dbName}_${tableName}`
  const existing = openTabs.value.find(t => t.id === tabId)
  if (existing) {
    activeRightTabId.value = tabId
    if (!existing.rows || !existing.rows.length) {
      fetchTableData(existing)
    }
    return
  }

  const newTab = reactive({
    id: tabId,
    connId: conn.id,
    connName: conn.name,
    type: 'table-data',
    title: `${tableName}`,
    database: dbName,
    table: tableName,
    // Tab 私有数据状态 (完全响应式)
    loading: false,
    page: 1,
    pageSize: 50,
    sortCol: '',
    sortDir: 'ASC',
    filter: '',
    columns: [],
    primaryKeys: [],
    rows: [],
    totalRows: 0,
    executionMs: 0,
    selectedRows: [], // 选中的行下标
    lastSelectedRowIdx: null, // 用于 Shift 连选
    newDraftRows: [], // 列表下方的新增草稿行
    dirtyCells: {}, // { [rowIdx]: { [col]: newVal } } 未提交的单元格修改
    editCellModal: {
      visible: false,
      row: null,
      col: '',
      val: '',
    },
    insertModal: {
      visible: false,
      data: {},
    },
    showFilterPopover: false,
    filterRules: [],
  })
  openTabs.value.push(newTab)
  activeRightTabId.value = tabId
  nextTick(() => {
    fetchTableData(newTab)
  })
}

function openTableSchemaTab(conn, dbName, tableName) {
  selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
  const tabId = `schema_${conn.id}_${dbName}_${tableName}`
  const existing = openTabs.value.find(t => t.id === tabId)
  if (existing) {
    activeRightTabId.value = tabId
    if (!existing.schema) {
      fetchTableSchema(existing)
    }
    return
  }

  const newTab = reactive({
    id: tabId,
    connId: conn.id,
    connName: conn.name,
    type: 'table-schema',
    title: `结构: ${tableName}`,
    database: dbName,
    table: tableName,
    loading: false,
    schema: null,
  })
  openTabs.value.push(newTab)
  activeRightTabId.value = tabId
  nextTick(() => {
    fetchTableSchema(newTab)
  })
}


// 引入表设计器组合式函数
const {
  MYSQL_DEFAULT_LENGTH_MAP,
  MYSQL_NO_LENGTH_TYPES,
  MYSQL_TYPE_GROUPS,
  openNewTableDesignTab,
  openTableDesignTab,
  addDesignColumn,
  removeDesignColumn,
  moveDesignColumn,
  moveDesignColumnUp,
  moveDesignColumnDown,
  addDesignIndex,
  removeDesignIndex,
  toggleIndexColumn,
  toggleIndexColumnSelection,
  generateTableDDL,
  generateAlterTableDDL,
  applyDesignChanges,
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

function openDbOverviewTab(conn, dbName) {
  const tabId = `db_overview_${conn.id}_${dbName}`
  const existing = openTabs.value.find(t => t.id === tabId)
  if (existing) {
    activeRightTabId.value = tabId
    loadTables(conn.id, dbName)
    return
  }

  const newTab = reactive({
    id: tabId,
    connId: conn.id,
    connName: conn.name,
    type: 'db-overview',
    title: `库: ${dbName}`,
    database: dbName,
    filter: '',
    loading: false,
  })
  openTabs.value.push(newTab)
  activeRightTabId.value = tabId
  loadTables(conn.id, dbName)
}

function handleDbNodeClick(conn, dbName) {
  selectedTreeKey.value = `${conn.id}:${dbName}`
  const state = getConnState(conn.id)
  if (!state.expandedDbs) state.expandedDbs = {}
  if (!state.expandedDbs[dbName]) {
    state.expandedDbs[dbName] = true
    loadTables(conn.id, dbName)
  }
  openDbOverviewTab(conn, dbName)
}

function formatBytes(bytes) {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

function filteredOverviewTables(tab) {
  if (!tab || !tab.connId || !tab.database) return []
  const tables = getConnState(tab.connId).tablesMap[tab.database] || []
  const q = (tab.filter || '').trim().toLowerCase()
  if (!q) return tables
  return tables.filter(t => {
    return (t.name && t.name.toLowerCase().includes(q)) || (t.comment && t.comment.toLowerCase().includes(q))
  })
}

function getDatabaseTotalSize(connId, dbName) {
  const tables = getConnState(connId).tablesMap[dbName] || []
  return tables.reduce((acc, t) => acc + (t.size || t.dataLength || 0), 0)
}

function getDatabaseTotalRows(connId, dbName) {
  const tables = getConnState(connId).tablesMap[dbName] || []
  return tables.reduce((acc, t) => acc + (t.rows || 0), 0)
}

function openSqlConsoleTab(conn, dbName = '', initialSql = '', customTitle = '') {
  const count = openTabs.value.filter(t => t.type === 'sql-console').length + 1
  const tabId = `console_${conn.id}_${Date.now()}`
  const newTab = reactive({
    id: tabId,
    connId: conn.id,
    connName: conn.name,
    type: 'sql-console',
    title: customTitle || `查询 [${conn.name}] #${count}`,
    database: dbName || conn.database || '',
    sqlText: initialSql || 'SELECT 1;',
    loading: false,
    result: null,
    history: [],
  })
  openTabs.value.push(newTab)
  activeRightTabId.value = tabId
}

// 基于当前数据表（及生效的筛选条件）快速新建查询
function openQueryForTable(tab) {
  if (!tab) return
  const conn = { id: tab.connId, name: tab.connName, database: tab.database }
  const tblName = tab.table ? `\`${tab.table}\`` : ''
  const where = tab.filter ? tab.filter.trim() : ''

  let sql = ''
  if (where) {
    const whereClause = where.toUpperCase().startsWith('WHERE') ? where : `WHERE ${where}`
    sql = `SELECT * FROM ${tblName}\n${whereClause}`
  } else {
    sql = `SELECT * FROM ${tblName}`
  }

  if (tab.sortCol) {
    sql += `\nORDER BY \`${tab.sortCol}\` ${tab.sortDir || 'ASC'}`
  }

  sql += ';'

  const customTitle = `查询: ${tab.table}`
  openSqlConsoleTab(conn, tab.database, sql, customTitle)
  showToast(where ? `已带上筛选条件「${where}」新建查询` : `已基于表「${tab.table}」新建查询`, 'info')
}

function closeTab(tabId) {
  const idx = openTabs.value.findIndex(t => t.id === tabId)
  if (idx === -1) return
  openTabs.value.splice(idx, 1)
  if (activeRightTabId.value === tabId) {
    const next = openTabs.value[idx] || openTabs.value[idx - 1]
    activeRightTabId.value = next ? next.id : ''
  }
}

// 标签页右键菜单状态 (关闭当前 / 关闭其他 / 关闭右侧 / 关闭所有)
const tabContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  tab: null,
})

function openTabContextMenu(e, tab) {
  e.preventDefault()
  e.stopPropagation()
  tabContextMenu.visible = true
  tabContextMenu.x = e.clientX
  tabContextMenu.y = e.clientY
  tabContextMenu.tab = tab
}

function closeTabContextMenu() {
  tabContextMenu.visible = false
  tabContextMenu.tab = null
}

// 关闭其他标签页
function closeOtherTabs(targetTabId) {
  const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
  if (!id) return
  openTabs.value = openTabs.value.filter(t => t.id === id)
  activeRightTabId.value = id
  closeTabContextMenu()
}

// 关闭右侧所有标签页
function closeTabsToRight(targetTabId) {
  const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
  const idx = openTabs.value.findIndex(t => t.id === id)
  if (idx === -1) return
  const currentActiveIdx = openTabs.value.findIndex(t => t.id === activeRightTabId.value)
  openTabs.value = openTabs.value.slice(0, idx + 1)
  if (currentActiveIdx > idx) {
    activeRightTabId.value = id
  }
  closeTabContextMenu()
}

// 关闭所有标签页
function closeAllTabs() {
  openTabs.value = []
  activeRightTabId.value = ''
  closeTabContextMenu()
}




// 引入数据表格操作组合式函数
const {
  FILTER_OPERATORS,
  fetchTableData,
  isTimeField,
  createDefaultRule,
  onRuleColumnChange,
  toggleRuleDateComponent,
  toggleRuleDatePrecision,
  formatSqlDateTime,
  toggleFilterPopover,
  addFilterRule,
  removeFilterRule,
  toggleRuleEnabled,
  resetFilterRules,
  clearFilter,
  buildWhereSql,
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
// 5. 表结构与 DDL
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


// 引入 SQL 控制台组合式函数
const {
  closeAllDropdowns,
  sqlEditorRefs,
  updateSelectedSql,
  globalSqlHistory,
  showSqlHistoryDrawer,
  sqlHistoryKeyword,
  filteredSqlHistory,
  loadSqlHistory,
  saveSqlHistory,
  clearSqlHistory,
  removeSqlHistoryItem,
  applySqlHistory,
  formatSqlText,
  prettifySql,
  tableColWidths,
  startColResize,
  resetColWidth,
  activeColVisibilityTabId,
  colVisibilityFilterText,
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
  findStatementAtCursor,
  getExplainDiagnostic,
} = useSqlConsole({
  silentRun,
  showToast,
  copy,
  getConnectionById,
  currentTab,
  exportDataAs,
})

// 引入表与数据库右键/弹窗操作组合式函数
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
  openExportSqlModalForCurrentTable,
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
  refreshDbOverviewTables,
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

function handleGlobalClickForTabs(e) {
  if (tabContextMenu.visible) {
    if (!e?.target?.closest || !e.target.closest('.tab-context-menu')) {
      closeTabContextMenu()
    }
  }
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
  // 组件卸载时断开连接资源
  connections.value.forEach(c => {
    if (connStates[c.id]?.isConnected) {
      silentRun({ action: 'disconnect', connId: c.id }).catch(() => {})
    }
  })
})

// ==========================================
// 模态弹窗与子组件快捷打开方法
// ==========================================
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
    const idx = connections.value.findIndex(c => c.id === payload.id)
    if (idx !== -1) connections.value[idx] = payload
  } else {
    connections.value.push(payload)
  }
  saveConnections()
  showToast('连接已保存，正在尝试连接...', 'info')
  connectConn(payload)
}

// ==========================================
// 数据库概览页 (TabDbOverview) 状态与方法
// ==========================================
const dbOverviewFilter = ref('')
const dbOverviewSortKey = ref('name')
const dbOverviewSortAsc = ref(true)
const dbOverviewSelectedTables = ref(new Set())

const filteredDbOverviewTables = computed(() => {
  if (!currentTab.value || currentTab.value.type !== 'db-overview') return []
  const tables = getConnState(currentTab.value.connId)?.tablesMap?.[currentTab.value.database] || []
  let list = tables
  const q = dbOverviewFilter.value.trim().toLowerCase()
  if (q) {
    list = list.filter(t => (t.name && t.name.toLowerCase().includes(q)) || (t.comment && t.comment.toLowerCase().includes(q)))
  }
  return [...list].sort((a, b) => {
    let va = a[dbOverviewSortKey.value] ?? ''
    let vb = b[dbOverviewSortKey.value] ?? ''
    if (typeof va === 'string') va = va.toLowerCase()
    if (typeof vb === 'string') vb = vb.toLowerCase()
    if (va < vb) return dbOverviewSortAsc.value ? -1 : 1
    if (va > vb) return dbOverviewSortAsc.value ? 1 : -1
    return 0
  })
})

const dbOverviewSelectedCount = computed(() => dbOverviewSelectedTables.value.size)
const isDbOverviewAllSelected = computed(() => {
  return filteredDbOverviewTables.value.length > 0 && dbOverviewSelectedTables.value.size === filteredDbOverviewTables.value.length
})
const isDbOverviewIndeterminate = computed(() => {
  const s = dbOverviewSelectedTables.value.size
  return s > 0 && s < filteredDbOverviewTables.value.length
})

function toggleDbOverviewSelectAll() {
  if (isDbOverviewAllSelected.value) {
    dbOverviewSelectedTables.value.clear()
  } else {
    dbOverviewSelectedTables.value = new Set(filteredDbOverviewTables.value.map(t => t.name))
  }
}

function setDbOverviewSort(key) {
  if (dbOverviewSortKey.value === key) {
    dbOverviewSortAsc.value = !dbOverviewSortAsc.value
  } else {
    dbOverviewSortKey.value = key
    dbOverviewSortAsc.value = true
  }
}

async function refreshDbOverviewTables(tab) {
  if (!tab || !tab.connId || !tab.database) return
  await refreshDatabaseTables(tab.connId, tab.database)
  showToast(`已刷新数据库「${tab.database}」的表对象`, 'info')
}

function openBatchExportModal() {
  if (!currentTab.value) return
  const conn = getConnectionById(currentTab.value.connId)
  openExportDatabaseSqlModal(conn, currentTab.value.database)
}

function openBatchTruncateModal() {
  showToast('请在列表中对单表右键选择清空表', 'info')
}

function openBatchDropModal() {
  showToast('请在列表中对单表右键选择删除表', 'info')
}

// ==========================================
// 数据表格操作 (TabTableData) 映射方法
// ==========================================
function loadTableData(tab) {
  return fetchTableData(tab)
}

function openInsertRowModal(tab) {
  addNewDraftRow(tab)
}

function openDiscardChangesModal(tab) {
  discardAllChanges(tab)
}

function commitDraftChanges(tab) {
  return submitAllChanges(tab)
}

function deleteSelectedRows(tab) {
  openDeleteRowsModal(tab)
}

function exportTableCsv(tab) {
  exportDataAs(tab, 'csv')
}

function exportTableJson(tab) {
  exportDataAs(tab, 'json')
}

function toggleSelectAll(tab) {
  if (!tab.rows || !tab.rows.length) return
  if (tab.selectedRows && tab.selectedRows.length === tab.rows.length) {
    tab.selectedRows = []
  } else {
    tab.selectedRows = tab.rows.map((_, i) => i)
  }
}

function toggleRowSelection(tab, rowIdx, event) {
  handleRowClick(event, tab, rowIdx)
}

function handleCellDblClick(tab, rowIdx, col) {
  startCellEdit(tab, rowIdx, col)
}

function saveCellEdit(tab) {
  finishCellEdit(tab, true)
}

function submitInsertRow(tab) {
  submitAllChanges(tab)
}

function isCellDraftModified(tab, rowIdx, col) {
  return isCellDirty(tab, rowIdx, col)
}

function isRowDraftAdded(tab, rowIdx) {
  return rowIdx >= (tab.rows?.length || 0)
}

function formatCellDisplay(val) {
  if (val === null || val === undefined) return 'NULL'
  if (typeof val === 'object') return JSON.stringify(val)
  return String(val)
}

// ==========================================
// SQL 控制台 (TabSqlConsole) 映射方法
// ==========================================
function explainSql(tab) {
  if (!tab || !tab.sqlText.trim()) return
  tab.sqlText = 'EXPLAIN ' + tab.sqlText.trim()
  executeSql(tab)
}

function formatCurrentSql(tab) {
  prettifySql(tab)
}

function handleSqlEditorKeydown(tab, event) {
  handleSqlKeydown(event, tab)
}

function handleSqlEditorSelectionChange(tab) {
  updateSelectedSql(tab)
}

function exportResultSetCsv(tab) {
  exportQueryResult(tab, 'csv')
}

function exportResultSetJson(tab) {
  exportQueryResult(tab, 'json')
}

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
          <div class="tabs-header">
            <div class="tabs-list" ref="tabsListRef" @wheel="handleTabsWheel">
              <div
                v-for="tab in openTabs"
                :key="tab.id"
                :data-tab-id="tab.id"
                class="tab-item"
                :class="{ active: activeRightTabId === tab.id }"
                @click="activeRightTabId = tab.id"
                @contextmenu.prevent="openTabContextMenu($event, tab)"
              >
                <span class="tab-type-icon">
                  <template v-if="tab.type === 'db-overview'">
                    <svg class="db-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                      <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                      <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
                    </svg>
                  </template>
                  <template v-else-if="tab.type === 'table-data'">
                    <svg class="table-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                      <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                      <line x1="3" y1="9" x2="21" y2="9"></line>
                      <line x1="9" y1="9" x2="9" y2="20"></line>
                    </svg>
                  </template>
                  <template v-else-if="tab.type === 'table-schema'">
                    <IconBase name="columns" :size="13" />
                  </template>
                  <template v-else-if="tab.type === 'table-design'">
                    <IconBase name="settings" :size="13" />
                  </template>
                  <template v-else>
                    <IconBase name="lightning" :size="13" />
                  </template>
                </span>
                <span class="tab-title">{{ tab.title }}</span>
                <button
                  class="tab-close-btn"
                  title="关闭标签"
                  @click.stop="closeTab(tab.id)"
                >
                  <svg class="tab-close-svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
                    <line x1="4" y1="4" x2="12" y2="12"></line>
                    <line x1="12" y1="4" x2="4" y2="12"></line>
                  </svg>
                </button>
              </div>
            </div>

            <!-- 标签页头部右侧快捷操作区 (关闭所有 / 批量操作) -->
            <div v-if="openTabs.length > 0" class="tabs-header-actions">
              <button
                v-if="openTabs.length > 1"
                class="tab-header-action-btn"
                title="关闭除当前选中的标签页以外的所有标签"
                @click="closeOtherTabs(activeRightTabId)"
              >
                <span>关闭其他</span>
              </button>
              <button
                class="tab-header-action-btn danger"
                title="关闭全部标签页"
                @click="closeAllTabs"
              >
                <span>全部关闭 ({{ openTabs.length }})</span>
              </button>
            </div>
          </div>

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
              v-model:dbOverviewFilter="dbOverviewFilter"
              :filteredDbOverviewTables="filteredDbOverviewTables"
              :dbOverviewSortKey="dbOverviewSortKey"
              :dbOverviewSortAsc="dbOverviewSortAsc"
              :dbOverviewSelectedCount="dbOverviewSelectedCount"
              :isDbOverviewAllSelected="isDbOverviewAllSelected"
              :isDbOverviewIndeterminate="isDbOverviewIndeterminate"
              :refreshDbOverviewTables="refreshDbOverviewTables"
              :toggleDbOverviewSelectAll="toggleDbOverviewSelectAll"
              :openBatchExportModal="openBatchExportModal"
              :openBatchTruncateModal="openBatchTruncateModal"
              :openBatchDropModal="openBatchDropModal"
              :setDbOverviewSort="setDbOverviewSort"
              :openTableDataTab="openTableDataTab"
              :openTableSchemaTab="openTableSchemaTab"
              :openTableDesignTab="openTableDesignTab"
              :openTableContextMenu="openTableContextMenu"
              :openExecSqlScriptModal="openExecSqlScriptModal"
              :openExportDatabaseSqlModal="openExportDatabaseSqlModal"
              :openNewTableDesignTab="openNewTableDesignTab"
              :openSqlConsoleTab="openSqlConsoleTab"
              :formatBytes="formatBytes"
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
              :saveCellEdit="saveCellEdit"
              :submitInsertRow="submitInsertRow"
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
