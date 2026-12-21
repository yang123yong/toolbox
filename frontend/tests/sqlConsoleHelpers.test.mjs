import test from 'node:test'
import assert from 'node:assert/strict'
import { findStatementAtCursor, getExplainDiagnostic, formatSqlText } from '../src/tools/database-client/utils/sqlConsoleHelpers.js'

test('findStatementAtCursor 忽略字面量与注释中的分号', () => {
  const sql = "SELECT ';' AS a; SELECT 2 /* ; */; SELECT 3"
  assert.equal(findStatementAtCursor(sql, 0), "SELECT ';' AS a;")
  assert.equal(findStatementAtCursor(sql, sql.indexOf('SELECT 2')), 'SELECT 2 /* ; */;')
  assert.equal(findStatementAtCursor(sql, sql.length), 'SELECT 3')
  assert.equal(findStatementAtCursor('', 0), '')
  assert.equal(findStatementAtCursor('   ', 1), '')

  const quoted = 'SELECT ";" AS a, `x;y` AS b; SELECT 2'
  assert.equal(findStatementAtCursor(quoted, 0), 'SELECT ";" AS a, `x;y` AS b;')
  assert.equal(findStatementAtCursor(quoted, quoted.indexOf('SELECT 2')), 'SELECT 2')

  const commented = 'SELECT 1 -- ;\n; SELECT 2'
  const first = findStatementAtCursor(commented, 0)
  assert.ok(first.includes('SELECT 1'))
  assert.ok(first.endsWith(';'))
  assert.equal(findStatementAtCursor(commented, commented.length), 'SELECT 2')

  assert.equal(findStatementAtCursor('  SELECT 1  ', 3), 'SELECT 1')
  assert.equal(findStatementAtCursor('SELECT 1; SELECT 2;', 5), 'SELECT 1;')
  assert.equal(findStatementAtCursor('SELECT 1; SELECT 2;', 100), 'SELECT 2;')
})

test('getExplainDiagnostic 识别全表扫描与临时表风险', () => {
  assert.equal(getExplainDiagnostic(null), null)
  assert.equal(getExplainDiagnostic({}), null)
  assert.equal(getExplainDiagnostic({ columns: ['type', 'key'], rows: [] }), null)
  assert.equal(getExplainDiagnostic({ columns: ['id', 'name'], rows: [{ id: 1 }] }), null)

  const good = getExplainDiagnostic({
    columns: ['type', 'key', 'Extra'],
    rows: [{ type: 'ref', key: 'PRIMARY', Extra: '' }],
  })
  assert.equal(good.level, 'good')
  assert.equal(good.hasAll, false)
  assert.equal(good.hasFilesort, false)
  assert.equal(good.hasTempTable, false)

  const allOnly = getExplainDiagnostic({
    columns: ['type', 'key', 'Extra'],
    rows: [{ type: 'ALL', key: null, table: 'users', Extra: '' }],
  })
  assert.equal(allOnly.level, 'warning')
  assert.equal(allOnly.hasAll, true)
  assert.deepEqual(allOnly.noIndexRows, ['users'])
  assert.ok(allOnly.summary.includes('users'))

  const filesortOnly = getExplainDiagnostic({
    columns: ['type', 'key', 'Extra'],
    rows: [{ type: 'index', key: 'idx_name', Extra: 'Using filesort' }],
  })
  assert.equal(filesortOnly.level, 'warning')
  assert.equal(filesortOnly.hasFilesort, true)
  assert.equal(filesortOnly.hasAll, false)

  const danger = getExplainDiagnostic({
    columns: ['type', 'key', 'Extra'],
    rows: [{ type: 'ALL', key: null, table: 'orders', Extra: 'Using temporary; Using filesort' }],
  })
  assert.equal(danger.level, 'danger')
  assert.equal(danger.hasAll, true)
  assert.equal(danger.hasFilesort, true)
  assert.equal(danger.hasTempTable, true)
  assert.deepEqual(danger.noIndexRows, ['orders'])

  const upperKeys = getExplainDiagnostic({
    columns: ['type', 'key', 'Extra'],
    rows: [{ TYPE: 'ALL', TABLE: 'legacy', Extra: 'Using temporary' }],
  })
  assert.equal(upperKeys.level, 'danger')
  assert.deepEqual(upperKeys.noIndexRows, ['legacy'])

  const unknownTable = getExplainDiagnostic({
    columns: ['type', 'key', 'Extra'],
    rows: [{ type: 'ALL', Extra: '' }],
  })
  assert.deepEqual(unknownTable.noIndexRows, ['未知表'])
})

test('formatSqlText 大写关键字、子句换行并保护字面量', () => {
  assert.equal(formatSqlText(''), '')
  assert.equal(formatSqlText(null), '')

  const formatted = formatSqlText("select id, name from users where id = 1 and name = 'and from where' order by id desc limit 10")
  assert.ok(formatted.startsWith('SELECT'))
  assert.ok(formatted.includes('\nFROM'))
  assert.ok(formatted.includes('\nWHERE'))
  assert.ok(formatted.includes('\n  AND'))
  assert.ok(formatted.includes('\nORDER BY'))
  assert.ok(formatted.includes('\nLIMIT'))
  assert.ok(formatted.includes("'and from where'"))
  assert.ok(!formatted.includes("'AND FROM WHERE'"))

  const quoted = formatSqlText("select 'select from where' as label")
  assert.ok(quoted.startsWith('SELECT'))
  assert.ok(quoted.includes("'select from where'"))
  assert.ok(quoted.includes(' AS '))

  const update = formatSqlText('update users set name = "x" where id = 1')
  assert.ok(update.includes('UPDATE'))
  assert.ok(update.includes('\nSET'))
  assert.ok(update.includes('\nWHERE'))
  assert.ok(update.includes('"x"'))
})
