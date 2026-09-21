<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('serial-debugger')
const { copy } = useClipboard()

// 状态反馈与错误提示
const portError = ref('')
const sendError = ref('')
const actionLoading = ref(false)

// 常用波特率选项
const baudRateOptions = [
  1200, 2400, 4800, 9600, 14400, 19200, 38400, 57600, 115200, 128000, 230400, 256000, 460800, 921600
]

// 串口配置与状态
const serialState = reactive({
  port: '',
  baudRate: 115200,
  dataBits: 8,
  stopBits: 1,
  parity: 'none',
  dtr: false,
  rts: false,
  connected: false,
  ports: [],
  rxBytes: 0,
  txBytes: 0,
})

// 更多设置折叠开关
const showMoreSettings = ref(false)

// 发送控制模型
const sendConfig = reactive({
  hexSend: false,
  data: '01 03 00 00 00 02',
  appendCrlf: false,
  autoSend: false,
  intervalMs: 1000,
  checksum: 'none', // 'none' | 'modbus-crc16' | 'sum8' | 'xor8'
})

// 接收显示控制
const receiveConfig = reactive({
  hexDisplay: false,
  showTimestamp: true,
  autoScroll: true,
})

// 快捷模版选择
const selectedTemplate = ref('')
const templates = [
  { label: '选择常用指令模版...', type: 'hex', value: '' },
  { label: 'Modbus 读保持寄存器 (03)', type: 'hex', value: '01 03 00 00 00 02' },
  { label: 'Modbus 读输入寄存器 (04)', type: 'hex', value: '01 04 00 00 00 02' },
  { label: 'AT 握手测试 (AT\\r\\n)', type: 'text', value: 'AT' },
  { label: 'AT 查询模块版本 (AT+GMR)', type: 'text', value: 'AT+GMR' },
  { label: 'AT 重启模块 (AT+RST)', type: 'text', value: 'AT+RST' },
  { label: '常用传感器查询帧', type: 'hex', value: 'FF 01 86 00 00 00 00 00 79' },
]

// 日志模型
const logs = ref([])
const logsContainerEl = ref(null)

let pollTimer = null
let autoSendTimer = null

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'serial-debugger'))

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (serialState.connected && isActive.value) {
      fetchStatus()
    } else if (!serialState.connected) {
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
    if (serialState.connected) {
      startPolling()
    }
  } else {
    stopPolling()
  }
})

onMounted(async () => {
  await fetchStatus()
  if (serialState.connected && isActive.value) {
    startPolling()
  }
})

onUnmounted(() => {
  stopPolling()
  stopAutoSend()
})

function applyStatus(res) {
  if (!res) return
  serialState.connected = res.connected

  if (res.config) {
    if (!serialState.port && res.config.port) {
      serialState.port = res.config.port
    }
    if (res.connected) {
      serialState.port = res.config.port
      serialState.baudRate = res.config.baudRate
      serialState.dataBits = res.config.dataBits
      serialState.stopBits = res.config.stopBits
      serialState.parity = res.config.parity
      if (typeof res.dtr === 'boolean') serialState.dtr = res.dtr
      if (typeof res.rts === 'boolean') serialState.rts = res.rts
    }
  }

  const newPorts = res.ports || []
  if (JSON.stringify(newPorts) !== JSON.stringify(serialState.ports)) {
    serialState.ports = newPorts
    if (!serialState.port && newPorts.length > 0) {
      serialState.port = newPorts[0]
    }
  }

  serialState.rxBytes = res.rxBytes || 0
  serialState.txBytes = res.txBytes || 0

  if (res.logs) {
    const newLogs = res.logs || []
    const lastOld = logs.value[logs.value.length - 1]
    const lastNew = newLogs[newLogs.length - 1]
    if (newLogs.length !== logs.value.length || lastOld?.id !== lastNew?.id) {
      const prevCount = logs.value.length
      logs.value = newLogs
      if (receiveConfig.autoScroll && newLogs.length > prevCount) {
        scrollToBottom()
      }
    }
  }
}

async function fetchStatus() {
  const res = await silentRun({ action: 'status' })
  if (res) {
    applyStatus(res)
  }
}

async function refreshPorts() {
  portError.value = ''
  actionLoading.value = true
  try {
    const res = await run({ action: 'get-ports' }, '串口列表已刷新')
    if (res && Array.isArray(res.ports)) {
      serialState.ports = res.ports
      if (!serialState.port && res.ports.length > 0) {
        serialState.port = res.ports[0]
      }
    }
  } catch (err) {
    portError.value = String(err?.message || err)
  } finally {
    actionLoading.value = false
  }
}

async function toggleConnection() {
  portError.value = ''
  actionLoading.value = true
  try {
    if (serialState.connected) {
      stopAutoSend()
      stopPolling()
      const res = await run({ action: 'close' }, '串口已关闭')
      if (res) applyStatus(res)
    } else {
      if (!serialState.port) {
        portError.value = '请选择要打开的 COM 端口'
        return
      }
      const res = await run({
        action: 'open',
        port: serialState.port,
        baudRate: Number(serialState.baudRate) || 115200,
        dataBits: Number(serialState.dataBits) || 8,
        stopBits: Number(serialState.stopBits) || 1,
        parity: serialState.parity || 'none',
        dtr: Boolean(serialState.dtr),
        rts: Boolean(serialState.rts),
      }, `串口 ${serialState.port} 打开成功`)
      if (res) {
        applyStatus(res)
        if (res.connected && isActive.value) {
          startPolling()
        }
      }
    }
  } catch (err) {
    portError.value = String(err?.message || err)
  } finally {
    actionLoading.value = false
  }
}

async function toggleDTR() {
  if (serialState.connected) {
    await silentRun({ action: 'set-dtr', dtr: serialState.dtr })
  }
}

async function toggleRTS() {
  if (serialState.connected) {
    await silentRun({ action: 'set-rts', rts: serialState.rts })
  }
}

// 校验算法计算
function calculateChecksum(rawHexOrText, isHex, type) {
  if (type === 'none') return ''
  let bytes = []
  if (isHex) {
    const cleanHex = rawHexOrText.replace(/[^0-9a-fA-F]/g, '')
    if (!cleanHex) return ''
    for (let i = 0; i < cleanHex.length; i += 2) {
      bytes.push(parseInt(cleanHex.substr(i, 2), 16) || 0)
    }
  } else {
    bytes = Array.from(new TextEncoder().encode(rawHexOrText))
  }
  if (bytes.length === 0) return ''

  if (type === 'modbus-crc16') {
    let crc = 0xFFFF
    for (let i = 0; i < bytes.length; i++) {
      crc ^= bytes[i]
      for (let j = 0; j < 8; j++) {
        if ((crc & 0x0001) !== 0) {
          crc = (crc >> 1) ^ 0xA001
        } else {
          crc = crc >> 1
        }
      }
    }
    // 低字节在前，高字节在后
    const low = (crc & 0xFF).toString(16).padStart(2, '0').toUpperCase()
    const high = ((crc >> 8) & 0xFF).toString(16).padStart(2, '0').toUpperCase()
    return `${low} ${high}`
  } else if (type === 'sum8') {
    let sum = 0
    for (let i = 0; i < bytes.length; i++) {
      sum = (sum + bytes[i]) & 0xFF
    }
    return sum.toString(16).padStart(2, '0').toUpperCase()
  } else if (type === 'xor8') {
    let xor = 0
    for (let i = 0; i < bytes.length; i++) {
      xor ^= bytes[i]
    }
    return xor.toString(16).padStart(2, '0').toUpperCase()
  }
  return ''
}

// 追加校验码到当前输入框
function appendChecksumToInput() {
  if (!sendConfig.data) return
  const cs = calculateChecksum(sendConfig.data, sendConfig.hexSend, sendConfig.checksum)
  if (cs) {
    if (sendConfig.hexSend) {
      sendConfig.data = `${sendConfig.data.trim()} ${cs}`
    } else {
      sendConfig.data = `${sendConfig.data}${cs}`
    }
  }
}

async function sendData() {
  sendError.value = ''
  if (!serialState.connected) {
    sendError.value = '串口未打开，请先点击【打开串口】'
    return
  }
  if (!sendConfig.data) {
    sendError.value = '发送数据不能为空'
    return
  }

  // 准备最终发送载荷
  let finalData = sendConfig.data
  if (sendConfig.checksum && sendConfig.checksum !== 'none') {
    const cs = calculateChecksum(finalData, sendConfig.hexSend, sendConfig.checksum)
    if (cs) {
      if (sendConfig.hexSend) {
        finalData = `${finalData.trim()} ${cs}`
      } else {
        finalData = `${finalData}${cs}`
      }
    }
  }

  try {
    const res = await run({
      action: 'send',
      dataType: sendConfig.hexSend ? 'hex' : 'text',
      data: finalData,
      appendCrlf: sendConfig.hexSend ? false : sendConfig.appendCrlf,
    }, '数据发送成功')
    if (res) {
      applyStatus(res)
    }
  } catch (err) {
    sendError.value = String(err?.message || err)
  }
}

function toggleAutoSend() {
  if (sendConfig.autoSend) {
    startAutoSend()
  } else {
    stopAutoSend()
  }
}

function startAutoSend() {
  stopAutoSend()
  if (!serialState.connected) {
    sendConfig.autoSend = false
    sendError.value = '串口未连接，无法启动循环发送'
    return
  }
  const interval = Math.max(Number(sendConfig.intervalMs) || 1000, 50)
  autoSendTimer = setInterval(async () => {
    if (!serialState.connected) {
      stopAutoSend()
      return
    }
    await sendData()
  }, interval)
}

function stopAutoSend() {
  if (autoSendTimer) {
    clearInterval(autoSendTimer)
    autoSendTimer = null
  }
  sendConfig.autoSend = false
}

async function clearLogs() {
  const res = await run({ action: 'clear-logs' }, '接收区日志已清空')
  if (res) {
    applyStatus(res)
  }
  logs.value = []
}

async function resetCounts() {
  const res = await silentRun({ action: 'reset-counts' })
  if (res) {
    applyStatus(res)
  }
}

function exportLogs() {
  if (logs.value.length === 0) return
  const lines = logs.value.map((l) => {
    const dir = l.direction === 'rx' ? '[RX]' : l.direction === 'tx' ? '[TX]' : '[SYS]'
    const payload = receiveConfig.hexDisplay ? (l.hex || l.text) : (l.text || l.hex)
    return `[${l.time}] ${dir} (${l.size}B) ${payload}`
  })
  const blob = new Blob([lines.join('\r\n')], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `serial_logs_${serialState.port || 'COM'}_${Date.now()}.txt`
  a.click()
  URL.revokeObjectURL(url)
}

function onTemplateChange() {
  if (!selectedTemplate.value) return
  const item = templates.find(t => t.value === selectedTemplate.value)
  if (item && item.value) {
    sendConfig.hexSend = item.type === 'hex'
    sendConfig.data = item.value
    if (item.type === 'text') {
      sendConfig.appendCrlf = true
    }
  }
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
</script>

<template>
  <ToolLayout
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    :tool="tool"
    custom-mode
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="sscom-layout-container">
      <!-- 1. 顶部大面积：数据接收与显示窗口 (SSCOM 接收区) -->
      <div class="sscom-receive-panel">
        <div ref="logsContainerEl" class="receive-screen">
          <div v-if="logs.length === 0" class="empty-screen-hint">
            <span class="empty-icon">🔌</span>
            <p>等待串口数据接入... 请在下方配置串口号与波特率后点击【打开串口】</p>
          </div>

          <!-- 分包带时间戳模式 -->
          <div v-else-if="receiveConfig.showTimestamp" class="log-packets-stream">
            <div
              v-for="log in logs"
              :key="log.id"
              class="packet-row"
              :class="log.direction"
            >
              <span class="pkt-time">[{{ log.time }}]</span>
              <span class="pkt-dir" :class="log.direction">
                {{ log.direction === 'rx' ? 'RX ←' : log.direction === 'tx' ? 'TX →' : 'SYS' }}
              </span>
              <span class="pkt-size">({{ log.size }}B)</span>
              <span class="pkt-content" :class="{ 'hex-font': receiveConfig.hexDisplay }">
                {{ receiveConfig.hexDisplay ? (log.hex || log.text) : (log.text || log.hex) }}
              </span>
              <button
                type="button"
                class="copy-inline-btn"
                title="复制此包"
                @click="copy(receiveConfig.hexDisplay ? log.hex : log.text)"
              >
                复制
              </button>
            </div>
          </div>

          <!-- 连续流纯文本/HEX模式 -->
          <div v-else class="raw-stream-content" :class="{ 'hex-font': receiveConfig.hexDisplay }">
            <span
              v-for="log in logs"
              :key="log.id"
              class="stream-piece"
              :class="log.direction"
            >{{ (receiveConfig.hexDisplay ? (log.hex ? log.hex + ' ' : '') : log.text) }}</span>
          </div>
        </div>
      </div>

      <!-- 2. 中部跨栏控制条 (SSCOM 操作栏) -->
      <div class="sscom-middle-bar">
        <div class="bar-left-actions">
          <button type="button" class="tool-btn danger-hover" @click="clearLogs">
            🗑️ 清除窗口
          </button>
          <button type="button" class="tool-btn" :disabled="logs.length === 0" @click="exportLogs">
            💾 保存数据
          </button>
          <button type="button" class="tool-btn" @click="sendConfig.data = ''">
            🧹 清发送区
          </button>
        </div>

        <div class="bar-right-options">
          <label class="check-item">
            <input v-model="receiveConfig.hexDisplay" type="checkbox" />
            <span class="check-text font-bold">HEX显示</span>
          </label>

          <label class="check-item">
            <input v-model="receiveConfig.showTimestamp" type="checkbox" />
            <span class="check-text">加时间戳和分包显示</span>
          </label>

          <label class="check-item">
            <input v-model="receiveConfig.autoScroll" type="checkbox" />
            <span class="check-text">自动滚屏</span>
          </label>

          <!-- 快捷指令模版下拉 -->
          <div class="template-selector-wrap">
            <select
              v-model="selectedTemplate"
              class="template-select"
              @change="onTemplateChange"
            >
              <option v-for="t in templates" :key="t.label" :value="t.value">
                {{ t.label }}
              </option>
            </select>
          </div>
        </div>
      </div>

      <!-- 错误提示横幅 (若有) -->
      <div v-if="portError || sendError" class="error-strip">
        <span class="err-icon">⚠️</span>
        <span class="err-msg">{{ portError || sendError }}</span>
        <button class="err-close" type="button" @click="portError = ''; sendError = ''">✕</button>
      </div>

      <!-- 3. 底部配置与发送区 (左侧串口参数，右侧发送面板) -->
      <div class="sscom-bottom-grid">
        <!-- 3.1 左侧：串口硬件参数与开关控制 (SSCOM 串口控制区) -->
        <div class="port-config-box">
          <!-- 端口号选择 -->
          <div class="config-row">
            <label class="row-label">端口号</label>
            <div class="port-combo">
              <select
                v-model="serialState.port"
                class="field-select"
                :disabled="serialState.connected || actionLoading"
              >
                <option v-if="serialState.ports.length === 0" value="">(无可用串口)</option>
                <option v-for="p in serialState.ports" :key="p" :value="p">
                  {{ p }} 通信端口
                </option>
              </select>
              <button
                type="button"
                class="refresh-icon-btn"
                title="刷新扫描串口"
                :disabled="serialState.connected || actionLoading"
                @click="refreshPorts"
              >
                <IconBase name="shuffle" :size="13" />
              </button>
            </div>
          </div>

          <!-- 波特率选择 -->
          <div class="config-row">
            <label class="row-label">波特率</label>
            <select
              v-model="serialState.baudRate"
              class="field-select"
              :disabled="serialState.connected || actionLoading"
            >
              <option v-for="b in baudRateOptions" :key="b" :value="b">
                {{ b }}
              </option>
            </select>
          </div>

          <!-- 打开 / 关闭串口 醒目大按钮 (带发光 LED 指示灯) -->
          <div class="config-row main-switch-row">
            <button
              type="button"
              class="sscom-toggle-btn"
              :class="{ 'port-opened': serialState.connected }"
              :disabled="actionLoading || (!serialState.connected && !serialState.port)"
              @click="toggleConnection"
            >
              <span class="sscom-led" :class="{ 'led-on': serialState.connected }"></span>
              <span class="btn-caption">{{ serialState.connected ? '关闭串口' : '打开串口' }}</span>
            </button>

            <!-- 更多串口设置切换 -->
            <button
              type="button"
              class="more-settings-btn"
              :class="{ active: showMoreSettings }"
              @click="showMoreSettings = !showMoreSettings"
            >
              更多设置
            </button>
          </div>

          <!-- 硬件控制引脚 RTS / DTR -->
          <div class="config-row rts-dtr-row">
            <label class="mini-check-label">
              <input
                v-model="serialState.rts"
                type="checkbox"
                @change="toggleRTS"
              />
              <span>RTS</span>
            </label>
            <label class="mini-check-label">
              <input
                v-model="serialState.dtr"
                type="checkbox"
                @change="toggleDTR"
              />
              <span>DTR</span>
            </label>
            <span class="param-summary">
              {{ serialState.dataBits }},{{ serialState.parity.toUpperCase().charAt(0) }},{{ serialState.stopBits }}
            </span>
          </div>

          <!-- 更多串口设置弹出/折叠框 -->
          <div v-show="showMoreSettings" class="more-settings-drawer">
            <div class="drawer-row">
              <label>数据位</label>
              <select v-model="serialState.dataBits" :disabled="serialState.connected">
                <option :value="8">8</option>
                <option :value="7">7</option>
                <option :value="6">6</option>
                <option :value="5">5</option>
              </select>
            </div>
            <div class="drawer-row">
              <label>校验位</label>
              <select v-model="serialState.parity" :disabled="serialState.connected">
                <option value="none">None (无校验)</option>
                <option value="even">Even (偶校验)</option>
                <option value="odd">Odd (奇校验)</option>
                <option value="mark">Mark (标记)</option>
                <option value="space">Space (空格)</option>
              </select>
            </div>
            <div class="drawer-row">
              <label>停止位</label>
              <select v-model="serialState.stopBits" :disabled="serialState.connected">
                <option :value="1">1</option>
                <option :value="1.5">1.5</option>
                <option :value="2">2</option>
              </select>
            </div>
          </div>
        </div>

        <!-- 3.2 右侧：数据发送选项、输入框与大发送按钮 (SSCOM 发送区) -->
        <div class="send-control-box">
          <!-- 发送控制选项行 -->
          <div class="send-options-toolbar">
            <label class="opt-check">
              <input v-model="sendConfig.hexSend" type="checkbox" />
              <span class="opt-text font-bold">HEX发送</span>
            </label>

            <div class="auto-send-group">
              <label class="opt-check">
                <input
                  v-model="sendConfig.autoSend"
                  type="checkbox"
                  :disabled="!serialState.connected"
                  @change="toggleAutoSend"
                />
                <span class="opt-text">定时发送:</span>
              </label>
              <input
                v-model.number="sendConfig.intervalMs"
                type="number"
                class="interval-num-input"
                min="50"
                step="100"
                :disabled="sendConfig.autoSend"
              />
              <span class="opt-unit">ms/次</span>
            </div>

            <label v-if="!sendConfig.hexSend" class="opt-check">
              <input v-model="sendConfig.appendCrlf" type="checkbox" />
              <span class="opt-text">加回车换行</span>
            </label>

            <!-- 加校验选项 -->
            <div class="checksum-group">
              <span class="opt-text">加校验:</span>
              <select v-model="sendConfig.checksum" class="checksum-select">
                <option value="none">无校验</option>
                <option value="modbus-crc16">Modbus-CRC16</option>
                <option value="sum8">累加和 (Sum8)</option>
                <option value="xor8">异或 (XOR8/BCC)</option>
              </select>
              <button
                v-if="sendConfig.checksum !== 'none'"
                type="button"
                class="append-cs-btn"
                title="计算并追加到输入框末尾"
                @click="appendChecksumToInput"
              >
                +校验码
              </button>
            </div>
          </div>

          <!-- 发送输入区与大发送按钮 -->
          <div class="send-input-row">
            <textarea
              v-model="sendConfig.data"
              class="sscom-textarea"
              :class="{ 'hex-font': sendConfig.hexSend }"
              :placeholder="sendConfig.hexSend ? '请输入十六进制字符串，如: 01 03 00 00 00 04 44 09' : '请输入待发送的字符串内容...'"
            ></textarea>

            <!-- 经典 SSCOM 大发送按钮 -->
            <button
              type="button"
              class="sscom-send-btn"
              :disabled="!serialState.connected || actionLoading"
              @click="sendData"
            >
              <span class="send-text">发 送</span>
            </button>
          </div>
        </div>
      </div>

      <!-- 4. 底部状态指示与统计计数条 (SSCOM 底部状态栏) -->
      <div class="sscom-statusbar">
        <div class="status-left">
          <span class="com-indicator" :class="{ active: serialState.connected }">
            {{ serialState.connected ? `🟢 已打开 ${serialState.port}` : '⚪ 串口未打开' }}
          </span>
          <span v-if="serialState.connected" class="baud-tag">
            {{ serialState.baudRate }} bps, {{ serialState.dataBits }}-{{ serialState.parity.toUpperCase().charAt(0) }}-{{ serialState.stopBits }}
          </span>
        </div>

        <div class="status-right">
          <div class="stat-counter">
            <span class="stat-name">接收 (RX):</span>
            <span class="stat-num rx-color">{{ formatBytes(serialState.rxBytes) }} ({{ serialState.rxBytes }} 字节)</span>
          </div>
          <div class="stat-counter">
            <span class="stat-name">发送 (TX):</span>
            <span class="stat-num tx-color">{{ formatBytes(serialState.txBytes) }} ({{ serialState.txBytes }} 字节)</span>
          </div>
          <button type="button" class="reset-count-btn" title="清零收发计数" @click="resetCounts">
            复位计数
          </button>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* ================= 全局容器布局 ================= */
.sscom-layout-container {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  height: 100%;
  background-color: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.18);
}

/* ================= 1. 顶部接收数据窗口 ================= */
.sscom-receive-panel {
  flex: 1;
  min-height: 240px;
  background-color: var(--bg-input);
  border-bottom: 1px solid var(--border);
  position: relative;
  overflow: hidden;
}

.receive-screen {
  position: absolute;
  inset: 0;
  padding: 10px 14px;
  overflow-y: auto;
  font-family: 'JetBrains Mono', Consolas, 'Courier New', monospace;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--text);
}

.empty-screen-hint {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--text-dim);
  user-select: none;
}
.empty-icon {
  font-size: 32px;
  margin-bottom: 10px;
  opacity: 0.6;
}

/* 包列表 */
.log-packets-stream {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.packet-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 2px 4px;
  border-radius: 4px;
  transition: background-color 0.15s;
}
.packet-row:hover {
  background-color: rgba(125, 125, 125, 0.08);
}
.packet-row.rx {
  color: #10b981;
}
.packet-row.tx {
  color: #60a5fa;
}
.packet-row.sys {
  color: #f59e0b;
}

.pkt-time {
  color: var(--text-dim);
  font-size: 11.5px;
  flex-shrink: 0;
}
.pkt-dir {
  font-weight: 700;
  font-size: 11.5px;
  padding: 1px 4px;
  border-radius: 3px;
  flex-shrink: 0;
}
.pkt-dir.rx {
  background-color: rgba(16, 185, 129, 0.15);
  color: #34d399;
}
.pkt-dir.tx {
  background-color: rgba(96, 165, 250, 0.15);
  color: #93c5fd;
}
.pkt-dir.sys {
  background-color: rgba(245, 158, 11, 0.15);
  color: #fbbf24;
}

.pkt-size {
  color: var(--text-dim);
  font-size: 11px;
  flex-shrink: 0;
}

.pkt-content {
  flex: 1;
  word-break: break-all;
  white-space: pre-wrap;
  color: var(--text);
}

.copy-inline-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  opacity: 0;
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 11px;
  color: var(--text-dim);
  background-color: var(--border);
  transition: all 0.15s;
}
.packet-row:hover .copy-inline-btn {
  opacity: 1;
}
.copy-inline-btn:hover {
  color: #fff;
  background-color: var(--accent);
}

.raw-stream-content {
  white-space: pre-wrap;
  word-break: break-all;
  color: var(--text);
}
.stream-piece.rx {
  color: #10b981;
}
.stream-piece.tx {
  color: #60a5fa;
}
.stream-piece.sys {
  color: #f59e0b;
}

.hex-font {
  font-family: 'JetBrains Mono', monospace;
  letter-spacing: 0.5px;
}

/* ================= 2. 中部跨栏控制条 ================= */
.sscom-middle-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 6px 12px;
  background-color: var(--bg-elevated);
  border-bottom: 1px solid var(--border);
  font-size: 12px;
}

.bar-left-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.tool-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 12px;
  transition: all 0.15s;
}
.tool-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}
.tool-btn.danger-hover:hover:not(:disabled) {
  border-color: #ef4444;
  color: #ef4444;
}
.tool-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.bar-right-options {
  display: flex;
  align-items: center;
  gap: 14px;
}

.check-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  cursor: pointer;
  color: var(--text);
  user-select: none;
}
.check-item input[type='checkbox'] {
  cursor: pointer;
}
.check-text {
  font-size: 12px;
}
.font-bold {
  font-weight: 600;
}

.template-selector-wrap {
  display: inline-block;
}
.template-select {
  padding: 3px 8px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 12px;
  cursor: pointer;
}

/* 错误提示横幅 */
.error-strip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 12px;
  background-color: rgba(239, 68, 68, 0.15);
  border-bottom: 1px solid rgba(239, 68, 68, 0.35);
  color: #f87171;
  font-size: 12px;
}
.err-msg {
  flex: 1;
}
.err-close {
  all: unset;
  cursor: pointer;
  color: #f87171;
  padding: 0 4px;
}

/* ================= 3. 底部配置与发送区 ================= */
.sscom-bottom-grid {
  display: grid;
  grid-template-columns: 260px 1fr;
  height: 180px;
  background-color: var(--bg);
}

/* 3.1 左侧串口配置卡片 */
.port-config-box {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px 12px;
  border-right: 1px solid var(--border);
  background-color: var(--bg-card);
}

.config-row {
  display: flex;
  align-items: center;
  gap: 8px;
}
.row-label {
  width: 44px;
  flex-shrink: 0;
  font-size: 12px;
  color: var(--text);
  font-weight: 500;
}

.port-combo {
  flex: 1;
  display: flex;
  gap: 4px;
}
.field-select {
  flex: 1;
  padding: 4px 6px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 12px;
  min-width: 0;
}

.refresh-icon-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg-elevated);
  color: var(--text-dim);
  transition: all 0.15s;
}
.refresh-icon-btn:hover:not(:disabled) {
  color: var(--accent);
  border-color: var(--accent);
}

/* 开关串口主按钮 */
.main-switch-row {
  margin-top: 2px;
  gap: 6px;
}
.sscom-toggle-btn {
  all: unset;
  box-sizing: border-box;
  flex: 1;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 6px 12px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: linear-gradient(180deg, var(--bg-elevated), var(--bg));
  color: var(--text);
  font-size: 13px;
  font-weight: 600;
  transition: all 0.2s;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.12);
}
.sscom-toggle-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}
.sscom-toggle-btn.port-opened {
  background: rgba(239, 68, 68, 0.15);
  border-color: #ef4444;
  color: #dc2626;
  font-weight: 700;
}
.sscom-toggle-btn.port-opened:hover {
  background: #dc2626;
  color: #fff;
}
.sscom-toggle-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 发光 LED 拟物化指示灯 */
.sscom-led {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background-color: #64748b;
  border: 1px solid rgba(0, 0, 0, 0.3);
  transition: all 0.2s;
}
.sscom-led.led-on {
  background-color: #10b981;
  box-shadow: 0 0 8px #10b981, 0 0 2px #34d399;
}

.more-settings-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  padding: 6px 8px;
  border: 1px solid var(--border);
  border-radius: 5px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 11.5px;
  font-weight: 500;
  transition: all 0.15s;
}
.more-settings-btn:hover,
.more-settings-btn.active {
  border-color: var(--accent);
  color: var(--accent);
}

.rts-dtr-row {
  margin-top: 2px;
  gap: 12px;
}
.mini-check-label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11.5px;
  color: var(--text);
  font-weight: 500;
  cursor: pointer;
}
.param-summary {
  margin-left: auto;
  font-size: 11px;
  font-family: monospace;
  color: var(--text);
  font-weight: 600;
}

/* 抽屉式更多设置面板 */
.more-settings-drawer {
  position: absolute;
  bottom: 100%;
  left: 0;
  width: 250px;
  background-color: var(--bg-elevated);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px 10px;
  box-shadow: 0 -4px 16px rgba(0, 0, 0, 0.3);
  display: flex;
  flex-direction: column;
  gap: 6px;
  z-index: 20;
}
.drawer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
}
.drawer-row select {
  padding: 3px 6px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 11.5px;
}

/* 3.2 右侧发送控制面板 */
.send-control-box {
  display: flex;
  flex-direction: column;
  padding: 8px 12px;
  gap: 6px;
}

.send-options-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 12px;
}

.opt-check {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  cursor: pointer;
  user-select: none;
}
.opt-text {
  font-size: 12px;
  color: var(--text);
}

.auto-send-group {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.interval-num-input {
  width: 58px;
  padding: 2px 4px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 12px;
  text-align: center;
}
.opt-unit {
  color: var(--text-dim);
  font-size: 11.5px;
}

.checksum-group {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}
.checksum-select {
  padding: 2px 6px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text);
  font-size: 11.5px;
}
.append-cs-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  padding: 2px 6px;
  border: 1px dashed var(--accent);
  border-radius: 4px;
  color: var(--accent);
  font-size: 11px;
}
.append-cs-btn:hover {
  background-color: rgba(90, 169, 255, 0.15);
}

/* 发送输入区与大发送按钮 */
.send-input-row {
  flex: 1;
  display: flex;
  gap: 8px;
}

.sscom-textarea {
  flex: 1;
  resize: none;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 5px;
  background-color: var(--bg-card);
  color: var(--text);
  font-size: 12.5px;
  line-height: 1.4;
  outline: none;
  transition: border-color 0.15s;
}
.sscom-textarea:focus {
  border-color: var(--accent);
}

/* SSCOM 经典大发送按钮 */
.sscom-send-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 96px;
  border-radius: 6px;
  border: 1px solid var(--accent);
  background: linear-gradient(180deg, var(--accent), #2563eb);
  color: #fff;
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 2px;
  box-shadow: 0 2px 6px rgba(59, 130, 246, 0.35);
  transition: all 0.15s;
}
.sscom-send-btn:hover:not(:disabled) {
  filter: brightness(1.1);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.45);
}
.sscom-send-btn:active:not(:disabled) {
  transform: translateY(0);
}
.sscom-send-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
  border-color: var(--border);
  background: var(--bg-elevated);
  color: var(--text-dim);
  box-shadow: none;
}

/* ================= 4. 底部状态指示与统计计数条 ================= */
.sscom-statusbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 14px;
  background-color: var(--bg-elevated);
  border-top: 1px solid var(--border);
  font-size: 12px;
}

.status-left {
  display: flex;
  align-items: center;
  gap: 10px;
}
.com-indicator {
  font-weight: 600;
  color: var(--text-dim);
}
.com-indicator.active {
  color: #10b981;
}
.baud-tag {
  color: var(--text-dim);
  font-family: monospace;
  font-size: 11.5px;
}

.status-right {
  display: flex;
  align-items: center;
  gap: 16px;
}
.stat-counter {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}
.stat-name {
  color: var(--text-dim);
}
.stat-num {
  font-family: monospace;
  font-weight: 600;
}
.rx-color {
  color: #10b981;
}
.tx-color {
  color: #60a5fa;
}

.reset-count-btn {
  all: unset;
  box-sizing: border-box;
  cursor: pointer;
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background-color: var(--bg);
  color: var(--text-dim);
  font-size: 11px;
  transition: all 0.15s;
}
.reset-count-btn:hover {
  color: var(--text);
  border-color: var(--accent);
}
</style>
