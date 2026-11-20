import test from 'node:test'
import assert from 'node:assert/strict'
import { computed, nextTick } from 'vue'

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

import { usePreferences, DEFAULT_VISIBLE_TOOLS } from '../src/composables/usePreferences.js'

test('pet-care tool is in DEFAULT_VISIBLE_TOOLS', () => {
  assert.ok(DEFAULT_VISIBLE_TOOLS.includes('pet-care'), 'DEFAULT_VISIBLE_TOOLS should include pet-care')
})

test('desktop pet launch button visibility is bound to pet-care visibility', async () => {
  store.clear()
  const { isToolVisible, setToolVisible, resetVisibleTools, visibleTools } = usePreferences()

  // 1. 默认状态：宠物小窝/小屋在可见列表中，桌宠按钮显示
  resetVisibleTools()
  const isPetCareVisible = computed(() => {
    return typeof isToolVisible === 'function' ? isToolVisible('pet-care') : true
  })

  assert.equal(isToolVisible('pet-care'), true)
  assert.equal(isPetCareVisible.value, true, '桌宠按钮应在宠物小屋可见时显示')

  // 2. 隐藏宠物小屋工具：桌宠按钮联动隐藏
  setToolVisible('pet-care', false)
  await nextTick()

  assert.equal(isToolVisible('pet-care'), false)
  assert.equal(isPetCareVisible.value, false, '桌宠按钮应在宠物小屋隐藏时联动隐藏')

  // 3. 重新显示宠物小屋工具：桌宠按钮重新显示
  setToolVisible('pet-care', true)
  await nextTick()

  assert.equal(isToolVisible('pet-care'), true)
  assert.equal(isPetCareVisible.value, true, '桌宠按钮应在宠物小屋重新显示时恢复可见')
})
