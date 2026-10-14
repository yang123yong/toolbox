// 业务逻辑组合式函数：负责可视化表设计器的列类型推导、默认长度映射、索引联动与 ALTER TABLE 变更差量 DDL 生成算法
import { reactive, nextTick } from 'vue'

export const MYSQL_DEFAULT_LENGTH_MAP = {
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

export const MYSQL_NO_LENGTH_TYPES = new Set([
  'TEXT', 'MEDIUMTEXT', 'LONGTEXT', 'TINYTEXT',
  'BLOB', 'LONGBLOB', 'MEDIUMBLOB', 'TINYBLOB',
  'JSON', 'DATE', 'DATETIME', 'TIMESTAMP', 'TIME', 'YEAR',
  'BOOLEAN', 'BOOL', 'FLOAT', 'DOUBLE',
  'GEOMETRY', 'POINT', 'LINESTRING', 'POLYGON'
])

export const MYSQL_TYPE_GROUPS = [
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

export const ALL_KNOWN_MYSQL_TYPES = new Set(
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

export const MYSQL_INDEX_TYPES = ['INDEX', 'UNIQUE', 'FULLTEXT']
export const MYSQL_ENGINES = ['InnoDB', 'MyISAM', 'MEMORY']
export const MYSQL_CHARSETS = [
  { charset: 'utf8mb4', collation: 'utf8mb4_general_ci' },
  { charset: 'utf8mb4', collation: 'utf8mb4_unicode_ci' },
  { charset: 'utf8', collation: 'utf8_general_ci' },
  { charset: 'latin1', collation: 'latin1_swedish_ci' },
  { charset: 'ascii', collation: 'ascii_general_ci' },
]




export function useTableDesigner({
  openTabs,
  activeRightTabId,
  silentRun,
  executeToolAction,
  loadTables,
  selectedTreeKey,
  showToast,
  getConnState,
}) {
  const runAction = executeToolAction || silentRun
function onDesignColumnNameChange(tab, col) {
  if (!col || !col.name) return
  const name = col.name.trim().toLowerCase()

  if (name === 'id') {
    col.type = 'BIGINT'
    col.length = '20'
    col.isPrimaryKey = true
    col.isAutoInc = true
    col.isNullable = false
    col.defaultVal = ''
    col.comment = col.comment || '主键ID'
    return
  }
  if (name.endsWith('_id') || name.endsWith('id')) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'BIGINT'
      col.length = '20'
      col.isNullable = false
      col.defaultVal = '0'
    }
    return
  }
  if (/^(status|state|is_|has_|flag|type)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'TINYINT'
      col.length = '1'
      col.defaultVal = '0'
      col.isNullable = false
    }
    return
  }
  if (/(price|amount|money|cost|balance|fee|total)/.test(name)) {
    if (!col.type || col.type === 'VARCHAR') {
      col.type = 'DECIMAL'
      col.length = '10,2'
      col.defaultVal = '0.00'
      col.isNullable = false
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
    col.isNullable = false
    if (!/INT/i.test(col.type)) {
      col.type = 'BIGINT'
      col.length = '20'
    }
  }
}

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
  if (selectedTreeKey) {
    selectedTreeKey.value = `${conn.id}:${dbName}:${tableName}`
  }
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
    const res = await runAction({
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
      await runAction({
        action: 'exec-sql',
        connId: tab.connId,
        database: tab.database,
        sql: sql,
      })
    }

    showToast(tab.isNew ? '数据表创建成功！' : '表结构与索引保存成功！', 'success')
    tab.previewModal.visible = false

    // 刷新左侧库的表清单
    if (typeof loadTables === 'function') {
      loadTables(tab.connId, tab.database)
    }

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



function moveDesignColumn(tab, idx, direction) {
  if (direction === 'up' || direction === -1) {
    moveDesignColumnUp(tab, idx);
  } else {
    moveDesignColumnDown(tab, idx);
  }
}

function toggleIndexColumn(idx, colName) {
  toggleIndexColumnSelection(idx, colName);
}


function generateTableDDL(tab) {
  return generateDesignSql(tab);
}

function generateAlterTableDDL(tab) {
  return generateDesignSql(tab);
}

function applyDesignChanges(tab) {
  return handleSaveDesignTab(tab);
}

  return {
    MYSQL_DEFAULT_LENGTH_MAP,
    MYSQL_NO_LENGTH_TYPES,
    MYSQL_TYPE_GROUPS,
    MYSQL_ENGINES,
    MYSQL_INDEX_TYPES,
    MYSQL_CHARSETS,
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
  }
}
