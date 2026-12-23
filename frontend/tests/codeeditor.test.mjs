import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { StringStream } from '@codemirror/language'
import { useCodeEditor } from '../src/tools/code-editor/composables/useCodeEditor.js'
import { detectLanguageByExt } from '../src/tools/code-editor/utils/codeEditorHelpers.js'
import { classifyLogLevel, logStreamParser } from '../src/tools/code-editor/utils/codeEditorLogLanguage.js'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

function tokenizeLogLine(line) {
  const stream = new StringStream(line, 4, 2)
  const state = logStreamParser.startState(4)
  const tokens = []
  while (!stream.eol()) {
    stream.start = stream.pos
    const token = logStreamParser.token(stream, state)
    if (stream.pos === stream.start) stream.next()
    tokens.push({ text: stream.current(), token })
  }
  return tokens.filter((item) => item.token)
}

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

test('batch close tabs handles closeOtherTabs and closeTabsToRight cleanly', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      const name = payload.filePath.split('/').pop()
      return {
        path: payload.filePath,
        name,
        ext: '.txt',
        content: 'init',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 4,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const t1 = await editor.openFile('C:/a.txt')
  const t2 = await editor.openFile('C:/b.txt')
  const t3 = await editor.openFile('C:/c.txt')
  editor.updateTabContent(t2.id, 'dirty b')
  editor.updateTabContent(t3.id, 'dirty c')

  // 关闭右侧标签页（保留 t1，右侧 t2/t3 依次弹窗确认）
  editor.closeTabsToRight(t1.id)
  assert.equal(editor.unsavedModal.value.visible, true)
  assert.equal(editor.unsavedModal.value.pendingAction, 'closeRight')
  assert.equal(editor.unsavedModal.value.tab.id, t2.id)
  await editor.handleUnsavedModalChoice('discard')
  assert.equal(editor.unsavedModal.value.visible, true)
  assert.equal(editor.unsavedModal.value.tab.id, t3.id)
  await editor.handleUnsavedModalChoice('discard')

  assert.equal(editor.unsavedModal.value.visible, false)
  assert.deepEqual(editor.tabs.value.map((t) => t.id), [t1.id])
  assert.equal(editor.activeTabId.value, t1.id)
})

test('binary file opens as readOnly and blocks direct overwrite save', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      return {
        path: 'C:/app.bin',
        name: 'app.bin',
        ext: '.bin',
        content: 'ELF',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 3,
        readOnly: false,
        isBinary: true,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = await editor.openFile('C:/app.bin')
  assert.equal(tab.isBinary, true)
  assert.equal(tab.readOnly, true)
  const saved = await editor.saveActiveFile()
  assert.equal(saved, false)
})

test('code editor opens folder, lazily expands subdirectories and opens file from tree', async () => {
  const calls = []
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    calls.push(payload)
    if (payload.action === 'select-folder') {
      return { dirPath: 'C:/project' }
    }
    if (payload.action === 'list-directory') {
      if (payload.dirPath === 'C:/project') {
        return {
          path: 'C:/project',
          name: 'project',
          truncated: false,
          entries: [
            { name: 'src', path: 'C:/project/src', isDir: true },
            { name: 'main.go', path: 'C:/project/main.go', isDir: false, size: 12 },
          ],
        }
      }
      if (payload.dirPath === 'C:/project/src') {
        return {
          path: 'C:/project/src',
          name: 'src',
          truncated: false,
          entries: [{ name: 'app.go', path: 'C:/project/src/app.go', isDir: false, size: 20 }],
        }
      }
    }
    if (payload.action === 'open-file') {
      const name = payload.filePath.split('/').pop()
      return {
        path: payload.filePath,
        name,
        ext: '.go',
        content: 'package main',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 12,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const opened = await editor.openFolderDialog()
  assert.equal(opened, true)
  assert.equal(editor.hasFolder.value, true)
  assert.equal(editor.folderRoot.value, 'C:/project')
  assert.equal(editor.folderName.value, 'project')
  assert.equal(editor.visibleFolderNodes.value.length, 2)
  assert.equal(editor.visibleFolderNodes.value[0].isDir, true)

  // 展开子目录：懒加载并插入子节点（depth = 1）
  await editor.toggleFolder('C:/project/src')
  assert.equal(editor.visibleFolderNodes.value.length, 3)
  assert.equal(editor.visibleFolderNodes.value[1].name, 'app.go')
  assert.equal(editor.visibleFolderNodes.value[1].depth, 1)
  assert.equal(editor.visibleFolderNodes.value[2].name, 'main.go')
  assert.equal(editor.visibleFolderNodes.value[2].depth, 0)

  // 收起再展开不应重复请求后端
  await editor.toggleFolder('C:/project/src')
  assert.equal(editor.visibleFolderNodes.value.length, 2)
  const srcCallsBefore = calls.filter((c) => c.action === 'list-directory' && c.dirPath === 'C:/project/src').length
  await editor.toggleFolder('C:/project/src')
  const srcCallsAfter = calls.filter((c) => c.action === 'list-directory' && c.dirPath === 'C:/project/src').length
  assert.equal(srcCallsAfter, srcCallsBefore)

  // 点击文件树中的文件可正常打开为标签页并高亮
  const tab = await editor.openFile('C:/project/src/app.go')
  assert.equal(tab.name, 'app.go')
  assert.equal(editor.activeFilePath.value, 'C:/project/src/app.go')

  // 刷新文件夹后保留已展开目录的展开状态并重新读取其子项
  const srcCallsBeforeRefresh = calls.filter(
    (c) => c.action === 'list-directory' && c.dirPath === 'C:/project/src'
  ).length
  await editor.refreshFolder()
  assert.equal(editor.visibleFolderNodes.value.length, 3)
  assert.equal(editor.visibleFolderNodes.value[0].expanded, true)
  assert.equal(editor.visibleFolderNodes.value[1].name, 'app.go')
  const srcCallsAfterRefresh = calls.filter(
    (c) => c.action === 'list-directory' && c.dirPath === 'C:/project/src'
  ).length
  assert.equal(srcCallsAfterRefresh, srcCallsBeforeRefresh + 1)

  // 关闭文件夹清空侧边栏状态
  editor.closeFolder()
  assert.equal(editor.hasFolder.value, false)
  assert.equal(editor.folderRoot.value, '')
  assert.equal(editor.visibleFolderNodes.value.length, 0)
})

test('code editor folder dialog cancel keeps state and truncated listing is flagged', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'select-folder') {
      return { dirPath: '' }
    }
    if (payload.action === 'list-directory') {
      return {
        path: payload.dirPath,
        name: 'big',
        truncated: true,
        entries: [{ name: 'a.txt', path: `${payload.dirPath}/a.txt`, isDir: false, size: 1 }],
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const cancelled = await editor.openFolderDialog()
  assert.equal(cancelled, false)
  assert.equal(editor.hasFolder.value, false)

  const opened = await editor.openFolder('C:/big')
  assert.equal(opened, true)
  assert.equal(editor.folderTruncated.value, true)
  assert.equal(editor.visibleFolderNodes.value.length, 1)
})

test('search replace floating card can be dragged by its header', () => {
  const modalSource = read('src/tools/code-editor/components/EditorSearchModal.vue')
  const searchCss = read('src/tools/code-editor/styles/editor-search.css')

  assert.match(modalSource, /ref="cardRef"/)
  assert.match(modalSource, /@pointerdown="startDrag"/)
  assert.match(modalSource, /@pointerdown\.stop/)
  assert.match(modalSource, /function startDrag\(e\)/)
  assert.match(modalSource, /window\.addEventListener\('pointermove', onDragMove\)/)
  assert.match(modalSource, /window\.removeEventListener\('pointermove', onDragMove\)/)
  assert.match(modalSource, /clampDrag\(/)
  assert.match(modalSource, /right: 'auto'/)
  assert.match(searchCss, /\.search-modal-header\s*\{[^}]*cursor:\s*grab/s)
  assert.match(searchCss, /\.search-modal-header\s*\{[^}]*user-select:\s*none/s)
  assert.match(searchCss, /\.editor-search-floating-card\.is-dragging \.search-modal-header\s*\{[^}]*cursor:\s*grabbing/s)
})

test('opening a CRLF file without edits is not marked dirty and closes without prompt', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      const name = payload.filePath.split('/').pop()
      return {
        path: payload.filePath,
        name,
        ext: '.log',
        content: 'line1\r\nline2\r\n',
        encoding: 'UTF-8',
        lineEnding: 'CRLF',
        size: 14,
        totalLines: 3,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = await editor.openFile('C:/logs/app.log')
  assert.equal(tab.content, 'line1\nline2\n')
  assert.equal(tab.originalContent, 'line1\nline2\n')
  assert.equal(tab.lineEnding, 'CRLF')
  assert.equal(tab.isDirty, false)

  // 模拟 CodeMirror 载入文档后同步回来的 LF 文本，不应被误判为修改
  editor.updateTabContent(tab.id, 'line1\nline2\n')
  assert.equal(tab.isDirty, false)

  // 未修改直接关闭不应弹出未保存确认
  editor.requestCloseTab(tab.id)
  assert.equal(editor.unsavedModal.value.visible, false)

  // 真正修改内容后才标记未保存
  const tab2 = await editor.openFile('C:/logs/app2.log')
  editor.updateTabContent(tab2.id, 'line1\nline2 changed\n')
  assert.equal(tab2.isDirty, true)
  editor.requestCloseTab(tab2.id)
  assert.equal(editor.unsavedModal.value.visible, true)
})

test('setDoc rebuilds editor state to isolate per-tab undo history', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  assert.match(cmSource, /view\.setState\(EditorState\.create\(/)
  assert.doesNotMatch(cmSource, /suppressDocChange/)
  assert.doesNotMatch(cmSource, /Transaction\.addToHistory/)
  assert.match(cmSource, /if \(update\.docChanged && options\.onDocChange\)/)
  assert.match(cmSource, /refreshSearchStats/)
  assert.match(cmSource, /doc: normalizeEditorLineEndings\(initialDoc\)/)
})

test('editor global shortcuts only respond when tool tab is active', () => {
  const toolSource = read('src/tools/code-editor/CodeEditorTool.vue')
  const helperSource = read('src/composables/useToolActive.js')
  assert.match(toolSource, /useToolActive\('code-editor'\)/)
  assert.match(toolSource, /if \(!isToolActive\.value\) return/)
  assert.match(toolSource, /cm\.refreshSearchStats\(\)/)
  assert.match(helperSource, /inject\('activeTabId'/)
})

test('other tools guard global keydown listeners with useToolActive', () => {
  const guarded = [
    ['src/tools/http-client/HTTPClientTool.vue', 'http-client'],
    ['src/tools/http-client/components/editor/TabBody.vue', 'http-client'],
    ['src/tools/web-browser/WebBrowserTool.vue', 'web-browser'],
    ['src/tools/screenshot/components/ScreenshotCanvas.vue', 'screenshot'],
    ['src/tools/archiver/components/ArchivePreviewModal.vue', 'archiver'],
    ['src/tools/port-inspector/components/KillProcessModal.vue', 'port-inspector'],
    ['src/tools/image-base64/components/ImagePreviewModal.vue', 'image-base64'],
  ]
  for (const [file, id] of guarded) {
    const source = read(file)
    assert.match(source, new RegExp(`useToolActive\\('${id}'\\)`), `${file} 缺少 useToolActive`)
    assert.match(source, /if \(!isToolActive\.value\) return/, `${file} 全局键盘监听缺少激活判断`)
  }
})

test('search input does not scan document in real time and applies query on action', () => {
  const modalSource = read('src/tools/code-editor/components/EditorSearchModal.vue')
  assert.match(modalSource, /const searchDirty = ref\(false\)/)
  assert.match(modalSource, /const replaceDirty = ref\(false\)/)
  assert.doesNotMatch(modalSource, /watch\(\[searchText, replaceText, caseSensitive, regexp, wholeWord\]/)
  assert.match(modalSource, /function ensureQueryApplied\(\)/)
  assert.match(modalSource, /function requestSearch\(\)/)
  assert.match(modalSource, /function requestFindNext\(\)/)
  assert.match(modalSource, /@click="requestSearch"/)
  assert.match(modalSource, /<span>查找<\/span>/)
  assert.match(modalSource, /@click="requestFindNext"/)
  assert.match(modalSource, /@click="requestReplaceAll"/)
  assert.doesNotMatch(modalSource, /:disabled="!searchText \|\| stats\.total === 0"/)
  assert.match(modalSource, /searchDirty/)
})

test('search stats scans doc string directly instead of SearchQuery cursor', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  assert.doesNotMatch(cmSource, /query\.getCursor\(view\.state\.doc\)/)
  assert.match(cmSource, /const text = view\.state\.doc\.toString\(\)/)
  assert.match(cmSource, /const source = query\.regexp \? query\.search : escapeRegExp\(query\.unquoted\)/)
  assert.match(cmSource, /if \(match\[0\]\.length === 0\) re\.lastIndex\+\+/)
})

test('detectLanguageByExt supports common config formats and special file names', () => {
  assert.equal(detectLanguageByExt('.go'), 'go')
  assert.equal(detectLanguageByExt('.yml'), 'yaml')
  assert.equal(detectLanguageByExt('.yaml'), 'yaml')
  assert.equal(detectLanguageByExt('.sh'), 'shell')
  assert.equal(detectLanguageByExt('.bash'), 'shell')
  assert.equal(detectLanguageByExt('.ini'), 'ini')
  assert.equal(detectLanguageByExt('.properties'), 'ini')
  assert.equal(detectLanguageByExt('.conf'), 'ini')
  assert.equal(detectLanguageByExt('.toml'), 'toml')
  assert.equal(detectLanguageByExt('.log'), 'log')
  assert.equal(detectLanguageByExt('.xml'), 'html')
  assert.equal(detectLanguageByExt('.svg'), 'html')
  assert.equal(detectLanguageByExt('.conf', 'nginx.conf'), 'nginx')
  assert.equal(detectLanguageByExt('.conf', 'my.nginx.conf'), 'nginx')
  assert.equal(detectLanguageByExt('', 'Dockerfile'), 'dockerfile')
  assert.equal(detectLanguageByExt('', 'Dockerfile.dev'), 'dockerfile')
  assert.equal(detectLanguageByExt('.1', 'app.log.1'), 'log')
  assert.equal(detectLanguageByExt('', '.env.local'), 'ini')
  assert.equal(detectLanguageByExt('', 'syslog'), 'log')
  assert.equal(detectLanguageByExt('.txt', 'README.txt'), 'plaintext')
})

test('log tokenizer highlights timestamps, levels, ip, url, path, numbers and stack lines', () => {
  const tokens = tokenizeLogLine(
    '2026-12-22 15:30:12.345 ERROR [main] Failed to connect 10.0.0.5:8080 https://example.com/a?b=1 C:\\logs\\app.log status=500 retry=3'
  )
  const byText = new Map(tokens.map((item) => [item.text, item.token]))
  assert.equal(byText.get('2026-12-22 15:30:12.345'), 'logTimestamp')
  assert.equal(byText.get('ERROR'), 'logError')
  assert.equal(byText.get('10.0.0.5:8080'), 'logIp')
  assert.equal(byText.get('https://example.com/a?b=1'), 'logUrl')
  assert.equal(byText.get('C:\\logs\\app.log'), 'logPath')
  assert.equal(byText.get('status'), 'logKey')
  assert.equal(byText.get('500'), 'logNumber')

  const stackTokens = tokenizeLogLine('    at com.example.App.run(App.java:42)')
  assert.equal(stackTokens.length, 1)
  assert.equal(stackTokens[0].token, 'logStack')
  assert.equal(stackTokens[0].text, '    at com.example.App.run(App.java:42)')

  const nginxTokens = tokenizeLogLine(
    '127.0.0.1 - - [22/Dec/2026:15:30:12 +0800] "GET /api/users HTTP/1.1" 200 1234'
  )
  const nginxByText = new Map(nginxTokens.map((item) => [item.text, item.token]))
  assert.equal(nginxByText.get('127.0.0.1'), 'logIp')
  assert.equal(nginxByText.get('[22/Dec/2026:15:30:12 +0800]'), 'logTimestamp')
  assert.equal(nginxByText.get('"GET /api/users HTTP/1.1"'), 'logString')
  assert.equal(nginxByText.get('200'), 'logNumber')
})

test('log tokenizer handles json-ish logs and does not highlight words containing level names', () => {
  const jsonTokens = tokenizeLogLine('{"level":"info","msg":"connected","latency_ms":12}')
  const byText = new Map(jsonTokens.map((item) => [item.text, item.token]))
  assert.equal(byText.get('"info"'), 'logInfo')
  assert.equal(byText.get('"level"'), 'logString')
  assert.equal(byText.get('"connected"'), 'logString')
  assert.equal(byText.get('12'), 'logNumber')

  const plainTokens = tokenizeLogLine('INFORMATION and WARNINGS should stay plain')
  assert.equal(plainTokens.length, 0)

  assert.equal(classifyLogLevel('fatal'), 'logError')
  assert.equal(classifyLogLevel('Warning'), 'logWarn')
  assert.equal(classifyLogLevel('INFO'), 'logInfo')
  assert.equal(classifyLogLevel('trace'), 'logDebug')
})

test('code editor registers all new language modules and status bar options', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  const statusBarSource = read('src/tools/code-editor/components/EditorStatusBar.vue')
  for (const lang of ['go', 'yaml', 'shell', 'ini', 'toml', 'dockerfile', 'nginx', 'log']) {
    assert.match(cmSource, new RegExp(`\\b${lang}:\\s*\\{`), `缺少 ${lang} 语言加载配置`)
  }
  assert.match(cmSource, /@codemirror\/lang-go/)
  assert.match(cmSource, /@codemirror\/lang-yaml/)
  assert.match(cmSource, /@codemirror\/legacy-modes\/mode\/shell/)
  assert.match(cmSource, /codeEditorLogLanguage\.js/)
  assert.match(statusBarSource, /value: 'go'/)
  assert.match(statusBarSource, /value: 'yaml'/)
  assert.match(statusBarSource, /value: 'shell'/)
  assert.match(statusBarSource, /value: 'toml'/)
  assert.match(statusBarSource, /value: 'dockerfile'/)
  assert.match(statusBarSource, /value: 'nginx'/)
  assert.match(statusBarSource, /value: 'log'/)
  assert.match(statusBarSource, /const languageValue = computed/)
  assert.doesNotMatch(statusBarSource, /（纯文本）/)
})

test('reloadActiveFile refreshes tab content, totals and reloadVersion for editor sync', async () => {
  let diskVersion = 1
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      const content = diskVersion === 1 ? 'old\n' : 'new1\nnew2\nnew3\n'
      return {
        path: payload.filePath,
        name: 'app.log',
        ext: '.log',
        content,
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: content.length,
        totalLines: diskVersion === 1 ? 2 : 4,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = await editor.openFile('C:/logs/app.log')
  assert.equal(tab.content, 'old\n')
  assert.equal(tab.reloadVersion, 0)

  diskVersion = 2
  await editor.reloadActiveFile()
  assert.equal(tab.content, 'new1\nnew2\nnew3\n')
  assert.equal(tab.originalContent, 'new1\nnew2\nnew3\n')
  assert.equal(tab.isDirty, false)
  assert.equal(tab.totalLines, 4)
  assert.equal(tab.totalChars, 15)
  assert.equal(tab.reloadVersion, 1)

  const toolSource = read('src/tools/code-editor/CodeEditorTool.vue')
  assert.match(toolSource, /activeTab\.value\?\.reloadVersion/)
  assert.match(toolSource, /cm\.setDoc\(tab\.content \|\| '', tab\.language, \{ preserveScroll: true \}\)/)
})

test('setDoc preserves scroll position across reload and per-tab switches', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  const toolSource = read('src/tools/code-editor/CodeEditorTool.vue')
  assert.match(cmSource, /function captureScrollState\(\)/)
  assert.match(cmSource, /function restoreScrollState\(scrollState\)/)
  assert.match(cmSource, /EditorView\.scrollIntoView\(view\.state\.doc\.length, \{ y: 'end', yMargin: 0 \}\)/)
  assert.match(cmSource, /EditorView\.scrollIntoView\(pos, \{ y: 'start', yMargin: 0 \}\)/)
  assert.match(cmSource, /options\.preserveScroll/)
  assert.match(cmSource, /options\.scrollState !== undefined/)
  assert.match(toolSource, /prevTab\.scrollState = cm\.captureScrollState\(\)/)
  assert.match(toolSource, /scrollState: tab\.scrollState \|\| null,/)
})

test('saving snapshot keeps edits made while save is in flight dirty', async () => {
  let resolveSave = null
  window.go.main.App.RunTool = (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'save-file') {
      return new Promise((resolve) => {
        resolveSave = () =>
          resolve({ path: payload.filePath, size: payload.content.length, modTime: '2026-12-22 16:30:00' })
      })
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = editor.activeTab.value
  tab.filePath = 'C:/notes.txt'
  tab.isNew = false
  editor.updateTabContent(tab.id, 'first')

  const savePromise = editor.saveActiveFile()
  editor.updateTabContent(tab.id, 'first + second')
  resolveSave()
  const ok = await savePromise

  assert.equal(ok, true)
  assert.equal(tab.originalContent, 'first')
  assert.equal(tab.content, 'first + second')
  assert.equal(tab.isDirty, true)
})

test('switching encoding or line ending back to original clears dirty state', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      return {
        path: payload.filePath,
        name: 'a.txt',
        ext: '.txt',
        content: 'abc\n',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 4,
        totalLines: 2,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const tab = await editor.openFile('C:/a.txt')
  assert.equal(tab.isDirty, false)

  editor.setTabEncoding(tab.id, 'GBK')
  assert.equal(tab.isDirty, true)
  editor.setTabEncoding(tab.id, 'UTF-8')
  assert.equal(tab.isDirty, false)

  editor.setTabLineEnding(tab.id, 'CRLF')
  assert.equal(tab.isDirty, true)
  editor.setTabLineEnding(tab.id, 'LF')
  assert.equal(tab.isDirty, false)

  // 内容已修改时，编码切回原值仍应保持未保存状态
  editor.updateTabContent(tab.id, 'abcd\n')
  editor.setTabEncoding(tab.id, 'GBK')
  editor.setTabEncoding(tab.id, 'UTF-8')
  assert.equal(tab.isDirty, true)
})

test('concurrent openFile calls for same path reuse a single tab', async () => {
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      await new Promise((resolve) => setTimeout(resolve, 5))
      return {
        path: payload.filePath,
        name: 'dup.txt',
        ext: '.txt',
        content: 'x',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 1,
        totalLines: 1,
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  const [first, second] = await Promise.all([
    editor.openFile('C:/dup.txt'),
    editor.openFile('C:/dup.txt'),
  ])
  const matches = editor.tabs.value.filter((tab) => tab.filePath === 'C:/dup.txt')
  assert.equal(matches.length, 1)
  assert.equal(first.id, second.id)
})

test('toolbar provides scroll-to-bottom/top buttons', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  const toolSource = read('src/tools/code-editor/CodeEditorTool.vue')
  const toolbarSource = read('src/tools/code-editor/components/EditorToolbar.vue')
  assert.match(cmSource, /function scrollToBottom\(\)/)
  assert.match(cmSource, /function scrollToTop\(\)/)
  assert.match(cmSource, /EditorView\.scrollIntoView\(view\.state\.doc\.length, \{ y: 'end', yMargin: 0 \}\)/)
  assert.match(cmSource, /EditorView\.scrollIntoView\(0, \{ y: 'start', yMargin: 0 \}\)/)
  assert.doesNotMatch(cmSource, /Alt-End|Alt-Home/)
  assert.match(toolbarSource, /'scroll-bottom'/)
  assert.match(toolbarSource, /'scroll-top'/)
  assert.match(toolbarSource, /@click="emit\('scroll-bottom'\)"/)
  assert.match(toolbarSource, /@click="emit\('scroll-top'\)"/)
  assert.match(toolbarSource, /title="滚动到文档底部"/)
  assert.match(toolbarSource, /title="滚动到文档顶部"/)
  assert.match(toolSource, /@scroll-bottom="cm\.scrollToBottom"/)
  assert.match(toolSource, /@scroll-top="cm\.scrollToTop"/)
  assert.doesNotMatch(toolSource, /key === 'end'/)
})

test('refreshing folder collapses expanded directories that fail to reload', async () => {
  let failSubdir = false
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'list-directory') {
      if (payload.dirPath === 'C:/proj') {
        return {
          path: 'C:/proj',
          name: 'proj',
          truncated: false,
          entries: [{ name: 'src', path: 'C:/proj/src', isDir: true }],
        }
      }
      if (failSubdir) throw new Error('目录不存在')
      return {
        path: 'C:/proj/src',
        name: 'src',
        truncated: false,
        entries: [{ name: 'a.go', path: 'C:/proj/src/a.go', isDir: false, size: 1 }],
      }
    }
  }

  const editor = useCodeEditor(mockRunner)
  await editor.openFolder('C:/proj')
  await editor.toggleFolder('C:/proj/src')
  assert.equal(editor.visibleFolderNodes.value.length, 2)

  failSubdir = true
  const refreshed = await editor.refreshFolder()
  assert.equal(refreshed, true)
  assert.equal(editor.visibleFolderNodes.value.length, 1)
  assert.equal(editor.visibleFolderNodes.value[0].expanded, false)
  assert.equal(editor.visibleFolderNodes.value[0].error, '目录不存在')
})

test('search stats uses same regex flags as CodeMirror (gm + u)', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  assert.match(cmSource, /const flags = 'gmu' \+ \(query\.caseSensitive \? '' : 'i'\)/)
  assert.doesNotMatch(cmSource, /'g' \+ \(query\.regexp \? 'm' : ''\)/)
})

test('switching tabs restores cursor and reload resets status bar cursor', () => {
  const cmSource = read('src/tools/code-editor/composables/useCodeMirror.js')
  const toolSource = read('src/tools/code-editor/CodeEditorTool.vue')
  assert.match(cmSource, /function captureCursorState\(\)/)
  assert.match(cmSource, /options\.cursor && options\.cursor\.anchor != null/)
  assert.match(cmSource, /scrollIntoView: false/)
  assert.match(cmSource, /captureCursorState,/)
  assert.match(toolSource, /prevTab\.cursorState = cm\.captureCursorState\(\)/)
  assert.match(toolSource, /cursor: tab\.cursorState \|\| null/)
  assert.match(toolSource, /tab\.cursor = \{ line: 1, col: 1, selectedLength: 0 \}/)
})

test('save-as dialog defaults to the directory of the current file', async () => {
  const saveDialogCalls = []
  window.go.main.App.RunTool = async (id, payloadStr) => {
    const payload = JSON.parse(payloadStr)
    if (payload.action === 'open-file') {
      return {
        path: 'C:/work/proj/main.go',
        name: 'main.go',
        ext: '.go',
        content: 'package main',
        encoding: 'UTF-8',
        lineEnding: 'LF',
        size: 12,
      }
    }
    if (payload.action === 'select-save-path') {
      saveDialogCalls.push(payload)
      return { filePath: 'C:/work/proj/main_copy.go' }
    }
    if (payload.action === 'save-file') {
      return { path: payload.filePath, size: payload.content.length, modTime: '2026-12-23 10:00:00' }
    }
  }

  const editor = useCodeEditor(mockRunner)
  await editor.openFile('C:/work/proj/main.go')
  const ok = await editor.saveActiveFileAs()
  assert.equal(ok, true)
  assert.equal(saveDialogCalls.length, 1)
  assert.equal(saveDialogCalls[0].defaultDir, 'C:/work/proj')
  assert.equal(saveDialogCalls[0].defaultName, 'main.go')
})

test('clearing search text immediately clears highlight without scanning', () => {
  const modalSource = read('src/tools/code-editor/components/EditorSearchModal.vue')
  assert.match(modalSource, /if \(!searchText\.value\) \{\n\s+\/\/ 清空关键字时立即清除编辑器里的匹配高亮/)
  assert.match(modalSource, /emitQuery\(\)\n\s+return\n\s+\}\n\s+searchDirty\.value = true/)
})

test('global Wails file drop dispatches paths for code editor and archiver', () => {
  const helperSource = read('src/composables/useGlobalFileDrop.js')
  const appSource = read('src/App.vue')
  const editorSource = read('src/tools/code-editor/CodeEditorTool.vue')
  const archiverSource = read('src/tools/archiver/ArchiverTool.vue')
  const mainSource = read('../main.go')
  assert.match(helperSource, /runtime\.OnFileDrop\(/)
  assert.match(helperSource, /new CustomEvent\(GLOBAL_FILE_DROP_EVENT/)
  assert.match(helperSource, /export const GLOBAL_FILE_DROP_EVENT = 'toolbox:file-drop'/)
  assert.match(appSource, /useGlobalFileDrop\(\)/)
  assert.match(mainSource, /DragAndDrop: &options\.DragAndDrop\{EnableFileDrop: true\}/)
  assert.match(editorSource, /window\.addEventListener\('toolbox:file-drop', handleWailsFileDrop\)/)
  assert.match(editorSource, /window\.removeEventListener\('toolbox:file-drop', handleWailsFileDrop\)/)
  assert.match(editorSource, /function handleWailsFileDrop\(e\)/)
  assert.match(archiverSource, /useToolActive\('archiver'\)/)
  assert.match(archiverSource, /window\.addEventListener\('toolbox:file-drop', handleWailsFileDrop\)/)
  assert.match(archiverSource, /window\.removeEventListener\('toolbox:file-drop', handleWailsFileDrop\)/)
  assert.match(archiverSource, /function handleWailsFileDrop\(e\)/)
})
