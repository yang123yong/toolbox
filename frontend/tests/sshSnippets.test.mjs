import test from 'node:test'
import assert from 'node:assert/strict'

// Mock localStorage
const store = new Map()
globalThis.localStorage = {
  getItem(key) {
    return store.has(key) ? store.get(key) : null
  },
  setItem(key, value) {
    store.set(key, String(value))
  },
  removeItem(key) {
    store.delete(key)
  },
  clear() {
    store.clear()
  },
}
globalThis.window = {
  addEventListener() {},
  removeEventListener() {},
  localStorage: globalThis.localStorage,
}

import { useSSHSnippets } from '../src/tools/ssh-client/composables/useSSHSnippets.js'

test('useSSHSnippets initializes with default snippets and saves them', () => {
  store.clear()
  const toasts = []
  const { snippets, groups } = useSSHSnippets({
    showToast: (msg, type) => toasts.push({ msg, type }),
  })

  assert.ok(snippets.value.length > 0)
  assert.ok(groups.value.includes('全部'))
  assert.ok(groups.value.includes('日志排查'))
  assert.ok(store.has('toolbox.ssh.snippets'))
})

test('useSSHSnippets correctly updates a snippet with title, command and patch', () => {
  store.clear()
  const toasts = []
  const { snippets, updateSnippet } = useSSHSnippets({
    showToast: (msg, type) => toasts.push({ msg, type }),
  })

  const target = snippets.value[0]
  const targetId = target.id
  const originalTitle = target.title

  // 模拟补丁更新
  const patch = {
    title: '自定义修改后的标题',
    command: 'tail -n 500 -f {{custom_file}}',
    group: '自定义分组',
    description: '新描述说明',
  }

  const success = updateSnippet(targetId, patch)
  assert.equal(success, true)

  // 验证内存状态已更新
  const updated = snippets.value.find((s) => s.id === targetId)
  assert.equal(updated.title, '自定义修改后的标题')
  assert.equal(updated.command, 'tail -n 500 -f {{custom_file}}')
  assert.equal(updated.group, '自定义分组')
  assert.equal(updated.description, '新描述说明')
  assert.ok(updated.updatedAt > 0)

  // 验证本地存储也已同步更新
  const raw = store.get('toolbox.ssh.snippets')
  const savedList = JSON.parse(raw)
  const savedItem = savedList.find((s) => s.id === targetId)
  assert.equal(savedItem.title, '自定义修改后的标题')
  assert.equal(savedItem.command, 'tail -n 500 -f {{custom_file}}')

  // 验证 toast 提示
  assert.ok(toasts.some((t) => t.msg === '指令已保存修改' && t.type === 'success'))
})

test('useSSHSnippets rejects update with undefined or null patch', () => {
  store.clear()
  const { snippets, updateSnippet } = useSSHSnippets()

  const target = snippets.value[0]
  const targetId = target.id
  const originalTitle = target.title

  const res1 = updateSnippet(targetId, undefined)
  assert.equal(res1, false)

  const res2 = updateSnippet(targetId, null)
  assert.equal(res2, false)

  const current = snippets.value.find((s) => s.id === targetId)
  assert.equal(current.title, originalTitle)
})

test('useSSHSnippets extracts and replaces template parameters', () => {
  const { extractParams, replaceParams } = useSSHSnippets()

  const cmd = 'docker logs -f --tail {{lines}} {{container_name}}'
  const params = extractParams(cmd)
  assert.deepEqual(params, ['lines', 'container_name'])

  const replaced = replaceParams(cmd, {
    lines: '200',
    container_name: 'my-nginx',
  })
  assert.equal(replaced, 'docker logs -f --tail 200 my-nginx')
})
