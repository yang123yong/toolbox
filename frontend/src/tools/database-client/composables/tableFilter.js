// tableFilter.js: 数据表格可视化 WHERE 筛选器的规则构建、日期规范化与 SQL 条件拼装
export const FILTER_OPERATORS = [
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

// 转义 SQL 标识符（反引号包裹，内部反引号双写），兼容 MySQL 与 SQLite
export function escapeSqlIdent(name) {
  return '`' + String(name ?? '').replace(/`/g, '``') + '`'
}

// 按数据库方言转义 SQL 字符串字面量内容：
// SQLite / 标准 SQL 使用双单引号；MySQL / MariaDB 默认启用反斜杠转义，需同时转义反斜杠与单引号
export function escapeSqlLiteral(val, dbType = '') {
  const s = String(val ?? '')
  if (/^sqlite/i.test(String(dbType))) {
    return s.replace(/'/g, "''")
  }
  return s.replace(/\\/g, '\\\\').replace(/'/g, "''")
}

// 将各种格式的日期时间字符串规范化为标准 SQL 格式 'YYYY-MM-DD HH:mm:ss' 或 'YYYY-MM-DD'
export function formatSqlDateTimeString(val) {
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

export function isTimeField(colName, tab) {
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

export function createDefaultRule(tab, col) {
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

export function onRuleColumnChange(rule, tab) {
  const isTime = isTimeField(rule.column, tab)
  rule.useDateComponent = isTime
  if (isTime && !rule.dateMode) {
    rule.dateMode = 'datetime'
  }
}

export function toggleRuleDateComponent(rule) {
  rule.useDateComponent = !rule.useDateComponent
  if (rule.useDateComponent && !rule.dateMode) {
    rule.dateMode = 'datetime'
  }
}

export function toggleRuleDatePrecision(rule) {
  rule.dateMode = rule.dateMode === 'date' ? 'datetime' : 'date'
  if (rule.value && rule.dateMode === 'date' && rule.value.includes('T')) {
    rule.value = rule.value.split('T')[0]
  }
  if (rule.valueTo && rule.dateMode === 'date' && rule.valueTo.includes('T')) {
    rule.valueTo = rule.valueTo.split('T')[0]
  }
}

export function formatSqlDateTime(val, dateMode) {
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

export function toggleFilterPopover(tab) {
  tab.showFilterPopover = !tab.showFilterPopover
  if (tab.showFilterPopover) {
    if (!tab.filterRules || !tab.filterRules.length) {
      tab.filterRules = [createDefaultRule(tab)]
    }
  }
}

export function addFilterRule(tab) {
  if (!tab.filterRules) tab.filterRules = []
  tab.filterRules.push(createDefaultRule(tab))
}

export function removeFilterRule(tab, index) {
  tab.filterRules.splice(index, 1)
  if (!tab.filterRules.length) {
    addFilterRule(tab)
  }
}

export function toggleRuleEnabled(rule) {
  rule.enabled = !rule.enabled
}

export function resetFilterRules(tab) {
  tab.filterRules = [createDefaultRule(tab)]
}

export function buildWhereSql(tab) {
  if (!tab.filterRules || !tab.filterRules.length) return ''
  const activeRules = tab.filterRules.filter(r => r.enabled && r.column)
  if (!activeRules.length) return ''

  const dbType = tab?.dbType || ''
  const escapeLit = (v) => escapeSqlLiteral(v, dbType)
  const simpleOps = new Set(['=', '!=', '>', '>=', '<', '<='])
  const parts = []
  for (const r of activeRules) {
    const colName = r.column
    const colRef = escapeSqlIdent(colName)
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
        parts.push(`${colRef} BETWEEN '${escapeLit(val)}' AND '${escapeLit(valTo)}'`)
      } else if (val !== '') {
        parts.push(`${colRef} >= '${escapeLit(val)}'`)
      } else if (valTo !== '') {
        parts.push(`${colRef} <= '${escapeLit(valTo)}'`)
      }
    } else if (op === 'LIKE') {
      if (val !== '') {
        parts.push(`${colRef} LIKE '%${escapeLit(val)}%'`)
      }
    } else if (op === 'START_WITH') {
      if (val !== '') {
        parts.push(`${colRef} LIKE '${escapeLit(val)}%'`)
      }
    } else if (op === 'END_WITH') {
      if (val !== '') {
        parts.push(`${colRef} LIKE '%${escapeLit(val)}'`)
      }
    } else if (op === 'IN') {
      if (val !== '') {
        const items = val.split(',').map(s => s.trim()).filter(Boolean)
        const inVals = items.map(item => {
          if (!r.useDateComponent && /^-?\d+(\.\d+)?$/.test(item)) return item
          return `'${escapeLit(item)}'`
        }).join(', ')
        if (inVals) {
          parts.push(`${colRef} IN (${inVals})`)
        }
      }
    } else if (simpleOps.has(op)) {
      // =, !=, >, >=, <, <=
      if (val !== '') {
        const colType = (tab.columnTypesMap?.[colName] || '').toUpperCase()
        const isBit = colType === 'BIT' || colType.startsWith('BIT')
        if (isBit) {
          const lowerVal = val.toLowerCase()
          if (lowerVal === '1' || lowerVal === 'true' || lowerVal === "b'1'") {
            parts.push(`${colRef} ${op} 1`)
          } else if (lowerVal === '0' || lowerVal === 'false' || lowerVal === "b'0'") {
            parts.push(`${colRef} ${op} 0`)
          } else if (/^\d+$/.test(val)) {
            parts.push(`${colRef} ${op} ${val}`)
          }
        } else if (!r.useDateComponent && /^-?\d+(\.\d+)?$/.test(val)) {
          parts.push(`${colRef} ${op} ${val}`)
        } else {
          parts.push(`${colRef} ${op} '${escapeLit(val)}'`)
        }
      }
    }
  }

  return parts.join(' AND ')
}

export function getActiveFilterCount(tab) {
  if (!tab || !tab.filterRules) return 0
  return tab.filterRules.filter(r => r.enabled && (r.value?.toString().trim() || ['IS NULL', 'IS NOT NULL'].includes(r.operator))).length
}
