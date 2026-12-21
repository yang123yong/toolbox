import test from 'node:test'
import assert from 'node:assert/strict'
import {
  clearDiagnostics,
  errorMessage,
  getDiagnostics,
  recordToolError,
  redactSensitiveText,
  updateConnection,
  useToolFeedback,
} from '../src/composables/toolFeedback.js'

test('redactSensitiveText 隐藏认证头、键值密钥、私钥块与 URL 凭据', () => {
  assert.equal(redactSensitiveText(null), '')
  assert.equal(redactSensitiveText(undefined), '')
  assert.equal(redactSensitiveText('Authorization: Bearer abc.def-123'), 'Authorization: [已隐藏]')
  assert.equal(redactSensitiveText('authorization="Basic dXNlcjpwYXNz"'), 'authorization=[已隐藏]')
  assert.equal(redactSensitiveText('proxy-authorization: Bearer p1'), 'proxy-authorization: [已隐藏]')
  assert.equal(
    redactSensitiveText('{"password":"two words","token":"tok-1","api_key":"k-1"}'),
    '{"password":[已隐藏],"token":[已隐藏],"api_key":[已隐藏]}',
  )
  assert.equal(redactSensitiveText("passphrase='a\\'b'"), 'passphrase=[已隐藏]')
  assert.equal(
    redactSensitiveText('before\n-----BEGIN RSA PRIVATE KEY-----\nMIIabc\n-----END RSA PRIVATE KEY-----\nafter'),
    'before\n[私钥已隐藏]\nafter',
  )
  assert.equal(redactSensitiveText('postgres://user:secret@db.local:5432/app'), 'postgres://user:[已隐藏]@db.local:5432/app')
  assert.equal(redactSensitiveText('plain text'), 'plain text')
})

test('errorMessage 兜底、脱敏并截断到 4000 字符', () => {
  assert.equal(errorMessage(null), '操作失败，请重试')
  assert.equal(errorMessage(undefined), '操作失败，请重试')
  assert.equal(errorMessage(''), '操作失败，请重试')
  assert.equal(errorMessage('plain failure'), 'plain failure')
  assert.equal(errorMessage({ message: 'object failure' }), 'object failure')
  assert.equal(errorMessage(new Error('token=secret-value')), 'token=[已隐藏]')
  const long = errorMessage('x'.repeat(5000))
  assert.equal(long.length, 4000)
  assert.equal(long, 'x'.repeat(4000))
})

test('useToolFeedback 按 toolId 缓存同一份响应式状态', () => {
  const first = useToolFeedback('feedback-cache')
  const second = useToolFeedback('feedback-cache')
  assert.equal(first, second)
  assert.equal(useToolFeedback(), useToolFeedback('settings'))
  assert.deepEqual(
    {
      status: first.status,
      statusText: first.statusText,
      error: first.error,
      elapsed: first.elapsed,
      running: first.running,
      saveState: first.saveState,
      saveError: first.saveError,
      connection: first.connection,
      connectionText: first.connectionText,
    },
    {
      status: 'idle',
      statusText: '就绪',
      error: '',
      elapsed: 0,
      running: false,
      saveState: '',
      saveError: '',
      connection: '',
      connectionText: '',
    },
  )
})

test('updateConnection 覆盖客户端/服务端与 connected/running 组合', () => {
  const state = useToolFeedback('feedback-connection')
  const cases = [
    [{ client: { connected: true }, server: { running: true } }, 'connected', '客户端已连接 · 服务运行中'],
    [{ client: { connected: true }, server: { running: false } }, 'connected', '客户端已连接'],
    [{ client: { connected: false }, server: { running: false } }, 'disconnected', '未连接 / 服务已停止'],
    [{ client: { connected: false }, server: { running: true } }, 'connected', '服务运行中'],
    [{ client: { connected: true } }, 'connected', '客户端已连接'],
    [{ server: { running: false } }, 'disconnected', '未连接 / 服务已停止'],
    [{ connected: true }, 'connected', '已连接'],
    [{ connected: false }, 'disconnected', '未连接'],
    [{ running: true }, 'connected', '运行中'],
    [{ running: false }, 'disconnected', '已停止'],
  ]
  for (const [result, connection, text] of cases) {
    updateConnection('feedback-connection', {}, result)
    assert.equal(state.connection, connection)
    assert.equal(state.connectionText, text)
  }

  const untouched = useToolFeedback('feedback-connection-noop')
  for (const result of [null, undefined, 'text', 42, {}, { client: {} }, { server: { clients: [] } }]) {
    updateConnection('feedback-connection-noop', {}, result)
  }
  assert.equal(untouched.connection, '')
  assert.equal(untouched.connectionText, '')
})

test('getDiagnostics 返回副本且记录字段可序列化', () => {
  clearDiagnostics()
  recordToolError('feedback-diag', 'save', new Error('token=secret'))
  const first = getDiagnostics()
  assert.equal(first.length, 1)
  assert.equal(first[0].tool, 'feedback-diag')
  assert.equal(first[0].action, 'save')
  assert.equal(first[0].message, 'token=[已隐藏]')
  assert.ok(!Number.isNaN(Date.parse(first[0].time)))
  first[0].message = 'mutated'
  first.push({ tool: 'fake' })
  const second = getDiagnostics()
  assert.equal(second.length, 1)
  assert.equal(second[0].message, 'token=[已隐藏]')
  clearDiagnostics()
  assert.equal(getDiagnostics().length, 0)
})
