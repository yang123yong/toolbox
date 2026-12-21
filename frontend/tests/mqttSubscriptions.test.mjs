import test from 'node:test'
import assert from 'node:assert/strict'
import { useMqttSubscriptions } from '../src/tools/mqtt-client/composables/useMqttSubscriptions.js'

function createHarness(overrides = {}) {
  const calls = []
  const toasts = []
  const applied = []
  const runnerState = { error: '' }
  let handler = async () => ({ ok: true })
  const run = async (payload, okText) => {
    calls.push({ payload, okText })
    return handler(payload)
  }
  const sub = useMqttSubscriptions({
    run,
    runnerState,
    showToast: (message, type) => toasts.push({ message, type }),
    onStatusApply: (res) => applied.push(res),
    ...overrides,
  })
  return {
    sub,
    calls,
    toasts,
    applied,
    runnerState,
    setHandler(next) { handler = next },
  }
}

test('订阅表单校验并提交订阅参数', async () => {
  const h = createHarness()
  const { sub } = h
  assert.equal(sub.newSub.topic, 'test/topic')
  assert.equal(sub.newSub.qos, 0)
  assert.equal(sub.newSub.color, '#39c5bb')
  assert.equal(sub.quickSubTopics.length, 4)
  assert.equal(sub.colorPalette.length, 8)
  assert.equal(sub.colorPalette[0], '#39c5bb')

  sub.newSub.topic = '   '
  assert.equal(await sub.handleSubscribe(), false)
  assert.deepEqual(h.toasts, [{ message: '请输入要订阅的主题 (Topic)', type: 'warn' }])
  assert.equal(h.calls.length, 0)

  sub.newSub.topic = '  sensors/+/temp  '
  sub.newSub.qos = '1'
  sub.newSub.color = '#123456'
  sub.showAddSubModal.value = true
  const response = { ok: true, subscriptions: ['sensors/+/temp'] }
  h.setHandler(async () => response)
  assert.equal(await sub.handleSubscribe(), true)
  assert.deepEqual(h.calls, [{
    payload: { action: 'subscribe', topic: 'sensors/+/temp', qos: 1, color: '#123456' },
    okText: '已订阅主题: sensors/+/temp',
  }])
  assert.deepEqual(h.applied, [response])
  assert.equal(sub.showAddSubModal.value, false)

  sub.newSub.topic = 'ignored/default'
  sub.newSub.qos = 'invalid'
  h.setHandler(async () => ({ ok: true }))
  assert.equal(await sub.handleSubscribe('  custom/topic '), true)
  assert.deepEqual(h.calls.at(-1), {
    payload: { action: 'subscribe', topic: 'custom/topic', qos: 0, color: '#123456' },
    okText: '已订阅主题: custom/topic',
  })
})

test('订阅失败时提示后端错误并保持弹窗打开', async () => {
  const h = createHarness()
  const { sub } = h
  sub.showAddSubModal.value = true
  h.setHandler(async () => null)
  assert.equal(await sub.handleSubscribe('a/b'), false)
  assert.deepEqual(h.toasts.at(-1), { message: '订阅主题失败', type: 'error' })
  assert.equal(sub.showAddSubModal.value, true)
  assert.equal(h.applied.length, 0)

  h.runnerState.error = 'not connected'
  assert.equal(await sub.handleSubscribe('a/b'), false)
  assert.deepEqual(h.toasts.at(-1), { message: 'not connected', type: 'error' })
  assert.equal(sub.showAddSubModal.value, true)
})

test('取消订阅成功与失败路径', async () => {
  const h = createHarness()
  const { sub } = h
  const response = { ok: true, subscriptions: [] }
  h.setHandler(async () => response)
  assert.equal(await sub.handleUnsubscribe('a/b'), true)
  assert.deepEqual(h.calls, [{ payload: { action: 'unsubscribe', topic: 'a/b' }, okText: '已取消订阅: a/b' }])
  assert.deepEqual(h.applied, [response])

  h.runnerState.error = 'offline'
  h.setHandler(async () => null)
  assert.equal(await sub.handleUnsubscribe('a/b'), false)
  assert.deepEqual(h.toasts.at(-1), { message: 'offline', type: 'error' })

  // 未提供 onStatusApply 时仍可正常工作
  const noCallback = createHarness({ onStatusApply: undefined })
  noCallback.setHandler(async () => response)
  assert.equal(await noCallback.sub.handleUnsubscribe('c/d'), true)
  assert.equal(noCallback.toasts.length, 0)
})

test('主题颜色映射优先精确匹配再通配符匹配，并支持更新订阅列表', async () => {
  const h = createHarness()
  const { sub } = h
  sub.setSubscriptions([
    { topic: 'sensor/+/temp', color: '#ff0000' },
    { topic: 'exact/topic', color: '#00ff00' },
    { topic: 'no-color' },
  ])
  assert.equal(sub.getTopicColor('exact/topic'), '#00ff00')
  assert.equal(sub.getTopicColor('sensor/1/temp'), '#ff0000')
  assert.equal(sub.getTopicColor('no-color'), '#58a6ff')
  assert.equal(sub.getTopicColor('unknown/topic'), '#58a6ff')

  assert.equal(sub.matchMqttTopic('test/#', 'test/a/b'), true)
  assert.equal(sub.matchMqttTopic('test/#', 'Test/a'), false)
  assert.equal(sub.matchMqttTopic('a/+/c', 'a/b/c'), true)
  assert.equal(sub.matchMqttTopic('a/+/c', 'a/b/d'), false)

  sub.setSubscriptions(null)
  assert.deepEqual([...sub.subscriptions.value], [])
  assert.equal(sub.getTopicColor('exact/topic'), '#58a6ff')
})
