<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const { showToast } = useToast()

const activeTab = ref('parse') // 'parse' | 'build' | 'crc'

// ==================== 1. 解析模块 ====================
const parseProtocol = ref('rtu')
const rawHexInput = ref('01 03 04 01 02 03 04 5B 32')
const parsing = ref(false)
const parseResult = ref(null)
const parseError = ref('')

async function doParse() {
  const hex = rawHexInput.value.trim()
  if (!hex) {
    parseResult.value = null
    parseError.value = ''
    return
  }
  parsing.value = true
  parseError.value = ''
  try {
    const payload = JSON.stringify({
      action: 'parse',
      rawHex: hex,
      protocol: parseProtocol.value,
    })
    const res = await RunTool('modbus-debugger', payload)
    parseResult.value = res
  } catch (err) {
    parseError.value = err?.message || String(err)
    parseResult.value = null
  } finally {
    parsing.value = false
  }
}

watch([parseProtocol, rawHexInput], () => {
  doParse()
})

function loadSample(type) {
  if (type === 'read-req') {
    parseProtocol.value = 'rtu'
    rawHexInput.value = '01 03 00 00 00 02 C4 0B'
  } else if (type === 'read-resp') {
    parseProtocol.value = 'rtu'
    rawHexInput.value = '01 03 04 01 02 03 04 5B 32'
  } else if (type === 'exception') {
    parseProtocol.value = 'rtu'
    rawHexInput.value = '01 83 02 C0 F1'
  } else if (type === 'tcp-req') {
    parseProtocol.value = 'tcp'
    rawHexInput.value = '00 01 00 00 00 06 01 03 00 00 00 0A'
  }
  showToast('已载入测试示例')
}

// ==================== 2. 组包模块 ====================
const buildProtocol = ref('rtu')
const buildSlaveId = ref(1)
const buildFuncCode = ref(3)
const buildStartAddr = ref(0)
const buildCount = ref(2)
const buildWriteValues = ref('0102 0304')
const buildTransId = ref(1)

const buildResult = ref(null)
const building = ref(false)

async function doBuild() {
  building.value = true
  try {
    const payload = JSON.stringify({
      action: 'build',
      protocol: buildProtocol.value,
      slaveId: Number(buildSlaveId.value) || 1,
      functionCode: Number(buildFuncCode.value) || 3,
      startAddress: Number(buildStartAddr.value) || 0,
      count: Number(buildCount.value) || 1,
      writeValues: buildWriteValues.value,
      transId: Number(buildTransId.value) || 1,
    })
    const res = await RunTool('modbus-debugger', payload)
    buildResult.value = res
  } catch (err) {
    showToast(`组包失败: ${err?.message || err}`, 'error')
  } finally {
    building.value = false
  }
}

watch(
  [buildProtocol, buildSlaveId, buildFuncCode, buildStartAddr, buildCount, buildWriteValues, buildTransId],
  () => {
    doBuild()
  }
)

// ==================== 3. 独立 CRC 计算 ====================
const crcInput = ref('01 03 00 00 00 02')
const crcResult = ref(null)

async function doCalcCRC() {
  if (!crcInput.value.trim()) {
    crcResult.value = null
    return
  }
  try {
    const payload = JSON.stringify({
      action: 'crc',
      rawHex: crcInput.value.trim(),
    })
    const res = await RunTool('modbus-debugger', payload)
    crcResult.value = res
  } catch (err) {
    showToast(`计算失败: ${err?.message || err}`, 'error')
    crcResult.value = null
  }
}

watch(crcInput, () => {
  doCalcCRC()
})

function copyText(str, tip = '已复制') {
  navigator.clipboard.writeText(str).then(() => {
    showToast(tip)
  }).catch(() => {
    showToast('复制失败', 'error')
  })
}

onMounted(() => {
  doParse()
  doBuild()
  doCalcCRC()
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div class="modbus-container">
      <!-- 顶部分组导航 -->
      <nav class="sub-nav">
        <button
          type="button"
          class="nav-tab"
          :class="{ active: activeTab === 'parse' }"
          @click="activeTab = 'parse'"
        >
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="4 17 10 11 4 5"></polyline>
            <line x1="12" y1="19" x2="20" y2="19"></line>
          </svg>
          <span>报文智能解析与诊断</span>
        </button>

        <button
          type="button"
          class="nav-tab"
          :class="{ active: activeTab === 'build' }"
          @click="activeTab = 'build'"
        >
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect>
            <line x1="12" y1="8" x2="12" y2="16"></line>
            <line x1="8" y1="12" x2="16" y2="12"></line>
          </svg>
          <span>指令组包生成器</span>
        </button>

        <button
          type="button"
          class="nav-tab"
          :class="{ active: activeTab === 'crc' }"
          @click="activeTab = 'crc'"
        >
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"></path>
          </svg>
          <span>独立 Modbus CRC-16</span>
        </button>
      </nav>

      <!-- TAB 1: 报文解析 -->
      <div v-show="activeTab === 'parse'" class="tab-pane">
        <!-- 输入与控制区 -->
        <section class="card-box">
          <div class="toolbar-header">
            <div class="protocol-picker">
              <span class="label">通信协议:</span>
              <div class="segment-wrap">
                <button
                  type="button"
                  class="seg-btn"
                  :class="{ active: parseProtocol === 'rtu' }"
                  @click="parseProtocol = 'rtu'"
                >
                  Modbus RTU (串口/485)
                </button>
                <button
                  type="button"
                  class="seg-btn"
                  :class="{ active: parseProtocol === 'tcp' }"
                  @click="parseProtocol = 'tcp'"
                >
                  Modbus TCP (以太网)
                </button>
              </div>
            </div>

            <div class="sample-actions">
              <span class="sample-label">载入测试示例:</span>
              <button type="button" class="btn-sample" @click="loadSample('read-req')">03 读取请求</button>
              <button type="button" class="btn-sample" @click="loadSample('read-resp')">03 正常响应</button>
              <button type="button" class="btn-sample" @click="loadSample('exception')">03 异常响应</button>
              <button type="button" class="btn-sample" @click="loadSample('tcp-req')">TCP 请求</button>
            </div>
          </div>

          <div class="input-area-wrap">
            <textarea
              v-model="rawHexInput"
              class="hex-textarea"
              placeholder="在此粘贴 Modbus 十六进制报文，例如：01 03 04 01 02 03 04 5B 32（支持空格、0x 等各种格式）"
              rows="3"
            ></textarea>
            <div class="textarea-footer">
              <span class="byte-count-tip">字符数: {{ rawHexInput.length }}</span>
              <button v-if="rawHexInput" type="button" class="btn-clear" @click="rawHexInput = ''">清空输入</button>
            </div>
          </div>
        </section>

        <!-- 错误提示 -->
        <div v-if="parseError" class="alert-box error">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10"></circle>
            <line x1="12" y1="8" x2="12" y2="12"></line>
            <line x1="12" y1="16" x2="12.01" y2="16"></line>
          </svg>
          <span>{{ parseError }}</span>
        </div>

        <!-- 解析结果展示区 -->
        <div v-if="parseResult" class="result-area">
          <!-- 核心指标摘要条 -->
          <section class="card-box summary-card">
            <div class="summary-chips">
              <div class="chip-item">
                <span class="chip-label">通信协议</span>
                <span class="chip-val proto-tag">{{ parseResult.protocol.toUpperCase() }}</span>
              </div>
              <div class="chip-item">
                <span class="chip-label">从机/单元地址</span>
                <span class="chip-val">{{ parseResult.slaveId }} (0x{{ parseResult.slaveId.toString(16).padStart(2, '0').toUpperCase() }})</span>
              </div>
              <div class="chip-item">
                <span class="chip-label">功能码</span>
                <span class="chip-val func-tag">{{ parseResult.functionName }}</span>
              </div>
              <div class="chip-item">
                <span class="chip-label">报文性质</span>
                <span
                  class="chip-val"
                  :class="{
                    'badge-resp': parseResult.frameType === 'response',
                    'badge-req': parseResult.frameType === 'request',
                    'badge-err': parseResult.frameType === 'exception',
                  }"
                >
                  {{ parseResult.frameType === 'response' ? '从机正常响应' : parseResult.frameType === 'request' ? '主机查询请求' : '从机异常响应' }}
                </span>
              </div>

              <!-- RTU CRC 校验徽标 -->
              <div v-if="parseResult.hasCrc" class="chip-item">
                <span class="chip-label">CRC-16 校验</span>
                <span
                  class="chip-val"
                  :class="parseResult.crcOk ? 'crc-pass' : 'crc-fail'"
                >
                  {{ parseResult.crcOk ? '✓ 校验通过' : '✕ 校验失败' }} ({{ parseResult.receivedCrc }})
                </span>
              </div>
            </div>

            <!-- CRC 失败警告条 -->
            <div v-if="parseResult.hasCrc && !parseResult.crcOk" class="crc-warning-banner">
              ⚠️ 接收到的校验码为 <code>{{ parseResult.receivedCrc }}</code>，但本地根据数据计算应为 <code>{{ parseResult.calculatedCrc }}</code>。请检查数据是否在传输中被破坏。
            </div>
          </section>

          <!-- 异常响应诊断卡片 -->
          <section v-if="parseResult.isException" class="card-box exception-card">
            <div class="exception-header">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polygon points="7.86 2 16.14 2 22 7.86 22 16.14 16.14 22 7.86 22 2 16.14 2 7.86 7.86 2"></polygon>
                <line x1="12" y1="8" x2="12" y2="12"></line>
                <line x1="12" y1="16" x2="12.01" y2="16"></line>
              </svg>
              <h4>从站异常告警诊断</h4>
            </div>
            <p class="exception-detail">{{ parseResult.exceptionMsg }}</p>
          </section>

          <!-- 寄存器多格式换算表 (03/04 响应) -->
          <section v-if="parseResult.registers && parseResult.registers.length > 0" class="card-box registers-card">
            <div class="card-header-row">
              <h4>📊 寄存器数值深度解析 (共 {{ parseResult.registers.length }} 个寄存器 / {{ parseResult.byteCount }} 字节)</h4>
              <button
                type="button"
                class="btn-copy-table"
                @click="copyText(JSON.stringify(parseResult.registers, null, 2), '已复制寄存器数据 JSON')"
              >
                复制为 JSON
              </button>
            </div>

            <div class="table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th style="width: 50px;">#</th>
                    <th style="width: 90px;">十六进制</th>
                    <th style="width: 120px;">无符号 uint16</th>
                    <th style="width: 120px;">有符号 int16</th>
                    <th style="width: 160px;">浮点数 float32 (ABCD)</th>
                    <th style="width: 160px;">浮点数 float32 (CDAB)</th>
                    <th>16位二进制状态位 (Bits)</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="reg in parseResult.registers" :key="reg.index">
                    <td class="idx-col">{{ reg.index }}</td>
                    <td><code class="hex-badge">0x{{ reg.hexStr }}</code></td>
                    <td class="num-col">{{ reg.uint16Val }}</td>
                    <td class="num-col">{{ reg.int16Val }}</td>
                    <td class="float-col">
                      <span v-if="reg.hasFloat">{{ Number(reg.float32Abcd.toFixed(4)) }}</span>
                      <span v-else class="dash">-</span>
                    </td>
                    <td class="float-col">
                      <span v-if="reg.hasFloat">{{ Number(reg.float32Cdab.toFixed(4)) }}</span>
                      <span v-else class="dash">-</span>
                    </td>
                    <td class="bin-col"><code>{{ reg.binaryStr }}</code></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <!-- 请求帧详情展示 (03/04/01/02 请求) -->
          <section v-if="parseResult.frameType === 'request'" class="card-box request-card">
            <h4>📋 请求参数拆解</h4>
            <div class="req-grid">
              <div class="req-item">
                <span class="label">起始地址:</span>
                <span class="val">{{ parseResult.startAddress }} (0x{{ parseResult.startAddress.toString(16).padStart(4, '0').toUpperCase() }})</span>
                <span v-if="parseResult.functionCode === 3" class="modbus-alias">对应寄存器 4{{ (parseResult.startAddress + 1).toString().padStart(4, '0') }}</span>
              </div>
              <div class="req-item">
                <span class="label">读取/请求数量:</span>
                <span class="val highlight">{{ parseResult.quantity }} 项</span>
              </div>
            </div>
          </section>
        </div>
      </div>

      <!-- TAB 2: 指令组包生成器 -->
      <div v-show="activeTab === 'build'" class="tab-pane">
        <section class="card-box build-form-card">
          <div class="form-grid">
            <!-- 协议 -->
            <div class="form-item">
              <label class="form-label">协议类型</label>
              <div class="segment-wrap">
                <button
                  type="button"
                  class="seg-btn"
                  :class="{ active: buildProtocol === 'rtu' }"
                  @click="buildProtocol = 'rtu'"
                >
                  Modbus RTU
                </button>
                <button
                  type="button"
                  class="seg-btn"
                  :class="{ active: buildProtocol === 'tcp' }"
                  @click="buildProtocol = 'tcp'"
                >
                  Modbus TCP
                </button>
              </div>
            </div>

            <!-- 从机地址 -->
            <div class="form-item">
              <label class="form-label">从机 / 单元地址 (Slave ID)</label>
              <input
                v-model.number="buildSlaveId"
                type="number"
                min="1"
                max="247"
                class="form-input"
              />
            </div>

            <!-- 功能码 -->
            <div class="form-item">
              <label class="form-label">功能码 (Function Code)</label>
              <select v-model.number="buildFuncCode" class="form-select">
                <option :value="1">01 (0x01) 读线圈状态 (Read Coils)</option>
                <option :value="2">02 (0x02) 读离散输入 (Read Discrete Inputs)</option>
                <option :value="3">03 (0x03) 读保持寄存器 (Read Holding Registers)</option>
                <option :value="4">04 (0x04) 读输入寄存器 (Read Input Registers)</option>
                <option :value="5">05 (0x05) 写单个线圈 (Write Single Coil)</option>
                <option :value="6">06 (0x06) 写单个保持寄存器 (Write Single Register)</option>
                <option :value="16">16 (0x10) 写多个保持寄存器 (Write Multiple Registers)</option>
              </select>
            </div>

            <!-- 起始地址 -->
            <div class="form-item">
              <label class="form-label">起始地址 (Start Address)</label>
              <div class="input-with-hint">
                <input
                  v-model.number="buildStartAddr"
                  type="number"
                  min="0"
                  max="65535"
                  class="form-input"
                />
                <span v-if="buildFuncCode === 3" class="hint">PLC 寄存器: 4{{ (buildStartAddr + 1).toString().padStart(4, '0') }}</span>
              </div>
            </div>

            <!-- 数量 (读类或写多类) -->
            <div v-if="[1, 2, 3, 4, 16].includes(buildFuncCode)" class="form-item">
              <label class="form-label">数量 (Count / Quantity)</label>
              <input
                v-model.number="buildCount"
                type="number"
                min="1"
                max="125"
                class="form-input"
              />
            </div>

            <!-- 写入值 (写单或写多) -->
            <div v-if="[5, 6, 16].includes(buildFuncCode)" class="form-item col-span-2">
              <label class="form-label">
                {{ buildFuncCode === 5 ? '控制状态 (1=ON / 0=OFF)' : buildFuncCode === 6 ? '写入数值 (十进制或 0x16进制)' : '写入连续数据值 (十六进制，如 0102 0304)' }}
              </label>
              <input
                v-model="buildWriteValues"
                type="text"
                class="form-input"
                placeholder="例如 0102 0304"
              />
            </div>
          </div>
        </section>

        <!-- 生成结果展示 -->
        <section v-if="buildResult" class="card-box generated-card">
          <div class="gen-header">
            <h4>🚀 已生成标准十六进制指令帧</h4>
            <span class="len-badge">总长度: {{ buildResult.length }} 字节</span>
          </div>

          <div class="code-banner">
            <span class="code-text">{{ buildResult.hexStr }}</span>
            <button
              type="button"
              class="btn-copy-code"
              @click="copyText(buildResult.hexStr, '已复制指令帧到剪贴板')"
            >
              一键复制指令
            </button>
          </div>

          <div v-if="buildResult.crc" class="crc-footer-tip">
            <span>尾部自动附带 Modbus CRC-16：<code>{{ buildResult.crc }}</code></span>
          </div>
        </section>
      </div>

      <!-- TAB 3: 独立 CRC-16 计算 -->
      <div v-show="activeTab === 'crc'" class="tab-pane">
        <section class="card-box">
          <div class="crc-box-header">
            <h4>🔑 Modbus CRC-16 独立校验计算器</h4>
            <p class="sub-text">标准工控 Modbus CRC-16 规范（多项式 0xA001，初始值 0xFFFF，低字节在前）</p>
          </div>

          <div class="crc-input-row">
            <textarea
              v-model="crcInput"
              class="hex-textarea"
              placeholder="输入需要计算校验码的十六进制原始字节序列，例如：01 03 00 00 00 02"
              rows="3"
            ></textarea>
          </div>

          <div v-if="crcResult" class="crc-calc-result">
            <div class="result-tile">
              <span class="tile-title">CRC-16 十六进制 (低字节在前)</span>
              <span class="tile-val highlight">{{ crcResult.crc16Hex }}</span>
              <span class="tile-sub">Low: {{ crcResult.crcLow }} &nbsp;|&nbsp; High: {{ crcResult.crcHigh }}</span>
            </div>

            <div class="result-tile wide">
              <span class="tile-title">附加校验码后的完整报文</span>
              <div class="combined-copy-row">
                <code class="combined-hex">{{ crcResult.combinedHex }}</code>
                <button
                  type="button"
                  class="btn-copy-small"
                  @click="copyText(crcResult.combinedHex, '已复制完整报文')"
                >
                  复制完整报文
                </button>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.modbus-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 12px;
  overflow: hidden;
  padding: 4px;
}

/* 顶部子标签切换 */
.sub-nav {
  display: flex;
  align-items: center;
  gap: 8px;
  border-bottom: 1px solid var(--border);
  padding-bottom: 8px;
}

.nav-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border-radius: 6px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-dim);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.15s;
}

.nav-tab:hover {
  color: var(--text);
  background: var(--bg-card);
}

.nav-tab.active {
  background: var(--bg-card);
  color: var(--accent);
  border-color: var(--border);
  font-weight: 500;
}

/* 页面内容区 */
.tab-pane {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow-y: auto;
  min-height: 0;
}

.card-box {
  background-color: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

/* 头部操作栏 */
.toolbar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}

.protocol-picker {
  display: flex;
  align-items: center;
  gap: 8px;
}

.protocol-picker .label {
  font-size: 12.5px;
  color: var(--text-dim);
}

.segment-wrap {
  display: inline-flex;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
}

.seg-btn {
  border: none;
  background: transparent;
  color: var(--text-dim);
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s;
}

.seg-btn:hover {
  color: var(--text);
}

.seg-btn.active {
  background: var(--accent);
  color: #ffffff;
  font-weight: 500;
}

.sample-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.sample-label {
  font-size: 12px;
  color: var(--text-dim);
}

.btn-sample {
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 11.5px;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-sample:hover {
  border-color: var(--accent);
  color: var(--accent);
}

/* 输入框 */
.input-area-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.hex-textarea {
  width: 100%;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text);
  font-family: Consolas, monospace;
  font-size: 13.5px;
  padding: 10px 12px;
  outline: none;
  resize: vertical;
  transition: border-color 0.15s;
}

.hex-textarea:focus {
  border-color: var(--accent);
}

.textarea-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--text-dim);
}

.btn-clear {
  background: transparent;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  font-size: 11.5px;
}

.btn-clear:hover {
  color: #f85149;
}

/* 警示与错误 */
.alert-box {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 14px;
  border-radius: 6px;
  font-size: 13px;
}

.alert-box.error {
  background: rgba(248, 81, 73, 0.15);
  border: 1px solid rgba(248, 81, 73, 0.3);
  color: #f85149;
}

/* 摘要条 */
.summary-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
}

.chip-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.chip-label {
  font-size: 11px;
  color: var(--text-dim);
}

.chip-val {
  font-size: 13px;
  font-weight: 500;
  color: var(--text);
}

.proto-tag {
  color: #58a6ff;
  font-weight: 600;
}

.func-tag {
  color: var(--accent);
}

.badge-resp {
  color: #3fb950;
}

.badge-req {
  color: #58a6ff;
}

.badge-err {
  color: #f85149;
}

.crc-pass {
  color: #3fb950;
  font-family: Consolas, monospace;
}

.crc-fail {
  color: #f85149;
  font-family: Consolas, monospace;
}

.crc-warning-banner {
  padding: 8px 12px;
  border-radius: 6px;
  background: rgba(248, 81, 73, 0.15);
  border: 1px solid rgba(248, 81, 73, 0.3);
  color: #f85149;
  font-size: 12.5px;
}

/* 异常卡片 */
.exception-card {
  border-color: rgba(248, 81, 73, 0.4);
  background: rgba(248, 81, 73, 0.05);
}

.exception-header {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #f85149;
}

.exception-header h4 {
  margin: 0;
  font-size: 14.5px;
}

.exception-detail {
  margin: 0;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text);
}

/* 寄存器表格 */
.registers-card {
  gap: 12px;
}

.card-header-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-header-row h4 {
  margin: 0;
  font-size: 13.5px;
  color: var(--text);
}

.btn-copy-table {
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text-dim);
  font-size: 11.5px;
  cursor: pointer;
}

.btn-copy-table:hover {
  border-color: var(--accent);
  color: var(--accent);
}

.table-wrap {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12.5px;
  text-align: left;
}

.data-table th {
  background: var(--bg-card);
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  color: var(--text-dim);
  font-weight: 500;
  white-space: nowrap;
}

.data-table td {
  padding: 8px 10px;
  border-bottom: 1px solid var(--border);
  color: var(--text);
  font-family: Consolas, monospace;
}

.hex-badge {
  color: var(--accent);
  font-weight: 600;
}

.num-col {
  color: #58a6ff;
}

.float-col {
  color: #3fb950;
}

.bin-col {
  color: var(--text-dim);
  font-size: 11.5px;
}

.dash {
  color: var(--text-dim);
}

/* 请求拆解 */
.req-grid {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.req-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
}

.req-item .label {
  color: var(--text-dim);
  width: 110px;
}

.req-item .val {
  font-family: Consolas, monospace;
  font-weight: 500;
}

.modbus-alias {
  font-size: 11.5px;
  color: #3fb950;
  background: rgba(63, 185, 80, 0.12);
  padding: 1px 6px;
  border-radius: 4px;
}

/* 组包表单 */
.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 14px;
}

.col-span-2 {
  grid-column: span 2;
}

.form-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.form-label {
  font-size: 12px;
  color: var(--text-dim);
}

.form-input, .form-select {
  height: 34px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg-card);
  color: var(--text);
  font-size: 13px;
  outline: none;
}

.form-input:focus, .form-select:focus {
  border-color: var(--accent);
}

.input-with-hint {
  display: flex;
  align-items: center;
  gap: 8px;
}

.input-with-hint .hint {
  font-size: 11.5px;
  color: #3fb950;
  white-space: nowrap;
}

/* 生成的报文卡片 */
.generated-card {
  gap: 12px;
}

.gen-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.gen-header h4 {
  margin: 0;
  font-size: 14px;
}

.len-badge {
  font-size: 11.5px;
  color: var(--text-dim);
}

.code-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-radius: 6px;
  background: var(--bg-card);
  border: 1px dashed var(--accent);
}

.code-text {
  font-family: Consolas, monospace;
  font-size: 15px;
  font-weight: 600;
  color: var(--accent);
  word-break: break-all;
}

.btn-copy-code {
  padding: 6px 14px;
  border-radius: 6px;
  border: none;
  background: var(--accent);
  color: #ffffff;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition: opacity 0.15s;
}

.btn-copy-code:hover {
  opacity: 0.9;
}

.crc-footer-tip {
  font-size: 12px;
  color: var(--text-dim);
}

.crc-footer-tip code {
  color: var(--accent);
  font-family: Consolas, monospace;
}

/* 独立 CRC 计算器 */
.crc-box-header h4 {
  margin: 0 0 4px 0;
  font-size: 14px;
}

.crc-box-header .sub-text {
  margin: 0;
  font-size: 12px;
  color: var(--text-dim);
}

.crc-calc-result {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
}

.result-tile {
  flex: 1;
  min-width: 220px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.result-tile.wide {
  flex: 2;
  min-width: 300px;
}

.tile-title {
  font-size: 11.5px;
  color: var(--text-dim);
}

.tile-val.highlight {
  font-family: Consolas, monospace;
  font-size: 20px;
  font-weight: 700;
  color: var(--accent);
}

.tile-sub {
  font-size: 11px;
  color: var(--text-dim);
}

.combined-copy-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.combined-hex {
  font-family: Consolas, monospace;
  font-size: 13.5px;
  color: var(--text);
  word-break: break-all;
}

.btn-copy-small {
  padding: 4px 10px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--bg-panel);
  color: var(--text);
  font-size: 11.5px;
  cursor: pointer;
  white-space: nowrap;
}

.btn-copy-small:hover {
  border-color: var(--accent);
  color: var(--accent);
}
</style>
