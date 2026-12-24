import test from 'node:test'
import assert from 'node:assert/strict'
import { reactive, ref } from 'vue'
import { useRequestExecutor } from '../src/tools/http-client/composables/useRequestExecutor.js'

test('http client executor can send and handle successful response', async () => {
  const currentReq = reactive({
    method: 'GET',
    url: 'https://example.com/api',
    queryParams: [],
    headers: [],
    bodyType: 'none',
    rawBody: '',
    formData: [],
    urlEncodedData: [],
    authType: 'none',
    timeoutMs: 5000,
    followRedirects: true,
    insecureSkipVerify: false,
    name: '测试接口',
  })
  const activeProject = ref({
    id: 'proj_1',
    name: '默认项目',
    history: [],
  })
  const runner = reactive({
    running: false,
    status: 'idle',
    statusText: '就绪',
  })

  let runCalled = false
  async function mockRun(payload) {
    runCalled = true
    runner.running = true
    return {
      success: true,
      statusCode: 200,
      statusText: 'OK',
      bodyText: '{"code":0}',
      timing: { totalDurationMs: 45 },
    }
  }

  const executor = useRequestExecutor({
    currentReq,
    activeProject,
    runner,
    run: mockRun,
    reset: () => { runner.running = false },
    buildEffectiveRequestData: () => ({
      targetUrl: currentReq.url,
      queryParams: [],
      headers: [],
    }),
    saveToStorage: () => {},
    showToast: () => {},
    copy: () => {},
    ensureTrailingEmptyRows: () => {},
  })

  await executor.sendRequest()

  assert.equal(runCalled, true)
  assert.equal(executor.responseResult.value?.success, true)
  assert.equal(executor.responseResult.value?.statusCode, 200)
  assert.equal(activeProject.value.history.length, 1)
})

test('http client executor can cancel active in-flight request', async () => {
  const currentReq = reactive({
    method: 'GET',
    url: 'https://example.com/slow',
    queryParams: [],
    headers: [],
    bodyType: 'none',
    rawBody: '',
    formData: [],
    urlEncodedData: [],
    authType: 'none',
    timeoutMs: 30000,
    followRedirects: true,
    insecureSkipVerify: false,
    name: '慢接口',
  })
  const activeProject = ref({
    id: 'proj_1',
    name: '默认项目',
    history: [],
  })
  const runner = reactive({
    running: false,
    status: 'idle',
    statusText: '就绪',
  })

  let resolveRun
  let resetCalled = false
  const runPromise = new Promise(resolve => {
    resolveRun = resolve
  })

  async function mockSlowRun(payload) {
    runner.running = true
    return runPromise
  }

  let toastMsg = ''
  const executor = useRequestExecutor({
    currentReq,
    activeProject,
    runner,
    run: mockSlowRun,
    reset: () => {
      resetCalled = true
      runner.running = false
      runner.status = 'idle'
    },
    buildEffectiveRequestData: () => ({
      targetUrl: currentReq.url,
      queryParams: [],
      headers: [],
    }),
    saveToStorage: () => {},
    showToast: msg => { toastMsg = msg },
    copy: () => {},
    ensureTrailingEmptyRows: () => {},
  })

  // 1. 发起请求
  const sendPromise = executor.sendRequest()
  assert.equal(runner.running, true)

  // 2. 发起取消
  await executor.cancelRequest()

  assert.equal(resetCalled, true)
  assert.equal(runner.running, false)
  assert.equal(executor.responseResult.value?.success, false)
  assert.match(executor.responseResult.value?.errorMessage, /取消/)
  assert.equal(toastMsg, '已取消请求')

  // 3. 模拟底层延迟完成，验证不会覆盖取消状态，也不会追加历史
  resolveRun({
    success: true,
    statusCode: 200,
    bodyText: 'delayed response',
  })
  await sendPromise

  assert.equal(executor.responseResult.value?.success, false)
  assert.match(executor.responseResult.value?.errorMessage, /取消/)
  assert.equal(activeProject.value.history.length, 0)
})

test('http client executor evicts least recently used response cache', async () => {
  const currentReq = reactive({
    id: 'api_0',
    method: 'GET',
    url: 'https://example.com/api',
    queryParams: [],
    headers: [],
    bodyType: 'none',
    rawBody: '',
    formData: [],
    urlEncodedData: [],
    authType: 'none',
    timeoutMs: 5000,
    followRedirects: true,
    insecureSkipVerify: false,
    name: '接口',
  })
  const activeProject = ref({ id: 'proj_1', name: '默认项目', history: [] })
  const runner = reactive({ running: false, status: 'idle', statusText: '就绪' })

  async function mockRun() {
    return {
      success: true,
      statusCode: 200,
      statusText: 'OK',
      bodyText: '{}',
      timing: { totalDurationMs: 1 },
    }
  }

  const executor = useRequestExecutor({
    currentReq,
    activeProject,
    runner,
    run: mockRun,
    reset: () => { runner.running = false },
    buildEffectiveRequestData: () => ({ targetUrl: currentReq.url, queryParams: [], headers: [] }),
    saveToStorage: () => {},
    showToast: () => {},
    copy: () => {},
    ensureTrailingEmptyRows: () => {},
  })

  // 依次写入 21 个接口响应，超过 LRU 上限 20
  for (let i = 1; i <= 21; i += 1) {
    currentReq.id = `api_${i}`
    await executor.sendRequest()
  }

  currentReq.id = 'api_1'
  assert.equal(executor.responseResult.value, null, '最久未使用的响应应被淘汰')
  currentReq.id = 'api_2'
  assert.equal(executor.responseResult.value?.success, true, '较新的响应应保留')
  currentReq.id = 'api_21'
  assert.equal(executor.responseResult.value?.success, true, '最新写入的响应应保留')
})
