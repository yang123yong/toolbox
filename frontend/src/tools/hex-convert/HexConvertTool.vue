<script setup>
import { computed, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('hex-convert')
const { copy } = useClipboard()

const activeTab = ref('bytes') // 'bytes' | 'base64' | 'string' | 'radix'
const copyToast = ref('')

function handleCopy(text, tip = '已复制') {
  if (!text) return
  copy(String(text))
  copyToast.value = tip
  setTimeout(() => {
    copyToast.value = ''
  }, 1800)
}

// ==========================================
// 辅助函数：字节清洗与格式化
// ==========================================
function parseHexBytes(raw) {
  if (!raw) return []
  let s = String(raw)
    .replace(/0x|0X|\\x|\\X/g, '')
    .replace(/[\s,\-_:;\r\n\t]/g, '')
  if (s.length % 2 !== 0) {
    s = '0' + s
  }
  const bytes = []
  for (let i = 0; i < s.length; i += 2) {
    const val = parseInt(s.substring(i, i + 2), 16)
    if (!isNaN(val)) {
      bytes.push(val)
    }
  }
  return bytes
}

function bytesToHex(bytes, sep = ' ', upper = true) {
  const parts = bytes.map(b => {
    const s = b.toString(16).padStart(2, '0')
    return upper ? s.toUpperCase() : s.toLowerCase()
  })
  return parts.join(sep)
}

// ==========================================
// 模式 1：16 进制与大小端数值 (Hex & Numbers)
// ==========================================
const bytesState = reactive({
  hexInput: '3F 80 00 00',
  endian: 'big', // 'big' | 'little'
  numInput: '1000',
  numType: 'int32',
  reverseHexResult: {
    hexBig: '00 00 03 E8',
    hexLit: 'E8 03 00 00',
    binBig: '00000000 00000000 00000011 11101000',
  },
})

// 解析输入十六进制
const parsedBytes = computed(() => parseHexBytes(bytesState.hexInput))

// 翻转大小端
function swapEndian() {
  const b = [...parsedBytes.value]
  b.reverse()
  bytesState.hexInput = bytesToHex(b, ' ', true)
  bytesState.endian = bytesState.endian === 'big' ? 'little' : 'big'
}

// 快速填入 Hex 示例
function setHexExample(type) {
  if (type === 'float1') {
    bytesState.hexInput = '3F 80 00 00'
    bytesState.endian = 'big'
  } else if (type === 'int1000') {
    bytesState.hexInput = '00 00 03 E8'
    bytesState.endian = 'big'
  } else if (type === 'lit4') {
    bytesState.hexInput = 'E8 03 00 00'
    bytesState.endian = 'little'
  } else if (type === 'neg100') {
    bytesState.hexInput = 'FF FF FF 9C'
    bytesState.endian = 'big'
  } else if (type === 'clear') {
    bytesState.hexInput = ''
  }
}

// 计算各类型数值解析结果
const numberView = computed(() => {
  const raw = parsedBytes.value
  const n = raw.length
  if (n === 0) return null

  // 构造 Buffer
  const buf = new Uint8Array(raw)
  const isLittle = bytesState.endian === 'little'
  const view = new DataView(buf.buffer)

  const res = {
    byteCount: n,
    spacedHex: bytesToHex(raw, ' ', true),
    endian: bytesState.endian,
    // 8 位
    has8: n >= 1,
    int8: n >= 1 ? view.getInt8(0) : 0,
    uint8: n >= 1 ? view.getUint8(0) : 0,
    bin8: n >= 1 ? raw[0].toString(2).padStart(8, '0') : '',

    // 16 位
    has16: n >= 2,
    int16: n >= 2 ? view.getInt16(0, isLittle) : 0,
    uint16: n >= 2 ? view.getUint16(0, isLittle) : 0,
    bin16: n >= 2 ? (view.getUint16(0, false) >>> 0).toString(2).padStart(16, '0') : '',

    // 32 位
    has32: n >= 4,
    int32: n >= 4 ? view.getInt32(0, isLittle) : 0,
    uint32: n >= 4 ? view.getUint32(0, isLittle) : 0,
    float32: n >= 4 ? view.getFloat32(0, isLittle) : 0,
    bin32: n >= 4 ? (view.getUint32(0, false) >>> 0).toString(2).padStart(32, '0') : '',

    // 64 位
    has64: n >= 8,
    int64: 0n,
    uint64: 0n,
    float64: 0,
    bin64: '',

    // 文本预览
    textAscii: '',
  }

  if (n >= 8) {
    try {
      res.int64 = view.getBigInt64(0, isLittle)
      res.uint64 = view.getBigUint64(0, isLittle)
      res.float64 = view.getFloat64(0, isLittle)
      res.bin64 = view.getBigUint64(0, false).toString(2).padStart(64, '0')
    } catch (e) {}
  }

  // 简单 ASCII 预览
  res.textAscii = raw
    .map(b => (b >= 32 && b <= 126 ? String.fromCharCode(b) : '·'))
    .join('')

  return res
})

// 反向换算：数值 -> Hex
function convertNumToHex() {
  const valStr = String(bytesState.numInput).trim()
  if (!valStr) return

  const type = bytesState.numType
  const buf = new ArrayBuffer(8)
  const view = new DataView(buf)

  let byteLen = 4
  try {
    if (type === 'int8') {
      byteLen = 1
      view.setInt8(0, parseInt(valStr, 10))
    } else if (type === 'uint8') {
      byteLen = 1
      view.setUint8(0, parseInt(valStr, 10))
    } else if (type === 'int16') {
      byteLen = 2
      view.setInt16(0, parseInt(valStr, 10), false)
    } else if (type === 'uint16') {
      byteLen = 2
      view.setUint16(0, parseInt(valStr, 10), false)
    } else if (type === 'int32') {
      byteLen = 4
      view.setInt32(0, parseInt(valStr, 10), false)
    } else if (type === 'uint32') {
      byteLen = 4
      view.setUint32(0, parseInt(valStr, 10), false)
    } else if (type === 'float32') {
      byteLen = 4
      view.setFloat32(0, parseFloat(valStr), false)
    } else if (type === 'int64') {
      byteLen = 8
      view.setBigInt64(0, BigInt(valStr), false)
    } else if (type === 'uint64') {
      byteLen = 8
      view.setBigUint64(0, BigInt(valStr), false)
    } else if (type === 'float64') {
      byteLen = 8
      view.setFloat64(0, parseFloat(valStr), false)
    }

    const bigBytes = new Uint8Array(buf.slice(0, byteLen))
    const litBytes = new Uint8Array([...bigBytes].reverse())

    bytesState.reverseHexResult = {
      hexBig: bytesToHex(Array.from(bigBytes), ' ', true),
      hexLit: bytesToHex(Array.from(litBytes), ' ', true),
      binBig: Array.from(bigBytes).map(b => b.toString(2).padStart(8, '0')).join(' '),
    }
  } catch (err) {
    bytesState.reverseHexResult = {
      hexBig: '数值格式错误',
      hexLit: '',
      binBig: '',
    }
  }
}

watch([() => bytesState.numInput, () => bytesState.numType], () => {
  convertNumToHex()
}, { immediate: true })

// ==========================================
// 模式 2：Base64 ↔ Hex / 文本
// ==========================================
const base64State = reactive({
  base64Text: 'SGVsbG8gV29ybGQ=', // 默认 Hello World
  hexText: '48 65 6C 6C 6F 20 57 6F 72 6C 64',
  plainText: 'Hello World',
  hexFormat: 'space', // 'space' | 'compact' | 'prefix'
  uppercase: true,
  urlSafe: false,
})

// Base64 转 Hex 和文本
function updateFromBase64() {
  const b64 = base64State.base64Text.trim()
  if (!b64) {
    base64State.hexText = ''
    base64State.plainText = ''
    return
  }
  try {
    const raw = atob(b64.replace(/-/g, '+').replace(/_/g, '/'))
    const bytes = []
    for (let i = 0; i < raw.length; i++) {
      bytes.push(raw.charCodeAt(i))
    }
    formatHexOutput(bytes)
    try {
      base64State.plainText = new TextDecoder('utf-8').decode(new Uint8Array(bytes))
    } catch {
      base64State.plainText = raw
    }
  } catch (err) {
    base64State.hexText = '无效的 Base64 格式'
    base64State.plainText = ''
  }
}

// Hex 转 Base64 和文本
function updateFromHex() {
  const bytes = parseHexBytes(base64State.hexText)
  if (bytes.length === 0) {
    base64State.base64Text = ''
    base64State.plainText = ''
    return
  }
  try {
    let binary = ''
    for (let i = 0; i < bytes.length; i++) {
      binary += String.fromCharCode(bytes[i])
    }
    let b64 = btoa(binary)
    if (base64State.urlSafe) {
      b64 = b64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
    }
    base64State.base64Text = b64
    try {
      base64State.plainText = new TextDecoder('utf-8').decode(new Uint8Array(bytes))
    } catch {
      base64State.plainText = binary
    }
  } catch (err) {
    base64State.base64Text = '转换失败'
  }
}

// 文本转 Base64 与 Hex
function updateFromPlainText() {
  const txt = base64State.plainText
  if (!txt) {
    base64State.base64Text = ''
    base64State.hexText = ''
    return
  }
  const bytes = Array.from(new TextEncoder().encode(txt))
  formatHexOutput(bytes)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  let b64 = btoa(binary)
  if (base64State.urlSafe) {
    b64 = b64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
  }
  base64State.base64Text = b64
}

function formatHexOutput(bytes) {
  if (base64State.hexFormat === 'compact') {
    base64State.hexText = bytesToHex(bytes, '', base64State.uppercase)
  } else if (base64State.hexFormat === 'prefix') {
    const list = bytes.map(b => '0x' + b.toString(16).padStart(2, '0'))
    base64State.hexText = base64State.uppercase ? list.map(s => s.toUpperCase()).join(', ') : list.join(', ')
  } else {
    base64State.hexText = bytesToHex(bytes, ' ', base64State.uppercase)
  }
}

// ==========================================
// 模式 3：字符串 ↔ 16 进制 (String & Hex)
// ==========================================
const strState = reactive({
  text: 'Toolbox 极速工具箱！',
  encoding: 'utf-8', // 'utf-8' | 'gbk' | 'ascii'
  hexFormat: 'space', // 'space' | 'compact' | 'c-array' | 'go-slice' | 'escape'
  hexOutput: '',
  byteCount: 0,
})

async function convertStrToHex() {
  if (!strState.text) {
    strState.hexOutput = ''
    strState.byteCount = 0
    return
  }

  // 若为 GBK 则请求后端精确处理
  if (strState.encoding === 'gbk') {
    try {
      const res = await run({
        action: 'str-to-hex',
        text: strState.text,
        encoding: 'gbk',
      })
      if (res) {
        formatStringResult(res)
      }
    } catch (e) {
      runner.error = e.message || String(e)
    }
    return
  }

  // 本地 UTF-8 / ASCII 高性能秒级转码
  const bytes = Array.from(new TextEncoder().encode(strState.text))
  strState.byteCount = bytes.length
  renderCustomHex(bytes)
}

function renderCustomHex(bytes) {
  if (strState.hexFormat === 'compact') {
    strState.hexOutput = bytesToHex(bytes, '', true)
  } else if (strState.hexFormat === 'c-array') {
    const arr = bytes.map(b => '0x' + b.toString(16).padStart(2, '0').toUpperCase()).join(', ')
    strState.hexOutput = `const uint8_t data[${bytes.length}] = { ${arr} };`
  } else if (strState.hexFormat === 'go-slice') {
    const arr = bytes.map(b => '0x' + b.toString(16).padStart(2, '0').toUpperCase()).join(', ')
    strState.hexOutput = `[]byte{ ${arr} }`
  } else if (strState.hexFormat === 'escape') {
    strState.hexOutput = bytes.map(b => '\\x' + b.toString(16).padStart(2, '0').toUpperCase()).join('')
  } else {
    strState.hexOutput = bytesToHex(bytes, ' ', true)
  }
}

function formatStringResult(res) {
  strState.byteCount = res.byteCount
  if (strState.hexFormat === 'compact') {
    strState.hexOutput = res.cleanHex
  } else if (strState.hexFormat === 'c-array') {
    strState.hexOutput = res.cArrayHex
  } else if (strState.hexFormat === 'go-slice') {
    strState.hexOutput = res.goByteHex
  } else if (strState.hexFormat === 'escape') {
    strState.hexOutput = res.escapeHex
  } else {
    strState.hexOutput = res.spacedHex
  }
}

async function convertHexToStr() {
  if (!strState.hexOutput) {
    strState.text = ''
    strState.byteCount = 0
    return
  }
  const bytes = parseHexBytes(strState.hexOutput)
  strState.byteCount = bytes.length

  if (strState.encoding === 'gbk') {
    try {
      const res = await run({
        action: 'hex-to-str',
        hex: strState.hexOutput,
        encoding: 'gbk',
      })
      if (res && res.text) {
        strState.text = res.text
      }
    } catch (e) {
      runner.error = e.message || String(e)
    }
    return
  }

  try {
    strState.text = new TextDecoder(strState.encoding === 'ascii' ? 'ascii' : 'utf-8').decode(new Uint8Array(bytes))
  } catch (err) {
    strState.text = '解码失败'
  }
}

watch([() => strState.encoding, () => strState.hexFormat], () => {
  convertStrToHex()
})

// ==========================================
// 模式 4：多进制换算与校验和 (Radix & Checksum)
// ==========================================
const radixState = reactive({
  bin: '1100100',
  oct: '144',
  dec: '100',
  hex: '64',
  checksum8: '64',
  checksum16: '0064',
  lrc: '9C',
  bcc: '64',
  crc16Modbus: '6942',
  crc32: '85B04856',
})

function updateFromDec() {
  try {
    const val = BigInt(radixState.dec.trim() || '0')
    radixState.bin = val.toString(2)
    radixState.oct = val.toString(8)
    radixState.hex = val.toString(16).toUpperCase()
    calculateChecksums()
  } catch {}
}

function updateFromHexRadix() {
  try {
    const clean = radixState.hex.replace(/^0x/i, '').trim() || '0'
    const val = BigInt('0x' + clean)
    radixState.dec = val.toString(10)
    radixState.bin = val.toString(2)
    radixState.oct = val.toString(8)
    calculateChecksums()
  } catch {}
}

function updateFromBin() {
  try {
    const clean = radixState.bin.replace(/^0b/i, '').trim() || '0'
    const val = BigInt('0b' + clean)
    radixState.dec = val.toString(10)
    radixState.oct = val.toString(8)
    radixState.hex = val.toString(16).toUpperCase()
    calculateChecksums()
  } catch {}
}

function updateFromOct() {
  try {
    const clean = radixState.oct.replace(/^0o/i, '').trim() || '0'
    const val = BigInt('0o' + clean)
    radixState.dec = val.toString(10)
    radixState.bin = val.toString(2)
    radixState.hex = val.toString(16).toUpperCase()
    calculateChecksums()
  } catch {}
}

function calculateChecksums() {
  const bytes = parseHexBytes(radixState.hex)
  if (bytes.length === 0) {
    radixState.checksum8 = '00'
    radixState.checksum16 = '0000'
    radixState.lrc = '00'
    radixState.bcc = '00'
    radixState.crc16Modbus = '0000'
    radixState.crc32 = '00000000'
    return
  }

  let sum8 = 0
  let sum16 = 0
  let bcc = 0
  for (let i = 0; i < bytes.length; i++) {
    const b = bytes[i]
    sum8 = (sum8 + b) & 0xff
    sum16 = (sum16 + b) & 0xffff
    bcc ^= b
  }
  const lrc = (((~sum8) + 1) & 0xff)

  // CRC16-Modbus (A001)
  let crc = 0xffff
  for (let i = 0; i < bytes.length; i++) {
    crc ^= bytes[i]
    for (let j = 0; j < 8; j++) {
      if ((crc & 1) !== 0) {
        crc = (crc >>> 1) ^ 0xa001
      } else {
        crc >>>= 1
      }
    }
  }
  const crcLow = crc & 0xff
  const crcHigh = (crc >>> 8) & 0xff

  radixState.checksum8 = sum8.toString(16).padStart(2, '0').toUpperCase()
  radixState.checksum16 = sum16.toString(16).padStart(4, '0').toUpperCase()
  radixState.lrc = lrc.toString(16).padStart(2, '0').toUpperCase()
  radixState.bcc = bcc.toString(16).padStart(2, '0').toUpperCase()
  radixState.crc16Modbus = `${crc.toString(16).padStart(4, '0').toUpperCase()} (低前高后: ${crcLow.toString(16).padStart(2, '0').toUpperCase()} ${crcHigh.toString(16).padStart(2, '0').toUpperCase()})`
}

// 初始化
convertStrToHex()
calculateChecksums()
</script>

<template>
  <ToolLayout :tool="tool" @back="emit('back')" @open-doc="emit('open-doc')">
    <div class="hex-conv-wrapper">
      <!-- 顶部切换 Tab 导航 -->
      <nav class="hex-tabs-nav">
        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'bytes' }"
          @click="activeTab = 'bytes'"
        >
          <span class="tab-icon">🔢</span>
          <span>16 进制与数值 / 大小端</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'base64' }"
          @click="activeTab = 'base64'"
        >
          <span class="tab-icon">📦</span>
          <span>Base64 ↔ Hex / 文本</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'string' }"
          @click="activeTab = 'string'"
        >
          <span class="tab-icon">🔤</span>
          <span>字符串 ↔ 16 进制</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'radix' }"
          @click="activeTab = 'radix'"
        >
          <span class="tab-icon">🧮</span>
          <span>多进制与校验和</span>
        </button>
      </nav>

      <!-- 复制反馈 Toast -->
      <transition name="toast-fade">
        <div v-if="copyToast" class="copy-toast">
          ✓ {{ copyToast }}
        </div>
      </transition>

      <!-- TAB 1: 16 进制与大小端数值 (Bytes & Endian) -->
      <div v-if="activeTab === 'bytes'" class="tab-content">
        <div class="grid-layout">
          <!-- 左侧：Hex 输入与解析 -->
          <div class="panel-card flex-1">
            <div class="card-head">
              <div class="card-title">
                <span class="icon">🔍</span>
                <span>16 进制字节序列输入</span>
              </div>
              <div class="card-actions">
                <div class="segmented-control">
                  <button
                    type="button"
                    class="seg-btn"
                    :class="{ active: bytesState.endian === 'big' }"
                    @click="bytesState.endian = 'big'"
                  >
                    大端 (Big-Endian)
                  </button>
                  <button
                    type="button"
                    class="seg-btn"
                    :class="{ active: bytesState.endian === 'little' }"
                    @click="bytesState.endian = 'little'"
                  >
                    小端 (Little-Endian)
                  </button>
                </div>
                <button type="button" class="btn-tool-action" title="一键翻转大小端序" @click="swapEndian">
                  ⇄ 字节翻转
                </button>
              </div>
            </div>

            <div class="card-body">
              <div class="input-container">
                <textarea
                  v-model="bytesState.hexInput"
                  class="styled-textarea font-mono"
                  rows="3"
                  placeholder="输入 16 进制字符串，如 3F 80 00 00 或 00 00 80 3F、0x12345678、01 02..."
                ></textarea>
                <div class="textarea-meta">
                  <span>有效字节数：<strong>{{ numberView ? numberView.byteCount : 0 }}</strong> 字节</span>
                  <div class="quick-chips">
                    <span class="chip-label">快捷示例:</span>
                    <button type="button" class="chip-btn" @click="setHexExample('float1')">Float 1.0</button>
                    <button type="button" class="chip-btn" @click="setHexExample('int1000')">Int 1000</button>
                    <button type="button" class="chip-btn" @click="setHexExample('lit4')">小端4字节</button>
                    <button type="button" class="chip-btn" @click="setHexExample('neg100')">负数 -100</button>
                    <button type="button" class="chip-btn clear" @click="setHexExample('clear')">清空</button>
                  </div>
                </div>
              </div>

              <!-- 解析结果表格 -->
              <div v-if="numberView" class="table-container">
                <table class="data-table">
                  <thead>
                    <tr>
                      <th style="width: 100px">数据类型</th>
                      <th style="width: 70px">字节</th>
                      <th>数值结果（{{ bytesState.endian === 'big' ? '大端 MSB' : '小端 LSB' }}）</th>
                      <th style="width: 75px">操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-if="numberView.has8">
                      <td><span class="badge type">Int8</span></td>
                      <td>1 字节</td>
                      <td class="font-mono text-val">{{ numberView.int8 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int8, '已复制 Int8')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has8">
                      <td><span class="badge type">UInt8</span></td>
                      <td>1 字节</td>
                      <td class="font-mono text-val">{{ numberView.uint8 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint8, '已复制 UInt8')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has16">
                      <td><span class="badge type">Int16</span></td>
                      <td>2 字节</td>
                      <td class="font-mono text-val">{{ numberView.int16 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int16, '已复制 Int16')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has16">
                      <td><span class="badge type">UInt16</span></td>
                      <td>2 字节</td>
                      <td class="font-mono text-val">{{ numberView.uint16 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint16, '已复制 UInt16')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has32">
                      <td><span class="badge type highlight">Float32</span></td>
                      <td>4 字节</td>
                      <td class="font-mono text-val highlight-val">{{ numberView.float32 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.float32, '已复制 Float32')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has32">
                      <td><span class="badge type">Int32</span></td>
                      <td>4 字节</td>
                      <td class="font-mono text-val">{{ numberView.int32 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int32, '已复制 Int32')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has32">
                      <td><span class="badge type">UInt32</span></td>
                      <td>4 字节</td>
                      <td class="font-mono text-val">{{ numberView.uint32 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint32, '已复制 UInt32')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has64">
                      <td><span class="badge type highlight">Float64</span></td>
                      <td>8 字节</td>
                      <td class="font-mono text-val highlight-val">{{ numberView.float64 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.float64, '已复制 Float64')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has64">
                      <td><span class="badge type">Int64</span></td>
                      <td>8 字节</td>
                      <td class="font-mono text-val">{{ numberView.int64 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.int64, '已复制 Int64')">复制</button>
                      </td>
                    </tr>
                    <tr v-if="numberView.has64">
                      <td><span class="badge type">UInt64</span></td>
                      <td>8 字节</td>
                      <td class="font-mono text-val">{{ numberView.uint64 }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.uint64, '已复制 UInt64')">复制</button>
                      </td>
                    </tr>
                    <tr>
                      <td><span class="badge type">ASCII</span></td>
                      <td>-</td>
                      <td class="font-mono text-val">{{ numberView.textAscii }}</td>
                      <td>
                        <button type="button" class="btn-copy-small" @click="handleCopy(numberView.textAscii, '已复制 ASCII')">复制</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- 右侧：反向转换 数值 -> Hex -->
          <div class="panel-card side-panel">
            <div class="card-head">
              <div class="card-title">
                <span class="icon">🔄</span>
                <span>数值反向转 Hex</span>
              </div>
            </div>

            <div class="card-body">
              <div class="form-row">
                <label>数据类型</label>
                <select v-model="bytesState.numType" class="styled-select">
                  <option value="int8">Int8 (-128 ~ 127)</option>
                  <option value="uint8">UInt8 (0 ~ 255)</option>
                  <option value="int16">Int16 (-32768 ~ 32767)</option>
                  <option value="uint16">UInt16 (0 ~ 65535)</option>
                  <option value="int32">Int32 (32位整型)</option>
                  <option value="uint32">UInt32 (32位无符号)</option>
                  <option value="float32">Float32 (单精度浮点)</option>
                  <option value="int64">Int64 (64位整型)</option>
                  <option value="uint64">UInt64 (64位无符号)</option>
                  <option value="float64">Float64 (双精度浮点)</option>
                </select>
              </div>

              <div class="form-row">
                <label>输入十进制数值</label>
                <input
                  v-model="bytesState.numInput"
                  type="text"
                  class="styled-input font-mono"
                  placeholder="如 1000 或 3.14159..."
                />
              </div>

              <div class="result-box">
                <div class="res-item">
                  <div class="res-head">
                    <span class="res-label">大端 16 进制 (Big-Endian)</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(bytesState.reverseHexResult.hexBig)">复制</button>
                  </div>
                  <div class="res-val font-mono">{{ bytesState.reverseHexResult.hexBig }}</div>
                </div>

                <div class="res-item">
                  <div class="res-head">
                    <span class="res-label">小端 16 进制 (Little-Endian)</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(bytesState.reverseHexResult.hexLit)">复制</button>
                  </div>
                  <div class="res-val font-mono">{{ bytesState.reverseHexResult.hexLit }}</div>
                </div>

                <div class="res-item">
                  <div class="res-head">
                    <span class="res-label">二进制比特 (Binary Bits)</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(bytesState.reverseHexResult.binBig)">复制</button>
                  </div>
                  <div class="res-val font-mono wrap-bin">{{ bytesState.reverseHexResult.binBig }}</div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 2: Base64 ↔ Hex / 文本 -->
      <div v-if="activeTab === 'base64'" class="tab-content">
        <div class="two-col-layout">
          <!-- Base64 区域 -->
          <div class="panel-card">
            <div class="card-head">
              <div class="card-title">
                <span class="icon">📦</span>
                <span>Base64 字符串</span>
              </div>
              <div class="card-actions">
                <label class="checkbox-label">
                  <input v-model="base64State.urlSafe" type="checkbox" @change="updateFromHex" />
                  URL-Safe (使用 - _)
                </label>
                <button type="button" class="btn-copy-small" @click="handleCopy(base64State.base64Text, '已复制 Base64')">复制</button>
              </div>
            </div>
            <div class="card-body">
              <textarea
                v-model="base64State.base64Text"
                class="styled-textarea font-mono"
                rows="6"
                placeholder="在此输入或粘贴 Base64 字符串..."
                @input="updateFromBase64"
              ></textarea>
            </div>
          </div>

          <!-- 16 进制 Hex 区域 -->
          <div class="panel-card">
            <div class="card-head">
              <div class="card-title">
                <span class="icon">🔢</span>
                <span>16 进制 Hex 字节</span>
              </div>
              <div class="card-actions">
                <select v-model="base64State.hexFormat" class="styled-select-small" @change="updateFromBase64">
                  <option value="space">空格分隔 (AA BB)</option>
                  <option value="compact">紧凑连续 (AABB)</option>
                  <option value="prefix">0x 前缀 (0xAA, 0xBB)</option>
                </select>
                <label class="checkbox-label">
                  <input v-model="base64State.uppercase" type="checkbox" @change="updateFromBase64" />
                  大写
                </label>
                <button type="button" class="btn-copy-small" @click="handleCopy(base64State.hexText, '已复制 Hex')">复制</button>
              </div>
            </div>
            <div class="card-body">
              <textarea
                v-model="base64State.hexText"
                class="styled-textarea font-mono"
                rows="6"
                placeholder="在此输入或查看 16 进制字节序列..."
                @input="updateFromHex"
              ></textarea>
            </div>
          </div>
        </div>

        <!-- 还原文本预览卡片 -->
        <div class="panel-card" style="margin-top: 14px">
          <div class="card-head">
            <div class="card-title">
              <span class="icon">📄</span>
              <span>还原纯文本 (UTF-8)</span>
            </div>
            <div class="card-actions">
              <button type="button" class="btn-copy-small" @click="handleCopy(base64State.plainText, '已复制文本')">复制文本</button>
            </div>
          </div>
          <div class="card-body">
            <textarea
              v-model="base64State.plainText"
              class="styled-textarea font-mono"
              rows="3"
              placeholder="修改此处文本可实时生成 Base64 与 16 进制..."
              @input="updateFromPlainText"
            ></textarea>
          </div>
        </div>
      </div>

      <!-- TAB 3: 字符串 ↔ 16 进制 -->
      <div v-if="activeTab === 'string'" class="tab-content">
        <div class="panel-card">
          <div class="card-head">
            <div class="card-title">
              <span class="icon">⚙️</span>
              <span>编码与格式配置</span>
            </div>
            <div class="card-actions">
              <div class="filter-group">
                <span class="f-label">文本编码:</span>
                <select v-model="strState.encoding" class="styled-select-small">
                  <option value="utf-8">UTF-8 (推荐通用)</option>
                  <option value="gbk">GBK / GB2312 (中文协议)</option>
                  <option value="ascii">ASCII (纯英文)</option>
                </select>
              </div>

              <div class="filter-group">
                <span class="f-label">Hex 表现形式:</span>
                <select v-model="strState.hexFormat" class="styled-select-small">
                  <option value="space">空格分隔 (AA BB CC)</option>
                  <option value="compact">无空格连续 (AABBCC)</option>
                  <option value="c-array">C 语言数组 const uint8_t[]</option>
                  <option value="go-slice">Go 语言切片 []byte{...}</option>
                  <option value="escape">转义序列 (\xAA\xBB)</option>
                </select>
              </div>
            </div>
          </div>

          <div class="card-body">
            <div class="two-col-layout">
              <div class="field-block">
                <div class="field-header">
                  <span>纯文本字符串 (输入实时转 Hex)</span>
                  <button type="button" class="btn-copy-small" @click="handleCopy(strState.text)">复制</button>
                </div>
                <textarea
                  v-model="strState.text"
                  class="styled-textarea font-mono"
                  rows="9"
                  placeholder="在此输入文本字符串..."
                  @input="convertStrToHex"
                ></textarea>
              </div>

              <div class="field-block">
                <div class="field-header">
                  <span>16 进制表示 (字节数: {{ strState.byteCount }})</span>
                  <button type="button" class="btn-copy-small" @click="handleCopy(strState.hexOutput)">复制 Hex</button>
                </div>
                <textarea
                  v-model="strState.hexOutput"
                  class="styled-textarea font-mono"
                  rows="9"
                  placeholder="在此输入 16 进制字符串（支持双向还原文本）..."
                  @input="convertHexToStr"
                ></textarea>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 4: 多进制换算与校验和 -->
      <div v-if="activeTab === 'radix'" class="tab-content">
        <div class="grid-layout">
          <!-- 多进制联动转换卡片 -->
          <div class="panel-card flex-1">
            <div class="card-head">
              <div class="card-title">
                <span class="icon">🧮</span>
                <span>2 / 8 / 10 / 16 进制联动转换</span>
              </div>
            </div>

            <div class="card-body">
              <div class="radix-field-row">
                <div class="radix-label"><span class="badge base">2 进制</span> BIN</div>
                <div class="radix-input-wrapper">
                  <input
                    v-model="radixState.bin"
                    type="text"
                    class="styled-input font-mono"
                    placeholder="如 1100100"
                    @input="updateFromBin"
                  />
                  <button type="button" class="btn-copy-small" @click="handleCopy(radixState.bin)">复制</button>
                </div>
              </div>

              <div class="radix-field-row">
                <div class="radix-label"><span class="badge base">8 进制</span> OCT</div>
                <div class="radix-input-wrapper">
                  <input
                    v-model="radixState.oct"
                    type="text"
                    class="styled-input font-mono"
                    placeholder="如 144"
                    @input="updateFromOct"
                  />
                  <button type="button" class="btn-copy-small" @click="handleCopy(radixState.oct)">复制</button>
                </div>
              </div>

              <div class="radix-field-row">
                <div class="radix-label"><span class="badge base highlight">10 进制</span> DEC</div>
                <div class="radix-input-wrapper">
                  <input
                    v-model="radixState.dec"
                    type="text"
                    class="styled-input font-mono highlight-border"
                    placeholder="如 100"
                    @input="updateFromDec"
                  />
                  <button type="button" class="btn-copy-small" @click="handleCopy(radixState.dec)">复制</button>
                </div>
              </div>

              <div class="radix-field-row">
                <div class="radix-label"><span class="badge base highlight">16 进制</span> HEX</div>
                <div class="radix-input-wrapper">
                  <input
                    v-model="radixState.hex"
                    type="text"
                    class="styled-input font-mono highlight-border"
                    placeholder="如 64"
                    @input="updateFromHexRadix"
                  />
                  <button type="button" class="btn-copy-small" @click="handleCopy(radixState.hex)">复制</button>
                </div>
              </div>
            </div>
          </div>

          <!-- 通信协议校验和计算卡片 -->
          <div class="panel-card side-panel">
            <div class="card-head">
              <div class="card-title">
                <span class="icon">🛡️</span>
                <span>协议校验和计算 (基于当前 Hex)</span>
              </div>
            </div>

            <div class="card-body">
              <div class="checksum-grid">
                <div class="ck-item">
                  <div class="ck-name">8位累加和 (Checksum 8)</div>
                  <div class="ck-val-row">
                    <span class="ck-val font-mono">{{ radixState.checksum8 }}</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(radixState.checksum8)">复制</button>
                  </div>
                </div>

                <div class="ck-item">
                  <div class="ck-name">16位累加和 (Checksum 16)</div>
                  <div class="ck-val-row">
                    <span class="ck-val font-mono">{{ radixState.checksum16 }}</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(radixState.checksum16)">复制</button>
                  </div>
                </div>

                <div class="ck-item">
                  <div class="ck-name">LRC 校验 (Modbus ASCII)</div>
                  <div class="ck-val-row">
                    <span class="ck-val font-mono">{{ radixState.lrc }}</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(radixState.lrc)">复制</button>
                  </div>
                </div>

                <div class="ck-item">
                  <div class="ck-name">BCC 异或校验 (XOR Sum)</div>
                  <div class="ck-val-row">
                    <span class="ck-val font-mono">{{ radixState.bcc }}</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(radixState.bcc)">复制</button>
                  </div>
                </div>

                <div class="ck-item span-2">
                  <div class="ck-name">CRC16-Modbus (高低字节大小端)</div>
                  <div class="ck-val-row">
                    <span class="ck-val font-mono highlight-text">{{ radixState.crc16Modbus }}</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(radixState.crc16Modbus)">复制</button>
                  </div>
                </div>

                <div class="ck-item span-2">
                  <div class="ck-name">CRC32 (IEEE 802.3)</div>
                  <div class="ck-val-row">
                    <span class="ck-val font-mono">{{ radixState.crc32 }}</span>
                    <button type="button" class="btn-copy-small" @click="handleCopy(radixState.crc32)">复制</button>
                  </div>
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
.hex-conv-wrapper {
  display: flex;
  flex-direction: column;
  gap: 14px;
  width: 100%;
  max-width: 1200px;
  margin: 0 auto;
  padding: 4px;
}

/* 顶部标签栏 */
.hex-tabs-nav {
  display: flex;
  gap: 8px;
  border-bottom: 1px solid var(--border);
  padding-bottom: 8px;
  overflow-x: auto;
}

.hex-tab-btn {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 500;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.2s ease;
  white-space: nowrap;
}

.hex-tab-btn:hover {
  background: var(--btn-active-bg, rgba(255, 255, 255, 0.05));
  color: var(--text);
}

.hex-tab-btn.active {
  background: var(--btn-active-bg, rgba(56, 189, 248, 0.15));
  border-color: var(--accent);
  color: var(--accent);
  font-weight: 600;
}

.tab-icon {
  font-size: 15px;
}

/* 布局网格 */
.tab-content {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.grid-layout {
  display: flex;
  gap: 14px;
  align-items: flex-start;
}

.flex-1 {
  flex: 1;
  min-width: 0;
}

.side-panel {
  width: 380px;
  flex-shrink: 0;
}

.two-col-layout {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

/* 卡片样式 */
.panel-card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  background: var(--bg-header, rgba(255, 255, 255, 0.02));
  border-bottom: 1px solid var(--border);
}

.card-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text);
}

.card-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.card-body {
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

/* 分段控制器 */
.segmented-control {
  display: inline-flex;
  background: var(--code-bg, rgba(0, 0, 0, 0.2));
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
}

.seg-btn {
  padding: 3px 10px;
  font-size: 12px;
  font-weight: 500;
  border: none;
  background: transparent;
  color: var(--text-dim);
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.seg-btn.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
}

/* 输入框通用 */
.styled-textarea {
  width: 100%;
  padding: 10px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--hex-bg, #090d14);
  color: var(--code-color, #4ade80);
  font-size: 13px;
  line-height: 1.5;
  box-sizing: border-box;
  resize: vertical;
  outline: none;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.styled-textarea:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.2);
}

.styled-input {
  width: 100%;
  height: 32px;
  padding: 0 10px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-input, #16202e);
  color: var(--text);
  font-size: 13px;
  outline: none;
  box-sizing: border-box;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.styled-input:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.2);
}

.styled-select, .styled-select-small {
  height: 32px;
  padding: 0 8px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-input, #16202e);
  color: var(--text);
  font-size: 12.5px;
  outline: none;
}

.styled-select-small {
  height: 26px;
  font-size: 12px;
}

.font-mono {
  font-family: Consolas, Monaco, "Courier New", monospace;
}

/* 元数据与芯片提示 */
.textarea-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 6px;
  font-size: 12px;
  color: var(--text-dim);
}

.quick-chips {
  display: flex;
  align-items: center;
  gap: 5px;
}

.chip-label {
  font-size: 11.5px;
}

.chip-btn {
  padding: 1px 7px;
  border-radius: 3px;
  border: 1px solid var(--border);
  background: var(--btn-active-bg, transparent);
  color: var(--text);
  font-size: 11.5px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.chip-btn:hover {
  background: var(--accent);
  color: #fff;
  border-color: var(--accent);
}

.chip-btn.clear {
  color: #ef4444;
}
.chip-btn.clear:hover {
  background: #ef4444;
  color: #fff;
}

/* 操作按钮 */
.btn-tool-action {
  padding: 3px 10px;
  font-size: 12px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--accent);
  cursor: pointer;
  transition: all 0.2s ease;
}

.btn-tool-action:hover {
  background: rgba(56, 189, 248, 0.15);
  border-color: var(--accent);
}

.btn-copy-small {
  padding: 2px 8px;
  font-size: 11.5px;
  border-radius: 3px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--accent);
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
}

.btn-copy-small:hover {
  background: rgba(56, 189, 248, 0.15);
  border-color: var(--accent);
}

/* 数据解析表格 */
.table-container {
  overflow-x: auto;
  border: 1px solid var(--border);
  border-radius: 6px;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12.5px;
  text-align: left;
}

.data-table th, .data-table td {
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
}

.data-table th {
  background: var(--bg-header, rgba(255, 255, 255, 0.03));
  font-weight: 600;
  color: var(--text-dim);
}

.data-table tr:last-child td {
  border-bottom: none;
}

.data-table tr:hover {
  background: rgba(255, 255, 255, 0.02);
}

.badge {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 11px;
  font-weight: 600;
  background: var(--code-bg, rgba(255, 255, 255, 0.1));
  color: var(--text);
}

.badge.type.highlight {
  background: rgba(56, 189, 248, 0.2);
  color: var(--accent);
}

.badge.base {
  min-width: 52px;
  text-align: center;
}

.text-val {
  color: var(--text);
  font-size: 13px;
}

.highlight-val {
  color: var(--accent);
  font-weight: 600;
}

/* 反向转换框 */
.form-row {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12.5px;
  color: var(--text-dim);
}

.result-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 6px;
  padding-top: 10px;
  border-top: 1px dashed var(--border);
}

.res-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.res-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.res-label {
  font-size: 12px;
  color: var(--text-dim);
}

.res-val {
  font-size: 12.5px;
  padding: 6px 10px;
  background: var(--hex-bg, rgba(0, 0, 0, 0.2));
  color: var(--code-color, #4ade80);
  border-radius: 4px;
  border: 1px solid var(--border);
  word-break: break-all;
}

.wrap-bin {
  font-size: 11.5px;
  letter-spacing: 0.5px;
}

/* Checkbox */
.checkbox-label {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  color: var(--text-dim);
  cursor: pointer;
}

/* 多进制输入 */
.radix-field-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.radix-label {
  width: 90px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
}

.radix-input-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.highlight-border {
  border-color: rgba(56, 189, 248, 0.4);
}

/* 校验和网格 */
.checksum-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.ck-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 8px 10px;
  background: var(--hex-bg, rgba(0, 0, 0, 0.2));
  border: 1px solid var(--border);
  border-radius: 6px;
}

.ck-item.span-2 {
  grid-column: span 2;
}

.ck-name {
  font-size: 11.5px;
  color: var(--text-dim);
}

.ck-val-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.ck-val {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}

.highlight-text {
  color: var(--accent);
}

/* 字符串 Hex 双栏 */
.field-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-dim);
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.f-label {
  font-size: 12px;
  color: var(--text-dim);
}

/* 复制 Toast */
.copy-toast {
  position: fixed;
  top: 70px;
  right: 28px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}

/* 浅色模式专属微调 */
:global(html[data-theme="light"]) .styled-textarea {
  background: #f8fafc;
  color: #047857;
  border-color: rgba(15, 23, 42, 0.15);
}

:global(html[data-theme="light"]) .res-val,
:global(html[data-theme="light"]) .ck-item {
  background: #f8fafc;
  border-color: rgba(15, 23, 42, 0.12);
}

:global(html[data-theme="light"]) .res-val {
  color: #047857;
}

:global(html[data-theme="light"]) .data-table tr:hover {
  background: rgba(15, 23, 42, 0.02);
}
</style>
