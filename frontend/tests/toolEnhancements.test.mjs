import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { nextTick, ref } from 'vue'
import { clearToolLink, consumeToolLink, peekToolLink, sendToTool } from '../src/composables/useToolLink.js'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

// 为 Redis 键浏览器模块提供最小 localStorage 环境后再动态导入
const store = new Map()
globalThis.window = {
  localStorage: {
    getItem: (k) => (store.has(k) ? store.get(k) : null),
    setItem: (k, v) => store.set(k, String(v)),
    removeItem: (k) => store.delete(k),
  },
}
globalThis.localStorage = globalThis.window.localStorage
const { VISIBLE_PAGE_SIZE, buildKeyTree, useKeyBrowser } = await import(
  '../src/tools/redis-client/composables/useKeyBrowser.js'
)

test('useToolLink 投递、查询与一次性消费', () => {
  clearToolLink()
  assert.equal(consumeToolLink('text-diff'), null)

  sendToTool('text-diff', '{"a":1}', { label: 'JSON 格式化' })
  assert.deepEqual(peekToolLink('text-diff'), {
    toolId: 'text-diff',
    text: '{"a":1}',
    label: 'JSON 格式化',
    ts: peekToolLink('text-diff').ts,
  })
  // 非目标工具不消费
  assert.equal(consumeToolLink('quick-notepad'), null)
  assert.ok(peekToolLink('text-diff'))

  const link = consumeToolLink('text-diff')
  assert.equal(link.text, '{"a":1}')
  assert.equal(link.label, 'JSON 格式化')
  // 消费后清空，避免重复投递
  assert.equal(consumeToolLink('text-diff'), null)
  assert.equal(peekToolLink('text-diff'), null)

  sendToTool('', 'ignored')
  assert.equal(consumeToolLink('text-diff'), null)
  clearToolLink()
})

test('四个工具均接入拖拽文件打开并渲染提示遮罩', () => {
  const checks = [
    ['src/tools/json-formatter/JSONFormatter.vue', 'handleDropFile', '载入 JSON 文件'],
    ['src/tools/text-diff/TextDiffTool.vue', 'handleDropFiles', '松开鼠标：拖入 1 个文件'],
    ['src/tools/hash-calc/HashCalcTool.vue', 'handleDropFile', '计算该文件的哈希摘要'],
    ['src/tools/hex-convert/HexConvertTool.vue', 'handleDropFile', '将文件字节转换为 16 进制'],
  ]
  for (const [file, handler, overlayText] of checks) {
    const source = read(file)
    assert.match(source, /@dragover\.prevent/, `${file} 缺少 dragover 处理`)
    assert.match(source, /@drop\.prevent/, `${file} 缺少 drop 处理`)
    assert.ok(source.includes(handler), `${file} 缺少 ${handler}`)
    assert.ok(source.includes('drop-file-overlay'), `${file} 缺少拖拽遮罩`)
    assert.ok(source.includes(overlayText), `${file} 缺少拖拽提示文案`)
  }
})

test('发送到菜单接入 JSON 与哈希工具，目标工具会消费投递内容', () => {
  const jsonSource = read('src/tools/json-formatter/JSONFormatter.vue')
  const hashSource = read('src/tools/hash-calc/HashCalcTool.vue')
  const diffSource = read('src/tools/text-diff/TextDiffTool.vue')
  const notepadSource = read('src/tools/quick-notepad/QuickNotepadTool.vue')

  assert.match(jsonSource, /<SendToMenu/)
  assert.match(jsonSource, /sendToTool\(toolId, content/)
  assert.match(hashSource, /<SendToMenu/)
  assert.match(hashSource, /sendToTool\(toolId, allSummaryText\.value/)

  assert.match(diffSource, /consumeToolLink\('text-diff'\)/)
  assert.match(diffSource, /state\.original = link\.text/)
  assert.match(notepadSource, /consumeToolLink\('quick-notepad'\)/)
  assert.match(notepadSource, /content: link\.text/)
})

test('备份设置使用自绘确认弹窗替代原生 window.confirm', () => {
  const backupSource = read('src/components/settings/SettingsBackupTab.vue')
  assert.doesNotMatch(backupSource, /window\.confirm\(/)
  assert.match(backupSource, /<ConfirmDialog/)
  assert.match(backupSource, /askConfirm\(/)

  const settingsModalSource = read('src/components/ToolSettingsModal.vue')
  assert.match(settingsModalSource, /confirm-dialog-backdrop/)
})

test('buildKeyTree 按冒号命名空间构建多层树并统计数量', () => {
  const tree = buildKeyTree([
    { key: 'top', type: 'string', ttl: -1 },
    { key: 'user:1:name', type: 'string', ttl: -1 },
    { key: 'user:1:age', type: 'string', ttl: -1 },
    { key: 'user:2:name', type: 'string', ttl: -1 },
  ])
  assert.equal(tree.totalCount, 4)
  assert.equal(tree.keys.length, 1)
  assert.equal(tree.keys[0].key, 'top')
  assert.equal(tree.children.user.totalCount, 3)
  assert.equal(tree.children.user.children['1'].totalCount, 2)
  assert.equal(tree.children.user.children['1'].keys.length, 2)
  assert.equal(tree.children.user.children['2'].keys.length, 1)
  assert.equal(buildKeyTree([]).totalCount, 0)
})

test('Redis 键列表分批渲染窗口与显示更多逻辑', async () => {
  const browser = useKeyBrowser({
    runner: {},
    silentRun: async () => null,
    showToast() {},
    isConnected: ref(true),
  })

  browser.keyList.value = Array.from({ length: VISIBLE_PAGE_SIZE * 2 + 5 }, (_, i) => ({
    key: `user:${i}`,
    type: 'string',
    ttl: -1,
  }))
  assert.equal(browser.visibleKeyList.value.length, VISIBLE_PAGE_SIZE)
  assert.equal(browser.hasMoreVisible.value, true)
  assert.equal(browser.keyTree.value.totalCount, VISIBLE_PAGE_SIZE)

  browser.showMoreVisible()
  assert.equal(browser.visibleKeyList.value.length, VISIBLE_PAGE_SIZE * 2)
  assert.equal(browser.hasMoreVisible.value, true)

  browser.showMoreVisible()
  assert.equal(browser.visibleKeyList.value.length, VISIBLE_PAGE_SIZE * 2 + 5)
  assert.equal(browser.hasMoreVisible.value, false)

  // 输入过滤词后重置显示窗口
  browser.keyFilter.value = 'user:'
  await nextTick()
  assert.equal(browser.visibleKeyList.value.length, VISIBLE_PAGE_SIZE)
})
