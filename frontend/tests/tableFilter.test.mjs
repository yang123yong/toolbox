import test from 'node:test'
import assert from 'node:assert/strict'
import {
  escapeSqlIdent,
  escapeSqlLiteral,
  buildWhereSql,
} from '../src/tools/database-client/composables/tableFilter.js'

test('escapeSqlIdent 与 escapeSqlLiteral 按方言转义', () => {
  assert.equal(escapeSqlIdent('we`ird'), '`we``ird`')
  assert.equal(escapeSqlIdent(''), '``')

  // SQLite / 标准 SQL：双单引号，反斜杠保持原样
  assert.equal(escapeSqlLiteral("O'Brien \\ path", 'sqlite'), "O''Brien \\ path")
  assert.equal(escapeSqlLiteral("' OR 1=1 --", 'sqlite3'), "'' OR 1=1 --")

  // MySQL / MariaDB：反斜杠与单引号都需要转义
  assert.equal(escapeSqlLiteral("O'Brien \\ path", 'mysql'), "O''Brien \\\\ path")
  assert.equal(escapeSqlLiteral("\\' OR 1=1 --", 'mariadb'), "\\\\'' OR 1=1 --")
})

test('buildWhereSql 按方言转义字符串并防护 BIT/非法操作符', () => {
  const baseTab = {
    dbType: 'sqlite',
    columnTypesMap: { name: 'TEXT', flag: 'BIT', age: 'INTEGER' },
    filterRules: [
      { enabled: true, column: 'name', operator: 'LIKE', value: "O'Brien\\x" },
    ],
  }
  assert.equal(buildWhereSql(baseTab), "`name` LIKE '%O''Brien\\x%'")

  const mysqlTab = { ...baseTab, dbType: 'mysql' }
  assert.equal(buildWhereSql(mysqlTab), "`name` LIKE '%O''Brien\\\\x%'")

  const multiRuleTab = {
    dbType: 'mysql',
    columnTypesMap: { flag: 'BIT', age: 'INT' },
    filterRules: [
      { enabled: true, column: 'flag', operator: '=', value: "b'1'" },
      { enabled: true, column: 'flag', operator: '=', value: '1 OR 1=1' },
      { enabled: true, column: 'flag', operator: '=', value: '5' },
      { enabled: true, column: 'age', operator: 'IN', value: "1, x'y, 2" },
      { enabled: true, column: 'age', operator: 'BETWEEN', value: "1'", valueTo: "2'" },
    ],
  }
  assert.equal(
    buildWhereSql(multiRuleTab),
    "`flag` = 1 AND `flag` = 5 AND `age` IN (1, 'x''y', 2) AND `age` BETWEEN '1''' AND '2'''",
  )

  const unknownOpTab = {
    dbType: 'mysql',
    columnTypesMap: {},
    filterRules: [
      { enabled: true, column: 'age', operator: '= 1; DROP TABLE x; --', value: '1' },
      { enabled: true, column: 'age', operator: 'IS NULL' },
    ],
  }
  assert.equal(buildWhereSql(unknownOpTab), '`age` IS NULL')
})
