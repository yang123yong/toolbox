import test from 'node:test'
import assert from 'node:assert/strict'
import { ref, nextTick } from 'vue'
import { MAX_ALIVE_TABS, useTabKeepAlive } from '../src/composables/useTabKeepAlive.js'

function makeTabs(ids) {
  return ids.map((id) => ({ id, name: id, icon: 'box' }))
}

test('keeps only the most recently activated tabs alive', async () => {
  const openTabs = ref(makeTabs(['a', 'b', 'c', 'd', 'e', 'f']))
  const activeTabId = ref('home')
  const { aliveIds, visibleTabs } = useTabKeepAlive({ openTabs, activeTabId })

  assert.equal(visibleTabs.value.length, 0)

  for (const id of ['a', 'b', 'c', 'd', 'e', 'f']) {
    activeTabId.value = id
  }
  await nextTick()

  assert.equal(aliveIds.value.length, MAX_ALIVE_TABS)
  assert.deepEqual(aliveIds.value, ['f', 'e', 'd', 'c'])
  // 渲染顺序保持标签栏打开顺序
  assert.deepEqual(
    visibleTabs.value.map((tab) => tab.id),
    ['c', 'd', 'e', 'f']
  )
})

test('session restore mounts only the active tab until others are selected', () => {
  const openTabs = ref([])
  const activeTabId = ref('home')
  const { visibleTabs } = useTabKeepAlive({ openTabs, activeTabId })

  openTabs.value = makeTabs(['a', 'b', 'c', 'd', 'e'])
  activeTabId.value = 'c'
  assert.deepEqual(
    visibleTabs.value.map((tab) => tab.id),
    ['c']
  )

  activeTabId.value = 'a'
  assert.deepEqual(
    visibleTabs.value.map((tab) => tab.id),
    ['a', 'c']
  )
})

test('discard guard protects tabs with active connections or unsaved work', () => {
  const openTabs = ref(makeTabs(['a', 'b', 'c', 'd', 'e']))
  const activeTabId = ref('a')
  const { aliveIds, visibleTabs, registerGuard } = useTabKeepAlive({ openTabs, activeTabId })

  const unregister = registerGuard('a', () => true)
  for (const id of ['b', 'c', 'd', 'e']) {
    activeTabId.value = id
  }

  // 被守卫保护的 a 保留，较旧的 b 被卸载
  assert.ok(visibleTabs.value.some((tab) => tab.id === 'a'))
  assert.deepEqual(aliveIds.value, ['e', 'd', 'c', 'a'])

  unregister()
  openTabs.value.push({ id: 'f', name: 'f', icon: 'box' })
  activeTabId.value = 'f'
  assert.deepEqual(aliveIds.value, ['f', 'e', 'd', 'c'])
})

test('closing tabs removes them from the alive list and trims safely', () => {
  const openTabs = ref(makeTabs(['a', 'b', 'c', 'd', 'e']))
  const activeTabId = ref('a')
  const { aliveIds, visibleTabs } = useTabKeepAlive({ openTabs, activeTabId, maxAlive: 3 })

  activeTabId.value = 'b'
  activeTabId.value = 'c'
  assert.deepEqual(aliveIds.value, ['c', 'b', 'a'])

  openTabs.value = openTabs.value.filter((tab) => tab.id !== 'b')
  assert.deepEqual(aliveIds.value, ['c', 'a'])
  assert.deepEqual(
    visibleTabs.value.map((tab) => tab.id),
    ['a', 'c']
  )

  openTabs.value = []
  activeTabId.value = 'home'
  assert.equal(aliveIds.value.length, 0)
  assert.equal(visibleTabs.value.length, 0)
})
