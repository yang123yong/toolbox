// logViewer.test.mjs: 校验大文件日志查看器的纯函数工具、接入配置与关键守卫
import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const repoRoot = path.resolve(root, '..')

function read(rel) {
  return fs.readFileSync(path.join(root, rel), 'utf8')
}

const bufferUtils = await import(pathToFileURL(path.join(root, 'src/tools/log-viewer/utils/logBuffer.js')).href)
const {
  ROW_HEIGHT,
  formatBytes,
  formatDateTime,
  levelOf,
  splitHighlight,
  computeVisibleRange,
  trimFollowLines,
  normalizeEncodingChoice,
} = bufferUtils

test('formatBytes 按 B/KB/MB/GB 分级格式化', () => {
  assert.equal(formatBytes(0), '0 B')
  assert.equal(formatBytes(512), '512 B')
  assert.equal(formatBytes(1024), '1.00 KB')
  assert.equal(formatBytes(1536), '1.50 KB')
  assert.equal(formatBytes(10 * 1024), '10.0 KB')
  assert.equal(formatBytes(150 * 1024), '150 KB')
  assert.equal(formatBytes(1024 ** 3), '1.00 GB')
  assert.equal(formatBytes(5 * 1024 ** 3), '5.00 GB')
  assert.equal(formatBytes('bad'), '0 B')
})

test('formatDateTime 格式化毫秒时间戳', () => {
  const ms = new Date(2026, 11, 24, 9, 5, 3).getTime()
  assert.equal(formatDateTime(ms), '2026-12-24 09:05:03')
  assert.equal(formatDateTime(0), '-')
  assert.equal(formatDateTime('bad'), '-')
})

test('levelOf 识别日志级别且不误伤普通单词', () => {
  assert.equal(levelOf('2026-12-24 ERROR connect failed'), 'error')
  assert.equal(levelOf('[FATAL] crash'), 'error')
  assert.equal(levelOf('WARN retry'), 'warn')
  assert.equal(levelOf('DEBUG detail'), 'debug')
  assert.equal(levelOf('INFO started'), 'info')
  assert.equal(levelOf('the errors were handled'), '')
  assert.equal(levelOf('plain text'), '')
  assert.equal(levelOf(''), '')
})

test('splitHighlight 支持普通关键字、正则与非法正则降级', () => {
  const plain = splitHighlight('foo ERROR bar error', 'error')
  assert.deepEqual(plain, [
    { text: 'foo ', hit: false },
    { text: 'ERROR', hit: true },
    { text: ' bar ', hit: false },
    { text: 'error', hit: true },
  ])
  assert.deepEqual(splitHighlight('abc', ''), [{ text: 'abc', hit: false }])

  const cs = splitHighlight('Error error', 'error', { caseSensitive: true })
  assert.deepEqual(cs, [
    { text: 'Error ', hit: false },
    { text: 'error', hit: true },
  ])

  const re = splitHighlight('id=123 id=456', 'id=\\d+', { regex: true })
  assert.deepEqual(re, [
    { text: 'id=123', hit: true },
    { text: ' ', hit: false },
    { text: 'id=456', hit: true },
  ])

  // 非法正则与可匹配空串的正则都不应抛错或死循环
  assert.deepEqual(splitHighlight('abc', '(' , { regex: true }), [{ text: 'abc', hit: false }])
  assert.deepEqual(splitHighlight('bbb', 'a*', { regex: true }), [{ text: 'bbb', hit: false }])
  assert.deepEqual(splitHighlight('a.b', '.', { regex: false }), [
    { text: 'a', hit: false },
    { text: '.', hit: true },
    { text: 'b', hit: false },
  ])
})

test('computeVisibleRange 计算固定行高虚拟区间并处理越界', () => {
  assert.equal(ROW_HEIGHT, 22)
  assert.deepEqual(computeVisibleRange(0, 440, ROW_HEIGHT, 1000, 6), { start: 0, end: 26 })
  assert.deepEqual(computeVisibleRange(2200, 440, ROW_HEIGHT, 1000, 6), { start: 94, end: 126 })
  assert.deepEqual(computeVisibleRange(0, 440, ROW_HEIGHT, 10, 6), { start: 0, end: 10 })
  assert.deepEqual(computeVisibleRange(99999, 440, ROW_HEIGHT, 10, 6), { start: 10, end: 10 })
  assert.deepEqual(computeVisibleRange(0, 440, ROW_HEIGHT, 0, 6), { start: 0, end: 0 })
})

test('trimFollowLines 保留最新行并返回丢弃数量', () => {
  const list = [1, 2, 3, 4, 5]
  const trimmed = trimFollowLines(list, 3)
  assert.deepEqual(trimmed, { lines: [3, 4, 5], dropped: 2 })
  const same = trimFollowLines(list, 10)
  assert.equal(same.lines, list)
  assert.equal(same.dropped, 0)
})

test('normalizeEncodingChoice 归一化编码选项', () => {
  assert.equal(normalizeEncodingChoice('UTF-8'), 'utf-8')
  assert.equal(normalizeEncodingChoice('gbk'), 'gbk')
  assert.equal(normalizeEncodingChoice('gb18030'), 'gbk')
  assert.equal(normalizeEncodingChoice('auto'), 'auto')
  assert.equal(normalizeEncodingChoice(''), 'auto')
  assert.equal(normalizeEncodingChoice(undefined), 'auto')
})

test('日志查看器已接入前端工具映射、兜底目录、README 与说明文档', () => {
  const index = read('src/tools/index.js')
  assert.match(index, /'log-viewer': defineAsyncComponent\(\(\) => import\('\.\/log-viewer\/LogViewerTool\.vue'\)\)/)

  const catalog = read('src/composables/useCatalog.js')
  assert.match(catalog, /\{id: 'log-viewer', name: '大文件日志查看器'[^\n]*category: 'text'[^\n]*docPath: 'docs\/大文件日志查看器使用说明\.md'\}/)

  const readme = fs.readFileSync(path.join(repoRoot, 'README.md'), 'utf8')
  assert.match(readme, /\| \*\*文本与文件\*\* \| 大文件日志查看器 \| `log-viewer` \| \[大文件日志查看器使用说明\.md\]\(docs\/大文件日志查看器使用说明\.md\) \|/)
  assert.ok(fs.existsSync(path.join(repoRoot, 'docs/大文件日志查看器使用说明.md')), '说明文档应存在')

  const backend = fs.readFileSync(path.join(repoRoot, 'internal/tools/builtin/logviewer/logviewer.go'), 'utf8')
  for (const action of ['select-file', 'open', 'tail', 'before', 'around', 'since', 'search']) {
    assert.ok(backend.includes(`Action${action.replace(/(^|-)([a-z])/g, (_, __, c) => c.toUpperCase())}`) || backend.includes(`= "${action}"`), `后端应支持动作 ${action}`)
  }
})

test('日志查看器前端保持请求序号、实时跟踪门控与卸载清理', () => {
  const source = read('src/tools/log-viewer/composables/useLogViewer.js')
  assert.match(source, /useToolActive\(TOOL_ID\)/)
  assert.match(source, /isPageHidden\(\)/)
  assert.match(source, /watch\(isActive, \(active\) => \{/)
  assert.match(source, /if \(unmounted \|\| !follow\.value \|\| !meta\.value \|\| !isActive\.value \|\| isPageHidden\(\) \|\| followBusy\.value\) return/)
  assert.match(source, /stopFollowTimer\(\)/)
  assert.match(source, /const seq = \+\+openSeq/)
  assert.match(source, /const seq = \+\+searchSeq/)
  assert.match(source, /trimFollowLines\(/)
  assert.match(source, /if \(res\.reset\) \{/)
  assert.match(source, /onUnmounted\(\(\) => \{\s*unmounted = true\s*stopFollowTimer\(\)/)
  assert.match(source, /\{ throwOnError: true \}/)
})

test('日志行虚拟列表暴露滚动控制并接入双击复制', () => {
  const view = read('src/tools/log-viewer/components/LogLinesView.vue')
  assert.match(view, /computeVisibleRange\(scrollTop\.value, viewportHeight\.value, ROW_HEIGHT, total\.value, 8\)/)
  assert.match(view, /defineExpose\(\{\s*scrollToBottom,\s*scrollToLine,\s*captureScroll,\s*restoreScroll,\s*isAtBottom,/)
  assert.match(view, /@dblclick="handleDblClick\(row\.line\)"/)
  assert.match(view, /ResizeObserver/)
  assert.match(view, /onUnmounted\(\(\) => \{\s*if \(resizeObserver\)/)

  const main = read('src/tools/log-viewer/LogViewerTool.vue')
  assert.match(main, /v-model:path-input="pathInput"/)
  assert.match(main, /@back-to-tail="backToTail"/)
  assert.match(main, /<LogSearchPanel/)
})
