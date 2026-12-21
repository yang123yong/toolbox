import test from 'node:test'
import assert from 'node:assert/strict'
import { createRenderer } from 'vue'
import { useTabDiscardGuard } from '../src/composables/useTabDiscardGuard.js'

const renderer = createRenderer({
  createElement: () => ({}),
  createText: () => ({}),
  createComment: () => ({}),
  insert() {},
  remove() {},
  setText() {},
  setElementText() {},
  parentNode() {},
  nextSibling() {},
  patchProp() {},
})

function mountWithRegistry(registry, tabId, guard) {
  const app = renderer.createApp({
    setup() {
      useTabDiscardGuard(tabId, guard)
      return () => null
    },
  })
  if (registry !== undefined) app.provide('tabDiscardRegistry', registry)
  app.mount({})
  return app
}

test('注册卸载保护并在组件卸载时注销', () => {
  const entries = []
  const registry = {
    register(tabId, guard) {
      entries.push({ tabId, guard })
      return () => {
        const index = entries.findIndex((entry) => entry.tabId === tabId)
        if (index >= 0) entries.splice(index, 1)
      }
    },
  }
  const guard = () => true
  const app = mountWithRegistry(registry, 'tab-1', guard)
  assert.equal(entries.length, 1)
  assert.equal(entries[0].tabId, 'tab-1')
  assert.equal(entries[0].guard, guard)
  app.unmount()
  assert.equal(entries.length, 0)
})

test('缺少注册表或注册函数时安全忽略', () => {
  const guard = () => true
  assert.doesNotThrow(() => mountWithRegistry(undefined, 'tab-none', guard).unmount())
  assert.doesNotThrow(() => mountWithRegistry({}, 'tab-empty', guard).unmount())

  let called = 0
  const registry = { register() { called++ } }
  const app = mountWithRegistry(registry, 'tab-no-unregister', guard)
  assert.equal(called, 1)
  assert.doesNotThrow(() => app.unmount())
})
