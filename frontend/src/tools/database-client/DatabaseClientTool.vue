<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { RunTool } from '@wailsjs/go/main/App'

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
// 1. 连接管理与持久化 (LocalStorage)
// ==========================================
const STORAGE_KEY = 'toolbox_database_bookmarks'
const connections = ref([])
const activeConnId = ref('')
const connectionFilter = ref('')
const connectingConnId = ref('')
const isTestingConn = ref(false)

// 模态框状态
const showConnModal = ref(false)
const isEditingConn = ref(false)

const connForm = reactive({
  id: '',
  name: '',
  type: 'mysql', // 'mysql' | 'sqlite'
  host: '127.0.0.1',
  port: 3306,
  username: 'root',
  password: '',
  database: '',
  filePath: '',
  timeout: 5000,
})

// 连接运行时状态字典: { [connId]: { isConnected, databases: [], tablesMap: { [db]: [] }, expanded: true } }
const connStates = reactive({})

function getConnState(connId) {
  if (!connStates[connId]) {
    connStates[connId] = {
      isConnected: false,
      expanded: false,
      databases: [],
      tablesMap: {}, // dbName -> [TableMeta]
      loading: false,
      error: '',
    }
  }
  return connStates[connId]
}

function loadConnections() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      connections.value = JSON.parse(raw)
    }
  } catch (e) {
    console.error('加载数据库连接配置失败', e)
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
    saveConnections()
  }
}

function saveConnections() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(connections.value))
  } catch (e) {
    console.error('保存数据库连接配置失败', e)
  }
}

function openAddConnModal(type = 'mysql') {
  isEditingConn.value = false
  connForm.id = 'conn_' + Date.now()
  connForm.type = type
  connForm.name = type === 'mysql' ? 'MySQL 连接' : 'SQLite 本地库'
  connForm.host = '127.0.0.1'
  connForm.port = 3306
  connForm.username = 'root'
  connForm.password = ''
  connForm.database = ''
  connForm.filePath = ''
  connForm.timeout = 5000
  showConnModal.value = true
}

function openEditConnModal(conn) {
  isEditingConn.value = true
  connForm.id = conn.id
  connForm.type = conn.type || 'mysql'
  connForm.name = conn.name
  connForm.host = conn.host || '127.0.0.1'
  connForm.port = conn.port || 3306
  connForm.username = conn.username || ''
  connForm.password = conn.password || ''
  connForm.database = conn.database || ''
  connForm.filePath = conn.filePath || ''
  connForm.timeout = conn.timeout || 5000
  showConnModal.value = true
}

async function saveConnModal() {
  if (!connForm.name.trim()) {
    showToast('请输入连接名称', 'warning')
    return
  }
  if (connForm.type === 'sqlite' && !connForm.filePath.trim()) {
    showToast('请输入 SQLite 文件路径', 'warning')
    return
  }
  if (connForm.type === 'mysql' && (!connForm.host.trim() || !connForm.port)) {
    showToast('请输入完整的主机和端口', 'warning')
    return
  }

  const payload = {
    id: connForm.id,
    name: connForm.name.trim(),
    type: connForm.type,
    host: connForm.host.trim(),
    port: Number(connForm.port) || 3306,
    username: connForm.username.trim(),
    password: connForm.password,
    database: connForm.database.trim(),
    filePath: connForm.filePath.trim(),
    timeout: Number(connForm.timeout) || 5000,
  }

  if (isEditingConn.value) {
    const idx = connections.value.findIndex(c => c.id === payload.id)
    if (idx !== -1) {
      connections.value[idx] = payload
    }
  } else {
    connections.value.push(payload)
  }
  saveConnections()
  showConnModal.value = false
  showToast('连接已保存，正在尝试连接...', 'info')
  // 立即尝试建立连接
  connectConn(payload)
}

const deleteConnModal = reactive({
  visible: false,
  conn: null,
})

function deleteConn(conn) {
  deleteConnModal.conn = conn
  deleteConnModal.visible = true
}

function confirmDeleteConn() {
  const conn = deleteConnModal.conn
  if (!conn) {
    deleteConnModal.visible = false
    return
  }
  // 断开
  disconnectConn(conn.id)
  connections.value = connections.value.filter(c => c.id !== conn.id)
  saveConnections()
  // 关闭属于该连接的所有 Tabs
  openTabs.value = openTabs.value.filter(t => t.connId !== conn.id)
  showToast('已移除连接', 'info')
  deleteConnModal.visible = false
  deleteConnModal.conn = null
}

// ==========================================
// 2. 后端通信：连接 / 测试 / 浏览库表
// ==========================================
async function testConnection() {
  isTestingConn.value = true
  try {
    const res = await silentRun({
      action: 'test-connect',
      options: {
        type: connForm.type,
        host: connForm.host.trim(),
        port: Number(connForm.port) || 3306,
        username: connForm.username.trim(),
        password: connForm.password,
        database: connForm.database.trim(),
        filePath: connForm.filePath.trim(),
        timeout: Number(connForm.timeout) || 5000,
      },
    })
    const isOk = res && (res.ok === true || res.connected === true)
    if (isOk) {
      showToast(`连接测试成功！(${res.message || '网络与凭证正常'})`, 'success')
    } else {
      const errMsg = res?.error || res?.message || '无法连接，请检查主机、端口与密码'
      showToast(`连接测试失败: ${errMsg}`, 'error')
    }
  } catch (err) {
    showToast(`连接测试异常: ${err?.message || err}`, 'error')
  } finally {
    isTestingConn.value = false
  }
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
    })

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
    await silentRun({ action: 'disconnect', connId })
  } catch (_) {}
  state.isConnected = false
  state.databases = []
  state.tablesMap = {}
  showToast('已断开连接', 'info')
}

// 数据库展开状态集合: Set("${connId}_${dbName}")
const expandedDbs = reactive(new Set())

function isDbExpanded(connId, dbName) {
  return expandedDbs.has(`${connId}_${dbName}`)
}

function toggleDbExpand(connId, dbName) {
  const key = `${connId}_${dbName}`
  if (expandedDbs.has(key)) {
    expandedDbs.delete(key)
  } else {
    expandedDbs.add(key)
    loadTables(connId, dbName)
  }
}

async function loadDatabases(connId) {
  const state = getConnState(connId)
  try {
    const res = await silentRun({ action: 'list-databases', connId })
    const list = Array.isArray(res) ? res : (res?.databases || [])
    state.databases = list
    // 如果只有一个数据库(如 SQLite 或单一指定的 MySQL)，默认展开并加载 tables
    if (list.length === 1) {
      expandedDbs.add(`${connId}_${list[0]}`)
      await loadTables(connId, list[0])
    }
  } catch (e) {
    console.error('加载数据库列表失败', e)
  }
}

async function loadTables(connId, dbName) {
  const state = getConnState(connId)
  try {
    const res = await silentRun({ action: 'list-tables', connId, database: dbName })
    const tables = Array.isArray(res) ? res : (res?.tables || [])
    state.tablesMap[dbName] = tables
  } catch (e) {
    console.error('加载表失败', e)
  }
}

function toggleConnExpand(conn) {
  const state = getConnState(conn.id)
  if (!state.isConnected) {
    connectConn(conn)
    return
  }
  state.expanded = !state.expanded
}

// 过滤后的连接树
const filteredConnections = computed(() => {
  const q = connectionFilter.value.trim().toLowerCase()
  if (!q) return connections.value
  return connections.value.filter(c => {
    if (c.name.toLowerCase().includes(q)) return true
    if (c.type.toLowerCase().includes(q)) return true
    if (c.host && c.host.toLowerCase().includes(q)) return true
    if (c.database && c.database.toLowerCase().includes(q)) return true
    if (c.filePath && c.filePath.toLowerCase().includes(q)) return true
    return false
  })
})

// ==========================================
// 3. 多 Tab 工作区状态管理
// ==========================================
// Tab 结构: { id, connId, connName, type: 'table-data'|'table-schema'|'sql-console', title, database, table, state }
const openTabs = ref([])
const activeRightTabId = ref('')

const currentTab = computed(() => {
  return openTabs.value.find(t => t.id === activeRightTabId.value) || null
})

// 树节点选中高亮状态
const selectedTreeKey = ref('')

function isTableActive(connId, dbName, tableName) {
  if (currentTab.value) {
    const t = currentTab.value
    if (t.connId === connId && t.database === dbName) {
      if (t.table === tableName || t.originalTableName === tableName) {
        return true
      }
    }
  }
  return selectedTreeKey.value === `${connId}:${dbName}:${tableName}`
}

function isDbActive(connId, dbName) {
  if (currentTab.value) {
    const t = currentTab.value
    if (t.connId === connId && t.database === dbName) {
      return true
    }
  }
  return selectedTreeKey.value === `${connId}:${dbName}`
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

// ==========================================
// 表结构与索引设计器 (针对 MySQL 深度支持)
// ==========================================
const MYSQL_DEFAULT_LENGTH_MAP = {
  VARCHAR: '255',
  CHAR: '32',
  INT: '11',
  INTEGER: '11',
  BIGINT: '20',
  TINYINT: '4',
  SMALLINT: '6',
  MEDIUMINT: '9',
  DECIMAL: '10,2',
  BIT: '1',
  BINARY: '16',
  VARBINARY: '255',
}

const MYSQL_NO_LENGTH_TYPES = new Set([
  'TEXT', 'MEDIUMTEXT', 'LONGTEXT', 'TINYTEXT',
  'BLOB', 'LONGBLOB', 'MEDIUMBLOB', 'TINYBLOB',
  'JSON', 'DATE', 'DATETIME', 'TIMESTAMP', 'TIME', 'YEAR',
  'BOOLEAN', 'BOOL', 'FLOAT', 'DOUBLE',
  'GEOMETRY', 'POINT', 'LINESTRING', 'POLYGON'
])

const MYSQL_TYPE_GROUPS = [
  {
    group: '⭐ 常用类型 (Common)',
    types: [
      { value: 'INT', label: 'INT (常用标准整数, 长度 11)' },
      { value: 'BIGINT', label: 'BIGINT (大整数/主键推荐, 长度 20)' },
      { value: 'VARCHAR', label: 'VARCHAR (变长文本, 长度 255)' },
      { value: 'DATETIME', label: 'DATETIME (日期时间, 无需长度)' },
      { value: 'TEXT', label: 'TEXT (长文本, 无需长度)' },
      { value: 'DECIMAL', label: 'DECIMAL (高精度数值/金额, 精度 10,2)' },
      { value: 'TINYINT', label: 'TINYINT (状态/布尔, 长度 4)' },
      { value: 'TIMESTAMP', label: 'TIMESTAMP (时间戳, 无需长度)' },
      { value: 'JSON', label: 'JSON (JSON 文档, 无需长度)' },
      { value: 'DATE', label: 'DATE (年月日, 无需长度)' }
    ]
  },
  {
    group: '🔢 整数数值型 (Numeric)',
    types: [
      { value: 'TINYINT', label: 'TINYINT (1字节, 默认长度 4)' },
      { value: 'SMALLINT', label: 'SMALLINT (2字节, 默认长度 6)' },
      { value: 'MEDIUMINT', label: 'MEDIUMINT (3字节, 默认长度 9)' },
      { value: 'INT', label: 'INT / INTEGER (4字节, 默认长度 11)' },
      { value: 'BIGINT', label: 'BIGINT (8字节, 默认长度 20)' },
      { value: 'DECIMAL', label: 'DECIMAL (高精度定点/金额, 默认精度 10,2)' },
      { value: 'FLOAT', label: 'FLOAT (单精度浮点)' },
      { value: 'DOUBLE', label: 'DOUBLE (双精度浮点)' },
      { value: 'BIT', label: 'BIT (位字段, 默认长度 1)' },
      { value: 'BOOLEAN', label: 'BOOLEAN (布尔型)' }
    ]
  },
  {
    group: '🔤 字符串与文本型 (String/Text)',
    types: [
      { value: 'VARCHAR', label: 'VARCHAR (变长文本, 默认长度 255)' },
      { value: 'CHAR', label: 'CHAR (定长字符串, 默认长度 32)' },
      { value: 'TEXT', label: 'TEXT (标准文本 64KB)' },
      { value: 'TINYTEXT', label: 'TINYTEXT (微型文本 255B)' },
      { value: 'MEDIUMTEXT', label: 'MEDIUMTEXT (中型文本 16MB)' },
      { value: 'LONGTEXT', label: 'LONGTEXT (超大文本 4GB)' },
      { value: 'JSON', label: 'JSON (原生 JSON 数据)' },
      { value: 'ENUM', label: 'ENUM (枚举类型)' },
      { value: 'SET', label: 'SET (集合类型)' }
    ]
  },
  {
    group: '📅 日期与时间型 (Date/Time)',
    types: [
      { value: 'DATETIME', label: 'DATETIME (日期时间, 1000~9999年)' },
      { value: 'TIMESTAMP', label: 'TIMESTAMP (时间戳, 1970~2038年)' },
      { value: 'DATE', label: 'DATE (年月日)' },
      { value: 'TIME', label: 'TIME (时分秒)' },
      { value: 'YEAR', label: 'YEAR (年份)' }
    ]
  },
  {
    group: '💾 二进制与对象 (Binary/Blob)',
    types: [
      { value: 'BLOB', label: 'BLOB (二进制对象 64KB)' },
      { value: 'TINYBLOB', label: 'TINYBLOB (微型二进制 255B)' },
      { value: 'MEDIUMBLOB', label: 'MEDIUMBLOB (中型二进制 16MB)' },
      { value: 'LONGBLOB', label: 'LONGBLOB (超大二进制 4GB)' },
      { value: 'BINARY', label: 'BINARY (定长二进制, 默认长度 16)' },
      { value: 'VARBINARY', label: 'VARBINARY (变长二进制, 默认长度 255)' }
    ]
  },
  {
    group: '🌐 空间地理型 (Spatial)',
    types: [
      { value: 'GEOMETRY', label: 'GEOMETRY (几何数据)' },
      { value: 'POINT', label: 'POINT (坐标点)' },
      { value: 'LINESTRING', label: 'LINESTRING (线条)' },
      { value: 'POLYGON', label: 'POLYGON (多边形)' }
    ]
  }
]

const ALL_KNOWN_MYSQL_TYPES = new Set(
  MYSQL_TYPE_GROUPS.flatMap(g => g.types.map(t => t.value.toUpperCase()))
)

function onDesignColTypeChange(col) {
  if (!col.type) return
  const t = col.type.toUpperCase()
  if (MYSQL_NO_LENGTH_TYPES.has(t)) {
    col.length = ''
  } else if (MYSQL_DEFAULT_LENGTH_MAP[t]) {
    col.length = MYSQL_DEFAULT_LENGTH_MAP[t]
  }
}

const MYSQL_INDEX_TYPES = ['INDEX', 'UNIQUE', 'FULLTEXT']
const MYSQL_ENGINES = ['InnoDB', 'MyISAM', 'MEMORY']
const MYSQL_CHARSETS = [
  { charset: 'utf8mb4', collation: 'utf8mb4_general_ci' },
  { charset: 'utf8mb4', collation: 'utf8mb4_unicode_ci' },
  { charset: 'utf8', collation: 'utf8_general_ci' },
  { charset: 'latin1', collation: 'latin1_swedish_ci' },
  { charset: 'ascii', collation: 'ascii_general_ci' },
]

let designColAutoId = 1
let designIdxAutoId = 1

function openNewTableDesignTab(conn, dbName) {
  const tabId = `design_${conn.id}_${dbName}_new_${Date.now()}`
  const newTab = reactive({
    id: tabId,
    connId: conn.id,
    connName: conn.name,
    type: 'table-design',
    title: '新建表: (未命名)',
    database: dbName,
    table: '',
    originalTableName: '',
    isNew: true,
    loading: false,
    saving: false,
    activeSubTab: 'columns', // 'columns' | 'indexes' | 'options'
    columns: [
      {
        _id: designColAutoId++,
        name: 'id',
        type: 'BIGINT',
        length: '20',
        isNullable: false,
        isPrimaryKey: true,
        isAutoInc: true,
        defaultVal: '',
        comment: '主键ID',
        _originName: '',
      },
      {
        _id: designColAutoId++,
        name: 'created_at',
        type: 'DATETIME',
        length: '',
        isNullable: true,
        isPrimaryKey: false,
        isAutoInc: false,
        defaultVal: 'CURRENT_TIMESTAMP',
        comment: '创建时间',
        _originName: '',
      }
    ],
    indexes: [
      {
        _id: designIdxAutoId++,
        name: 'PRIMARY',
        type: 'PRIMARY',
        columns: ['id'],
        method: 'BTREE',
        comment: '',
        _originName: '',
      }
    ],
    options: {
      engine: 'InnoDB',
      charset: 'utf8mb4',
      collation: 'utf8mb4_general_ci',
      comment: '',
    },
    _originSnapshot: null,
    previewModal: {
      visible: false,
      sqlList: [],
      sqlText: '',
    }
  })
  openTabs.value.push(newTab)
  activeRightTabId.value = tabId
}

function openTableDesignTab(conn, dbName, tableName) {
  selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
  const tabId = `design_${conn.id}_${dbName}_${tableName}`
  const existing = openTabs.value.find(t => t.id === tabId)
  if (existing) {
    activeRightTabId.value = tabId
    return
  }
  const newTab = reactive({
    id: tabId,
    connId: conn.id,
    connName: conn.name,
    type: 'table-design',
    title: `设计: ${tableName}`,
    database: dbName,
    table: tableName,
    originalTableName: tableName,
    isNew: false,
    loading: true,
    saving: false,
    activeSubTab: 'columns',
    columns: [],
    indexes: [],
    options: {
      engine: 'InnoDB',
      charset: 'utf8mb4',
      collation: 'utf8mb4_general_ci',
      comment: '',
    },
    _originSnapshot: null,
    previewModal: {
      visible: false,
      sqlList: [],
      sqlText: '',
    }
  })
  openTabs.value.push(newTab)
  activeRightTabId.value = tabId
  nextTick(() => {
    loadTableDesignData(newTab)
  })
}

async function loadTableDesignData(tab) {
  tab.loading = true
  try {
    const res = await executeToolAction({
      action: 'get-table-schema',
      connId: tab.connId,
      database: tab.database,
      table: tab.originalTableName,
    })
    if (!res || !res.columns) {
      showToast('获取表结构失败', 'error')
      tab.loading = false
      return
    }

    // 1. 解析字段列表
    const cols = []
    for (const col of res.columns) {
      let typeName = 'VARCHAR'
      let length = ''
      const rawType = (col.type || '').trim()
      const match = rawType.match(/^([a-zA-Z]+)(?:\(([^)]+)\))?/i)
      if (match) {
        typeName = match[1].toUpperCase()
        length = match[2] || ''
      } else {
        typeName = rawType.toUpperCase()
      }

      cols.push({
        _id: designColAutoId++,
        name: col.name,
        type: typeName,
        length: length,
        isNullable: !!col.isNullable,
        isPrimaryKey: !!col.isPrimaryKey,
        isAutoInc: !!col.isAutoInc,
        defaultVal: col.defaultVal ?? '',
        comment: col.comment || '',
        _originName: col.name,
      })
    }
    tab.columns = cols

    // 2. 解析索引列表
    const idxList = []
    if (res.indexes && res.indexes.length) {
      for (const idx of res.indexes) {
        let idxType = 'INDEX'
        if (idx.isPrimary || idx.name === 'PRIMARY') {
          idxType = 'PRIMARY'
        } else if (idx.isUnique) {
          idxType = 'UNIQUE'
        }
        idxList.push({
          _id: designIdxAutoId++,
          name: idx.name,
          type: idxType,
          columns: [...(idx.columns || [])],
          method: 'BTREE',
          comment: '',
          _originName: idx.name,
        })
      }
    }
    tab.indexes = idxList

    // 3. 填充表属性
    tab.options = {
      engine: res.engine || 'InnoDB',
      charset: res.charset || 'utf8mb4',
      collation: res.collation || 'utf8mb4_general_ci',
      comment: res.comment || '',
    }

    // 4. 保存原始快照（深拷贝）
    tab._originSnapshot = JSON.parse(JSON.stringify({
      table: tab.table,
      columns: tab.columns,
      indexes: tab.indexes,
      options: tab.options,
    }))
  } catch (err) {
    console.error('加载设计表数据异常:', err)
    showToast(`加载设计表失败: ${err.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

function addDesignColumn(tab, afterIdx = -1) {
  const newCol = {
    _id: designColAutoId++,
    name: `col_${tab.columns.length + 1}`,
    type: 'VARCHAR',
    length: '255',
    isNullable: true,
    isPrimaryKey: false,
    isAutoInc: false,
    defaultVal: '',
    comment: '',
    _originName: '',
  }
  if (afterIdx >= 0 && afterIdx < tab.columns.length) {
    tab.columns.splice(afterIdx + 1, 0, newCol)
  } else {
    tab.columns.push(newCol)
  }
}

function removeDesignColumn(tab, idx) {
  if (tab.columns.length <= 1) {
    showToast('表至少保留一个字段', 'warning')
    return
  }
  const removed = tab.columns[idx]
  tab.columns.splice(idx, 1)
  if (removed.isPrimaryKey) {
    syncPrimaryIndexFromColumns(tab)
  }
}

function moveDesignColumnUp(tab, idx) {
  if (idx <= 0) return
  const temp = tab.columns[idx]
  tab.columns.splice(idx, 1)
  tab.columns.splice(idx - 1, 0, temp)
}

function moveDesignColumnDown(tab, idx) {
  if (idx >= tab.columns.length - 1) return
  const temp = tab.columns[idx]
  tab.columns.splice(idx, 1)
  tab.columns.splice(idx + 1, 0, temp)
}

function handleDesignColPkChange(tab, col) {
  if (col.isPrimaryKey) {
    col.isNullable = false
  }
  syncPrimaryIndexFromColumns(tab)
}

function syncPrimaryIndexFromColumns(tab) {
  const pkCols = tab.columns.filter(c => c.isPrimaryKey).map(c => c.name)
  const pkIdx = tab.indexes.find(i => i.type === 'PRIMARY' || i.name === 'PRIMARY')
  if (pkCols.length > 0) {
    if (pkIdx) {
      pkIdx.columns = [...pkCols]
    } else {
      tab.indexes.unshift({
        _id: designIdxAutoId++,
        name: 'PRIMARY',
        type: 'PRIMARY',
        columns: [...pkCols],
        method: 'BTREE',
        comment: '',
        _originName: '',
      })
    }
  } else {
    if (pkIdx) {
      const idxPos = tab.indexes.indexOf(pkIdx)
      if (idxPos !== -1) tab.indexes.splice(idxPos, 1)
    }
  }
}

function addDesignIndex(tab) {
  const defaultCol = tab.columns[0]?.name || ''
  const idxName = `idx_${defaultCol || 'col'}_${tab.indexes.length + 1}`
  tab.indexes.push({
    _id: designIdxAutoId++,
    name: idxName,
    type: 'INDEX',
    columns: defaultCol ? [defaultCol] : [],
    method: 'BTREE',
    comment: '',
    _originName: '',
  })
}

function removeDesignIndex(tab, idx) {
  tab.indexes.splice(idx, 1)
}

function toggleIndexColumnSelection(idx, colName) {
  if (!idx.columns) idx.columns = []
  const pos = idx.columns.indexOf(colName)
  if (pos !== -1) {
    idx.columns.splice(pos, 1)
  } else {
    idx.columns.push(colName)
  }
}

function formatDesignColSql(col) {
  const safeName = '`' + col.name.replace(/`/g, '``') + '`'
  let typeDef = col.type.toUpperCase()
  const noLenTypes = ['TEXT', 'MEDIUMTEXT', 'LONGTEXT', 'TINYTEXT', 'BLOB', 'LONGBLOB', 'JSON', 'DATE', 'DATETIME', 'TIMESTAMP', 'TIME', 'YEAR', 'BOOLEAN']
  if (col.length && !noLenTypes.includes(typeDef)) {
    typeDef += `(${col.length})`
  }
  let res = `${safeName} ${typeDef}`
  if (!col.isNullable) {
    res += ' NOT NULL'
  } else {
    res += ' NULL'
  }
  if (col.isAutoInc) {
    res += ' AUTO_INCREMENT'
  }
  if (col.defaultVal !== '' && col.defaultVal !== undefined && col.defaultVal !== null) {
    const defUpper = String(col.defaultVal).trim().toUpperCase()
    if (defUpper === 'NULL' || defUpper === 'CURRENT_TIMESTAMP' || defUpper === 'CURRENT_TIMESTAMP()' || defUpper === 'NOW()') {
      res += ` DEFAULT ${col.defaultVal}`
    } else {
      res += ` DEFAULT '${String(col.defaultVal).replace(/'/g, "''")}'`
    }
  }
  if (col.comment) {
    res += ` COMMENT '${String(col.comment).replace(/'/g, "''")}'`
  }
  return res
}

function generateDesignSql(tab) {
  const sqlList = []
  const dbSafe = '`' + tab.database.replace(/`/g, '``') + '`'
  const newTblName = (tab.table || '').trim()
  const newTblSafe = '`' + newTblName.replace(/`/g, '``') + '`'

  if (!newTblName) {
    throw new Error('表名不能为空')
  }
  if (!tab.columns.length) {
    throw new Error('表至少需包含一个字段')
  }

  // 检查字段名重复
  const colNames = tab.columns.map(c => c.name.trim().toLowerCase())
  const colNameSet = new Set(colNames)
  if (colNameSet.size !== colNames.length) {
    throw new Error('字段名不能重复，请检查字段列表')
  }

  if (tab.isNew) {
    // ======================== 新建表 ========================
    const lines = []
    // 1. 字段定义
    for (const col of tab.columns) {
      lines.push('  ' + formatDesignColSql(col))
    }
    // 2. 主键
    const pkCols = tab.columns.filter(c => c.isPrimaryKey).map(c => '`' + c.name.replace(/`/g, '``') + '`')
    if (pkCols.length > 0) {
      lines.push(`  PRIMARY KEY (${pkCols.join(', ')})`)
    }
    // 3. 其它索引
    const nonPkIdxs = tab.indexes.filter(i => i.type !== 'PRIMARY' && i.name !== 'PRIMARY')
    const newIdxNames = nonPkIdxs.map(i => (i.name || '').trim().toLowerCase())
    if (new Set(newIdxNames).size !== newIdxNames.length) {
      throw new Error('索引名称不能重复，请检查索引列表')
    }
    for (const idx of nonPkIdxs) {
      if (!idx.name || !idx.name.trim()) {
        throw new Error('索引列表中存在未填写名称的索引')
      }
      if (!idx.columns || !idx.columns.length) {
        throw new Error(`索引「${idx.name}」未勾选任何包含字段，请至少勾选一个字段`)
      }
      const idxColsSafe = idx.columns.map(c => '`' + c.replace(/`/g, '``') + '`').join(', ')
      const idxNameSafe = '`' + idx.name.trim().replace(/`/g, '``') + '`'
      const idxTypeStr = idx.type === 'UNIQUE' ? 'UNIQUE KEY ' : (idx.type === 'FULLTEXT' ? 'FULLTEXT KEY ' : 'KEY ')
      lines.push(`  ${idxTypeStr}${idxNameSafe} (${idxColsSafe})`)
    }

    let createSql = `CREATE TABLE ${dbSafe}.${newTblSafe} (\n${lines.join(',\n')}\n)`
    createSql += ` ENGINE=${tab.options.engine || 'InnoDB'}`
    if (tab.options.charset) {
      createSql += ` DEFAULT CHARSET=${tab.options.charset}`
    }
    if (tab.options.collation) {
      createSql += ` COLLATE=${tab.options.collation}`
    }
    if (tab.options.comment) {
      createSql += ` COMMENT='${String(tab.options.comment).replace(/'/g, "''")}'`
    }
    createSql += ';'
    sqlList.push(createSql)
    return sqlList
  }

  // ======================== 修改已有表 ========================
  const oldTblName = tab.originalTableName.trim()
  const oldTblSafe = '`' + oldTblName.replace(/`/g, '``') + '`'
  let targetTblSafe = oldTblSafe

  // 1. 重命名表
  if (newTblName !== oldTblName) {
    sqlList.push(`RENAME TABLE ${dbSafe}.${oldTblSafe} TO ${dbSafe}.${newTblSafe};`)
    targetTblSafe = newTblSafe
  }

  const originCols = tab._originSnapshot?.columns || []
  const originColMap = new Map()
  for (const oc of originCols) {
    originColMap.set(oc.name.toLowerCase(), oc)
  }

  const currentColMap = new Map()
  for (const cc of tab.columns) {
    currentColMap.set(cc.name.toLowerCase(), cc)
  }

  // 2. 字段删除 (原先存在但现在不存在)
  for (const oc of originCols) {
    const isRenamed = tab.columns.some(cc => cc._originName === oc.name && cc.name.toLowerCase() !== oc.name.toLowerCase())
    if (!currentColMap.has(oc.name.toLowerCase()) && !isRenamed) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP COLUMN \`${oc.name.replace(/`/g, '``')}\`;`)
    }
  }

  // 3. 字段新增与修改
  for (let i = 0; i < tab.columns.length; i++) {
    const col = tab.columns[i]
    const prevCol = i > 0 ? tab.columns[i - 1] : null
    const afterClause = prevCol ? ` AFTER \`${prevCol.name.replace(/`/g, '``')}\`` : ' FIRST'

    if (!col._originName) {
      // 新增列
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD COLUMN ${formatDesignColSql(col)}${afterClause};`)
    } else {
      const oc = originCols.find(o => o.name === col._originName)
      if (oc) {
        const nameChanged = col.name !== oc.name
        const defChanged = formatDesignColSql(col) !== formatDesignColSql(oc)
        if (nameChanged) {
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} CHANGE COLUMN \`${oc.name.replace(/`/g, '``')}\` ${formatDesignColSql(col)};`)
        } else if (defChanged) {
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} MODIFY COLUMN ${formatDesignColSql(col)};`)
        }
      }
    }
  }

  // 4. 主键比对
  const oldPkCols = originCols.filter(c => c.isPrimaryKey).map(c => c.name).sort().join(',')
  const newPkCols = tab.columns.filter(c => c.isPrimaryKey).map(c => c.name).sort().join(',')
  if (oldPkCols !== newPkCols) {
    const newPkColsArr = tab.columns.filter(c => c.isPrimaryKey).map(c => '`' + c.name.replace(/`/g, '``') + '`')
    if (oldPkCols) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP PRIMARY KEY;`)
    }
    if (newPkColsArr.length > 0) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD PRIMARY KEY (${newPkColsArr.join(', ')});`)
    }
  }

  // 5. 索引比对 (忽略 PRIMARY)
  const originIdxs = (tab._originSnapshot?.indexes || []).filter(i => i.type !== 'PRIMARY' && i.name !== 'PRIMARY')
  const currentIdxs = tab.indexes.filter(i => i.type !== 'PRIMARY' && i.name !== 'PRIMARY')

  const curIdxNames = currentIdxs.map(i => (i.name || '').trim().toLowerCase())
  if (new Set(curIdxNames).size !== curIdxNames.length) {
    throw new Error('索引名称不能重复，请检查索引列表')
  }

  for (const oi of originIdxs) {
    const stillExists = currentIdxs.some(ci => ci._originName === oi.name || ci.name.toLowerCase() === oi.name.toLowerCase())
    if (!stillExists) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP INDEX \`${oi.name.replace(/`/g, '``')}\`;`)
    }
  }

  for (const ci of currentIdxs) {
    if (!ci.name || !ci.name.trim()) {
      throw new Error('索引列表中存在未填写名称的索引')
    }
    if (!ci.columns || !ci.columns.length) {
      throw new Error(`索引「${ci.name}」未勾选任何包含字段，请至少勾选一个字段`)
    }
    const idxColsSafe = ci.columns.map(c => '`' + c.replace(/`/g, '``') + '`').join(', ')
    const idxNameSafe = '`' + ci.name.trim().replace(/`/g, '``') + '`'
    const idxTypeStr = ci.type === 'UNIQUE' ? 'UNIQUE KEY ' : (ci.type === 'FULLTEXT' ? 'FULLTEXT KEY ' : 'KEY ')

    if (!ci._originName) {
      sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD ${idxTypeStr}${idxNameSafe} (${idxColsSafe});`)
    } else {
      const oi = originIdxs.find(o => o.name === ci._originName)
      if (oi) {
        const oldDef = `${oi.name}|${oi.type}|${(oi.columns||[]).join(',')}`
        const newDef = `${ci.name}|${ci.type}|${(ci.columns||[]).join(',')}`
        if (oldDef !== newDef) {
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} DROP INDEX \`${oi.name.replace(/`/g, '``')}\`;`)
          sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ADD ${idxTypeStr}${idxNameSafe} (${idxColsSafe});`)
        }
      }
    }
  }

  // 6. 表选项比对
  const oldOpts = tab._originSnapshot?.options || {}
  const optAlters = []
  if (tab.options.comment !== oldOpts.comment) {
    optAlters.push(`COMMENT = '${String(tab.options.comment || '').replace(/'/g, "''")}'`)
  }
  if (tab.options.engine && tab.options.engine !== oldOpts.engine) {
    optAlters.push(`ENGINE = ${tab.options.engine}`)
  }
  if (optAlters.length > 0) {
    sqlList.push(`ALTER TABLE ${dbSafe}.${targetTblSafe} ${optAlters.join(', ')};`)
  }

  return sqlList
}

function onDesignCharsetChange(tab) {
  if (tab.options.charset === 'utf8') {
    tab.options.collation = 'utf8_general_ci'
  } else if (tab.options.charset === 'utf8mb4') {
    tab.options.collation = 'utf8mb4_general_ci'
  } else if (tab.options.charset === 'latin1') {
    tab.options.collation = 'latin1_swedish_ci'
  } else if (tab.options.charset === 'gbk') {
    tab.options.collation = 'gbk_chinese_ci'
  }
  refreshDesignModalSql(tab)
}

function refreshDesignModalSql(tab) {
  const tblName = (tab.table || '').trim()
  if (!tblName) {
    tab.previewModal.sqlList = []
    tab.previewModal.sqlText = '-- ⚠️ 请先在上方填写数据表名称以生成 DDL 语句'
    return
  }
  try {
    const sqlList = generateDesignSql(tab)
    tab.previewModal.sqlList = sqlList
    tab.previewModal.sqlText = sqlList.length > 0 ? sqlList.join('\n\n') : '-- ⚠️ 未检测到任何结构或属性变动'
  } catch (err) {
    tab.previewModal.sqlList = []
    tab.previewModal.sqlText = `-- ⚠️ 无法生成 DDL: ${err.message}`
  }
}

function handleSaveDesignTab(tab) {
  if (!tab.columns || !tab.columns.length) {
    showToast('数据表至少需包含一个字段', 'warning')
    return
  }
  for (let i = 0; i < tab.columns.length; i++) {
    const col = tab.columns[i]
    if (!col.name || !col.name.trim()) {
      showToast(`第 ${i + 1} 行字段名不能为空`, 'warning')
      return
    }
    if (!col.type || !col.type.trim()) {
      showToast(`字段「${col.name}」的数据类型不能为空`, 'warning')
      return
    }
  }

  refreshDesignModalSql(tab)
  tab.previewModal.visible = true
}

async function confirmExecuteDesignSql(tab) {
  const tblName = (tab.table || '').trim()
  if (!tblName) {
    showToast('请先输入数据表名称', 'warning')
    return
  }

  let sqlList = []
  try {
    sqlList = generateDesignSql(tab)
  } catch (err) {
    showToast(err.message, 'warning')
    return
  }

  if (!sqlList.length) {
    showToast('未检测到任何结构变动，无需保存', 'info')
    return
  }

  tab.saving = true
  try {
    for (const sql of sqlList) {
      await executeToolAction({
        action: 'exec-sql',
        connId: tab.connId,
        database: tab.database,
        sql: sql,
      })
    }

    showToast(tab.isNew ? '数据表创建成功！' : '表结构与索引保存成功！', 'success')
    tab.previewModal.visible = false

    // 刷新左侧库的表清单
    loadTables(tab.connId, tab.database)

    if (tab.isNew) {
      tab.isNew = false
      tab.originalTableName = tab.table
      tab.title = `设计: ${tab.table}`
    } else if (tab.originalTableName !== tab.table) {
      tab.originalTableName = tab.table
      tab.title = `设计: ${tab.table}`
    }
    await loadTableDesignData(tab)
  } catch (err) {
    console.error('执行 DDL 失败:', err)
    showToast(`执行 DDL 失败: ${err.message || err}`, 'error')
  } finally {
    tab.saving = false
  }
}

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
  if (!isDbExpanded(conn.id, dbName)) {
    expandedDbs.add(`${conn.id}_${dbName}`)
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

// ==========================================
// 4. 数据表格操作 (分页/排序/增删改/导出)
// ==========================================
async function fetchTableData(tab) {
  tab.loading = true
  tab.selectedRows = []
  tab.lastSelectedRowIdx = null
  tab.newDraftRows = []
  tab.dirtyCells = {}
  try {
    const res = await silentRun({
      action: 'get-table-data',
      connId: tab.connId,
      database: tab.database,
      table: tab.table,
      page: tab.page,
      pageSize: tab.pageSize,
      sortCol: tab.sortCol,
      sortDir: tab.sortDir,
      filter: tab.filter,
    })
    if (res) {
      tab.columns = res.columns || res.result?.columns || []
      tab.columnTypes = res.columnTypes || res.result?.columnTypes || []
      const typesMap = {}
      if (Array.isArray(tab.columns) && Array.isArray(tab.columnTypes)) {
        tab.columns.forEach((c, idx) => {
          typesMap[c] = (tab.columnTypes[idx] || '').toUpperCase()
        })
      }
      tab.columnTypesMap = typesMap
      tab.primaryKeys = res.primaryKeys || res.result?.primaryKeys || []
      tab.rows = res.rows || res.result?.rows || []
      tab.totalRows = res.totalRows ?? res.result?.totalRows ?? 0
      tab.executionMs = res.executionMs ?? res.result?.executionMs ?? 0
      if (tab.columns.length && (!tab.filterRules || !tab.filterRules.length)) {
        tab.filterRules = [createDefaultRule(tab, tab.columns[0])]
      }
      if (res.error) {
        showToast(`加载数据失败: ${res.error}`, 'error')
      }
    }
  } catch (err) {
    showToast(`加载数据失败: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

// ==========================================
// 4.1 可视化 WHERE 筛选器逻辑 (对标 Navicat / DBeaver)
// ==========================================
const FILTER_OPERATORS = [
  { value: '=', label: '等于' },
  { value: '!=', label: '不等于' },
  { value: '>', label: '大于' },
  { value: '>=', label: '大于等于' },
  { value: '<', label: '小于' },
  { value: '<=', label: '小于等于' },
  { value: 'BETWEEN', label: '介于 (BETWEEN)' },
  { value: 'LIKE', label: '包含' },
  { value: 'START_WITH', label: '开头是' },
  { value: 'END_WITH', label: '结尾是' },
  { value: 'IS NULL', label: '为空' },
  { value: 'IS NOT NULL', label: '不为空' },
  { value: 'IN', label: '在列表 (IN)' },
]

function isTimeField(colName, tab) {
  if (!colName) return false
  const rawType = tab?.columnTypesMap?.[colName] || ''
  if (rawType && /DATETIME|TIMESTAMP|DATE|TIME|YEAR/.test(rawType)) {
    return true
  }
  const name = colName.toLowerCase()
  return (
    /(time|date|timestamp|datetime|created_at|updated_at|addtime|updatetime|modtime|expire|birth)/.test(name) ||
    name.endsWith('_at') ||
    name.endsWith('_time') ||
    name.endsWith('_date')
  )
}

function createDefaultRule(tab, col) {
  const column = col || tab?.columns?.[0] || 'id'
  const isTime = isTimeField(column, tab)
  return {
    id: Date.now() + Math.random(),
    column,
    operator: '=',
    value: '',
    valueTo: '',
    useDateComponent: isTime,
    dateMode: 'datetime', // 'datetime' (带时分秒) | 'date' (仅年月日)
    enabled: true,
  }
}

function onRuleColumnChange(rule, tab) {
  const isTime = isTimeField(rule.column, tab)
  rule.useDateComponent = isTime
  if (isTime && !rule.dateMode) {
    rule.dateMode = 'datetime'
  }
}

function toggleRuleDateComponent(rule) {
  rule.useDateComponent = !rule.useDateComponent
  if (rule.useDateComponent && !rule.dateMode) {
    rule.dateMode = 'datetime'
  }
}

function toggleRuleDatePrecision(rule) {
  rule.dateMode = rule.dateMode === 'date' ? 'datetime' : 'date'
  if (rule.value && rule.dateMode === 'date' && rule.value.includes('T')) {
    rule.value = rule.value.split('T')[0]
  }
  if (rule.valueTo && rule.dateMode === 'date' && rule.valueTo.includes('T')) {
    rule.valueTo = rule.valueTo.split('T')[0]
  }
}

function formatSqlDateTime(val, dateMode) {
  if (!val) return ''
  let str = String(val).trim()
  if (str.includes('T')) {
    str = str.replace('T', ' ')
    // 如果没有秒数，补上 :00
    if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/.test(str)) {
      str += ':00'
    }
  }
  return str
}

function toggleFilterPopover(tab) {
  tab.showFilterPopover = !tab.showFilterPopover
  if (tab.showFilterPopover) {
    if (!tab.filterRules || !tab.filterRules.length) {
      tab.filterRules = [createDefaultRule(tab)]
    }
  }
}

function addFilterRule(tab) {
  if (!tab.filterRules) tab.filterRules = []
  tab.filterRules.push(createDefaultRule(tab))
}

function removeFilterRule(tab, index) {
  tab.filterRules.splice(index, 1)
  if (!tab.filterRules.length) {
    addFilterRule(tab)
  }
}

function toggleRuleEnabled(rule) {
  rule.enabled = !rule.enabled
}

function resetFilterRules(tab) {
  tab.filterRules = [createDefaultRule(tab)]
}

function clearFilter(tab) {
  resetFilterRules(tab)
  tab.filter = ''
  tab.showFilterPopover = false
  tab.page = 1
  fetchTableData(tab)
  showToast('已清除筛选条件', 'info')
}

function buildWhereSql(tab) {
  if (!tab.filterRules || !tab.filterRules.length) return ''
  const activeRules = tab.filterRules.filter(r => r.enabled && r.column)
  if (!activeRules.length) return ''

  const parts = []
  for (const r of activeRules) {
    const colName = r.column
    const colRef = `\`${colName.replace(/`/g, '``')}\``
    const op = r.operator
    let val = (r.value ?? '').toString().trim()
    let valTo = (r.valueTo ?? '').toString().trim()

    if (r.useDateComponent) {
      val = formatSqlDateTime(val, r.dateMode)
      valTo = formatSqlDateTime(valTo, r.dateMode)
    }

    if (op === 'IS NULL') {
      parts.push(`${colRef} IS NULL`)
    } else if (op === 'IS NOT NULL') {
      parts.push(`${colRef} IS NOT NULL`)
    } else if (op === 'BETWEEN') {
      if (val !== '' && valTo !== '') {
        const esc1 = val.replace(/'/g, "\\'")
        const esc2 = valTo.replace(/'/g, "\\'")
        parts.push(`${colRef} BETWEEN '${esc1}' AND '${esc2}'`)
      } else if (val !== '') {
        parts.push(`${colRef} >= '${val.replace(/'/g, "\\'")}'`)
      } else if (valTo !== '') {
        parts.push(`${colRef} <= '${valTo.replace(/'/g, "\\'")}'`)
      }
    } else if (op === 'LIKE') {
      if (val !== '') {
        const escaped = val.replace(/'/g, "\\'")
        parts.push(`${colRef} LIKE '%${escaped}%'`)
      }
    } else if (op === 'START_WITH') {
      if (val !== '') {
        const escaped = val.replace(/'/g, "\\'")
        parts.push(`${colRef} LIKE '${escaped}%'`)
      }
    } else if (op === 'END_WITH') {
      if (val !== '') {
        const escaped = val.replace(/'/g, "\\'")
        parts.push(`${colRef} LIKE '%${escaped}'`)
      }
    } else if (op === 'IN') {
      if (val !== '') {
        const items = val.split(',').map(s => s.trim()).filter(Boolean)
        const inVals = items.map(item => {
          if (!r.useDateComponent && /^-?\d+(\.\d+)?$/.test(item)) return item
          return `'${item.replace(/'/g, "\\'")}'`
        }).join(', ')
        if (inVals) {
          parts.push(`${colRef} IN (${inVals})`)
        }
      }
    } else {
      // =, !=, >, >=, <, <=
      if (val !== '') {
        if (!r.useDateComponent && /^-?\d+(\.\d+)?$/.test(val)) {
          parts.push(`${colRef} ${op} ${val}`)
        } else {
          const escaped = val.replace(/'/g, "\\'")
          parts.push(`${colRef} ${op} '${escaped}'`)
        }
      }
    }
  }

  return parts.join(' AND ')
}

function applyFilterRules(tab) {
  const whereClause = buildWhereSql(tab)
  tab.filter = whereClause
  tab.showFilterPopover = false
  tab.page = 1
  fetchTableData(tab)
  if (whereClause) {
    showToast(`筛选已生效: ${whereClause}`, 'success')
  } else {
    showToast('已应用筛选 (展示全部)', 'info')
  }
}

function getActiveFilterCount(tab) {
  if (!tab || !tab.filterRules) return 0
  return tab.filterRules.filter(r => r.enabled && (r.value?.toString().trim() || ['IS NULL', 'IS NOT NULL'].includes(r.operator))).length
}

function handleSort(tab, colName) {
  if (tab.sortCol === colName) {
    if (tab.sortDir === 'ASC') {
      tab.sortDir = 'DESC'
    } else {
      tab.sortCol = ''
      tab.sortDir = 'ASC'
    }
  } else {
    tab.sortCol = colName
    tab.sortDir = 'ASC'
  }
  tab.page = 1
  fetchTableData(tab)
}

function handlePageChange(tab, newPage) {
  const maxPage = Math.ceil(tab.totalRows / tab.pageSize) || 1
  if (newPage < 1 || newPage > maxPage) return
  tab.page = newPage
  fetchTableData(tab)
}

function handlePageSizeChange(tab, newSize) {
  tab.pageSize = Number(newSize)
  tab.page = 1
  fetchTableData(tab)
}

// ==========================================
// 4.2 表格行内就地编辑、草稿新增行与批量变更提交
// ==========================================

// 行内当前正在编辑的单元格
const inlineEditing = reactive({
  tabId: '',
  rowIdx: -1,
  col: '',
  val: '',
})

// 将各种格式的日期时间字符串规范化为标准 SQL 格式 'YYYY-MM-DD HH:mm:ss' 或 'YYYY-MM-DD'
function formatSqlDateTimeString(val) {
  if (val === null || val === undefined || val === '') return val
  const str = String(val).trim()

  // 匹配 RFC3339 / ISO 格式: 2025-09-02T14:16:29Z, 2025-09-02T14:16:29+08:00, 2025-09-02T14:16:29.000Z
  const match = str.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2}:\d{2})(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})?$/i)
  if (match) {
    return `${match[1]} ${match[2]}`
  }

  // 匹配无秒数 ISO 格式: 2025-09-02T14:16
  const matchNoSec = str.match(/^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})$/i)
  if (matchNoSec) {
    return `${matchNoSec[1]} ${matchNoSec[2]}:00`
  }

  return str
}

// 开启已有行单元格的就地编辑
function startCellEdit(tab, rowIdx, col) {
  let currentVal = tab.dirtyCells?.[rowIdx]?.[col] !== undefined
    ? tab.dirtyCells[rowIdx][col]
    : (tab.rows[rowIdx]?.[col] === null || tab.rows[rowIdx]?.[col] === undefined ? '' : String(tab.rows[rowIdx][col]))

  if (isTimeField(col, tab) || (typeof currentVal === 'string' && currentVal.includes('T'))) {
    currentVal = formatSqlDateTimeString(currentVal)
  }

  inlineEditing.tabId = tab.id
  inlineEditing.rowIdx = rowIdx
  inlineEditing.col = col
  inlineEditing.val = currentVal

  nextTick(() => {
    const input = document.getElementById(`inline-input-${rowIdx}-${col}`)
    if (input) {
      input.focus()
      input.select()
    }
  })
}

// 结束就地编辑并记录为未提交修改
function finishCellEdit(tab, save) {
  if (inlineEditing.tabId !== tab.id || inlineEditing.rowIdx < 0 || !inlineEditing.col) return
  if (save) {
    const { rowIdx, col, val } = inlineEditing
    const originalVal = tab.rows[rowIdx]?.[col]
    const origStr = originalVal === null || originalVal === undefined ? '' : String(originalVal)
    const formattedOrig = formatSqlDateTimeString(origStr)
    if (val !== origStr && val !== formattedOrig) {
      if (!tab.dirtyCells) tab.dirtyCells = {}
      if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
      tab.dirtyCells[rowIdx][col] = val
    } else {
      if (tab.dirtyCells?.[rowIdx]) {
        delete tab.dirtyCells[rowIdx][col]
        if (Object.keys(tab.dirtyCells[rowIdx]).length === 0) {
          delete tab.dirtyCells[rowIdx]
        }
      }
    }
  }
  inlineEditing.tabId = ''
  inlineEditing.rowIdx = -1
  inlineEditing.col = ''
  inlineEditing.val = ''
}

// 获取单元格当前展示值 (若已修改展示修改后的新值，时间字段均格式化为标准 SQL 格式)
function getCellDisplayVal(tab, rowIdx, col) {
  let val
  if (tab.dirtyCells?.[rowIdx] && col in tab.dirtyCells[rowIdx]) {
    val = tab.dirtyCells[rowIdx][col]
  } else {
    val = tab.rows[rowIdx]?.[col]
  }
  if (val !== null && val !== undefined && val !== '') {
    if (isTimeField(col, tab) || (typeof val === 'string' && val.includes('T'))) {
      return formatSqlDateTimeString(val)
    }
  }
  return val
}

// 检查单元格是否已被行内修改
function isCellDirty(tab, rowIdx, col) {
  return !!(tab?.dirtyCells?.[rowIdx] && col in tab.dirtyCells[rowIdx])
}

// 1. 在列表下方新增一行草稿
function addNewDraftRow(tab) {
  if (!tab.newDraftRows) tab.newDraftRows = []
  const newRow = { _draftId: 'draft_' + Date.now() + Math.random().toString(36).slice(2, 6) }
  ;(tab.columns || []).forEach(c => {
    newRow[c] = ''
  })
  tab.newDraftRows.push(newRow)
  nextTick(() => {
    const grid = document.querySelector('.data-grid-wrap')
    if (grid) grid.scrollTop = grid.scrollHeight
    // 自动聚焦新添加行的第一个非主键列
    const targetCol = tab.columns.find(c => !tab.primaryKeys.includes(c)) || tab.columns[0]
    if (targetCol) {
      const idx = tab.newDraftRows.length - 1
      const input = document.getElementById(`draft-input-${idx}-${targetCol}`)
      if (input) input.focus()
    }
  })
}

// 移除指定的草稿行
function removeDraftRow(tab, draftIdx) {
  if (!tab.newDraftRows) return
  tab.newDraftRows.splice(draftIdx, 1)
}

// 获取未提交变更总数 (修改行数 + 草稿新增行数)
function getPendingChangeCount(tab) {
  if (!tab) return 0
  const dirtyCount = Object.keys(tab.dirtyCells || {}).length
  const draftCount = (tab.newDraftRows || []).length
  return dirtyCount + draftCount
}


// 批量提交所有未提交变更 (UPDATE + INSERT)
async function submitAllChanges(tab) {
  const pendingCount = getPendingChangeCount(tab)
  if (pendingCount === 0) {
    showToast('当前没有待提交的修改', 'info')
    return
  }

  const dirtyRowIndices = Object.keys(tab.dirtyCells || {})
  if (dirtyRowIndices.length > 0 && !tab.primaryKeys.length) {
    showToast('该表未定义主键，无法执行精准修改，请通过 SQL 控制台执行 UPDATE', 'warning')
    return
  }

  tab.loading = true
  let updateSuccess = 0
  let insertSuccess = 0
  let errorMsg = ''

  try {
    // 1. 提交已有行的 UPDATE
    for (const rIdxStr of dirtyRowIndices) {
      const rowIdx = Number(rIdxStr)
      const origRow = tab.rows[rowIdx]
      if (!origRow) continue
      const pkValues = {}
      tab.primaryKeys.forEach(pk => {
        pkValues[pk] = origRow[pk]
      })
      const modifiedFields = tab.dirtyCells[rowIdx]
      try {
        const res = await executeToolAction({
          action: 'update-row',
          connId: tab.connId,
          database: tab.database,
          table: tab.table,
          pkValues,
          rowData: modifiedFields,
        })
        if (res && (res.ok || res.affectedRows !== undefined)) {
          updateSuccess++
        } else {
          errorMsg = res?.error || `第 ${rowIdx + 1} 行更新失败`
          break
        }
      } catch (err) {
        errorMsg = `第 ${rowIdx + 1} 行更新失败: ${err?.message || err}`
        break
      }
    }

    // 2. 提交新增草稿行的 INSERT
    if (!errorMsg && tab.newDraftRows && tab.newDraftRows.length) {
      for (let i = 0; i < tab.newDraftRows.length; i++) {
        const draft = tab.newDraftRows[i]
        const rowData = {}
        tab.columns.forEach(col => {
          let val = draft[col]
          // 主键处理：若为空则不传给后端，交由数据库自增生成，防止 Duplicate entry 冲突
          if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
            if (val === '' || val === null || val === undefined || val === '(自动递增)') {
              return
            }
          }
          if (val !== '' && val !== null && val !== undefined) {
            // 时间字段 ISO 格式容错
            if (typeof val === 'string' && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/i.test(val)) {
              val = val.replace('T', ' ').replace(/(\.\d+)?Z?$/i, '')
            }
            rowData[col] = val
          }
        })

        if (Object.keys(rowData).length === 0) {
          continue
        }

        try {
          const res = await executeToolAction({
            action: 'insert-row',
            connId: tab.connId,
            database: tab.database,
            table: tab.table,
            rowData,
          })
          if (res && (res.ok || res.affectedRows >= 1 || res.lastInsertId !== undefined)) {
            insertSuccess++
          } else {
            errorMsg = res?.error || `第 ${i + 1} 条新增行插入失败`
            break
          }
        } catch (err) {
          errorMsg = `第 ${i + 1} 条新增行插入失败: ${err?.message || err}`
          break
        }
      }
    }

    if (errorMsg) {
      showToast(`保存中断: ${errorMsg} (已提交更新 ${updateSuccess} 条, 新增 ${insertSuccess} 条)`, 'error')
      await fetchTableData(tab)
    } else {
      showToast(`已成功保存变更 (更新: ${updateSuccess} 条, 新增: ${insertSuccess} 条)`, 'success')
      tab.dirtyCells = {}
      tab.newDraftRows = []
      await fetchTableData(tab)
    }
  } catch (err) {
    showToast(`提交保存异常: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

const discardChangesModal = reactive({
  visible: false,
  tab: null,
  count: 0,
})

// 放弃所有未保存修改
function discardAllChanges(tab) {
  const count = getPendingChangeCount(tab)
  if (count === 0) return
  discardChangesModal.tab = tab
  discardChangesModal.count = count
  discardChangesModal.visible = true
}

function confirmDiscardChanges() {
  const tab = discardChangesModal.tab
  if (tab) {
    tab.dirtyCells = {}
    tab.newDraftRows = []
    inlineEditing.rowIdx = -1
    inlineEditing.col = ''
    showToast('已放弃所有未保存修改', 'info')
  }
  discardChangesModal.visible = false
  discardChangesModal.tab = null
}

// 行点击与 Shift 连续选择
function handleRowClick(event, tab, rowIdx) {
  if (event.target.tagName === 'INPUT' && event.target.type !== 'checkbox') return

  if (event.shiftKey && tab.lastSelectedRowIdx !== null && tab.lastSelectedRowIdx !== undefined) {
    const start = Math.min(tab.lastSelectedRowIdx, rowIdx)
    const end = Math.max(tab.lastSelectedRowIdx, rowIdx)
    const sel = new Set(tab.selectedRows || [])
    for (let i = start; i <= end; i++) {
      sel.add(i)
    }
    tab.selectedRows = Array.from(sel)
  } else if (event.ctrlKey || event.metaKey) {
    const idx = tab.selectedRows.indexOf(rowIdx)
    if (idx > -1) {
      tab.selectedRows.splice(idx, 1)
    } else {
      tab.selectedRows.push(rowIdx)
    }
    tab.lastSelectedRowIdx = rowIdx
  } else {
    tab.selectedRows = [rowIdx]
    tab.lastSelectedRowIdx = rowIdx
  }
}

// 复选框点击与 Shift 连续勾选
function handleRowCheckboxClick(event, tab, rowIdx) {
  if (event.shiftKey && tab.lastSelectedRowIdx !== null && tab.lastSelectedRowIdx !== undefined) {
    const start = Math.min(tab.lastSelectedRowIdx, rowIdx)
    const end = Math.max(tab.lastSelectedRowIdx, rowIdx)
    const sel = new Set(tab.selectedRows || [])
    for (let i = start; i <= end; i++) {
      sel.add(i)
    }
    tab.selectedRows = Array.from(sel)
  } else {
    const idx = tab.selectedRows.indexOf(rowIdx)
    if (idx > -1) {
      tab.selectedRows.splice(idx, 1)
    } else {
      tab.selectedRows.push(rowIdx)
    }
    tab.lastSelectedRowIdx = rowIdx
  }
}

// 复制选中的多行数据 (TSV 格式，兼容 Excel / 其他表格)
async function copySelectedRowsData(tab) {
  if (!tab || !tab.selectedRows || !tab.selectedRows.length) {
    showToast('请先选择要复制的行', 'info')
    return
  }
  const sortedIndices = [...tab.selectedRows].sort((a, b) => a - b)
  const lines = []
  sortedIndices.forEach(idx => {
    const row = tab.rows[idx]
    if (row) {
      const lineVals = (tab.columns || []).map(col => {
        const val = getCellDisplayVal(tab, idx, col)
        if (val === null || val === undefined) return ''
        return String(val)
      })
      lines.push(lineVals.join('\t'))
    }
  })
  const text = lines.join('\n')
  try {
    await navigator.clipboard.writeText(text)
    showToast(`已复制 ${sortedIndices.length} 行数据到剪贴板`, 'success')
  } catch (e) {
    copy(text)
    showToast(`已复制 ${sortedIndices.length} 行数据`, 'success')
  }
}

// 粘贴多行数据到列表下方成为待提交草稿
function pasteRowsData(tab, text) {
  if (!text || !tab || !tab.columns || !tab.columns.length) return
  const rawLines = text.split(/\r?\n/).filter(line => line.trim().length > 0)
  if (!rawLines.length) return

  let linesToParse = rawLines
  const firstCols = rawLines[0].split('\t').map(c => c.trim().toLowerCase())
  const hasHeader = firstCols.some(c => tab.columns.some(col => col.toLowerCase() === c))
  if (hasHeader && rawLines.length > 1) {
    linesToParse = rawLines.slice(1)
  }

  if (!tab.newDraftRows) tab.newDraftRows = []
  let addedCount = 0

  linesToParse.forEach(line => {
    const cells = line.includes('\t') ? line.split('\t') : line.split(',')
    const draft = { _draftId: 'draft_' + Date.now() + Math.random().toString(36).slice(2, 6) }
    tab.columns.forEach((col, cIdx) => {
      let rawVal = cells[cIdx] !== undefined ? cells[cIdx].trim() : ''
      // 关键防冲突：若该列为主键，复制粘贴为全新行时默认留空，由数据库自增生成，防止 Duplicate entry PRIMARY 冲突！
      if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
        rawVal = ''
      } else {
        // 如果是时间字段格式 (如 2025-09-02T14:16:29Z)，规范化为 MySQL 支持的标准日期时间
        if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/i.test(rawVal)) {
          rawVal = rawVal.replace('T', ' ').replace(/(\.\d+)?Z?$/i, '')
        }
      }
      draft[col] = rawVal
    })
    tab.newDraftRows.push(draft)
    addedCount++
  })

  if (addedCount > 0) {
    showToast(`已粘贴 ${addedCount} 行数据至列表下方 (主键已自动留空供自增)，核对后点击“提交”`, 'success')
    nextTick(() => {
      const grid = document.querySelector('.data-grid-wrap')
      if (grid) grid.scrollTop = grid.scrollHeight
    })
  }
}

// 行批量删除状态
const deleteRowModal = reactive({
  visible: false,
  tab: null,
  count: 0,
  loading: false,
})

function openDeleteRowsModal(tab) {
  if (!tab || !tab.selectedRows || !tab.selectedRows.length) return
  if (!tab.primaryKeys || !tab.primaryKeys.length) {
    showToast('该表未定义主键，不支持精准安全删除', 'warning')
    return
  }
  deleteRowModal.tab = tab
  deleteRowModal.count = tab.selectedRows.length
  deleteRowModal.loading = false
  deleteRowModal.visible = true
}

async function confirmDeleteRows() {
  const tab = deleteRowModal.tab
  if (!tab || !tab.selectedRows || !tab.selectedRows.length) {
    deleteRowModal.visible = false
    return
  }

  deleteRowModal.loading = true
  const pkList = tab.selectedRows.map(idx => {
    const row = tab.rows[idx]
    const pks = {}
    tab.primaryKeys.forEach(pk => {
      pks[pk] = row[pk]
    })
    return pks
  })

  try {
    const res = await executeToolAction({
      action: 'delete-rows',
      connId: tab.connId,
      database: tab.database,
      table: tab.table,
      pkList,
    })

    const deletedCount = res?.deletedCount ?? res?.affectedRows ?? (res?.ok ? tab.selectedRows.length : 0)

    if (res && (res.ok || deletedCount >= 0)) {
      showToast(`已成功删除 ${deletedCount || tab.selectedRows.length} 条记录`, 'success')
      deleteRowModal.visible = false
      tab.selectedRows = []
      tab.lastSelectedRowIdx = null
      await fetchTableData(tab)
    } else {
      showToast(`删除失败: ${res?.error || '未影响任何行'}`, 'error')
    }
  } catch (e) {
    showToast(`删除异常: ${e?.message || e}`, 'error')
  } finally {
    deleteRowModal.loading = false
  }
}

// 数据导出 (CSV / SQL INSERT)
function exportDataAs(tab, format, includePk = true) {
  if (!tab.rows || !tab.rows.length) {
    showToast('暂无数据可导出', 'warning')
    return
  }

  // 优先导出选中的行，若没有选中则导出当前页全部行
  const hasSelected = tab.selectedRows && tab.selectedRows.length > 0
  const targetIndices = hasSelected
    ? [...tab.selectedRows].sort((a, b) => a - b)
    : tab.rows.map((_, i) => i)

  const targetRows = targetIndices.map(i => tab.rows[i]).filter(Boolean)
  if (!targetRows.length) {
    showToast('未找到有效数据行', 'warning')
    return
  }

  if (format === 'csv') {
    const headers = tab.columns.join(',')
    const lines = targetRows.map(r => {
      return tab.columns.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return ''
        val = formatSqlDateTimeString(val)
        val = String(val).replace(/"/g, '""')
        return `"${val}"`
      }).join(',')
    })
    const csvContent = '\uFEFF' + [headers, ...lines].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${tab.table}_${hasSelected ? `selected_${targetRows.length}` : 'all'}_${Date.now()}.csv`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${targetRows.length} 条数据${hasSelected ? ' (选中的行)' : ''} 为 CSV 文件`, 'success')
  } else if (format === 'sql') {
    // 处理主键包含与排除
    let pks = tab.primaryKeys || []
    if (!pks.length && !includePk) {
      // 容错：若未设置显式主键但包含名为 id 的字段，视为默认候选主键
      const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
      if (idCol) pks = [idCol]
    }

    const cols = includePk ? tab.columns : tab.columns.filter(c => !pks.includes(c))
    if (!cols.length) {
      showToast('排除主键后该表无剩余可用字段', 'warning')
      return
    }

    const lines = targetRows.map(r => {
      const vals = cols.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return 'NULL'
        if (typeof val === 'number') return val
        val = formatSqlDateTimeString(val)
        return `'${String(val).replace(/'/g, "''")}'`
      })
      return `INSERT INTO \`${tab.table}\` (\`${cols.join('`, `')}\`) VALUES (${vals.join(', ')});`
    })
    const sqlContent = lines.join('\n')
    copy(sqlContent)

    const pkTag = includePk ? ' (含主键)' : (pks.length ? ` (不含主键: ${pks.join(', ')})` : ' (不含主键)')
    showToast(
      hasSelected
        ? `已复制选中的 ${targetRows.length} 条记录 INSERT 语句${pkTag}到剪贴板！`
        : `已复制全部 ${targetRows.length} 条记录 INSERT 语句${pkTag}到剪贴板！`,
      'success'
    )
  }
}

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

// ==========================================
// 6. SQL 查询控制台 & 扩展高频功能
// ==========================================

// ------------------------------------------
// 1. 选中执行与 SQL 编辑器引用 (Run Selected SQL)
// ------------------------------------------
const sqlEditorRefs = ref({})
function updateSelectedSql(tab) {
  const el = sqlEditorRefs.value[tab.id]
  if (el && el.selectionStart !== el.selectionEnd) {
    const sel = tab.sqlText.substring(el.selectionStart, el.selectionEnd).trim()
    tab.selectedSql = sel
  } else {
    tab.selectedSql = ''
  }
}

// ------------------------------------------
// 2. SQL 执行历史记录持久化与抽屉控制 (Query History)
// ------------------------------------------
const STORAGE_KEY_SQL_HISTORY = 'toolbox_db_sql_history'
const globalSqlHistory = ref([])
const showSqlHistoryDrawer = ref(false)
const sqlHistoryKeyword = ref('')

function loadSqlHistory() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_SQL_HISTORY)
    if (raw) globalSqlHistory.value = JSON.parse(raw)
  } catch (e) {
    globalSqlHistory.value = []
  }
}

function saveSqlHistory() {
  try {
    localStorage.setItem(STORAGE_KEY_SQL_HISTORY, JSON.stringify(globalSqlHistory.value.slice(0, 100)))
  } catch (e) {}
}

function clearSqlHistory() {
  globalSqlHistory.value = []
  saveSqlHistory()
  showToast('已清空所有 SQL 执行历史', 'info')
}

function removeSqlHistoryItem(idx) {
  globalSqlHistory.value.splice(idx, 1)
  saveSqlHistory()
}

function applySqlHistory(sql, mode = 'replace') {
  if (!currentTab.value || currentTab.value.type !== 'sql-console') return
  if (mode === 'append' && currentTab.value.sqlText.trim()) {
    currentTab.value.sqlText = currentTab.value.sqlText.trim() + '\n\n' + sql
    showToast('已将历史 SQL 追加到编辑器末尾', 'success')
  } else {
    currentTab.value.sqlText = sql
    showToast('已将历史 SQL 填入编辑器', 'success')
  }
  updateSelectedSql(currentTab.value)
}

const filteredSqlHistory = computed(() => {
  const kw = sqlHistoryKeyword.value.trim().toLowerCase()
  if (!kw) return globalSqlHistory.value
  return globalSqlHistory.value.filter(item => {
    return (item.sql && item.sql.toLowerCase().includes(kw)) ||
      (item.connName && item.connName.toLowerCase().includes(kw)) ||
      (item.database && item.database.toLowerCase().includes(kw))
  })
})

// ------------------------------------------
// 5. SQL 一键格式化与美化 (SQL Formatter)
// ------------------------------------------
function formatSqlText(sql) {
  if (!sql) return ''
  const literals = []
  const placeholder = (idx) => `__LITERAL_${idx}__`

  // 提取并保护单引号/双引号/反引号字面量
  let processed = sql.replace(/('([^'\\]|\\.)*'|"([^"\\]|\\.)*"|`([^`\\]|\\.)*`)/g, (m) => {
    literals.push(m)
    return placeholder(literals.length - 1)
  })

  // 核心关键字大写替换列表
  const keywords = [
    'SELECT', 'DISTINCT', 'FROM', 'WHERE', 'AND', 'OR', 'NOT', 'IN', 'IS NULL', 'IS NOT NULL',
    'LIKE', 'BETWEEN', 'JOIN', 'LEFT JOIN', 'RIGHT JOIN', 'INNER JOIN', 'CROSS JOIN', 'FULL JOIN',
    'ON', 'GROUP BY', 'HAVING', 'ORDER BY', 'ASC', 'DESC', 'LIMIT', 'OFFSET', 'UNION ALL', 'UNION',
    'INSERT INTO', 'VALUES', 'UPDATE', 'SET', 'DELETE FROM', 'CREATE TABLE', 'ALTER TABLE', 'DROP TABLE',
    'TRUNCATE TABLE', 'CASE', 'WHEN', 'THEN', 'ELSE', 'END', 'AS', 'COUNT', 'SUM', 'AVG', 'MIN', 'MAX',
    'EXPLAIN', 'SHOW TABLES', 'DESCRIBE', 'INDEX', 'KEY', 'PRIMARY KEY'
  ]

  keywords.sort((a, b) => b.length - a.length)
  for (const kw of keywords) {
    const reg = new RegExp(`\\b${kw.replace(/ /g, '\\s+')}\\b`, 'gi')
    processed = processed.replace(reg, kw)
  }

  // 格式化主要子句分行
  const majorClauses = ['SELECT', 'FROM', 'WHERE', 'GROUP BY', 'HAVING', 'ORDER BY', 'LIMIT', 'INSERT INTO', 'VALUES', 'UPDATE', 'SET', 'DELETE FROM']
  for (const clause of majorClauses) {
    const reg = new RegExp(`(?<!^)\\s+(${clause})\\b`, 'g')
    processed = processed.replace(reg, '\n$1')
  }

  // AND, OR 换行对齐缩进
  processed = processed.replace(/\s+(AND|OR)\s+/g, '\n  $1 ')

  // 还原字面量
  literals.forEach((lit, idx) => {
    processed = processed.replace(placeholder(idx), lit)
  })

  return processed.trim()
}

function prettifySql(tab) {
  if (!tab || !tab.sqlText || !tab.sqlText.trim()) {
    showToast('当前编辑器内容为空，无需美化', 'info')
    return
  }
  const formatted = formatSqlText(tab.sqlText)
  tab.sqlText = formatted
  showToast('✨ 已成功美化 SQL 语句', 'success')
  updateSelectedSql(tab)
}

// ------------------------------------------
// 3. 数据表格列宽自由拖拽 (Resizable Columns)
// ------------------------------------------
const tableColWidths = reactive({})
let isResizingCol = false

function startColResize(e, tab, col) {
  const th = e.target.closest('th')
  if (!th) return
  isResizingCol = true
  const startX = e.clientX
  const startW = th.getBoundingClientRect().width

  function onMouseMove(moveEvent) {
    if (!isResizingCol) return
    const delta = moveEvent.clientX - startX
    const newWidth = Math.max(60, Math.round(startW + delta))
    tableColWidths[`${tab.id}_${col}`] = newWidth
  }

  function onMouseUp() {
    isResizingCol = false
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
  }

  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
}

function resetColWidth(tab, col) {
  delete tableColWidths[`${tab.id}_${col}`]
  showToast(`已重置列「${col}」的宽度`, 'info')
}

// ------------------------------------------
// 4. 数据表格列显示/隐藏筛选 (Column Visibility)
// ------------------------------------------
const activeColVisibilityTabId = ref('')
const colVisibilityFilterText = ref('')

function toggleColVisibilityDropdown(tab) {
  if (activeColVisibilityTabId.value === tab.id) {
    activeColVisibilityTabId.value = ''
  } else {
    activeColVisibilityTabId.value = tab.id
    colVisibilityFilterText.value = ''
    activeInsertDropdownTabId.value = ''
  }
}

function getDisplayedColumns(tab) {
  if (!tab || !tab.columns) return []
  if (!tab.hiddenColumns) tab.hiddenColumns = []
  return tab.columns.filter(c => !tab.hiddenColumns.includes(c))
}

function toggleColumnVisible(tab, col) {
  if (!tab.hiddenColumns) tab.hiddenColumns = []
  if (tab.primaryKeys && tab.primaryKeys.includes(col)) {
    showToast('主键列不可隐藏，以保留行数据标识与操作', 'warning')
    return
  }
  const idx = tab.hiddenColumns.indexOf(col)
  if (idx >= 0) {
    tab.hiddenColumns.splice(idx, 1)
  } else {
    if (getDisplayedColumns(tab).length <= 1) {
      showToast('至少保留显示一个列字段', 'warning')
      return
    }
    tab.hiddenColumns.push(col)
  }
}

function showAllColumns(tab) {
  tab.hiddenColumns = []
  showToast('已显示所有字段', 'success')
}

function hideAllOptionalColumns(tab) {
  if (!tab.columns) return
  const pks = tab.primaryKeys || []
  const keepCols = pks.length ? pks : [tab.columns[0]]
  tab.hiddenColumns = tab.columns.filter(c => !keepCols.includes(c))
  showToast('已仅保留主键/核心字段', 'info')
}

// 执行 SQL（支持划选局部执行与全局执行）
async function executeSql(tab) {
  const el = sqlEditorRefs.value[tab.id]
  let sqlToRun = tab.sqlText.trim()
  let isSelectedPart = false

  if (el && el.selectionStart !== el.selectionEnd) {
    const selected = tab.sqlText.substring(el.selectionStart, el.selectionEnd).trim()
    if (selected) {
      sqlToRun = selected
      isSelectedPart = true
    }
  }

  if (!sqlToRun) {
    showToast('请输入要执行的 SQL 语句', 'warning')
    return
  }

  tab.loading = true
  tab.result = null
  try {
    const res = await silentRun({
      action: 'exec-sql',
      connId: tab.connId,
      database: tab.database,
      sql: sqlToRun,
    })
    tab.result = res

    const historyItem = {
      id: 'h_' + Date.now() + '_' + Math.random().toString(36).substr(2, 5),
      time: new Date().toLocaleTimeString(),
      timestamp: Date.now(),
      connName: tab.connName || '连接',
      database: tab.database || '',
      sql: sqlToRun,
      isSelection: isSelectedPart,
      success: !res?.error,
      executionMs: res?.executionMs || 0,
      totalRows: res?.totalRows,
      affectedRows: res?.affectedRows,
    }

    // 加入当前 Tab 历史
    if (!tab.history) tab.history = []
    tab.history.unshift(historyItem)
    if (tab.history.length > 30) tab.history.pop()

    // 加入全局持久化历史
    globalSqlHistory.value.unshift(historyItem)
    saveSqlHistory()

    if (res?.error) {
      showToast(`执行报错: ${res.error}`, 'error')
    } else {
      showToast(`执行${isSelectedPart ? '选中' : ''}完成 (${res.executionMs} ms)`, 'success')
    }
  } catch (err) {
    tab.result = { error: err?.message || String(err) }
    showToast(`执行异常: ${err?.message || err}`, 'error')
  } finally {
    tab.loading = false
  }
}

function insertTemplate(tab, tplType) {
  if (tplType === 'select') {
    tab.sqlText = `SELECT * FROM \`${currentTab.value?.table || 'table_name'}\` LIMIT 100;`
  } else if (tplType === 'count') {
    tab.sqlText = `SELECT COUNT(*) AS total FROM \`${currentTab.value?.table || 'table_name'}\`;`
  } else if (tplType === 'explain') {
    tab.sqlText = `EXPLAIN SELECT * FROM \`${currentTab.value?.table || 'table_name'}\` LIMIT 10;`
  }
  updateSelectedSql(tab)
}

function handleSqlKeydown(e, tab) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    executeSql(tab)
  }
}

// 复制 INSERT 下拉菜单状态控制
const activeInsertDropdownTabId = ref('')
const activeQueryResultInsertDropdownTabId = ref('')

function toggleInsertDropdown(tab) {
  if (activeInsertDropdownTabId.value === tab.id) {
    activeInsertDropdownTabId.value = ''
  } else {
    activeInsertDropdownTabId.value = tab.id
    activeQueryResultInsertDropdownTabId.value = ''
  }
}

function toggleQueryResultInsertDropdown(tab) {
  if (activeQueryResultInsertDropdownTabId.value === tab.id) {
    activeQueryResultInsertDropdownTabId.value = ''
  } else {
    activeQueryResultInsertDropdownTabId.value = tab.id
    activeInsertDropdownTabId.value = ''
  }
}

function handleCopyInsert(tab, includePk) {
  activeInsertDropdownTabId.value = ''
  exportDataAs(tab, 'sql', includePk)
}

function handleCopyQueryResultInsert(tab, includePk) {
  activeQueryResultInsertDropdownTabId.value = ''
  exportQueryResult(tab, 'sql', includePk)
}

// 导出 SQL 查询控制台的结果数据 (CSV / SQL INSERT / JSON)
function exportQueryResult(tab, format = 'csv', includePk = true) {
  const result = tab?.result
  if (!result || !result.rows || !result.rows.length) {
    showToast('当前查询结果无数据可导出', 'warning')
    return
  }

  const columns = result.columns || Object.keys(result.rows[0] || {})
  const rows = result.rows
  const dbName = tab.database || 'query'
  const timeStr = Date.now()

  if (format === 'csv') {
    const headers = columns.join(',')
    const lines = rows.map(r => {
      return columns.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return ''
        val = formatSqlDateTimeString(val)
        val = String(val).replace(/"/g, '""')
        return `"${val}"`
      }).join(',')
    })
    const csvContent = '\uFEFF' + [headers, ...lines].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `query_result_${dbName}_${timeStr}.csv`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${rows.length} 条查询结果为 CSV 文件`, 'success')
  } else if (format === 'sql') {
    let tableName = 'query_result'
    if (tab.sqlText) {
      const match = tab.sqlText.match(/FROM\s+[`"']?([a-zA-Z0-9_]+)[`"']?/i)
      if (match && match[1]) {
        tableName = match[1]
      }
    }

    // 智能识别候选主键列 (如 id) 进行排除
    let exportCols = columns
    let excludedPkName = ''
    if (!includePk) {
      const pkCandidates = ['id', 'id_', 'row_id', `${tableName.toLowerCase()}_id`]
      const foundPk = columns.find(c => pkCandidates.includes(c.toLowerCase())) || columns[0]
      if (foundPk) {
        exportCols = columns.filter(c => c !== foundPk)
        excludedPkName = foundPk
      }
    }
    if (!exportCols.length) {
      exportCols = columns
    }

    const lines = rows.map(r => {
      const vals = exportCols.map(c => {
        let val = r[c]
        if (val === null || val === undefined) return 'NULL'
        if (typeof val === 'number') return val
        val = formatSqlDateTimeString(val)
        return `'${String(val).replace(/'/g, "''")}'`
      })
      return `INSERT INTO \`${tableName}\` (\`${exportCols.join('`, `')}\`) VALUES (${vals.join(', ')});`
    })
    const sqlContent = lines.join('\n')
    copy(sqlContent)

    const pkTag = includePk ? ' (含主键)' : (excludedPkName ? ` (不含主键: ${excludedPkName})` : ' (不含主键)')
    showToast(`已将 ${rows.length} 条查询结果转换为 INSERT 语句${pkTag}并复制到剪贴板！`, 'success')
  } else if (format === 'json') {
    const jsonStr = JSON.stringify(rows, null, 2)
    const blob = new Blob([jsonStr], { type: 'application/json;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `query_result_${dbName}_${timeStr}.json`
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${rows.length} 条查询结果为 JSON 文件`, 'success')
  }
}

// ==========================================
// 6. 表级右键菜单与快捷管理 (重命名 / 复制 / 清空 / 删除)
// ==========================================
const contextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  conn: null,
  database: '',
  table: '',
})

const renameModal = reactive({
  visible: false,
  conn: null,
  database: '',
  oldTable: '',
  newTable: '',
  loading: false,
})

const copyModal = reactive({
  visible: false,
  conn: null,
  database: '',
  sourceTable: '',
  targetTable: '',
  withData: true,
  loading: false,
})

const truncateModal = reactive({
  visible: false,
  conn: null,
  database: '',
  table: '',
  loading: false,
})

const dropModal = reactive({
  visible: false,
  conn: null,
  database: '',
  table: '',
  loading: false,
})

let lastContextMenuOpenTime = 0

function openTableContextMenu(e, conn, dbName, tableName) {
  if (e) {
    if (e.preventDefault) e.preventDefault()
    if (e.stopPropagation) e.stopPropagation()
  }
  lastContextMenuOpenTime = Date.now()

  const clientX = e?.clientX ?? (window.innerWidth / 2)
  const clientY = e?.clientY ?? (window.innerHeight / 2)
  const menuWidth = 180
  const menuHeight = 200
  const x = Math.min(clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(clientY, window.innerHeight - menuHeight - 10)

  contextMenu.x = Math.max(10, x)
  contextMenu.y = Math.max(10, y)
  contextMenu.conn = conn
  contextMenu.database = dbName
  contextMenu.table = tableName
  contextMenu.visible = true
}

function closeContextMenu() {
  contextMenu.visible = false
}

// ==========================================
// 6.2 数据行级右键菜单 (复制值 / 字段名 / INSERT / UPDATE / 删除行)
// ==========================================
const rowContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  tab: null,
  rowIdx: -1,
  row: null,
  col: '',
  cellVal: null,
})

let lastRowContextMenuOpenTime = 0

function openRowContextMenu(e, tab, rowIdx, col = '') {
  if (e) {
    if (e.preventDefault) e.preventDefault()
    if (e.stopPropagation) e.stopPropagation()
  }
  lastRowContextMenuOpenTime = Date.now()
  closeContextMenu()

  if (!tab || !tab.rows || !tab.rows[rowIdx]) return
  const row = tab.rows[rowIdx]

  // 如果右键点击的行未被选中，自动将其设为当前选中行
  if (!tab.selectedRows.includes(rowIdx)) {
    tab.selectedRows = [rowIdx]
    tab.lastSelectedRowIdx = rowIdx
  }

  const clientX = e?.clientX ?? (window.innerWidth / 2)
  const clientY = e?.clientY ?? (window.innerHeight / 2)
  const menuWidth = 230
  const menuHeight = 280
  const x = Math.min(clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(clientY, window.innerHeight - menuHeight - 10)

  rowContextMenu.x = Math.max(10, x)
  rowContextMenu.y = Math.max(10, y)
  rowContextMenu.tab = tab
  rowContextMenu.rowIdx = rowIdx
  rowContextMenu.row = row
  rowContextMenu.col = col
  rowContextMenu.cellVal = col ? row[col] : null
  rowContextMenu.visible = true
}

function closeRowContextMenu() {
  rowContextMenu.visible = false
}

// 复制单元格数据值
function copyRowCellValue() {
  const { cellVal, col } = rowContextMenu
  closeRowContextMenu()
  if (cellVal === null || cellVal === undefined) {
    copy('NULL')
    showToast(`已复制字段 [${col}] 的值: NULL`, 'success')
  } else {
    copy(String(cellVal))
    showToast(`已复制字段 [${col}] 的数据值到剪贴板`, 'success')
  }
}

// 复制字段名
function copyRowColumnName() {
  const { col } = rowContextMenu
  closeRowContextMenu()
  if (!col) return
  copy(col)
  showToast(`已复制字段名「${col}」到剪贴板`, 'success')
}

// 复制当前行的 INSERT (含主键 / 不含主键)
function copySingleRowInsert(includePk = true) {
  const { tab, row, rowIdx } = rowContextMenu
  closeRowContextMenu()
  if (!tab || !row) return

  let pks = tab.primaryKeys || []
  if (!pks.length && !includePk) {
    const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
    if (idCol) pks = [idCol]
  }

  const cols = includePk ? tab.columns : tab.columns.filter(c => !pks.includes(c))
  if (!cols.length) {
    showToast('排除主键后该表无剩余可用字段', 'warning')
    return
  }

  const vals = cols.map(c => {
    let val = row[c]
    if (val === null || val === undefined) return 'NULL'
    if (typeof val === 'number') return val
    val = formatSqlDateTimeString(val)
    return `'${String(val).replace(/'/g, "''")}'`
  })

  const sql = `INSERT INTO \`${tab.table}\` (\`${cols.join('`, `')}\`) VALUES (${vals.join(', ')});`
  copy(sql)
  const pkTag = includePk ? ' (含主键)' : (pks.length ? ` (不含主键: ${pks.join(', ')})` : ' (不含主键)')
  showToast(`已复制第 ${rowIdx + 1} 行 INSERT 语句${pkTag}到剪贴板！`, 'success')
}

// 复制当前行的 UPDATE 语句 (基于主键条件生成)
function copyRowUpdate() {
  const { tab, row, rowIdx } = rowContextMenu
  closeRowContextMenu()
  if (!tab || !row) return

  let pks = tab.primaryKeys || []
  if (!pks.length) {
    const idCol = tab.columns.find(c => c.toLowerCase() === 'id')
    if (idCol) pks = [idCol]
  }

  // SET 列：排除主键列，如果只有主键列则使用全部列
  let setCols = tab.columns.filter(c => !pks.includes(c))
  if (!setCols.length) {
    setCols = tab.columns
  }

  const formatVal = (v) => {
    if (v === null || v === undefined) return 'NULL'
    if (typeof v === 'number') return v
    return `'${String(formatSqlDateTimeString(v)).replace(/'/g, "''")}'`
  }

  const setClauses = setCols.map(c => `\`${c}\` = ${formatVal(row[c])}`)

  // WHERE 条件：基于主键，若无主键则使用全部字段
  const whereCols = pks.length ? pks : tab.columns
  const whereClauses = whereCols.map(c => {
    const v = row[c]
    if (v === null || v === undefined) return `\`${c}\` IS NULL`
    return `\`${c}\` = ${formatVal(v)}`
  })

  const sql = `UPDATE \`${tab.table}\` SET ${setClauses.join(', ')} WHERE ${whereClauses.join(' AND ')};`
  copy(sql)
  showToast(`已复制第 ${rowIdx + 1} 行 UPDATE 语句到剪贴板！`, 'success')
}

// 右键菜单中快捷触发删除此行
function deleteRowFromContextMenu() {
  const { tab, rowIdx } = rowContextMenu
  closeRowContextMenu()
  if (!tab || rowIdx < 0) return
  tab.selectedRows = [rowIdx]
  openDeleteRowsModal(tab)
}

function handleGlobalPointerDown(e) {
  // 若刚打开不到 200ms，忽略，防止右键按键抬起或浏览器合成事件触发即刻关闭
  if (Date.now() - lastContextMenuOpenTime < 200 || Date.now() - lastRowContextMenuOpenTime < 200 || Date.now() - lastDbContextMenuOpenTime < 200) return
  if (e?.target?.closest && (e.target.closest('.db-context-menu') || e.target.closest('.db-row-context-menu') || e.target.closest('.db-node-context-menu'))) return
  closeContextMenu()
  closeRowContextMenu()
  closeDbContextMenu()

  // 若点击在筛选浮窗内或触发按钮上，不关闭筛选浮窗
  if (e?.target?.closest && (e.target.closest('.filter-popover-card') || e.target.closest('.where-filter-trigger'))) {
    return
  }
  if (currentTab.value && currentTab.value.showFilterPopover) {
    currentTab.value.showFilterPopover = false
  }

  // 点击外部收起复制 INSERT 下拉菜单
  if (!e?.target?.closest || !e.target.closest('.insert-dropdown-wrap')) {
    activeInsertDropdownTabId.value = ''
    activeQueryResultInsertDropdownTabId.value = ''
  }

  // 点击外部收起列显示下拉卡片
  if (!e?.target?.closest || !e.target.closest('.col-visibility-wrap')) {
    activeColVisibilityTabId.value = ''
  }
}

// 复制表名
function copyTableNameFromMenu() {
  const { table } = contextMenu
  closeContextMenu()
  if (!table) return
  copy(table)
  showToast(`已复制表名「${table}」到剪贴板`, 'success')
}

// 打开设计表结构 Tab
function openDesignTabFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  openTableDesignTab(conn, database, table)
}

// 打开重命名弹窗
function openRenameModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  renameModal.conn = conn
  renameModal.database = database
  renameModal.oldTable = table
  renameModal.newTable = table
  renameModal.loading = false
  renameModal.visible = true
}

// 提交重命名
async function submitRenameTable() {
  const newName = renameModal.newTable.trim()
  if (!newName) {
    showToast('请输入新表名', 'warning')
    return
  }
  if (newName === renameModal.oldTable) {
    showToast('新表名不能与原表名相同', 'warning')
    return
  }

  renameModal.loading = true
  try {
    const res = await silentRun({
      action: 'rename-table',
      connId: renameModal.conn.id,
      database: renameModal.database,
      table: renameModal.oldTable,
      newTable: newName,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${renameModal.oldTable}」已成功重命名为「${newName}」`, 'success')
      // 同步更新打开中的 Tab
      openTabs.value.forEach(tab => {
        if (tab.connId === renameModal.conn.id && tab.database === renameModal.database && tab.table === renameModal.oldTable) {
          tab.table = newName
          if (tab.type === 'table-data') tab.title = newName
          if (tab.type === 'table-schema') tab.title = `结构: ${newName}`
        }
      })
      // 重新加载表列表
      await loadTables(renameModal.conn.id, renameModal.database)
      renameModal.visible = false
    } else {
      showToast(`重命名失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`重命名异常: ${err?.message || err}`, 'error')
  } finally {
    renameModal.loading = false
  }
}

// 打开复制表弹窗
function openCopyModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  copyModal.conn = conn
  copyModal.database = database
  copyModal.sourceTable = table
  copyModal.targetTable = `${table}_copy`
  copyModal.withData = true
  copyModal.loading = false
  copyModal.visible = true
}

// 提交复制表
async function submitCopyTable() {
  const targetName = copyModal.targetTable.trim()
  if (!targetName) {
    showToast('请输入目标表名', 'warning')
    return
  }
  if (targetName === copyModal.sourceTable) {
    showToast('目标表名不能与原表名相同', 'warning')
    return
  }

  copyModal.loading = true
  try {
    const res = await silentRun({
      action: 'copy-table',
      connId: copyModal.conn.id,
      database: copyModal.database,
      table: copyModal.sourceTable,
      targetTable: targetName,
      withData: copyModal.withData,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${copyModal.sourceTable}」已成功复制为「${targetName}」`, 'success')
      await loadTables(copyModal.conn.id, copyModal.database)
      copyModal.visible = false
    } else {
      showToast(`复制表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`复制表异常: ${err?.message || err}`, 'error')
  } finally {
    copyModal.loading = false
  }
}

// 打开清空表二次确认弹窗
function openTruncateModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  truncateModal.conn = conn
  truncateModal.database = database
  truncateModal.table = table
  truncateModal.loading = false
  truncateModal.visible = true
}

// 提交清空表数据
async function submitTruncateTable() {
  const { conn, database, table } = truncateModal
  if (!conn || !database || !table) return

  truncateModal.loading = true
  try {
    const res = await silentRun({
      action: 'truncate-table',
      connId: conn.id,
      database,
      table,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${table}」数据已成功清空`, 'success')
      // 刷新列表和可能打开的表 Tab
      await loadTables(conn.id, database)
      openTabs.value.forEach(tab => {
        if (tab.connId === conn.id && tab.database === database && tab.table === table && tab.type === 'table-data') {
          fetchTableData(tab)
        }
      })
      truncateModal.visible = false
    } else {
      showToast(`清空表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`清空表异常: ${err?.message || err}`, 'error')
  } finally {
    truncateModal.loading = false
  }
}

// 打开删除表二次确认弹窗
function openDropModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return
  dropModal.conn = conn
  dropModal.database = database
  dropModal.table = table
  dropModal.loading = false
  dropModal.visible = true
}

// 提交彻底删除表
async function submitDropTable() {
  const { conn, database, table } = dropModal
  if (!conn || !database || !table) return

  dropModal.loading = true
  try {
    const res = await silentRun({
      action: 'drop-table',
      connId: conn.id,
      database,
      table,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`表「${table}」已彻底删除`, 'success')
      // 移除关联的 Tabs
      const removedIds = openTabs.value
        .filter(t => t.connId === conn.id && t.database === database && t.table === table)
        .map(t => t.id)
      openTabs.value = openTabs.value.filter(t => !removedIds.includes(t.id))
      if (removedIds.includes(activeRightTabId.value)) {
        activeRightTabId.value = openTabs.value[0]?.id || ''
      }
      // 刷新表列表
      await loadTables(conn.id, database)
      dropModal.visible = false
    } else {
      showToast(`删除表失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`删除表异常: ${err?.message || err}`, 'error')
  } finally {
    dropModal.loading = false
  }
}

function handleTableKeyDown(e) {
  if (!isActive.value) return

  // 支持 Ctrl + S 快捷保存表设计结构
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    if (currentTab.value?.type === 'table-design') {
      e.preventDefault()
      handleSaveDesignTab(currentTab.value)
      return
    }
  }

  // 按 Escape 优先逐层关闭弹窗、右键菜单、筛选弹层、单元格就地编辑、空白草稿行或输入失焦，彻底防止意外退出数据库工具
  if (e.key === 'Escape') {
    if (currentTab.value?.previewModal?.visible) {
      currentTab.value.previewModal.visible = false
    } else if (showSqlHistoryDrawer.value) {
      showSqlHistoryDrawer.value = false
    } else if (activeColVisibilityTabId.value) {
      activeColVisibilityTabId.value = ''
    } else if (activeInsertDropdownTabId.value || activeQueryResultInsertDropdownTabId.value) {
      activeInsertDropdownTabId.value = ''
      activeQueryResultInsertDropdownTabId.value = ''
    } else if (contextMenu.visible) {
      closeContextMenu()
    } else if (rowContextMenu.visible) {
      closeRowContextMenu()
    } else if (currentTab.value?.filterPopover?.visible) {
      currentTab.value.filterPopover.visible = false
    } else if (deleteRowModal.visible) {
      deleteRowModal.visible = false
    } else if (dropModal.visible) {
      dropModal.visible = false
    } else if (truncateModal.visible) {
      truncateModal.visible = false
    } else if (copyModal.visible) {
      copyModal.visible = false
    } else if (renameModal.visible) {
      renameModal.visible = false
    } else if (currentTab.value?.insertModal?.visible) {
      currentTab.value.insertModal.visible = false
    } else if (currentTab.value?.editCellModal?.visible) {
      currentTab.value.editCellModal.visible = false
    } else if (showConnModal.value) {
      showConnModal.value = false
    } else if (inlineEditing.rowIdx >= 0) {
      finishCellEdit(currentTab.value, false)
    } else if (currentTab.value?.newDraftRows?.length) {
      // 若最后一行是未填写内容的空草稿行，按 Esc 自动撤销/移除该空行
      const drafts = currentTab.value.newDraftRows
      const lastDraft = drafts[drafts.length - 1]
      const isEmpty = (currentTab.value.columns || []).every(c => !lastDraft[c])
      if (isEmpty) {
        drafts.pop()
      }
    }

    const activeEl = document.activeElement
    if (activeEl && (activeEl.tagName === 'INPUT' || activeEl.tagName === 'TEXTAREA')) {
      activeEl.blur()
    }

    // 只要处于数据库工具内，所有 Esc 事件一律在此拦截消费，绝不向外层冒泡退出工具
    e.preventDefault()
    e.stopPropagation()
    return
  }

  if (!currentTab.value || currentTab.value.type !== 'table-data') return
  const tab = currentTab.value

  // Ctrl+C / Cmd+C: 复制选中行
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'c') {
    const activeEl = document.activeElement
    if (activeEl && (activeEl.tagName === 'INPUT' || activeEl.tagName === 'TEXTAREA') && activeEl.selectionStart !== activeEl.selectionEnd) {
      return // 用户正在选中文本框内的局部文本，保留系统原生复制
    }
    if (tab.selectedRows && tab.selectedRows.length > 0) {
      e.preventDefault()
      copySelectedRowsData(tab)
    }
  }

  // Ctrl+V / Cmd+V: 粘贴为多行草稿
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'v') {
    const activeEl = document.activeElement
    // 如果焦点在普通的非表格单元格输入框中，不拦截
    if (activeEl && (activeEl.tagName === 'INPUT' || activeEl.tagName === 'TEXTAREA') && !activeEl.classList.contains('draft-cell-input') && !activeEl.classList.contains('inline-cell-input')) {
      return
    }
    navigator.clipboard.readText().then(text => {
      if (text && (text.includes('\n') || text.includes('\t'))) {
        e.preventDefault()
        pasteRowsData(tab, text)
      }
    }).catch(() => {})
  }
}

// ==========================================
// 6.3 数据库节点右键菜单与库管理 (新建/删除库)
// ==========================================
let lastDbContextMenuOpenTime = 0
const dbContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  conn: null,
  database: '',
})

function openDbContextMenu(e, conn, dbName) {
  if (e) {
    if (e.preventDefault) e.preventDefault()
    if (e.stopPropagation) e.stopPropagation()
  }
  lastDbContextMenuOpenTime = Date.now()
  closeContextMenu()
  closeRowContextMenu()

  const clientX = e?.clientX ?? (window.innerWidth / 2)
  const clientY = e?.clientY ?? (window.innerHeight / 2)
  const menuWidth = 190
  const menuHeight = 220
  const x = Math.min(clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(clientY, window.innerHeight - menuHeight - 10)

  dbContextMenu.x = Math.max(10, x)
  dbContextMenu.y = Math.max(10, y)
  dbContextMenu.conn = conn
  dbContextMenu.database = dbName
  dbContextMenu.visible = true
}

function closeDbContextMenu() {
  dbContextMenu.visible = false
}

// 复制库名
function copyDatabaseNameFromMenu() {
  const { database } = dbContextMenu
  closeDbContextMenu()
  if (!database) return
  copy(database)
  showToast(`已复制数据库名「${database}」到剪贴板`, 'success')
}

// 刷新库
function refreshDatabaseFromMenu() {
  const { conn, database } = dbContextMenu
  closeDbContextMenu()
  if (!conn || !database) return
  loadTables(conn.id, database)
  showToast(`已刷新数据库「${database}」`, 'info')
}

// 新建数据库弹窗状态
const createDbModal = reactive({
  visible: false,
  conn: null,
  name: '',
  charset: 'utf8mb4',
  collation: 'utf8mb4_general_ci',
  submitting: false,
})

function openCreateDbModal(conn) {
  createDbModal.conn = conn
  createDbModal.name = ''
  createDbModal.charset = 'utf8mb4'
  createDbModal.collation = 'utf8mb4_general_ci'
  createDbModal.submitting = false
  createDbModal.visible = true
}

function onCharsetChange() {
  if (createDbModal.charset === 'utf8mb4') {
    createDbModal.collation = 'utf8mb4_general_ci'
  } else if (createDbModal.charset === 'utf8') {
    createDbModal.collation = 'utf8_general_ci'
  } else if (createDbModal.charset === 'gbk') {
    createDbModal.collation = 'gbk_chinese_ci'
  } else if (createDbModal.charset === 'latin1') {
    createDbModal.collation = 'latin1_swedish_ci'
  }
}

async function submitCreateDb() {
  const dbName = createDbModal.name.trim()
  if (!dbName) {
    showToast('请输入数据库名称', 'warning')
    return
  }
  createDbModal.submitting = true
  try {
    const res = await silentRun({
      action: 'create-database',
      connId: createDbModal.conn.id,
      database: dbName,
      charset: createDbModal.charset,
      collation: createDbModal.collation,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`数据库「${dbName}」创建成功！`, 'success')
      createDbModal.visible = false
      await loadDatabases(createDbModal.conn.id)
      expandedDbs.add(`${createDbModal.conn.id}_${dbName}`)
      await loadTables(createDbModal.conn.id, dbName)
    } else {
      showToast(`创建数据库失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`创建数据库异常: ${err?.message || err}`, 'error')
  } finally {
    createDbModal.submitting = false
  }
}

// 删除数据库二次确认弹窗
const dropDbModal = reactive({
  visible: false,
  conn: null,
  database: '',
  inputName: '',
  loading: false,
})

function openDropDbModalFromMenu() {
  const { conn, database } = dbContextMenu
  closeDbContextMenu()
  if (!conn || !database) return
  dropDbModal.conn = conn
  dropDbModal.database = database
  dropDbModal.inputName = ''
  dropDbModal.loading = false
  dropDbModal.visible = true
}

async function submitDropDatabase() {
  const { conn, database, inputName } = dropDbModal
  if (!conn || !database) return
  if (inputName.trim() !== database) {
    showToast('输入的数据库名称不匹配，请重新输入', 'warning')
    return
  }

  dropDbModal.loading = true
  try {
    const res = await silentRun({
      action: 'drop-database',
      connId: conn.id,
      database,
    })
    const isOk = res && (res.ok === true || !res.error)
    if (isOk) {
      showToast(`数据库「${database}」已彻底删除`, 'success')
      expandedDbs.delete(`${conn.id}_${database}`)
      const removedIds = openTabs.value
        .filter(t => t.connId === conn.id && t.database === database)
        .map(t => t.id)
      openTabs.value = openTabs.value.filter(t => !removedIds.includes(t.id))
      if (removedIds.includes(activeRightTabId.value)) {
        activeRightTabId.value = openTabs.value[0]?.id || ''
      }
      await loadDatabases(conn.id)
      dropDbModal.visible = false
    } else {
      showToast(`删除数据库失败: ${res?.error || res?.message || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(`删除数据库异常: ${err?.message || err}`, 'error')
  } finally {
    dropDbModal.loading = false
  }
}

// ==========================================
// 6.4 导出数据库/数据表为 .sql 文件 (支持按表自定义选择结构/数据)
// ==========================================
const exportSqlModal = reactive({
  visible: false,
  conn: null,
  database: '',
  availableTables: [], // [{ name, type, rows, comment }]
  selectedTables: [],  // string[] 表名
  tableTypeMap: {},    // { [tableName]: 'both' | 'structure' | 'data' } 每张表个性化导出模式
  tableSearch: '',
  dumpType: 'both',    // 全局默认 'both' | 'structure' | 'data'
  dropTable: true,     // 是否包含 DROP TABLE IF EXISTS 语句
  createDb: true,      // 是否包含 CREATE DATABASE IF NOT EXISTS 语句
  loadingTables: false,
  exporting: false,
})

// 过滤后的表列表（支持按表名及注释模糊检索）
const filteredExportTables = computed(() => {
  const query = (exportSqlModal.tableSearch || '').trim().toLowerCase()
  if (!query) {
    return exportSqlModal.availableTables
  }
  return exportSqlModal.availableTables.filter(t => {
    const nameMatch = (t.name || '').toLowerCase().includes(query)
    const commentMatch = (t.comment || '').toLowerCase().includes(query)
    return nameMatch || commentMatch
  })
})

// 获取某张表的导出模式
function getTableDumpType(tableName) {
  return exportSqlModal.tableTypeMap[tableName] || exportSqlModal.dumpType || 'both'
}

// 设置某张表的导出模式（若未勾选则自动勾选）
function setTableDumpType(tableName, type) {
  exportSqlModal.tableTypeMap[tableName] = type
  if (!exportSqlModal.selectedTables.includes(tableName)) {
    exportSqlModal.selectedTables.push(tableName)
  }
}

// 批量设置导出模式（对全部可用表或已选表快速统一设定）
function batchSetDumpType(type) {
  exportSqlModal.dumpType = type
  const targetList = exportSqlModal.selectedTables.length ? exportSqlModal.selectedTables : exportSqlModal.availableTables.map(t => t.name)
  for (const name of targetList) {
    exportSqlModal.tableTypeMap[name] = type
  }
  if (!exportSqlModal.selectedTables.length) {
    exportSqlModal.selectedTables = [...targetList]
  }
}

// 导出模式统计明细
const exportTypeStats = computed(() => {
  let bothCount = 0
  let structCount = 0
  let dataCount = 0
  for (const name of exportSqlModal.selectedTables) {
    const t = getTableDumpType(name)
    if (t === 'structure') structCount++
    else if (t === 'data') dataCount++
    else bothCount++
  }
  return { bothCount, structCount, dataCount }
})

function selectAllExportTables() {
  exportSqlModal.selectedTables = exportSqlModal.availableTables.map(t => t.name)
}

function deselectAllExportTables() {
  exportSqlModal.selectedTables = []
}

function invertExportTableSelection() {
  const currentSet = new Set(exportSqlModal.selectedTables)
  exportSqlModal.selectedTables = exportSqlModal.availableTables
    .map(t => t.name)
    .filter(name => !currentSet.has(name))
}

function toggleExportTable(tableName) {
  const idx = exportSqlModal.selectedTables.indexOf(tableName)
  if (idx >= 0) {
    exportSqlModal.selectedTables.splice(idx, 1)
  } else {
    exportSqlModal.selectedTables.push(tableName)
  }
}

// 从数据库节点右键打开导出弹窗（默认全选该库下所有表）
async function openExportDatabaseSqlModal(conn, database) {
  closeDbContextMenu()
  if (!conn || !database) return

  exportSqlModal.conn = conn
  exportSqlModal.database = database
  exportSqlModal.tableSearch = ''
  exportSqlModal.dumpType = 'both'
  exportSqlModal.dropTable = true
  exportSqlModal.createDb = true
  exportSqlModal.exporting = false
  exportSqlModal.loadingTables = true
  exportSqlModal.tableTypeMap = {}
  exportSqlModal.visible = true

  let tables = getConnState(conn.id).tablesMap[database] || []
  if (!tables.length) {
    try {
      await loadTables(conn.id, database)
      tables = getConnState(conn.id).tablesMap[database] || []
    } catch (err) {
      console.error('加载数据表失败', err)
    }
  }
  exportSqlModal.availableTables = tables
  // 默认全选该数据库下的所有表，并初始化每张表的类型为 both
  exportSqlModal.selectedTables = tables.map(t => t.name)
  const map = {}
  for (const t of tables) {
    map[t.name] = 'both'
  }
  exportSqlModal.tableTypeMap = map
  exportSqlModal.loadingTables = false
}

// 从单表右键打开导出弹窗（默认只勾选选中的单表，亦可自由勾选其它表）
async function openExportSqlModalFromMenu() {
  const { conn, database, table } = contextMenu
  closeContextMenu()
  if (!conn || !database || !table) return

  exportSqlModal.conn = conn
  exportSqlModal.database = database
  exportSqlModal.tableSearch = ''
  exportSqlModal.dumpType = 'both'
  exportSqlModal.dropTable = true
  exportSqlModal.createDb = false
  exportSqlModal.exporting = false
  exportSqlModal.loadingTables = true
  exportSqlModal.tableTypeMap = {}
  exportSqlModal.visible = true

  let tables = getConnState(conn.id).tablesMap[database] || []
  if (!tables.length) {
    try {
      await loadTables(conn.id, database)
      tables = getConnState(conn.id).tablesMap[database] || []
    } catch (err) {
      console.error('加载数据表失败', err)
    }
  }
  exportSqlModal.availableTables = tables
  exportSqlModal.selectedTables = [table]
  const map = {}
  for (const t of tables) {
    map[t.name] = 'both'
  }
  exportSqlModal.tableTypeMap = map
  exportSqlModal.loadingTables = false
}

async function submitExportSql() {
  const { conn, database, selectedTables, dumpType, dropTable, createDb } = exportSqlModal
  if (!conn || !database) return
  if (!selectedTables.length) {
    showToast('请至少勾选一张要导出的数据表', 'warning')
    return
  }

  // 构造每张表的独立导出模式
  const tableConfigs = selectedTables.map(name => ({
    table: name,
    dumpType: getTableDumpType(name),
  }))

  exportSqlModal.exporting = true
  try {
    const res = await silentRun({
      action: 'dump-database-sql',
      connId: conn.id,
      database,
      tableConfigs,
      tables: [...selectedTables],
      dumpType,
      dropTable,
      createDb,
    })
    if (res?.error) {
      showToast(`导出 SQL 失败: ${res.error}`, 'error')
      return
    }
    const sqlContent = res?.sql || ''
    if (!sqlContent) {
      showToast('导出的 SQL 内容为空', 'warning')
      return
    }

    const blob = new Blob([sqlContent], { type: 'application/sql;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    const now = new Date()
    const pad = n => String(n).padStart(2, '0')
    const timeStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
    const prefix = selectedTables.length === 1 ? selectedTables[0] : database
    a.href = url
    a.download = `${prefix}_dump_${timeStr}.sql`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)

    const rowCountText = res?.rowCount !== undefined ? ` (共 ${Number(res.rowCount).toLocaleString()} 条记录)` : ''
    showToast(`已成功导出 ${selectedTables.length} 张表${rowCountText}为 .sql 文件！`, 'success')
    exportSqlModal.visible = false
  } catch (err) {
    showToast(`导出 SQL 异常: ${err?.message || err}`, 'error')
  } finally {
    exportSqlModal.exporting = false
  }
}

// ==========================================
// 6.5 运行本地 .sql 脚本文件
// ==========================================
const execSqlScriptModal = reactive({
  visible: false,
  conn: null,
  database: '',
  fileName: '',
  fileSize: 0,
  fileContent: '',
  stopOnError: true,
  running: false,
  report: null,
})

function openExecSqlScriptModal(conn, dbName = '') {
  closeDbContextMenu()
  execSqlScriptModal.conn = conn
  execSqlScriptModal.database = dbName || conn.database || ''
  execSqlScriptModal.fileName = ''
  execSqlScriptModal.fileSize = 0
  execSqlScriptModal.fileContent = ''
  execSqlScriptModal.stopOnError = true
  execSqlScriptModal.running = false
  execSqlScriptModal.report = null
  execSqlScriptModal.visible = true
}

function handleSelectSqlScriptFile(e) {
  const file = e.target?.files?.[0]
  if (!file) return
  execSqlScriptModal.fileName = file.name
  execSqlScriptModal.fileSize = file.size
  execSqlScriptModal.report = null

  const reader = new FileReader()
  reader.onload = (event) => {
    execSqlScriptModal.fileContent = event.target?.result || ''
  }
  reader.readAsText(file)
}

async function submitExecSqlScript() {
  if (!execSqlScriptModal.fileContent) {
    showToast('请先选择有效的 .sql 脚本文件', 'warning')
    return
  }
  execSqlScriptModal.running = true
  execSqlScriptModal.report = null
  try {
    const res = await silentRun({
      action: 'exec-sql-script',
      connId: execSqlScriptModal.conn.id,
      database: execSqlScriptModal.database,
      sql: execSqlScriptModal.fileContent,
    })
    if (res?.error) {
      showToast(`执行脚本失败: ${res.error}`, 'error')
      return
    }
    execSqlScriptModal.report = res
    if (res?.failed === 0) {
      showToast(`SQL 脚本执行完成：成功执行 ${res.success} 条语句 (${res.executionMs} ms)`, 'success')
      if (execSqlScriptModal.conn && execSqlScriptModal.database) {
        loadTables(execSqlScriptModal.conn.id, execSqlScriptModal.database)
      }
    } else {
      showToast(`脚本执行有报错：成功 ${res?.success || 0} 条，失败 ${res?.failed || 0} 条`, 'warning')
    }
  } catch (err) {
    showToast(`运行 SQL 脚本异常: ${err?.message || err}`, 'error')
  } finally {
    execSqlScriptModal.running = false
  }
}

// ==========================================
// 6.6 单元格超长内容 / JSON 编辑弹窗 (cellDetailModal)
// ==========================================
const cellDetailModal = reactive({
  visible: false,
  tab: null,
  rowIdx: -1,
  col: '',
  val: '',
  isNull: false,
  isValidJson: false,
  originalVal: null,
})

function checkCellJsonValidity(text) {
  if (!text || typeof text !== 'string') return false
  const trimmed = text.trim()
  if (!trimmed.startsWith('{') && !trimmed.startsWith('[')) return false
  try {
    JSON.parse(trimmed)
    return true
  } catch {
    return false
  }
}

function openCellDetailModal(tab, rowIdx, col) {
  if (!tab || rowIdx < 0 || !col) return
  const row = tab.rows?.[rowIdx]
  if (!row) return

  const curVal = row[col]
  cellDetailModal.tab = tab
  cellDetailModal.rowIdx = rowIdx
  cellDetailModal.col = col
  cellDetailModal.originalVal = curVal
  cellDetailModal.isNull = curVal === null || curVal === undefined
  cellDetailModal.val = cellDetailModal.isNull ? '' : String(curVal)
  cellDetailModal.isValidJson = !cellDetailModal.isNull && checkCellJsonValidity(cellDetailModal.val)
  cellDetailModal.visible = true
}

function onCellDetailInput() {
  cellDetailModal.isNull = false
  cellDetailModal.isValidJson = checkCellJsonValidity(cellDetailModal.val)
}

function setCellDetailNull() {
  cellDetailModal.isNull = true
  cellDetailModal.val = ''
  cellDetailModal.isValidJson = false
}

function setCellDetailEmptyStr() {
  cellDetailModal.isNull = false
  cellDetailModal.val = ''
  cellDetailModal.isValidJson = false
}

function formatCellDetailJson() {
  try {
    const parsed = JSON.parse(cellDetailModal.val)
    cellDetailModal.val = JSON.stringify(parsed, null, 2)
    cellDetailModal.isValidJson = true
    showToast('JSON 已成功格式化', 'success')
  } catch (err) {
    showToast('当前文本不是有效的 JSON，无法格式化', 'warning')
  }
}

function minifyCellDetailJson() {
  try {
    const parsed = JSON.parse(cellDetailModal.val)
    cellDetailModal.val = JSON.stringify(parsed)
    cellDetailModal.isValidJson = true
    showToast('JSON 已压缩为单行', 'success')
  } catch (err) {
    showToast('当前文本不是有效的 JSON，无法压缩', 'warning')
  }
}

function copyCellDetailContent() {
  if (cellDetailModal.isNull) {
    copy('NULL')
    showToast('已复制 NULL 到剪贴板', 'success')
  } else {
    copy(cellDetailModal.val)
    showToast('已复制内容到剪贴板', 'success')
  }
}

function applyCellDetailModal() {
  const { tab, rowIdx, col, isNull, val } = cellDetailModal
  if (!tab || rowIdx < 0 || !col) return

  const finalVal = isNull ? null : val
  if (!tab.dirtyCells[rowIdx]) {
    tab.dirtyCells[rowIdx] = {}
  }
  tab.dirtyCells[rowIdx][col] = finalVal
  if (tab.rows?.[rowIdx]) {
    tab.rows[rowIdx][col] = finalVal
  }

  showToast(`已暂存第 ${rowIdx + 1} 行「${col}」的修改`, 'success')
  cellDetailModal.visible = false
}

function openCellDetailFromMenu() {
  const { tab, rowIdx, col } = rowContextMenu
  closeRowContextMenu()
  if (!tab || rowIdx < 0 || !col) return
  openCellDetailModal(tab, rowIdx, col)
}

function setCellNullFromMenu() {
  const { tab, rowIdx, col } = rowContextMenu
  closeRowContextMenu()
  if (!tab || rowIdx < 0 || !col) return
  if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
  tab.dirtyCells[rowIdx][col] = null
  if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = null
  showToast(`已将第 ${rowIdx + 1} 行「${col}」设为 NULL`, 'success')
}

function setCellEmptyStrFromMenu() {
  const { tab, rowIdx, col } = rowContextMenu
  closeRowContextMenu()
  if (!tab || rowIdx < 0 || !col) return
  if (!tab.dirtyCells[rowIdx]) tab.dirtyCells[rowIdx] = {}
  tab.dirtyCells[rowIdx][col] = ''
  if (tab.rows?.[rowIdx]) tab.rows[rowIdx][col] = ''
  showToast(`已将第 ${rowIdx + 1} 行「${col}」设为空文本 ("")`, 'success')
}

// 表设计器智能联动
function onDesignColumnNameChange(tab, col) {
  if (!col || !col.name) return
  const name = col.name.trim().toLowerCase()

  if (name === 'id') {
    col.type = 'BIGINT'
    col.length = '20'
    col.isPrimaryKey = true
    col.isAutoInc = true
    col.allowNull = false
    col.defaultVal = ''
    col.comment = col.comment || '主键ID'
    return
  }
  if (name.endsWith('_id') || name.endsWith('id')) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'BIGINT'
      col.length = '20'
      col.allowNull = false
      col.defaultVal = '0'
    }
    return
  }
  if (/^(status|state|is_|has_|flag|type)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'TINYINT'
      col.length = '1'
      col.defaultVal = '0'
      col.allowNull = false
    }
    return
  }
  if (/(price|amount|money|cost|balance|fee|total)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'DECIMAL'
      col.length = '10,2'
      col.defaultVal = '0.00'
      col.allowNull = false
    }
    return
  }
  if (name.endsWith('_at') || name.endsWith('_time') || /(time|date|create_at|update_at|created_at|updated_at)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'DATETIME'
      col.length = ''
      col.defaultVal = ''
    }
    return
  }
  if (/(content|detail|remark|description|intro|body|notes|html|text)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'TEXT'
      col.length = ''
      col.defaultVal = ''
    }
    return
  }
  if (name.endsWith('_json') || /(json|config|payload|extra|metadata|settings)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'JSON'
      col.length = ''
      col.defaultVal = ''
    }
    return
  }
}

function onDesignAutoIncChange(col) {
  if (col.isAutoInc) {
    col.isPrimaryKey = true
    col.allowNull = false
    if (!/INT/i.test(col.type)) {
      col.type = 'BIGINT'
      col.length = '20'
    }
  }
}

// 智能词法拆分，获取光标所在单条 SQL
function findStatementAtCursor(sqlText, cursorPos) {
  if (!sqlText) return ''
  const len = sqlText.length
  let inSingleQuote = false
  let inDoubleQuote = false
  let inBacktick = false
  let inLineComment = false
  let inBlockComment = false

  const statements = []
  let stmtStart = 0

  for (let i = 0; i < len; i++) {
    const ch = sqlText[i]
    const next = i + 1 < len ? sqlText[i + 1] : ''

    if (inLineComment) {
      if (ch === '\n') inLineComment = false
      continue
    }
    if (inBlockComment) {
      if (ch === '*' && next === '/') {
        inBlockComment = false
        i++
      }
      continue
    }
    if (inSingleQuote) {
      if (ch === '\\') { i++; continue }
      if (ch === '\'') inSingleQuote = false
      continue
    }
    if (inDoubleQuote) {
      if (ch === '\\') { i++; continue }
      if (ch === '"') inDoubleQuote = false
      continue
    }
    if (inBacktick) {
      if (ch === '`') inBacktick = false
      continue
    }

    if (ch === '-' && next === '-') {
      inLineComment = true
      i++
      continue
    }
    if (ch === '/' && next === '*') {
      inBlockComment = true
      i++
      continue
    }
    if (ch === '\'') { inSingleQuote = true; continue }
    if (ch === '"') { inDoubleQuote = true; continue }
    if (ch === '`') { inBacktick = true; continue }

    if (ch === ';') {
      statements.push({
        start: stmtStart,
        end: i + 1,
        sql: sqlText.substring(stmtStart, i + 1).trim(),
      })
      stmtStart = i + 1
    }
  }

  if (stmtStart < len) {
    const remaining = sqlText.substring(stmtStart).trim()
    if (remaining) {
      statements.push({
        start: stmtStart,
        end: len,
        sql: remaining,
      })
    }
  }

  if (!statements.length) return sqlText.trim()

  for (const s of statements) {
    if (cursorPos >= s.start && cursorPos <= s.end) {
      return s.sql
    }
  }

  return statements[statements.length - 1].sql
}

// EXPLAIN 诊断分析计算
function getExplainDiagnostic(result) {
  if (!result || !result.columns || !result.rows || !result.rows.length) return null
  const cols = result.columns.map(c => c.toLowerCase())
  const hasType = cols.includes('type')
  const hasKey = cols.includes('key')
  const hasExtra = cols.includes('extra')
  if (!hasType || !hasKey) return null

  let hasAll = false
  let hasFilesort = false
  let hasTempTable = false
  let noIndexRows = []

  result.rows.forEach(r => {
    const t = String(r.type || r.TYPE || '').toUpperCase()
    const k = r.key || r.KEY
    const extra = String(r.Extra || r.extra || '')

    if (t === 'ALL') {
      hasAll = true
      noIndexRows.push(r.table || r.TABLE || '未知表')
    }
    if (extra.includes('Using filesort')) hasFilesort = true
    if (extra.includes('Using temporary')) hasTempTable = true
  })

  let level = 'good'
  let title = '性能优异'
  let summary = '查询合理利用了索引，未检测到严重全表扫描或外部临时表瓶颈。'

  if (hasAll || hasFilesort || hasTempTable) {
    if (hasAll && (hasFilesort || hasTempTable)) {
      level = 'danger'
      title = '存在严重性能隐患'
      summary = `存在全表扫描 (${noIndexRows.join(', ')}) 且伴随外部排序/临时表，强烈建议为关联列或筛选列建立索引。`
    } else {
      level = 'warning'
      title = '存在优化空间'
      summary = hasAll ? `表 [${noIndexRows.join(', ')}] 进行了全表扫描 (ALL)，建议检查 WHERE/JOIN 条件是否有可用索引。` : '检测到 Using filesort / Using temporary，建议优化 ORDER BY 或 GROUP BY 字段索引。'
    }
  }

  return { level, title, summary, hasAll, hasFilesort, hasTempTable, noIndexRows }
}

onMounted(() => {
  loadConnections()
  loadSqlHistory()
  window.addEventListener('pointerdown', handleGlobalPointerDown)
  window.addEventListener('click', handleGlobalPointerDown)
  window.addEventListener('contextmenu', handleGlobalPointerDown)
  window.addEventListener('keydown', handleTableKeyDown, true)
})

onUnmounted(() => {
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
</script>

<template>
  <ToolLayout
    :tool="props.tool"
    hide-footer
    class="db-client-root"
    @back="emit('back')"
    @open-doc="emit('open-doc')"
  >
    <div class="db-client-container">
      <!-- 主工作区：左侧库表树 + 右侧多 Tab 工作区 -->
      <div class="db-body">
        <!-- 左侧连接与库表树 -->
        <div class="db-sidebar">
          <!-- 侧边栏顶部快捷操作条 (新建连接) -->
          <div class="sidebar-top-bar">
            <button class="sidebar-new-btn primary" title="新建 MySQL 实例连接" @click="openAddConnModal('mysql')">
              <span class="btn-ico">➕</span>
              <span>新建 MySQL</span>
            </button>
            <button class="sidebar-new-btn secondary" title="打开本地 SQLite 文件数据库" @click="openAddConnModal('sqlite')">
              <span class="btn-ico">📂</span>
              <span>打开 SQLite</span>
            </button>
          </div>

          <div class="sidebar-search">
            <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
            <input
              v-model="connectionFilter"
              type="text"
              class="tree-search-input"
              placeholder="搜索连接 / 库名 / 表名..."
            />
          </div>

          <div class="sidebar-tree">
            <div
              v-for="conn in filteredConnections"
              :key="conn.id"
              class="conn-node-wrap"
              :class="{
                'is-expanded': getConnState(conn.id).expanded,
                'is-active': activeConnId === conn.id,
              }"
            >
              <!-- 连接根节点 -->
              <div
                class="conn-node"
                :class="{
                  active: activeConnId === conn.id,
                  connected: getConnState(conn.id).isConnected,
                  connecting: connectingConnId === conn.id,
                }"
                @click="toggleConnExpand(conn)"
              >
                <span class="expand-arrow" :class="{ open: getConnState(conn.id).expanded }">
                  ▶
                </span>

                <span class="conn-icon" :class="conn.type">
                  <template v-if="conn.type === 'sqlite'">🗄️</template>
                  <template v-else>🐬</template>
                </span>

                <span class="conn-name" :title="conn.name">{{ conn.name }}</span>

                <span
                  class="status-dot"
                  :class="{
                    online: getConnState(conn.id).isConnected,
                    busy: connectingConnId === conn.id,
                  }"
                  :title="getConnState(conn.id).isConnected ? '已连接' : '未连接'"
                ></span>

                <!-- 连接右侧操作组 -->
                <div class="conn-hover-actions" @click.stop>
                  <button
                    v-if="getConnState(conn.id).isConnected && conn.type === 'mysql'"
                    class="tiny-icon-btn"
                    title="新建数据库 (CREATE DATABASE)"
                    @click.stop="openCreateDbModal(conn)"
                  >
                    ➕
                  </button>
                  <button
                    v-if="getConnState(conn.id).isConnected"
                    class="tiny-icon-btn"
                    title="新建 SQL 查询"
                    @click="openSqlConsoleTab(conn)"
                  >
                    ⚡
                  </button>
                  <button
                    v-if="getConnState(conn.id).isConnected"
                    class="tiny-icon-btn"
                    title="断开连接"
                    @click="disconnectConn(conn.id)"
                  >
                    🔌
                  </button>
                  <button
                    class="tiny-icon-btn"
                    title="编辑连接"
                    @click="openEditConnModal(conn)"
                  >
                    ✏️
                  </button>
                  <button
                    class="tiny-icon-btn danger"
                    title="删除连接"
                    @click="deleteConn(conn)"
                  >
                    🗑️
                  </button>
                </div>
              </div>

              <!-- 连接失败提示栏 -->
              <div
                v-if="getConnState(conn.id).error && !getConnState(conn.id).isConnected"
                class="conn-error-badge"
              >
                <div class="conn-error-text" :title="getConnState(conn.id).error">
                  ⚠️ {{ getConnState(conn.id).error }}
                </div>
                <button class="conn-fix-btn" @click.stop="openEditConnModal(conn)">
                  修改配置
                </button>
              </div>

              <!-- 连接子节点（展开数据库与表） -->
              <div
                v-if="getConnState(conn.id).expanded && getConnState(conn.id).isConnected"
                class="conn-children"
              >
                <div
                  v-for="dbName in getConnState(conn.id).databases"
                  :key="dbName"
                  class="database-node-wrap"
                  :class="{
                    'is-expanded': isDbExpanded(conn.id, dbName),
                    'is-active': isDbActive(conn.id, dbName),
                  }"
                >
                  <!-- 数据库节点 -->
                  <div
                    class="db-node"
                    :class="{
                      active: isDbActive(conn.id, dbName),
                      expanded: isDbExpanded(conn.id, dbName),
                    }"
                    @click="handleDbNodeClick(conn, dbName)"
                    @contextmenu.stop.prevent="openDbContextMenu($event, conn, dbName)"
                  >
                    <span
                      class="expand-arrow"
                      :class="{ open: isDbExpanded(conn.id, dbName) }"
                      @click.stop="toggleDbExpand(conn.id, dbName)"
                    >
                      ▶
                    </span>
                    <span class="db-icon">
                      <svg class="db-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                        <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                        <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
                      </svg>
                    </span>
                    <span class="db-title">{{ dbName }}</span>
                    <button
                      class="tiny-icon-btn"
                      title="在此库新建查询"
                      @click.stop="openSqlConsoleTab(conn, dbName)"
                    >
                      ⚡
                    </button>
                    <button
                      v-if="conn.type === 'mysql'"
                      class="tiny-icon-btn"
                      title="在此库新建数据表"
                      @click.stop="openNewTableDesignTab(conn, dbName)"
                    >
                      ➕
                    </button>
                  </div>

                  <!-- 数据表列表 (展开时展示) -->
                  <div
                    v-if="isDbExpanded(conn.id, dbName) && getConnState(conn.id).tablesMap[dbName]"
                    class="tables-list"
                  >
                    <div
                      v-for="table in getConnState(conn.id).tablesMap[dbName]"
                      :key="table.name"
                      class="table-item"
                      :class="{ active: isTableActive(conn.id, dbName, table.name) }"
                      @click="handleTableClick(conn, dbName, table.name)"
                      @contextmenu.stop.prevent="openTableContextMenu($event, conn, dbName, table.name)"
                    >
                      <span class="tbl-icon" :class="{ 'is-view': table.type === 'view' }">
                        <svg v-if="table.type === 'view'" class="view-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                          <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path>
                          <circle cx="12" cy="12" r="3"></circle>
                        </svg>
                        <svg v-else class="table-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                          <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                          <line x1="3" y1="9" x2="21" y2="9"></line>
                          <line x1="9" y1="9" x2="9" y2="20"></line>
                        </svg>
                      </span>
                      <span class="tbl-name" :title="table.name">{{ table.name }}</span>
                      <span v-if="isTableActive(conn.id, dbName, table.name)" class="active-table-badge" title="当前激活查看的表">当前</span>
                      <span v-else-if="table.rows > 0" class="tbl-badge">{{ table.rows }}行</span>

                      <div class="table-actions" @click.stop>
                        <button
                          class="tiny-btn"
                          title="查看表结构与 DDL"
                          @click="openTableSchemaTab(conn, dbName, table.name)"
                        >
                          结构
                        </button>
                        <button
                          v-if="conn.type === 'mysql'"
                          class="tiny-btn"
                          title="可视化设计表字段、类型与索引"
                          @click="openTableDesignTab(conn, dbName, table.name)"
                        >
                          设计
                        </button>
                        <button
                          class="tiny-btn"
                          title="管理表: 重命名 / 复制 / 清空 / 删除 (也可直接鼠标右键)"
                          @click.stop="openTableContextMenu($event, conn, dbName, table.name)"
                        >
                          ⚙️
                        </button>
                      </div>
                    </div>

                    <div
                      v-if="!getConnState(conn.id).tablesMap[dbName].length"
                      class="empty-hint"
                    >
                      (暂无数据表)
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="!filteredConnections.length" class="empty-tree">
              未找到匹配的数据库连接
            </div>
          </div>
        </div>

        <!-- 右侧主工作区：多 Tab 切换 -->
        <div class="db-main">
          <!-- 标签页栏 -->
          <div class="tabs-header">
            <div class="tabs-list">
              <div
                v-for="tab in openTabs"
                :key="tab.id"
                class="tab-item"
                :class="{ active: activeRightTabId === tab.id }"
                @click="activeRightTabId = tab.id"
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
                  <template v-else-if="tab.type === 'table-schema'">📐</template>
                  <template v-else-if="tab.type === 'table-design'">🛠️</template>
                  <template v-else>⚡</template>
                </span>
                <span class="tab-title">{{ tab.title }}</span>
                <button
                  class="tab-close-btn"
                  title="关闭标签"
                  @click.stop="closeTab(tab.id)"
                >
                  ✕
                </button>
              </div>
            </div>
          </div>

          <!-- 标签页内容体 -->
          <div class="tabs-content">
            <!-- 场景 0：无打开的 Tab 时的欢迎空状态 -->
            <div v-if="!currentTab" class="empty-workspace">
              <div class="empty-icon">🗄️</div>
              <h3>欢迎使用 Toolbox 数据库工作台</h3>
              <p>请在左侧连接列表中选择一个表浏览数据，或点击上方「新建查询」执行 SQL 脚本。</p>
            </div>

            <!-- 场景 0.5：数据库概览与表对象清单 Tab (type: 'db-overview') -->
            <div
              v-else-if="currentTab.type === 'db-overview'"
              class="tab-pane db-overview-pane"
            >
              <!-- 顶部概览操作条 -->
              <div class="pane-toolbar">
                <div class="tool-group">
                  <div class="db-meta-badge">
                    <span class="db-meta-icon">
                      <svg class="db-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                        <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                        <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
                      </svg>
                    </span>
                    <span class="db-meta-name">{{ currentTab.database }}</span>
                    <span class="db-meta-count">{{ (getConnState(currentTab.connId).tablesMap[currentTab.database] || []).length }} 个表/视图</span>
                  </div>
                  <button class="tb-btn" title="刷新表列表" @click="loadTables(currentTab.connId, currentTab.database)">
                    🔄 刷新
                  </button>
                  <button class="tb-btn primary" title="在此库新建查询" @click="openSqlConsoleTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)">
                    ⚡ 新建查询
                  </button>
                </div>

                <div class="tool-group ml-auto">
                  <div class="filter-box">
                    <span class="filter-label">🔍</span>
                    <input
                      v-model="currentTab.filter"
                      type="text"
                      placeholder="快速过滤表名 / 注释..."
                      class="filter-input"
                      style="width: 200px;"
                    />
                  </div>
                </div>
              </div>

              <!-- 表对象清单数据表格 -->
              <div class="data-grid-wrap">
                <table class="db-data-table">
                  <thead>
                    <tr>
                      <th style="min-width: 140px;">表名</th>
                      <th style="min-width: 130px;">注释</th>
                      <th style="width: 80px;">引擎</th>
                      <th style="width: 80px; text-align: right;">估计行数</th>
                      <th style="width: 90px; text-align: right;">自动递增值</th>
                      <th style="width: 90px; text-align: right;">数据长度</th>
                      <th style="width: 90px; text-align: right;">索引长度</th>
                      <th style="width: 135px;">修改日期</th>
                      <th style="width: 135px;">创建日期</th>
                      <th style="width: 110px;">字符集排序</th>
                      <th style="width: 110px; text-align: center;">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="tbl in filteredOverviewTables(currentTab)"
                      :key="tbl.name"
                      class="overview-row"
                      @contextmenu.stop.prevent="openTableContextMenu($event, { id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                    >
                      <td
                        class="tbl-overview-name"
                        title="双击或点击查看数据"
                        @click="openTableDataTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                      >
                        <span class="tbl-icon" :class="{ 'is-view': tbl.type === 'view' }">
                          <svg v-if="tbl.type === 'view'" class="view-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                            <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8z"></path>
                            <circle cx="12" cy="12" r="3"></circle>
                          </svg>
                          <svg v-else class="table-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                            <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                            <line x1="3" y1="9" x2="21" y2="9"></line>
                            <line x1="9" y1="9" x2="9" y2="20"></line>
                          </svg>
                        </span>
                        <span class="tbl-link-name">{{ tbl.name }}</span>
                      </td>
                      <td class="tbl-comment-cell" :title="tbl.comment || '-'">{{ tbl.comment || '-' }}</td>
                      <td><code>{{ tbl.engine || '-' }}</code></td>
                      <td style="text-align: right;"><b>{{ tbl.rows?.toLocaleString() ?? 0 }}</b></td>
                      <td style="text-align: right;">{{ tbl.autoIncrement > 0 ? tbl.autoIncrement.toLocaleString() : '-' }}</td>
                      <td style="text-align: right;">{{ formatBytes(tbl.dataLength) }}</td>
                      <td style="text-align: right;">{{ formatBytes(tbl.indexLength) }}</td>
                      <td>{{ tbl.updateTime || '-' }}</td>
                      <td>{{ tbl.createTime || '-' }}</td>
                      <td><span class="collation-tag">{{ tbl.collation || '-' }}</span></td>
                      <td class="overview-actions-cell" style="text-align: center;">
                        <button
                          class="tiny-btn"
                          title="浏览数据"
                          @click="openTableDataTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          数据
                        </button>
                        <button
                          class="tiny-btn"
                          title="查看表结构"
                          @click="openTableSchemaTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          结构
                        </button>
                        <button
                          class="tiny-btn"
                          title="管理表: 重命名 / 复制 / 清空 / 删除 (也可直接鼠标右键)"
                          @click.stop="openTableContextMenu($event, { id: currentTab.connId, name: currentTab.connName }, currentTab.database, tbl.name)"
                        >
                          ⚙️
                        </button>
                      </td>
                    </tr>
                    <tr v-if="!filteredOverviewTables(currentTab).length">
                      <td colspan="11" class="empty-td">
                        当前数据库下暂无数据表，或无符合过滤条件的表
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- 概览底栏汇总统计 -->
              <div class="pane-pagination">
                <div class="page-stats">
                  共 <b>{{ filteredOverviewTables(currentTab).length }}</b> 张表 / 视图 | 
                  总容量: <b>{{ formatBytes(getDatabaseTotalSize(currentTab.connId, currentTab.database)) }}</b> |
                  总估算记录数: <b>{{ getDatabaseTotalRows(currentTab.connId, currentTab.database).toLocaleString() }}</b>
                </div>
              </div>
            </div>

            <!-- 场景 1：数据浏览与操作 Tab (type: 'table-data') -->
            <div
              v-else-if="currentTab.type === 'table-data'"
              class="tab-pane table-data-pane"
            >
              <!-- 顶部工具栏 -->
              <div class="pane-toolbar">
                <div class="tool-group">
                  <button class="tb-btn" title="刷新数据" @click="fetchTableData(currentTab)">
                    🔄 刷新
                  </button>
                  <button class="tb-btn primary" title="在列表底部插入新行" @click="addNewDraftRow(currentTab)">
                    ➕ 新增行
                  </button>
                  <button
                    v-if="getPendingChangeCount(currentTab) > 0"
                    class="tb-btn success commit-btn"
                    :title="`提交 ${getPendingChangeCount(currentTab)} 处未保存的变更到数据库`"
                    :disabled="currentTab.loading"
                    @click="submitAllChanges(currentTab)"
                  >
                    💾 提交变更 ({{ getPendingChangeCount(currentTab) }})
                  </button>
                  <button
                    v-if="getPendingChangeCount(currentTab) > 0"
                    class="tb-btn rollback-btn"
                    title="放弃所有未保存修改与草稿行"
                    :disabled="currentTab.loading"
                    @click="discardAllChanges(currentTab)"
                  >
                    ↩ 放弃更改
                  </button>
                  <button
                    class="tb-btn"
                    :disabled="!currentTab.selectedRows.length"
                    title="复制选中的多行数据 (支持 Shift 连续多选，或直接使用快捷键 Ctrl+C)"
                    @click="copySelectedRowsData(currentTab)"
                  >
                    📋 复制行 ({{ currentTab.selectedRows.length }})
                  </button>
                  <button
                    class="tb-btn danger"
                    :disabled="!currentTab.selectedRows.length"
                    title="删除选中行"
                    @click="openDeleteRowsModal(currentTab)"
                  >
                    🗑️ 删除 ({{ currentTab.selectedRows.length }})
                  </button>
                </div>

                <div class="tool-group">
                  <!-- 现代化可视化 WHERE 筛选器触发框 -->
                  <div class="filter-popover-anchor">
                    <button
                      class="where-filter-trigger"
                      :class="{
                        'is-filtered': !!currentTab.filter,
                        'is-active': currentTab.showFilterPopover,
                      }"
                      title="打开数据筛选器"
                      @click.stop="toggleFilterPopover(currentTab)"
                    >
                      <svg class="funnel-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"></polygon>
                      </svg>
                      <span class="where-text">WHERE</span>
                      <span v-if="getActiveFilterCount(currentTab) > 0" class="filter-count-badge">
                        {{ getActiveFilterCount(currentTab) }}
                      </span>
                    </button>

                    <!-- 筛选条件生效时的快速指示标签 -->
                    <div v-if="currentTab.filter" class="active-filter-summary" :title="`生效条件: ${currentTab.filter}`">
                      <span class="summary-text">{{ currentTab.filter }}</span>
                      <button class="summary-clear-btn" title="清除筛选" @click.stop="clearFilter(currentTab)">✕</button>
                    </div>

                    <!-- 展开的筛选浮动面板 (与用户截图 1:1 完美契合) -->
                    <div
                      v-if="currentTab.showFilterPopover"
                      class="filter-popover-card"
                      @click.stop
                    >
                      <!-- 面板顶部 -->
                      <div class="filter-popover-header">
                        <span class="popover-title">筛选</span>
                        <button class="popover-clear-btn" @click="clearFilter(currentTab)">
                          <svg class="trash-svg" viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <polyline points="3 6 5 6 21 6"></polyline>
                            <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                          </svg>
                          <span>清除筛选</span>
                        </button>
                      </div>

                      <!-- 筛选规则行列表 -->
                      <div class="filter-rules-body">
                        <div
                          v-for="(rule, rIdx) in currentTab.filterRules"
                          :key="rule.id"
                          class="filter-rule-row"
                          :class="{ 'is-disabled': !rule.enabled }"
                        >
                          <!-- 1. 字段选择下拉框 -->
                          <div class="select-field-wrap">
                            <select
                              v-model="rule.column"
                              class="popover-select field-select"
                              @change="onRuleColumnChange(rule, currentTab)"
                            >
                              <option v-for="col in currentTab.columns" :key="col" :value="col">
                                {{ col }}
                              </option>
                            </select>
                          </div>

                          <!-- 2. 操作符下拉框 -->
                          <div class="select-op-wrap">
                            <select v-model="rule.operator" class="popover-select op-select">
                              <option v-for="op in FILTER_OPERATORS" :key="op.value" :value="op.value">
                                {{ op.label }}
                              </option>
                            </select>
                          </div>

                          <!-- 3. 值输入框 / 日期选择器 -->
                          <div class="input-val-wrap" :class="{ 'has-between': rule.operator === 'BETWEEN' }">
                            <!-- 空值判断操作符 -->
                            <input
                              v-if="['IS NULL', 'IS NOT NULL'].includes(rule.operator)"
                              type="text"
                              class="popover-input val-input"
                              placeholder="无需值"
                              disabled
                            />

                            <!-- 日期组件模式 -->
                            <template v-else-if="rule.useDateComponent">
                              <div v-if="rule.operator === 'BETWEEN'" class="date-range-wrap">
                                <input
                                  :type="rule.dateMode === 'date' ? 'date' : 'datetime-local'"
                                  step="1"
                                  v-model="rule.value"
                                  class="popover-input val-input date-input"
                                  title="起始时间"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                                <span class="range-sep">至</span>
                                <input
                                  :type="rule.dateMode === 'date' ? 'date' : 'datetime-local'"
                                  step="1"
                                  v-model="rule.valueTo"
                                  class="popover-input val-input date-input"
                                  title="结束时间"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                              </div>
                              <input
                                v-else
                                :type="rule.dateMode === 'date' ? 'date' : 'datetime-local'"
                                step="1"
                                v-model="rule.value"
                                class="popover-input val-input date-input"
                                title="选择日期时间"
                                @keydown.enter="applyFilterRules(currentTab)"
                              />
                            </template>

                            <!-- 普通文本输入模式 -->
                            <template v-else>
                              <div v-if="rule.operator === 'BETWEEN'" class="text-range-wrap">
                                <input
                                  v-model="rule.value"
                                  type="text"
                                  class="popover-input val-input text-range-input"
                                  placeholder="起始值"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                                <span class="range-sep">至</span>
                                <input
                                  v-model="rule.valueTo"
                                  type="text"
                                  class="popover-input val-input text-range-input"
                                  placeholder="结束值"
                                  @keydown.enter="applyFilterRules(currentTab)"
                                />
                              </div>
                              <input
                                v-else
                                v-model="rule.value"
                                type="text"
                                class="popover-input val-input"
                                placeholder="值"
                                @keydown.enter="applyFilterRules(currentTab)"
                              />
                            </template>
                          </div>

                          <!-- 3.1 是否使用日期组件切换胶囊 -->
                          <div
                            v-if="!['IS NULL', 'IS NOT NULL'].includes(rule.operator)"
                            class="rule-type-toggle-group"
                          >
                            <button
                              type="button"
                              class="rule-capsule-btn"
                              :class="{
                                'is-active': rule.useDateComponent,
                                'is-time-col': isTimeField(rule.column, currentTab),
                              }"
                              :title="rule.useDateComponent ? '当前为日期选择组件，点击切换为普通文本输入' : '点击切换为日期选择组件'"
                              @click="toggleRuleDateComponent(rule)"
                            >
                              <span class="capsule-icon">{{ rule.useDateComponent ? '📅' : '🔤' }}</span>
                              <span class="capsule-label">{{ rule.useDateComponent ? '日期' : '文本' }}</span>
                            </button>

                            <button
                              v-if="rule.useDateComponent"
                              type="button"
                              class="rule-capsule-btn precision-btn"
                              :title="rule.dateMode === 'date' ? '当前模式: 仅日期，点击切换为含时分秒' : '当前模式: 含时分秒，点击切换为仅日期'"
                              @click="toggleRuleDatePrecision(rule)"
                            >
                              {{ rule.dateMode === 'date' ? '仅日' : '分秒' }}
                            </button>
                          </div>

                          <!-- 4. 启用/禁用眼睛图标 -->
                          <button
                            class="row-action-icon-btn"
                            :class="{ 'is-off': !rule.enabled }"
                            :title="rule.enabled ? '停用此条件' : '启用此条件'"
                            @click="toggleRuleEnabled(rule)"
                          >
                            <svg
                              v-if="rule.enabled"
                              class="eye-svg"
                              viewBox="0 0 24 24"
                              fill="none"
                              stroke="currentColor"
                              stroke-width="2"
                              stroke-linecap="round"
                              stroke-linejoin="round"
                            >
                              <path d="M1 12C1 12 5 4 12 4C19 4 23 12 23 12C23 12 19 20 12 20C5 20 1 12 1 12Z"></path>
                              <circle cx="12" cy="12" r="3" fill="currentColor"></circle>
                            </svg>
                            <svg
                              v-else
                              class="eye-off-svg"
                              viewBox="0 0 24 24"
                              fill="none"
                              stroke="currentColor"
                              stroke-width="2"
                              stroke-linecap="round"
                              stroke-linejoin="round"
                            >
                              <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20C5 20 1 12 1 12A18.45 18.45 0 0 1 6.06 6.06"></path>
                              <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4C19 4 23 12 23 12A18.5 18.5 0 0 1 20.84 15.19"></path>
                              <circle cx="12" cy="12" r="3"></circle>
                              <line x1="2" y1="2" x2="22" y2="22"></line>
                            </svg>
                          </button>

                          <!-- 5. 删除此行叉号图标 -->
                          <button
                            class="row-action-icon-btn del-btn"
                            title="删除条件"
                            @click="removeFilterRule(currentTab, rIdx)"
                          >
                            ✕
                          </button>
                        </div>
                      </div>

                      <!-- 底部操作栏 -->
                      <div class="filter-popover-footer">
                        <button class="footer-btn add-btn" @click="addFilterRule(currentTab)">
                          <span>➕</span>
                          <span>新增条件</span>
                        </button>

                        <div class="footer-right-actions">
                          <button class="footer-btn reset-btn" @click="resetFilterRules(currentTab)">
                            重置条件
                          </button>
                          <button class="footer-btn apply-btn" @click="applyFilterRules(currentTab)">
                            应用筛选
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <div class="tool-group ml-auto">
                  <!-- 👁️ 列显示/隐藏筛选下拉卡片 -->
                  <div class="col-visibility-wrap">
                    <button
                      class="tb-btn"
                      :title="`设置列显示状态 (当前显示 ${getDisplayedColumns(currentTab).length}/${currentTab.columns.length} 列)`"
                      @click.stop="toggleColVisibilityDropdown(currentTab)"
                    >
                      <span>👁️ 显示列 ({{ getDisplayedColumns(currentTab).length }}/{{ currentTab.columns.length }})</span>
                      <span class="dropdown-caret">▾</span>
                    </button>
                    <div
                      v-if="activeColVisibilityTabId === currentTab.id"
                      class="col-visibility-popover"
                      @click.stop
                    >
                      <div class="col-vis-header">
                        <span class="col-vis-title">自定义显示列</span>
                        <div class="col-vis-quick-actions">
                          <button class="col-vis-text-btn" @click="showAllColumns(currentTab)">全选</button>
                          <span class="sep">|</span>
                          <button class="col-vis-text-btn" @click="hideAllOptionalColumns(currentTab)">仅主键/核心</button>
                        </div>
                      </div>
                      <div class="col-vis-search">
                        <input
                          v-model="colVisibilityFilterText"
                          type="text"
                          class="col-vis-search-input"
                          placeholder="搜索字段名..."
                        />
                      </div>
                      <div class="col-vis-list">
                        <label
                          v-for="col in currentTab.columns.filter(c => !colVisibilityFilterText || c.toLowerCase().includes(colVisibilityFilterText.toLowerCase()))"
                          :key="col"
                          class="col-vis-item"
                          :class="{ 'is-pk': currentTab.primaryKeys.includes(col) }"
                        >
                          <input
                            type="checkbox"
                            :checked="!currentTab.hiddenColumns?.includes(col)"
                            :disabled="currentTab.primaryKeys.includes(col)"
                            @change="toggleColumnVisible(currentTab, col)"
                          />
                          <span v-if="currentTab.primaryKeys.includes(col)" class="pk-icon" title="主键列默认常显">🔑</span>
                          <span class="col-name" :title="col">{{ col }}</span>
                        </label>
                      </div>
                    </div>
                  </div>

                  <!-- 新建查询 (带筛选条件) -->
                  <button
                    class="tb-btn primary"
                    :title="currentTab.filter ? `基于当前表与筛选条件 (${currentTab.filter}) 打开新建查询` : '基于当前表打开新建 SQL 查询'"
                    @click="openQueryForTable(currentTab)"
                  >
                    ⚡ 新建查询
                  </button>

                  <!-- 导出与复制 -->
                  <button
                    class="tb-btn"
                    :title="currentTab.selectedRows?.length ? `导出选中的 ${currentTab.selectedRows.length} 条数据为 CSV` : '导出当前页全部数据为 CSV'"
                    @click="exportDataAs(currentTab, 'csv')"
                  >
                    📥 导出 CSV{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}
                  </button>
                  <!-- 复制 INSERT 下拉菜单 (含主键 / 不含主键) -->
                  <div class="insert-dropdown-wrap">
                    <button
                      class="tb-btn insert-dropdown-trigger"
                      :title="currentTab.selectedRows?.length ? `复制选中的 ${currentTab.selectedRows.length} 条记录 INSERT 语句` : '复制当前页全部数据 INSERT 语句'"
                      @click.stop="toggleInsertDropdown(currentTab)"
                    >
                      <span>📋 复制 INSERT{{ currentTab.selectedRows?.length ? ` (${currentTab.selectedRows.length})` : '' }}</span>
                      <span class="dropdown-caret">▾</span>
                    </button>
                    <div
                      v-if="activeInsertDropdownTabId === currentTab.id"
                      class="insert-dropdown-menu"
                      @click.stop
                    >
                      <button class="dropdown-item" @click="handleCopyInsert(currentTab, true)">
                        <span class="item-icon">🔑</span>
                        <div class="item-text">
                          <span class="item-title">含主键 (完整备份)</span>
                          <span class="item-desc">包含所有字段与主键值，适用于备份或克隆</span>
                        </div>
                      </button>
                      <button class="dropdown-item" @click="handleCopyInsert(currentTab, false)">
                        <span class="item-icon">⚡</span>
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
                    @click="openTableSchemaTab({ id: currentTab.connId, name: currentTab.connName }, currentTab.database, currentTab.table)"
                  >
                    📐 表结构
                  </button>
                </div>
              </div>

              <!-- 数据表格容器 -->
              <div class="data-grid-wrap">
                <table class="db-data-table">
                  <thead>
                    <tr>
                      <th class="col-checkbox">
                        <input
                          type="checkbox"
                          :checked="currentTab.selectedRows.length === currentTab.rows.length && currentTab.rows.length > 0"
                          @change="e => {
                            if (e.target.checked) {
                              currentTab.selectedRows = currentTab.rows.map((_, i) => i)
                            } else {
                              currentTab.selectedRows = []
                            }
                          }"
                        />
                      </th>
                      <th
                        v-for="col in getDisplayedColumns(currentTab)"
                        :key="col"
                        class="col-header resizable-th"
                        :class="{ sorted: currentTab.sortCol === col }"
                        :style="tableColWidths[`${currentTab.id}_${col}`] ? { width: tableColWidths[`${currentTab.id}_${col}`] + 'px', minWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px' } : {}"
                        @click="handleSort(currentTab, col)"
                      >
                        <span class="col-title">
                          <span v-if="currentTab.primaryKeys.includes(col)" class="pk-badge" title="主键">🔑</span>
                          {{ col }}
                        </span>
                        <span v-if="currentTab.sortCol === col" class="sort-icon">
                          {{ currentTab.sortDir === 'ASC' ? '▲' : '▼' }}
                        </span>
                        <span
                          class="col-resizer"
                          title="拖拽调节列宽，双击恢复默认"
                          @click.stop
                          @mousedown.stop.prevent="startColResize($event, currentTab, col)"
                          @dblclick.stop="resetColWidth(currentTab, col)"
                        ></span>
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    <!-- 现有数据行 -->
                    <tr
                      v-for="(row, rowIdx) in currentTab.rows"
                      :key="rowIdx"
                      :class="{
                        selected: currentTab.selectedRows.includes(rowIdx),
                        'has-dirty-cells': currentTab.dirtyCells && currentTab.dirtyCells[rowIdx],
                      }"
                      @click="handleRowClick($event, currentTab, rowIdx)"
                      @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')"
                    >
                      <td class="col-checkbox" @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, '')">
                        <input
                          type="checkbox"
                          :checked="currentTab.selectedRows.includes(rowIdx)"
                          @click.stop="handleRowCheckboxClick($event, currentTab, rowIdx)"
                        />
                      </td>
                      <td
                        v-for="col in getDisplayedColumns(currentTab)"
                        :key="col"
                        class="cell-val"
                        :class="{ 'is-dirty': isCellDirty(currentTab, rowIdx, col) }"
                        :style="tableColWidths[`${currentTab.id}_${col}`] ? { width: tableColWidths[`${currentTab.id}_${col}`] + 'px', minWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px', maxWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px' } : {}"
                        @dblclick.stop="startCellEdit(currentTab, rowIdx, col)"
                        @contextmenu.prevent.stop="openRowContextMenu($event, currentTab, rowIdx, col)"
                      >
                        <!-- 行内编辑输入状态 -->
                        <input
                          v-if="inlineEditing.tabId === currentTab.id && inlineEditing.rowIdx === rowIdx && inlineEditing.col === col"
                          :id="'inline-input-' + rowIdx + '-' + col"
                          v-model="inlineEditing.val"
                          class="inline-cell-input"
                          @click.stop
                          @blur="finishCellEdit(currentTab, true)"
                          @keydown.enter.prevent="finishCellEdit(currentTab, true)"
                          @keydown.esc.prevent="finishCellEdit(currentTab, false)"
                        />
                        <!-- 正常或已修改展示状态 -->
                        <template v-else>
                          <span v-if="getCellDisplayVal(currentTab, rowIdx, col) === null || getCellDisplayVal(currentTab, rowIdx, col) === undefined" class="null-tag">NULL</span>
                          <span v-else-if="getCellDisplayVal(currentTab, rowIdx, col) === ''" class="empty-str-tag">(空文本)</span>
                          <span
                            v-else
                            class="cell-text"
                            :title="isCellDirty(currentTab, rowIdx, col) ? `[未提交修改] 原值: ${row[col] ?? 'NULL'}` : String(row[col])"
                          >
                            {{ getCellDisplayVal(currentTab, rowIdx, col) }}
                          </span>
                          <span v-if="isCellDirty(currentTab, rowIdx, col)" class="dirty-marker" title="该单元格已修改，待提交"></span>
                          <button
                            class="cell-detail-hover-btn"
                            title="查看/编辑大文本或格式化 JSON (也可双击单元格)"
                            @click.stop="openCellDetailModal(currentTab, rowIdx, col)"
                          >
                            🔍
                          </button>
                        </template>
                      </td>
                    </tr>

                    <!-- 列表下方的新增草稿行 (Draft Rows) -->
                    <tr
                      v-for="(draftRow, dIdx) in currentTab.newDraftRows"
                      :key="draftRow._draftId"
                      class="draft-new-row"
                    >
                      <td class="col-checkbox draft-lead-col">
                        <button
                          class="del-draft-btn"
                          title="移除此未提交的新增行"
                          @click.stop="removeDraftRow(currentTab, dIdx)"
                        >
                          ✕
                        </button>
                      </td>
                      <td
                        v-for="col in getDisplayedColumns(currentTab)"
                        :key="col"
                        class="cell-val draft-cell"
                        :style="tableColWidths[`${currentTab.id}_${col}`] ? { width: tableColWidths[`${currentTab.id}_${col}`] + 'px', minWidth: tableColWidths[`${currentTab.id}_${col}`] + 'px' } : {}"
                      >
                        <input
                          :id="'draft-input-' + dIdx + '-' + col"
                          v-model="draftRow[col]"
                          class="draft-cell-input"
                          :placeholder="currentTab.primaryKeys.includes(col) ? '(自增/主键)' : '输入值...'"
                          @keydown.enter="addNewDraftRow(currentTab)"
                        />
                      </td>
                    </tr>

                    <tr v-if="currentTab.loading">
                      <td :colspan="(getDisplayedColumns(currentTab).length || 4) + 1" class="loading-td">
                        ⏳ 正在查询数据库并加载行数据...
                      </td>
                    </tr>
                    <tr v-else-if="!currentTab.rows.length && (!currentTab.newDraftRows || !currentTab.newDraftRows.length)">
                      <td :colspan="(getDisplayedColumns(currentTab).length || 4) + 1" class="empty-td">
                        暂无符合条件的数据行 (可点击上方“➕ 新增行”添加)
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- 分页与统计底栏 -->
              <div class="pane-pagination">
                <div class="page-stats">
                  总记录数: <b>{{ currentTab.totalRows }}</b> | 耗时: <b>{{ currentTab.executionMs }} ms</b>
                </div>

                <div class="page-controls">
                  <span class="page-label">每页:</span>
                  <select
                    :value="currentTab.pageSize"
                    class="page-select"
                    @change="handlePageSizeChange(currentTab, $event.target.value)"
                  >
                    <option :value="20">20 条</option>
                    <option :value="50">50 条</option>
                    <option :value="100">100 条</option>
                    <option :value="200">200 条</option>
                  </select>

                  <button
                    class="page-nav-btn"
                    :disabled="currentTab.page <= 1"
                    @click="handlePageChange(currentTab, currentTab.page - 1)"
                  >
                    ‹ 上一页
                  </button>
                  <span class="page-indicator">第 {{ currentTab.page }} 页</span>
                  <button
                    class="page-nav-btn"
                    :disabled="currentTab.page * currentTab.pageSize >= currentTab.totalRows"
                    @click="handlePageChange(currentTab, currentTab.page + 1)"
                  >
                    下一页 ›
                  </button>
                </div>
              </div>
            </div>

            <!-- 场景 2：表结构与 DDL Tab (type: 'table-schema') -->
            <div
              v-else-if="currentTab.type === 'table-schema'"
              class="tab-pane table-schema-pane"
            >
              <div class="schema-container">
                <div class="schema-section">
                  <h4 class="section-title">字段定义 (Columns)</h4>
                  <table class="schema-table">
                    <thead>
                      <tr>
                        <th>字段名</th>
                        <th>数据类型</th>
                        <th>主键</th>
                        <th>允许 NULL</th>
                        <th>自增</th>
                        <th>默认值</th>
                        <th>注释</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="col in currentTab.schema?.columns || []" :key="col.name">
                        <td><b>{{ col.name }}</b></td>
                        <td><code>{{ col.type }}</code></td>
                        <td><span v-if="col.isPrimaryKey" class="badge-pk">PRIMARY</span></td>
                        <td>{{ col.isNullable ? 'YES' : 'NO' }}</td>
                        <td>{{ col.isAutoInc ? 'YES' : '' }}</td>
                        <td>{{ col.defaultVal || '-' }}</td>
                        <td>{{ col.comment || '-' }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <div v-if="currentTab.schema?.indexes?.length" class="schema-section">
                  <h4 class="section-title">索引定义 (Indexes)</h4>
                  <table class="schema-table">
                    <thead>
                      <tr>
                        <th>索引名</th>
                        <th>包含字段</th>
                        <th>唯一索引</th>
                        <th>主键索引</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="idx in currentTab.schema.indexes" :key="idx.name">
                        <td>{{ idx.name }}</td>
                        <td><code>{{ idx.columns.join(', ') }}</code></td>
                        <td>{{ idx.isUnique ? 'YES' : 'NO' }}</td>
                        <td>{{ idx.isPrimary ? 'YES' : 'NO' }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <div v-if="currentTab.schema?.ddl" class="schema-section">
                  <div class="ddl-header">
                    <h4 class="section-title">建表语句 (DDL)</h4>
                    <button class="tb-btn small" @click="copy(currentTab.schema.ddl); showToast('已复制建表 DDL', 'success')">
                      📋 复制 DDL
                    </button>
                  </div>
                  <pre class="ddl-block"><code>{{ currentTab.schema.ddl }}</code></pre>
                </div>
              </div>
            </div>

            <!-- 场景 2.5：表结构与索引设计器 Tab (type: 'table-design') -->
            <div
              v-else-if="currentTab.type === 'table-design'"
              class="tab-pane table-design-pane"
            >
              <!-- 顶部设计操作栏 -->
              <div class="design-toolbar">
                <div class="design-tabs-capsule">
                  <button
                    class="capsule-btn"
                    :class="{ active: currentTab.activeSubTab === 'columns' }"
                    @click="currentTab.activeSubTab = 'columns'"
                  >
                    <span>📋 字段定义 ({{ currentTab.columns.length }})</span>
                  </button>
                  <button
                    class="capsule-btn"
                    :class="{ active: currentTab.activeSubTab === 'indexes' }"
                    @click="currentTab.activeSubTab = 'indexes'"
                  >
                    <span>⚡ 索引管理 ({{ currentTab.indexes.length }})</span>
                  </button>
                  <button
                    class="capsule-btn"
                    :class="{ active: currentTab.activeSubTab === 'options' }"
                    @click="currentTab.activeSubTab = 'options'"
                  >
                    <span>⚙️ 表属性</span>
                  </button>
                </div>

                <div class="design-actions ml-auto">
                  <button
                    v-if="currentTab.activeSubTab === 'columns'"
                    class="tb-btn"
                    title="在末尾追加新字段"
                    @click="addDesignColumn(currentTab)"
                  >
                    ➕ 添加字段
                  </button>
                  <button
                    v-if="currentTab.activeSubTab === 'indexes'"
                    class="tb-btn"
                    title="创建新索引"
                    @click="addDesignIndex(currentTab)"
                  >
                    ➕ 添加索引
                  </button>
                  <button
                    class="tb-btn primary"
                    title="保存表结构与属性 (Ctrl + S)"
                    :disabled="currentTab.saving"
                    @click="handleSaveDesignTab(currentTab)"
                  >
                    💾 保存结构 (Ctrl+S)
                  </button>
                </div>
              </div>

              <!-- 主体区域 -->
              <div class="design-body scrollable">
                <!-- 1. 字段定义列表 -->
                <div v-if="currentTab.activeSubTab === 'columns'" class="design-grid-wrap">
                  <table class="design-table">
                    <thead>
                      <tr>
                        <th style="width: 44px; text-align: center;">#</th>
                        <th style="width: 100px; text-align: center;">操作</th>
                        <th style="width: 180px;">字段名 *</th>
                        <th style="width: 180px;">数据类型 *</th>
                        <th style="width: 100px;">长度/精度</th>
                        <th style="width: 65px; text-align: center;" title="主键 (PRIMARY KEY)">主键</th>
                        <th style="width: 75px; text-align: center;" title="允许存储 NULL 值">允许 NULL</th>
                        <th style="width: 65px; text-align: center;" title="自增序列 (AUTO_INCREMENT)">自增</th>
                        <th style="width: 160px;">默认值</th>
                        <th>字段注释</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(col, idx) in currentTab.columns" :key="col._id">
                        <td class="col-seq">{{ idx + 1 }}</td>
                        <td class="col-actions">
                          <button class="mini-tool-btn" title="在此行后插入" @click="addDesignColumn(currentTab, idx)">➕</button>
                          <button class="mini-tool-btn danger" title="删除该字段" @click="removeDesignColumn(currentTab, idx)">🗑️</button>
                          <button class="mini-tool-btn" :disabled="idx === 0" title="上移" @click="moveDesignColumnUp(currentTab, idx)">▲</button>
                          <button class="mini-tool-btn" :disabled="idx === currentTab.columns.length - 1" title="下移" @click="moveDesignColumnDown(currentTab, idx)">▼</button>
                        </td>
                        <td>
                          <input
                            v-model="col.name"
                            type="text"
                            class="cell-input"
                            placeholder="字段名称 (支持智能联动)"
                            @input="onDesignColumnNameChange(currentTab, col)"
                          />
                        </td>
                        <td>
                          <select
                            v-model="col.type"
                            class="cell-select"
                            @change="onDesignColTypeChange(col)"
                          >
                            <optgroup
                              v-for="group in MYSQL_TYPE_GROUPS"
                              :key="group.group"
                              :label="group.group"
                            >
                              <option
                                v-for="t in group.types"
                                :key="group.group + '_' + t.value"
                                :value="t.value"
                              >
                                {{ t.label }}
                              </option>
                            </optgroup>
                            <option
                              v-if="col.type && !ALL_KNOWN_MYSQL_TYPES.has(col.type.toUpperCase())"
                              :value="col.type"
                            >
                              {{ col.type }} (自定义类型)
                            </option>
                          </select>
                        </td>
                        <td>
                          <input v-model="col.length" type="text" class="cell-input" placeholder="如 255" />
                        </td>
                        <td style="text-align: center;">
                          <input
                            v-model="col.isPrimaryKey"
                            type="checkbox"
                            class="cell-check"
                            @change="handleDesignColPkChange(currentTab, col)"
                          />
                        </td>
                        <td style="text-align: center;">
                          <input
                            v-model="col.isNullable"
                            type="checkbox"
                            class="cell-check"
                            :disabled="col.isPrimaryKey"
                          />
                        </td>
                        <td style="text-align: center;">
                          <input
                            v-model="col.isAutoInc"
                            type="checkbox"
                            class="cell-check"
                            @change="onDesignAutoIncChange(col)"
                          />
                        </td>
                        <td>
                          <input v-model="col.defaultVal" type="text" class="cell-input" placeholder="如 NULL 或 0" />
                        </td>
                        <td>
                          <input v-model="col.comment" type="text" class="cell-input" placeholder="说明注释" />
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 2. 索引管理 -->
                <div v-if="currentTab.activeSubTab === 'indexes'" class="design-grid-wrap">
                  <div v-if="!currentTab.indexes.length" class="design-empty-hint">
                    暂无索引，请点击上方「➕ 添加索引」建立单列或多列联合索引。
                  </div>
                  <table v-else class="design-table">
                    <thead>
                      <tr>
                        <th style="width: 44px; text-align: center;">#</th>
                        <th style="width: 60px; text-align: center;">操作</th>
                        <th style="width: 200px;">索引名称 *</th>
                        <th style="width: 140px;">索引类型 *</th>
                        <th>包含字段 (点击勾选组合) *</th>
                        <th style="width: 120px;">方法</th>
                        <th style="width: 220px;">说明注释</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(idxItem, idxIndex) in currentTab.indexes" :key="idxItem._id">
                        <td class="col-seq">{{ idxIndex + 1 }}</td>
                        <td class="col-actions">
                          <button
                            class="mini-tool-btn danger"
                            :disabled="idxItem.type === 'PRIMARY' || idxItem.name === 'PRIMARY'"
                            title="删除该索引"
                            @click="removeDesignIndex(currentTab, idxIndex)"
                          >
                            🗑️
                          </button>
                        </td>
                        <td>
                          <input
                            v-model="idxItem.name"
                            type="text"
                            class="cell-input"
                            :disabled="idxItem.type === 'PRIMARY' || idxItem.name === 'PRIMARY'"
                            placeholder="如 idx_user_id"
                          />
                        </td>
                        <td>
                          <select
                            v-model="idxItem.type"
                            class="cell-select"
                            :disabled="idxItem.type === 'PRIMARY' || idxItem.name === 'PRIMARY'"
                          >
                            <option value="INDEX">NORMAL (普通)</option>
                            <option value="UNIQUE">UNIQUE (唯一)</option>
                            <option value="FULLTEXT">FULLTEXT (全文)</option>
                            <option v-if="idxItem.type === 'PRIMARY'" value="PRIMARY">PRIMARY (主键)</option>
                          </select>
                        </td>
                        <td>
                          <div class="idx-cols-picker">
                            <span
                              v-for="c in currentTab.columns"
                              :key="c.name"
                              class="idx-col-tag"
                              :class="{ selected: (idxItem.columns || []).includes(c.name) }"
                              @click="toggleIndexColumnSelection(idxItem, c.name)"
                            >
                              {{ (idxItem.columns || []).includes(c.name) ? '☑ ' : '☐ ' }}{{ c.name }}
                            </span>
                          </div>
                        </td>
                        <td>
                          <select v-model="idxItem.method" class="cell-select">
                            <option value="BTREE">BTREE</option>
                            <option value="HASH">HASH</option>
                          </select>
                        </td>
                        <td>
                          <input v-model="idxItem.comment" type="text" class="cell-input" placeholder="索引说明注释" />
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- 3. 表属性面板 (与保存弹窗保持一致) -->
                <div v-if="currentTab.activeSubTab === 'options'" class="design-options-form">
                  <div class="design-modal-options-section design-options-pane-card">
                    <div class="section-badge-title">📦 表基本信息与属性设置</div>
                    <div class="save-options-grid">
                      <div class="modal-form-item col-span-2">
                        <label class="modal-form-lbl">
                          数据表名 (Table Name) <span class="required-star">*</span>
                        </label>
                        <input
                          v-model="currentTab.table"
                          type="text"
                          class="db-input"
                          :placeholder="currentTab.isNew ? '请输入表名，如 sys_user (建议英文或下划线)' : '数据表名称'"
                        />
                      </div>

                      <div class="modal-form-item">
                        <label class="modal-form-lbl">存储引擎 (Engine)</label>
                        <select
                          v-model="currentTab.options.engine"
                          class="db-input"
                        >
                          <option v-for="eng in MYSQL_ENGINES" :key="eng" :value="eng">{{ eng }}</option>
                        </select>
                      </div>

                      <div class="modal-form-item">
                        <label class="modal-form-lbl">字符集 (Charset)</label>
                        <select
                          v-model="currentTab.options.charset"
                          class="db-input"
                          @change="onDesignCharsetChange(currentTab)"
                        >
                          <option value="utf8mb4">utf8mb4 (推荐，支持完整 Emoji 与所有 Unicode)</option>
                          <option value="utf8">utf8 (标准 UTF-8)</option>
                          <option value="latin1">latin1</option>
                          <option value="gbk">gbk (中文 GBK)</option>
                        </select>
                      </div>

                      <div class="modal-form-item">
                        <label class="modal-form-lbl">排序规则 (Collation)</label>
                        <select
                          v-model="currentTab.options.collation"
                          class="db-input"
                        >
                          <option value="utf8mb4_general_ci">utf8mb4_general_ci (通用大小写不敏感)</option>
                          <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci (国际化标准排序)</option>
                          <option value="utf8mb4_bin">utf8mb4_bin (二进制大小写敏感)</option>
                          <option value="utf8mb4_0900_ai_ci">utf8mb4_0900_ai_ci (MySQL 8.0 默认推荐)</option>
                          <option value="utf8_general_ci">utf8_general_ci</option>
                          <option value="latin1_swedish_ci">latin1_swedish_ci</option>
                          <option value="gbk_chinese_ci">gbk_chinese_ci</option>
                        </select>
                      </div>

                      <div class="modal-form-item col-span-2">
                        <label class="modal-form-lbl">表注释说明 (Comment)</label>
                        <input
                          v-model="currentTab.options.comment"
                          type="text"
                          class="db-input"
                          placeholder="请输入数据表的业务用途注释说明..."
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- 保存表结构弹窗 (表名、表属性设置与 DDL 预览) -->
              <div
                v-if="currentTab.previewModal?.visible"
                class="db-modal-mask"
                @click.self="currentTab.previewModal.visible = false"
              >
                <div class="db-modal-card preview-sql-modal-card design-save-modal-card">
                  <div class="modal-header">
                    <h4>{{ currentTab.isNew ? '新建表 - 保存结构与属性' : '保存表结构与属性变更' }}</h4>
                    <button class="modal-close" @click="currentTab.previewModal.visible = false">✕</button>
                  </div>
                  <div class="modal-body design-save-modal-body">
                    <!-- 表基本信息与属性配置 -->
                    <div class="design-modal-options-section">
                      <div class="section-badge-title">📦 表基本信息与属性设置</div>
                      <div class="save-options-grid">
                        <div class="modal-form-item col-span-2">
                          <label class="modal-form-lbl">
                            数据表名 (Table Name) <span class="required-star">*</span>
                          </label>
                          <input
                            v-model="currentTab.table"
                            type="text"
                            class="db-input"
                            :placeholder="currentTab.isNew ? '请输入表名，如 sys_user (建议英文或下划线)' : '数据表名称'"
                            @input="refreshDesignModalSql(currentTab)"
                          />
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">存储引擎 (Engine)</label>
                          <select
                            v-model="currentTab.options.engine"
                            class="db-input"
                            @change="refreshDesignModalSql(currentTab)"
                          >
                            <option v-for="eng in MYSQL_ENGINES" :key="eng" :value="eng">{{ eng }}</option>
                          </select>
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">字符集 (Charset)</label>
                          <select
                            v-model="currentTab.options.charset"
                            class="db-input"
                            @change="onDesignCharsetChange(currentTab)"
                          >
                            <option value="utf8mb4">utf8mb4 (推荐，支持完整 Emoji 与所有 Unicode)</option>
                            <option value="utf8">utf8 (标准 UTF-8)</option>
                            <option value="latin1">latin1</option>
                            <option value="gbk">gbk (中文 GBK)</option>
                          </select>
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">排序规则 (Collation)</label>
                          <select
                            v-model="currentTab.options.collation"
                            class="db-input"
                            @change="refreshDesignModalSql(currentTab)"
                          >
                            <option value="utf8mb4_general_ci">utf8mb4_general_ci (通用大小写不敏感)</option>
                            <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci (国际化标准排序)</option>
                            <option value="utf8mb4_bin">utf8mb4_bin (二进制大小写敏感)</option>
                            <option value="utf8mb4_0900_ai_ci">utf8mb4_0900_ai_ci (MySQL 8.0 默认推荐)</option>
                            <option value="utf8_general_ci">utf8_general_ci</option>
                            <option value="latin1_swedish_ci">latin1_swedish_ci</option>
                            <option value="gbk_chinese_ci">gbk_chinese_ci</option>
                          </select>
                        </div>

                        <div class="modal-form-item">
                          <label class="modal-form-lbl">表注释说明 (Comment)</label>
                          <input
                            v-model="currentTab.options.comment"
                            type="text"
                            class="db-input"
                            placeholder="请输入数据表的业务用途注释说明..."
                            @input="refreshDesignModalSql(currentTab)"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- DDL 变更预览区域 -->
                    <div class="design-modal-sql-section">
                      <div class="sql-preview-tip">
                        即将向数据库「<b>{{ currentTab.database }}</b>」执行以下 <b>{{ currentTab.previewModal.sqlList.length }}</b> 条 DDL 变更语句：
                      </div>
                      <div class="sql-preview-code-box">
                        <pre><code>{{ currentTab.previewModal.sqlText || '-- 暂无待执行变更 --' }}</code></pre>
                      </div>
                    </div>
                  </div>
                  <div class="modal-footer">
                    <button
                      class="tb-btn"
                      :disabled="!currentTab.previewModal.sqlText"
                      @click="copy(currentTab.previewModal.sqlText); showToast('已复制待执行 DDL', 'success')"
                    >
                      📋 复制 SQL
                    </button>
                    <button class="tb-btn" @click="currentTab.previewModal.visible = false">取消</button>
                    <button
                      class="tb-btn primary"
                      :disabled="currentTab.saving"
                      @click="confirmExecuteDesignSql(currentTab)"
                    >
                      {{ currentTab.saving ? '⏳ 执行中...' : '⚡ 确认保存 / 执行' }}
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <!-- 场景 3：SQL 查询控制台 Tab (type: 'sql-console') -->
            <div
              v-else-if="currentTab.type === 'sql-console'"
              class="tab-pane sql-console-pane"
            >
              <!-- 顶部 SQL 操作条 -->
              <div class="console-toolbar">
                <button
                  class="tb-btn primary"
                  :disabled="currentTab.loading"
                  :title="currentTab.selectedSql ? `执行选中的 SQL (${currentTab.selectedSql.length} 字符)` : '执行 SQL (Ctrl+Enter)'"
                  @click="executeSql(currentTab)"
                >
                  <span v-if="currentTab.selectedSql">⚡ 执行选中 ({{ currentTab.selectedSql.length }}字)</span>
                  <span v-else>⚡ 执行 (Ctrl+Enter)</span>
                </button>
                <button
                  class="tb-btn"
                  title="格式化与美化当前 SQL 语句"
                  @click="prettifySql(currentTab)"
                >
                  ✨ 美化 SQL
                </button>
                <button class="tb-btn" @click="currentTab.sqlText = ''; updateSelectedSql(currentTab)">
                  🧹 清空
                </button>
                <button
                  class="tb-btn"
                  :class="{ active: showSqlHistoryDrawer }"
                  title="查看与复用执行历史"
                  @click="showSqlHistoryDrawer = !showSqlHistoryDrawer"
                >
                  📜 历史记录 <span v-if="globalSqlHistory.length" class="history-count-badge">{{ globalSqlHistory.length }}</span>
                </button>
                <button
                  class="tb-btn"
                  title="运行本地 .sql 脚本文件"
                  @click="openExecSqlScriptModal({ id: currentTab.connId, name: currentTab.connName }, currentTab.database)"
                >
                  📁 运行 SQL 脚本
                </button>

                <div class="sql-templates ml-auto">
                  <span class="tpl-label">常用模板:</span>
                  <button class="tb-btn small" @click="insertTemplate(currentTab, 'select')">SELECT 100</button>
                  <button class="tb-btn small" @click="insertTemplate(currentTab, 'count')">COUNT(*)</button>
                  <button class="tb-btn small" @click="insertTemplate(currentTab, 'explain')">EXPLAIN</button>
                </div>
              </div>

              <!-- SQL 编辑框 -->
              <div class="sql-editor-wrap">
                <textarea
                  :ref="el => { if (el) sqlEditorRefs[currentTab.id] = el }"
                  v-model="currentTab.sqlText"
                  class="sql-textarea"
                  placeholder="请输入 SQL 语句... 划选局部文本可仅执行选中片段，支持按 Ctrl + Enter 快捷执行"
                  @select="updateSelectedSql(currentTab)"
                  @mouseup="updateSelectedSql(currentTab)"
                  @keyup="updateSelectedSql(currentTab)"
                  @keydown="handleSqlKeydown($event, currentTab)"
                ></textarea>
              </div>

              <!-- 执行结果区 -->
              <div class="console-result-wrap">
                <div v-if="currentTab.result" class="result-box">
                  <!-- 报错信息 -->
                  <div v-if="currentTab.result.error" class="result-error">
                    ❌ 执行错误: {{ currentTab.result.error }}
                  </div>

                  <!-- 非 SELECT 结果 -->
                  <div v-else-if="!currentTab.result.isQuery" class="result-summary">
                    ✅ 执行成功！影响行数: <b>{{ currentTab.result.affectedRows }}</b>，最后插入 ID: <b>{{ currentTab.result.lastInsertId }}</b>，耗时: <b>{{ currentTab.result.executionMs }} ms</b>
                  </div>

                  <!-- SELECT 结果表格 -->
                  <div v-else class="result-table-wrap">
                    <!-- EXPLAIN 性能诊断解析卡片 -->
                    <div v-if="getExplainDiagnostic(currentTab.result)" class="explain-diagnostic-card" :class="getExplainDiagnostic(currentTab.result).level">
                      <div class="explain-diagnostic-header">
                        <span class="diagnostic-badge" :class="getExplainDiagnostic(currentTab.result).level">
                          {{ getExplainDiagnostic(currentTab.result).level === 'good' ? '🟢 性能优异' : (getExplainDiagnostic(currentTab.result).level === 'warning' ? '🟡 存在优化空间' : '🔴 发现性能风险') }}
                        </span>
                        <span class="diagnostic-summary">{{ getExplainDiagnostic(currentTab.result).summary }}</span>
                      </div>
                    </div>
                    <div class="result-stat-bar">
                      <span>返回 <b>{{ currentTab.result.totalRows }}</b> 条记录，耗时 <b>{{ currentTab.result.executionMs }} ms</b></span>
                      <div class="result-stat-actions ml-auto">
                        <button
                          class="tb-btn small"
                          title="导出查询结果为 CSV 文件"
                          @click="exportQueryResult(currentTab, 'csv')"
                        >
                          📥 导出 CSV
                        </button>
                        <!-- 复制 INSERT 下拉菜单 (含主键 / 不含主键) -->
                        <div class="insert-dropdown-wrap">
                          <button
                            class="tb-btn small insert-dropdown-trigger"
                            title="复制查询结果为 SQL INSERT 语句"
                            @click.stop="toggleQueryResultInsertDropdown(currentTab)"
                          >
                            <span>📋 复制 INSERT</span>
                            <span class="dropdown-caret">▾</span>
                          </button>
                          <div
                            v-if="activeQueryResultInsertDropdownTabId === currentTab.id"
                            class="insert-dropdown-menu right-aligned"
                            @click.stop
                          >
                            <button class="dropdown-item" @click="handleCopyQueryResultInsert(currentTab, true)">
                              <span class="item-icon">🔑</span>
                              <div class="item-text">
                                <span class="item-title">含主键 (完整数据)</span>
                                <span class="item-desc">包含所有列与原主键值</span>
                              </div>
                            </button>
                            <button class="dropdown-item" @click="handleCopyQueryResultInsert(currentTab, false)">
                              <span class="item-icon">⚡</span>
                              <div class="item-text">
                                <span class="item-title">不含主键 (供自增插入)</span>
                                <span class="item-desc">自动排除主键/自增ID列</span>
                              </div>
                            </button>
                          </div>
                        </div>
                        <button
                          class="tb-btn small"
                          title="导出查询结果为 JSON 文件"
                          @click="exportQueryResult(currentTab, 'json')"
                        >
                          📄 导出 JSON
                        </button>
                      </div>
                    </div>
                    <table class="db-data-table">
                      <thead>
                        <tr>
                          <th v-for="col in currentTab.result.columns" :key="col">
                            {{ col }}
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="(row, rIdx) in currentTab.result.rows" :key="rIdx">
                          <td v-for="col in currentTab.result.columns" :key="col">
                            <span v-if="row[col] === null" class="null-tag">NULL</span>
                            <span v-else>{{ row[col] }}</span>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                </div>

                <div v-else class="console-idle-tip">
                  在上方输入 SQL 并点击「执行」或按 Ctrl+Enter 查看结果
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= 模态弹窗区域 ================= -->

      <!-- 1. 新建/编辑连接模态框 -->
      <div v-if="showConnModal" class="db-modal-mask" @click.self="showConnModal = false">
        <div class="db-modal-card">
          <div class="modal-header">
            <h3>{{ isEditingConn ? '编辑连接' : (connForm.type === 'mysql' ? '新建 MySQL 连接' : '打开 SQLite 文件') }}</h3>
            <button class="modal-close" @click="showConnModal = false">✕</button>
          </div>

          <div class="modal-body">
            <div class="form-row">
              <label>连接类型</label>
              <div class="type-switch">
                <button
                  type="button"
                  class="type-btn"
                  :class="{ active: connForm.type === 'mysql' }"
                  @click="connForm.type = 'mysql'"
                >
                  🐬 MySQL / MariaDB
                </button>
                <button
                  type="button"
                  class="type-btn"
                  :class="{ active: connForm.type === 'sqlite' }"
                  @click="connForm.type = 'sqlite'"
                >
                  🗄️ SQLite
                </button>
              </div>
            </div>

            <div class="form-row">
              <label>连接显示名称</label>
              <input v-model="connForm.name" type="text" class="db-input" placeholder="例如: 本地开发库" />
            </div>

            <!-- MySQL 专属表单 -->
            <template v-if="connForm.type === 'mysql'">
              <div class="form-row-grid">
                <div class="form-col">
                  <label>主机地址 (Host)</label>
                  <input v-model="connForm.host" type="text" class="db-input" placeholder="127.0.0.1" />
                </div>
                <div class="form-col" style="max-width: 120px;">
                  <label>端口 (Port)</label>
                  <input v-model.number="connForm.port" type="number" class="db-input" placeholder="3306" />
                </div>
              </div>

              <div class="form-row-grid">
                <div class="form-col">
                  <label>用户名 (Username)</label>
                  <input v-model="connForm.username" type="text" class="db-input" placeholder="root" />
                </div>
                <div class="form-col">
                  <label>密码 (Password)</label>
                  <input v-model="connForm.password" type="password" class="db-input" placeholder="密码 (留空则无密码)" />
                </div>
              </div>

              <div class="form-row">
                <label>默认数据库 (Database，可选)</label>
                <input v-model="connForm.database" type="text" class="db-input" placeholder="留空则连接后浏览全部数据库" />
              </div>
            </template>

            <!-- SQLite 专属表单 -->
            <template v-else>
              <div class="form-row">
                <label>SQLite 本地文件绝对路径</label>
                <input
                  v-model="connForm.filePath"
                  type="text"
                  class="db-input"
                  placeholder="例如: D:/data/app.db 或 C:\sqlite\test.db"
                />
                <span class="form-tip">支持任意 .db / .sqlite / .sqlite3 数据库文件绝对路径</span>
              </div>
            </template>

            <div class="form-row">
              <label>连接超时 (毫秒)</label>
              <input v-model.number="connForm.timeout" type="number" class="db-input" placeholder="5000" />
            </div>
          </div>

          <div class="modal-footer">
            <button
              class="tb-btn secondary"
              style="margin-right: auto;"
              :disabled="isTestingConn"
              @click="testConnection"
            >
              {{ isTestingConn ? '测试中...' : '🔌 测试连接' }}
            </button>
            <button class="tb-btn" @click="showConnModal = false">取消</button>
            <button class="tb-btn primary" @click="saveConnModal">保存并连接</button>
          </div>
        </div>
      </div>

      <!-- 2. 单元格双击行内就地修改弹窗 -->
      <div
        v-if="currentTab?.editCellModal?.visible"
        class="db-modal-mask"
        @click.self="currentTab.editCellModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>修改字段: {{ currentTab.editCellModal.col }}</h4>
            <button class="modal-close" @click="currentTab.editCellModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <textarea
              v-model="currentTab.editCellModal.val"
              class="db-textarea"
              rows="4"
              placeholder="请输入新的单元格值..."
            ></textarea>
          </div>
          <div class="modal-footer">
            <button class="tb-btn small" @click="currentTab.editCellModal.visible = false">取消</button>
            <button class="tb-btn small primary" @click="saveCellEdit(currentTab)">保存更改</button>
          </div>
        </div>
      </div>

      <!-- 3. 新增数据行弹窗 -->
      <div
        v-if="currentTab?.insertModal?.visible"
        class="db-modal-mask"
        @click.self="currentTab.insertModal.visible = false"
      >
        <div class="db-modal-card">
          <div class="modal-header">
            <h4>在表「{{ currentTab.table }}」中插入新记录</h4>
            <button class="modal-close" @click="currentTab.insertModal.visible = false">✕</button>
          </div>
          <div class="modal-body scrollable">
            <div
              v-for="col in currentTab.columns"
              :key="col"
              class="form-row"
            >
              <label>{{ col }}</label>
              <input
                v-model="currentTab.insertModal.data[col]"
                type="text"
                class="db-input"
                :placeholder="currentTab.primaryKeys.includes(col) ? '主键 (自增列可留空)' : '输入字段值'"
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="currentTab.insertModal.visible = false">取消</button>
            <button class="tb-btn primary" @click="submitInsertRow(currentTab)">提交插入</button>
          </div>
        </div>
      </div>

      <!-- 4. 表右键快捷操作菜单浮层 (通过 Teleport 挂载到 body，彻底摆脱父级层叠与 overflow 裁切) -->
      <Teleport to="body">
        <div
          v-if="contextMenu.visible"
          class="db-context-menu"
          :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-table-icon">
              <svg class="table-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                <line x1="3" y1="9" x2="21" y2="9"></line>
                <line x1="9" y1="9" x2="9" y2="20"></line>
              </svg>
            </span>
            <span class="menu-table-name" :title="contextMenu.table">{{ contextMenu.table }}</span>
          </div>
          <div class="menu-divider"></div>
          <button class="context-menu-item" title="复制表名到剪贴板" @click="copyTableNameFromMenu">
            <span class="menu-icon">📋</span>
            <span class="menu-text">复制表名</span>
          </button>
          <button
            v-if="contextMenu.conn?.type === 'mysql'"
            class="context-menu-item"
            title="可视化设计表字段、类型与索引"
            @click="openDesignTabFromMenu"
          >
            <span class="menu-icon">🛠️</span>
            <span class="menu-text">设计表结构</span>
          </button>
          <button class="context-menu-item" @click="openRenameModalFromMenu">
            <span class="menu-icon">✏️</span>
            <span class="menu-text">重命名表</span>
          </button>
          <button class="context-menu-item" @click="openCopyModalFromMenu">
            <span class="menu-icon">📑</span>
            <span class="menu-text">复制表</span>
          </button>
          <button class="context-menu-item" title="导出表结构与数据为 .sql 脚本文件" @click="openExportSqlModalFromMenu">
            <span class="menu-icon">💾</span>
            <span class="menu-text">导出为 .sql 文件...</span>
          </button>
          <div class="menu-divider"></div>
          <button class="context-menu-item warning" @click="openTruncateModalFromMenu">
            <span class="menu-icon">🧹</span>
            <span class="menu-text">清空表 (Truncate)</span>
          </button>
          <button class="context-menu-item danger" @click="openDropModalFromMenu">
            <span class="menu-icon">🗑️</span>
            <span class="menu-text">删除表 (Drop)</span>
          </button>
        </div>
      </Teleport>

      <!-- 4.1 数据行右键快捷操作菜单浮层 -->
      <Teleport to="body">
        <div
          v-if="rowContextMenu.visible"
          class="db-context-menu db-row-context-menu"
          :style="{ left: rowContextMenu.x + 'px', top: rowContextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-table-icon">📄</span>
            <span class="menu-table-name" :title="`第 ${rowContextMenu.rowIdx + 1} 行 (${rowContextMenu.tab?.table || ''})`">
              第 {{ rowContextMenu.rowIdx + 1 }} 行<template v-if="rowContextMenu.col"> · {{ rowContextMenu.col }}</template>
            </span>
          </div>
          <div class="menu-divider"></div>

          <!-- 查看/编辑详情与值操作 -->
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="大窗口查看/编辑多行文本或格式化 JSON"
            @click="openCellDetailFromMenu"
          >
            <span class="menu-icon">🔍</span>
            <span class="menu-text">查看/编辑详情 (JSON/文本)</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="将当前单元格设为 NULL"
            @click="setCellNullFromMenu"
          >
            <span class="menu-icon">∅</span>
            <span class="menu-text">设为 NULL</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="将当前单元格设为空文本字符串"
            @click="setCellEmptyStrFromMenu"
          >
            <span class="menu-icon">＂＂</span>
            <span class="menu-text">设为空文本 ("")</span>
          </button>
          <div v-if="rowContextMenu.col" class="menu-divider"></div>

          <!-- 复制单元格值 & 复制字段名 -->
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="复制当前单元格的具体数据值到剪贴板"
            @click="copyRowCellValue"
          >
            <span class="menu-icon">📋</span>
            <span class="menu-text">复制单元格值</span>
            <span class="menu-shortcut-hint">值</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            :title="`复制字段名「${rowContextMenu.col}」到剪贴板`"
            @click="copyRowColumnName"
          >
            <span class="menu-icon">🏷️</span>
            <span class="menu-text">复制字段名</span>
            <span class="menu-shortcut-hint">{{ rowContextMenu.col }}</span>
          </button>
          <div v-if="rowContextMenu.col" class="menu-divider"></div>

          <!-- 复制 INSERT 与 UPDATE 语句 -->
          <button
            class="context-menu-item"
            title="复制此行完整的 INSERT 语句 (保留主键与全字段)"
            @click="copySingleRowInsert(true)"
          >
            <span class="menu-icon">🔑</span>
            <span class="menu-text">复制 INSERT (含主键)</span>
          </button>
          <button
            class="context-menu-item"
            title="复制此行 INSERT 语句 (自动排除主键列，便于自增插入)"
            @click="copySingleRowInsert(false)"
          >
            <span class="menu-icon">⚡</span>
            <span class="menu-text">复制 INSERT (不含主键)</span>
          </button>
          <button
            class="context-menu-item"
            title="基于此行主键条件生成对应的 UPDATE 语句"
            @click="copyRowUpdate"
          >
            <span class="menu-icon">📝</span>
            <span class="menu-text">复制 UPDATE 语句</span>
          </button>

          <!-- 行级删除操作 -->
          <div class="menu-divider"></div>
          <button
            class="context-menu-item danger"
            title="打开删除二次确认弹窗，安全删除此行记录"
            @click="deleteRowFromContextMenu"
          >
            <span class="menu-icon">🗑️</span>
            <span class="menu-text">删除此行记录</span>
          </button>
        </div>
      </Teleport>

      <!-- 4.2 SQL 执行历史记录抽屉面板 (通过 Teleport 挂载到 body) -->
      <Teleport to="body">
        <div
          v-if="showSqlHistoryDrawer"
          class="sql-history-drawer-mask"
          @click.self="showSqlHistoryDrawer = false"
        >
          <div class="sql-history-drawer">
            <div class="drawer-header">
              <div class="header-left">
                <span class="drawer-title">📜 SQL 执行历史</span>
                <span class="drawer-subtitle">保留最近 {{ globalSqlHistory.length }} 条记录</span>
              </div>
              <div class="header-right">
                <button
                  class="drawer-clear-btn"
                  :disabled="!globalSqlHistory.length"
                  title="清空历史记录"
                  @click="clearSqlHistory"
                >
                  清空历史
                </button>
                <button class="drawer-close-btn" @click="showSqlHistoryDrawer = false">✕</button>
              </div>
            </div>

            <div class="drawer-search">
              <input
                v-model="sqlHistoryKeyword"
                type="text"
                class="history-search-input"
                placeholder="搜索历史 SQL / 数据库名 / 连接名..."
              />
            </div>

            <div class="drawer-list">
              <div v-if="!filteredSqlHistory.length" class="history-empty">
                暂无匹配的 SQL 执行历史
              </div>
              <div
                v-for="(h, hIdx) in filteredSqlHistory"
                :key="h.id || hIdx"
                class="history-item"
                :class="{ 'is-err': !h.success }"
              >
                <div class="item-meta">
                  <span class="status-indicator" :class="h.success ? 'ok' : 'err'">
                    {{ h.success ? '● 成功' : '● 失败' }}
                  </span>
                  <span class="meta-conn">{{ h.connName }}{{ h.database ? ` / ${h.database}` : '' }}</span>
                  <span class="meta-time">{{ h.time }}</span>
                  <span class="meta-ms">{{ h.executionMs }}ms</span>
                  <span v-if="h.isSelection" class="selection-tag">选中片段</span>
                </div>
                <pre class="item-sql"><code>{{ h.sql }}</code></pre>
                <div class="item-actions">
                  <button class="action-btn" title="将此 SQL 替换当前编辑器内容" @click="applySqlHistory(h.sql, 'replace'); showSqlHistoryDrawer = false">
                    ✏️ 填入编辑器
                  </button>
                  <button class="action-btn" title="将此 SQL 追加到当前编辑器末尾" @click="applySqlHistory(h.sql, 'append'); showSqlHistoryDrawer = false">
                    ➕ 追加
                  </button>
                  <button class="action-btn" title="复制 SQL 到剪贴板" @click="copy(h.sql); showToast('已复制 SQL 到剪贴板', 'success')">
                    📋 复制
                  </button>
                  <button class="action-btn del-btn ml-auto" title="删除此条记录" @click="removeSqlHistoryItem(hIdx)">
                    ✕
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- 5. 重命名表弹窗 -->
      <div
        v-if="renameModal.visible"
        class="db-modal-mask"
        @click.self="renameModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>重命名表</h4>
            <button class="modal-close" @click="renameModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <label>原表名</label>
              <input type="text" class="db-input" :value="renameModal.oldTable" disabled />
            </div>
            <div class="form-row">
              <label>新表名</label>
              <input
                v-model="renameModal.newTable"
                type="text"
                class="db-input"
                placeholder="输入新的表名"
                @keydown.enter="submitRenameTable"
                autofocus
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="renameModal.visible = false">取消</button>
            <button class="tb-btn primary" :disabled="renameModal.loading" @click="submitRenameTable">
              {{ renameModal.loading ? '正在重命名...' : '确认修改' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 6. 复制表弹窗 -->
      <div
        v-if="copyModal.visible"
        class="db-modal-mask"
        @click.self="copyModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>复制数据表</h4>
            <button class="modal-close" @click="copyModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <label>源表名</label>
              <input type="text" class="db-input" :value="copyModal.sourceTable" disabled />
            </div>
            <div class="form-row">
              <label>目标新表名</label>
              <input
                v-model="copyModal.targetTable"
                type="text"
                class="db-input"
                placeholder="输入目标表名"
                @keydown.enter="submitCopyTable"
                autofocus
              />
            </div>
            <div class="form-row checkbox-row">
              <label class="checkbox-label">
                <input v-model="copyModal.withData" type="checkbox" />
                <span>同时复制表内所有数据 (包含行记录)</span>
              </label>
              <span class="sub-tip" v-if="!copyModal.withData">（仅复制表结构和索引定义）</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="copyModal.visible = false">取消</button>
            <button class="tb-btn primary" :disabled="copyModal.loading" @click="submitCopyTable">
              {{ copyModal.loading ? '正在复制...' : '开始复制' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 7. 清空表二次确认弹窗 (现代化高颜值警示弹窗) -->
      <div
        v-if="truncateModal.visible"
        class="db-modal-mask"
        @click.self="truncateModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header warning-header">
            <h4>🧹 清空表数据确认</h4>
            <button class="modal-close" @click="truncateModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box warning-box">
              <div class="alert-icon">⚠️</div>
              <div class="alert-content">
                <div class="alert-title">确定要清空表「{{ truncateModal.table }}」中的所有数据吗？</div>
                <div class="alert-desc">
                  此操作将立即永久抹除该表内的全部行记录，并重置自增主键计数；<b>表结构与索引定义将被保留</b>。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip">
              ⚠️ 注意：清空操作不可逆，请核对表名无误后再继续！
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="truncateModal.visible = false">取消</button>
            <button
              class="tb-btn warning-action-btn"
              :disabled="truncateModal.loading"
              @click="submitTruncateTable"
            >
              {{ truncateModal.loading ? '正在清空...' : '确认清空所有数据' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 8. 删除表二次确认弹窗 -->
      <div
        v-if="dropModal.visible"
        class="db-modal-mask"
        @click.self="dropModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header danger-header">
            <h4>🗑️ 删除数据表确认</h4>
            <button class="modal-close" @click="dropModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">🔥</div>
              <div class="alert-content">
                <div class="alert-title">确定要彻底删除数据表「{{ dropModal.table }}」吗？</div>
                <div class="alert-desc">
                  该表的所有<b>数据记录、字段结构、索引定义及外键约束</b>将被彻底永久销毁！
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip critical">
              ⛔ 极高风险：删除表后无法恢复，已打开的关联标签页将同步关闭！
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="dropModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              :disabled="dropModal.loading"
              @click="submitDropTable"
            >
              {{ dropModal.loading ? '正在删除...' : '确认彻底删除表' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 9. 删除选中记录确认弹窗 (现代化专业样式) -->
      <div
        v-if="deleteRowModal.visible"
        class="db-modal-mask"
        @click.self="deleteRowModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header danger-header">
            <h4>🗑️ 删除记录确认</h4>
            <button class="modal-close" @click="deleteRowModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">⚠️</div>
              <div class="alert-content">
                <div class="alert-title">确定要删除选中的 {{ deleteRowModal.count }} 条记录吗？</div>
                <div class="alert-desc">
                  此操作将从数据表 <code>{{ deleteRowModal.tab?.table }}</code> 中物理删除选中的数据行，操作后不可恢复。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip">
              ⚠️ 注意：删除后对应记录将被永久清除，请确认无误后再执行。
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="deleteRowModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              :disabled="deleteRowModal.loading"
              @click="confirmDeleteRows"
            >
              {{ deleteRowModal.loading ? '正在删除...' : '确定删除' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 10. 移除连接二次确认弹窗 (现代化专业样式，替代系统原生 confirm) -->
      <div
        v-if="deleteConnModal.visible"
        class="db-modal-mask"
        @click.self="deleteConnModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header danger-header">
            <h4>🗑️ 移除数据库连接确认</h4>
            <button class="modal-close" @click="deleteConnModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">🔌</div>
              <div class="alert-content">
                <div class="alert-title">确定要移除连接「{{ deleteConnModal.conn?.name }}」吗？</div>
                <div class="alert-desc">
                  移除后将断开当前连接，并关闭与该连接关联的所有标签页；该连接配置将从本地书签列表中清除。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip">
              💡 提示：此操作仅移除工具箱本地保存的连接配置，不会影响远程数据库本身及其实际数据。
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="deleteConnModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              @click="confirmDeleteConn"
            >
              确定移除
            </button>
          </div>
        </div>
      </div>

      <!-- 11. 放弃未保存修改确认弹窗 (现代化专业样式) -->
      <div
        v-if="discardChangesModal.visible"
        class="db-modal-mask"
        @click.self="discardChangesModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header warning-header">
            <h4>⚠️ 放弃未保存变更确认</h4>
            <button class="modal-close" @click="discardChangesModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box warning-box">
              <div class="alert-icon">📝</div>
              <div class="alert-content">
                <div class="alert-title">确定要放弃所有未保存的修改吗？</div>
                <div class="alert-desc">
                  当前表有 <b>{{ discardChangesModal.count }}</b> 处待提交的单元格修改或草稿行，放弃后将重置回数据库原始数据。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip">
              ⚠️ 注意：放弃后草稿数据将丢失，且无法撤销。
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="discardChangesModal.visible = false">取消</button>
            <button
              class="tb-btn warning-action-btn"
              @click="confirmDiscardChanges"
            >
              确认放弃修改
            </button>
          </div>
        </div>
      </div>

      <!-- 12. 新建数据库弹窗 -->
      <div
        v-if="createDbModal.visible"
        class="db-modal-mask"
        @click.self="createDbModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>➕ 新建数据库 (CREATE DATABASE)</h4>
            <button class="modal-close" @click="createDbModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <label>目标连接</label>
              <input type="text" class="db-input" :value="createDbModal.conn?.name" disabled />
            </div>
            <div class="form-row">
              <label>数据库名称 *</label>
              <input
                v-model="createDbModal.name"
                type="text"
                class="db-input"
                placeholder="例如: shop_db"
                @keydown.enter="submitCreateDb"
                autofocus
              />
            </div>
            <div class="form-row-grid">
              <div class="form-col">
                <label>字符集 (Charset)</label>
                <select v-model="createDbModal.charset" class="db-select" @change="onCharsetChange">
                  <option value="utf8mb4">utf8mb4 (推荐，支持 Emoji 与完整 Unicode)</option>
                  <option value="utf8">utf8 (UTF-8 别名)</option>
                  <option value="gbk">gbk (中文 GBK)</option>
                  <option value="latin1">latin1 (ISO-8859-1)</option>
                </select>
              </div>
              <div class="form-col">
                <label>排序规则 (Collation)</label>
                <select v-model="createDbModal.collation" class="db-select">
                  <template v-if="createDbModal.charset === 'utf8mb4'">
                    <option value="utf8mb4_general_ci">utf8mb4_general_ci</option>
                    <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci</option>
                    <option value="utf8mb4_bin">utf8mb4_bin (区分大小写)</option>
                  </template>
                  <template v-else-if="createDbModal.charset === 'utf8'">
                    <option value="utf8_general_ci">utf8_general_ci</option>
                    <option value="utf8_unicode_ci">utf8_unicode_ci</option>
                  </template>
                  <template v-else-if="createDbModal.charset === 'gbk'">
                    <option value="gbk_chinese_ci">gbk_chinese_ci</option>
                    <option value="gbk_bin">gbk_bin</option>
                  </template>
                  <template v-else>
                    <option value="latin1_swedish_ci">latin1_swedish_ci</option>
                  </template>
                </select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="createDbModal.visible = false">取消</button>
            <button class="tb-btn primary" :disabled="createDbModal.submitting" @click="submitCreateDb">
              {{ createDbModal.submitting ? '创建中...' : '确认创建' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 13. 删除数据库二次确认弹窗 (安全拦截防护) -->
      <div
        v-if="dropDbModal.visible"
        class="db-modal-mask"
        @click.self="dropDbModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header danger-header">
            <h4>🗑️ 删除数据库确认 (DROP DATABASE)</h4>
            <button class="modal-close" @click="dropDbModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">⚠️</div>
              <div class="alert-content">
                <div class="alert-title">确定要彻底删除数据库「{{ dropDbModal.database }}」吗？</div>
                <div class="alert-desc">
                  此操作将彻底销毁该数据库下的所有数据表、视图及全部业务数据，操作不可撤销！
                </div>
              </div>
            </div>
            <div class="form-row" style="margin-top: 12px;">
              <label>请输入数据库名称「<b>{{ dropDbModal.database }}</b>」以确认删除：</label>
              <input
                v-model="dropDbModal.inputName"
                type="text"
                class="db-input"
                :placeholder="dropDbModal.database"
                @keydown.enter="submitDropDatabase"
                autofocus
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="dropDbModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              :disabled="dropDbModal.loading || dropDbModal.inputName.trim() !== dropDbModal.database"
              @click="submitDropDatabase"
            >
              {{ dropDbModal.loading ? '正在删除...' : '确定彻底删除' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 14. 数据库节点右键快捷操作菜单浮层 -->
      <Teleport to="body">
        <div
          v-if="dbContextMenu.visible"
          class="db-context-menu db-node-context-menu"
          :style="{ left: dbContextMenu.x + 'px', top: dbContextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-table-icon">🗄️</span>
            <span class="menu-table-name" :title="dbContextMenu.database">{{ dbContextMenu.database }}</span>
          </div>
          <div class="menu-divider"></div>
          <button class="context-menu-item" title="复制库名到剪贴板" @click="copyDatabaseNameFromMenu">
            <span class="menu-icon">📋</span>
            <span class="menu-text">复制库名</span>
          </button>
          <button class="context-menu-item" title="刷新数据库下的表列表" @click="refreshDatabaseFromMenu">
            <span class="menu-icon">🔄</span>
            <span class="menu-text">刷新数据库</span>
          </button>
          <button class="context-menu-item" title="在此库下新建 SQL 查询" @click="closeDbContextMenu(); openSqlConsoleTab(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">⚡</span>
            <span class="menu-text">新建 SQL 查询</span>
          </button>
          <button class="context-menu-item" title="运行本地 .sql 脚本文件" @click="openExecSqlScriptModal(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">📁</span>
            <span class="menu-text">运行 SQL 脚本...</span>
          </button>
          <button class="context-menu-item" title="导出数据库 SQL 脚本（可自定义选表、结构或数据按需导出）" @click="openExportDatabaseSqlModal(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">💾</span>
            <span class="menu-text">导出数据库 (SQL 转储)...</span>
          </button>
          <button
            v-if="dbContextMenu.conn?.type === 'mysql'"
            class="context-menu-item"
            title="在此库下设计新建数据表"
            @click="closeDbContextMenu(); openNewTableDesignTab(dbContextMenu.conn, dbContextMenu.database)"
          >
            <span class="menu-icon">➕</span>
            <span class="menu-text">新建数据表</span>
          </button>
          <div class="menu-divider"></div>
          <button class="context-menu-item danger" title="彻底删除此数据库 (不可恢复)" @click="openDropDbModalFromMenu">
            <span class="menu-icon">🗑️</span>
            <span class="menu-text">删除数据库 (Drop)</span>
          </button>
        </div>
      </Teleport>

      <!-- 15. 导出数据库 / 数据表为 .sql 文件弹窗 -->
      <div
        v-if="exportSqlModal.visible"
        class="db-modal-mask"
        @click.self="exportSqlModal.visible = false"
      >
        <div class="db-modal-card export-sql-modal-card">
          <div class="modal-header">
            <div class="modal-title-with-icon">
              <span class="modal-title-icon">💾</span>
              <div>
                <h4>导出 SQL 脚本 (SQL 转储)</h4>
                <div class="modal-subtitle">
                  连接: <span class="highlight">{{ exportSqlModal.conn?.name || exportSqlModal.conn?.type }}</span>
                  <span class="dot-sep">•</span>
                  目标库: <span class="highlight">{{ exportSqlModal.database }}</span>
                </div>
              </div>
            </div>
            <button class="modal-close" @click="exportSqlModal.visible = false">✕</button>
          </div>

          <div class="modal-body export-sql-modal-body">
            <!-- 导出内容设置 (单选) -->
            <div class="dump-section">
              <div class="dump-section-header">
                <label class="dump-section-title">1. 全局预设导出内容 (支持一键批量应用)</label>
              </div>
              <div class="dump-type-grid">
                <div
                  class="dump-type-card"
                  :class="{ active: exportSqlModal.dumpType === 'both' }"
                  @click="batchSetDumpType('both')"
                >
                  <div class="dump-card-header">
                    <input type="radio" :checked="exportSqlModal.dumpType === 'both'" name="dumpType" />
                    <span class="dump-card-icon">🌟</span>
                    <span class="dump-card-title">表结构 + 表数据</span>
                  </div>
                  <div class="dump-card-desc">完整备份：导出建表 DDL 与 INSERT 数据行</div>
                </div>

                <div
                  class="dump-type-card"
                  :class="{ active: exportSqlModal.dumpType === 'structure' }"
                  @click="batchSetDumpType('structure')"
                >
                  <div class="dump-card-header">
                    <input type="radio" :checked="exportSqlModal.dumpType === 'structure'" name="dumpType" />
                    <span class="dump-card-icon">📐</span>
                    <span class="dump-card-title">仅导出表结构</span>
                  </div>
                  <div class="dump-card-desc">仅导出 CREATE TABLE 建表 DDL，无数据</div>
                </div>

                <div
                  class="dump-type-card"
                  :class="{ active: exportSqlModal.dumpType === 'data' }"
                  @click="batchSetDumpType('data')"
                >
                  <div class="dump-card-header">
                    <input type="radio" :checked="exportSqlModal.dumpType === 'data'" name="dumpType" />
                    <span class="dump-card-icon">📄</span>
                    <span class="dump-card-title">仅导出表数据</span>
                  </div>
                  <div class="dump-card-desc">仅生成 INSERT INTO 数据语句，不含建表</div>
                </div>
              </div>

              <!-- 高级选项 (如 CREATE DATABASE & DROP TABLE) -->
              <div class="dump-extra-options">
                <label v-if="exportSqlModal.conn?.type === 'mysql'" class="dump-checkbox-label">
                  <input v-model="exportSqlModal.createDb" type="checkbox" />
                  <span>包含 <code>CREATE DATABASE IF NOT EXISTS</code> 建库语句与 <code>USE</code> 切换语句</span>
                </label>
                <label class="dump-checkbox-label">
                  <input v-model="exportSqlModal.dropTable" type="checkbox" />
                  <span>导出表结构时包含 <code>DROP TABLE IF EXISTS</code> 语句 (推荐)</span>
                </label>
              </div>
            </div>

            <!-- 数据表勾选与单表独立配置区域 -->
            <div class="dump-section">
              <div class="dump-table-header">
                <label class="dump-section-title">
                  2. 选择数据表并独立配置每表导出类型
                  <span class="dump-count-badge">已选 {{ exportSqlModal.selectedTables.length }} / {{ exportSqlModal.availableTables.length }}</span>
                </label>
                <div class="dump-table-actions">
                  <button type="button" class="dump-link-btn" @click="selectAllExportTables">全选</button>
                  <span class="dump-sep">|</span>
                  <button type="button" class="dump-link-btn" @click="deselectAllExportTables">清空</button>
                  <span class="dump-sep">|</span>
                  <button type="button" class="dump-link-btn" @click="invertExportTableSelection">反选</button>
                </div>
              </div>

              <!-- 搜索过滤条与快捷批量设置条 -->
              <div class="dump-filter-and-batch">
                <div class="dump-search-bar">
                  <span class="dump-search-icon">🔍</span>
                  <input
                    v-model="exportSqlModal.tableSearch"
                    type="text"
                    class="dump-search-input"
                    placeholder="过滤表名或表备注..."
                  />
                  <button
                    v-if="exportSqlModal.tableSearch"
                    class="dump-search-clear"
                    @click="exportSqlModal.tableSearch = ''"
                  >✕</button>
                </div>
                <div class="dump-batch-tags">
                  <span class="dump-batch-hint">快捷批量设为:</span>
                  <button
                    type="button"
                    class="dump-batch-pill"
                    :class="{ active: exportSqlModal.dumpType === 'both' }"
                    @click="batchSetDumpType('both')"
                  >🌟 结构+数据</button>
                  <button
                    type="button"
                    class="dump-batch-pill"
                    :class="{ active: exportSqlModal.dumpType === 'structure' }"
                    @click="batchSetDumpType('structure')"
                  >📐 仅结构</button>
                  <button
                    type="button"
                    class="dump-batch-pill"
                    :class="{ active: exportSqlModal.dumpType === 'data' }"
                    @click="batchSetDumpType('data')"
                  >📄 仅数据</button>
                </div>
              </div>

              <!-- 表格列表容器 -->
              <div class="dump-table-list-wrap">
                <div v-if="exportSqlModal.loadingTables" class="dump-table-loading">
                  <div class="tb-loading-spinner mini"></div>
                  <span>正在读取数据表列表...</span>
                </div>
                <div v-else-if="!exportSqlModal.availableTables.length" class="dump-table-empty">
                  <span>当前数据库下暂无可导出的数据表</span>
                </div>
                <div v-else-if="!filteredExportTables.length" class="dump-table-empty">
                  <span>未匹配到符合「{{ exportSqlModal.tableSearch }}」的数据表</span>
                </div>
                <div v-else class="dump-table-list">
                  <div
                    v-for="tbl in filteredExportTables"
                    :key="tbl.name"
                    class="dump-table-item"
                    :class="{ selected: exportSqlModal.selectedTables.includes(tbl.name) }"
                    @click="toggleExportTable(tbl.name)"
                  >
                    <input
                      type="checkbox"
                      :checked="exportSqlModal.selectedTables.includes(tbl.name)"
                      @click.stop="toggleExportTable(tbl.name)"
                    />
                    <span class="dump-table-icon">
                      <svg class="table-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                        <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                        <line x1="3" y1="9" x2="21" y2="9"></line>
                        <line x1="9" y1="9" x2="9" y2="20"></line>
                      </svg>
                    </span>
                    <div class="dump-table-info-col">
                      <div class="dump-table-main-row">
                        <span class="dump-table-name" :title="tbl.name">{{ tbl.name }}</span>
                        <span v-if="tbl.type === 'view'" class="dump-table-badge view">VIEW</span>
                        <span class="dump-table-rows" v-if="tbl.rows !== undefined">{{ Number(tbl.rows).toLocaleString() }} 行</span>
                      </div>
                      <div v-if="tbl.comment" class="dump-table-comment" :title="tbl.comment">{{ tbl.comment }}</div>
                    </div>

                    <!-- 针对该单表独立的导出模式分段切换器 -->
                    <div class="dump-item-seg-wrap" @click.stop>
                      <button
                        type="button"
                        class="dump-seg-btn"
                        :class="{ active: getTableDumpType(tbl.name) === 'both' }"
                        title="导出表结构和数据"
                        @click="setTableDumpType(tbl.name, 'both')"
                      >
                        结构+数据
                      </button>
                      <button
                        type="button"
                        class="dump-seg-btn"
                        :class="{ active: getTableDumpType(tbl.name) === 'structure' }"
                        title="仅导出表结构 (DDL)"
                        @click="setTableDumpType(tbl.name, 'structure')"
                      >
                        仅结构
                      </button>
                      <button
                        type="button"
                        class="dump-seg-btn"
                        :class="{ active: getTableDumpType(tbl.name) === 'data' }"
                        title="仅导出表数据 (INSERT)"
                        @click="setTableDumpType(tbl.name, 'data')"
                      >
                        仅数据
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="modal-footer export-sql-modal-footer">
            <div class="export-footer-summary">
              已选 <strong class="text-accent">{{ exportSqlModal.selectedTables.length }}</strong> 张表
              <span v-if="exportSqlModal.selectedTables.length" class="summary-breakdown">
                (
                <span v-if="exportTypeStats.bothCount" class="stat-badge both">结构+数据: {{ exportTypeStats.bothCount }}</span>
                <span v-if="exportTypeStats.structCount" class="stat-badge struct">仅结构: {{ exportTypeStats.structCount }}</span>
                <span v-if="exportTypeStats.dataCount" class="stat-badge data">仅数据: {{ exportTypeStats.dataCount }}</span>
                )
              </span>
            </div>
            <div class="footer-buttons">
              <button class="tb-btn" @click="exportSqlModal.visible = false">取消</button>
              <button
                class="tb-btn primary"
                :disabled="exportSqlModal.exporting || exportSqlModal.selectedTables.length === 0"
                @click="submitExportSql"
              >
                <span v-if="exportSqlModal.exporting" class="btn-spinner"></span>
                <span>{{ exportSqlModal.exporting ? '正在生成并导出 SQL...' : `导出所选 (${exportSqlModal.selectedTables.length}) 张表并下载` }}</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 16. 运行本地 .sql 脚本文件弹窗 -->
      <div
        v-if="execSqlScriptModal.visible"
        class="db-modal-mask"
        @click.self="execSqlScriptModal.visible = false"
      >
        <div class="db-modal-card" style="max-width: 620px;">
          <div class="modal-header">
            <h4>📁 运行本地 .sql 脚本文件</h4>
            <button class="modal-close" @click="execSqlScriptModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row-grid">
              <div class="form-col">
                <label>目标连接</label>
                <input type="text" class="db-input" :value="execSqlScriptModal.conn?.name" disabled />
              </div>
              <div class="form-col">
                <label>目标数据库</label>
                <input type="text" class="db-input" :value="execSqlScriptModal.database || '(未指定)'" disabled />
              </div>
            </div>
            <div class="form-row">
              <label>选择 .sql 脚本文件 *</label>
              <input
                type="file"
                accept=".sql"
                class="db-file-input"
                @change="handleSelectSqlScriptFile"
              />
              <span v-if="execSqlScriptModal.fileName" class="form-tip">
                已选中: <b>{{ execSqlScriptModal.fileName }}</b> ({{ formatBytes(execSqlScriptModal.fileSize) }})
              </span>
            </div>
            <div class="form-row checkbox-row">
              <label class="checkbox-label">
                <input v-model="execSqlScriptModal.stopOnError" type="checkbox" />
                <span>遇错立即中断 (推荐：避免后续依赖语句异常报错)</span>
              </label>
            </div>

            <!-- 执行完成后的报告卡片 -->
            <div v-if="execSqlScriptModal.report" class="script-report-card">
              <div class="report-header" :class="execSqlScriptModal.report.failed === 0 ? 'success' : 'has-errors'">
                <span>{{ execSqlScriptModal.report.failed === 0 ? '🎉 脚本全部执行成功！' : '⚠️ 脚本执行完成（存在报错）' }}</span>
                <span class="report-ms">耗时: {{ execSqlScriptModal.report.executionMs }} ms</span>
              </div>
              <div class="report-stats">
                <div class="stat-pill total">总语句: {{ execSqlScriptModal.report.total }}</div>
                <div class="stat-pill success">成功: {{ execSqlScriptModal.report.success }}</div>
                <div class="stat-pill error" v-if="execSqlScriptModal.report.failed > 0">失败: {{ execSqlScriptModal.report.failed }}</div>
              </div>
              <div v-if="execSqlScriptModal.report.errors && execSqlScriptModal.report.errors.length" class="report-error-list">
                <div v-for="(err, eIdx) in execSqlScriptModal.report.errors" :key="eIdx" class="report-err-item">
                  <div class="err-title">第 {{ err.index }} 条语句执行失败: {{ err.error }}</div>
                  <pre class="err-sql"><code>{{ err.sql }}</code></pre>
                </div>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="execSqlScriptModal.visible = false">关闭</button>
            <button
              class="tb-btn primary"
              :disabled="execSqlScriptModal.running || !execSqlScriptModal.fileContent"
              @click="submitExecSqlScript"
            >
              {{ execSqlScriptModal.running ? '正在执行脚本...' : '开始执行' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 17. 单元格超长内容 / JSON 专业编辑器弹窗 (cellDetailModal) -->
      <div
        v-if="cellDetailModal.visible"
        class="db-modal-mask"
        @click.self="cellDetailModal.visible = false"
      >
        <div class="db-modal-card large cell-detail-modal-card">
          <div class="modal-header">
            <div class="header-title-wrap">
              <h4>🔍 单元格详情: <code>{{ cellDetailModal.col }}</code> (第 {{ cellDetailModal.rowIdx + 1 }} 行)</h4>
              <span class="cell-status-tag" :class="cellDetailModal.isNull ? 'null-status' : 'val-status'">
                {{ cellDetailModal.isNull ? 'NULL (空值)' : `${cellDetailModal.val.length} 字符` }}
              </span>
              <span v-if="cellDetailModal.isValidJson" class="cell-status-tag json-status">合法 JSON</span>
            </div>
            <button class="modal-close" @click="cellDetailModal.visible = false">✕</button>
          </div>
          <div class="cell-detail-toolbar">
            <button class="tb-btn small" title="格式化多行 JSON 缩进" :disabled="cellDetailModal.isNull" @click="formatCellDetailJson">
              ✨ 格式化 JSON
            </button>
            <button class="tb-btn small" title="压缩为单行 JSON" :disabled="cellDetailModal.isNull" @click="minifyCellDetailJson">
              📦 压缩 JSON
            </button>
            <button class="tb-btn small" title="设为数据库 NULL 空值" @click="setCellDetailNull">
              ∅ 设为 NULL
            </button>
            <button class="tb-btn small" title="设为空文本字符串" @click="setCellDetailEmptyStr">
              ＂＂ 设为空文本 ("")
            </button>
            <button class="tb-btn small ml-auto" title="复制当前文本内容" @click="copyCellDetailContent">
              📋 复制全文
            </button>
          </div>
          <div class="modal-body">
            <div v-if="cellDetailModal.isNull" class="null-cell-notice">
              当前单元格为 <b>NULL</b> 空值。若要录入数据，请在下方点击「设为空文本」或直接输入。
            </div>
            <textarea
              v-model="cellDetailModal.val"
              class="cell-detail-textarea"
              :class="{ 'is-null-area': cellDetailModal.isNull }"
              placeholder="请输入单元格内容..."
              @input="onCellDetailInput"
            ></textarea>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="cellDetailModal.visible = false">取消</button>
            <button class="tb-btn primary" @click="applyCellDetailModal">应用更改</button>
          </div>
        </div>
      </div>

      <!-- MySQL 字段常用类型自动补全列表 -->
      <datalist id="mysql-data-types-list">
        <option v-for="t in MYSQL_DATA_TYPES" :key="t" :value="t" />
      </datalist>
    </div>
  </ToolLayout>
</template>

<style>
/* 数据库管理与调试器样式表 (完美适配浅色与暗黑主题) */
.db-client-root {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  overflow: hidden;
}
.db-client-root .tool-body {
  padding: 0;
  overflow: hidden;
  gap: 0;
  flex: 1;
  min-height: 0;
  height: 100%;
}

.db-client-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  overflow: hidden;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #1e293b);
}

/* 侧边栏顶部快捷操作条 */
.sidebar-top-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
  background: var(--bg-secondary, #f8fafc);
}
.sidebar-new-btn {
  flex: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  padding: 6px 8px;
  font-size: 12px;
  font-weight: 500;
  border-radius: 6px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #1e293b);
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}
.sidebar-new-btn:hover {
  border-color: #3b82f6;
  color: #2563eb;
  background: var(--bg-hover, #f1f5f9);
}
.sidebar-new-btn.primary {
  background: #2563eb;
  color: #ffffff;
  border-color: #1d4ed8;
}
.sidebar-new-btn.primary:hover {
  background: #1d4ed8;
  border-color: #1e40af;
  color: #ffffff;
}
.sidebar-new-btn.secondary {
  background: var(--bg-primary, #ffffff);
  border-color: var(--border-color, #cbd5e1);
}
.sidebar-new-btn .btn-ico {
  font-size: 12px;
}

/* 按钮规范 */
.tb-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 500;
  border-radius: 6px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #334155);
  cursor: pointer;
  transition: all 0.15s ease;
}
.tb-btn:hover:not(:disabled) {
  background: var(--bg-hover, #f1f5f9);
  border-color: #94a3b8;
}
.tb-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.tb-btn.primary {
  background: #2563eb;
  color: #ffffff;
  border-color: #1d4ed8;
}
.tb-btn.primary:hover:not(:disabled) {
  background: #1d4ed8;
  color: #ffffff;
}
.tb-btn.secondary {
  background: #0284c7;
  color: #ffffff;
  border-color: #0369a1;
}
.tb-btn.secondary:hover:not(:disabled) {
  background: #0369a1;
  color: #ffffff;
  border-color: #075985;
}
.tb-btn.danger {
  background: #dc2626;
  color: #ffffff;
  border-color: #b91c1c;
}
.tb-btn.danger:hover:not(:disabled) {
  background: #b91c1c;
  color: #ffffff;
  border-color: #991c1c;
}
.tb-btn.success,
.tb-btn.commit-btn {
  background: #16a34a;
  color: #ffffff;
  border-color: #15803d;
  font-weight: 600;
  box-shadow: 0 1px 2px rgba(22, 163, 74, 0.2);
}
.tb-btn.success:hover:not(:disabled),
.tb-btn.commit-btn:hover:not(:disabled) {
  background: #15803d;
  color: #ffffff;
}
.tb-btn.rollback-btn {
  background: #f1f5f9;
  color: #475569;
  border-color: #cbd5e1;
}
.tb-btn.rollback-btn:hover:not(:disabled) {
  background: #fee2e2;
  color: #dc2626;
  border-color: #fca5a5;
}
.tb-btn.small {
  padding: 3px 8px;
  font-size: 11px;
}
.tb-btn svg {
  width: 14px;
  height: 14px;
}

/* 主工作区分割 */
.db-body {
  display: flex;
  flex: 1;
  min-height: 0;
}

/* 左侧库表树 */
.db-sidebar {
  width: 280px;
  min-width: 240px;
  max-width: 380px;
  background: var(--bg-secondary, #f8fafc);
  border-right: 1px solid var(--border-color, #e2e8f0);
  display: flex;
  flex-direction: column;
}

.sidebar-search {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
  display: flex;
  align-items: center;
  position: relative;
}
.sidebar-search .search-icon {
  width: 14px;
  height: 14px;
  color: #94a3b8;
  position: absolute;
  left: 18px;
}
.tree-search-input {
  width: 100%;
  padding: 5px 8px 5px 28px;
  font-size: 12px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #334155);
  outline: none;
}
.tree-search-input:focus {
  border-color: #3b82f6;
}

.sidebar-tree {
  flex: 1;
  overflow-y: auto;
  padding: 6px 0;
}

.conn-node-wrap {
  margin: 5px 6px 8px 6px;
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 8px;
  background: var(--bg-primary, #ffffff);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.03);
  transition: all 0.2s ease;
  overflow: hidden;
}
.conn-node-wrap:hover {
  border-color: #cbd5e1;
}
.conn-node-wrap.is-expanded {
  border-color: #93c5fd;
  box-shadow: 0 2px 8px rgba(37, 99, 235, 0.08);
}

.conn-node {
  display: flex;
  align-items: center;
  padding: 7px 10px;
  font-size: 12px;
  cursor: pointer;
  user-select: none;
  border-left: 3px solid transparent;
  transition: background 0.15s ease;
}
.conn-node:hover {
  background: var(--bg-hover, #f1f5f9);
}
.conn-node-wrap.is-expanded > .conn-node {
  border-bottom: 1px solid var(--border-color, #e2e8f0);
  background: var(--bg-secondary, #f8fafc);
  font-weight: 600;
}
.conn-node.connected {
  border-left-color: #10b981;
}
.conn-node.active {
  background: rgba(59, 130, 246, 0.08);
}

.expand-arrow {
  font-size: 9px;
  color: #94a3b8;
  width: 14px;
  transition: transform 0.2s ease;
  display: inline-block;
}
.expand-arrow.open {
  transform: rotate(90deg);
}

.conn-icon {
  margin-right: 6px;
  font-size: 13px;
}

.conn-name {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-weight: 500;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #cbd5e1;
  margin-left: 6px;
}
.status-dot.online {
  background: #10b981;
}
.status-dot.busy {
  background: #f59e0b;
  animation: pulse 1s infinite;
}

.conn-hover-actions {
  display: none;
  gap: 2px;
}
.conn-node:hover .conn-hover-actions {
  display: flex;
}

.conn-error-badge {
  margin: 2px 8px 4px 18px;
  padding: 4px 8px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  border-radius: 4px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.conn-error-text {
  font-size: 11px;
  color: #dc2626;
  line-height: 1.3;
  word-break: break-all;
}
.conn-fix-btn {
  align-self: flex-start;
  padding: 2px 6px;
  font-size: 10px;
  background: #ffffff;
  color: #b91c1c;
  border: 1px solid #fca5a5;
  border-radius: 3px;
  cursor: pointer;
}
.conn-fix-btn:hover {
  background: #fee2e2;
}

html[data-theme="dark"] .conn-error-badge {
  background: #450a0a !important;
  border-color: #991b1b !important;
}
html[data-theme="dark"] .conn-error-text {
  color: #fca5a5 !important;
}
html[data-theme="dark"] .conn-fix-btn {
  background: #7f1d1d !important;
  color: #fecaca !important;
  border-color: #b91c1c !important;
}
html[data-theme="dark"] .conn-fix-btn:hover {
  background: #991b1b !important;
}

.tiny-icon-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 11px;
  padding: 2px 4px;
  border-radius: 3px;
  opacity: 0.7;
}
.tiny-icon-btn:hover {
  opacity: 1;
  background: rgba(0, 0, 0, 0.06);
}

.conn-children {
  padding: 4px 6px 6px 8px;
  background: rgba(248, 250, 252, 0.6);
}

.database-node-wrap {
  margin: 4px 0 6px 0;
  border-radius: 6px;
  border: 1px solid transparent;
  transition: all 0.2s ease;
}
.database-node-wrap.is-expanded {
  background: rgba(2, 132, 199, 0.035);
  border: 1px solid rgba(2, 132, 199, 0.18);
  padding-bottom: 4px;
}

.db-node {
  display: flex;
  align-items: center;
  padding: 5px 8px;
  font-size: 12px;
  cursor: pointer;
  border-radius: 5px;
  margin: 1px 2px;
  transition: all 0.15s ease;
}
.db-node:hover {
  background: var(--bg-hover, #f1f5f9);
}
.db-icon {
  margin-right: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.db-svg-icon {
  width: 14px;
  height: 14px;
  color: #0284c7;
  flex-shrink: 0;
}
.db-svg-icon.mini {
  width: 13px;
  height: 13px;
}
.db-title {
  flex: 1;
  font-weight: 500;
  color: #475569;
}
.database-node-wrap.is-expanded > .db-node {
  background: rgba(2, 132, 199, 0.08);
  color: #0369a1;
  font-weight: 600;
  border-bottom: 1px dashed rgba(2, 132, 199, 0.18);
  border-bottom-left-radius: 0;
  border-bottom-right-radius: 0;
}
.db-node.active {
  background: rgba(2, 132, 199, 0.14);
  color: #0284c7;
}

.tables-list {
  padding-left: 8px;
  margin-left: 10px;
  margin-top: 4px;
  border-left: 2px dashed rgba(2, 132, 199, 0.22);
}

.table-item {
  position: relative;
  display: flex;
  align-items: center;
  padding: 5px 8px;
  font-size: 12px;
  cursor: pointer;
  border-radius: 5px;
  margin: 2px 2px;
  border-left: 3px solid transparent;
  color: var(--text-primary, #334155);
  transition: all 0.15s ease;
}
.table-item:hover {
  background: var(--bg-hover, #e2e8f0);
}
.table-item.active {
  background: #eff6ff !important;
  border-left: 3px solid #2563eb !important;
  color: #1d4ed8 !important;
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(37, 99, 235, 0.08);
}
.table-item.active .tbl-name {
  color: #1d4ed8;
  font-weight: 600;
}
.table-item.active .table-svg-icon {
  color: #2563eb;
  stroke-width: 2.2;
}

.active-table-badge {
  font-size: 10px;
  font-weight: 600;
  color: #2563eb;
  background: #dbeafe;
  padding: 1px 5px;
  border-radius: 10px;
  margin-right: 4px;
  flex-shrink: 0;
  border: 1px solid rgba(37, 99, 235, 0.2);
}
.tbl-icon {
  margin-right: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.table-svg-icon {
  width: 14px;
  height: 14px;
  color: #2563eb;
  flex-shrink: 0;
}
.table-svg-icon.mini {
  width: 13px;
  height: 13px;
}
.view-svg-icon {
  width: 14px;
  height: 14px;
  color: #8b5cf6;
  flex-shrink: 0;
}
.menu-table-icon {
  display: inline-flex;
  align-items: center;
  margin-right: 4px;
}
.menu-table-icon .table-svg-icon {
  width: 12px;
  height: 12px;
  color: #3b82f6;
}
.tbl-name {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tbl-badge {
  font-size: 10px;
  color: #94a3b8;
  margin-right: 6px;
}
.table-actions {
  display: none;
}
.table-item:hover .table-actions {
  display: flex;
}
.tiny-btn {
  font-size: 10px;
  padding: 1px 6px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #334155);
  border-radius: 3px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.tiny-btn:hover {
  background: #2563eb;
  color: #ffffff;
  border-color: #1d4ed8;
}

.empty-tree, .empty-hint {
  padding: 12px;
  font-size: 11px;
  color: #94a3b8;
  text-align: center;
}

/* 右侧主工作区 */
.db-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--bg-primary, #ffffff);
}

/* 标签页栏 */
.tabs-header {
  display: flex;
  background: var(--bg-secondary, #f8fafc);
  border-bottom: 1px solid var(--border-color, #e2e8f0);
  overflow-x: auto;
  min-height: 36px;
}
.tabs-list {
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 4px 8px 0 8px;
}
.tab-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  font-size: 12px;
  background: var(--bg-hover, #e2e8f0);
  border: 1px solid var(--border-color, #cbd5e1);
  border-bottom: none;
  border-radius: 6px 6px 0 0;
  cursor: pointer;
  user-select: none;
  color: #64748b;
  max-width: 200px;
}
.tab-item.active {
  background: var(--bg-primary, #ffffff);
  color: #1e293b;
  font-weight: 500;
  border-bottom: 1px solid transparent;
}
.tab-title {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.tab-close-btn {
  background: transparent;
  border: none;
  font-size: 11px;
  color: #94a3b8;
  cursor: pointer;
  border-radius: 50%;
  width: 14px;
  height: 14px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.tab-close-btn:hover {
  background: #cbd5e1;
  color: #0f172a;
}

.tabs-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.tab-pane {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  overflow: hidden;
}

/* 欢迎空状态 */
.empty-workspace {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #94a3b8;
  text-align: center;
  padding: 24px;
}
.empty-workspace .empty-icon {
  font-size: 48px;
  margin-bottom: 12px;
}

/* 面板顶部工具栏 */
.pane-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  background: var(--bg-secondary, #f8fafc);
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.tool-group {
  display: flex;
  align-items: center;
  gap: 6px;
}
.ml-auto {
  margin-left: auto;
}
.filter-box {
  display: flex;
  align-items: center;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 4px;
  background: var(--bg-primary, #ffffff);
  padding: 2px 4px;
  gap: 4px;
}
.filter-label {
  font-size: 11px;
  font-weight: 700;
  color: #64748b;
  padding: 0 4px;
}
.filter-input {
  border: none;
  outline: none;
  font-size: 12px;
  background: transparent;
  color: var(--text-primary, #334155);
  width: 240px;
}

/* ============================================================
   可视化 WHERE 筛选器 (对标 Navicat/DBeaver)
   ============================================================ */
.filter-popover-anchor {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
}

.where-filter-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
  user-select: none;
}
.where-filter-trigger:hover {
  background: var(--bg-hover, #f1f5f9);
  border-color: #93c5fd;
}
.where-filter-trigger.is-active {
  border-color: #3b82f6;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.15);
}
.where-filter-trigger.is-filtered {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.08);
}
.funnel-svg-icon {
  width: 14px;
  height: 14px;
  color: #2563eb;
}
.where-text {
  font-weight: 700;
  font-size: 12px;
  color: #2563eb;
  letter-spacing: 0.5px;
}
.filter-count-badge {
  background: #2563eb;
  color: #ffffff;
  font-size: 10px;
  font-weight: 600;
  border-radius: 10px;
  padding: 0 5px;
  height: 16px;
  line-height: 16px;
}

.active-filter-summary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  background: rgba(59, 130, 246, 0.08);
  border: 1px solid rgba(59, 130, 246, 0.25);
  border-radius: 4px;
  font-size: 11px;
  color: #1d4ed8;
  max-width: 240px;
}
.summary-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.summary-clear-btn {
  background: transparent;
  border: none;
  font-size: 10px;
  color: #64748b;
  cursor: pointer;
  padding: 0 2px;
  border-radius: 2px;
}
.summary-clear-btn:hover {
  background: #fee2e2;
  color: #dc2626;
}

/* 浮动筛选面板卡片 */
.filter-popover-card {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  z-index: 1000;
  min-width: 520px;
  max-width: 700px;
  background: #ffffff;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 8px;
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.14), 0 8px 10px -6px rgba(0, 0, 0, 0.08);
  padding: 12px 14px;
  animation: popoverFadeIn 0.15s ease-out;
}
@keyframes popoverFadeIn {
  from { opacity: 0; transform: translateY(-4px); }
  to { opacity: 1; transform: translateY(0); }
}

.filter-popover-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.popover-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #1e293b;
}
.popover-clear-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: transparent;
  border: none;
  font-size: 12px;
  color: #64748b;
  cursor: pointer;
  padding: 3px 6px;
  border-radius: 4px;
  transition: all 0.15s ease;
}
.popover-clear-btn:hover {
  background: #f1f5f9;
  color: #dc2626;
}
.trash-emoji {
  font-size: 13px;
}

.filter-rules-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 280px;
  overflow-y: auto;
  padding-right: 2px;
}
.filter-rule-row {
  display: flex;
  align-items: center;
  gap: 8px;
  transition: opacity 0.15s ease;
}
.filter-rule-row.is-disabled {
  opacity: 0.55;
}
.popover-select {
  padding: 5px 8px;
  font-size: 12px;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 6px;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #1e293b);
  outline: none;
  cursor: pointer;
}
.popover-select:focus {
  border-color: #3b82f6;
}
.field-select {
  min-width: 105px;
  max-width: 140px;
}
.op-select {
  min-width: 85px;
}

.input-val-wrap {
  flex: 1;
  min-width: 140px;
}
.input-val-wrap.has-between {
  min-width: 260px;
}
.date-range-wrap,
.text-range-wrap {
  display: flex;
  align-items: center;
  gap: 4px;
  width: 100%;
}
.range-sep {
  font-size: 11px;
  color: #64748b;
  flex-shrink: 0;
  user-select: none;
}
.popover-input.val-input {
  width: 100%;
  padding: 5px 8px;
  font-size: 12px;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 6px;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #1e293b);
  outline: none;
  box-sizing: border-box;
  transition: border-color 0.15s ease;
}
.popover-input.val-input:focus {
  border-color: #3b82f6;
}
.popover-input.val-input:disabled {
  background: #f1f5f9;
  color: #94a3b8;
  cursor: not-allowed;
}
.popover-input.val-input.date-input {
  font-family: inherit;
  font-size: 11.5px;
  padding: 4px 6px;
}
.popover-input.val-input.text-range-input {
  flex: 1;
}

/* 日期与文本组件切换胶囊按钮 */
.rule-type-toggle-group {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}
.rule-capsule-btn {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 3px 7px;
  border-radius: 12px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: #f8fafc;
  font-size: 11px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.15s ease;
  user-select: none;
  white-space: nowrap;
  line-height: 1.2;
}
.rule-capsule-btn:hover {
  border-color: #93c5fd;
  color: #1e293b;
  background: #eff6ff;
}
.rule-capsule-btn.is-active {
  background: #eff6ff;
  border-color: #3b82f6;
  color: #2563eb;
  font-weight: 500;
}
.rule-capsule-btn.is-time-col:not(.is-active) {
  border-color: #93c5fd;
  color: #3b82f6;
  background: #f0f7ff;
}
.rule-capsule-btn.precision-btn {
  padding: 2px 6px;
  font-size: 10.5px;
  background: #f1f5f9;
  color: #475569;
  border-radius: 10px;
}
.rule-capsule-btn.precision-btn:hover {
  background: #e2e8f0;
  color: #0f172a;
}
.capsule-icon {
  font-size: 11px;
}
.capsule-label {
  font-size: 11px;
}

.row-action-icon-btn {
  width: 26px;
  height: 26px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: none;
  cursor: pointer;
  border-radius: 4px;
  color: #64748b;
  transition: all 0.15s ease;
  flex-shrink: 0;
}
.row-action-icon-btn:hover {
  background: #f1f5f9;
  color: #1e293b;
}
.row-action-icon-btn.del-btn:hover {
  background: #fee2e2;
  color: #dc2626;
}
.eye-svg,
.eye-off-svg {
  width: 16px;
  height: 16px;
  display: block;
  stroke: currentColor;
  stroke-width: 2;
  flex-shrink: 0;
}
.eye-svg {
  color: #334155;
}
.row-action-icon-btn:hover .eye-svg {
  color: #2563eb;
}
.eye-off-svg {
  color: #94a3b8;
}
.row-action-icon-btn:hover .eye-off-svg {
  color: #3b82f6;
}
.trash-svg {
  flex-shrink: 0;
  stroke: currentColor;
}

/* 底部操作区 */
.filter-popover-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 14px;
  padding-top: 10px;
  border-top: 1px solid var(--border-color, #f1f5f9);
}
.footer-btn.add-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 500;
  color: #1e293b;
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 4px 6px;
  border-radius: 4px;
  transition: all 0.15s ease;
}
.footer-btn.add-btn:hover {
  background: #f1f5f9;
  color: #2563eb;
}
.footer-right-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}
.footer-btn.reset-btn {
  background: transparent;
  border: none;
  font-size: 12px;
  color: #64748b;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.15s ease;
}
.footer-btn.reset-btn:hover {
  background: #f1f5f9;
  color: #1e293b;
}
.footer-btn.apply-btn {
  background: #0f172a;
  color: #ffffff;
  font-size: 12px;
  font-weight: 500;
  padding: 5px 14px;
  border-radius: 6px;
  border: none;
  cursor: pointer;
  transition: background 0.15s ease;
}
.footer-btn.apply-btn:hover {
  background: #334155;
}

/* 暗黑模式下的筛选浮层样式适配 */
html[data-theme="dark"] .where-filter-trigger {
  background: #1e293b !important;
  border-color: #334155 !important;
}
html[data-theme="dark"] .where-filter-trigger:hover {
  background: #334155 !important;
}
html[data-theme="dark"] .where-filter-trigger.is-active {
  border-color: #3b82f6 !important;
}
html[data-theme="dark"] .where-filter-trigger.is-filtered {
  background: rgba(59, 130, 246, 0.2) !important;
  border-color: #3b82f6 !important;
}
html[data-theme="dark"] .filter-popover-card {
  background: #1e293b !important;
  border-color: #334155 !important;
  box-shadow: 0 14px 30px rgba(0, 0, 0, 0.6) !important;
}
html[data-theme="dark"] .popover-title {
  color: #f1f5f9 !important;
}
html[data-theme="dark"] .popover-clear-btn {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .popover-clear-btn:hover {
  background: #334155 !important;
  color: #f87171 !important;
}
html[data-theme="dark"] .popover-select,
html[data-theme="dark"] .popover-input.val-input {
  background: #0f172a !important;
  border-color: #334155 !important;
  color: #e2e8f0 !important;
}
html[data-theme="dark"] .popover-input.val-input:disabled {
  background: #1e293b !important;
  color: #64748b !important;
}
html[data-theme="dark"] .eye-svg {
  color: #e2e8f0 !important;
}
html[data-theme="dark"] .row-action-icon-btn:hover {
  background: #334155 !important;
}
html[data-theme="dark"] .filter-popover-footer {
  border-top-color: #334155 !important;
}
html[data-theme="dark"] .footer-btn.add-btn {
  color: #e2e8f0 !important;
}
html[data-theme="dark"] .footer-btn.add-btn:hover {
  background: #334155 !important;
  color: #60a5fa !important;
}
html[data-theme="dark"] .footer-btn.reset-btn {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .footer-btn.reset-btn:hover {
  background: #334155 !important;
  color: #f1f5f9 !important;
}
html[data-theme="dark"] .footer-btn.apply-btn {
  background: #2563eb !important;
  color: #ffffff !important;
}
html[data-theme="dark"] .footer-btn.apply-btn:hover {
  background: #1d4ed8 !important;
}

/* 暗黑模式胶囊与日期输入微调 */
html[data-theme="dark"] .rule-capsule-btn {
  background: #0f172a !important;
  border-color: #334155 !important;
  color: #94a3b8 !important;
}
html[data-theme="dark"] .rule-capsule-btn:hover {
  border-color: #60a5fa !important;
  color: #e2e8f0 !important;
  background: #1e293b !important;
}
html[data-theme="dark"] .rule-capsule-btn.is-active {
  background: rgba(59, 130, 246, 0.18) !important;
  border-color: #3b82f6 !important;
  color: #60a5fa !important;
}
html[data-theme="dark"] .rule-capsule-btn.precision-btn {
  background: #1e293b !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .range-sep {
  color: #94a3b8 !important;
}
html[data-theme="dark"] input[type="datetime-local"]::-webkit-calendar-picker-indicator,
html[data-theme="dark"] input[type="date"]::-webkit-calendar-picker-indicator {
  filter: invert(0.85);
  cursor: pointer;
}

/* 数据网格 Table */
.data-grid-wrap {
  flex: 1;
  overflow: auto;
  position: relative;
}
.db-data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  font-family: inherit;
}
.db-data-table th, .db-data-table td {
  padding: 6px 10px;
  border: 1px solid var(--border-color, #e2e8f0);
  text-align: left;
  white-space: nowrap;
}
.db-data-table thead {
  position: sticky;
  top: 0;
  background: var(--bg-secondary, #f1f5f9);
  z-index: 10;
}
.col-header {
  cursor: pointer;
  user-select: none;
}
.col-header:hover {
  background: #e2e8f0;
}
.col-checkbox {
  width: 32px;
  text-align: center;
}
.pk-badge {
  font-size: 11px;
  margin-right: 2px;
}
.sort-icon {
  font-size: 10px;
  margin-left: 4px;
  color: #3b82f6;
}

.db-data-table tbody tr:hover {
  background: var(--bg-hover, #f8fafc);
}
.db-data-table tbody tr.selected {
  background: rgba(59, 130, 246, 0.12) !important;
}
.db-data-table tbody tr.has-dirty-cells {
  background: rgba(59, 130, 246, 0.04);
}
.cell-val {
  cursor: cell;
  position: relative;
  user-select: text;
}
.cell-val.is-dirty {
  background-color: rgba(59, 130, 246, 0.09) !important;
  box-shadow: inset 0 0 0 1px #3b82f6;
}
.dirty-marker {
  position: absolute;
  top: 0;
  right: 0;
  width: 0;
  height: 0;
  border-top: 6px solid #e11d48;
  border-left: 6px solid transparent;
  pointer-events: none;
}
.inline-cell-input {
  width: 100%;
  box-sizing: border-box;
  padding: 3px 6px;
  font-size: 12px;
  font-family: inherit;
  border: 1.5px solid #3b82f6;
  border-radius: 4px;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #0f172a);
  outline: none;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2);
}

/* 草稿新增行样式 */
.draft-new-row {
  background-color: rgba(34, 197, 94, 0.07) !important;
}
.draft-new-row:hover {
  background-color: rgba(34, 197, 94, 0.12) !important;
}
.draft-lead-col {
  text-align: center;
}
.del-draft-btn {
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 3px;
  font-size: 11px;
  color: #ef4444;
  background: transparent;
  border: none;
  cursor: pointer;
  transition: all 0.15s ease;
}
.del-draft-btn:hover {
  background: #fee2e2;
  color: #dc2626;
}
.draft-cell-input {
  width: 100%;
  box-sizing: border-box;
  padding: 3px 6px;
  font-size: 12px;
  font-family: inherit;
  border: 1px dashed #86efac;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.95);
  color: #0f172a;
  outline: none;
  transition: all 0.15s ease;
}
.draft-cell-input:focus {
  border: 1.5px solid #16a34a;
  background: #ffffff;
  box-shadow: 0 0 0 2px rgba(34, 197, 94, 0.2);
}
.null-tag {
  color: #94a3b8;
  font-style: italic;
  font-size: 11px;
}
.empty-td {
  text-align: center;
  padding: 24px;
  color: #94a3b8;
}
.loading-td {
  text-align: center;
  padding: 28px;
  color: #3b82f6;
  font-weight: 500;
  font-size: 13px;
}

/* 分页底栏 */
.pane-pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  background: var(--bg-secondary, #f8fafc);
  border-top: 1px solid var(--border-color, #e2e8f0);
  font-size: 12px;
}
.page-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}
.page-select {
  padding: 2px 6px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  font-size: 12px;
}
.page-nav-btn {
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  cursor: pointer;
  font-size: 12px;
}
.page-nav-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 表结构 Pane */
.schema-container {
  padding: 16px;
  overflow-y: auto;
  height: 100%;
}
.schema-section {
  margin-bottom: 24px;
}
.section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 8px;
  color: #334155;
}
.schema-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.schema-table th, .schema-table td {
  padding: 6px 10px;
  border: 1px solid var(--border-color, #e2e8f0);
}
.schema-table th {
  background: var(--bg-secondary, #f1f5f9);
}
.badge-pk {
  background: #fef08a;
  color: #854d0e;
  padding: 1px 4px;
  border-radius: 3px;
  font-size: 10px;
  font-weight: 600;
}
.ddl-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.ddl-block {
  background: var(--bg-secondary, #f8fafc);
  color: var(--text-primary, #0f172a);
  border: 1px solid var(--border-color, #e2e8f0);
  padding: 14px;
  border-radius: 6px;
  font-family: Consolas, Monaco, monospace;
  font-size: 12px;
  line-height: 1.5;
  overflow-x: auto;
}

/* 数据库概览样式 */
.db-overview-pane {
  display: flex;
  flex-direction: column;
}
.db-meta-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
}
.db-meta-count {
  font-size: 11px;
  color: #64748b;
  font-weight: normal;
  margin-left: 4px;
}
.tbl-overview-name {
  cursor: pointer;
  color: #2563eb;
  user-select: none;
}
.tbl-overview-name:hover .tbl-link-name {
  text-decoration: underline;
}
.tbl-comment-cell {
  color: #64748b;
  max-width: 220px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.collation-tag {
  font-size: 11px;
  color: #64748b;
}
.overview-row:hover {
  background: var(--bg-hover, #f8fafc);
}

/* SQL 查询控制台 */
.sql-console-pane {
  display: flex;
  flex-direction: column;
}
.console-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: var(--bg-secondary, #f8fafc);
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.sql-templates {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: 12px;
}
.tpl-label {
  font-size: 11px;
  color: #64748b;
}

.sql-editor-wrap {
  height: 180px;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.sql-textarea {
  width: 100%;
  height: 100%;
  border: none;
  outline: none;
  padding: 10px 14px;
  font-family: Consolas, Monaco, monospace;
  font-size: 13px;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #1e293b);
  resize: none;
}

.console-result-wrap {
  flex: 1;
  overflow: auto;
  display: flex;
  flex-direction: column;
}
.result-box {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.result-error {
  padding: 12px 16px;
  background: #fef2f2;
  color: #b91c1c;
  font-size: 13px;
}
.result-summary {
  padding: 12px 16px;
  background: #f0fdf4;
  color: #15803d;
  font-size: 13px;
}
.result-table-wrap {
  flex: 1;
  overflow: auto;
}
.result-stat-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  background: var(--bg-secondary, #f1f5f9);
  font-size: 11px;
  color: #64748b;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.result-stat-actions,
.sql-export-group {
  display: flex;
  align-items: center;
  gap: 8px;
}
.console-idle-tip {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #94a3b8;
  font-size: 12px;
}

/* 模态框通用 */
.db-modal-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(2px);
}
.db-modal-card {
  background: var(--bg-primary, #ffffff);
  border-radius: 8px;
  width: 520px;
  max-width: 90vw;
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.2);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.db-modal-card.small {
  width: 380px;
}
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.modal-header h3, .modal-header h4 {
  font-size: 14px;
  font-weight: 600;
}
.modal-close {
  background: transparent;
  border: none;
  font-size: 14px;
  cursor: pointer;
  color: #94a3b8;
}
.modal-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.modal-body.scrollable {
  max-height: 400px;
  overflow-y: auto;
}
.modal-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  padding: 12px 16px;
  background: var(--bg-secondary, #f8fafc);
  border-top: 1px solid var(--border-color, #e2e8f0);
}

.form-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.form-row label {
  font-size: 12px;
  font-weight: 500;
  color: #475569;
}
.form-row-grid {
  display: flex;
  gap: 12px;
}
.form-col {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.form-col label {
  font-size: 12px;
  font-weight: 500;
  color: #475569;
}
.type-switch {
  display: flex;
  gap: 8px;
}
.type-btn {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 6px;
  background: var(--bg-primary, #ffffff);
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
}
.type-btn.active {
  border-color: #3b82f6;
  background: #eff6ff;
  color: #1d4ed8;
}
.db-input, .db-textarea {
  width: 100%;
  padding: 6px 10px;
  font-size: 12px;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 4px;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #1e293b);
  outline: none;
}
.db-input:focus, .db-textarea:focus {
  border-color: #3b82f6;
}
.form-tip {
  font-size: 11px;
  color: #94a3b8;
}

/* ============================================================
   暗黑主题深度覆盖 (依托 html[data-theme="dark"])
   ============================================================ */
html[data-theme="dark"] .db-client-root {
  background: #0f172a !important;
  color: #e2e8f0 !important;
}

html[data-theme="dark"] .db-topbar,
html[data-theme="dark"] .db-sidebar,
html[data-theme="dark"] .tabs-header,
html[data-theme="dark"] .pane-toolbar,
html[data-theme="dark"] .pane-pagination,
html[data-theme="dark"] .console-toolbar,
html[data-theme="dark"] .modal-footer,
html[data-theme="dark"] .result-stat-bar {
  background: #1e293b !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .sidebar-top-bar {
  background: #1e293b !important;
  border-bottom-color: #334155 !important;
}

html[data-theme="dark"] .sidebar-search {
  border-bottom-color: #334155 !important;
}

html[data-theme="dark"] .sidebar-new-btn.secondary {
  background: #0f172a !important;
  border-color: #475569 !important;
  color: #e2e8f0 !important;
}

html[data-theme="dark"] .sidebar-new-btn.secondary:hover {
  background: #1e293b !important;
  border-color: #3b82f6 !important;
  color: #60a5fa !important;
}

html[data-theme="dark"] .sidebar-new-btn.primary {
  background: #2563eb !important;
  border-color: #1d4ed8 !important;
  color: #ffffff !important;
}

html[data-theme="dark"] .sidebar-new-btn.primary:hover {
  background: #1d4ed8 !important;
  border-color: #1e40af !important;
}

html[data-theme="dark"] .db-main,
html[data-theme="dark"] .sql-textarea,
html[data-theme="dark"] .db-modal-card {
  background: #0f172a !important;
  color: #e2e8f0 !important;
}

html[data-theme="dark"] .tb-btn {
  background: #1e293b !important;
  color: #e2e8f0 !important;
  border-color: #475569 !important;
}
html[data-theme="dark"] .tb-btn:hover:not(:disabled) {
  background: #334155 !important;
}
html[data-theme="dark"] .tb-btn.primary {
  background: #2563eb !important;
  border-color: #3b82f6 !important;
  color: #ffffff !important;
}
html[data-theme="dark"] .tb-btn.secondary {
  background: #0284c7 !important;
  color: #ffffff !important;
}
html[data-theme="dark"] .tb-btn.danger {
  background: #dc2626 !important;
  color: #ffffff !important;
}

html[data-theme="dark"] .tree-search-input,
html[data-theme="dark"] .filter-box,
html[data-theme="dark"] .db-input,
html[data-theme="dark"] .db-textarea,
html[data-theme="dark"] .page-select,
html[data-theme="dark"] .page-nav-btn {
  background: #0f172a !important;
  color: #e2e8f0 !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .tab-item {
  background: #1e293b !important;
  border-color: #334155 !important;
  color: #94a3b8 !important;
}
html[data-theme="dark"] .tab-item.active {
  background: #0f172a !important;
  color: #60a5fa !important;
  border-bottom-color: #0f172a !important;
}

html[data-theme="dark"] .db-data-table thead,
html[data-theme="dark"] .schema-table th {
  background: #1e293b !important;
}
html[data-theme="dark"] .db-data-table th,
html[data-theme="dark"] .db-data-table td,
html[data-theme="dark"] .schema-table th,
html[data-theme="dark"] .schema-table td,
html[data-theme="dark"] .sql-editor-wrap {
  border-color: #334155 !important;
}
html[data-theme="dark"] .db-data-table tbody tr:hover {
  background: #1e293b !important;
}
html[data-theme="dark"] .tb-btn.rollback-btn {
  background: #1e293b !important;
  color: #94a3b8 !important;
  border-color: #334155 !important;
}
html[data-theme="dark"] .tb-btn.rollback-btn:hover:not(:disabled) {
  background: #334155 !important;
  color: #f87171 !important;
}
html[data-theme="dark"] .cell-val.is-dirty {
  background-color: rgba(59, 130, 246, 0.22) !important;
  box-shadow: inset 0 0 0 1px #60a5fa;
}
html[data-theme="dark"] .inline-cell-input {
  background: #0f172a !important;
  color: #f1f5f9 !important;
  border-color: #60a5fa !important;
}
html[data-theme="dark"] .draft-new-row {
  background-color: rgba(34, 197, 94, 0.12) !important;
}
html[data-theme="dark"] .draft-new-row:hover {
  background-color: rgba(34, 197, 94, 0.18) !important;
}
html[data-theme="dark"] .draft-cell-input {
  background: #0f172a !important;
  color: #f1f5f9 !important;
  border-color: #065f46 !important;
}
html[data-theme="dark"] .draft-cell-input:focus {
  border-color: #34d399 !important;
  box-shadow: 0 0 0 2px rgba(52, 211, 153, 0.25) !important;
}
html[data-theme="dark"] .del-draft-btn:hover {
  background: #7f1d1d !important;
  color: #fca5a5 !important;
}

html[data-theme="dark"] .type-btn {
  background: #1e293b !important;
  border-color: #334155 !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .type-btn.active {
  background: #1e3a8a !important;
  border-color: #3b82f6 !important;
  color: #93c5fd !important;
}

html[data-theme="dark"] .conn-node:hover,
html[data-theme="dark"] .db-node:hover,
html[data-theme="dark"] .table-item:hover {
  background: #334155 !important;
}
html[data-theme="dark"] .conn-node.active {
  background: rgba(59, 130, 246, 0.2) !important;
}

html[data-theme="dark"] .table-item {
  color: #f1f5f9 !important;
}
html[data-theme="dark"] .tbl-name {
  color: #f8fafc !important;
  font-weight: 500;
}
html[data-theme="dark"] .tbl-badge {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .conn-name {
  color: #f8fafc !important;
}
html[data-theme="dark"] .db-title {
  color: #e2e8f0 !important;
}

html[data-theme="dark"] .tiny-btn {
  background: #1e293b !important;
  color: #e2e8f0 !important;
  border-color: #475569 !important;
}
html[data-theme="dark"] .tiny-btn:hover {
  background: #2563eb !important;
  color: #ffffff !important;
  border-color: #3b82f6 !important;
}

html[data-theme="dark"] .ddl-block {
  background: #0b1120 !important;
  color: #93c5fd !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .section-title,
html[data-theme="dark"] .form-row label,
html[data-theme="dark"] .form-col label {
  color: #cbd5e1 !important;
}

html[data-theme="dark"] .result-error {
  background: #450a0a !important;
  color: #fca5a5 !important;
}
html[data-theme="dark"] .result-summary {
  background: #052e16 !important;
  color: #86efac !important;
}

html[data-theme="dark"] .db-meta-badge {
  background: #0f172a !important;
  border-color: #334155 !important;
  color: #f1f5f9 !important;
}
html[data-theme="dark"] .db-meta-count {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .tbl-overview-name {
  color: #60a5fa !important;
}
html[data-theme="dark"] .tbl-comment-cell,
html[data-theme="dark"] .collation-tag {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .overview-row:hover {
  background: #1e293b !important;
}

/* ============================================================
   表级右键上下文菜单样式与暗黑主题
   ============================================================ */
.db-context-menu {
  position: fixed;
  z-index: 999999;
  min-width: 175px;
  background: #ffffff;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 8px;
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.16), 0 8px 10px -6px rgba(0, 0, 0, 0.1);
  padding: 5px;
  font-size: 13px;
  user-select: none;
  pointer-events: auto;
}
.menu-header {
  padding: 5px 8px 4px 8px;
  font-size: 11px;
  font-weight: 600;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.menu-table-name {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.menu-divider {
  height: 1px;
  background: var(--border-color, #e2e8f0);
  margin: 4px 0;
}
.context-menu-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border: none;
  background: transparent;
  border-radius: 6px;
  cursor: pointer;
  text-align: left;
  font-size: 12.5px;
  color: #1e293b;
  transition: all 0.15s ease;
}
.context-menu-item:hover {
  background: #f1f5f9;
  color: #0f172a;
}
.context-menu-item.warning:hover {
  background: #fef3c7;
  color: #b45309;
}
.context-menu-item.danger:hover {
  background: #fee2e2;
  color: #dc2626;
}
.menu-icon {
  font-size: 13px;
  flex-shrink: 0;
}
.menu-text {
  flex: 1;
}

.checkbox-row {
  margin-top: 10px;
  padding: 8px 10px;
  background: var(--bg-secondary, #f8fafc);
  border-radius: 6px;
  border: 1px solid var(--border-color, #e2e8f0);
}
.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
  color: var(--text-primary, #1e293b);
}
.checkbox-label input {
  cursor: pointer;
}
.sub-tip {
  display: block;
  font-size: 11px;
  color: #94a3b8;
  margin-top: 4px;
  margin-left: 22px;
}

/* 暗黑主题下的右键菜单 */
html[data-theme="dark"] .db-context-menu {
  background: #1e293b !important;
  border-color: #334155 !important;
  box-shadow: 0 12px 30px rgba(0, 0, 0, 0.6) !important;
}
html[data-theme="dark"] .menu-header {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .menu-divider {
  background: #334155 !important;
}
html[data-theme="dark"] .context-menu-item {
  color: #e2e8f0 !important;
}
html[data-theme="dark"] .context-menu-item:hover {
  background: #334155 !important;
  color: #ffffff !important;
}
html[data-theme="dark"] .context-menu-item.warning:hover {
  background: #78350f !important;
  color: #fde68a !important;
}
html[data-theme="dark"] .context-menu-item.danger:hover {
  background: #7f1d1d !important;
  color: #fecaca !important;
}
html[data-theme="dark"] .checkbox-row {
  background: #0f172a !important;
  border-color: #334155 !important;
}
html[data-theme="dark"] .checkbox-label {
  color: #e2e8f0 !important;
}

/* ============================================================
   高颜值清空表与删除表二次确认模态框样式
   ============================================================ */
.alert-modal {
  max-width: 440px !important;
  border-radius: 10px;
}
.warning-header h4 {
  color: #d97706 !important;
  display: flex;
  align-items: center;
  gap: 6px;
}
.danger-header h4 {
  color: #dc2626 !important;
  display: flex;
  align-items: center;
  gap: 6px;
}
.alert-box {
  display: flex;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 8px;
  border: 1px solid transparent;
}
.alert-box.warning-box {
  background: #fffbeb;
  border-color: #fde68a;
}
.alert-box.danger-box {
  background: #fef2f2;
  border-color: #fecaca;
}
.alert-icon {
  font-size: 26px;
  line-height: 1;
  flex-shrink: 0;
}
.alert-content {
  flex: 1;
}
.alert-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #1e293b;
  margin-bottom: 4px;
  line-height: 1.4;
}
.alert-desc {
  font-size: 12px;
  color: #64748b;
  line-height: 1.5;
}
.danger-highlight-tip {
  margin-top: 10px;
  padding: 8px 12px;
  background: #f8fafc;
  border: 1px dashed #cbd5e1;
  border-radius: 6px;
  font-size: 11.5px;
  color: #b45309;
  font-weight: 500;
}
.danger-highlight-tip.critical {
  color: #dc2626;
  border-color: #fca5a5;
  background: #fff5f5;
}
.warning-action-btn {
  background: #d97706 !important;
  border-color: #b45309 !important;
  color: #ffffff !important;
}
.warning-action-btn:hover {
  background: #b45309 !important;
}

/* 暗黑模式下的二次确认模态框覆盖 */
html[data-theme="dark"] .alert-box.warning-box {
  background: #451a03 !important;
  border-color: #78350f !important;
}
html[data-theme="dark"] .alert-box.danger-box {
  background: #450a0a !important;
  border-color: #7f1d1d !important;
}
html[data-theme="dark"] .alert-title {
  color: #f8fafc !important;
}
html[data-theme="dark"] .alert-desc {
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .danger-highlight-tip {
  background: #1e293b !important;
  border-color: #78350f !important;
  color: #fde68a !important;
}
html[data-theme="dark"] .danger-highlight-tip.critical {
  background: #3b0707 !important;
  border-color: #991b1b !important;
  color: #fca5a5 !important;
}
html[data-theme="dark"] .warning-action-btn {
  background: #d97706 !important;
  border-color: #f59e0b !important;
  color: #ffffff !important;
}

html[data-theme="dark"] .db-svg-icon {
  color: #38bdf8 !important;
}
html[data-theme="dark"] .table-svg-icon {
  color: #60a5fa !important;
}
html[data-theme="dark"] .view-svg-icon {
  color: #c084fc !important;
}

/* 复制 INSERT 下拉菜单样式 */
.insert-dropdown-wrap {
  position: relative;
  display: inline-flex;
}

.insert-dropdown-trigger {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.dropdown-caret {
  font-size: 11px;
  line-height: 1;
  opacity: 0.75;
  margin-left: 2px;
}

.insert-dropdown-menu {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 1200;
  min-width: 260px;
  padding: 6px;
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  box-shadow: 0 10px 25px -5px rgba(15, 23, 42, 0.16), 0 8px 10px -6px rgba(15, 23, 42, 0.08);
  display: flex;
  flex-direction: column;
  gap: 3px;
  user-select: none;
}

.insert-dropdown-menu.right-aligned {
  left: auto;
  right: 0;
}

.insert-dropdown-menu .dropdown-item {
  display: flex;
  align-items: center;
  gap: 9px;
  width: 100%;
  padding: 7px 10px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 6px;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.insert-dropdown-menu .dropdown-item:hover {
  background: #f1f5f9;
  border-color: #e2e8f0;
}

.insert-dropdown-menu .item-icon {
  font-size: 15px;
  flex-shrink: 0;
}

.insert-dropdown-menu .item-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.insert-dropdown-menu .item-title {
  font-size: 12.5px;
  font-weight: 600;
  color: #1e293b;
  line-height: 1.3;
}

.insert-dropdown-menu .item-desc {
  font-size: 11px;
  color: #64748b;
  line-height: 1.3;
}

/* 暗黑模式下拉适配 */
html[data-theme="dark"] .insert-dropdown-menu {
  background: #1e293b;
  border-color: #334155;
  box-shadow: 0 12px 28px -4px rgba(0, 0, 0, 0.55), 0 8px 10px -6px rgba(0, 0, 0, 0.4);
}

html[data-theme="dark"] .insert-dropdown-menu .dropdown-item:hover {
  background: #334155;
  border-color: #475569;
}

html[data-theme="dark"] .insert-dropdown-menu .item-title {
  color: #f1f5f9;
}

html[data-theme="dark"] .insert-dropdown-menu .item-desc {
  color: #94a3b8;
}

/* 数据行右键菜单微调与快捷提示 */
.db-row-context-menu {
  min-width: 225px;
}
.menu-shortcut-hint {
  font-size: 11px;
  color: #94a3b8;
  margin-left: auto;
  padding-left: 8px;
  font-family: monospace;
  opacity: 0.85;
}
html[data-theme="dark"] .menu-shortcut-hint {
  color: #64748b;
}

/* ============================================================
   高频增强样式：可拖拽列宽、显示列筛选、SQL 历史抽屉
   ============================================================ */

/* 1. 表头列宽自由拖拽 */
.resizable-th {
  position: relative !important;
  user-select: none;
}
.col-resizer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  width: 6px;
  cursor: col-resize;
  background: transparent;
  z-index: 10;
  transition: background-color 0.15s ease;
}
.col-resizer:hover,
.col-resizer:active {
  background-color: #3b82f6 !important;
}

/* 2. 列显示/隐藏筛选下拉卡片 */
.col-visibility-wrap {
  position: relative;
  display: inline-flex;
}
.col-visibility-popover {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 1200;
  min-width: 240px;
  max-width: 300px;
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  box-shadow: 0 10px 25px -5px rgba(15, 23, 42, 0.16), 0 8px 10px -6px rgba(15, 23, 42, 0.08);
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.col-vis-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 4px 6px 4px;
  border-bottom: 1px solid #f1f5f9;
}
.col-vis-title {
  font-size: 12px;
  font-weight: 600;
  color: #1e293b;
}
.col-vis-quick-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.col-vis-text-btn {
  background: transparent;
  border: none;
  font-size: 11px;
  color: #2563eb;
  cursor: pointer;
  padding: 0;
}
.col-vis-text-btn:hover {
  text-decoration: underline;
}
.col-vis-quick-actions .sep {
  color: #cbd5e1;
  font-size: 11px;
}
.col-vis-search-input {
  width: 100%;
  padding: 4px 8px;
  font-size: 11.5px;
  border: 1px solid #e2e8f0;
  border-radius: 4px;
  outline: none;
  background: #f8fafc;
  color: #1e293b;
}
.col-vis-search-input:focus {
  border-color: #3b82f6;
  background: #ffffff;
}
.col-vis-list {
  max-height: 220px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.col-vis-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  color: #334155;
  transition: background-color 0.15s ease;
}
.col-vis-item:hover {
  background: #f1f5f9;
}
.col-vis-item.is-pk {
  color: #0f172a;
  font-weight: 500;
}
.col-vis-item .pk-icon {
  font-size: 11px;
}
.col-vis-item .col-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 3. SQL 控制台历史记录按钮与徽标 */
.history-count-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 10px;
  font-weight: 600;
  min-width: 16px;
  height: 16px;
  border-radius: 8px;
  padding: 0 4px;
  background: #e2e8f0;
  color: #475569;
  margin-left: 3px;
}
.tb-btn.active {
  background: #eff6ff !important;
  color: #2563eb !important;
  border-color: #93c5fd !important;
}

/* 4. SQL 历史记录抽屉面板 */
.sql-history-drawer-mask {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(2px);
  z-index: 999998;
  display: flex;
  justify-content: flex-end;
  animation: fadeIn 0.15s ease-out;
}
.sql-history-drawer {
  width: 480px;
  max-width: 90vw;
  height: 100%;
  background: #ffffff;
  box-shadow: -4px 0 25px rgba(0, 0, 0, 0.15);
  display: flex;
  flex-direction: column;
  animation: slideLeft 0.2s cubic-bezier(0.16, 1, 0.3, 1);
}
@keyframes slideLeft {
  from { transform: translateX(100%); }
  to { transform: translateX(0); }
}
.drawer-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 18px;
  border-bottom: 1px solid #e2e8f0;
}
.drawer-title {
  font-size: 15px;
  font-weight: 600;
  color: #0f172a;
}
.drawer-subtitle {
  font-size: 11.5px;
  color: #64748b;
  margin-left: 8px;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
}
.drawer-clear-btn {
  background: transparent;
  border: 1px solid #e2e8f0;
  border-radius: 4px;
  font-size: 11.5px;
  color: #64748b;
  padding: 3px 8px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.drawer-clear-btn:hover:not(:disabled) {
  color: #dc2626;
  border-color: #fca5a5;
  background: #fef2f2;
}
.drawer-close-btn {
  background: transparent;
  border: none;
  font-size: 16px;
  color: #94a3b8;
  cursor: pointer;
  padding: 2px 6px;
  border-radius: 4px;
}
.drawer-close-btn:hover {
  color: #0f172a;
  background: #f1f5f9;
}
.drawer-search {
  padding: 10px 18px;
  border-bottom: 1px solid #f1f5f9;
  background: #f8fafc;
}
.history-search-input {
  width: 100%;
  padding: 6px 12px;
  font-size: 12.5px;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  outline: none;
  background: #ffffff;
  color: #1e293b;
}
.history-search-input:focus {
  border-color: #3b82f6;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.15);
}
.drawer-list {
  flex: 1;
  overflow-y: auto;
  padding: 12px 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.history-empty {
  text-align: center;
  color: #94a3b8;
  font-size: 13px;
  padding: 40px 0;
}
.history-item {
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  background: #ffffff;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: all 0.15s ease;
}
.history-item:hover {
  border-color: #cbd5e1;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}
.history-item.is-err {
  border-left: 3px solid #ef4444;
}
.item-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  color: #64748b;
  flex-wrap: wrap;
}
.status-indicator.ok {
  color: #16a34a;
  font-weight: 600;
}
.status-indicator.err {
  color: #dc2626;
  font-weight: 600;
}
.meta-conn {
  background: #f1f5f9;
  padding: 1px 6px;
  border-radius: 4px;
  font-family: monospace;
}
.meta-ms {
  color: #2563eb;
  font-family: monospace;
}
.selection-tag {
  background: #eff6ff;
  color: #2563eb;
  border: 1px solid #bfdbfe;
  padding: 0 4px;
  border-radius: 3px;
  font-size: 10px;
}
.item-sql {
  margin: 0;
  padding: 8px 10px;
  background: #f8fafc;
  color: #0f172a;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  font-family: 'JetBrains Mono', Consolas, Monaco, monospace;
  font-size: 11.5px;
  line-height: 1.45;
  max-height: 140px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
.item-sql code {
  color: #0f172a !important;
  background: transparent !important;
  padding: 0 !important;
  font-size: 11.5px !important;
  font-family: inherit !important;
}
.item-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-top: 2px;
}
.item-actions .action-btn {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 4px;
  font-size: 11px;
  color: #475569;
  padding: 3px 8px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.item-actions .action-btn:hover {
  background: #eff6ff;
  color: #2563eb;
  border-color: #bfdbfe;
}
.item-actions .action-btn.del-btn {
  background: transparent;
  border-color: transparent;
  color: #94a3b8;
  font-size: 12px;
  padding: 2px 6px;
}
.item-actions .action-btn.del-btn:hover {
  color: #ef4444;
  background: #fee2e2;
}

/* 暗黑模式适配 */
html[data-theme="dark"] .col-visibility-popover {
  background: #1e293b;
  border-color: #334155;
  box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.5);
}
html[data-theme="dark"] .col-vis-header {
  border-color: #334155;
}
html[data-theme="dark"] .col-vis-title {
  color: #f1f5f9;
}
html[data-theme="dark"] .col-vis-search-input {
  background: #0f172a;
  border-color: #334155;
  color: #f1f5f9;
}
html[data-theme="dark"] .col-vis-item {
  color: #cbd5e1;
}
html[data-theme="dark"] .col-vis-item:hover {
  background: #334155;
}
html[data-theme="dark"] .history-count-badge {
  background: #334155;
  color: #cbd5e1;
}
html[data-theme="dark"] .tb-btn.active {
  background: #1e3a8a !important;
  color: #93c5fd !important;
  border-color: #3b82f6 !important;
}
html[data-theme="dark"] .sql-history-drawer {
  background: #0f172a;
  box-shadow: -4px 0 25px rgba(0, 0, 0, 0.6);
}
html[data-theme="dark"] .drawer-header {
  border-color: #1e293b;
}
html[data-theme="dark"] .drawer-title {
  color: #f1f5f9;
}
html[data-theme="dark"] .drawer-clear-btn {
  border-color: #334155;
  color: #94a3b8;
}
html[data-theme="dark"] .drawer-close-btn:hover {
  background: #1e293b;
  color: #f1f5f9;
}
html[data-theme="dark"] .drawer-search {
  background: #1e293b;
  border-color: #334155;
}
html[data-theme="dark"] .history-search-input {
  background: #0f172a;
  border-color: #334155;
  color: #f1f5f9;
}
html[data-theme="dark"] .history-item {
  background: #1e293b;
  border-color: #334155;
}
html[data-theme="dark"] .history-item:hover {
  border-color: #475569;
}
html[data-theme="dark"] .meta-conn {
  background: #0f172a;
  color: #94a3b8;
}
html[data-theme="dark"] .item-actions .action-btn {
  background: #0f172a;
  border-color: #334155;
  color: #cbd5e1;
}
html[data-theme="dark"] .item-actions .action-btn:hover {
  background: #1e3a8a;
  color: #93c5fd;
  border-color: #3b82f6;
}
html[data-theme="dark"] .item-sql {
  background: #0b1120 !important;
  border-color: #334155 !important;
  color: #e2e8f0 !important;
}
html[data-theme="dark"] .item-sql code {
  color: #93c5fd !important;
  background: transparent !important;
}

/* ============================================================
   表结构与索引设计器 (Table Design Pane) 样式系统
   ============================================================ */
.table-design-pane {
  display: flex !important;
  flex-direction: column !important;
  height: 100% !important;
  width: 100% !important;
  overflow: hidden !important;
  background: var(--bg-primary, #ffffff) !important;
}

.table-design-pane * {
  box-sizing: border-box;
}

.design-toolbar {
  display: flex !important;
  align-items: center !important;
  gap: 12px !important;
  padding: 8px 14px !important;
  background: var(--bg-secondary, #f8fafc) !important;
  border-bottom: 1px solid var(--border-color, #e2e8f0) !important;
  flex-shrink: 0 !important;
  white-space: nowrap !important;
  overflow-x: auto !important;
}

.design-tabs-capsule {
  display: inline-flex !important;
  align-items: center !important;
  background: var(--bg-primary, #ffffff) !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  border-radius: 6px !important;
  padding: 2px !important;
  gap: 2px !important;
  flex-shrink: 0 !important;
}

.table-design-pane button.capsule-btn,
.capsule-btn {
  display: inline-flex !important;
  align-items: center !important;
  justify-content: center !important;
  padding: 4px 12px !important;
  font-size: 12px !important;
  font-weight: 500 !important;
  border-radius: 4px !important;
  border: 1px solid transparent !important;
  background: transparent !important;
  background-color: transparent !important;
  color: var(--text-secondary, #64748b) !important;
  box-shadow: none !important;
  height: 28px !important;
  line-height: 1 !important;
  cursor: pointer !important;
  transition: all 0.15s ease !important;
}

.table-design-pane button.capsule-btn:hover,
.capsule-btn:hover {
  background: var(--bg-hover, #f1f5f9) !important;
  background-color: var(--bg-hover, #f1f5f9) !important;
  color: var(--text-primary, #0f172a) !important;
}

.table-design-pane button.capsule-btn.active,
.capsule-btn.active {
  background: #2563eb !important;
  background-color: #2563eb !important;
  color: #ffffff !important;
  font-weight: 600 !important;
  box-shadow: 0 1px 3px rgba(37, 99, 235, 0.3) !important;
}

.table-name-input-group {
  display: inline-flex !important;
  align-items: center !important;
  gap: 6px !important;
  flex-shrink: 0 !important;
}

.table-name-input-group .lbl {
  font-size: 12px !important;
  font-weight: 600 !important;
  color: var(--text-secondary, #475569) !important;
}

.design-table-input {
  height: 28px !important;
  padding: 4px 10px !important;
  font-size: 13px !important;
  font-weight: 600 !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  border-radius: 6px !important;
  background: var(--bg-primary, #ffffff) !important;
  color: var(--text-primary, #0f172a) !important;
  outline: none !important;
  min-width: 180px !important;
  transition: all 0.15s ease !important;
}

.design-table-input:focus {
  border-color: #3b82f6 !important;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.2) !important;
}

.new-table-badge {
  background: #10b981 !important;
  color: #ffffff !important;
  font-size: 10px !important;
  font-weight: 700 !important;
  padding: 2px 6px !important;
  border-radius: 4px !important;
  letter-spacing: 0.5px !important;
}

.design-actions {
  display: inline-flex !important;
  align-items: center !important;
  gap: 8px !important;
  margin-left: auto !important;
  flex-shrink: 0 !important;
}

.design-body {
  flex: 1 !important;
  overflow-y: auto !important;
  min-height: 0 !important;
  background: var(--bg-primary, #ffffff) !important;
}

.design-grid-wrap {
  padding: 12px !important;
}

.design-table {
  width: 100% !important;
  table-layout: fixed !important;
  border-collapse: collapse !important;
  font-size: 12px !important;
  background: var(--bg-primary, #ffffff) !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  border-radius: 4px !important;
}

.design-table thead {
  background: var(--bg-secondary, #f8fafc) !important;
  position: sticky !important;
  top: 0 !important;
  z-index: 2 !important;
}

.design-table th {
  padding: 8px 8px !important;
  font-weight: 600 !important;
  color: var(--text-secondary, #475569) !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  text-align: left !important;
  white-space: nowrap !important;
  user-select: none !important;
  background: var(--bg-secondary, #f8fafc) !important;
}

.design-table td {
  padding: 2px 4px !important;
  border: 1px solid var(--border-color, #e2e8f0) !important;
  vertical-align: middle !important;
  height: 34px !important;
}

.design-table tbody tr:hover {
  background: var(--bg-hover, #f8fafc) !important;
}

.col-seq {
  color: #94a3b8 !important;
  text-align: center !important;
  font-size: 11px !important;
  font-weight: 500 !important;
}

.col-actions {
  display: inline-flex !important;
  align-items: center !important;
  justify-content: center !important;
  gap: 2px !important;
  white-space: nowrap !important;
  width: 100% !important;
}

.table-design-pane button.mini-tool-btn,
.mini-tool-btn {
  display: inline-flex !important;
  align-items: center !important;
  justify-content: center !important;
  width: 22px !important;
  min-width: 22px !important;
  max-width: 22px !important;
  height: 22px !important;
  min-height: 22px !important;
  max-height: 22px !important;
  padding: 0 !important;
  margin: 0 1px !important;
  font-size: 11px !important;
  line-height: 1 !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  border-radius: 4px !important;
  background: var(--bg-primary, #ffffff) !important;
  background-color: var(--bg-primary, #ffffff) !important;
  color: var(--text-primary, #334155) !important;
  cursor: pointer !important;
  box-shadow: none !important;
  transition: all 0.15s ease !important;
}

.table-design-pane button.mini-tool-btn:hover:not(:disabled),
.mini-tool-btn:hover:not(:disabled) {
  border-color: #3b82f6 !important;
  color: #2563eb !important;
  background: #eff6ff !important;
  background-color: #eff6ff !important;
}

.table-design-pane button.mini-tool-btn.danger:hover:not(:disabled),
.mini-tool-btn.danger:hover:not(:disabled) {
  border-color: #ef4444 !important;
  color: #dc2626 !important;
  background: #fee2e2 !important;
  background-color: #fee2e2 !important;
}

.table-design-pane button.mini-tool-btn:disabled,
.mini-tool-btn:disabled {
  opacity: 0.35 !important;
  cursor: not-allowed !important;
  background: var(--bg-secondary, #f8fafc) !important;
  background-color: var(--bg-secondary, #f8fafc) !important;
  border-color: var(--border-color, #e2e8f0) !important;
  color: #94a3b8 !important;
}

.design-table .cell-input {
  width: 100% !important;
  height: 26px !important;
  box-sizing: border-box !important;
  padding: 2px 6px !important;
  font-size: 12px !important;
  border: 1px solid transparent !important;
  border-radius: 4px !important;
  background: transparent !important;
  color: var(--text-primary, #0f172a) !important;
  outline: none !important;
  transition: all 0.15s ease !important;
}

.design-table .cell-input.uppercase {
  font-family: var(--font-mono, monospace) !important;
  font-weight: 600 !important;
}

.design-table .cell-input:hover {
  border-color: var(--border-color, #cbd5e1) !important;
  background: var(--bg-hover, #f8fafc) !important;
}

.design-table .cell-input:focus {
  border-color: #3b82f6 !important;
  background: var(--bg-primary, #ffffff) !important;
  box-shadow: 0 0 0 1px #3b82f6 !important;
}

.design-table .cell-select {
  width: 100% !important;
  height: 26px !important;
  padding: 2px 4px !important;
  font-size: 12px !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  border-radius: 4px !important;
  background: var(--bg-primary, #ffffff) !important;
  color: var(--text-primary, #0f172a) !important;
  outline: none !important;
}

.design-table .cell-select:focus {
  border-color: #3b82f6 !important;
}

.design-table .cell-check {
  width: 16px !important;
  height: 16px !important;
  cursor: pointer !important;
  accent-color: #2563eb !important;
  vertical-align: middle !important;
  margin: 0 auto !important;
  display: block !important;
}

.idx-cols-picker {
  display: flex !important;
  flex-wrap: wrap !important;
  gap: 4px !important;
  align-items: center !important;
}

.idx-col-tag {
  display: inline-flex !important;
  align-items: center !important;
  padding: 2px 7px !important;
  font-size: 11px !important;
  font-family: var(--font-mono, monospace) !important;
  border-radius: 4px !important;
  background: var(--bg-secondary, #f1f5f9) !important;
  color: var(--text-secondary, #475569) !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  cursor: pointer !important;
  user-select: none !important;
  transition: all 0.15s ease !important;
}

.idx-col-tag:hover {
  border-color: #3b82f6 !important;
  color: #2563eb !important;
}

.idx-col-tag.selected {
  background: #eff6ff !important;
  border-color: #3b82f6 !important;
  color: #1d4ed8 !important;
  font-weight: 600 !important;
}

.design-empty-hint {
  padding: 32px 16px !important;
  text-align: center !important;
  color: var(--text-secondary, #94a3b8) !important;
  font-size: 13px !important;
}

.preview-sql-modal-card {
  width: 720px !important;
  max-width: 95vw !important;
}

.preview-sql-modal-card.design-save-modal-card {
  width: 780px !important;
  max-width: 95vw !important;
  max-height: 88vh !important;
  display: flex !important;
  flex-direction: column !important;
}

.design-save-modal-body {
  max-height: calc(88vh - 120px) !important;
  overflow-y: auto !important;
  padding: 16px 20px !important;
  display: flex !important;
  flex-direction: column !important;
  gap: 16px !important;
}

.design-modal-options-section {
  background: var(--bg-secondary, #f8fafc) !important;
  border: 1px solid var(--border-color, #e2e8f0) !important;
  border-radius: 8px !important;
  padding: 14px 16px !important;
}

.section-badge-title {
  font-size: 13px !important;
  font-weight: 600 !important;
  color: var(--text-primary, #0f172a) !important;
  margin-bottom: 12px !important;
  display: flex !important;
  align-items: center !important;
  gap: 6px !important;
}

.save-options-grid {
  display: grid !important;
  grid-template-columns: 1fr 1fr !important;
  gap: 12px 16px !important;
}

.modal-form-item {
  display: flex !important;
  flex-direction: column !important;
  gap: 5px !important;
}

.modal-form-item.col-span-2 {
  grid-column: span 2 !important;
}

.modal-form-lbl {
  font-size: 12px !important;
  font-weight: 600 !important;
  color: var(--text-primary, #334155) !important;
}

.required-star {
  color: #ef4444 !important;
}

.design-modal-sql-section {
  display: flex !important;
  flex-direction: column !important;
}

.design-modal-sql-section .sql-preview-code-box {
  max-height: 220px !important;
}

.design-options-form {
  padding: 24px !important;
  display: flex !important;
  justify-content: flex-start !important;
}

.design-options-pane-card {
  max-width: 680px !important;
  width: 100% !important;
  background: var(--bg-secondary, #f8fafc) !important;
  border: 1px solid var(--border-color, #e2e8f0) !important;
  border-radius: 8px !important;
  padding: 20px !important;
}

.sql-preview-tip {
  font-size: 12px !important;
  color: var(--text-secondary, #475569) !important;
  margin-bottom: 8px !important;
}

.sql-preview-code-box {
  background: var(--bg-secondary, #f8fafc) !important;
  border: 1px solid var(--border-color, #cbd5e1) !important;
  border-radius: 6px !important;
  padding: 12px !important;
  max-height: 380px !important;
  overflow: auto !important;
}

.sql-preview-code-box pre,
.sql-preview-code-box code {
  margin: 0 !important;
  font-family: var(--font-mono, Consolas, Monaco, monospace) !important;
  font-size: 12px !important;
  line-height: 1.5 !important;
  color: #0f172a !important;
  white-space: pre-wrap !important;
  word-break: break-all !important;
}

/* ============================================================
   暗黑模式适配：表结构设计器 (html[data-theme="dark"])
   ============================================================ */
html[data-theme="dark"] .table-design-pane {
  background: #0f172a !important;
  color: #e2e8f0 !important;
}

html[data-theme="dark"] .design-toolbar {
  background: #1e293b !important;
  border-bottom-color: #334155 !important;
}

html[data-theme="dark"] .design-tabs-capsule {
  background: #0f172a !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .table-design-pane button.capsule-btn,
html[data-theme="dark"] .capsule-btn {
  color: #94a3b8 !important;
  background: transparent !important;
  background-color: transparent !important;
}

html[data-theme="dark"] .table-design-pane button.capsule-btn:hover,
html[data-theme="dark"] .capsule-btn:hover {
  color: #f1f5f9 !important;
  background: #1e293b !important;
  background-color: #1e293b !important;
}

html[data-theme="dark"] .table-design-pane button.capsule-btn.active,
html[data-theme="dark"] .capsule-btn.active {
  background: #1d4ed8 !important;
  background-color: #1d4ed8 !important;
  color: #ffffff !important;
}

html[data-theme="dark"] .table-name-input-group .lbl {
  color: #cbd5e1 !important;
}

html[data-theme="dark"] .design-table-input {
  background: #0f172a !important;
  border-color: #334155 !important;
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .design-table-input:focus {
  border-color: #3b82f6 !important;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.3) !important;
}

html[data-theme="dark"] .design-body {
  background: #0f172a !important;
}

html[data-theme="dark"] .design-table {
  background: #0f172a !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .design-table thead,
html[data-theme="dark"] .design-table th {
  background: #1e293b !important;
  color: #cbd5e1 !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .design-table td {
  border-color: #1e293b !important;
}

html[data-theme="dark"] .design-table tbody tr:hover {
  background: #1e293b !important;
}

html[data-theme="dark"] .table-design-pane button.mini-tool-btn,
html[data-theme="dark"] .mini-tool-btn {
  background: #1e293b !important;
  background-color: #1e293b !important;
  border-color: #334155 !important;
  color: #cbd5e1 !important;
}

html[data-theme="dark"] .table-design-pane button.mini-tool-btn:hover:not(:disabled),
html[data-theme="dark"] .mini-tool-btn:hover:not(:disabled) {
  background: #334155 !important;
  background-color: #334155 !important;
  border-color: #3b82f6 !important;
  color: #60a5fa !important;
}

html[data-theme="dark"] .table-design-pane button.mini-tool-btn.danger:hover:not(:disabled),
html[data-theme="dark"] .mini-tool-btn.danger:hover:not(:disabled) {
  background: #7f1d1d !important;
  background-color: #7f1d1d !important;
  border-color: #ef4444 !important;
  color: #fca5a5 !important;
}

html[data-theme="dark"] .design-table .cell-input {
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .design-table .cell-input:hover {
  border-color: #475569 !important;
  background: #1e293b !important;
}

html[data-theme="dark"] .design-table .cell-input:focus {
  border-color: #3b82f6 !important;
  background: #1e293b !important;
}

html[data-theme="dark"] .design-table .cell-select {
  background: #0f172a !important;
  border-color: #334155 !important;
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .idx-col-tag {
  background: #1e293b !important;
  border-color: #334155 !important;
  color: #94a3b8 !important;
}

html[data-theme="dark"] .idx-col-tag:hover {
  border-color: #3b82f6 !important;
  color: #60a5fa !important;
}

html[data-theme="dark"] .idx-col-tag.selected {
  background: #1e3a8a !important;
  border-color: #3b82f6 !important;
  color: #93c5fd !important;
}

html[data-theme="dark"] .options-card {
  background: #1e293b !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .design-modal-options-section {
  background: #1e293b !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .section-badge-title {
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .modal-form-lbl {
  color: #cbd5e1 !important;
}

html[data-theme="dark"] .sql-preview-tip {
  color: #cbd5e1 !important;
}

html[data-theme="dark"] .sql-preview-code-box {
  background: #0f172a !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .sql-preview-code-box pre,
html[data-theme="dark"] .sql-preview-code-box code {
  color: #38bdf8 !important;
}

/* 暗黑模式：连接树卡片与层级边界 */
html[data-theme="dark"] .conn-node-wrap {
  background: #1e293b !important;
  border-color: #334155 !important;
}
html[data-theme="dark"] .conn-node-wrap:hover {
  border-color: #475569 !important;
}
html[data-theme="dark"] .conn-node-wrap.is-expanded {
  border-color: #0284c7 !important;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.3) !important;
}
html[data-theme="dark"] .conn-node-wrap.is-expanded > .conn-node {
  border-bottom-color: #334155 !important;
  background: #0f172a !important;
}
html[data-theme="dark"] .conn-children {
  background: rgba(15, 23, 42, 0.6) !important;
}
html[data-theme="dark"] .database-node-wrap.is-expanded {
  background: rgba(14, 165, 233, 0.08) !important;
  border-color: rgba(14, 165, 233, 0.28) !important;
}
html[data-theme="dark"] .database-node-wrap.is-expanded > .db-node {
  background: rgba(14, 165, 233, 0.16) !important;
  color: #38bdf8 !important;
  border-bottom-color: rgba(14, 165, 233, 0.25) !important;
}
html[data-theme="dark"] .db-node.active {
  background: rgba(14, 165, 233, 0.25) !important;
  color: #38bdf8 !important;
}
html[data-theme="dark"] .tables-list {
  border-left-color: rgba(56, 189, 248, 0.35) !important;
}
html[data-theme="dark"] .table-item {
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .table-item:hover {
  background: #334155 !important;
}
html[data-theme="dark"] .table-item.active {
  background: rgba(37, 99, 235, 0.25) !important;
  border-left-color: #60a5fa !important;
  color: #bfdbfe !important;
}
html[data-theme="dark"] .table-item.active .tbl-name {
  color: #bfdbfe !important;
}
html[data-theme="dark"] .table-item.active .table-svg-icon {
  color: #60a5fa !important;
}
html[data-theme="dark"] .active-table-badge {
  color: #93c5fd !important;
  background: rgba(59, 130, 246, 0.25) !important;
  border-color: rgba(59, 130, 246, 0.4) !important;
}

/* ============================================================
   空文本与单元格详情查看 (NULL vs "")
   ============================================================ */
.empty-str-tag {
  color: #94a3b8;
  font-style: italic;
  font-size: 11px;
  background: rgba(0, 0, 0, 0.04);
  padding: 1px 4px;
  border-radius: 3px;
  user-select: none;
}
html[data-theme="dark"] .empty-str-tag {
  color: #64748b !important;
  background: rgba(255, 255, 255, 0.06) !important;
}

.cell-val {
  position: relative;
}
.cell-detail-hover-btn {
  display: none;
  position: absolute;
  right: 2px;
  top: 50%;
  transform: translateY(-50%);
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 3px;
  padding: 1px 4px;
  font-size: 10px;
  cursor: pointer;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  z-index: 2;
}
.cell-val:hover .cell-detail-hover-btn {
  display: inline-block;
}
html[data-theme="dark"] .cell-detail-hover-btn {
  background: #1e293b !important;
  border-color: #475569 !important;
}

/* ============================================================
   EXPLAIN 性能诊断解析卡片
   ============================================================ */
.explain-diagnostic-card {
  margin: 8px 12px;
  padding: 8px 12px;
  border-radius: 6px;
  border: 1px solid #e2e8f0;
  background: #f8fafc;
}
.explain-diagnostic-card.good {
  background: #f0fdf4;
  border-color: #bbf7d0;
}
.explain-diagnostic-card.warning {
  background: #fffbeb;
  border-color: #fde68a;
}
.explain-diagnostic-card.danger {
  background: #fef2f2;
  border-color: #fecaca;
}
.explain-diagnostic-header {
  display: flex;
  align-items: center;
  gap: 8px;
}
.diagnostic-badge {
  font-size: 11px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 12px;
}
.diagnostic-badge.good {
  background: #dcfce7;
  color: #15803d;
}
.diagnostic-badge.warning {
  background: #fef3c7;
  color: #b45309;
}
.diagnostic-badge.danger {
  background: #fee2e2;
  color: #b91c1c;
}
.diagnostic-summary {
  font-size: 12px;
  color: var(--text-primary, #334155);
}
html[data-theme="dark"] .explain-diagnostic-card.good {
  background: #052e16 !important;
  border-color: #14532d !important;
}
html[data-theme="dark"] .explain-diagnostic-card.warning {
  background: #451a03 !important;
  border-color: #78350f !important;
}
html[data-theme="dark"] .explain-diagnostic-card.danger {
  background: #450a0a !important;
  border-color: #7f1d1d !important;
}

/* ============================================================
   单元格详情 / JSON 弹窗样式
   ============================================================ */
.cell-detail-modal-card {
  width: 760px;
  max-width: 90vw;
}
.cell-detail-toolbar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  background: var(--bg-secondary, #f8fafc);
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}
.cell-detail-textarea {
  width: 100%;
  height: 280px;
  font-family: var(--font-mono, Consolas, Monaco, monospace);
  font-size: 12px;
  line-height: 1.5;
  padding: 8px;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 4px;
  outline: none;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #334155);
  resize: vertical;
}
.cell-detail-textarea:focus {
  border-color: #3b82f6;
}
.cell-detail-textarea.is-null-area {
  opacity: 0.6;
  background: rgba(0, 0, 0, 0.03);
}
.null-cell-notice {
  font-size: 12px;
  color: #b91c1c;
  background: #fef2f2;
  border: 1px solid #fecaca;
  padding: 6px 10px;
  border-radius: 4px;
  margin-bottom: 8px;
}
.cell-status-tag {
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
  font-weight: 600;
  margin-left: 6px;
}
.cell-status-tag.val-status {
  background: #e0f2fe;
  color: #0369a1;
}
.cell-status-tag.null-status {
  background: #fee2e2;
  color: #b91c1c;
}
.cell-status-tag.json-status {
  background: #dcfce7;
  color: #15803d;
}
html[data-theme="dark"] .cell-detail-textarea {
  background: #0f172a !important;
  color: #f1f5f9 !important;
  border-color: #334155 !important;
}
html[data-theme="dark"] .cell-detail-toolbar {
  background: #1e293b !important;
  border-bottom-color: #334155 !important;
}

/* ============================================================
   运行 SQL 脚本与报告样式
   ============================================================ */
.db-file-input {
  font-size: 12px;
  padding: 4px 0;
}
.script-report-card {
  margin-top: 12px;
  border-radius: 6px;
  border: 1px solid var(--border-color, #e2e8f0);
  background: var(--bg-secondary, #f8fafc);
  overflow: hidden;
}
.report-header {
  padding: 8px 12px;
  font-size: 13px;
  font-weight: 700;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.report-header.success {
  background: #dcfce7;
  color: #15803d;
}
.report-header.has-errors {
  background: #fee2e2;
  color: #b91c1c;
}
.report-stats {
  display: flex;
  gap: 8px;
  padding: 8px 12px;
}
.stat-pill {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 10px;
}
.stat-pill.total {
  background: #e2e8f0;
  color: #475569;
}
.stat-pill.success {
  background: #dcfce7;
  color: #15803d;
}
.stat-pill.error {
  background: #fee2e2;
  color: #b91c1c;
}
.report-error-list {
  max-height: 180px;
  overflow-y: auto;
  border-top: 1px solid var(--border-color, #e2e8f0);
  padding: 6px 12px;
}
.report-err-item {
  padding: 4px 0;
  border-bottom: 1px dashed #cbd5e1;
}
.err-title {
  font-size: 12px;
  color: #dc2626;
  font-weight: 600;
}
.err-sql {
  font-size: 11px;
  margin: 2px 0 0 0;
  color: #64748b;
  background: rgba(0, 0, 0, 0.03);
  padding: 4px;
  border-radius: 3px;
  overflow-x: auto;
}
html[data-theme="dark"] .script-report-card {
  background: #1e293b !important;
  border-color: #334155 !important;
}
html[data-theme="dark"] .err-sql {
  background: #0f172a !important;
  color: #94a3b8 !important;
}

/* ============================================================
   导出 SQL (SQL 转储) 弹窗高级样式
   ============================================================ */
.export-sql-modal-card {
  max-width: 680px;
  width: 92vw;
  max-height: 85vh;
  display: flex;
  flex-direction: column;
}

.modal-title-with-icon {
  display: flex;
  align-items: center;
  gap: 10px;
}

.modal-title-icon {
  font-size: 22px;
}

.modal-subtitle {
  font-size: 11px;
  color: var(--text-secondary, #64748b);
  margin-top: 2px;
}

.modal-subtitle .highlight {
  font-weight: 600;
  color: var(--text-primary, #1e293b);
}

.modal-subtitle .dot-sep {
  margin: 0 6px;
  color: var(--border-color, #cbd5e1);
}

.export-sql-modal-body {
  padding: 16px 20px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.dump-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.dump-section-title {
  font-size: 13px;
  font-weight: 700;
  color: var(--text-primary, #0f172a);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.dump-type-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}

.dump-type-card {
  border: 1px solid var(--border-color, #e2e8f0);
  background: var(--bg-secondary, #f8fafc);
  border-radius: 8px;
  padding: 10px 12px;
  cursor: pointer;
  transition: all 0.15s ease-in-out;
  display: flex;
  flex-direction: column;
  gap: 6px;
  user-select: none;
}

.dump-type-card:hover {
  border-color: var(--primary-color, #3b82f6);
  background: var(--bg-hover, #f1f5f9);
}

.dump-type-card.active {
  border-color: var(--primary-color, #2563eb);
  background: rgba(37, 99, 235, 0.06);
  box-shadow: 0 0 0 1px var(--primary-color, #2563eb);
}

.dump-card-header {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dump-card-header input[type="radio"] {
  cursor: pointer;
  margin: 0;
}

.dump-card-icon {
  font-size: 14px;
}

.dump-card-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-primary, #0f172a);
}

.dump-card-desc {
  font-size: 11px;
  color: var(--text-secondary, #64748b);
  line-height: 1.4;
}

.dump-extra-options {
  margin-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  padding-left: 2px;
}

.dump-checkbox-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text-secondary, #475569);
  cursor: pointer;
  user-select: none;
}

.dump-checkbox-label code {
  font-size: 11px;
  padding: 1px 4px;
  background: rgba(0, 0, 0, 0.05);
  border-radius: 3px;
  color: #0284c7;
}

.dump-table-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.dump-count-badge {
  font-size: 11px;
  font-weight: normal;
  padding: 2px 8px;
  border-radius: 10px;
  background: rgba(37, 99, 235, 0.1);
  color: var(--primary-color, #2563eb);
  margin-left: 8px;
}

.dump-table-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dump-link-btn {
  background: none;
  border: none;
  font-size: 11px;
  color: var(--primary-color, #2563eb);
  cursor: pointer;
  padding: 0 2px;
  font-weight: 500;
}

.dump-link-btn:hover {
  text-decoration: underline;
}

.dump-sep {
  color: var(--border-color, #cbd5e1);
  font-size: 11px;
}

.dump-filter-and-batch {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.dump-filter-and-batch .dump-search-bar {
  flex: 1;
  min-width: 180px;
}

.dump-batch-tags {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dump-batch-hint {
  font-size: 11px;
  color: var(--text-secondary, #64748b);
  white-space: nowrap;
}

.dump-batch-pill {
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-secondary, #f8fafc);
  color: var(--text-secondary, #475569);
  padding: 3px 8px;
  border-radius: 12px;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.dump-batch-pill:hover {
  background: var(--bg-hover, #f1f5f9);
  border-color: var(--primary-color, #3b82f6);
  color: var(--primary-color, #2563eb);
}

.dump-batch-pill.active {
  background: rgba(37, 99, 235, 0.08);
  border-color: var(--primary-color, #2563eb);
  color: var(--primary-color, #2563eb);
  font-weight: 600;
}

.dump-table-info-col {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  gap: 2px;
}

.dump-table-main-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.dump-item-seg-wrap {
  display: flex;
  align-items: center;
  background: rgba(0, 0, 0, 0.05);
  padding: 2px;
  border-radius: 6px;
  gap: 2px;
  margin-left: 12px;
}

.dump-seg-btn {
  border: none;
  background: transparent;
  padding: 3px 7px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 500;
  color: var(--text-secondary, #64748b);
  cursor: pointer;
  transition: all 0.12s ease;
  white-space: nowrap;
}

.dump-seg-btn:hover {
  color: var(--text-primary, #1e293b);
  background: rgba(0, 0, 0, 0.04);
}

.dump-seg-btn.active {
  background: #ffffff;
  color: #2563eb;
  font-weight: 700;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.summary-breakdown {
  margin-left: 6px;
  font-size: 11px;
  color: var(--text-secondary, #64748b);
}

.stat-badge {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 8px;
  font-size: 10px;
  font-weight: 600;
  margin: 0 2px;
}

.stat-badge.both {
  background: #dbeafe;
  color: #1e40af;
}

.stat-badge.struct {
  background: #fef3c7;
  color: #92400e;
}

.stat-badge.data {
  background: #dcfce7;
  color: #166534;
}

.dump-search-bar {
  display: flex;
  align-items: center;
  position: relative;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 6px;
  background: var(--bg-primary, #ffffff);
  padding: 4px 8px;
  gap: 6px;
}

.dump-search-icon {
  font-size: 12px;
  opacity: 0.6;
}

.dump-search-input {
  border: none;
  background: transparent;
  outline: none;
  font-size: 12px;
  width: 100%;
  color: var(--text-primary, #0f172a);
}

.dump-search-clear {
  background: none;
  border: none;
  font-size: 10px;
  color: var(--text-secondary, #94a3b8);
  cursor: pointer;
  padding: 2px;
}

.dump-table-list-wrap {
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 6px;
  background: var(--bg-primary, #ffffff);
  min-height: 180px;
  max-height: 250px;
  overflow-y: auto;
}

.dump-table-loading,
.dump-table-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 180px;
  gap: 8px;
  font-size: 12px;
  color: var(--text-secondary, #94a3b8);
}

.dump-table-list {
  display: flex;
  flex-direction: column;
}

.dump-table-item {
  display: flex;
  align-items: center;
  padding: 6px 12px;
  gap: 8px;
  border-bottom: 1px solid var(--border-color, #f1f5f9);
  cursor: pointer;
  transition: background 0.12s ease;
  user-select: none;
}

.dump-table-item:last-child {
  border-bottom: none;
}

.dump-table-item:hover {
  background: var(--bg-hover, #f8fafc);
}

.dump-table-item.selected {
  background: rgba(37, 99, 235, 0.04);
}

.dump-table-icon {
  display: flex;
  align-items: center;
  color: var(--text-secondary, #64748b);
}

.dump-table-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-primary, #1e293b);
  white-space: nowrap;
}

.dump-table-badge.view {
  font-size: 9px;
  padding: 1px 4px;
  border-radius: 3px;
  background: #fef3c7;
  color: #b45309;
  font-weight: 700;
  text-transform: uppercase;
}

.dump-table-comment {
  font-size: 11px;
  color: var(--text-secondary, #64748b);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dump-table-rows {
  font-size: 11px;
  color: var(--text-secondary, #94a3b8);
  white-space: nowrap;
}

.export-sql-modal-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-top: 1px solid var(--border-color, #e2e8f0);
}

.export-footer-summary {
  font-size: 12px;
  color: var(--text-secondary, #64748b);
}

.export-footer-summary strong {
  font-size: 13px;
}

.footer-buttons {
  display: flex;
  gap: 10px;
}

/* 暗色主题适配 */
html[data-theme="dark"] .dump-type-card {
  background: #1e293b !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .dump-type-card:hover {
  background: #273549 !important;
}

html[data-theme="dark"] .dump-type-card.active {
  background: rgba(59, 130, 246, 0.15) !important;
  border-color: #3b82f6 !important;
}

html[data-theme="dark"] .dump-search-bar {
  background: #0f172a !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .dump-batch-pill {
  background: #1e293b !important;
  border-color: #334155 !important;
  color: #94a3b8 !important;
}

html[data-theme="dark"] .dump-batch-pill:hover {
  background: #334155 !important;
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .dump-batch-pill.active {
  background: rgba(59, 130, 246, 0.2) !important;
  border-color: #3b82f6 !important;
  color: #60a5fa !important;
}

html[data-theme="dark"] .dump-item-seg-wrap {
  background: rgba(255, 255, 255, 0.08) !important;
}

html[data-theme="dark"] .dump-seg-btn {
  color: #94a3b8 !important;
}

html[data-theme="dark"] .dump-seg-btn:hover {
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .dump-seg-btn.active {
  background: #1e293b !important;
  color: #60a5fa !important;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.4) !important;
}

html[data-theme="dark"] .dump-table-list-wrap {
  background: #0f172a !important;
  border-color: #334155 !important;
}

html[data-theme="dark"] .dump-table-item {
  border-bottom-color: #1e293b !important;
}

html[data-theme="dark"] .dump-table-item:hover {
  background: #1e293b !important;
}

html[data-theme="dark"] .dump-table-item.selected {
  background: rgba(59, 130, 246, 0.12) !important;
}

html[data-theme="dark"] .dump-table-name {
  color: #f1f5f9 !important;
}

html[data-theme="dark"] .dump-checkbox-label code {
  background: rgba(255, 255, 255, 0.08);
  color: #38bdf8;
}
</style>
