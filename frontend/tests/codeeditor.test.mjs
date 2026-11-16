import test from 'node:test'
import assert from 'node:assert/strict'
import { useCodeEditor } from '../src/tools/code-editor/composables/useCodeEditor.js'

// 模拟 window.go.main.App 与 RunTool
const storage = new Map()
globalThis.localStorage = {
  getItem: (key) => storage.get(key) ?? null,
  setItem: (key, value) => storage.set(key, String(value)),
  removeItem: (key) => storage.delete(key),
}

globalThis.window = {
  localStorage,
  addEventListener() {},
  removeEventListener() {},
  dispatchEvent() {},
  go: { main: { App: {} } },
}

const mockRunner = {
  start() {},
  success() {},
  fail() {},
  idle() {},
  info() {},
}

test('code editor creates initial untitled tab on startup', () => {
  const editor = useCodeEditor(mockRunner)
  assert.equal(editor.tabs.value.length, 1)
  assert.equal(editor.activeTab.value.isNew, true)
  assert.equal(editor.activeTab.value.name.startsWith('未命名-'), true)
  assert.equal(editor.activeTab.value.isDirty, false)
  assert.equal(editor.activeTab.value.encoding, 'UTF-8')
  assert.equal(editor.activeTab.value.lineEnding, 'CRLF')
})

test('code editor opens file and detects language correctly', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      return {
        path: 'C:/project/server.go',
        name: 'server.go',
        ext: '.go',
        content: 'package main\n\nfunc main() {}\n',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 30,
        modTime: '2026-11-12 12:00:00',
        readOnly: false,
        totalLines: 4,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = await editor.openFile('C:/project/server.go')
  assert.equal(tab.name, 'server.go')
  assert.equal(tab.language, 'go')
  assert.equal(tab.lineEnding, 'LF')
  assert.equal(tab.isDirty, false)
  assert.equal(editor.activeTabId.value, tab.id)
})

test('code editor dirty tracking and save flow', async () => {
  let savedPayload = null
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'save-file') {
      savedPayload = payload
      return {
        path: payload.filePath,
        size: payload.content.length,
        modTime: '2026-11-12 13:00:00',
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = editor.activeTab.value
  tab.filePath = 'C:/notes.txt'
  tab.isNew = false

  // 修改内容
  editor.updateTabContent(tab.id, 'Hello World\nSecond Line\n')
  assert.equal(tab.isDirty, true)
  assert.equal(tab.totalLines, 3)

  // 保存
  const ok = await editor.saveActiveFile()
  assert.equal(ok, true)
  assert.equal(tab.isDirty, false)
  assert.equal(savedPayload.content, 'Hello World\nSecond Line\n')
})

test('code editor prompts modal on closing dirty tab and can discard or save', async () => {
  const editor = useCodeEditor(mockRunner)
  const tab = editor.activeTab.value
  editor.updateTabContent(tab.id, 'Unsaved draft')
  assert.equal(tab.isDirty, true)

  // 请求关闭，应当触发弹窗拦截
  editor.requestCloseTab(tab.id)
  assert.equal(editor.unsavedModal.value.visible, true)
  assert.equal(editor.unsavedModal.value.pendingAction, 'close')

  // 用户点击放弃修改 (discard)
  await editor.handleUnsavedModalChoice('discard')
  assert.equal(editor.unsavedModal.value.visible, false)
})

test('saving new blank document triggers save-as once and blocks concurrent duplicate popups', async () => {
  let selectSavePathCount = 0
  let saveFileCount = 0

  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'select-save-path') {
      selectSavePathCount++
      return { filePath: 'C:/docs/custom-name.js' }
    }
    if (payload.action === 'save-file') {
      saveFileCount++
      return { path: payload.filePath, size: payload.content.length, modTime: '2026-11-12 14:00:00' }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = editor.activeTab.value
  assert.equal(tab.isNew, true)
  editor.updateTabContent(tab.id, 'const a = 1;')

  // 模拟并发调用 saveActiveFile（如 Ctrl+S 被 CodeMirror 与 window 双重捕获）
  const [res1, res2] = await Promise.all([
    editor.saveActiveFile(),
    editor.saveActiveFile(),
  ])

  assert.equal(res1, true)
  assert.equal(res2, false) // 并发调用被 isSaving 守卫拦截
  assert.equal(selectSavePathCount, 1) // 另存为弹窗仅弹出一次
  assert.equal(saveFileCount, 1)
  assert.equal(tab.isNew, false)
  assert.equal(tab.name, 'custom-name.js')
  assert.equal(tab.filePath, 'C:/docs/custom-name.js')
  assert.equal(tab.language, 'javascript')
  assert.equal(tab.isDirty, false)
})

