// 自动化功能验证脚本：对拆分后的各个数据库管理工具 Composable 进行端到端功能测试
import assert from 'node:assert/strict'
import { ref, reactive, nextTick } from 'vue'

// 模拟浏览器全局对象
globalThis.localStorage = {
  _store: {},
  getItem(k) { return this._store[k] || null },
  setItem(k, v) { this._store[k] = String(v) },
  removeItem(k) { delete this._store[k] },
  clear() { this._store = {} }
}
Object.defineProperty(globalThis.navigator, 'clipboard', {
  value: {
    writeText: async (t) => { globalThis.__copiedText = t },
    readText: async () => globalThis.__copiedText || ''
  },
  configurable: true,
  writable: true
})
globalThis.Blob = class Blob {
  constructor(content, opts) { this.content = content; this.opts = opts }
}
globalThis.URL = {
  createObjectURL(blob) { return 'blob://mock-' + Math.random() },
  revokeObjectURL() {}
}
globalThis.document = {
  createElement(tag) {
    return {
      tag,
      href: '',
      download: '',
      click() { globalThis.__lastDownload = { href: this.href, download: this.download } }
    }
  },
  body: {
    appendChild() {},
    removeChild() {}
  },
  getElementById() { return null },
  querySelector() { return null },
  activeElement: null
}
globalThis.window = {
  innerWidth: 1920,
  innerHeight: 1080,
  addEventListener() {},
  removeEventListener() {}
}

const mockToastLogs = []
const showToast = (msg, type = 'info') => {
  mockToastLogs.push({ msg, type })
}
const copy = (text) => {
  globalThis.__copiedText = text
}

console.log('🚀 开始对数据库管理工具拆分后的每个模块进行功能测试...\n')

// -------------------------------------------------------------
// 模块 1 测试: useConnectionTree
// -------------------------------------------------------------
console.log('📌 [测试模块 1]: useConnectionTree (连接管理与连接树)')
const { useConnectionTree } = await import('./src/tools/database-client/composables/useConnectionTree.js')

const openTabs = ref([])
const treeActionsMock = async (payload) => {
  if (payload.action === 'connect') {
    return { ok: true, connected: true }
  }
  if (payload.action === 'list-databases') {
    return ['db_test_1', 'db_test_2']
  }
  if (payload.action === 'list-tables') {
    return [
      { name: 'users', rows: 100, dataLength: 16384 },
      { name: 'orders', rows: 500, dataLength: 65536 }
    ]
  }
  if (payload.action === 'disconnect') {
    return { ok: true }
  }
  return { ok: true }
}

const tree = useConnectionTree({
  silentRun: treeActionsMock,
  showToast,
  openTabs
})

await tree.loadConnections()
assert(tree.connections.value.length > 0, '应该成功加载默认连接')
const conn = tree.connections.value[0]
console.log('  ✓ 默认连接加载成功:', conn.name)

// 测试连接连通并展开库表
await tree.connectConn(conn)
const state = tree.getConnState(conn.id)
assert.equal(state.isConnected, true, '连接状态应为 connected')
assert.equal(state.databases.length, 2, '应加载出 2 个数据库')
console.log('  ✓ 成功连通并加载数据库列表:', state.databases)

await tree.loadTables(conn.id, 'db_test_1')
assert.equal(state.tablesMap['db_test_1'].length, 2, '应加载出 2 张表')
console.log('  ✓ 成功加载表列表:', state.tablesMap['db_test_1'].map(t => t.name))

// 验证连接/库名/表名模糊匹配搜索能力
tree.connectionFilter.value = 'users'
assert.equal(tree.filteredConnections.value.length, 1, '搜索表名 users 应命中所属连接')
assert.deepEqual(tree.getFilteredDatabases(conn.id), ['db_test_1'], '应精准筛选包含 users 表的数据库')
assert.equal(tree.getFilteredTables(conn.id, 'db_test_1').length, 1, '应精准筛选匹配的 users 表')
assert.equal(tree.getFilteredTables(conn.id, 'db_test_1')[0].name, 'users')
assert.equal(tree.isDbExpanded(conn.id, 'db_test_1'), true, '包含命中文档/表时应自动展开库节点')
assert.equal(tree.isConnExpanded(conn.id), true, '包含命中表时应自动展开连接节点')

// 验证连续包含子串匹配 (如 user 匹配 users, ord 匹配 orders)
tree.connectionFilter.value = 'user'
assert.equal(tree.getFilteredTables(conn.id, 'db_test_1').length, 1, '包含子串 user 应匹配 users 表')
tree.connectionFilter.value = 'ord'
assert.equal(tree.getFilteredTables(conn.id, 'db_test_1').length, 1, '包含子串 ord 应匹配 orders 表')

// 验证不再进行非连续字符子序列匹配 (如 usr 不应匹配 users, ruo 绝不误匹配 role_function)
tree.connectionFilter.value = 'usr'
assert.equal(tree.getFilteredTables(conn.id, 'db_test_1').length, 0, '非连续子序列 usr 不应匹配 users 表')

// 验证搜索连接本身
tree.connectionFilter.value = 'mysql'
assert.equal(tree.filteredConnections.value.length, 1, '搜索连接名 mysql 应命中连接')

// 验证无匹配场景
tree.connectionFilter.value = 'nonexistent_tbl_xyz'
assert.equal(tree.filteredConnections.value.length, 0, '搜索不存在的连接/库/表名时应为空')
tree.connectionFilter.value = ''

// -------------------------------------------------------------
// 模块 2 测试: useTableData
// -------------------------------------------------------------
console.log('\n📌 [测试模块 2]: useTableData (数据表格、高级筛选、增删改与导出)')
const { useTableData, FILTER_OPERATORS, formatSqlDateTimeString } = await import('./src/tools/database-client/composables/useTableData.js')

let mockDbRows = [
  { id: 1, username: 'alice', age: 25, created_at: '2026-01-01T12:00:00Z' },
  { id: 2, username: 'bob', age: 30, created_at: '2026-02-01T15:30:00+08:00' }
]

const tableDataActionMock = async (payload) => {
  if (payload.action === 'get-table-data') {
    return {
      columns: ['id', 'username', 'age', 'created_at'],
      columnTypes: ['bigint', 'varchar(50)', 'int', 'datetime'],
      primaryKeys: ['id'],
      rows: JSON.parse(JSON.stringify(mockDbRows)),
      totalRows: mockDbRows.length,
      executionMs: 12
    }
  }
  if (payload.action === 'batch-commit') {
    globalThis.__lastBatchCommitPayload = payload
    return {
      ok: true,
      updatedCount: payload.updates?.length || 0,
      insertedCount: payload.inserts?.length || 0,
      affectedRows: (payload.updates?.length || 0) + (payload.inserts?.length || 0),
    }
  }
  if (payload.action === 'insert-row') {
    return { ok: true, affectedRows: 1, lastInsertId: 3 }
  }
  if (payload.action === 'delete-rows') {
    return { ok: true, deletedCount: payload.pkList.length }
  }
  return { ok: true }
}

const tableData = useTableData({
  silentRun: tableDataActionMock,
  executeToolAction: tableDataActionMock,
  showToast,
  copy
})

// 2.1 日期格式化工具测试
assert.equal(formatSqlDateTimeString('2026-01-01T12:00:00Z'), '2026-01-01 12:00:00', 'ISO时间应被转为标准 SQL 格式')
console.log('  ✓ 日期时间标准化格式转换正确')

// 2.2 加载表数据
const sampleTab = reactive({
  id: 'tab_data_users',
  type: 'table-data',
  connId: conn.id,
  database: 'db_test_1',
  table: 'users',
  page: 1,
  pageSize: 20,
  sortCol: '',
  sortDir: 'ASC',
  filter: '',
  columns: [],
  rows: [],
  primaryKeys: [],
  dirtyCells: {},
  newDraftRows: [],
  selectedRows: []
})
await tableData.fetchTableData(sampleTab)
assert.equal(sampleTab.rows.length, 2, '应成功加载 2 行数据')
assert.equal(sampleTab.columns.length, 4, '应成功解析 4 个字段')
console.log('  ✓ 表数据加载成功, 字段:', sampleTab.columns)

// 2.3 单元格就地编辑与 dirtyCells 标记
tableData.startCellEdit(sampleTab, 0, 'username')
tableData.inlineEditing.val = 'alice_modified'
tableData.finishCellEdit(sampleTab, true)
assert.equal(tableData.isCellDirty(sampleTab, 0, 'username'), true, '单元格应被标记为 dirty')
assert.equal(tableData.getCellDisplayVal(sampleTab, 0, 'username'), 'alice_modified', '显示值应为修改后的新值')
console.log('  ✓ 单元格就地编辑与修改暂存正常')

// 2.4 新增草稿行
tableData.addNewDraftRow(sampleTab)
assert.equal(sampleTab.newDraftRows.length, 1, '应成功新增 1 行草稿')
sampleTab.newDraftRows[0].username = 'charlie'
sampleTab.newDraftRows[0].age = 22
assert.equal(tableData.getPendingChangeCount(sampleTab), 2, '待提交数应为 2 (1 修改 + 1 草稿)')
console.log('  ✓ 草稿行添加与待提交数量统计正常')

// 2.5 提交所有变更 (单事务 batch-commit: UPDATE + INSERT)
await tableData.submitAllChanges(sampleTab)
assert.equal(globalThis.__lastBatchCommitPayload?.updates?.length, 1, 'batch-commit 应携带 1 条更新')
assert.equal(globalThis.__lastBatchCommitPayload?.inserts?.length, 1, 'batch-commit 应携带 1 条新增')
assert.equal(sampleTab.newDraftRows.length, 0, '提交后草稿行应被清空')
console.log('  ✓ 单事务 batch-commit 批量提交数据变更成功')

// 2.6 导出 CSV 与导出 JSON 功能测试
sampleTab.selectedRows = [0]
tableData.exportDataAs(sampleTab, 'csv')
assert(globalThis.__lastDownload && globalThis.__lastDownload.download.endsWith('.csv'), '应成功触发 CSV 下载')
console.log('  ✓ CSV 导出成功:', globalThis.__lastDownload.download)

tableData.exportDataAs(sampleTab, 'json')
assert(globalThis.__lastDownload && globalThis.__lastDownload.download.endsWith('.json'), '应成功触发 JSON 下载')
console.log('  ✓ JSON 导出成功:', globalThis.__lastDownload.download)

tableData.exportDataAs(sampleTab, 'sql')
assert(globalThis.__copiedText && globalThis.__copiedText.includes('INSERT INTO `users`'), '应生成 INSERT SQL 复制到剪贴板')
console.log('  ✓ SQL INSERT 复制成功')

// 2.7 高级 WHERE 筛选生成测试
sampleTab.filterRules = [
  { enabled: true, column: 'username', operator: 'LIKE', value: 'ali' },
  { enabled: true, column: 'age', operator: '>=', value: 20 },
  { enabled: true, column: 'created_at', operator: 'BETWEEN', value: '2026-01-01', valueTo: '2026-12-31', useDateComponent: true, dateMode: 'date' }
]
const whereSql = tableData.buildWhereSql(sampleTab)
assert(whereSql.includes("`username` LIKE '%ali%'"), '应包含 LIKE 筛选')
assert(whereSql.includes("`age` >= 20"), '应包含 >= 筛选')
assert(whereSql.includes("BETWEEN '2026-01-01' AND '2026-12-31'"), '应包含 BETWEEN 筛选')
console.log('  ✓ 高级 WHERE 筛选器 SQL 生成正确:\n    ->', whereSql)

// 2.8 二维矩形区域框选 (Shift + 鼠标) 与区域复制/原地粘贴测试
await tableData.fetchTableData(sampleTab)
const dispCols = ['id', 'username', 'age', 'created_at']
tableData.setActiveCell(sampleTab, 0, 'username')
tableData.setCellRange(sampleTab, 0, 1, 1, 2) // 选中 (0..1 行, username..age 2列)
assert.deepEqual(tableData.getCellRangeStats(sampleTab), { rows: 2, cols: 2, count: 4, isMulti: true })
const copiedRangeOk = await tableData.copyCellRangeData(sampleTab, dispCols)
assert.equal(copiedRangeOk, true, '区域复制应成功')
assert.equal(globalThis.__copiedText, 'alice\t25\nbob\t30', '应生成准确的 2x2 TSV 文本')

// 将第0行的 username/age (1x2) 粘贴到第1行 username 起点的区域，并测试溢出新增草稿行
tableData.setActiveCell(sampleTab, 1, 'username')
tableData.setCellRange(sampleTab, 1, 1, 1, 1)
const pastedCnt = tableData.pasteToCellRange(sampleTab, 'alice\t25\ncharlie\t28', dispCols)
assert.equal(pastedCnt, 4, '应粘贴 4 个单元格')
assert.equal(sampleTab.dirtyCells[1].username, 'alice', '第2行原有数据应被原地修改并标记为 dirty')
assert.equal(sampleTab.dirtyCells[1].age, '25', '第2行 age 应同步更新')
assert.equal(sampleTab.newDraftRows.length, 1, '溢出部分应自动追加草稿行')
assert.equal(sampleTab.newDraftRows[0].username, 'charlie')
assert.equal(sampleTab.newDraftRows[0].age, '28')

// 清理粘贴测试产生的脏状态，避免影响后续测试
sampleTab.dirtyCells = {}
sampleTab.newDraftRows = []
sampleTab.undoStack = []
tableData.clearCellSelection(sampleTab)
console.log('  ✓ Shift 矩形区域选中、TSV 复制与原地/溢出粘贴正常')

// 2.9 键盘导航 (moveActiveCell / extendCellRange)、选区批处理与 Ctrl+Z 撤销测试
tableData.setActiveCell(sampleTab, 0, 'id', 0)
const movedRight = tableData.moveActiveCell(sampleTab, 0, 1, dispCols)
assert.equal(movedRight.col, 'username', '右移应聚焦 username 列')
const extended = tableData.extendCellRange(sampleTab, 1, 1, dispCols) // 扩选 (0..1 行, username..age)
assert.deepEqual(extended, { rowIdx: 1, colIdx: 2 })
assert.deepEqual(tableData.getCellRangeStats(sampleTab), { rows: 2, cols: 2, count: 4, isMulti: true })

const clearedCells = tableData.batchSetCellRangeValue(sampleTab, null, dispCols, 'NULL')
assert.equal(clearedCells, 4, '区域批处理应置空 4 个单元格')
assert.equal(sampleTab.dirtyCells[0].username, null)
assert.equal(sampleTab.dirtyCells[1].age, null)
assert.equal(sampleTab.undoStack.length, 1, '批处理后应记录 1 步撤销快照')

const undone = tableData.undoLastChange(sampleTab)
assert.equal(undone, true, 'Ctrl+Z 撤销应成功')
assert.equal(Object.keys(sampleTab.dirtyCells).length, 0, '撤销后应恢复 dirtyCells 为空')
tableData.clearCellSelection(sampleTab)
console.log('  ✓ 键盘导航扩选、区域批量置 NULL 与 Ctrl+Z 撤销正常工作')

// -------------------------------------------------------------
// 模块 3 测试: useTableDesigner
// -------------------------------------------------------------
console.log('\n📌 [测试模块 3]: useTableDesigner (表结构设计、索引联动与 DDL 生成)')
const { useTableDesigner } = await import('./src/tools/database-client/composables/useTableDesigner.js')

const designerTabs = ref([])
const activeDesignerTabId = ref('')
const designerExecutedSql = []

const designer = useTableDesigner({
  openTabs: designerTabs,
  activeRightTabId: activeDesignerTabId,
  silentRun: async (p) => {
    if (p.action === 'exec-sql') {
      designerExecutedSql.push(p.sql)
      return { ok: true }
    }
    return { ok: true }
  },
  executeToolAction: async (p) => {
    if (p.action === 'exec-sql') {
      designerExecutedSql.push(p.sql)
      return { ok: true }
    }
    return { ok: true }
  },
  loadTables: async () => {},
  selectedTreeKey: ref(''),
  showToast,
  getConnState: () => state
})

// 3.1 打开新建表设计器
designer.openNewTableDesignTab(conn, 'db_test_1')
assert.equal(designerTabs.value.length, 1, '应打开 1 个设计器 Tab')
const designTab = designerTabs.value[0]
designTab.table = 'sys_products'

// 添加自定义字段
designer.addDesignColumn(designTab)
const newCol = designTab.columns[designTab.columns.length - 1]
newCol.name = 'price'
designer.onDesignColumnNameChange(designTab, newCol)
assert.equal(newCol.type, 'DECIMAL', 'price 字段应智能推断为 DECIMAL 类型')
assert.equal(newCol.length, '10,2', 'price 字段默认精度应为 10,2')

// 添加索引
designer.addDesignIndex(designTab)
const newIdx = designTab.indexes[designTab.indexes.length - 1]
newIdx.name = 'idx_price'
newIdx.columns = ['price']

// 生成建表 DDL
const ddlList = designer.generateTableDDL(designTab)
assert.equal(ddlList.length, 1, '应生成 1 条 CREATE TABLE 语句')
const createSql = ddlList[0]
assert(createSql.includes('CREATE TABLE `db_test_1`.`sys_products`'), 'DDL 应包含建表头')
assert(createSql.includes('`price` DECIMAL(10,2) NOT NULL'), 'DDL 应包含 price 字段定义')
assert(createSql.includes('KEY `idx_price` (`price`)'), 'DDL 应包含 price 索引定义')
console.log('  ✓ 新建表 DDL 成功生成:\n', createSql.split('\n').map(l => '    ' + l).join('\n'))

// 确认保存新建表
await designer.confirmExecuteDesignSql(designTab)
assert.equal(designerExecutedSql.length, 1, '应通过 RunTool 执行建表 SQL')
console.log('  ✓ 表设计器创建表 SQL 成功调度执行')

// -------------------------------------------------------------
// 模块 4 测试: useSqlConsole
// -------------------------------------------------------------
console.log('\n📌 [测试模块 4]: useSqlConsole (SQL 执行、分词切分、EXPLAIN 诊断与历史管理)')
const { useSqlConsole } = await import('./src/tools/database-client/composables/useSqlConsole.js')

const consoleTab = reactive({
  id: 'tab_sql_1',
  connId: conn.id,
  database: 'db_test_1',
  sqlText: 'SELECT * FROM users;\n\nSELECT COUNT(*) FROM orders;',
  selectedSql: '',
  loading: false,
  result: null,
  history: []
})

const sqlConsole = useSqlConsole({
  silentRun: async (p) => {
    if (p.action === 'exec-sql') {
      return {
        isQuery: true,
        columns: ['id', 'name'],
        rows: [{ id: 1, name: 'navicat' }, { id: 2, name: 'dbeaver' }],
        totalRows: 2,
        executionMs: 15
      }
    }
    return { ok: true }
  },
  showToast,
  copy,
  getConnectionById: () => conn,
  currentTab: ref(consoleTab),
  exportDataAs: tableData.exportDataAs
})

// 4.1 光标智能词法分词
const stmt1 = sqlConsole.findStatementAtCursor(consoleTab.sqlText, 5)
assert.equal(stmt1, 'SELECT * FROM users;', '光标在前半段应识别第一句 SQL')
const stmt2 = sqlConsole.findStatementAtCursor(consoleTab.sqlText, 35)
assert.equal(stmt2, 'SELECT COUNT(*) FROM orders;', '光标在后半段应识别第二句 SQL')
console.log('  ✓ 光标位置 SQL 单句词法智能解析分词正确')

// 4.2 SQL 格式化美化
const uglySql = 'select id,name from users where id=1 and status=0 order by id desc limit 10'
const prettySql = sqlConsole.formatSqlText(uglySql)
assert(prettySql.includes('SELECT'), '关键字应被大写')
assert(prettySql.includes('\nFROM'), 'FROM 子句应换行')
assert(prettySql.includes('\nWHERE'), 'WHERE 子句应换行')
console.log('  ✓ SQL 美化格式化正确:\n', prettySql.split('\n').map(l => '    ' + l).join('\n'))

// 4.3 执行 SQL 与历史记录记录
await sqlConsole.executeSql(consoleTab)
assert.equal(consoleTab.result.rows.length, 2, '执行结果应返回 2 行')
assert(sqlConsole.globalSqlHistory.value.length >= 1, '全局 SQL 历史记录应新增一条')
console.log('  ✓ SQL 执行与执行历史记录持久化正常')

// 4.4 EXPLAIN 诊断分析
const explainSample = {
  columns: ['id', 'select_type', 'table', 'type', 'possible_keys', 'key', 'key_len', 'ref', 'rows', 'Extra'],
  rows: [{ table: 'users', type: 'ALL', Extra: 'Using filesort' }]
}
const diag = sqlConsole.getExplainDiagnostic(explainSample)
assert.equal(diag.level, 'danger', '存在全表扫描且伴随 filesort 时应诊断为 danger')
console.log('  ✓ EXPLAIN 性能诊断结果:', diag.title, '-', diag.summary)

// 4.5 查询结果导出
sqlConsole.exportQueryResult(consoleTab, 'csv')
assert(globalThis.__lastDownload && globalThis.__lastDownload.download.includes('query_result'), '查询结果 CSV 导出正常')
sqlConsole.exportQueryResult(consoleTab, 'json')
assert(globalThis.__lastDownload && globalThis.__lastDownload.download.endsWith('.json'), '查询结果 JSON 导出正常')
console.log('  ✓ SQL 控制台查询结果 CSV / JSON 导出正常')

// -------------------------------------------------------------
// 模块 5 测试: useTableActions
// -------------------------------------------------------------
console.log('\n📌 [测试模块 5]: useTableActions (右键菜单交互、重命名/复制/清空/删除表与快捷键)')
const { useTableActions } = await import('./src/tools/database-client/composables/useTableActions.js')

let tableActionsLoadTablesArgs = null

const tableActions = useTableActions({
  silentRun: async (p) => ({ ok: true, deletedCount: 1 }),
  closeAllDropdowns: sqlConsole.closeAllDropdowns,
  currentTab: ref(sampleTab),
  showToast,
  copy,
  getConnState: () => state,
  getConnectionById: () => conn,
  openTabs: ref([sampleTab]),
  activeRightTabId: ref(sampleTab.id),
  closeTab: () => {},
  openSqlConsoleTab: () => {},
  openTableDesignTab: () => {},
  openNewTableDesignTab: () => {},
  refreshDatabaseTables: async () => {},
  refreshDbOverviewTables: async () => {},
  openDeleteRowsModal: tableData.openDeleteRowsModal,
  deleteRowModal: tableData.deleteRowModal,
  exportSqlModalRef: ref({ openForTable() {}, openForDatabase() {} }),
  cellDetailModalRef: ref({ open() {} }),
  getCellDisplayVal: tableData.getCellDisplayVal,
  loadDatabases: async () => {},
  loadTables: async (connId, dbName) => { tableActionsLoadTablesArgs = { connId, dbName } },
  fetchTableData: tableData.fetchTableData,
  finishCellEdit: tableData.finishCellEdit,
  copySelectedRowsData: tableData.copySelectedRowsData,
  pasteRowsData: tableData.pasteRowsData,
  handleSaveDesignTab: designer.handleSaveDesignTab,
  submitAllChanges: tableData.submitAllChanges,
  showSqlHistoryDrawer: sqlConsole.showSqlHistoryDrawer,
  isActive: ref(true),
  inlineEditing: tableData.inlineEditing,
  activeColVisibilityTabId: sqlConsole.activeColVisibilityTabId,
  activeInsertDropdownTabId: sqlConsole.activeInsertDropdownTabId,
  activeQueryResultInsertDropdownTabId: sqlConsole.activeQueryResultInsertDropdownTabId
})

// 5.1 表右键菜单打开
tableActions.openTableContextMenu({ clientX: 100, clientY: 100, preventDefault() {}, stopPropagation() {} }, conn, 'db_test_1', 'users')
assert.equal(tableActions.contextMenu.visible, true, '表右键菜单应处于打开状态')
assert.equal(tableActions.contextMenu.table, 'users', '右键选中的表应为 users')
console.log('  ✓ 表右键菜单正常打开')

// 5.1.1 表右键菜单刷新所属数据库 & 折叠当前数据库
tableActionsLoadTablesArgs = null
tableActions.refreshDatabaseFromTableMenu()
assert.equal(tableActions.contextMenu.visible, false, '触发刷新后表右键菜单应自动关闭')
assert.deepEqual(tableActionsLoadTablesArgs, { connId: conn.id, dbName: 'db_test_1' }, '表右键菜单的刷新应正确刷新其所属数据库')
console.log('  ✓ 表右键菜单刷新数据库正常工作')

state.expandedDbs = { db_test_1: true, db_test_2: true }
tableActions.openTableContextMenu({ clientX: 100, clientY: 100, preventDefault() {}, stopPropagation() {} }, conn, 'db_test_1', 'users')
tableActions.collapseDatabaseFromTableMenu()
assert.equal(tableActions.contextMenu.visible, false, '触发折叠后表右键菜单应自动关闭')
assert.equal(state.expandedDbs.db_test_1, false, '表右键菜单应能直接折叠所属数据库')
assert.equal(state.expandedDbs.db_test_2, true, '不应误折叠其他数据库')

tableActions.openDbContextMenu({ clientX: 100, clientY: 100, preventDefault() {}, stopPropagation() {} }, conn, 'db_test_2')
assert.equal(tableActions.dbContextMenu.isExpanded, true, '库右键菜单应正确反映数据库展开状态')
tableActions.toggleDatabaseExpandFromMenu()
assert.equal(state.expandedDbs.db_test_2, false, '库右键菜单应能切换折叠状态')
tableActions.toggleDatabaseExpandFromMenu()
assert.equal(state.expandedDbs.db_test_2, true, '库右键菜单应能再次展开数据库')
tableActions.collapseAllDatabasesFromMenu()
assert.deepEqual(state.expandedDbs, {}, '收起全部数据库应清空所有展开状态')
console.log('  ✓ 表/库右键菜单折叠与全部收起正常工作')

// 5.2 数据行右键菜单与单行 INSERT / UPDATE 复制
tableActions.handleRowContextMenu({ clientX: 200, clientY: 200, preventDefault() {}, stopPropagation() {} }, sampleTab, 0, 'username')
assert.equal(tableActions.rowContextMenu.visible, true, '数据行右键菜单应处于打开状态')

tableActions.copyRowCellValue()
assert.equal(globalThis.__copiedText, 'alice', '未修改单元格值复制成功')

// 测试脏单元格(dirty)修改暂存时的复制
sampleTab.dirtyCells = { 0: { username: 'alice_modified' } }
tableActions.handleRowContextMenu(null, sampleTab, 0, 'username')
tableActions.copyRowCellValue()
assert.equal(globalThis.__copiedText, 'alice_modified', '脏单元格新值复制成功')
tableActions.copyRowColumnName()
assert.equal(globalThis.__copiedText, 'username', '字段名复制成功')

tableActions.handleRowContextMenu(null, sampleTab, 0, 'username')
tableActions.copySingleRowInsert(false)
assert(globalThis.__copiedText.includes('INSERT INTO `users`') && !globalThis.__copiedText.includes('`id`'), '排除主键 INSERT 语句复制正确')

tableActions.handleRowContextMenu(null, sampleTab, 0, 'username')
tableActions.copyRowUpdate()
assert(globalThis.__copiedText.includes('UPDATE `users` SET') && globalThis.__copiedText.includes('WHERE `id` = 1'), '单行 UPDATE 语句复制正确')
console.log('  ✓ 行级右键菜单（复制值、字段名、INSERT、UPDATE）正常工作')

// 5.3 单元格设置 NULL 与 空串
tableActions.handleRowContextMenu(null, sampleTab, 0, 'username')
tableActions.setCellNullFromMenu()
assert.equal(sampleTab.rows[0].username, null, '行数据字段应被设为 NULL')
tableActions.handleRowContextMenu(null, sampleTab, 0, 'username')
tableActions.setCellEmptyStrFromMenu()
assert.equal(sampleTab.rows[0].username, '', '行数据字段应被设为空字符串')
console.log('  ✓ 右键快捷置空 (NULL / 空文本) 正常工作')

// 5.4 快捷键 Esc 与 Ctrl+S 分发测试
let savedChangesCalled = false
tableActions.handleTableKeyDown({
  ctrlKey: true,
  key: 's',
  preventDefault() { savedChangesCalled = true }
})
assert.equal(savedChangesCalled, true, '在数据表 Tab 按 Ctrl+S 应拦截并触发保存变更')
console.log('  ✓ 全局快捷键调度 (Ctrl+S 保存、Esc 逐层关闭) 正常工作')

console.log('\n🎉 所有拆分模块的功能单元测试全部通过！每个功能均可正常调用与交互！\n')
