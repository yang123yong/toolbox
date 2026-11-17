import { readProfiles, saveProfiles } from '../../../utils/secureProfiles.js'
// 业务逻辑组合式函数：负责连接配置的本地持久化存储(LocalStorage)、实时网络连通探测与库表元数据展开树
import { useToolFeedback } from '../../../composables/toolFeedback.js'
import { ref, reactive, computed, watch, getCurrentScope, onScopeDispose } from 'vue'
import { fuzzyMatch } from '../../../utils/fuzzyMatch.js'

export function useConnectionTree({ silentRun, showToast, openTabs }) {
let loaded = false
const feedback = useToolFeedback('database-client')
const STORAGE_KEY = 'toolbox_database_bookmarks'
const connections = ref([])
const activeConnId = ref('')
const connectionFilter = ref('')
const connectingConnId = ref('')
const isTestingConn = ref(false)


// 连接运行时状态字典: { [connId]: { isConnected, databases: [], tablesMap: { [db]: [] }, expandedDbs: { [db]: bool }, expanded: true } }
const connStates = reactive({})
watch(() => [connectingConnId.value, Object.values(connStates).filter(s => s.isConnected).length], ([connecting, count]) => {
  feedback.connection = connecting ? 'connecting' : count ? 'connected' : 'disconnected'
  feedback.connectionText = connecting ? '正在连接…' : count ? count + ' 个连接已建立' : '未连接'
}, {immediate: true})

function getConnState(connId) {
  if (!connStates[connId]) {
    connStates[connId] = {
      isConnected: false,
      expanded: false,
      databases: [],
      tablesMap: {}, // dbName -> [TableMeta]
      expandedDbs: {}, // dbName -> bool
      loading: false,
      error: '',
    }
  }
  if (!connStates[connId].expandedDbs) {
    connStates[connId].expandedDbs = {}
  }
  if (!connStates[connId].tablesMap) {
    connStates[connId].tablesMap = {}
  }
  return connStates[connId]
}

async function loadConnections() {
  try {
    const raw = await readProfiles(STORAGE_KEY, null)
    loaded = true
    if (raw) {
      connections.value = raw
    }
  } catch (e) {
    showToast('读取连接配置失败：' + e.message, 'error'); return
  }
  if (!connections.value.length) {
    // 默认提供一个本地 MySQL 和 SQLite 示例
    connections.value = [
      {
        id: 'conn_default_mysql',
        name: '本地 MySQL 实例',
        type: 'mysql',
        host: '127.0.0.1',
        port: 3306,
        username: 'root',
        password: '',
        database: '',
        timeout: 5000,
      },
    ]
  }
}

async function saveConnections() {
  if (!loaded) throw new Error('连接配置尚未成功读取，请重新打开工具后重试')
  try {
    await saveProfiles('database-client', STORAGE_KEY, connections.value)
  } catch (e) {
    throw e
  }
}

if (typeof window !== 'undefined') {
  const restored = () => loadConnections()
  window.addEventListener('toolbox:data-restored', restored)
  if (getCurrentScope()) onScopeDispose(() => window.removeEventListener('toolbox:data-restored', restored))
}



const deleteConnModal = reactive({
  visible: false,
  conn: null,
})

function deleteConn(conn) {
  deleteConnModal.conn = conn
  deleteConnModal.visible = true
}

async function confirmDeleteConn() {
  const conn = deleteConnModal.conn
  if (!conn) {
    deleteConnModal.visible = false
    return
  }
  // 断开
  disconnectConn(conn.id)
  const previous = connections.value
  connections.value = connections.value.filter(c => c.id !== conn.id)
  try { await saveConnections() } catch { connections.value = previous; return }
  // 关闭属于该连接的所有 Tabs
  openTabs.value = openTabs.value.filter(t => t.connId !== conn.id)
  showToast('已移除连接', 'info')
  deleteConnModal.visible = false
  deleteConnModal.conn = null
}


async function connectConn(conn) {
  const state = getConnState(conn.id)
  state.loading = true
  state.error = ''
  connectingConnId.value = conn.id

  try {
    const res = await silentRun({
      action: 'connect',
      options: {
        id: conn.id,
        name: conn.name,
        type: conn.type,
        host: conn.host,
        port: conn.port,
        username: conn.username,
        password: conn.password,
        database: conn.database,
        filePath: conn.filePath,
        timeout: conn.timeout,
      },
    }, {throwOnError: true})

    const isOk = res && (res.ok === true || res.connected === true)
    if (isOk) {
      state.isConnected = true
      state.expanded = true
      state.error = ''
      activeConnId.value = conn.id
      // 加载数据库列表
      await loadDatabases(conn.id)
      showToast(`已成功连接至 ${conn.name}`, 'success')
    } else {
      state.isConnected = false
      state.error = res?.error || res?.message || '连接失败，请检查服务是否启动或密码是否正确'
      showToast(`连接失败: ${state.error}`, 'error')
    }
  } catch (err) {
    state.isConnected = false
    state.error = err?.message || '连接异常'
    showToast(`连接异常: ${state.error}`, 'error')
  } finally {
    state.loading = false
    connectingConnId.value = ''
  }
}

async function disconnectConn(connId) {
  const state = getConnState(connId)
  try {
    await silentRun({ action: 'disconnect', connId }, {throwOnError: true})
  } catch (error) { showToast('断开失败：' + error.message, 'error'); return }
  state.isConnected = false
  state.databases = []
  state.tablesMap = {}
  state.expandedDbs = {}
  showToast('已断开连接', 'info')
}

function toggleDbExpand(connId, dbName) {
  const state = getConnState(connId)
  if (!state.expandedDbs) state.expandedDbs = {}
  state.expandedDbs[dbName] = !state.expandedDbs[dbName]
  if (state.expandedDbs[dbName]) {
    loadTables(connId, dbName)
  }
}

async function loadDatabases(connId) {
  const state = getConnState(connId)
  const conn = getConnectionById(connId)
  try {
    const res = await silentRun({ action: 'list-databases', connId }, { throwOnError: true })
    const list = Array.isArray(res) ? res : (res?.databases || [])
    state.databases = list
    // 若配置了特定 database 或只有一个数据库(如 SQLite)，默认展开并预加载 tables
    const targetDb = conn?.database && list.includes(conn.database)
      ? conn.database
      : (list.length === 1 ? list[0] : null)
    if (targetDb) {
      if (!state.expandedDbs) state.expandedDbs = {}
      state.expandedDbs[targetDb] = true
      await loadTables(connId, targetDb)
    }
  } catch (e) {
    console.error('加载数据库列表失败', e)
  }
}

const loadingTablesKeys = new Set()
async function loadTables(connId, dbName) {
  const key = `${connId}:${dbName}`
  if (loadingTablesKeys.has(key)) return
  const state = getConnState(connId)
  loadingTablesKeys.add(key)
  try {
    const res = await silentRun({ action: 'list-tables', connId, database: dbName }, { throwOnError: true })
    const tables = Array.isArray(res) ? res : (res?.tables || [])
    state.tablesMap[dbName] = tables
  } catch (e) {
    console.error('加载表失败', e)
  } finally {
    loadingTablesKeys.delete(key)
  }
}

async function refreshDatabaseTables(conn, dbName) {
  const connId = typeof conn === 'object' ? conn?.id : conn
  if (!connId || !dbName) return
  await loadTables(connId, dbName)
}

function toggleConnExpand(conn) {
  const state = getConnState(conn.id)
  if (!state.isConnected) {
    connectConn(conn)
    return
  }
  state.expanded = !state.expanded
}

// 搜索时异步预拉取尚未拉取表元数据的数据库，确保跨库搜索表名即时生效
let searchPreloadTimer = null
watch(connectionFilter, (val) => {
  const q = val.trim()
  if (!q) return
  if (searchPreloadTimer) clearTimeout(searchPreloadTimer)
  searchPreloadTimer = setTimeout(() => {
    for (const conn of connections.value) {
      const state = connStates[conn.id]
      if (state && state.isConnected && Array.isArray(state.databases)) {
        for (const dbName of state.databases) {
          if (!state.tablesMap?.[dbName]) {
            loadTables(conn.id, dbName)
          }
        }
      }
    }
  }, 120)
})

// 判定连接本身是否匹配
function connSelfMatches(conn, q) {
  if (!q) return true
  if (fuzzyMatch(q, conn.name)) return true
  if (fuzzyMatch(q, conn.type)) return true
  if (conn.host && fuzzyMatch(q, conn.host)) return true
  if (conn.database && fuzzyMatch(q, conn.database)) return true
  if (conn.filePath && fuzzyMatch(q, conn.filePath)) return true
  return false
}

// 判定数据库本身是否匹配
function dbSelfMatches(dbName, q) {
  if (!q) return true
  return fuzzyMatch(q, dbName)
}

// 判定数据表本身是否匹配 (支持表名与表注释)
function tableSelfMatches(table, q) {
  if (!q) return true
  if (fuzzyMatch(q, table.name)) return true
  if (table.comment && fuzzyMatch(q, table.comment)) return true
  return false
}

// 判定数据库及其子表是否匹配
function dbMatches(connId, dbName, q) {
  if (!q) return true
  if (dbSelfMatches(dbName, q)) return true
  const tables = getConnState(connId).tablesMap?.[dbName] || []
  return tables.some(t => tableSelfMatches(t, q))
}

// 判定连接及其子库、子表是否匹配
function connMatches(conn, q) {
  if (!q) return true
  if (connSelfMatches(conn, q)) return true
  const state = getConnState(conn.id)
  if (state.isConnected && state.databases?.length) {
    return state.databases.some(dbName => dbMatches(conn.id, dbName, q))
  }
  return false
}

// 过滤后的连接树 (只要连接名、子库名或子表名命中任一，即可保留该连接)
const filteredConnections = computed(() => {
  const q = connectionFilter.value.trim()
  if (!q) return connections.value
  return connections.value.filter(c => connMatches(c, q))
})

// 过滤后的数据库列表 (在搜索时自动筛选命中该词的库，或包含命中表的库)
function getFilteredDatabases(connId) {
  const state = getConnState(connId)
  const dbs = state.databases || []
  const q = connectionFilter.value.trim()
  if (!q) return dbs
  const conn = getConnectionById(connId)
  const hasSpecificMatch = dbs.some(db => dbMatches(connId, db, q))
  if (hasSpecificMatch) {
    return dbs.filter(db => dbMatches(connId, db, q))
  }
  if (conn && connSelfMatches(conn, q)) {
    return dbs
  }
  return dbs.filter(db => dbMatches(connId, db, q))
}

// 过滤后的数据表列表 (在搜索时筛选表名或表注释命中的表)
function getFilteredTables(connId, dbName) {
  const state = getConnState(connId)
  const tables = state.tablesMap?.[dbName] || []
  const q = connectionFilter.value.trim()
  if (!q) return tables
  const matchedTables = tables.filter(t => tableSelfMatches(t, q))
  if (matchedTables.length > 0) {
    return matchedTables
  }
  if (dbSelfMatches(dbName, q)) {
    return tables
  }
  const conn = getConnectionById(connId)
  if (conn && connSelfMatches(conn, q)) {
    return tables
  }
  return matchedTables
}

// 判定数据库是否展开：在搜索模式下，如果该库包含命中表，则智能自动展开
function isDbExpanded(connId, dbName) {
  const q = connectionFilter.value.trim()
  if (q) {
    const state = getConnState(connId)
    const tables = state.tablesMap?.[dbName] || []
    if (tables.some(t => tableSelfMatches(t, q))) {
      return true
    }
  }
  return Boolean(getConnState(connId).expandedDbs?.[dbName])
}

// 判定连接是否展开：在搜索模式下，如果该连接包含命中库或命中表，则智能自动展开
function isConnExpanded(connId) {
  const q = connectionFilter.value.trim()
  if (q) {
    const state = getConnState(connId)
    if (state.isConnected) {
      const dbs = state.databases || []
      if (dbs.some(db => dbMatches(connId, db, q))) {
        return true
      }
    }
  }
  return Boolean(getConnState(connId).expanded)
}

function getConnectionById(connId) {
  return connections.value.find(c => c.id === connId) || null
}

  return {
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
    isConnExpanded,
    getFilteredDatabases,
    getFilteredTables,
    toggleDbExpand,
    loadDatabases,
    loadTables,
    refreshDatabaseTables,
    toggleConnExpand,
    filteredConnections,
  }
}
