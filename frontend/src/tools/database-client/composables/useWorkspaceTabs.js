// useWorkspaceTabs.js: 数据库客户端工作区多标签页生命周期、切换滚动与右键菜单管理
import { computed, getCurrentInstance, nextTick, onUnmounted, reactive, ref, watch } from 'vue'
import { writeStorage } from '../../../utils/storage.js'
import { escapeSqlIdent } from './tableFilter.js'

const STORAGE_KEY_PAGE_SIZE = 'toolbox_db_table_page_size'
const STORAGE_KEY_SQL_DRAFTS = 'toolbox_db_sql_drafts_v1'
const MAX_SQL_DRAFTS = 20

function readSavedPageSize() {
  try {
    const raw = globalThis.localStorage?.getItem(STORAGE_KEY_PAGE_SIZE)
    const parsed = Number(raw)
    if (Number.isFinite(parsed) && parsed >= 10 && parsed <= 2000) {
      return parsed
    }
  } catch {}
  return 50
}

function readAllSqlDrafts() {
  try {
    const raw = globalThis.localStorage?.getItem(STORAGE_KEY_SQL_DRAFTS)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        return parsed
      }
    }
  } catch {}
  return {}
}

function readSqlDraft(connId) {
  if (!connId) return ''
  const drafts = readAllSqlDrafts()
  return typeof drafts[connId] === 'string' ? drafts[connId] : ''
}

function persistSqlDraft(connId, sqlText) {
  if (!connId || typeof sqlText !== 'string') return
  try {
    if (!globalThis.localStorage) return
    const drafts = readAllSqlDrafts()
    const trimmed = sqlText.length > 262144 ? sqlText.slice(0, 262144) : sqlText
    if (drafts[connId] === trimmed) return
    delete drafts[connId]
    drafts[connId] = trimmed
    const keys = Object.keys(drafts)
    while (keys.length > MAX_SQL_DRAFTS) {
      const oldest = keys.shift()
      if (oldest) delete drafts[oldest]
    }
    writeStorage('database-client', STORAGE_KEY_SQL_DRAFTS, JSON.stringify(drafts), { allowSQLiteOnlyOnQuota: true })
  } catch {}
}

export function useWorkspaceTabs({
  tabsListRef: externalTabsListRef,
  fetchTableData,
  fetchTableSchema,
  loadTables,
  getConnState,
  showToast,
}) {
  // Tab 结构: { id, connId, connName, type: 'table-data'|'table-schema'|'table-design'|'sql-console'|'db-overview', title, database, table, state }
  const openTabs = ref([])
  const activeRightTabId = ref('')
  const selectedTreeKey = ref('')
  const tabsListRef = externalTabsListRef || ref(null)

  const currentTab = computed(() => {
    return openTabs.value.find((t) => t.id === activeRightTabId.value) || null
  })

  // 标签页平滑自动滚动到视图区域
  function scrollToActiveTab() {
    nextTick(() => {
      if (!tabsListRef.value || !activeRightTabId.value) return
      const activeEl =
        tabsListRef.value.querySelector(`[data-tab-id="${CSS.escape(activeRightTabId.value)}"]`) ||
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

  watch(activeRightTabId, () => {
    scrollToActiveTab()
  })

  watch(() => openTabs.value.length, () => {
    scrollToActiveTab()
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

  // 支持鼠标滚轮在 Tab 栏横向平滑滚动
  function handleTabsWheel(e) {
    const el = tabsListRef.value || e.currentTarget
    if (!el) return
    if (e.deltaY !== 0) {
      e.preventDefault()
      el.scrollLeft += e.deltaY
    }
  }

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
    const existing = openTabs.value.find((t) => t.id === tabId)
    if (existing) {
      activeRightTabId.value = tabId
      if (!existing.rows || !existing.rows.length) {
        fetchTableData?.(existing)
      }
      return
    }

    const newTab = reactive({
      id: tabId,
      connId: conn.id,
      connName: conn.name,
      dbType: conn.type || '',
      type: 'table-data',
      title: `${tableName}`,
      database: dbName,
      table: tableName,
      loading: false,
      page: 1,
      pageSize: readSavedPageSize(),
      sortCol: '',
      sortDir: 'ASC',
      filter: '',
      columns: [],
      columnTypes: [],
      columnComments: {},
      primaryKeys: [],
      rows: [],
      totalRows: 0,
      totalRowsEstimated: false,
      executionMs: 0,
      selectedRows: [],
      lastSelectedRowIdx: null,
      activeCell: null,
      cellRange: null,
      rangeFocus: null,
      undoStack: [],
      newDraftRows: [],
      dirtyCells: {},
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
      fetchTableData?.(newTab)
    })
  }

  function openTableSchemaTab(conn, dbName, tableName) {
    selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
    const tabId = `schema_${conn.id}_${dbName}_${tableName}`
    const existing = openTabs.value.find((t) => t.id === tabId)
    if (existing) {
      activeRightTabId.value = tabId
      if (!existing.schema) {
        fetchTableSchema?.(existing)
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
      fetchTableSchema?.(newTab)
    })
  }

  function openDbOverviewTab(conn, dbName) {
    const tabId = `db_overview_${conn.id}_${dbName}`
    const existing = openTabs.value.find((t) => t.id === tabId)
    if (existing) {
      activeRightTabId.value = tabId
      loadTables?.(conn.id, dbName)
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
    loadTables?.(conn.id, dbName)
  }

  function handleDbNodeClick(conn, dbName) {
    selectedTreeKey.value = `${conn.id}:${dbName}`
    const state = getConnState?.(conn.id)
    if (state) {
      if (!state.expandedDbs) state.expandedDbs = {}
      if (!state.expandedDbs[dbName]) {
        state.expandedDbs[dbName] = true
        loadTables?.(conn.id, dbName)
      }
    }
    openDbOverviewTab(conn, dbName)
  }

  function openSqlConsoleTab(conn, dbName = '', initialSql = '', customTitle = '') {
    const count = openTabs.value.filter((t) => t.type === 'sql-console').length + 1
    const tabId = `console_${conn.id}_${Date.now()}`
    const newTab = reactive({
      id: tabId,
      connId: conn.id,
      connName: conn.name,
      type: 'sql-console',
      title: customTitle || `查询 [${conn.name}] #${count}`,
      database: dbName || conn.database || '',
      sqlText: initialSql || readSqlDraft(conn.id) || 'SELECT 1;',
      loading: false,
      result: null,
      history: [],
    })
    openTabs.value.push(newTab)
    activeRightTabId.value = tabId
  }

  function openQueryForTable(tab) {
    if (!tab) return
    const conn = { id: tab.connId, name: tab.connName, database: tab.database }
    const tblName = tab.table ? escapeSqlIdent(tab.table) : ''
    const where = tab.filter ? tab.filter.trim() : ''

    let sql = ''
    if (where) {
      const whereClause = where.toUpperCase().startsWith('WHERE') ? where : `WHERE ${where}`
      sql = `SELECT * FROM ${tblName}\n${whereClause}`
    } else {
      sql = `SELECT * FROM ${tblName}`
    }

    if (tab.sortCol) {
      sql += `\nORDER BY ${escapeSqlIdent(tab.sortCol)} ${tab.sortDir || 'ASC'}`
    }

    sql += ';'

    const customTitle = `查询: ${tab.table}`
    openSqlConsoleTab(conn, tab.database, sql, customTitle)
    showToast?.(where ? `已带上筛选条件「${where}」新建查询` : `已基于表「${tab.table}」新建查询`, 'info')
  }

  function closeTab(tabId) {
    const idx = openTabs.value.findIndex((t) => t.id === tabId)
    if (idx === -1) return
    openTabs.value.splice(idx, 1)
    if (activeRightTabId.value === tabId) {
      const next = openTabs.value[idx] || openTabs.value[idx - 1]
      activeRightTabId.value = next ? next.id : ''
    }
  }

  // 标签页右键菜单状态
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

  function closeOtherTabs(targetTabId) {
    const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
    if (!id) return
    openTabs.value = openTabs.value.filter((t) => t.id === id)
    activeRightTabId.value = id
    closeTabContextMenu()
  }

  function closeTabsToRight(targetTabId) {
    const id = targetTabId || tabContextMenu.tab?.id || activeRightTabId.value
    const idx = openTabs.value.findIndex((t) => t.id === id)
    if (idx === -1) return
    const currentActiveIdx = openTabs.value.findIndex((t) => t.id === activeRightTabId.value)
    openTabs.value = openTabs.value.slice(0, idx + 1)
    if (currentActiveIdx > idx) {
      activeRightTabId.value = id
    }
    closeTabContextMenu()
  }

  function closeAllTabs() {
    openTabs.value = []
    activeRightTabId.value = ''
    closeTabContextMenu()
  }

  function handleGlobalClickForTabs(e) {
    if (tabContextMenu.visible) {
      if (!e?.target?.closest || !e.target.closest('.tab-context-menu')) {
        closeTabContextMenu()
      }
    }
  }

  let draftSaveTimer = null
  watch(
    () => (currentTab.value?.type === 'sql-console' ? { id: currentTab.value.connId, sql: currentTab.value.sqlText } : null),
    (next) => {
      if (!next || !next.id) return
      if (draftSaveTimer) clearTimeout(draftSaveTimer)
      draftSaveTimer = setTimeout(() => {
        persistSqlDraft(next.id, next.sql)
      }, 400)
    },
  )
  if (getCurrentInstance() && typeof onUnmounted === 'function') {
    onUnmounted(() => {
      if (draftSaveTimer) {
        clearTimeout(draftSaveTimer)
        draftSaveTimer = null
      }
      if (currentTab.value?.type === 'sql-console' && currentTab.value.connId) {
        persistSqlDraft(currentTab.value.connId, currentTab.value.sqlText)
      }
    })
  }

  return {
    openTabs,
    activeRightTabId,
    currentTab,
    selectedTreeKey,
    tabsListRef,
    scrollToActiveTab,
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
  }
}
