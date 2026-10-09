<script setup>
import { computed, inject, onMounted, onUnmounted, reactive, ref, watch, nextTick } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('tcp-debugger')
const { copy } = useClipboard()

const subMode = inject('subMode', ref(''))
const isStandalone = inject('isStandalone', ref(false))

// 仅在主窗口整体模式下显示顶部模式切换页签与弹窗按钮；在独立客户端/服务端窗口中隐藏
const showModeTabs = computed(() => !subMode.value)

// 视图切换: 'client' (客户端) | 'server' (服务端)
const activeMode = ref('client')

watch(
  subMode,
  (val) => {
    if (val === 'client' || val === 'server') {
      activeMode.value = val
    }
  },
  { immediate: true }
)

const { isLaunching, launchTool } = useStandaloneLauncher()

// 弹出独立子窗口
async function popOutClient() {
  await launchTool('tcp-debugger:client', 'TCP 客户端')
}

async function popOutServer() {
  await launchTool('tcp-debugger:server', 'TCP 服务端')
}

// 交互状态与反馈
const actionType = ref('')
const clientError = ref('')
const serverError = ref('')

// 客户端模型
const client = reactive({
  host: '127.0.0.1',
  port: 9000,
  connected: false,
  targetAddr: '',
  localAddr: '',
  rxBytes: 0,
  txBytes: 0,
  dataType: 'text', // 'text' 或 'hex'
  sendText: 'Hello TCP Server!',
  appendCrlf: true,
  autoSend: false,
  autoSendInterval: 1000,
})

// 服务端模型
const server = reactive({
  host: '0.0.0.0',
  port: 9000,
  running: false,
  localAddr: '',
  clients: [],
  targetClientId: 'all', // 'all' 或 特定 clientId
  rxBytes: 0,
  txBytes: 0,
  dataType: 'text', // 'text' 或 'hex'
  sendText: 'Welcome to TCP Server!',
  appendCrlf: true,
})

// 日志模型
const logs = ref([])
const displayFormat = ref('both') // 'both' | 'text' | 'hex'
const autoScroll = ref(true)
const logsContainerEl = ref(null)

let pollTimer = null
let autoSendTimer = null

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'tcp-debugger'))
const isBusy = computed(() => client.connected || server.running)

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (isBusy.value && isActive.value) {
      fetchStatus()
    } else if (!isBusy.value) {
      stopPolling()
    }
  }, 1000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

watch(isActive, (active) => {
  if (active) {
    fetchStatus()
    if (isBusy.value) {
      startPolling()
    }
  } else {
    stopPolling()
  }
})

onMounted(async () => {
  if (subMode.value === 'client') {
    activeMode.value = 'client'
  } else if (subMode.value === 'server') {
    activeMode.value = 'server'
  }
  await fetchStatus()
  if (isBusy.value && isActive.value) {
    startPolling()
  }
})

onUnmounted(() => {
  stopPolling()
  stopAutoSend()
})

function applyStatus(res) {
  if (!res) return
  if (res.client) {
    client.connected = res.client.connected
    client.targetAddr = res.client.targetAddr
    client.localAddr = res.client.localAddr
    client.rxBytes = res.client.rxBytes
    client.txBytes = res.client.txBytes
  }
  if (res.server) {
    server.running = res.server.running
    server.localAddr = res.server.localAddr
    const newClients = res.server.clients || []
    if (newClients.length !== server.clients.length || JSON.stringify(newClients) !== JSON.stringify(server.clients)) {
      server.clients = newClients
    }
    server.rxBytes = res.server.rxBytes
    server.txBytes = res.server.txBytes
  }
  if (res.logs) {
    const newLogs = res.logs || []
    const lastOld = logs.value[logs.value.length - 1]
    const lastNew = newLogs[newLogs.length - 1]
    if (newLogs.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
      const prevCount = logs.value.length
      logs.value = newLogs
      if (autoScroll.value && newLogs.length > prevCount) {
        scrollToBottom()
      }
    }
  }

  // 状态变动后自适应启停轮询
  if (isBusy.value && isActive.value) {
    startPolling()
  } else if (!isBusy.value) {
    stopPolling()
  }
}

async function fetchStatus() {
  const res = await silentRun({ action: 'status' })
  if (res) {
    applyStatus(res)
  }
}

// 客户端操作
async function connectClient() {
  clientError.value = ''
  actionType.value = 'connect'
  try {
    const targetHost = client.host || '127.0.0.1'
    const targetPort = Number(client.port) || 8080
    const res = await run(
      {
        action: 'client-connect',
        host: targetHost,
        port: targetPort,
      },
      '连接建立成功'
    )
    if (res) {
      applyStatus(res)
    } else if (runner.error) {
      clientError.value = runner.error
    }
  } catch (err) {
    clientError.value = String(err?.message || err)
  } finally {
    actionType.value = ''
  }
}

async function disconnectClient() {
  stopAutoSend()
  clientError.value = ''
  actionType.value = 'disconnect'
  try {
    const res = await run({ action: 'client-disconnect' }, '已断开连接')
    if (res) {
      applyStatus(res)
    }
  } finally {
    actionType.value = ''
  }
}

async function sendClientData() {
  if (!client.sendText) return
  clientError.value = ''
  const res = await run(
    {
      action: 'client-send',
      data: client.sendText,
      dataType: client.dataType,
      appendCrlf: client.appendCrlf,
    },
    '数据发送成功'
  )
  if (res) {
    applyStatus(res)
  } else if (runner.error) {
    clientError.value = runner.error
  }
}

function toggleAutoSend() {
  if (client.autoSend) {
    stopAutoSend()
    client.autoSend = false
  } else {
    client.autoSend = true
    const interval = Math.max(100, client.autoSendInterval || 1000)
    autoSendTimer = setInterval(() => {
      if (client.connected) {
        sendClientData()
      } else {
        stopAutoSend()
      }
    }, interval)
  }
}

function stopAutoSend() {
  if (autoSendTimer) {
    clearInterval(autoSendTimer)
    autoSendTimer = null
  }
  client.autoSend = false
}

// 服务端操作
async function startServer() {
  serverError.value = ''
  actionType.value = 'start-server'
  try {
    const listenHost = server.host || '0.0.0.0'
    const listenPort = Number(server.port) || 9000
    const res = await run(
      {
        action: 'server-start',
        host: listenHost,
        port: listenPort,
      },
      'TCP 服务端开启成功'
    )
    if (res) {
      applyStatus(res)
    } else if (runner.error) {
      serverError.value = runner.error
    }
  } catch (err) {
    serverError.value = String(err?.message || err)
  } finally {
    actionType.value = ''
  }
}

async function stopServer() {
  serverError.value = ''
  actionType.value = 'stop-server'
  try {
    const res = await run({ action: 'server-stop' }, 'TCP 服务端已停止')
    if (res) {
      applyStatus(res)
    }
  } finally {
    actionType.value = ''
  }
}

async function sendServerData() {
  if (!server.sendText) return
  serverError.value = ''
  const res = await run(
    {
      action: 'server-send',
      clientId: server.targetClientId,
      data: server.sendText,
      dataType: server.dataType,
      appendCrlf: server.appendCrlf,
    },
    '数据推送成功'
  )
  if (res) {
    applyStatus(res)
  } else if (runner.error) {
    serverError.value = runner.error
  }
}

async function kickClient(clientId) {
  serverError.value = ''
  const res = await run({ action: 'server-kick', clientId: clientId }, '客户端已剔除')
  if (res) {
    applyStatus(res)
  }
}

// 快速模版加载
function loadTemplate(mode, type, text) {
  if (mode === 'client') {
    client.dataType = type
    client.sendText = text
  } else {
    server.dataType = type
    server.sendText = text
  }
}

async function clearLogs() {
  const res = await run({ action: 'clear-logs' }, '已清空日志')
  if (res) {
    applyStatus(res)
  }
  logs.value = []
}

function scrollToBottom() {
  nextTick(() => {
    if (logsContainerEl.value) {
      logsContainerEl.value.scrollTop = logsContainerEl.value.scrollHeight
    }
  })
}

function formatBytes(bytes) {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function stringToHex(str) {
  if (!str) return ''
  try {
    const encoder = new TextEncoder()
    const bytes = encoder.encode(str)
    return Array.from(bytes).map(b => b.toString(16).padStart(2, '0').toUpperCase()).join(' ')
  } catch (e) {
    return ''
  }
}

function hexToString(hexStr) {
  if (!hexStr) return ''
  try {
    const clean = hexStr.replace(/\s+/g, '')
    const matches = clean.match(/.{1,2}/g)
    if (!matches) return ''
    const bytes = new Uint8Array(matches.map(byte => parseInt(byte, 16)))
    return new TextDecoder().decode(bytes)
  } catch (e) {
    return hexStr
  }
}

function getLogText(log) {
  if (log.text) return log.text
  if (log.hex) return hexToString(log.hex)
  return ''
}

function getLogHex(log) {
  if (log.hex) return log.hex
  if (log.text) return stringToHex(log.text)
  return ''
}

function copyLog(log) {
  const val = displayFormat.value === 'hex' ? (getLogHex(log) || getLogText(log)) : (getLogText(log) || getLogHex(log))
  copy(val, '数据报文已复制到剪贴板')
}
</script>

<template>
  <ToolLayout
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    :tool="tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="tcp-debugger-layout">
      <!-- 头部模式选择器（在独立客户端/服务端窗口中隐藏，保持纯粹主体） -->
      <div v-if="showModeTabs" class="mode-header-tabs">
        <button
          class="mode-tab-btn"
          :class="{ active: activeMode === 'client' }"
          @click="activeMode = 'client'"
        >
          💻 TCP 客户端 (Client)
          <span class="status-indicator" :class="{ online: client.connected }"></span>
        </button>
        <button
          class="mode-tab-btn"
          :class="{ active: activeMode === 'server' }"
          @click="activeMode = 'server'"
        >
          🖥️ TCP 服务端 (Server)
          <span class="status-indicator" :class="{ online: server.running }"></span>
        </button>

        <!-- 独立子窗口弹出快捷入口 -->
        <div class="mode-header-actions">
          <button
            v-if="!isStandalone || subMode !== 'client'"
            class="popout-btn"
            :class="{ 'is-launching': isLaunching }"
            :disabled="isLaunching"
            type="button"
            title="在独立窗口中单独打开 TCP 客户端，适合左右分屏联动调试"
            @click="popOutClient"
          >
            <span v-if="isLaunching" class="spin-ring-sm"></span>
            <IconBase v-else name="popout" :size="13"/>
            <span>{{ isLaunching ? '正在打开...' : '独立打开客户端' }}</span>
          </button>
          <button
            v-if="!isStandalone || subMode !== 'server'"
            class="popout-btn"
            :class="{ 'is-launching': isLaunching }"
            :disabled="isLaunching"
            type="button"
            title="在独立窗口中单独打开 TCP 服务端，适合左右分屏联动调试"
            @click="popOutServer"
          >
            <span v-if="isLaunching" class="spin-ring-sm"></span>
            <IconBase v-else name="popout" :size="13"/>
            <span>{{ isLaunching ? '正在打开...' : '独立打开服务端' }}</span>
          </button>
        </div>
      </div>

      <div class="main-body-grid">
        <!-- 左侧操作配置控制面板 -->
        <div class="control-panel">
          <!-- 1. 客户端模式配置卡片 -->
          <div v-if="activeMode === 'client'" class="card-box">
            <h3 class="card-title">🌐 远程 Socket 连接参数</h3>
            <div class="form-row">
              <div class="form-item flex-2">
                <label class="form-label">远程主机 (Host)</label>
                <input
                  v-model="client.host"
                  class="styled-input"
                  placeholder="如 127.0.0.1 或 domain.com"
                  :disabled="client.connected || runner.running"
                />
              </div>
              <div class="form-item flex-1">
                <label class="form-label">端口号 (Port)</label>
                <input
                  v-model.number="client.port"
                  type="number"
                  class="styled-input"
                  placeholder="8080"
                  min="1"
                  max="65535"
                  :disabled="client.connected || runner.running"
                />
              </div>
            </div>

            <div class="action-btn-row">
              <button
                v-if="!client.connected"
                class="primary-btn flex-1"
                :disabled="runner.running"
                @click="connectClient"
              >
                <span v-if="actionType === 'connect'">⌛ 正在建立连接...</span>
                <span v-else>⚡ 建立 TCP 连接</span>
              </button>
              <button
                v-else
                class="danger-btn flex-1"
                :disabled="runner.running"
                @click="disconnectClient"
              >
                <span v-if="actionType === 'disconnect'">⌛ 正在断开连接...</span>
                <span v-else>🔌 断开 TCP 连接</span>
              </button>
            </div>

            <!-- 即时错误反馈条 -->
            <div v-if="clientError" class="alert-box error-alert">
              <span class="alert-icon">⚠️</span>
              <span class="alert-msg">{{ clientError }}</span>
              <button class="alert-close" @click="clientError = ''">✕</button>
            </div>

            <!-- 提示条 -->
            <div v-if="!client.connected && !clientError" class="tip-box">
              💡 提示：测试本地 TCP 通信时，可先切换到「TCP 服务端」标签开启监听，再发起连接。
            </div>

            <div v-if="client.connected" class="conn-info-bar">
              <span>状态: <strong class="text-online">已建立连接</strong></span>
              <span class="info-tag">本地端口: {{ client.localAddr.split(':').pop() }}</span>
              <span class="info-tag">RX: {{ formatBytes(client.rxBytes) }} / TX: {{ formatBytes(client.txBytes) }}</span>
            </div>

            <hr class="divider" />

            <!-- 发送参数配置 -->
            <h3 class="card-title">📤 客户端数据发送</h3>

            <div class="send-options-bar">
              <div class="format-radios">
                <label class="radio-label">
                  <input v-model="client.dataType" type="radio" value="text" /> UTF-8 文本
                </label>
                <label class="radio-label">
                  <input v-model="client.dataType" type="radio" value="hex" /> HEX 十六进制
                </label>
              </div>

              <label class="checkbox-label">
                <input v-model="client.appendCrlf" type="checkbox" /> 追加 \r\n
              </label>
            </div>

            <div class="template-chips">
              <span class="chip-title">快捷模版:</span>
              <button class="ghost micro-btn" @click="loadTemplate('client', 'text', 'Ping')">Ping</button>
              <button class="ghost micro-btn" @click="loadTemplate('client', 'text', 'GET / HTTP/1.1\r\nHost: localhost\r\n\r\n')">HTTP GET</button>
              <button class="ghost micro-btn" @click="loadTemplate('client', 'hex', '01 03 00 00 00 02 C4 0B')">Modbus HEX</button>
            </div>

            <textarea
              v-model="client.sendText"
              class="styled-textarea"
              rows="4"
              placeholder="请输入要发送的内容... (HEX模式下格式如: 48 65 6c 6c 6f)"
            ></textarea>

            <div class="send-bottom-bar">
              <div class="auto-send-group">
                <label class="checkbox-label">
                  <input :checked="client.autoSend" type="checkbox" @change="toggleAutoSend" />
                  定时循环发送
                </label>
                <input
                  v-model.number="client.autoSendInterval"
                  type="number"
                  class="number-input"
                  min="100"
                  step="100"
                  :disabled="client.autoSend"
                />
                <span class="unit-text">ms</span>
              </div>

              <button
                class="accent-btn"
                :disabled="!client.connected || runner.running"
                @click="sendClientData"
              >
                🚀 发送数据
              </button>
            </div>
          </div>

          <!-- 2. 服务端模式配置卡片 -->
          <div v-else class="card-box">
            <h3 class="card-title">🖥️ TCP 服务端监听配置</h3>
            <div class="form-row">
              <div class="form-item flex-2">
                <label class="form-label">监听地址 (Host)</label>
                <select v-model="server.host" class="styled-select" :disabled="server.running || runner.running">
                  <option value="0.0.0.0">0.0.0.0 (所有局域网网卡)</option>
                  <option value="127.0.0.1">127.0.0.1 (仅本机 Loopback)</option>
                </select>
              </div>
              <div class="form-item flex-1">
                <label class="form-label">端口号 (Port)</label>
                <input
                  v-model.number="server.port"
                  type="number"
                  class="styled-input"
                  placeholder="9000"
                  min="1"
                  max="65535"
                  :disabled="server.running || runner.running"
                />
              </div>
            </div>

            <div class="action-btn-row">
              <button
                v-if="!server.running"
                class="primary-btn flex-1"
                :disabled="runner.running"
                @click="startServer"
              >
                <span v-if="actionType === 'start-server'">⌛ 正在开启监听...</span>
                <span v-else>▶ 开启 TCP 监听服务</span>
              </button>
              <button
                v-else
                class="danger-btn flex-1"
                :disabled="runner.running"
                @click="stopServer"
              >
                <span v-if="actionType === 'stop-server'">⌛ 正在停止服务...</span>
                <span v-else>⏹ 停止 TCP 监听服务</span>
              </button>
            </div>

            <!-- 即时错误反馈条 -->
            <div v-if="serverError" class="alert-box error-alert">
              <span class="alert-icon">⚠️</span>
              <span class="alert-msg">{{ serverError }}</span>
              <button class="alert-close" @click="serverError = ''">✕</button>
            </div>

            <!-- 已连接客户端列表 -->
            <div class="clients-section">
              <div class="clients-header">
                <span>连入客户端列表 ({{ server.clients.length }} 个)</span>
                <span class="info-tag">RX: {{ formatBytes(server.rxBytes) }} / TX: {{ formatBytes(server.txBytes) }}</span>
              </div>

              <div v-if="server.clients.length === 0" class="empty-clients">
                {{ server.running ? '服务在 ' + (server.localAddr || server.port) + ' 监听中，暂无连入客户端' : '服务未启动' }}
              </div>

              <div v-else class="clients-table-wrapper">
                <table class="clients-table">
                  <thead>
                    <tr>
                      <th>远程 IP 与端口</th>
                      <th>连接时间</th>
                      <th>接收 / 发送</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="c in server.clients" :key="c.id">
                      <td class="font-mono">{{ c.remoteAddr }}</td>
                      <td>{{ c.connTime }}</td>
                      <td class="font-mono text-dim">
                        {{ formatBytes(c.rxBytes) }} / {{ formatBytes(c.txBytes) }}
                      </td>
                      <td>
                        <button class="ghost micro-btn text-danger" @click="kickClient(c.id)">剔除</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <hr class="divider" />

            <!-- 服务端发送配置 -->
            <h3 class="card-title">📤 向客户端推送数据</h3>

            <div class="form-item">
              <label class="form-label">发送目标客户端</label>
              <select v-model="server.targetClientId" class="styled-select" :disabled="!server.running || runner.running">
                <option value="all">📢 广播发送至所有客户端 (Broadcast All)</option>
                <option v-for="c in server.clients" :key="c.id" :value="c.id">
                  🎯 仅发送给: {{ c.remoteAddr }}
                </option>
              </select>
            </div>

            <div class="send-options-bar mar-t">
              <div class="format-radios">
                <label class="radio-label">
                  <input v-model="server.dataType" type="radio" value="text" /> UTF-8 文本
                </label>
                <label class="radio-label">
                  <input v-model="server.dataType" type="radio" value="hex" /> HEX 十六进制
                </label>
              </div>

              <label class="checkbox-label">
                <input v-model="server.appendCrlf" type="checkbox" /> 追加 \r\n
              </label>
            </div>

            <textarea
              v-model="server.sendText"
              class="styled-textarea"
              rows="3"
              placeholder="请输入推送数据..."
            ></textarea>

            <div class="send-bottom-bar">
              <div></div>
              <button
                class="accent-btn"
                :disabled="!server.running || server.clients.length === 0 || runner.running"
                @click="sendServerData"
              >
                🚀 推送数据
              </button>
            </div>
          </div>
        </div>

        <!-- 右侧日志与流数据通信记录面板 -->
        <div class="logs-panel">
          <div class="card-box logs-card">
            <div class="logs-header">
              <div class="logs-title">
                📊 通信交互日志流
                <span class="log-count-badge">{{ logs.length }} 条条目</span>
              </div>

              <div class="logs-actions">
                <div class="display-format-selector">
                  <button
                    class="ghost micro-btn"
                    :class="{ active: displayFormat === 'both' }"
                    @click="displayFormat = 'both'"
                  >
                    混合模式
                  </button>
                  <button
                    class="ghost micro-btn"
                    :class="{ active: displayFormat === 'text' }"
                    @click="displayFormat = 'text'"
                  >
                    UTF-8 文本
                  </button>
                  <button
                    class="ghost micro-btn"
                    :class="{ active: displayFormat === 'hex' }"
                    @click="displayFormat = 'hex'"
                  >
                    HEX 十六进制
                  </button>
                </div>

                <label class="checkbox-label mini-check">
                  <input v-model="autoScroll" type="checkbox" /> 自动滚动
                </label>

                <button class="ghost micro-btn" @click="clearLogs">🗑️ 清空</button>
              </div>
            </div>

            <div v-if="logs.length === 0" class="empty-logs">
              <p>暂无 TCP 数据包交互记录</p>
              <span class="empty-hint">建立连接并发送/接收数据后，在此处呈现实时包解析日志</span>
            </div>

            <div v-else ref="logsContainerEl" class="logs-stream-container">
              <div
                v-for="log in logs"
                :key="log.id"
                class="log-row"
                :class="log.direction"
              >
                <div class="log-row-meta">
                  <span class="log-time">{{ log.time }}</span>
                  <span class="badge-direction" :class="log.direction">
                    {{ log.direction === 'rx' ? '⬇ RX 接收' : log.direction === 'tx' ? '⬆ TX 发送' : '⚙ SYS 系统' }}
                  </span>
                  <span class="log-remote">{{ log.remote }}</span>
                  <span v-if="log.size" class="log-size">{{ log.size }} B</span>
                  <button class="copy-link" @click="copyLog(log)">复制内容</button>
                </div>

                <div class="log-body">
                  <!-- 系统通知日志：始终清晰显示文本 -->
                  <div v-if="log.direction === 'sys'" class="log-content-text log-content-sys">
                    {{ log.text }}
                  </div>

                  <!-- 普通通信数据交互日志 -->
                  <template v-else>
                    <!-- UTF-8 文本渲染 -->
                    <div
                      v-if="displayFormat === 'text' || displayFormat === 'both'"
                      class="log-content-text"
                    >
                      {{ getLogText(log) }}
                    </div>

                    <!-- HEX 十六进制高亮渲染 -->
                    <div
                      v-if="displayFormat === 'hex' || displayFormat === 'both'"
                      class="log-content-hex font-mono"
                    >
                      {{ getLogHex(log) }}
                    </div>
                  </template>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.tcp-debugger-layout {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 4px;
  flex: 1;
  min-height: 0;
  height: 100%;
}

/* 头部模式页签 */
.mode-header-tabs {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.mode-header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

.popout-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 500;
  border-radius: 6px;
  border: 1px solid var(--border);
  background-color: var(--bg-panel);
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
}

.popout-btn:hover {
  border-color: var(--accent);
  color: var(--text);
  background-color: var(--bg-elevated);
}

.mode-tab-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 600;
  border-radius: 6px;
  background-color: var(--bg-panel, #223047);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  color: var(--text-dim, #93a3b8);
  cursor: pointer;
  transition: all 0.2s ease;
}

.mode-tab-btn.active {
  background-color: var(--bg-elevated, #2a3a53);
  border-color: var(--accent, #5aa9ff);
  color: var(--text, #eaf0f7);
}

.status-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: #64748b;
}

.status-indicator.online {
  background-color: #22c55e;
  box-shadow: 0 0 6px #22c55e;
}

/* 主主体网格：左右两栏布局，保持左配置、右日志的专业调试体验 */
.main-body-grid {
  display: grid;
  grid-template-columns: minmax(320px, 350px) minmax(0, 1fr);
  gap: 12px;
  flex: 1;
  min-height: 0;
  min-width: 0;
}

@media (max-width: 680px) {
  .main-body-grid {
    grid-template-columns: 1fr;
  }
}

.control-panel, .logs-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
  min-width: 0;
}

.logs-panel {
  flex: 1;
  min-width: 0;
}

.card-box {
  background-color: var(--bg-panel, #223047);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 8px;
  padding: 14px;
}

.card-title {
  margin: 0 0 12px 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--text, #eaf0f7);
}

.form-row {
  display: flex;
  gap: 10px;
  margin-bottom: 12px;
}

.flex-1 { flex: 1; }
.flex-2 { flex: 2; }

.form-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.form-label {
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
}

.styled-input, .styled-select {
  padding: 6px 10px;
  font-size: 13px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  background-color: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
  outline: none;
}

.styled-input:focus, .styled-select:focus {
  border-color: var(--accent, #5aa9ff);
}

.action-btn-row {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.primary-btn {
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 600;
  border-radius: 6px;
  background-color: #5aa9ff;
  border: 1px solid #5aa9ff;
  color: #0d1b2a;
  cursor: pointer;
  transition: all 0.2s ease;
}

.primary-btn:hover:not(:disabled) {
  background-color: #3b82f6;
}

.primary-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.danger-btn {
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 600;
  border-radius: 6px;
  background-color: #ef4444;
  border: 1px solid #ef4444;
  color: #ffffff;
  cursor: pointer;
  transition: all 0.2s ease;
}

.danger-btn:hover:not(:disabled) {
  background-color: #dc2626;
}

.danger-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.accent-btn {
  padding: 7px 18px;
  font-size: 13px;
  font-weight: 600;
  border-radius: 6px;
  background-color: #22c55e;
  border: 1px solid #22c55e;
  color: #052e16;
  cursor: pointer;
}

.accent-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 消息提示框 */
.alert-box {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 12px;
  margin-bottom: 10px;
}

.error-alert {
  background-color: rgba(239, 68, 68, 0.15);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #f87171;
}

.alert-icon { font-size: 14px; }
.alert-msg { flex: 1; word-break: break-all; }
.alert-close {
  background: none;
  border: none;
  color: #f87171;
  font-size: 12px;
  cursor: pointer;
}

.tip-box {
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
  background-color: rgba(90, 169, 255, 0.08);
  border: 1px dashed rgba(90, 169, 255, 0.2);
  padding: 8px 10px;
  border-radius: 6px;
  margin-bottom: 10px;
}

.conn-info-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
  background: var(--bg, #1b2636);
  padding: 6px 10px;
  border-radius: 6px;
  margin-bottom: 10px;
}

.text-online { color: #4ade80; }
.info-tag { font-family: monospace; }

.divider {
  border: none;
  border-top: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  margin: 14px 0;
}

/* 发送卡片相关 */
.send-options-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.mar-t { margin-top: 8px; }

.format-radios {
  display: flex;
  gap: 12px;
}

.radio-label, .checkbox-label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-dim, #93a3b8);
  cursor: pointer;
}

.template-chips {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
}

.chip-title {
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
}

.micro-btn {
  padding: 2px 6px !important;
  font-size: 10px !important;
}

.micro-btn.active {
  background-color: var(--accent, #5aa9ff) !important;
  color: #0d1b2a !important;
}

.styled-textarea {
  width: 100%;
  padding: 8px 10px;
  font-size: 12px;
  font-family: monospace;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  background-color: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
  outline: none;
  resize: vertical;
  box-sizing: border-box;
}

.send-bottom-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 10px;
}

.auto-send-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.number-input {
  width: 60px;
  padding: 3px 6px;
  font-size: 12px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 4px;
  background: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
}

.unit-text {
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
}

/* 服务端连入客户端列表 */
.clients-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 10px;
}

.clients-header {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-dim, #93a3b8);
}

.empty-clients {
  font-size: 12px;
  color: var(--text-dim, #93a3b8);
  padding: 12px;
  text-align: center;
  background: var(--bg, #1b2636);
  border-radius: 6px;
}

.clients-table-wrapper {
  max-height: 140px;
  overflow-y: auto;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 6px;
}

.clients-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11px;
  text-align: left;
}

.clients-table th {
  padding: 6px 8px;
  background: var(--bg-elevated, #2a3a53);
  color: var(--text-dim, #93a3b8);
}

.clients-table td {
  padding: 6px 8px;
  border-top: 1px solid var(--border, rgba(255, 255, 255, 0.05));
}

.font-mono { font-family: monospace; }
.text-dim { color: var(--text-dim, #93a3b8); }
.text-danger { color: #f87171 !important; }

/* 日志面板 */
.logs-card {
  display: flex;
  flex-direction: column;
  height: 600px;
  max-height: calc(100vh - 210px);
  min-height: 360px;
  min-width: 0;
  overflow: hidden;
}

.logs-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
  flex-shrink: 0;
}

.logs-title {
  font-size: 13px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text, #eaf0f7);
  white-space: nowrap;
  flex-shrink: 0;
}

.log-count-badge {
  font-size: 11px;
  background: rgba(90, 169, 255, 0.15);
  color: var(--accent, #5aa9ff);
  padding: 1px 6px;
  border-radius: 10px;
}

.logs-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.display-format-selector {
  display: flex;
  gap: 4px;
}

.mini-check {
  font-size: 11px;
}

.empty-logs {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: var(--text-dim, #93a3b8);
  gap: 6px;
}

.empty-hint {
  font-size: 11px;
  opacity: 0.7;
}

.logs-stream-container {
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow-y: auto;
  overflow-x: hidden;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-right: 4px;
}

.log-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px 10px;
  border-radius: 6px;
  background: var(--bg, #1b2636);
  border-left: 3px solid #64748b;
  min-width: 0;
  flex-shrink: 0;
}

.log-row.rx { border-left-color: #22c55e; }
.log-row.tx { border-left-color: #5aa9ff; }
.log-row.sys { border-left-color: #a855f7; }

.log-row-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
  flex-wrap: wrap;
}

.log-time { font-family: monospace; }

.badge-direction {
  padding: 1px 5px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 700;
}

.badge-direction.rx { background: rgba(34, 197, 94, 0.2); color: #4ade80; }
.badge-direction.tx { background: rgba(90, 169, 255, 0.2); color: #5aa9ff; }
.badge-direction.sys { background: rgba(168, 85, 247, 0.2); color: #c084fc; }

.log-remote { font-family: monospace; font-weight: 600; }
.log-size { font-family: monospace; color: #fbbf24; }

.copy-link {
  margin-left: auto;
  background: none;
  border: none;
  color: var(--text-dim, #93a3b8);
  font-size: 10px;
  cursor: pointer;
  text-decoration: underline;
}

.copy-link:hover { color: var(--accent, #5aa9ff); }

.log-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.log-content-text {
  font-size: 12px;
  color: var(--text, #eaf0f7);
  white-space: pre-wrap;
  word-break: break-all;
  overflow-wrap: anywhere;
  min-width: 0;
}

.log-content-hex {
  font-family: Consolas, "JetBrains Mono", "Cascadia Code", monospace;
  font-size: 11.5px;
  line-height: 1.5;
  color: var(--hex-color, #38bdf8);
  background: var(--hex-bg, rgba(0, 0, 0, 0.28));
  border: 1px solid var(--hex-border, rgba(255, 255, 255, 0.06));
  padding: 6px 8px;
  border-radius: 5px;
  white-space: pre-wrap;
  word-break: break-all;
  overflow-wrap: anywhere;
  min-width: 0;
}

:global(html[data-theme="light"] .log-row) {
  background: #ffffff !important;
  border: 1px solid rgba(15, 23, 42, 0.08) !important;
  border-left: 3px solid #64748b !important;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.04) !important;
  flex-shrink: 0 !important;
}

:global(html[data-theme="light"] .log-row.rx) { border-left-color: #16a34a !important; }
:global(html[data-theme="light"] .log-row.tx) { border-left-color: #2563eb !important; }
:global(html[data-theme="light"] .log-row.sys) { border-left-color: #9333ea !important; }

:global(html[data-theme="light"] .badge-direction.rx) {
  background: rgba(34, 197, 94, 0.15) !important;
  color: #15803d !important;
}
:global(html[data-theme="light"] .badge-direction.tx) {
  background: rgba(37, 99, 235, 0.12) !important;
  color: #1d4ed8 !important;
}
:global(html[data-theme="light"] .badge-direction.sys) {
  background: rgba(147, 51, 234, 0.12) !important;
  color: #7e22ce !important;
}

:global(html[data-theme="light"] .log-size) {
  color: #b45309 !important;
}
:global(html[data-theme="light"] .log-remote) {
  color: #0f172a !important;
}
:global(html[data-theme="light"] .log-time) {
  color: #475569 !important;
}
:global(html[data-theme="light"] .copy-link) {
  color: #475569 !important;
}
:global(html[data-theme="light"] .copy-link:hover) {
  color: #1d4ed8 !important;
}

:global(html[data-theme="light"] .log-content-text) {
  color: #090d16 !important;
}

:global(html[data-theme="light"] .log-content-hex) {
  background: #f1f5f9 !important;
  border: 1px solid rgba(15, 23, 42, 0.14) !important;
  color: #0369a1 !important;
}

:global(html[data-theme="light"] .styled-input),
:global(html[data-theme="light"] .styled-select),
:global(html[data-theme="light"] .styled-textarea) {
  background-color: #ffffff !important;
  color: #090d16 !important;
  border-color: rgba(15, 23, 42, 0.18) !important;
}
</style>
