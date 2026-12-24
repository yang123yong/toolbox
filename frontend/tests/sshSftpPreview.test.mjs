import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, existsSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const root = resolve(__dirname, '../..')
const read = (rel) => readFileSync(resolve(root, rel), 'utf8')

const sftpGo = read('internal/tools/builtin/sshclient/sftp.go')
const useSFTP = read('frontend/src/tools/ssh-client/composables/useSFTP.js')
const modalVue = read('frontend/src/tools/ssh-client/components/SFTPFileEditorModal.vue')
const toolVue = read('frontend/src/tools/ssh-client/SSHClientTool.vue')
const docMd = read('docs/SSH终端与SFTP工具使用说明.md')

test('SFTP 预览截断：前后端上限统一为 3MB', () => {
  assert.match(sftpGo, /defaultPreviewMaxBytes = 3 \* 1024 \* 1024/)
  assert.match(sftpGo, /maxBytes = defaultPreviewMaxBytes/)
  assert.match(useSFTP, /maxBytes: 3 \* 1024 \* 1024/)
  assert.ok(!sftpGo.includes('2 \* 1024 \* 1024 // 默认最大 2MB 预览'), '不应残留 2MB 默认预览注释')
})

test('SFTP 预览截断：返回 maxBytes/size 且回收不完整 UTF-8 字节', () => {
  assert.match(sftpGo, /"maxBytes":\s+maxBytes/)
  assert.match(sftpGo, /"size":\s+stat\.Size\(\)/)
  assert.match(sftpGo, /trimIncompleteUTF8Tail/)
  assert.match(sftpGo, /if truncated && !isBinary \{\s*data = trimIncompleteUTF8Tail\(data\)/)
  assert.ok(existsSync(resolve(root, 'internal/tools/builtin/sshclient/sftp_preview_test.go')))
})

test('SFTP 预览截断：前端记录 size/maxBytes 并禁用保存', () => {
  assert.match(useSFTP, /size: 0,\s*\n\s*maxBytes: 0/)
  assert.match(useSFTP, /editorModal\.value\.size = Number\(data\?\.size \|\| 0\)/)
  assert.match(useSFTP, /editorModal\.value\.maxBytes = Number\(data\?\.maxBytes \|\| 3 \* 1024 \* 1024\)/)
  assert.match(useSFTP, /if \(editorModal\.value\.truncated\) \{\s*showToast\?\.\('文件超过 3MB 仅预览前段内容，已禁用在线覆盖保存以免截断丢失', 'warn'\)/)
  assert.match(useSFTP, /if \(editorModal\.value\.truncated\) \{\s*showToast\?\.\('该文件因超过 3MB 仅加载了部分内容，不允许直接覆盖保存，请下载编辑后上传', 'warn'\)\s*return\s*\}/)
})

test('SFTP 预览截断：编辑弹窗常驻提示条、只读文本域、禁用保存并提供下载入口', () => {
  assert.match(modalVue, /truncated-warning-box/)
  assert.match(modalVue, /仅预览前 \{\{ formatSize\(modal\.maxBytes \|\| 3 \* 1024 \* 1024\) \}\} 内容/)
  assert.match(modalVue, /已禁用编辑与保存以免截断覆盖/)
  assert.match(modalVue, /大文件日志查看器/)
  assert.match(modalVue, /:readonly="modal\.truncated"/)
  assert.match(modalVue, /:disabled="modal\.isBinary \|\| modal\.truncated \|\| modal\.saving"/)
  assert.match(modalVue, /defineEmits\(\['close', 'save', 'download'\]\)/)
  assert.match(modalVue, /@click="emit\('download'\)"/)
  assert.match(modalVue, /function formatSize\(bytes\)/)
  assert.match(modalVue, /仅预览模式，不可保存/)
})

test('SFTP 预览截断：下载入口复用流式下载并已在父组件接线', () => {
  assert.match(useSFTP, /async function downloadEditorFile\(\)/)
  assert.match(useSFTP, /action: 'sftp_download_to_local'/) // downloadEntry 仍走流式下载
  assert.match(useSFTP, /downloadEditorFile,\n\s+saveFileEditor,/)
  assert.match(toolVue, /@download="sftp\.downloadEditorFile"/)
})

test('SFTP 预览弹窗：长文件使用可拖拽的自定义滚动条', () => {
  assert.match(modalVue, /const MIN_THUMB_HEIGHT = 48/)
  assert.match(modalVue, /function measureScroll\(\)/)
  assert.match(modalVue, /function startThumbDrag\(e\)/)
  assert.match(modalVue, /function handleDragMove\(e\)/)
  assert.match(modalVue, /function handleTrackPointerDown\(e\)/)
  assert.match(modalVue, /class="editor-scrollbar"/)
  assert.match(modalVue, /class="editor-scrollbar-thumb"/)
  assert.match(modalVue, /@pointerdown\.stop="startThumbDrag"/)
  assert.match(modalVue, /@scroll="measureScroll"/)
  assert.match(modalVue, /::-webkit-scrollbar \{\s*width: 0;\s*height: 10px;/)
  assert.match(modalVue, /new ResizeObserver\(\(\) => measureScroll\(\)\)/)
  assert.match(modalVue, /window\.addEventListener\('pointermove', handleDragMove\)/)
  assert.match(modalVue, /window\.removeEventListener\('pointermove', handleDragMove\)/)
  assert.match(modalVue, /onBeforeUnmount\(\(\) => \{/)
  assert.match(modalVue, /is-scrollable/)
})

test('SFTP 大文件说明已写入使用文档', () => {
  assert.match(docMd, /在线预览最多只读取前 3MB/)
  assert.match(docMd, /下载到本地/)
  assert.match(docMd, /tail -f/)
})
