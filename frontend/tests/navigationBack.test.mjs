import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { ref } from 'vue'
import { useAppNavigation } from '../src/composables/useAppNavigation.js'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

test('主窗口工具标题栏的返回箭头返回主页并保留工具标签', () => {
  const appSource = read('src/App.vue')
  const toolLayoutSource = read('src/components/ToolLayout.vue')
  const statusBarSource = read('src/components/StatusBar.vue')

  assert.match(appSource, /@back="goHome"/, '主窗口工具组件的 @back 应绑定 goHome')
  assert.doesNotMatch(appSource, /@back="closeTab\(/, '返回箭头不应关闭标签页')
  assert.match(toolLayoutSource, /title="返回主页"/)
  assert.doesNotMatch(statusBarSource, /Esc 返回/, '状态栏不应提示 Esc 返回（Esc 不会关闭标签）')
})

test('goHome 切回主页但保留已打开的工具标签', () => {
  const byId = ref({
    a: { id: 'a', name: '工具 A', icon: 'box' },
    b: { id: 'b', name: '工具 B', icon: 'box' },
  })
  const nav = useAppNavigation({
    parsedInitial: { toolId: '', subMode: '' },
    byId,
    licenseStatus: ref({ canUse: true }),
    pushRecent() {},
    showToast() {},
    isStandalone: ref(false),
  })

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
