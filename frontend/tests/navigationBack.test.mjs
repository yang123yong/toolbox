import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { ref } from 'vue'
import { useAppNavigation } from '../src/composables/useAppNavigation.js'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

function createNav(standalone = false) {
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
    isStandalone: ref(standalone),
  })
}

test('主窗口工具标题栏的返回箭头返回上一个工具并保留工具标签', () => {
  const appSource = read('src/App.vue')
  const toolLayoutSource = read('src/components/ToolLayout.vue')
  const statusBarSource = read('src/components/StatusBar.vue')

  assert.match(appSource, /@back="goBack"/, '主窗口工具组件的 @back 应绑定 goBack')
  assert.doesNotMatch(appSource, /@back="closeTab\(/, '返回箭头不应关闭标签页')
  assert.match(toolLayoutSource, /inject\('previousTool'/)
  assert.match(toolLayoutSource, /:title="backTitle"/)
  assert.match(toolLayoutSource, /返回上一个工具/)
  assert.match(toolLayoutSource, /返回主页/)
  assert.doesNotMatch(statusBarSource, /Esc 返回/, '状态栏不应提示 Esc 返回（Esc 不会关闭标签）')
})

test('goHome 切回主页但保留已打开的工具标签', () => {
  const nav = createNav()

  nav.openTool('a')
  nav.openTool('b')
  nav.selectTab('a')
  assert.equal(nav.activeTabId.value, 'a')

  nav.goHome()
  assert.equal(nav.activeTabId.value, 'home')
  assert.equal(nav.activeId.value, '')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b'],
    '返回主页不应移除已打开标签'
  )

  // 返回后仍可通过标签切回工具，状态保持
  nav.selectTab('b')
  assert.equal(nav.activeTabId.value, 'b')
  assert.equal(nav.activeId.value, 'b')

  // 显式关闭标签仍然正常
  nav.closeTab('b')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a']
  )
})

test('goBack 从工具 B 返回上一个工具 A，再返回则回主页', () => {
  const nav = createNav()

  nav.openTool('a')
  nav.openTool('b')
  assert.equal(nav.activeTabId.value, 'b')
  assert.equal(nav.previousTool.value?.id, 'a')

  nav.goBack()
  assert.equal(nav.activeTabId.value, 'a')
  assert.equal(nav.activeId.value, 'a')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b'],
    '返回上一个工具不应关闭任何标签'
  )
  assert.equal(nav.previousTool.value, null)

  // 没有更早的工具历史时回到主页
  nav.goBack()
  assert.equal(nav.activeTabId.value, 'home')
  assert.equal(nav.activeId.value, '')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a', 'b']
  )
})

test('从主页首次打开工具时没有上一个工具，goBack 回到主页', () => {
  const nav = createNav()

  nav.openTool('a')
  assert.equal(nav.previousTool.value, null)
  nav.goBack()
  assert.equal(nav.activeTabId.value, 'home')
  assert.equal(nav.activeId.value, '')
  assert.deepEqual(
    nav.openTabs.value.map((tab) => tab.id),
    ['a']
  )
})

test('goBack 按工具切换顺序逐级回退（C -> B -> A -> 主页）', () => {
  const nav = createNav()

  nav.openTool('a')
  nav.openTool('b')
  nav.openTool('c')
  assert.equal(nav.previousTool.value?.id, 'b')

  nav.goBack()
  assert.equal(nav.activeTabId.value, 'b')
  assert.equal(nav.previousTool.value?.id, 'a')

  nav.goBack()
  assert.equal(nav.activeTabId.value, 'a')
  assert.equal(nav.previousTool.value, null)

  nav.goBack()
  assert.equal(nav.activeTabId.value, 'home')
})

test('点击标签切换工具同样计入返回历史，重复打开当前工具不产生重复记录', () => {
  const nav = createNav()

  nav.openTool('a')
  nav.openTool('b')
  nav.selectTab('a')
  assert.equal(nav.activeTabId.value, 'a')
  assert.equal(nav.previousTool.value?.id, 'b')

  nav.goBack()
  assert.equal(nav.activeTabId.value, 'b')
  assert.equal(nav.previousTool.value?.id, 'a')

  // 重复打开当前工具不应把当前工具压入历史
  const nav2 = createNav()
  nav2.openTool('a')
  nav2.openTool('a')
  assert.equal(nav2.previousTool.value, null)
  nav2.goBack()
  assert.equal(nav2.activeTabId.value, 'home')
})

test('上一个工具标签被关闭后 goBack 跳过失效历史并回到主页', () => {
  const nav = createNav()

  nav.openTool('a')
  nav.openTool('b')
  nav.closeTab('a')
  assert.equal(nav.activeTabId.value, 'b')
  assert.equal(nav.previousTool.value, null)

  nav.goBack()
  assert.equal(nav.activeTabId.value, 'home')
  assert.equal(nav.activeId.value, '')
})

test('closeAll 清空工具历史，closeOthers/closeRight 同步剔除被关闭的工具', () => {
  const nav = createNav()
  nav.openTool('a')
  nav.openTool('b')
  nav.openTool('c')
  nav.closeRight('a')
  assert.deepEqual(nav.openTabs.value.map((tab) => tab.id), ['a'])
  assert.equal(nav.previousTool.value, null)
  nav.goBack()
  assert.equal(nav.activeTabId.value, 'home')

  const nav2 = createNav()
  nav2.openTool('a')
  nav2.openTool('b')
  nav2.closeOthers('a')
  assert.equal(nav2.previousTool.value, null)
  nav2.goBack()
  assert.equal(nav2.activeTabId.value, 'home')

  const nav3 = createNav()
  nav3.openTool('a')
  nav3.openTool('b')
  nav3.closeAll()
  nav3.openTool('c')
  assert.equal(nav3.previousTool.value, null)
  nav3.goBack()
  assert.equal(nav3.activeTabId.value, 'home')
})

test('独立窗口模式下 goBack 不改变当前工具', () => {
  const nav = createNav(true)
  nav.openTool('a')
  nav.goBack()
  assert.equal(nav.activeTabId.value, 'a')
  assert.equal(nav.activeId.value, 'a')
  assert.equal(nav.previousTool.value, null)
})
