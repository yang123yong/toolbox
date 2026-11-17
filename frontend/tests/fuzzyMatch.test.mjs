import test from 'node:test'
import assert from 'node:assert/strict'
import { fuzzyMatch, highlightMatch, escapeHtml } from '../src/utils/fuzzyMatch.js'

test('fuzzyMatch handles substring, acronyms, and subsequences', () => {
  // 1. 直接包含与大小写不敏感
  assert.equal(fuzzyMatch('ticket', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('TICKET', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('MySQL', '本地 MySQL 实例'), true)
  assert.equal(fuzzyMatch('ruoyi', 'ruoyi-vue-pro'), true)

  // 2. 子序列模糊匹配 (按顺序出现的字符)
  assert.equal(fuzzyMatch('jtt', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('jt_t', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('su', 'sys_user'), true)
  assert.equal(fuzzyMatch('ifc', 'infra_file_config'), true)

  // 3. 空格分隔多词匹配
  assert.equal(fuzzyMatch('job ticket', 'jobticket_ticket'), true)
  assert.equal(fuzzyMatch('infra config', 'infra_file_config'), true)

  // 4. 中文与注释匹配
  assert.equal(fuzzyMatch('作业', '作业票基础信息表'), true)
  assert.equal(fuzzyMatch('作业票', '作业票基础信息表'), true)
  assert.equal(fuzzyMatch('基础', '作业票基础信息表'), true)

  // 5. 不匹配场景
  assert.equal(fuzzyMatch('xyz', 'jobticket_ticket'), false)
  assert.equal(fuzzyMatch('oracle', '本地 MySQL 实例'), false)
  assert.equal(fuzzyMatch('', 'test'), false)
  assert.equal(fuzzyMatch('test', ''), false)
})

test('highlightMatch generates safe HTML with mark tags', () => {
  const highlighted = highlightMatch('jobticket_ticket', 'ticket')
  assert.ok(highlighted.includes('<mark class="search-highlight">ticket</mark>'))

  const xssText = '<script>alert("xss")</script>'
  const safeHighlight = highlightMatch(xssText, 'alert')
  assert.ok(!safeHighlight.includes('<script>'), '应转义危险 HTML 标签')
  assert.ok(safeHighlight.includes('&lt;script&gt;'))
  assert.ok(safeHighlight.includes('<mark class="search-highlight">alert</mark>'))

  const emptyResult = highlightMatch('', 'test')
  assert.equal(emptyResult, '')
})
