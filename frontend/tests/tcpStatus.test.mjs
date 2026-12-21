import test from 'node:test'
import assert from 'node:assert/strict'
import { reactive, ref } from 'vue'
import { useTcpStatus } from '../src/tools/tcp-debugger/composables/useTcpStatus.js'

function createHarness(silentRun) {
  const client = reactive({
    host: '127.0.0.1',
    port: 8080,
    connected: false,
    targetAddr: '',
    localAddr: '',
    rxBytes: 0,
    txBytes: 0,
  })
  const server = reactive({
    host: '0.0.0.0',
    port: 9000,
    running: false,
    localAddr: '',
    clients: [],
    rxBytes: 0,
    txBytes: 0,
  })
  const logs = ref([])
  const autoScroll = ref(true)
  const scrolls = []
  const status = useTcpStatus({
    tool: {},
    runner: {},
    silentRun: silentRun || (async () => null),
    client,
    server,
    logs,
    autoScroll,
    scrollToBottom: () => scrolls.push(logs.value.length),
  })
  return { client, server, logs, autoScroll, scrolls, ...status }
}

function flush() {
  return new Promise((resolve) => setImmediate(resolve))
}

test('applyStatus 全量日志更新、自动滚动与客户端端口兜底解析', () => {
  const h = createHarness()
  h.applyStatus({ logs: [{ id: 1 }, { id: 2 }] })
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2])
  assert.deepEqual(h.scrolls, [2])
  const firstRef = h.logs.value
  h.applyStatus({ logs: [{ id: 1 }, { id: 2 }] })
  assert.equal(h.logs.value, firstRef)
  assert.deepEqual(h.scrolls, [2])

  h.autoScroll.value = false
  h.applyStatus({ logs: [{ id: 1 }, { id: 2 }, { id: 3 }] })
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2, 3])
  assert.deepEqual(h.scrolls, [2])

  h.autoScroll.value = true
  h.applyStatus({ logs: [{ id: 9 }] })
  assert.deepEqual(h.logs.value.map((log) => log.id), [9])
  assert.deepEqual(h.scrolls, [2])

  h.applyStatus({
    client: {
      connected: true,
      targetAddr: '10.0.0.8:7002',
      host: '10.0.0.8',
      localAddr: '127.0.0.1:55555',
      rxBytes: 10,
      txBytes: 20,
    },
  })
  assert.equal(h.client.connected, true)
  assert.equal(h.client.port, 7002)
  assert.equal(h.client.host, '10.0.0.8')
  assert.equal(h.client.rxBytes, 10)
  assert.equal(h.client.txBytes, 20)

  h.applyStatus({
    server: {
      running: true,
      localAddr: '0.0.0.0:8123',
      clients: [{ id: 'c1' }],
      rxBytes: 30,
      txBytes: 40,
    },
  })
  assert.equal(h.server.running, true)
  assert.equal(h.server.port, 8123)
  assert.deepEqual(h.server.clients, [{ id: 'c1' }])
  assert.equal(h.server.rxBytes, 30)
  assert.equal(h.server.txBytes, 40)

  h.applyStatus(null)
  assert.deepEqual(h.logs.value.map((log) => log.id), [9])
})

test('增量日志合并按 ID 去重并按 300 条上限裁剪', () => {
  const h = createHarness()
  h.applyStatus({ logs: [{ id: 1 }, { id: 2 }] })
  assert.deepEqual(h.scrolls, [2])

  h.applyStatus({ logs: [{ id: 1 }, { id: 2 }, { id: 3 }] }, true)
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2, 3])
  assert.deepEqual(h.scrolls, [2, 3])

  h.applyStatus({ logs: [{ id: 2 }, { id: 3 }] }, true)
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2, 3])
  assert.deepEqual(h.scrolls, [2, 3])

  h.applyStatus({ logs: [] }, true)
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2, 3])

  const initial = Array.from({ length: 299 }, (_, index) => ({ id: index + 1 }))
  const trim = createHarness()
  trim.applyStatus({ logs: initial })
  const fresh = Array.from({ length: 6 }, (_, index) => ({ id: 300 + index }))
  trim.applyStatus({ logs: fresh }, true)
  assert.equal(trim.logs.value.length, 300)
  assert.equal(trim.logs.value[0].id, 6)
  assert.equal(trim.logs.value.at(-1).id, 305)
  assert.deepEqual(trim.scrolls, [299, 300])
})

test('fetchStatus 使用 sinceId 增量拉取并防止并发重入', async () => {
  const payloads = []
  let responses = []
  let gate = null
  const h = createHarness(async (payload) => {
    payloads.push(payload)
    if (gate) await gate.promise
    return responses.shift() ?? null
  })

  responses = [{
    logs: [{ id: 1 }, { id: 2 }],
    client: { connected: true, targetAddr: '127.0.0.1:9000', host: '127.0.0.1', localAddr: '', rxBytes: 1, txBytes: 2 },
  }]
  const first = await h.fetchStatus()
  assert.deepEqual(payloads, [{ action: 'status', sinceId: 0 }])
  assert.deepEqual(first.logs.map((log) => log.id), [1, 2])
  assert.equal(h.client.connected, true)
  assert.equal(h.client.port, 9000)

  responses = [{ logs: [{ id: 2 }, { id: 3 }] }]
  await h.fetchStatus()
  assert.deepEqual(payloads[1], { action: 'status', sinceId: 2 })
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2, 3])

  // 并发调用：第二次直接返回 null，不重复请求
  let resolveGate
  gate = { promise: new Promise((resolve) => { resolveGate = resolve }) }
  responses = [{ logs: [{ id: 4 }] }]
  const pending = h.fetchStatus()
  assert.equal(await h.fetchStatus(), null)
  resolveGate()
  gate = null
  const result = await pending
  assert.deepEqual(result.logs.map((log) => log.id), [4])
  assert.equal(payloads.length, 3)
  assert.deepEqual(payloads[2], { action: 'status', sinceId: 3 })
  assert.deepEqual(h.logs.value.map((log) => log.id), [1, 2, 3, 4])

  responses = []
  assert.equal(await h.fetchStatus(), null)
})

test('formatBytes、stringToHex 与 hexToString 边界值', () => {
  const h = createHarness()
  assert.equal(h.formatBytes(0), '0 B')
  assert.equal(h.formatBytes(undefined), '0 B')
  assert.equal(h.formatBytes(1023), '1023 B')
  assert.equal(h.formatBytes(1024), '1 KB')
  assert.equal(h.formatBytes(1536), '1.5 KB')
  assert.equal(h.formatBytes(1024 * 1024), '1 MB')
  assert.equal(h.formatBytes(1.5 * 1024 * 1024), '1.5 MB')
  assert.equal(h.formatBytes(1024 ** 3), '1 GB')

  assert.equal(h.stringToHex(''), '')
  assert.equal(h.stringToHex(null), '')
  assert.equal(h.stringToHex('AB'), '41 42')
  assert.equal(h.stringToHex('中'), 'E4 B8 AD')

  assert.equal(h.hexToString(''), '')
  assert.equal(h.hexToString(null), '')
  assert.equal(h.hexToString('41 42'), 'AB')
  assert.equal(h.hexToString('e4b8ad'), '中')
})

test('isBusy 随连接与服务状态响应式变化', () => {
  const h = createHarness()
  assert.equal(h.isBusy.value, false)
  h.client.connected = true
  assert.equal(h.isBusy.value, true)
  h.client.connected = false
  h.server.running = true
  assert.equal(h.isBusy.value, true)
  h.server.running = false
  assert.equal(h.isBusy.value, false)
})

test('startPolling 按忙闲自适应轮询，stopPolling 清理定时器', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const payloads = []
  const h = createHarness(async (payload) => {
    payloads.push(payload)
    return { logs: [{ id: payloads.length }] }
  })
  const active = ref(true)
  h.startPolling(active)
  assert.equal(payloads.length, 0)
  h.client.connected = true
  t.mock.timers.tick(600)
  await flush()
  assert.equal(payloads.length, 1)
  assert.deepEqual(payloads[0], { action: 'status', sinceId: 0 })
  assert.deepEqual(h.logs.value.map((log) => log.id), [1])

  // 活跃状态下一次间隔为 200ms
  t.mock.timers.tick(199)
  await flush()
  assert.equal(payloads.length, 1)
  t.mock.timers.tick(1)
  await flush()
  assert.equal(payloads.length, 2)
  assert.deepEqual(payloads[1], { action: 'status', sinceId: 1 })

  h.stopPolling()
  t.mock.timers.tick(1000)
  await flush()
  assert.equal(payloads.length, 2)
})

test('非活跃标签不轮询，triggerQuickSync 立即拉取并在 60/180ms 补拉', async (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const payloads = []
  const h = createHarness(async (payload) => {
    payloads.push(payload)
    return { logs: [{ id: payloads.length }] }
  })
  const active = ref(false)
  h.startPolling(active)
  t.mock.timers.tick(1000)
  await flush()
  assert.equal(payloads.length, 0)

  active.value = true
  h.startPolling(active)
  active.value = false
  t.mock.timers.tick(1000)
  await flush()
  assert.equal(payloads.length, 0)

  active.value = true
  h.startPolling(active)
  h.triggerQuickSync()
  await flush()
  assert.equal(payloads.length, 1)
  t.mock.timers.tick(60)
  await flush()
  assert.equal(payloads.length, 2)
  t.mock.timers.tick(120)
  await flush()
  assert.equal(payloads.length, 3)
  h.stopPolling()

  const inactive = createHarness(async () => { throw new Error('should not fetch') })
  inactive.startPolling(ref(false))
  inactive.triggerQuickSync()
  await flush()
})
