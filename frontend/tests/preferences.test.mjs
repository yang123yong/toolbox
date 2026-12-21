import test from 'node:test'
import assert from 'node:assert/strict'
import { nextTick } from 'vue'

const store = new Map()
const storageListeners = []
const documentAttrs = new Map()
const documentClasses = new Set()

globalThis.localStorage = {
  getItem: (key) => (store.has(key) ? store.get(key) : null),
  setItem: (key, value) => { store.set(key, String(value)) },
  removeItem: (key) => { store.delete(key) },
  clear: () => { store.clear() },
}

globalThis.window = {
  localStorage: globalThis.localStorage,
  addEventListener(type, listener) {
    if (type === 'storage') storageListeners.push(listener)
  },
  removeEventListener() {},
}

globalThis.document = {
  documentElement: {
    setAttribute: (name, value) => { documentAttrs.set(name, value) },
    classList: {
      add: (...names) => names.forEach((name) => documentClasses.add(name)),
      remove: (...names) => names.forEach((name) => documentClasses.delete(name)),
    },
  },
}

const { DEFAULT_VISIBLE_TOOLS, reloadPreferences, usePreferences } = await import('../src/composables/usePreferences.js')

async function resetEnvironment(initial = {}) {
  store.clear()
  Object.entries(initial).forEach(([key, value]) => store.set(key, value))
  reloadPreferences()
  await nextTick()
  return usePreferences()
}

test('收藏与最近使用：去重、置顶、上限与清理', async () => {
  const p = await resetEnvironment()
  p.toggleFavorite('')
  assert.deepEqual([...p.favorites.value], [])
  p.toggleFavorite('a')
  p.toggleFavorite('b')
  assert.deepEqual([...p.favorites.value], ['b', 'a'])
  assert.equal(p.isFavorite('a'), true)
  assert.equal(p.isFavorite('missing'), false)
  p.toggleFavorite('b')
  assert.deepEqual([...p.favorites.value], ['a'])
  await nextTick()
  assert.deepEqual(JSON.parse(store.get('toolbox.preferences.favorites')), ['a'])

  p.pushRecent('')
  assert.deepEqual([...p.recent.value], [])
  p.pushRecent('a')
  p.pushRecent('b')
  p.pushRecent('a')
  assert.deepEqual([...p.recent.value], ['a', 'b'])
  for (let i = 0; i < 15; i++) p.pushRecent(`tool-${i}`)
  assert.equal(p.limit, 12)
  assert.equal(p.recent.value.length, p.limit)
  assert.equal(p.recent.value[0], 'tool-14')
  assert.ok(!p.recent.value.includes('a'))
  await nextTick()
  assert.deepEqual(JSON.parse(store.get('toolbox.preferences.recent')), [...p.recent.value])

  p.clearRecent()
  assert.deepEqual([...p.recent.value], [])
  await nextTick()
  assert.deepEqual(JSON.parse(store.get('toolbox.preferences.recent')), [])

  // prune 清理已下线的收藏与最近使用
  p.toggleFavorite('gone')
  p.toggleFavorite('keep')
  p.pushRecent('gone')
  p.pushRecent('keep')
  p.prune(['keep', 'other'])
  assert.deepEqual([...p.favorites.value], ['keep'])
  assert.deepEqual([...p.recent.value], ['keep'])
  p.prune(null)
  p.prune([])
  assert.deepEqual([...p.favorites.value], ['keep'])
})

test('可见工具：切换、全选、恢复默认与 prune 自动并入新工具', async () => {
  const p = await resetEnvironment()
  assert.deepEqual([...p.visibleTools.value], [...DEFAULT_VISIBLE_TOOLS])
  assert.equal(p.isToolVisible('code-editor'), true)
  assert.equal(p.isToolVisible('missing-tool'), false)

  p.setToolVisible('', true)
  p.setToolVisible('new-tool', true)
  assert.equal(p.isToolVisible('new-tool'), true)
  p.setToolVisible('code-editor', false)
  assert.equal(p.isToolVisible('code-editor'), false)
  p.setToolVisible('code-editor', true)
  assert.equal(p.isToolVisible('code-editor'), true)
  p.setToolVisible('never-added', false)
  assert.equal(p.isToolVisible('never-added'), false)
  p.setToolVisible('new-tool', true)
  assert.equal(p.visibleTools.value.filter((id) => id === 'new-tool').length, 1)

  p.setAllToolsVisible(['a', 'b', 'a'], true)
  assert.deepEqual([...p.visibleTools.value], ['a', 'b'])
  p.setAllToolsVisible(['a', 'b'], false)
  assert.deepEqual([...p.visibleTools.value], [])
  p.resetVisibleTools()
  assert.deepEqual([...p.visibleTools.value], [...DEFAULT_VISIBLE_TOOLS])
  await nextTick()
  assert.deepEqual(JSON.parse(store.get('toolbox.preferences.visible_tools_v4')), [...DEFAULT_VISIBLE_TOOLS])

  // 首次迁移保留既有选择，之后新增工具自动并入
  const migrated = await resetEnvironment({ 'toolbox.preferences.visible_tools_v4': JSON.stringify(['a']) })
  migrated.prune(['a', 'b'])
  assert.deepEqual([...migrated.visibleTools.value], ['a'])
  assert.deepEqual(JSON.parse(store.get('toolbox.preferences.known_tools_v1')), ['a', 'b'])
  migrated.prune(['a', 'b', 'c'])
  assert.deepEqual([...migrated.visibleTools.value], ['a', 'c'])
  migrated.prune(['a', 'b', 'c'])
  assert.deepEqual([...migrated.visibleTools.value], ['a', 'c'])
})

test('主题、折叠、紧凑标题栏、关闭行为与恢复会话偏好持久化', async () => {
  const p = await resetEnvironment()
  assert.equal(p.theme.value, 'dark')
  assert.equal(documentAttrs.get('data-theme'), 'dark')
  assert.equal(documentClasses.has('theme-dark'), true)

  p.toggleTheme()
  assert.equal(p.theme.value, 'light')
  await nextTick()
  assert.equal(documentAttrs.get('data-theme'), 'light')
  assert.equal(documentClasses.has('theme-light'), true)
  assert.equal(documentClasses.has('theme-dark'), false)
  p.setTheme('invalid')
  assert.equal(p.theme.value, 'light')
  p.setTheme('dark')
  assert.equal(p.theme.value, 'dark')
  await nextTick()
  assert.equal(store.get('toolbox.preferences.theme'), 'dark')

  assert.equal(p.collapsed.value, false)
  p.toggleCollapsed()
  await nextTick()
  assert.equal(p.collapsed.value, true)
  assert.equal(store.get('toolbox.nav.collapsed'), '1')
  p.toggleCollapsed()
  await nextTick()
  assert.equal(store.get('toolbox.nav.collapsed'), '0')

  assert.equal(p.compactHeader.value, true)
  p.setCompactHeader(false)
  await nextTick()
  assert.equal(p.compactHeader.value, false)
  assert.equal(store.get('toolbox.preferences.compact_header'), '0')
  p.toggleCompactHeader()
  await nextTick()
  assert.equal(p.compactHeader.value, true)
  assert.equal(store.get('toolbox.preferences.compact_header'), '1')

  assert.equal(p.closeAction.value, 'ask')
  p.setCloseAction('minimize')
  await nextTick()
  assert.equal(store.get('toolbox.preferences.close_action'), 'minimize')
  p.setCloseAction('quit')
  await nextTick()
  assert.equal(store.get('toolbox.preferences.close_action'), 'quit')

  assert.equal(p.restoreSession.value, true)
  p.setRestoreSession(false)
  await nextTick()
  assert.equal(store.get('toolbox.preferences.restore_session'), '0')
  p.toggleRestoreSession()
  await nextTick()
  assert.equal(p.restoreSession.value, true)
  assert.equal(store.get('toolbox.preferences.restore_session'), '1')

  // 从存储读取既有偏好
  const restored = await resetEnvironment({
    'toolbox.preferences.theme': 'light',
    'toolbox.nav.collapsed': '1',
    'toolbox.preferences.compact_header': '0',
    'toolbox.preferences.close_action': 'quit',
    'toolbox.preferences.restore_session': '0',
  })
  assert.equal(restored.theme.value, 'light')
  assert.equal(restored.collapsed.value, true)
  assert.equal(restored.compactHeader.value, false)
  assert.equal(restored.closeAction.value, 'quit')
  assert.equal(restored.restoreSession.value, false)
  assert.equal(documentAttrs.get('data-theme'), 'light')
})

test('reloadPreferences 热更新偏好并响应 storage 事件', async () => {
  const p = await resetEnvironment()
  assert.equal(storageListeners.length, 1)
  store.set('toolbox.preferences.theme', 'light')
  store.set('toolbox.preferences.favorites', JSON.stringify(['x']))
  store.set('toolbox.preferences.recent', JSON.stringify(['y']))
  store.set('toolbox.preferences.close_action', 'quit')
  reloadPreferences()
  assert.equal(p.theme.value, 'light')
  assert.deepEqual([...p.favorites.value], ['x'])
  assert.deepEqual([...p.recent.value], ['y'])
  assert.equal(p.closeAction.value, 'quit')
  await nextTick()

  // 非相关键不触发重载，key 为 null 时重载
  store.set('toolbox.preferences.theme', 'dark')
  storageListeners.forEach((listener) => listener({ key: 'toolbox.unrelated' }))
  assert.equal(p.theme.value, 'light')
  storageListeners.forEach((listener) => listener({ key: null }))
  assert.equal(p.theme.value, 'dark')
  assert.equal(documentAttrs.get('data-theme'), 'dark')
})
