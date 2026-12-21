// SQL 控制台纯函数工具：光标所在语句切分、EXPLAIN 诊断与 SQL 一键格式化
export function findStatementAtCursor(sqlText, cursorPos) {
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
      if (ch === "'" && next === "'") { i++; continue }
      if (ch === '\\') { i++; continue }
      if (ch === "'") inSingleQuote = false
      continue
    }
    if (inDoubleQuote) {
      if (ch === '"' && next === '"') { i++; continue }
      if (ch === '\\') { i++; continue }
      if (ch === '"') inDoubleQuote = false
      continue
    }
    if (inBacktick) {
      if (ch === '`' && next === '`') { i++; continue }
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
    if (ch === "'") { inSingleQuote = true; continue }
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
export function getExplainDiagnostic(result) {
  if (!result || !result.columns || !result.rows || !result.rows.length) return null
  const cols = result.columns.map(c => c.toLowerCase())
  const hasType = cols.includes('type')
  const hasKey = cols.includes('key')
  if (!hasType || !hasKey) return null

  let hasAll = false
  let hasFilesort = false
  let hasTempTable = false
  let noIndexRows = []

  result.rows.forEach(r => {
    const t = String(r.type || r.TYPE || '').toUpperCase()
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

// 格式化 SQL 文本：关键字大写、主要子句换行、AND/OR 缩进
export function formatSqlText(sql) {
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
