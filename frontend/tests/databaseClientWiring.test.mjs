import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (relativePath) => fs.readFileSync(path.join(root, relativePath), 'utf8')

const controllerSource = read('src/tools/database-client/composables/useDatabaseClientController.js')
const propsSource = read('src/tools/database-client/composables/databaseClientProps.js')
const toolSource = read('src/tools/database-client/DatabaseClientTool.vue')

const apiStart = controllerSource.indexOf('const api = {')
const apiEnd = controllerSource.indexOf('const workspaceContentProps')
assert.ok(apiStart > 0 && apiEnd > apiStart, '应能在控制器中找到 api 对象')
const apiKeys = new Set(
  [...controllerSource.slice(apiStart, apiEnd).matchAll(/^ {4}([A-Za-z0-9_]+),?$/gm)].map((match) => match[1]),
)
const returnStart = controllerSource.lastIndexOf('return {')
const returnKeys = new Set([
  ...apiKeys,
  ...[...controllerSource.slice(returnStart).matchAll(/^ {4}([A-Za-z0-9_]+),?$/gm)].map((match) => match[1]),
])

test('databaseClientProps 引用的 api 字段都存在于控制器 api 对象', () => {
  const referenced = [...new Set([...propsSource.matchAll(/api\.([A-Za-z0-9_]+)/g)].map((match) => match[1]))]
  assert.ok(referenced.length > 100)
  const missing = referenced.filter((key) => !apiKeys.has(key))
  assert.deepEqual(missing, [], `databaseClientProps 引用了未导出的字段: ${missing.join(', ')}`)
})

test('DatabaseClientTool 从控制器解构的字段都能在返回对象中找到', () => {
  const destructureEnd = toolSource.indexOf('} = useDatabaseClientController(props)')
  assert.ok(destructureEnd > 0, '应能找到控制器解构语句')
  const destructureStart = toolSource.lastIndexOf('const {', destructureEnd)
  const destructured = [
    ...toolSource.slice(destructureStart, destructureEnd).matchAll(/^ {2}([A-Za-z0-9_]+),?$/gm),
  ].map((match) => match[1])
  assert.ok(destructured.includes('runner'))
  assert.ok(destructured.includes('tabsBarRef'))
  assert.ok(destructured.includes('dbModalsRef'))
  const missing = destructured.filter((key) => !returnKeys.has(key))
  assert.deepEqual(missing, [], `数据库工具解构了控制器未返回的字段: ${missing.join(', ')}`)
})

test('数据库客户端异步守卫与错误提示保持接入', () => {
  const readTool = (rel) => read(`src/tools/database-client/${rel}`)

  // 弹窗调用 silentRun 时需开启 throwOnError，避免后端 ok=false / 返回 error 时真实错误被吞掉
  assert.ok(readTool('components/modals/ConnectionModal.vue').includes('{ throwOnError: true }'))
  assert.ok(readTool('components/modals/ExportSqlModal.vue').includes('{ throwOnError: true }'))
  const execScriptSource = readTool('components/modals/ExecSqlScriptModal.vue')
  assert.ok(execScriptSource.includes('{ throwOnError: true }'))
  assert.ok(execScriptSource.includes('stopOnError: modal.stopOnError'))

  // 表格请求序号、列宽拖拽卸载清理、Esc 关闭筛选浮层、连接树定时器与卸载守卫
  assert.ok(readTool('composables/useTableData.js').includes('fetchSeqMap'))
  assert.ok(readTool('composables/useSqlConsole.js').includes('activeColResizeCleanup'))
  assert.ok(readTool('composables/useSqlConsole.js').includes('sqlExecSeqMap'))
  assert.ok(readTool('composables/tableKeyboard.js').includes('showFilterPopover'))
  assert.ok(readTool('composables/useConnectionTree.js').includes('searchPreloadRunId++'))
  assert.ok(readTool('composables/useConnectionTree.js').includes('删除连接失败'))
  assert.ok(readTool('composables/databaseClientLifecycle.js').includes('if (unmounted) return'))
  assert.ok(readTool('composables/databaseClientHandlers.js').includes('保存连接失败'))
  assert.ok(readTool('composables/tableRowActions.js').includes('escapeSqlIdent'))
  assert.ok(readTool('composables/tableContextMenus.js').includes('escapeSqlIdent'))
  assert.ok(readTool('composables/useWorkspaceTabs.js').includes('escapeSqlIdent'))
})
