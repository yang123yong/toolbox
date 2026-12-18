// 表设计器常量：MySQL 类型分组、默认长度映射、索引/引擎/字符集选项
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
    group: '常用推荐类型 (Common)',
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
    group: '整数数值型 (Numeric)',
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
    group: '字符串与文本型 (String/Text)',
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
    group: '日期与时间型 (Date/Time)',
    types: [
      { value: 'DATETIME', label: 'DATETIME (日期时间, 1000~9999年)' },
      { value: 'TIMESTAMP', label: 'TIMESTAMP (时间戳, 1970~2038年)' },
      { value: 'DATE', label: 'DATE (年月日)' },
      { value: 'TIME', label: 'TIME (时分秒)' },
      { value: 'YEAR', label: 'YEAR (年份)' }
    ]
  },
  {
    group: '二进制与对象 (Binary/Blob)',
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
    group: '空间地理型 (Spatial)',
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

export const MYSQL_INDEX_TYPES = ['INDEX', 'UNIQUE', 'FULLTEXT']
export const MYSQL_ENGINES = ['InnoDB', 'MyISAM', 'MEMORY']
export const MYSQL_CHARSETS = [
  { charset: 'utf8mb4', collation: 'utf8mb4_general_ci' },
  { charset: 'utf8mb4', collation: 'utf8mb4_unicode_ci' },
  { charset: 'utf8', collation: 'utf8_general_ci' },
  { charset: 'latin1', collation: 'latin1_swedish_ci' },
  { charset: 'ascii', collation: 'ascii_general_ci' },
]

export function onDesignColTypeChange(col) {
  if (!col.type) return
  const t = col.type.toUpperCase()
  if (MYSQL_NO_LENGTH_TYPES.has(t)) {
    col.length = ''
  } else if (MYSQL_DEFAULT_LENGTH_MAP[t]) {
    col.length = MYSQL_DEFAULT_LENGTH_MAP[t]
  }
}
