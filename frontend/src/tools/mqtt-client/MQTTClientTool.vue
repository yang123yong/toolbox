<script setup>
import { computed, inject, onMounted, onUnmounted, reactive, ref, watch, nextTick } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('mqtt-client')
const { copy } = useClipboard()
const { showToast } = useToast()

// 注入当前激活 Tab，失活时暂停轮询
const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'mqtt-client'))

// 快捷公共 Broker 预设
const brokerPresets = [
  { name: 'EMQX 公共 Broker', broker: 'broker.emqx.io', port: 1883, protocol: 'tcp' },
  { name: 'Mosquitto 官方测试', broker: 'test.mosquitto.org', port: 1883, protocol: 'tcp' },
  { name: 'HiveMQ 公共集群', broker: 'broker.hivemq.com', port: 1883, protocol: 'tcp' },
  { name: '本地服务 (Localhost)', broker: '127.0.0.1', port: 1883, protocol: 'tcp' },
]

// 连接表单配置
const config = reactive({
  broker: 'broker.emqx.io',
  port: 1883,
  protocol: 'tcp', // tcp | ssl | ws | wss
  clientId: generateRandomClientId(),
  username: '',
  password: '',
  keepAlive: 60,
  cleanSession: true,
  autoReconnect: true,
  tlsInsecure: false,
  willEnabled: false,
  willTopic: 'status/offline',
  willQoS: 0,
  willRetain: false,
  willPayload: '{"status":"unexpected_disconnect"}',
})

// 高级配置抽屉折叠展开
const showAdvancedConfig = ref(false)

// 运行状态数据
const isConnecting = ref(false)
const isConnected = ref(false)
const serverUptimeSec = ref(0)
const connectTime = ref('')
const brokerURL = ref('')
const lastError = ref('')

// 统计信息
const stats = reactive({
  rxCount: 0,
  rxBytes: 0,
  txCount: 0,
  txBytes: 0,
})

// 订阅主题列表与新增订阅弹层
const subscriptions = ref([])
const showAddSubModal = ref(false)
const newSub = reactive({
  topic: 'test/topic',
  qos: 0,
  color: '#39c5bb',
})

// 快捷订阅主题预设
const quickSubTopics = [
  { label: '全部主题 (#)', topic: '#' },
  { label: '测试主题 (test/#)', topic: 'test/#' },
  { label: '传感器数据 (sensor/+/data)', topic: 'sensor/+/data' },
  { label: '系统监控 ($SYS/#)', topic: '$SYS/#' },
]

// 预设主题标识色
const colorPalette = [
  '#39c5bb', '#58a6ff', '#3fb950', '#bc8cff',
  '#d29922', '#f0883e', '#ff7b72', '#79c0ff'
]

// 消息列表与过滤
const logs = ref([])
const filterDirection = ref('all') // 'all' | 'rx' | 'tx'
const filterTopic = ref('')
const filterKeyword = ref('')
const autoScroll = ref(true)
const logsContainerRef = ref(null)

// 消息卡片展开状态与显示模式: { [msgId]: 'json' | 'text' | 'hex' }
const payloadViewModes = ref({})

// 消息发布表单
const publishForm = reactive({
  topic: 'test/topic',
  qos: 0,
  retained: false,
  format: 'json', // 'json' | 'text' | 'hex'
  payload: '{\n  "msg": "Hello MQTT Broker!",\n  "timestamp": ' + Date.now() + '\n}',
})

// 定时循环自动发布
const autoPublish = reactive({
  running: false,
  intervalMs: 2000,
  repeatCount: 10,
  sentCount: 0,
})
let autoPublishTimer = null

// 轮询定时器
let pollTimer = null

// 客户端随机 Client ID 生成
function generateRandomClientId() {
  const rand = Math.floor(100000 + Math.random() * 900000)
  return `toolbox_${rand}`
}

function randomizeClientId() {
  config.clientId = generateRandomClientId()
  showToast('已生成新的客户端标识 (Client ID)', 'info')
}

// 应用 Broker 预设
function applyBrokerPreset(preset) {
  config.broker = preset.broker
  config.port = preset.port
  config.protocol = preset.protocol
  showToast(`已应用预设: ${preset.name}`, 'info')
}

// 轮询状态与拉取日志
function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (isActive.value) {
      fetchStatus()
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
    startPolling()
  } else {
    stopPolling()
  }
})

// 处理状态回填
function applyStatus(res) {
  if (!res) return
  isConnected.value = !!res.connected
  brokerURL.value = res.brokerUrl || ''
  connectTime.value = res.connectTime || ''
  serverUptimeSec.value = res.uptimeSec || 0
  lastError.value = res.lastError || ''

  stats.rxCount = res.rxCount || 0
  stats.rxBytes = res.rxBytes || 0
  stats.txCount = res.txCount || 0
  stats.txBytes = res.txBytes || 0

  subscriptions.value = res.subs || []

  if (res.logs) {
    const prevCount = logs.value.length
    const newLogs = res.logs || []
    logs.value = newLogs

    if (autoScroll.value && newLogs.length > prevCount) {
      scrollToBottom()
    }
  }
}

async function fetchStatus() {
  const res = await silentRun({ action: 'status' })
  if (res) {
    applyStatus(res)
  }
}

// 建立连接
async function handleConnect() {
  if (!config.broker) {
    showToast('请输入 Broker 主机地址', 'warn')
    return
  }

  isConnecting.value = true
  lastError.value = ''

  try {
    const res = await run({
      action: 'connect',
      config: {
        broker: config.broker.trim(),
        port: Number(config.port) || 1883,
        protocol: config.protocol,
        clientId: config.clientId.trim(),
        username: config.username.trim(),
        password: config.password,
        keepAlive: Number(config.keepAlive) || 60,
        cleanSession: config.cleanSession,
        autoReconnect: config.autoReconnect,
        tlsInsecure: config.tlsInsecure,
        willEnabled: config.willEnabled,
        willTopic: config.willTopic.trim(),
        willQoS: Number(config.willQoS) || 0,
        willRetain: config.willRetain,
        willPayload: config.willPayload,
        connectTimeout: 8,
      },
    }, '成功连接至 MQTT Broker')

    if (res) {
      applyStatus(res)
    }
  } catch (err) {
    await fetchStatus()
    lastError.value = String(err?.message || err)
    if (!isConnected.value) {
      showToast(`连接失败: ${lastError.value}`, 'error')
    } else {
      showToast('已同步为已连入状态', 'info')
    }
  } finally {
    isConnecting.value = false
  }
}

// 断开连接
async function handleDisconnect() {
  stopAutoPublish()
  try {
    const res = await run({ action: 'disconnect' }, '已断开 MQTT 连接')
    if (res) {
      applyStatus(res)
    }
  } catch (err) {
    showToast(`断开连接异常: ${err?.message || err}`, 'error')
  } finally {
    await fetchStatus()
  }
}

// 订阅主题
async function handleSubscribe() {
  const topic = newSub.topic.trim()
  if (!topic) {
    showToast('请输入要订阅的主题 (Topic)', 'warn')
    return
  }

  try {
    const res = await run({
      action: 'subscribe',
      topic,
      qos: Number(newSub.qos) || 0,
      color: newSub.color,
    }, `已订阅主题: ${topic}`)

    if (res) {
      applyStatus(res)
      showAddSubModal.value = false
    }
  } catch (err) {
    showToast(`订阅失败: ${err?.message || err}`, 'error')
  }
}

// 取消订阅
async function handleUnsubscribe(topic) {
  try {
    const res = await run({
      action: 'unsubscribe',
      topic,
    }, `已取消订阅: ${topic}`)

    if (res) {
      applyStatus(res)
    }
  } catch (err) {
    showToast(`取消订阅失败: ${err?.message || err}`, 'error')
  }
}

// 发送单条消息
async function handlePublish() {
  const topic = publishForm.topic.trim()
  if (!topic) {
    showToast('请输入发布目标主题', 'warn')
    return
  }

  if (!isConnected.value) {
    showToast('请先连接 Broker 再发布消息', 'warn')
    return
  }

  try {
    const res = await run({
      action: 'publish',
      topic,
      qos: Number(publishForm.qos) || 0,
      retained: publishForm.retained,
      payload: publishForm.payload,
      format: publishForm.format,
    })

    if (res) {
      applyStatus(res)
      showToast('消息发布成功', 'success')
    }
  } catch (err) {
    showToast(`发布失败: ${err?.message || err}`, 'error')
  }
}

// 定时循环自动发布
function startAutoPublish() {
  if (!isConnected.value) {
    showToast('请先连接 Broker', 'warn')
    return
  }
  autoPublish.running = true
  autoPublish.sentCount = 0

  handlePublish()
  autoPublish.sentCount++

  if (autoPublishTimer) clearInterval(autoPublishTimer)
  autoPublishTimer = setInterval(() => {
    if (!autoPublish.running || !isConnected.value) {
      stopAutoPublish()
      return
    }

    if (autoPublish.repeatCount > 0 && autoPublish.sentCount >= autoPublish.repeatCount) {
      stopAutoPublish()
      showToast(`已完成 ${autoPublish.repeatCount} 次定时发布`, 'info')
      return
    }

    handlePublish()
    autoPublish.sentCount++
  }, Math.max(200, autoPublish.intervalMs))

  showToast(`已开启自动循环发布 (每 ${autoPublish.intervalMs}ms)`, 'info')
}

function stopAutoPublish() {
  autoPublish.running = false
  if (autoPublishTimer) {
    clearInterval(autoPublishTimer)
    autoPublishTimer = null
  }
}

function toggleAutoPublish() {
  if (autoPublish.running) {
    stopAutoPublish()
    showToast('已停止循环发布', 'info')
  } else {
    startAutoPublish()
  }
}

// 格式化 JSON Payload
function formatJsonPayload() {
  try {
    const obj = JSON.parse(publishForm.payload)
    publishForm.payload = JSON.stringify(obj, null, 2)
    publishForm.format = 'json'
    showToast('JSON 格式化成功', 'success')
  } catch (e) {
    showToast('当前文本不是合法的 JSON 格式', 'warn')
  }
}

// 压缩 JSON Payload
function minifyJsonPayload() {
  try {
    const obj = JSON.parse(publishForm.payload)
    publishForm.payload = JSON.stringify(obj)
    publishForm.format = 'json'
    showToast('已压缩为单行 JSON', 'success')
  } catch (e) {
    showToast('当前文本不是合法的 JSON 格式', 'warn')
  }
}

// 引用消息到发布框
function quoteToPublish(msg) {
  if (!msg) return
  publishForm.topic = msg.topic.startsWith('$SYS') ? 'test/topic' : msg.topic
  publishForm.qos = msg.qos
  publishForm.format = msg.format || 'text'
  publishForm.payload = msg.payload
  showToast(`已引用消息到发布输入区 (Topic: ${publishForm.topic})`, 'info')
}

// 清空日志
async function handleClearLogs() {
  try {
    const res = await run({ action: 'clear-logs' }, '已清空消息日志')
    if (res) {
      applyStatus(res)
    }
  } catch (err) {
    showToast(`清空失败: ${err?.message || err}`, 'error')
  }
}

// 导出日志
function exportLogs() {
  if (filteredLogs.value.length === 0) {
    showToast('当前暂无可导出的消息记录', 'warn')
    return
  }

  const exportData = filteredLogs.value.map(item => ({
    id: item.id,
    time: item.time,
    direction: item.direction === 'rx' ? '接收 (RX)' : (item.direction === 'tx' ? '发布 (TX)' : '系统 (SYS)'),
    topic: item.topic,
    qos: item.qos,
    retained: item.retained,
    size: item.size,
    payload: item.payload,
  }))

  const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `mqtt_messages_${new Date().toISOString().slice(0, 10)}.json`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)

  showToast(`已导出 ${filteredLogs.value.length} 条消息记录为 JSON 文件`, 'success')
}

// 自动滚动到最新消息
function scrollToBottom() {
  nextTick(() => {
    if (logsContainerRef.value) {
      logsContainerRef.value.scrollTop = logsContainerRef.value.scrollHeight
    }
  })
}

// MQTT 主题通配符匹配 (+ 与 #)
function matchMqttTopic(filter, topic) {
  if (!filter || !topic) return false
  if (filter === '#' || filter === topic) return true

  const filterParts = filter.split('/')
  const topicParts = topic.split('/')

  for (let i = 0; i < filterParts.length; i++) {
    const f = filterParts[i]
    if (f === '#') {
      return true
    }
    if (i >= topicParts.length) {
      return false
    }
    if (f !== '+' && f.toLowerCase() !== topicParts[i].toLowerCase()) {
      return false
    }
  }
  return filterParts.length === topicParts.length
}

// 过滤后的日志列表
const filteredLogs = computed(() => {
  return logs.value.filter(item => {
    // 方向过滤
    if (filterDirection.value !== 'all') {
      if (filterDirection.value === 'rx' && item.direction !== 'rx') return false
      if (filterDirection.value === 'tx' && item.direction !== 'tx') return false
    }

    // 主题过滤（支持 MQTT 通配符模式如 sensor/+/data，以及常规子串模糊搜索）
    if (filterTopic.value.trim()) {
      const ft = filterTopic.value.trim()
      const itemTopic = item.topic || ''
      const isWildcard = ft.includes('+') || ft.includes('#')

      if (isWildcard) {
        if (!matchMqttTopic(ft, itemTopic)) return false
      } else {
        const matchesSubstr = itemTopic.toLowerCase().includes(ft.toLowerCase())
        const matchesWildcard = matchMqttTopic(ft, itemTopic)
        if (!matchesSubstr && !matchesWildcard) return false
      }
    }

    // 关键词过滤
    if (filterKeyword.value.trim()) {
      const kw = filterKeyword.value.trim().toLowerCase()
      const inPayload = item.payload && item.payload.toLowerCase().includes(kw)
      const inTopic = item.topic && item.topic.toLowerCase().includes(kw)
      if (!inPayload && !inTopic) return false
    }

    return true
  })
})

// 根据主题获取对应的色彩标识（优先精确匹配，其次通配符匹配）
function getTopicColor(topic) {
  const exact = subscriptions.value.find(s => s.topic === topic)
  if (exact && exact.color) return exact.color

  const matched = subscriptions.value.find(s => matchMqttTopic(s.topic, topic))
  if (matched && matched.color) return matched.color

  return '#58a6ff'
}

// 格式化时长
function formatUptime(seconds) {
  if (!seconds || seconds <= 0) return '0s'
  const m = Math.floor(seconds / 60)
  const s = seconds % 60
  if (m === 0) return `${s}s`
  const h = Math.floor(m / 60)
  const remM = m % 60
  if (h === 0) return `${remM}m ${s}s`
  return `${h}h ${remM}m`
}

// 格式化数据大小
function formatBytes(bytes) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
}

// 切换单条消息的查看模式
function getPayloadMode(msg) {
  return payloadViewModes.value[msg.id] || msg.format || 'text'
}

function setPayloadMode(msgId, mode) {
  payloadViewModes.value[msgId] = mode
}

// 复制载荷
function copyPayload(text) {
  copy(text, '消息载荷已复制到剪贴板')
}

// 键盘快捷键监听
function handleKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    handlePublish()
  }
}

onMounted(async () => {
  await fetchStatus()
  if (isActive.value) {
    startPolling()
  }
})

onUnmounted(() => {
  stopPolling()
  stopAutoPublish()
})
</script>

<template>
  <ToolLayout :tool="props.tool" @back="emit('back')" @open-doc="emit('open-doc')">
    <div class="mqtt-tool-container" @keydown="handleKeydown">
      <!-- 顶部连接控制面板 -->
      <header class="top-card">
        <div class="header-main-row">
          <!-- Broker 地址与协议 -->
          <div class="broker-input-group">
            <div class="protocol-select-wrap">
              <select v-model="config.protocol" :disabled="isConnected" class="field-select">
                <option value="tcp">tcp://</option>
                <option value="ssl">ssl://</option>
                <option value="ws">ws://</option>
                <option value="wss">wss://</option>
              </select>
            </div>
            <input
              v-model="config.broker"
              :disabled="isConnected"
              placeholder="Broker 主机名或 IP (如 broker.emqx.io)"
              class="field-input broker-host-input"
            />
            <span class="port-sep">:</span>
            <input
              v-model.number="config.port"
              :disabled="isConnected"
              placeholder="端口"
              class="field-input broker-port-input"
            />
          </div>

          <!-- 快速预设下拉 -->
          <div class="presets-dropdown-wrap">
            <select
              :disabled="isConnected"
              class="field-select preset-select"
              @change="(e) => {
                const p = brokerPresets.find(item => item.broker === e.target.value);
                if (p) applyBrokerPreset(p);
                e.target.value = '';
              }"
            >
              <option value="" disabled selected>快捷预设 Broker</option>
              <option v-for="p in brokerPresets" :key="p.name" :value="p.broker">
                {{ p.name }} ({{ p.broker }}:{{ p.port }})
              </option>
            </select>
          </div>

          <!-- Client ID -->
          <div class="client-id-group">
            <span class="field-label">Client ID</span>
            <input
              v-model="config.clientId"
              :disabled="isConnected"
              placeholder="客户端唯一 ID"
              class="field-input client-id-input font-mono"
            />
            <button
              :disabled="isConnected"
              title="生成随机 Client ID"
              class="btn-icon-subtle"
              @click="randomizeClientId"
            >
              🎲
            </button>
          </div>

          <!-- 高级配置切换按钮 -->
          <button
            class="btn-secondary btn-advanced-toggle"
            :class="{ active: showAdvancedConfig }"
            @click="showAdvancedConfig = !showAdvancedConfig"
          >
            <span>高级选项</span>
            <span class="arrow-icon">{{ showAdvancedConfig ? '▲' : '▼' }}</span>
          </button>

          <!-- 连接 / 断开 主按钮 -->
          <div class="action-buttons">
            <button
              v-if="!isConnected"
              :disabled="isConnecting"
              class="btn-primary btn-connect"
              @click="handleConnect"
            >
              <span v-if="isConnecting" class="loading-spinner"></span>
              <span>{{ isConnecting ? '连接中...' : '连接 Broker' }}</span>
            </button>
            <button
              v-else
              class="btn-danger btn-disconnect"
              @click="handleDisconnect"
            >
              断开连接
            </button>
          </div>
        </div>

        <!-- 展开的高级连接设置抽屉 -->
        <div v-if="showAdvancedConfig" class="advanced-drawer">
          <div class="advanced-grid">
            <div class="advanced-col">
              <div class="sub-section-title">安全鉴权认证</div>
              <div class="form-row">
                <label class="form-label">Username:</label>
                <input
                  v-model="config.username"
                  :disabled="isConnected"
                  placeholder="留空即匿名访问"
                  class="field-input"
                />
              </div>
              <div class="form-row">
                <label class="form-label">Password:</label>
                <input
                  v-model="config.password"
                  :disabled="isConnected"
                  type="password"
                  placeholder="访问密码"
                  class="field-input"
                />
              </div>
              <div class="checkbox-row">
                <label class="checkbox-label">
                  <input
                    v-model="config.tlsInsecure"
                    :disabled="isConnected"
                    type="checkbox"
                  />
                  <span>忽略 TLS/SSL 证书校验 (InsecureSkipVerify)</span>
                </label>
              </div>
            </div>

            <div class="advanced-col">
              <div class="sub-section-title">连接保持与重连</div>
              <div class="form-row">
                <label class="form-label">Keep Alive:</label>
                <div class="input-with-unit">
                  <input
                    v-model.number="config.keepAlive"
                    :disabled="isConnected"
                    type="number"
                    class="field-input"
                  />
                  <span class="unit-text">秒</span>
                </div>
              </div>
              <div class="checkbox-row">
                <label class="checkbox-label">
                  <input
                    v-model="config.cleanSession"
                    :disabled="isConnected"
                    type="checkbox"
                  />
                  <span>清理会话 (Clean Session)</span>
                </label>
                <label class="checkbox-label">
                  <input
                    v-model="config.autoReconnect"
                    :disabled="isConnected"
                    type="checkbox"
                  />
                  <span>断网自动重连 (Auto Reconnect)</span>
                </label>
              </div>
            </div>

            <div class="advanced-col will-col">
              <div class="sub-section-title">
                <label class="checkbox-label title-checkbox">
                  <input
                    v-model="config.willEnabled"
                    :disabled="isConnected"
                    type="checkbox"
                  />
                  <span>启用遗嘱消息 (Last Will & Testament)</span>
                </label>
              </div>
              <div :class="{ disabled: !config.willEnabled }">
                <div class="form-row">
                  <label class="form-label">遗嘱主题:</label>
                  <input
                    v-model="config.willTopic"
                    :disabled="isConnected || !config.willEnabled"
                    placeholder="如 status/offline"
                    class="field-input font-mono"
                  />
                </div>
                <div class="form-row">
                  <label class="form-label">遗嘱载荷:</label>
                  <input
                    v-model="config.willPayload"
                    :disabled="isConnected || !config.willEnabled"
                    placeholder="遗嘱消息内容"
                    class="field-input"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 连接状态与统计指标条 -->
        <div class="metrics-bar">
          <div class="status-indicator-pill" :class="{ online: isConnected }">
            <span class="status-dot"></span>
            <span class="status-text">{{ isConnected ? '已连入 Broker' : '未连接' }}</span>
            <span v-if="isConnected && brokerURL" class="broker-badge font-mono">{{ brokerURL }}</span>
          </div>

          <div class="metrics-group">
            <div class="metric-item">
              <span class="metric-label">运行时间</span>
              <span class="metric-val font-mono">{{ formatUptime(serverUptimeSec) }}</span>
            </div>
            <div class="metric-divider"></div>
            <div class="metric-item">
              <span class="metric-label">订阅主题</span>
              <span class="metric-val font-mono">{{ subscriptions.length }} 个</span>
            </div>
            <div class="metric-divider"></div>
            <div class="metric-item">
              <span class="metric-label">已接收 (RX)</span>
              <span class="metric-val rx font-mono">{{ stats.rxCount }} 包 / {{ formatBytes(stats.rxBytes) }}</span>
            </div>
            <div class="metric-divider"></div>
            <div class="metric-item">
              <span class="metric-label">已发布 (TX)</span>
              <span class="metric-val tx font-mono">{{ stats.txCount }} 包 / {{ formatBytes(stats.txBytes) }}</span>
            </div>
          </div>
        </div>
      </header>

      <!-- 主体双栏区域 -->
      <main class="main-body-layout">
        <!-- 左侧栏：主题订阅与管理 -->
        <aside class="sidebar-subs-card">
          <div class="sidebar-header">
            <div class="sidebar-title">
              <span>主题订阅 (Subscriptions)</span>
              <span class="count-badge">{{ subscriptions.length }}</span>
            </div>
            <button class="btn-primary btn-sm" @click="showAddSubModal = true">
              + 新增订阅
            </button>
          </div>

          <!-- 订阅列表 -->
          <div class="subs-list-wrap">
            <div v-if="subscriptions.length === 0" class="empty-subs-hint">
              <div class="empty-icon">📡</div>
              <div>暂无订阅主题</div>
              <div class="empty-sub-tip">点击右上角「+ 新增订阅」或下方快捷主题开始接收消息</div>

              <div class="quick-subs-box">
                <div class="quick-title">快捷预设主题:</div>
                <div class="quick-chips">
                  <button
                    v-for="q in quickSubTopics"
                    :key="q.topic"
                    class="quick-chip font-mono"
                    @click="() => { newSub.topic = q.topic; handleSubscribe(); }"
                  >
                    {{ q.topic }}
                  </button>
                </div>
              </div>
            </div>

            <div v-else class="subs-list">
              <div
                v-for="sub in subscriptions"
                :key="sub.topic"
                class="sub-item-card"
                :class="{ active: filterTopic === sub.topic }"
                @click="filterTopic = filterTopic === sub.topic ? '' : sub.topic"
              >
                <div class="sub-item-left">
                  <span class="color-dot" :style="{ backgroundColor: sub.color || '#39c5bb' }"></span>
                  <div class="sub-info">
                    <div class="sub-topic-name font-mono" :title="sub.topic">{{ sub.topic }}</div>
                    <div class="sub-meta">
                      <span class="qos-tag">QoS {{ sub.qos }}</span>
                      <span class="msg-count-tag">{{ sub.msgCount }} 条消息</span>
                    </div>
                  </div>
                </div>
                <div class="sub-item-actions" @click.stop>
                  <button
                    class="btn-icon-danger"
                    title="取消订阅"
                    @click="handleUnsubscribe(sub.topic)"
                  >
                    ✕
                  </button>
                </div>
              </div>
            </div>
          </div>
        </aside>

        <!-- 右侧区域：消息时间线与发布器 -->
        <section class="main-content-flow">
          <!-- 消息数据流面板 -->
          <div class="messages-stream-card">
            <div class="stream-toolbar">
              <!-- 筛选器组 -->
              <div class="filter-group">
                <!-- 方向切换 -->
                <div class="segmented-control">
                  <button
                    :class="{ active: filterDirection === 'all' }"
                    @click="filterDirection = 'all'"
                  >全部 ({{ logs.length }})</button>
                  <button
                    :class="{ active: filterDirection === 'rx' }"
                    @click="filterDirection = 'rx'"
                  >接收 RX ({{ stats.rxCount }})</button>
                  <button
                    :class="{ active: filterDirection === 'tx' }"
                    @click="filterDirection = 'tx'"
                  >发送 TX ({{ stats.txCount }})</button>
                </div>

                <!-- 主题模糊搜索 -->
                <div class="search-input-wrap">
                  <input
                    v-model="filterTopic"
                    placeholder="按主题筛选 (Topic)..."
                    class="field-input field-sm font-mono"
                  />
                  <button v-if="filterTopic" class="btn-clear-input" @click="filterTopic = ''">✕</button>
                </div>

                <!-- 关键词搜索 -->
                <div class="search-input-wrap">
                  <input
                    v-model="filterKeyword"
                    placeholder="搜索载荷内容..."
                    class="field-input field-sm"
                  />
                  <button v-if="filterKeyword" class="btn-clear-input" @click="filterKeyword = ''">✕</button>
                </div>
              </div>

              <!-- 工具按钮组 -->
              <div class="toolbar-actions">
                <label class="checkbox-label auto-scroll-label" title="有新消息时自动滚动到底部">
                  <input v-model="autoScroll" type="checkbox" />
                  <span>自动滚屏</span>
                </label>
                <button
                  class="btn-secondary btn-sm"
                  title="清空当前消息流"
                  @click="handleClearLogs"
                >
                  清空
                </button>
                <button
                  class="btn-secondary btn-sm"
                  title="导出为 JSON 文件"
                  @click="exportLogs"
                >
                  导出
                </button>
              </div>
            </div>

            <!-- 消息流列表 -->
            <div ref="logsContainerRef" class="stream-list-container">
              <div v-if="filteredLogs.length === 0" class="empty-logs-hint">
                <div class="empty-icon">💬</div>
                <div>暂无符合条件的消息流</div>
                <div class="empty-sub-tip">请确保已成功连接 Broker，并订阅了相应主题或发布了测试消息</div>
              </div>

              <div v-else class="logs-stream-inner">
                <div
                  v-for="msg in filteredLogs"
                  :key="msg.id"
                  class="msg-bubble-card"
                  :class="msg.direction"
                >
                  <!-- 消息卡片头 -->
                  <div class="msg-header">
                    <div class="msg-header-left">
                      <!-- 方向徽章 -->
                      <span class="dir-badge" :class="msg.direction">
                        {{ msg.direction === 'rx' ? 'RX 接收' : (msg.direction === 'tx' ? 'TX 发送' : 'SYS 系统') }}
                      </span>

                      <!-- 主题徽标 -->
                      <span
                        class="topic-badge font-mono"
                        :style="{ borderColor: getTopicColor(msg.topic), color: getTopicColor(msg.topic) }"
                      >
                        {{ msg.topic }}
                      </span>

                      <!-- QoS 与 Retain 标记 -->
                      <span v-if="msg.direction !== 'sys'" class="qos-pill">QoS {{ msg.qos }}</span>
                      <span v-if="msg.retained" class="retain-pill">Retain</span>
                      <span class="size-pill font-mono">{{ msg.size }} B</span>
                    </div>

                    <div class="msg-header-right">
                      <span class="timestamp-text font-mono">{{ msg.time }}</span>

                      <!-- 格式切换器 (JSON/TEXT/HEX) -->
                      <div v-if="msg.direction !== 'sys'" class="format-mini-group">
                        <button
                          :class="{ active: getPayloadMode(msg) === 'json' }"
                          @click="setPayloadMode(msg.id, 'json')"
                        >JSON</button>
                        <button
                          :class="{ active: getPayloadMode(msg) === 'text' }"
                          @click="setPayloadMode(msg.id, 'text')"
                        >TEXT</button>
                        <button
                          :class="{ active: getPayloadMode(msg) === 'hex' }"
                          @click="setPayloadMode(msg.id, 'hex')"
                        >HEX</button>
                      </div>

                      <!-- 动作按钮: 复制 & 引用发布 -->
                      <div class="msg-actions">
                        <button
                          class="btn-icon-subtle"
                          title="复制载荷"
                          @click="copyPayload(msg.payload)"
                        >
                          📋
                        </button>
                        <button
                          v-if="msg.direction !== 'sys'"
                          class="btn-icon-subtle"
                          title="引用此消息到发布区"
                          @click="quoteToPublish(msg)"
                        >
                          ➥
                        </button>
                      </div>
                    </div>
                  </div>

                  <!-- 消息载荷正文 -->
                  <div class="msg-body">
                    <!-- JSON 格式预览 -->
                    <pre
                      v-if="getPayloadMode(msg) === 'json'"
                      class="payload-content font-mono json-view"
                    >{{ msg.payload }}</pre>

                    <!-- 纯文本格式预览 -->
                    <pre
                      v-else-if="getPayloadMode(msg) === 'text'"
                      class="payload-content font-mono text-view"
                    >{{ msg.payload }}</pre>

                    <!-- HEX 十六进制预览 -->
                    <div
                      v-else-if="getPayloadMode(msg) === 'hex'"
                      class="payload-content font-mono hex-view"
                    >{{ msg.hex || msg.payload }}</div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 底部消息发布面板 -->
          <div class="publish-panel-card">
            <div class="publish-header">
              <div class="pub-topic-group">
                <span class="pub-label">发布主题 (Topic):</span>
                <input
                  v-model="publishForm.topic"
                  placeholder="如 sensor/1/control 或 test/topic"
                  class="field-input pub-topic-input font-mono"
                />
              </div>

              <div class="pub-options-group">
                <div class="pub-option-item">
                  <span class="opt-label">QoS:</span>
                  <select v-model.number="publishForm.qos" class="field-select select-sm">
                    <option :value="0">0 (最多一次)</option>
                    <option :value="1">1 (至少一次)</option>
                    <option :value="2">2 (恰好一次)</option>
                  </select>
                </div>

                <label class="checkbox-label retain-opt">
                  <input v-model="publishForm.retained" type="checkbox" />
                  <span>保留消息 (Retain)</span>
                </label>

                <div class="pub-format-group">
                  <span class="opt-label">格式:</span>
                  <select v-model="publishForm.format" class="field-select select-sm">
                    <option value="json">JSON</option>
                    <option value="text">纯文本 (Text)</option>
                    <option value="hex">十六进制 (HEX)</option>
                  </select>
                </div>

                <!-- JSON 辅助按钮 -->
                <button
                  v-if="publishForm.format === 'json'"
                  class="btn-subtle btn-sm"
                  title="格式化美化 JSON"
                  @click="formatJsonPayload"
                >
                  美化
                </button>
                <button
                  v-if="publishForm.format === 'json'"
                  class="btn-subtle btn-sm"
                  title="压缩为单行"
                  @click="minifyJsonPayload"
                >
                  压缩
                </button>
              </div>
            </div>

            <!-- 载荷输入框 -->
            <div class="publish-editor-area">
              <textarea
                v-model="publishForm.payload"
                placeholder="在此输入待发布的消息载荷 (Payload)，按 Ctrl+Enter 快速发送..."
                class="field-textarea payload-textarea font-mono"
                rows="4"
              ></textarea>
            </div>

            <!-- 底部发布栏 -->
            <div class="publish-footer">
              <!-- 循环定时发布配置 -->
              <div class="auto-pub-config">
                <button
                  class="btn-secondary btn-sm"
                  :class="{ active: autoPublish.running }"
                  @click="toggleAutoPublish"
                >
                  <span>{{ autoPublish.running ? '停止循环发送' : '定时循环发送' }}</span>
                </button>

                <div v-if="autoPublish.running" class="auto-pub-status">
                  <span class="pulse-indicator"></span>
                  <span class="auto-pub-counter font-mono">已发 {{ autoPublish.sentCount }} 次</span>
                </div>

                <div class="auto-pub-inputs">
                  <span class="opt-label">间隔:</span>
                  <input
                    v-model.number="autoPublish.intervalMs"
                    :disabled="autoPublish.running"
                    type="number"
                    min="100"
                    step="500"
                    class="field-input field-xs font-mono"
                  />
                  <span class="unit-text">ms</span>
                </div>
              </div>

              <!-- 主发布按钮 -->
              <div class="publish-action-group">
                <span class="shortcut-tip font-mono">Ctrl + Enter</span>
                <button
                  class="btn-primary btn-publish"
                  :disabled="!isConnected"
                  @click="handlePublish"
                >
                  <span class="send-icon">📤</span>
                  <span>发布消息</span>
                </button>
              </div>
            </div>
          </div>
        </section>
      </main>

      <!-- 新增主题订阅浮层模态框 (Modal) -->
      <div v-if="showAddSubModal" class="modal-backdrop" @click.self="showAddSubModal = false">
        <div class="modal-card">
          <div class="modal-header">
            <h3>新增主题订阅</h3>
            <button class="modal-close-btn" @click="showAddSubModal = false">✕</button>
          </div>

          <div class="modal-body">
            <div class="form-item">
              <label class="form-label">订阅主题 (Topic Filter):</label>
              <input
                v-model="newSub.topic"
                placeholder="如 sensor/+/temperature 或 home/#"
                class="field-input font-mono"
                autofocus
                @keydown.enter="handleSubscribe"
              />
              <div class="form-hint">支持通配符: <code>+</code> (单层通配), <code>#</code> (多层通配)</div>
            </div>

            <div class="form-item">
              <label class="form-label">服务质量 (QoS):</label>
              <div class="qos-selector-row">
                <label class="qos-radio-label" :class="{ active: newSub.qos === 0 }">
                  <input v-model.number="newSub.qos" type="radio" :value="0" />
                  <span>QoS 0 (最多一次)</span>
                </label>
                <label class="qos-radio-label" :class="{ active: newSub.qos === 1 }">
                  <input v-model.number="newSub.qos" type="radio" :value="1" />
                  <span>QoS 1 (至少一次)</span>
                </label>
                <label class="qos-radio-label" :class="{ active: newSub.qos === 2 }">
                  <input v-model.number="newSub.qos" type="radio" :value="2" />
                  <span>QoS 2 (恰好一次)</span>
                </label>
              </div>
            </div>

            <div class="form-item">
              <label class="form-label">主题标识色彩:</label>
              <div class="color-palette-row">
                <button
                  v-for="c in colorPalette"
                  :key="c"
                  class="color-pick-circle"
                  :style="{ backgroundColor: c }"
                  :class="{ selected: newSub.color === c }"
                  @click="newSub.color = c"
                ></button>
              </div>
            </div>
          </div>

          <div class="modal-footer">
            <button class="btn-secondary" @click="showAddSubModal = false">取消</button>
            <button class="btn-primary" @click="handleSubscribe">确认订阅</button>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.mqtt-tool-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
  box-sizing: border-box;
}

/* 顶部配置卡片 */
.top-card {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 12px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.header-main-row {
  display: flex;
  align-items: center;
  flex-wrap: nowrap;
  gap: 8px;
}

.broker-input-group {
  display: flex;
  align-items: center;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow: hidden;
  flex: 0 1 290px;
  min-width: 180px;
  max-width: 330px;
}

.protocol-select-wrap .field-select {
  border: none;
  background: transparent;
  padding: 5px 6px;
  font-family: inherit;
  font-size: 12.5px;
  color: var(--accent);
  font-weight: 600;
  cursor: pointer;
  outline: none;
}

.broker-host-input {
  border: none;
  background: transparent;
  flex: 1;
  min-width: 80px;
  padding: 5px 8px;
  font-size: 12.5px;
}

.port-sep {
  color: var(--text-dim);
  font-weight: bold;
}

.broker-port-input {
  border: none;
  background: transparent;
  width: 50px;
  padding: 5px 2px;
  font-size: 12px;
  text-align: center;
  -moz-appearance: textfield;
}

.broker-port-input::-webkit-outer-spin-button,
.broker-port-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.presets-dropdown-wrap {
  flex-shrink: 0;
}

.presets-dropdown-wrap .preset-select {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 5px 8px;
  font-size: 12px;
  color: var(--text-main);
  cursor: pointer;
  max-width: 132px;
  text-overflow: ellipsis;
}

.client-id-group {
  display: flex;
  align-items: center;
  gap: 4px;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px 6px;
  flex-shrink: 0;
}

.field-label {
  font-size: 11px;
  color: var(--text-dim);
  white-space: nowrap;
}

.client-id-input {
  border: none;
  background: transparent;
  width: 110px;
  font-size: 11.5px;
}

.btn-icon-subtle {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 13px;
  opacity: 0.8;
  padding: 2px 4px;
  border-radius: 4px;
}
.btn-icon-subtle:hover {
  opacity: 1;
  background: var(--bg-hover);
}

.btn-advanced-toggle {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11.5px;
  padding: 5px 8px;
  white-space: nowrap;
  flex-shrink: 0;
}
.btn-advanced-toggle .arrow-icon {
  font-size: 10px;
  opacity: 0.7;
}

.action-buttons {
  margin-left: auto;
  flex-shrink: 0;
}

.btn-connect,
.btn-disconnect {
  min-width: 96px;
  padding: 6px 14px;
  font-size: 12.5px;
  white-space: nowrap;
}

@media (max-width: 640px) {
  .header-main-row {
    flex-wrap: wrap;
  }
}

/* 高级设置抽屉 */
.advanced-drawer {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 12px 16px;
  margin-top: 4px;
}

.advanced-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 16px;
}

.sub-section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--accent);
  margin-bottom: 8px;
  display: flex;
  align-items: center;
}

.form-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.form-label {
  font-size: 12px;
  color: var(--text-dim);
  width: 75px;
  white-space: nowrap;
}

.checkbox-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 6px;
}

.checkbox-label {
  font-size: 12px;
  color: var(--text-main);
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}

.input-with-unit {
  display: flex;
  align-items: center;
  gap: 4px;
}

.unit-text {
  font-size: 12px;
  color: var(--text-dim);
}

.will-col.disabled {
  opacity: 0.5;
  pointer-events: none;
}

/* 统计与状态指标条 */
.metrics-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding-top: 6px;
  border-top: 1px solid var(--border);
}

.status-indicator-pill {
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 20px;
  padding: 4px 12px;
  font-size: 12px;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #f85149;
}

.status-indicator-pill.online .status-dot {
  background: #3fb950;
  box-shadow: 0 0 8px #3fb950;
}

.status-text {
  font-weight: 600;
}

.broker-badge {
  color: var(--accent);
  font-size: 11px;
}

.metrics-group {
  display: flex;
  align-items: center;
  gap: 12px;
}

.metric-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.metric-label {
  color: var(--text-dim);
}

.metric-val {
  font-weight: 600;
  color: var(--text-main);
}
.metric-val.rx { color: #3fb950; }
.metric-val.tx { color: #58a6ff; }

.metric-divider {
  width: 1px;
  height: 12px;
  background: var(--border);
}

/* 主体分栏布局 */
.main-body-layout {
  display: flex;
  gap: 12px;
  flex: 1;
  min-height: 0;
}

/* 左侧栏：主题订阅 */
.sidebar-subs-card {
  width: 300px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid var(--border);
}

.sidebar-title {
  font-size: 13px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
}

.count-badge {
  background: var(--bg-hover);
  border-radius: 10px;
  padding: 1px 6px;
  font-size: 11px;
  color: var(--text-dim);
}

.subs-list-wrap {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.empty-subs-hint {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 30px 16px;
  color: var(--text-dim);
  font-size: 12px;
  gap: 8px;
}
.empty-icon { font-size: 28px; opacity: 0.6; }
.empty-sub-tip { font-size: 11px; opacity: 0.8; margin-top: 4px; }

.quick-subs-box {
  margin-top: 16px;
  width: 100%;
  text-align: left;
}
.quick-title {
  font-size: 11px;
  font-weight: 600;
  margin-bottom: 6px;
}
.quick-chips {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.quick-chip {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 4px 8px;
  font-size: 11px;
  text-align: left;
  cursor: pointer;
  color: var(--text-main);
  transition: all 0.15s ease;
}
.quick-chip:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.subs-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sub-item-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px 10px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.sub-item-card:hover {
  border-color: var(--accent);
}
.sub-item-card.active {
  border-color: var(--accent);
  background: var(--bg-hover);
}

.sub-item-left {
  display: flex;
  align-items: center;
  gap: 8px;
  overflow: hidden;
}

.color-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

.sub-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow: hidden;
}

.sub-topic-name {
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sub-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 10px;
  color: var(--text-dim);
}

.qos-tag {
  background: var(--bg-hover);
  padding: 1px 4px;
  border-radius: 3px;
}

.btn-icon-danger {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 12px;
  color: var(--text-dim);
  border-radius: 4px;
  padding: 2px 4px;
}
.btn-icon-danger:hover {
  color: #f85149;
  background: var(--bg-hover);
}

/* 右侧内容流 */
.main-content-flow {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

/* 消息流面板 */
.messages-stream-card {
  flex: 1;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 240px;
}

.stream-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-panel);
}

.filter-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.segmented-control {
  display: flex;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
}
.segmented-control button {
  background: transparent;
  border: none;
  padding: 4px 8px;
  font-size: 11px;
  color: var(--text-dim);
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.15s ease;
}
.segmented-control button.active {
  background: var(--bg-panel);
  color: var(--accent);
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(0,0,0,0.1);
}

.search-input-wrap {
  position: relative;
  display: flex;
  align-items: center;
}
.search-input-wrap .field-sm {
  width: 140px;
  font-size: 11px;
  padding-right: 20px;
}
.btn-clear-input {
  position: absolute;
  right: 4px;
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 10px;
  color: var(--text-dim);
}

.toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

.auto-scroll-label {
  font-size: 11px;
  color: var(--text-dim);
}

.stream-list-container {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.empty-logs-hint {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-dim);
  font-size: 13px;
  gap: 8px;
}

.logs-stream-inner {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* 消息气泡卡片 */
.msg-bubble-card {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: border-color 0.15s ease;
}
.msg-bubble-card.rx { border-left: 3px solid #3fb950; }
.msg-bubble-card.tx { border-left: 3px solid #58a6ff; }
.msg-bubble-card.sys { border-left: 3px solid #d29922; background: rgba(210, 153, 34, 0.05); }

.msg-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.msg-header-left, .msg-header-right {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dir-badge {
  font-size: 10px;
  font-weight: 700;
  padding: 2px 6px;
  border-radius: 4px;
}
.dir-badge.rx { background: rgba(63, 185, 80, 0.15); color: #3fb950; }
.dir-badge.tx { background: rgba(88, 166, 255, 0.15); color: #58a6ff; }
.dir-badge.sys { background: rgba(210, 153, 34, 0.15); color: #d29922; }

.topic-badge {
  font-size: 11px;
  font-weight: 600;
  border: 1px solid;
  border-radius: 4px;
  padding: 1px 6px;
  background: rgba(255, 255, 255, 0.03);
}

.qos-pill, .retain-pill, .size-pill {
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 3px;
  background: var(--bg-hover);
  color: var(--text-dim);
}
.retain-pill {
  background: rgba(210, 153, 34, 0.2);
  color: #d29922;
  font-weight: 600;
}

.timestamp-text {
  font-size: 11px;
  color: var(--text-dim);
}

.format-mini-group {
  display: flex;
  border: 1px solid var(--border);
  border-radius: 4px;
  overflow: hidden;
}
.format-mini-group button {
  background: transparent;
  border: none;
  font-size: 10px;
  padding: 1px 5px;
  cursor: pointer;
  color: var(--text-dim);
}
.format-mini-group button.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 600;
}

.msg-actions {
  display: flex;
  gap: 2px;
}

.msg-body {
  margin-top: 2px;
}

.payload-content {
  margin: 0;
  font-size: 12px;
  line-height: 1.45;
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 6px 8px;
  max-height: 220px;
  overflow-y: auto;
}

/* 消息发布面板 */
.publish-panel-card {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.publish-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.pub-topic-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 260px;
}

.pub-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-main);
  white-space: nowrap;
}

.pub-topic-input {
  flex: 1;
  font-size: 12px;
}

.pub-options-group {
  display: flex;
  align-items: center;
  gap: 10px;
}

.pub-option-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.opt-label {
  font-size: 11px;
  color: var(--text-dim);
}

.select-sm {
  font-size: 11px;
  padding: 3px 6px;
}

.retain-opt {
  font-size: 11px;
}

.pub-format-group {
  display: flex;
  align-items: center;
  gap: 4px;
}

.publish-editor-area {
  width: 100%;
}

.payload-textarea {
  width: 100%;
  font-size: 12px;
  box-sizing: border-box;
  resize: vertical;
  min-height: 70px;
}

.publish-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.auto-pub-config {
  display: flex;
  align-items: center;
  gap: 8px;
}

.auto-pub-status {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--accent);
}

.pulse-indicator {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 6px var(--accent);
  animation: pulse 1s infinite alternate;
}

@keyframes pulse {
  from { opacity: 0.4; }
  to { opacity: 1; }
}

.auto-pub-inputs {
  display: flex;
  align-items: center;
  gap: 4px;
}

.field-xs {
  width: 60px;
  font-size: 11px;
  padding: 2px 4px;
  text-align: center;
}

.publish-action-group {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
}

.shortcut-tip {
  font-size: 11px;
  color: var(--text-dim);
}

.btn-publish {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 16px;
  font-weight: 600;
}

/* 模态框 (Modal) */
.modal-backdrop {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background: rgba(0, 0, 0, 0.6);
  backdrop-filter: blur(2px);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.modal-card {
  width: 440px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.35);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  animation: modalIn 0.2s ease-out;
}

@keyframes modalIn {
  from { opacity: 0; transform: scale(0.95); }
  to { opacity: 1; transform: scale(1); }
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.modal-header h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}
.modal-close-btn {
  background: transparent;
  border: none;
  font-size: 14px;
  cursor: pointer;
  color: var(--text-dim);
}
.modal-close-btn:hover { color: var(--text-main); }

.modal-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.form-hint {
  font-size: 11px;
  color: var(--text-dim);
}

.form-hint code {
  background: var(--bg-main);
  padding: 1px 4px;
  border-radius: 3px;
  color: var(--accent);
}

.qos-selector-row {
  display: flex;
  gap: 8px;
}

.qos-radio-label {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.qos-radio-label.active {
  border-color: var(--accent);
  background: var(--bg-hover);
  color: var(--accent);
  font-weight: 600;
}

.color-palette-row {
  display: flex;
  gap: 8px;
}

.color-pick-circle {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  transition: transform 0.15s ease;
}
.color-pick-circle:hover {
  transform: scale(1.15);
}
.color-pick-circle.selected {
  border-color: #ffffff;
  box-shadow: 0 0 8px rgba(255, 255, 255, 0.4);
}

.modal-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 10px 16px;
  border-top: 1px solid var(--border);
  background: var(--bg-main);
}

/* 基础通用控件样式 */
.field-input, .field-select, .field-textarea {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 6px 10px;
  color: var(--text-main);
  outline: none;
  transition: border-color 0.15s ease;
}
.field-input:focus, .field-select:focus, .field-textarea:focus {
  border-color: var(--accent);
}

.btn-primary {
  background: var(--accent);
  color: #ffffff;
  border: none;
  border-radius: 6px;
  padding: 6px 12px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
  transition: opacity 0.15s ease;
}
.btn-primary:hover:not(:disabled) { opacity: 0.9; }
.btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }

.btn-secondary {
  background: var(--bg-main);
  border: 1px solid var(--border);
  color: var(--text-main);
  border-radius: 6px;
  padding: 6px 12px;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.15s ease;
}
.btn-secondary:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.btn-danger {
  background: #f85149;
  color: #ffffff;
  border: none;
  border-radius: 6px;
  padding: 6px 12px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
}
.btn-danger:hover { opacity: 0.9; }

.btn-subtle {
  background: transparent;
  border: 1px solid var(--border);
  color: var(--text-dim);
  border-radius: 4px;
  padding: 2px 6px;
  cursor: pointer;
  font-size: 11px;
}
.btn-subtle:hover {
  color: var(--text-main);
  border-color: var(--text-dim);
}

.btn-sm {
  font-size: 11px;
  padding: 4px 8px;
}

.loading-spinner {
  display: inline-block;
  width: 10px;
  height: 10px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-radius: 50%;
  border-top-color: #ffffff;
  animation: spin 0.8s linear infinite;
  margin-right: 4px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
