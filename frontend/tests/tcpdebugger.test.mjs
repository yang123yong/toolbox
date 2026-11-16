import test from 'node:test'
import assert from 'node:assert/strict'
import { reactive, ref } from 'vue'
import { useTcpStatus } from '../src/tools/tcp-debugger/composables/useTcpStatus.js'
import { useTcpServer } from '../src/tools/tcp-debugger/composables/useTcpServer.js'
import { useTcpClient } from '../src/tools/tcp-debugger/composables/useTcpClient.js'

test('tcp debugger status synchronization updates active server host and port', () => {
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

  const { applyStatus } = useTcpStatus({
    tool: {},
    runner: {},
    silentRun: async () => null,
    client,
    server,
    logs,
    autoScroll,
    scrollToBottom: () => {},
  })

  // 1. 当服务端在后端已开启（如 [::]:8004 监听中），applyStatus 应将端口与 Host 同步到响应式 server 对象中
  applyStatus({
    server: {
      running: true,
      host: '0.0.0.0',
      port: 8004,
      localAddr: '[::]:8004',
      clients: [],
      rxBytes: 1024,
      txBytes: 2048,
    },
  })

  assert.equal(server.running, true)
  assert.equal(server.port, 8004, 'server.port 应与实际运行端口 8004 保持同步')
  assert.equal(server.host, '0.0.0.0')
  assert.equal(server.localAddr, '[::]:8004')

  // 2. 验证兜底解析：若后端仅提供 localAddr 字符串未带 port 字段，仍能精确截取端口
  applyStatus({
    server: {
      running: true,
      localAddr: '192.168.1.100:9999',
      clients: [],
      rxBytes: 0,
      txBytes: 0,
    },
  })
  assert.equal(server.port, 9999, '应成功从 localAddr 中提取端口')

  // 3. 当服务停止时，不应意外重置端口
  applyStatus({
    server: {
      running: false,
      localAddr: '',
      clients: [],
      rxBytes: 0,
      txBytes: 0,
    },
  })
  assert.equal(server.running, false)
  assert.equal(server.port, 9999, '服务停止后保留当前端口配置')
})

test('tcp debugger status synchronization updates active client host and port', () => {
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

  const { applyStatus } = useTcpStatus({
    tool: {},
    runner: {},
    silentRun: async () => null,
    client,
    server,
    logs,
    autoScroll,
    scrollToBottom: () => {},
  })

  // 当客户端成功连接到目标地址时，同步 Host 与 Port
  applyStatus({
    client: {
      connected: true,
      host: '192.168.1.50',
      port: 7001,
      targetAddr: '192.168.1.50:7001',
      localAddr: '127.0.0.1:54321',
      rxBytes: 500,
      txBytes: 200,
    },
  })

  assert.equal(client.connected, true)
  assert.equal(client.port, 7001, 'client.port 应与实际连接端口 7001 保持同步')
  assert.equal(client.host, '192.168.1.50')
})
