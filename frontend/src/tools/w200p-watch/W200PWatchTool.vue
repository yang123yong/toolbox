<script setup>
import { reactive, onUnmounted } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { ClipboardSetText } from '@wailsjs/runtime/runtime'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const TABS = [
  { key: 'parse', label: '报文解析' },
  { key: 'build', label: '报文构建/下发' },
]

// 预设示例报文 (已全部校准校验和)
const SAMPLES = [
  { label: '0xF9 电量计步', hex: 'bdf9010300006400009404000028f2cd5f03' },
  { label: 'Base64 编码报文', hex: 'vfkBAwAAZAAAlAQAACjyzV8D' },
  { label: '0x02 跌落报警', hex: 'bd02004028f2cd5fba' },
  { label: '0xB5 SOS报警', hex: 'bdb50128f2cd5f46' },
  { label: '0x03 GPS定位', hex: 'bd0322fb20cb827a5c4021ea3e00a99536404e4541cf084e5f4a' },
  { label: '0xD6 蓝牙LBE', hex: 'bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1' },
  { label: '0x32 健康体征', hex: 'bd32745153624b016d01040400000464049ed36196' },
  { label: '0xFF 时间校准', hex: 'FF1007E409020B1B28FF' },
  { label: '0x28 文字下发', hex: 'bd2803030000000b68656c6c6f2c776f726c64a1' },
  { label: '连续并包多帧', hex: 'bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1bdf9010000006400002800000019a9cf61ca' },
]

const MSG_OPTIONS = [
  { value: 'F9', label: '0xF9 电量与计步上传 (上行)' },
  { value: '02', label: '0x02 报警数据上传 (上行)' },
  { value: 'B5', label: '0xB5 SOS 紧急报警 (上行)' },
  { value: '03', label: '0x03 GPS 位置上传 (上行)' },
  { value: '32', label: '0x32 健康数据上传 (上行)' },
  { value: 'C3', label: '0xC3 充电状态上传 (上行)' },
  { value: 'FF', label: '0xFF 服务器时间同步回复 (下行)' },
  { value: '28', label: '0x28 文字消息下发 (下行)' },
  { value: 'CE', label: '0xCE 综合设置指令 (下行)' },
]

const state = reactive({
  tab: 'parse',
  loading: false,
  error: '',
  copiedKey: '',

  // 解析模式
  parseInput: 'bdf9010300006400009404000028f2cd5f03',
  parsedPackets: null,

  // 构建模式
  build: {
    msgType: 'F9',
    // F9 电量计步
    batType: 1,
    batVolt: 3,
    signalType: 0,
    signalStrength: 100,
    otherType: 0,
    stepNum: 1172,
    timestamp: 0,
    // 02 报警
    warnBitfield: 16384, // 跌落
    // 03 GPS
    lon: 113.914233,
    lat: 22.58461,
    northSouth: 'N',
    eastWest: 'E',
    gpsStatus: 'A',
    // 32 健康
    bpHigh: 116,
    bpLow: 81,
    hrs: 83,
    spo2: 98,
    wristTemp: 33.1,
    bodyTemp: 36.5,
    healthBat: 4,
    healthSig: 100,
    // C3 充电
    chargeStatus: 0,
    // FF 时间同步
    calibTime: '2026-09-15 17:20:00',
    // 28 文字
    seqId: 3,
    textContent: 'hello,world',
    // CE 综合
    ceType: 2,
    ceValid: 0,
    ceBody: '0300000500',
  },
  builtResult: null,
})

const { state: runner, run } = useToolRunner('w200p-watch')

let copyTimer = null
async function copyText(text, key = 'default') {
  if (!text) return
  try {
    await ClipboardSetText(text)
    state.copiedKey = key
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      state.copiedKey = ''
    }, 1800)
  } catch (e) {
    state.error = '复制失败：' + String(e)
  }
}

onUnmounted(() => {
  if (copyTimer) clearTimeout(copyTimer)
})

async function call(action, params = {}) {
  state.loading = true
  state.error = ''
  state.copiedKey = ''

  const result = await run({ action, ...params }, action === 'parse' ? '解析完成' : '构建完成')
  if (runner.error) {
    state.error = runner.error
  }
  state.loading = false
  return result
}

const doParse = async () => {
  state.parsedPackets = await call('parse', { hex: state.parseInput })
}

const doBuild = async () => {
  state.builtResult = await call('build', { build: { ...state.build } })
}

function fillSample(hex) {
  state.parseInput = hex
  doParse()
}

function resetParse() {
  state.parseInput = ''
  state.parsedPackets = null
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
    <template #toolbar>
      <button
        v-for="t in TABS"
        :key="t.key"
        type="button"
        class="tab"
        :class="{ active: state.tab === t.key }"
        @click="state.tab = t.key"
      >
        {{ t.label }}
      </button>
    </template>

    <p v-if="state.error" class="tip tip-error">{{ state.error }}</p>

    <!-- 1. 报文解析面板 -->
    <div v-if="state.tab === 'parse'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="doParse">解析报文</button>
        <button class="ghost" type="button" @click="resetParse">清空</button>
      </div>

      <div class="sample-bar">
        <span class="sample-label">填入预设示例：</span>
        <button
          v-for="(sample, idx) in SAMPLES"
          :key="idx"
          type="button"
          class="ghost sample-btn"
          @click="fillSample(sample.hex)"
        >
          {{ sample.label }}
        </button>
      </div>

      <label class="tool-field compact">
        <span>Hex 原始报文 (支持多帧连续粘贴，以 BD 或 FF 开头，小端序)</span>
        <textarea
          v-model="state.parseInput"
          placeholder="例如：bdf9010300006400009404000028f2cd5f2a"
          spellcheck="false"
          rows="3"
        ></textarea>
      </label>

      <!-- 解析结果呈现 -->
      <template v-if="state.parsedPackets && state.parsedPackets.length">
        <div v-for="(pkt, idx) in state.parsedPackets" :key="idx" class="pkt-card">
          <div class="pkt-header">
            <span class="pkt-title">
              帧 #{{ idx + 1 }} : {{ pkt.msgName }} (MSGID = 0x{{ pkt.msgId }})
            </span>
            <span class="badge" :class="pkt.checkValid ? 'badge-ok' : 'badge-error'">
              {{ pkt.checkValid ? '校验和正确' : '校验和错误' }}
            </span>
            <span class="badge dir-badge">{{ pkt.direction }}</span>
          </div>

          <p v-if="pkt.errorMsg" class="tip tip-error">{{ pkt.errorMsg }}</p>

          <template v-else>
            <div class="kv-grid">
              <div class="kv-item">
                <span class="kv-label">包头 Header</span>
                <span class="kv-value mono">{{ pkt.header }}</span>
              </div>
              <div class="kv-item">
                <span class="kv-label">MsgID</span>
                <span class="kv-value mono">0x{{ pkt.msgId }}</span>
              </div>
              <div class="kv-item">
                <span class="kv-label">校验码 Checksum</span>
                <span class="kv-value mono">
                  0x{{ pkt.checksumHex }} (计算值: 0x{{ pkt.calculatedCheck }})
                </span>
              </div>
              <div class="kv-item">
                <span class="kv-label">Payload 长度</span>
                <span class="kv-value mono">{{ pkt.payloadHex.length / 2 }} 字节</span>
              </div>
            </div>

            <!-- 字段列表 -->
            <div class="sub-title">有效负载 (Payload) 拆解表</div>
            <div class="table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th style="width: 140px">字段名</th>
                    <th style="width: 160px">标识名称</th>
                    <th>解析后数值</th>
                    <th style="width: 140px">Raw Hex</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="f in pkt.parsedFields" :key="f.key">
                    <td class="mono">{{ f.key }}</td>
                    <td>{{ f.label }}</td>
                    <td class="mono val-cell">{{ f.value }}</td>
                    <td class="mono hex-cell">{{ f.rawBytes }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Hex 原始文本与复制 -->
            <div class="sub-title block-head">
              <span>原始 Hex 报文</span>
              <button
                class="ghost small"
                type="button"
                @click="copyText(pkt.rawHex, 'rawHex_' + idx)"
              >
                {{ state.copiedKey === 'rawHex_' + idx ? '已复制' : '复制 Hex' }}
              </button>
            </div>
            <pre class="mono-box">{{ pkt.rawHex }}</pre>
          </template>
        </div>
      </template>
    </div>

    <!-- 2. 报文构建面板 -->
    <div v-if="state.tab === 'build'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="doBuild">构建 Hex 报文</button>
      </div>

      <div class="form-grid">
        <label class="full">
          <span>选择指令类型 (MsgID)</span>
          <select v-model="state.build.msgType">
            <option v-for="opt in MSG_OPTIONS" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>
        </label>

        <!-- F9 电量计步 -->
        <template v-if="state.build.msgType === 'F9'">
          <label>
            <span>电量类型 (batType)</span>
            <select v-model.number="state.build.batType">
              <option :value="0">0: 4级制</option>
              <option :value="1">1: 5级制</option>
              <option :value="2">2: 百分比</option>
              <option :value="3">3: 电压值</option>
            </select>
          </label>
          <label>
            <span>电量数值 (batVolt)</span>
            <input v-model.number="state.build.batVolt" type="number" />
          </label>
          <label>
            <span>信号类型 (signalType)</span>
            <select v-model.number="state.build.signalType">
              <option :value="0">0: 百分比</option>
              <option :value="1">1: 5级制</option>
              <option :value="2">2: CSQ值</option>
            </select>
          </label>
          <label>
            <span>信号强度 (signalStrength)</span>
            <input v-model.number="state.build.signalStrength" type="number" />
          </label>
          <label>
            <span>扩展/计步类型 (otherType)</span>
            <select v-model.number="state.build.otherType">
              <option :value="0">0: 全量记步</option>
              <option :value="1">1: 增量记步</option>
              <option :value="2">2: 震动</option>
            </select>
          </label>
          <label>
            <span>计步步数 (stepNum)</span>
            <input v-model.number="state.build.stepNum" type="number" />
          </label>
        </template>

        <!-- 02 报警 -->
        <template v-if="state.build.msgType === '02'">
          <label class="full">
            <span>报警掩码值 (Warn Bitfield)</span>
            <select v-model.number="state.build.warnBitfield">
              <option :value="16384">16384 (0x4000) - 跌落报警</option>
              <option :value="256">256 (0x0100) - 设备佩戴</option>
              <option :value="128">128 (0x0080) - SOS 取消</option>
              <option :value="16">16 (0x0010) - 摘掉设备 (脱落)</option>
              <option :value="4">4 (0x0004) - 关机</option>
              <option :value="2">2 (0x0002) - SOS 报警</option>
              <option :value="1">1 (0x0001) - 低电量</option>
            </select>
          </label>
        </template>

        <!-- 03 GPS -->
        <template v-if="state.build.msgType === '03'">
          <label>
            <span>经度 (Longitude double)</span>
            <input v-model.number="state.build.lon" type="number" step="0.000001" />
          </label>
          <label>
            <span>纬度 (Latitude double)</span>
            <input v-model.number="state.build.lat" type="number" step="0.000001" />
          </label>
          <label>
            <span>南北纬</span>
            <select v-model="state.build.northSouth">
              <option value="N">N (北纬)</option>
              <option value="S">S (南纬)</option>
            </select>
          </label>
          <label>
            <span>东西经</span>
            <select v-model="state.build.eastWest">
              <option value="E">E (东经)</option>
              <option value="W">W (西经)</option>
            </select>
          </label>
          <label>
            <span>定位状态</span>
            <select v-model="state.build.gpsStatus">
              <option value="A">A (有效定位)</option>
              <option value="V">V (无效定位)</option>
            </select>
          </label>
        </template>

        <!-- 32 健康数据 -->
        <template v-if="state.build.msgType === '32'">
          <label>
            <span>收缩压 (高压)</span>
            <input v-model.number="state.build.bpHigh" type="number" />
          </label>
          <label>
            <span>舒张压 (低压)</span>
            <input v-model.number="state.build.bpLow" type="number" />
          </label>
          <label>
            <span>心率 (bpm)</span>
            <input v-model.number="state.build.hrs" type="number" />
          </label>
          <label>
            <span>血氧 (SpO2 %)</span>
            <input v-model.number="state.build.spo2" type="number" />
          </label>
          <label>
            <span>腕温 (℃)</span>
            <input v-model.number="state.build.wristTemp" type="number" step="0.1" />
          </label>
          <label>
            <span>体温 (℃)</span>
            <input v-model.number="state.build.bodyTemp" type="number" step="0.1" />
          </label>
          <label>
            <span>计步步数</span>
            <input v-model.number="state.build.stepNum" type="number" />
          </label>
          <label>
            <span>电量级别</span>
            <input v-model.number="state.build.healthBat" type="number" />
          </label>
          <label>
            <span>信号强度 (%)</span>
            <input v-model.number="state.build.healthSig" type="number" />
          </label>
        </template>

        <!-- C3 充电状态 -->
        <template v-if="state.build.msgType === 'C3'">
          <label class="full">
            <span>充电状态 (chargeStatus)</span>
            <select v-model.number="state.build.chargeStatus">
              <option :value="0">0: 开始充电</option>
              <option :value="1">1: 结束充电</option>
              <option :value="2">2: 已充满</option>
            </select>
          </label>
        </template>

        <!-- FF 时间同步下发 -->
        <template v-if="state.build.msgType === 'FF'">
          <label class="full">
            <span>下发校准时间 (YYYY-MM-DD HH:mm:ss)</span>
            <input v-model="state.build.calibTime" placeholder="例如: 2026-09-15 17:20:00" />
          </label>
        </template>

        <!-- 28 文字消息下发 -->
        <template v-if="state.build.msgType === '28'">
          <label>
            <span>序列号 SeqID (u32)</span>
            <input v-model.number="state.build.seqId" type="number" />
          </label>
          <label class="full">
            <span>文本内容 (自动转 GB2312 编码下发)</span>
            <input v-model="state.build.textContent" placeholder="输入要下发给手环的文本消息" />
          </label>
        </template>

        <!-- CE 综合设置 -->
        <template v-if="state.build.msgType === 'CE'">
          <label>
            <span>设置功能类型 (ceType)</span>
            <select v-model.number="state.build.ceType">
              <option :value="1">1: 定位功能</option>
              <option :value="2">2: 健康采样</option>
              <option :value="7">7: 跌落报警开关</option>
            </select>
          </label>
          <label>
            <span>有效性 (ceValid)</span>
            <select v-model.number="state.build.ceValid">
              <option :value="0">0: 一直有效</option>
              <option :value="1">1: 此次生效</option>
              <option :value="2">2: 关闭</option>
            </select>
          </label>
          <label class="full">
            <span>扩展 Hex 正文 (ceBody)</span>
            <input v-model="state.build.ceBody" placeholder="例如: 0300000500" />
          </label>
        </template>

        <label v-if="state.build.msgType !== 'FF'" class="full">
          <span>自定义 UTC 时间戳 (填 0 表示取当前时间)</span>
          <input v-model.number="state.build.timestamp" type="number" />
        </label>
      </div>

      <!-- 构建结果展示 -->
      <template v-if="state.builtResult">
        <div class="kv-grid" style="margin-top: 16px">
          <div class="kv-item">
            <span class="kv-label">指令名称</span>
            <span class="kv-value">{{ state.builtResult.msgName }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">MsgID</span>
            <span class="kv-value mono">0x{{ state.builtResult.msgId }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">校验和 (Checksum)</span>
            <span class="kv-value mono">0x{{ state.builtResult.checksumHex }}</span>
          </div>
        </div>

        <div class="sub-title block-head">
          <span>生成的连贯 Hex 报文</span>
          <button class="ghost small" type="button" @click="copyText(state.builtResult.hexRaw, 'builtRaw')">
            {{ state.copiedKey === 'builtRaw' ? '已复制' : '复制' }}
          </button>
        </div>
        <pre class="mono-box">{{ state.builtResult.hexRaw }}</pre>

        <div class="sub-title block-head">
          <span>带空格格式化 Hex 报文</span>
          <button
            class="ghost small"
            type="button"
            @click="copyText(state.builtResult.hexFormatted, 'builtFmt')"
          >
            {{ state.copiedKey === 'builtFmt' ? '已复制' : '复制' }}
          </button>
        </div>
        <pre class="mono-box">{{ state.builtResult.hexFormatted }}</pre>

        <div class="sub-title block-head">
          <span>生成的 Base64 编码报文</span>
          <button
            class="ghost small"
            type="button"
            @click="copyText(state.builtResult.base64, 'builtB64')"
          >
            {{ state.copiedKey === 'builtB64' ? '已复制' : '复制 Base64' }}
          </button>
        </div>
        <pre class="mono-box">{{ state.builtResult.base64 }}</pre>
      </template>
    </div>
  </ToolLayout>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sample-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  background: var(--bg-elevated);
  padding: 8px 12px;
  border-radius: 6px;
  border: 1px solid var(--border);
}

.sample-label {
  font-size: 13px;
  color: var(--text-dim);
}

.sample-btn {
  font-size: 12px;
  padding: 3px 8px;
}

.pkt-card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.pkt-header {
  display: flex;
  align-items: center;
  gap: 12px;
}

.pkt-title {
  font-weight: 600;
  font-size: 15px;
  color: var(--accent);
}

.dir-badge {
  background: rgba(90, 169, 255, 0.15);
  color: var(--accent);
  border: 1px solid rgba(90, 169, 255, 0.3);
}

.sub-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
  margin-top: 8px;
}

.block-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 16px;
}

.form-grid label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--text);
  font-weight: 500;
}

.form-grid label.full {
  grid-column: 1 / -1;
}

.form-grid input,
.form-grid select {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 8px 12px;
  color: var(--text);
  font-size: 14px;
  outline: none;
  transition: border-color 0.2s;
}

.form-grid select option {
  background-color: var(--bg-panel);
  color: var(--text);
}

.form-grid input:focus,
.form-grid select:focus {
  border-color: var(--accent);
}

.val-cell {
  color: var(--accent);
}

.hex-cell {
  color: #a855f7;
}

.mono-box {
  background: var(--bg-input);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 10px 14px;
  font-family: monospace;
  font-size: 13px;
  color: var(--text);
  word-break: break-all;
  white-space: pre-wrap;
  margin: 0;
}

:global(html[data-theme="light"]) .form-grid label {
  color: #090d16 !important;
}

:global(html[data-theme="light"]) .form-grid input,
:global(html[data-theme="light"]) .form-grid select {
  background: #ffffff !important;
  color: #090d16 !important;
  border-color: rgba(15, 23, 42, 0.18) !important;
}

:global(html[data-theme="light"]) .form-grid select option {
  background-color: #ffffff !important;
  color: #090d16 !important;
}

:global(html[data-theme="light"]) .mono-box {
  background: #ffffff !important;
  color: #090d16 !important;
  border-color: rgba(15, 23, 42, 0.14) !important;
}

:global(html[data-theme="light"]) .sample-bar {
  background: #f8fafc !important;
  border-color: rgba(15, 23, 42, 0.12) !important;
}

:global(html[data-theme="light"]) .sample-label {
  color: #475569 !important;
}

:global(html[data-theme="light"]) .pkt-card {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.12) !important;
}

:global(html[data-theme="light"]) .sub-title {
  color: #090d16 !important;
}

:global(html[data-theme="light"]) .dir-badge {
  background: rgba(29, 78, 216, 0.1) !important;
  color: #1d4ed8 !important;
  border-color: rgba(29, 78, 216, 0.25) !important;
}

:global(html[data-theme="light"]) .hex-cell {
  color: #7e22ce !important;
}
</style>
