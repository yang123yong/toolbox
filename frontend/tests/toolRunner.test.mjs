import test from 'node:test'
import assert from 'node:assert/strict'
import { FRONTEND_PAYLOAD_LIMIT, useToolRunner } from '../src/composables/useToolRunner.js'
import { clearDiagnostics, getDiagnostics } from '../src/composables/toolFeedback.js'

const calls = []
let handler = async () => ({})

globalThis.window = {
  go: {
    main: {
      App: {
        RunTool(toolId, rawPayload) {
          const payload = JSON.parse(rawPayload)
          calls.push({ toolId, payload })
          return handler(toolId, payload)
        },
      },
    },
  },
}

function deferred() {
  let resolve
  let reject
  const promise = new Promise((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function resetMock(nextHandler = async () => ({})) {
  calls.length = 0
  handler = nextHandler
}

test('run 成功时写入结果、耗时、自定义状态文案与后端调用参数', async () => {
  clearDiagnostics()
  const descriptor = Object.getOwnPropertyDescriptor(globalThis, 'performance')
  let now = 100
  Object.defineProperty(globalThis, 'performance', { value: { now: () => now }, configurable: true })
  try {
    resetMock(async () => {
      now = 275
      return { ok: true, value: 42 }
    })
    const runner = useToolRunner({ id: 'runner-ok' })
    const result = await runner.run({ action: 'save', value: 42 }, '保存成功')
    assert.deepEqual(result, { ok: true, value: 42 })
    assert.deepEqual(runner.state.result, { ok: true, value: 42 })
    assert.equal(runner.state.status, 'ok')
    assert.equal(runner.state.statusText, '保存成功')
    assert.equal(runner.state.elapsed, 175)
    assert.equal(runner.state.running, false)
    assert.equal(runner.state.error, '')
    assert.deepEqual(calls, [{ toolId: 'runner-ok', payload: { action: 'save', value: 42 } }])

    resetMock(async () => ({ success: true }))
    const second = await runner.run({ action: 'ping' })
    assert.deepEqual(second, { success: true })
    assert.equal(runner.state.statusText, '操作完成')
    assert.equal(runner.state.error, '')

    // 带额外字段的 error 结果不视为失败
    resetMock(async () => ({ error: 'not fatal', extra: 1 }))
    const tolerated = await runner.run({ action: 'save' })
    assert.deepEqual(tolerated, { error: 'not fatal', extra: 1 })
    assert.equal(runner.state.status, 'ok')
  } finally {
    Object.defineProperty(globalThis, 'performance', descriptor)
  }
})

test('run 将失败结果与异常映射为错误状态并记录诊断', async () => {
  clearDiagnostics()
  const runner = useToolRunner('runner-fail')
  const cases = [
    [async () => ({ ok: false, error: 'boom' }), 'boom'],
    [async () => ({ error: 'only-error' }), 'only-error'],
    [async () => ({ success: false, message: 'nope' }), 'nope'],
    [async () => ({ ok: false }), '操作失败'],
    [async () => { throw new Error('network down') }, 'network down'],
  ]
  for (const [fn, expected] of cases) {
    resetMock(fn)
    const result = await runner.run({ action: 'save' })
    assert.equal(result, null)
    assert.equal(runner.state.status, 'error')
    assert.equal(runner.state.statusText, expected)
    assert.equal(runner.state.error, expected)
    assert.equal(runner.state.result, null)
    assert.equal(runner.state.running, false)
  }
  const diagnostics = getDiagnostics()
  assert.equal(diagnostics.length, cases.length)
  assert.ok(diagnostics.every((entry) => entry.tool === 'runner-fail' && entry.action === 'save'))
  assert.equal(diagnostics[0].message, 'boom')
  assert.equal(diagnostics[4].message, 'network down')

  // 默认动作名与错误信息脱敏
  resetMock(async () => { throw new Error('password=top-secret') })
  await runner.run({})
  assert.equal(runner.state.error, 'password=[已隐藏]')
  assert.equal(getDiagnostics().at(-1).action, 'run')
  assert.equal(getDiagnostics().at(-1).message, 'password=[已隐藏]')
  assert.ok(!JSON.stringify(getDiagnostics()).includes('top-secret'))
})

test('缺少桌面后端时 run 与 silentRun 返回 null 并提示', async () => {
  clearDiagnostics()
  const app = globalThis.window.go.main.App
  const saved = app.RunTool
  delete app.RunTool
  try {
    const runner = useToolRunner('runner-no-backend')
    assert.equal(await runner.run({ action: 'save' }), null)
    assert.equal(runner.state.status, 'error')
    assert.equal(runner.state.error, '当前预览未连接桌面后端，请在工具箱应用中操作')
    assert.equal(await runner.silentRun({ action: 'logs' }), null)
    // 轮询动作失败不覆盖普通操作状态
    assert.equal(runner.state.status, 'error')
    assert.equal(await runner.silentRun({}), null)
    assert.deepEqual(getDiagnostics().map((entry) => entry.action), ['save', 'logs', 'background'])
  } finally {
    app.RunTool = saved
  }
})

test('并发 run 仅最新请求写入状态，过期失败仍记录诊断但不覆盖界面', async () => {
  clearDiagnostics()
  const first = deferred()
  const second = deferred()
  resetMock((_, payload) => (payload.id === 1 ? first.promise : second.promise))
  const runner = useToolRunner('runner-overlap')
  const oldRun = runner.run({ action: 'connect', id: 1 })
  const latestRun = runner.run({ action: 'connect', id: 2 })
  assert.equal(runner.state.running, true)
  assert.equal(runner.state.status, 'running')
  assert.equal(runner.state.statusText, '处理中…')
  assert.equal(runner.state.result, null)

  second.resolve({ connected: true })
  assert.deepEqual(await latestRun, { connected: true })
  assert.equal(runner.state.status, 'ok')
  assert.deepEqual(runner.state.result, { connected: true })
  assert.equal(runner.state.connection, 'connected')
  assert.equal(runner.state.connectionText, '已连接')
  assert.equal(runner.state.running, true)

  first.reject(new Error('late failure'))
  assert.equal(await oldRun, null)
  assert.equal(runner.state.status, 'ok')
  assert.equal(runner.state.error, '')
  assert.deepEqual(runner.state.result, { connected: true })
  assert.equal(runner.state.connection, 'connected')
  assert.equal(runner.state.running, false)
  assert.deepEqual(getDiagnostics().map((entry) => entry.message), ['late failure'])
})

test('reset 清空挂起请求并忽略其后续结果', async () => {
  const pending = deferred()
  resetMock(() => pending.promise)
  const runner = useToolRunner('runner-reset')
  const operation = runner.run({ action: 'save' })
  assert.equal(runner.state.running, true)
  runner.reset()
  assert.deepEqual(
    {
      running: runner.state.running,
      status: runner.state.status,
      statusText: runner.state.statusText,
      elapsed: runner.state.elapsed,
      result: runner.state.result,
      error: runner.state.error,
    },
    { running: false, status: 'idle', statusText: '就绪', elapsed: 0, result: null, error: '' },
  )
  pending.resolve({ connected: true })
  assert.deepEqual(await operation, { connected: true })
  assert.equal(runner.state.status, 'idle')
  assert.equal(runner.state.result, null)
  assert.equal(runner.state.running, false)
  assert.notEqual(runner.state.connection, 'connected')

  const failing = deferred()
  resetMock(() => failing.promise)
  const secondOperation = runner.run({ action: 'save' })
  runner.reset()
  failing.reject(new Error('after reset'))
  assert.equal(await secondOperation, null)
  assert.equal(runner.state.status, 'idle')
  assert.equal(runner.state.error, '')
})

test('silentRun 区分普通动作与轮询动作的状态更新', async () => {
  clearDiagnostics()
  const runner = useToolRunner('runner-silent')
  resetMock(async () => ({ success: true }))
  assert.deepEqual(await runner.silentRun({ action: 'save' }), { success: true })
  assert.equal(runner.state.status, 'ok')
  assert.equal(runner.state.statusText, '操作完成')
  assert.equal(runner.state.error, '')

  resetMock(async () => { throw new Error('disk full') })
  assert.equal(await runner.silentRun({ action: 'save' }), null)
  assert.equal(runner.state.status, 'error')
  assert.equal(runner.state.statusText, 'disk full')
  assert.equal(runner.state.error, 'disk full')
  await assert.rejects(runner.silentRun({ action: 'save' }, { throwOnError: true }), /disk full/)

  // 轮询动作成功不覆盖当前状态，但可更新连接信息
  resetMock(async () => ({ connected: true }))
  assert.deepEqual(await runner.silentRun({ action: 'status' }), { connected: true })
  assert.equal(runner.state.status, 'error')
  assert.equal(runner.state.error, 'disk full')
  assert.equal(runner.state.connection, 'connected')
  assert.equal(runner.state.connectionText, '已连接')

  // 已连接状态下轮询失败只把连接置为 unknown
  resetMock(async () => { throw new Error('offline') })
  assert.equal(await runner.silentRun({ action: 'status' }), null)
  assert.equal(runner.state.status, 'error')
  assert.equal(runner.state.connection, 'unknown')
  assert.equal(runner.state.connectionText, '状态获取失败，请检查连接')

  // 未连接时轮询失败保持连接状态不变
  const fresh = useToolRunner('runner-silent-disconnected')
  assert.equal(await fresh.silentRun({ action: 'logs' }), null)
  assert.equal(fresh.state.connection, '')
  assert.equal(fresh.state.connectionText, '')
})

test('silentRun 对全部轮询动作保持静默', async () => {
  const pollActions = ['status', 'get-status', 'get_status', 'poll', 'logs', 'get-ports', 'packet-detail', 'export-packets', 'load-capture', 'release-capture']
  for (const action of pollActions) {
    const runner = useToolRunner(`runner-poll-${action}`)
    runner.state.status = 'error'
    runner.state.error = 'keep'
    resetMock(async () => ({ success: true }))
    assert.deepEqual(await runner.silentRun({ action }), { success: true })
    assert.equal(runner.state.status, 'error', `${action} 不应改写状态`)
    assert.equal(runner.state.error, 'keep')
  }
})

test('silentRun 过期请求不更新状态并按 throwOnError 决定是否抛出', async () => {
  clearDiagnostics()
  const first = deferred()
  const second = deferred()
  resetMock((_, payload) => (payload.id === 1 ? first.promise : second.promise))
  const runner = useToolRunner('runner-stale')
  const staleSuccess = runner.silentRun({ action: 'save', id: 1 })
  const latest = runner.silentRun({ action: 'save', id: 2 })
  second.resolve({ connected: false })
  assert.deepEqual(await latest, { connected: false })
  assert.equal(runner.state.status, 'ok')
  assert.equal(runner.state.connection, 'disconnected')
  first.resolve({ connected: true })
  assert.deepEqual(await staleSuccess, { connected: true })
  assert.equal(runner.state.connection, 'disconnected')
  assert.equal(runner.state.status, 'ok')

  const failing = deferred()
  const winner = deferred()
  resetMock((_, payload) => (payload.id === 3 ? failing.promise : winner.promise))
  const staleFailure = runner.silentRun({ action: 'save', id: 3 }, { throwOnError: true })
  const winnerRun = runner.silentRun({ action: 'save', id: 4 })
  winner.resolve({ success: true })
  await winnerRun
  assert.equal(runner.state.status, 'ok')
  failing.reject(new Error('stale boom'))
  await assert.rejects(staleFailure, /stale boom/)
  assert.equal(runner.state.status, 'ok')
  assert.equal(runner.state.error, '')
  assert.ok(getDiagnostics().some((entry) => entry.message === 'stale boom'))
})

test('导出前端载荷上限常量', () => {
  assert.equal(FRONTEND_PAYLOAD_LIMIT, 256 * 1024)
})
