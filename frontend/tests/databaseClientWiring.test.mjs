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
