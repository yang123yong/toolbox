import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { ref } from 'vue'
import { useAppNavigation } from '../src/composables/useAppNavigation.js'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

function createNav() {
  const byId = ref({
    a: { id: 'a', name: '工具 A', icon: 'box' },
    b: { id: 'b', name: '工具 B', icon: 'box' },
    c: { id: 'c', name: '工具 C', icon: 'box' },
  })
  return useAppNavigation({
    parsedInitial: { toolId: '', subMode: '' },
    byId,
    licenseStatus: ref({ canUse: true }),
    pushRecent() {},
    showToast() {},
    isStandalone: ref(false),
  })
}

test('标签栏提供右键菜单并正确转发关闭事件', () => {
  const tabBarSource = read('src/components/TabBar.vue')
  const titleBarSource = read('src/components/TitleBar.vue')
  const appSource = read('src/App.vue')

  assert.match(tabBarSource, /@contextmenu\.prevent\.stop="openContextMenu\(\$event, tab\)"/)
  assert.match(tabBarSource, /class="tab-context-menu"/)
  for (const label of ['关闭当前标签', '关闭其他标签', '关闭右侧标签', '关闭全部标签']) {
    assert.ok(tabBarSource.includes(label), `右键菜单缺少「${label}」`)
  }
  assert.match(tabBarSource, /emit\('close-others'/)
  assert.match(tabBarSource, /emit\('close-right'/)
  assert.match(tabBarSource, /window\.addEventListener\('click', closeContextMenu\)/)

  assert.match(titleBarSource, /@close-others="emit\('close-others-tabs', \$event\)"/)
  assert.match(titleBarSource, /@close-right="emit\('close-right-tabs', \$event\)"/)
  assert.match(appSource, /@close-others-tabs="closeOthers"/)
  assert.match(appSource, /@close-right-tabs="closeRight"/)
})

test('closeRight 关闭右侧标签并在活动标签被关闭时切到当前标签', () => {
  const nav = createNav()
  nav.openTool('a')
  nav.openTool('b')
  nav.openTool('c')
  assert.equal(nav.activeTabId.value, 'c')

  nav.closeRight('a')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a']
  )
  assert.equal(nav.activeTabId.value, 'a')
  assert.equal(nav.activeId.value, 'a')

  // 最右侧标签没有可关闭项，状态不变
  nav.openTool('b')
  nav.selectTab('a')
  nav.closeRight('b')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b']
  )
  assert.equal(nav.activeTabId.value, 'a')
})

test('closeRight 不影响位于保留范围内的活动标签', () => {
  const nav = createNav()
  nav.openTool('a')
  nav.openTool('b')
  nav.openTool('c')
  nav.selectTab('a')

  nav.closeRight('b')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b']
  )
  assert.equal(nav.activeTabId.value, 'a')

  // 不存在的标签不产生副作用
  nav.closeRight('missing')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b']
  )
})

test('closeOthers 仅保留目标标签，不存在的标签不清空列表', () => {
  const nav = createNav()
  nav.openTool('a')
  nav.openTool('b')
  nav.openTool('c')

  nav.closeOthers('missing')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b', 'c']
  )

  nav.closeOthers('b')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['b']
  )
  assert.equal(nav.activeTabId.value, 'b')
})
