import test from 'node:test'
import assert from 'node:assert/strict'
import { fuzzyMatch, escapeHtml } from '../src/utils/fuzzyMatch.js'

test('fuzzyMatch handles continuous substring and multi-word matching', () => {
  // 1. 直接包含与大小写不敏感
  assert.equal(fuzzyMatch('ticket', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('TICKET', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('MySQL', '本地 MySQL 实例'), true)
  assert.equal(fuzzyMatch('ruoyi', 'ruoyi-vue-pro'), true)

  // 2. 空格分隔多词匹配 (每个词都必须为连续包含子串)
  assert.equal(fuzzyMatch('job ticket', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('infra config', 'infra_file_config'), true)

  // 3. 中文与注释匹配
  assert.equal(fuzzyMatch('作业', '作业票基础信息表'), true)
  assert.equal(fuzzyMatch('作业票', '作业票基础信息表'), true)
  assert.equal(fuzzyMatch('基础', '作业票基础信息表'), true)

  // 4. 不再支持非连续字符子序列匹配 (例如 ruo 不能匹配 role_function, jtt 不能匹配 jobticket_ticket)
  assert.equal(fuzzyMatch('ruo', 'role_function'), false, 'ruo 绝不能误匹配 role_function')
  assert.equal(fuzzyMatch('ruo', 'labor_builder'), false, 'ruo 绝不能误匹配 labor_builder')
  assert.equal(fuzzyMatch('jtt', 'jobticket_ticket'), false, '子序列 jtt 不应匹配 jobticket_ticket')
  assert.equal(fuzzyMatch('su', 'sys_user'), false, '子序列 su 不应匹配 sys_user')

  // 5. 不匹配场景
  assert.equal(fuzzyMatch('xyz', 'jobticket_ticket'), false)
  assert.equal(fuzzyMatch('oracle', '本地 MySQL 实例'), false)
  assert.equal(fuzzyMatch('', 'test'), false)
  assert.equal(fuzzyMatch('test', ''), false)
})

test('escapeHtml escapes dangerous characters', () => {
  const xssText = '<script>alert("xss")</script>'
  const safe = escapeHtml(xssText)
  assert.ok(!safe.includes('<script>'))
  assert.ok(safe.includes('&lt;script&gt;'))
})
