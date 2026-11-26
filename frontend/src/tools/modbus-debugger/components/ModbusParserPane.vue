<!-- ModbusParserPane.vue: Modbus 报文智能解析、测试用例载入、状态摘要、线圈/寄存器多格式换算 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import {
  formatCompactHex,
  formatRegistersCsv,
  getModbusPlcAlias,
} from '../utils/modbusDebuggerPrefs.js'

defineProps({
  protocol: {
    type: String,
    default: 'rtu',
  },
  rawHex: {
    type: String,
    default: '',
  },
  parsing: {
    type: Boolean,
    default: false,
  },
  parseResult: {
    type: Object,
    default: null,
  },
  parseError: {
    type: String,
    default: '',
  },
})

defineEmits(['update:protocol', 'update:rawHex', 'load-sample', 'format-hex', 'clear', 'send-to-crc'])

const { showToast } = useToast()

function frameTypeText(frameType) {
  switch (frameType) {
    case 'response':
      return '从机正常响应'
    case 'request':
      return '主机请求帧'
    case 'request/response':
      return '请求 / 响应（单写回显同构）'
    case 'exception':
      return '从机异常响应'
    default:
      return '未识别帧结构'
  }
}

function frameTypeClass(frameType) {
  switch (frameType) {
    case 'response':
      return 'badge-resp'
    case 'request':
    case 'request/response':
      return 'badge-req'
    case 'exception':
      return 'badge-err'
    default:
      return 'badge-warn'
  }
}

function copyText(text, successMsg) {
  navigator.clipboard
    .writeText(text)
    .then(() => showToast(successMsg))
    .catch(() => showToast('复制失败', 'error'))
}

function copyJson(data, label = '数据') {
  copyText(JSON.stringify(data, null, 2), `已复制${label} JSON`)
}

function copyCsv(registers) {
  const csv = formatRegistersCsv(registers)
  if (!csv) return
  copyText(csv, '已复制寄存器 CSV')
}
</script>

<template>
  <div class="tab-pane">
    <!-- 输入与控制区 -->
    <section class="card-box">
      <div class="toolbar-header">
        <div class="protocol-picker">
          <span class="label">通信协议:</span>
          <div class="segment-wrap">
            <button
              type="button"
              class="seg-btn"
              :class="{ active: protocol === 'rtu' }"
              @click="$emit('update:protocol', 'rtu')"
            >
              Modbus RTU (串口/485)
            </button>
            <button
              type="button"
              class="seg-btn"
              :class="{ active: protocol === 'tcp' }"
              @click="$emit('update:protocol', 'tcp')"
            >
              Modbus TCP (以太网)
            </button>
          </div>
        </div>

        <div class="sample-actions">
          <span class="sample-label">示例:</span>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'read-req')">03 请求</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'read-resp')">03 响应</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'read-coils')">01 线圈</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'write-single')">06 单写</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'write-multi')">16 多写</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'exception')">03 异常</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'tcp-req')">TCP 请求</button>
        </div>
      </div>

      <div class="input-area-wrap">
        <textarea
          :value="rawHex"
          class="hex-textarea"
          placeholder="在此粘贴 Modbus 十六进制报文，例如：01 03 04 01 02 03 04 5B 32（支持空格、0x 等格式）"
          rows="3"
          @input="$emit('update:rawHex', $event.target.value)"
        ></textarea>
        <div class="textarea-footer">
          <span class="byte-count-tip">
            字符数: {{ rawHex.length }} · 字节: {{ Math.floor(formatCompactHex(rawHex).length / 2) }}
            <span v-if="parsing"> · 解析中…</span>
          </span>
          <div class="footer-actions">
            <button v-if="rawHex" type="button" class="btn-footer-action" @click="$emit('format-hex')">格式化空格</button>
            <button
              v-if="parseResult && parseResult.protocol === 'rtu' && parseResult.hasCrc"
              type="button"
              class="btn-footer-action"
              @click="$emit('send-to-crc')"
            >
              提取数据体到 CRC
            </button>
            <button v-if="rawHex" type="button" class="btn-clear" @click="$emit('clear')">清空输入</button>
          </div>
        </div>
      </div>
    </section>

    <!-- 错误提示 -->
    <div v-if="parseError" class="alert-box error">
      <IconBase name="alert-circle" :size="18" />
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
            <span class="chip-label">{{ parseResult.protocol === 'tcp' ? '单元标识 (Unit ID)' : '从机地址' }}</span>
            <span class="chip-val">{{ parseResult.slaveId }} (0x{{ parseResult.slaveId.toString(16).padStart(2, '0').toUpperCase() }})</span>
          </div>
          <div class="chip-item">
            <span class="chip-label">功能码</span>
            <span class="chip-val func-tag">{{ parseResult.functionName }}</span>
          </div>
          <div class="chip-item">
            <span class="chip-label">报文性质</span>
            <span class="chip-val" :class="frameTypeClass(parseResult.frameType)">
              {{ frameTypeText(parseResult.frameType) }}
            </span>
          </div>

          <!-- TCP MBAP 报头字段 -->
          <template v-if="parseResult.protocol === 'tcp'">
            <div class="chip-item">
              <span class="chip-label">事务 ID</span>
              <span class="chip-val">{{ parseResult.transId }} (0x{{ parseResult.transId.toString(16).padStart(4, '0').toUpperCase() }})</span>
            </div>
            <div class="chip-item">
              <span class="chip-label">协议 ID / 声明长度</span>
              <span class="chip-val">{{ parseResult.protoId }} / {{ parseResult.length }} 字节</span>
            </div>
          </template>

          <!-- RTU CRC 校验徽标 -->
          <div v-if="parseResult.hasCrc" class="chip-item">
            <span class="chip-label">CRC-16 校验</span>
            <span
              class="chip-val"
              :class="parseResult.crcOk ? 'crc-pass' : 'crc-fail'"
              style="display: inline-flex; align-items: center; gap: 4px;"
            >
              <IconBase :name="parseResult.crcOk ? 'check' : 'close'" :size="12" />
              <span>{{ parseResult.crcOk ? '校验通过' : '校验失败' }} ({{ parseResult.receivedCrc }})</span>
            </span>
          </div>
        </div>

        <!-- CRC 失败警告条 -->
        <div v-if="parseResult.hasCrc && !parseResult.crcOk" class="crc-warning-banner">
          接收到的校验码为 <code>{{ parseResult.receivedCrc }}</code>，但本地根据数据计算应为 <code>{{ parseResult.calculatedCrc }}</code>。请检查数据是否在传输中被破坏。
        </div>

        <!-- 协议结构警告条 -->
        <div v-for="(warn, idx) in (parseResult.warnings || [])" :key="idx" class="alert-box warn">
          <IconBase name="alert" :size="16" />
          <span>{{ warn }}</span>
        </div>
      </section>

      <!-- 异常响应诊断卡片 -->
      <section v-if="parseResult.isException" class="card-box exception-card">
        <div class="exception-header">
          <IconBase name="alert" :size="20" />
          <h4>从站异常告警诊断</h4>
        </div>
        <p class="exception-detail">{{ parseResult.exceptionMsg }}</p>
      </section>

      <!-- 请求/写指令核心参数摘要 -->
      <section v-if="parseResult.frameType === 'request' || parseResult.frameType === 'request/response'" class="card-box request-card">
        <h4>请求 / 写入参数拆解</h4>
        <div class="req-grid">
          <div class="req-item">
            <span class="label">起始地址:</span>
            <span class="val">{{ parseResult.startAddress }} (0x{{ parseResult.startAddress.toString(16).padStart(4, '0').toUpperCase() }})</span>
            <span v-if="getModbusPlcAlias(parseResult.functionCode, parseResult.startAddress)" class="modbus-alias">
              PLC 地址 {{ getModbusPlcAlias(parseResult.functionCode, parseResult.startAddress) }}
            </span>
          </div>
          <div class="req-item">
            <span class="label">操作数量:</span>
            <span class="val highlight">{{ parseResult.quantity }} 项</span>
          </div>
          <div v-if="parseResult.byteCount > 0" class="req-item">
            <span class="label">写入字节数:</span>
            <span class="val">{{ parseResult.byteCount }} 字节</span>
          </div>
        </div>
      </section>

      <!-- 线圈状态列表 (01/02 响应、05、15 请求) -->
      <section v-if="parseResult.coils && parseResult.coils.length > 0" class="card-box coils-card">
        <div class="card-header-row">
          <h4>线圈 / 离散量状态解析 (共 {{ parseResult.coils.length }} 位)</h4>
          <button
            type="button"
            class="btn-copy-table"
            @click="copyJson(parseResult.coils, '线圈状态')"
          >
            复制 JSON
          </button>
        </div>

        <div class="coils-grid">
          <div
            v-for="(on, idx) in parseResult.coils"
            :key="idx"
            class="coil-cell"
            :class="on ? 'is-on' : 'is-off'"
          >
            <span class="coil-idx">
              {{ (parseResult.frameType === 'request' || parseResult.frameType === 'request/response')
                ? `@${parseResult.startAddress + idx}`
                : `#${idx + 1}` }}
            </span>
            <span class="coil-state">{{ on ? 'ON (1)' : 'OFF (0)' }}</span>
          </div>
        </div>
      </section>

      <!-- 寄存器多格式换算表 (03/04 响应、06、16 请求) -->
      <section v-if="parseResult.registers && parseResult.registers.length > 0" class="card-box registers-card">
        <div class="card-header-row">
          <h4>寄存器数值深度解析 (共 {{ parseResult.registers.length }} 个寄存器<template v-if="parseResult.byteCount"> / {{ parseResult.byteCount }} 字节</template>)</h4>
          <div class="card-header-actions">
            <button
              type="button"
              class="btn-copy-table"
              @click="copyCsv(parseResult.registers)"
            >
              复制 CSV
            </button>
            <button
              type="button"
              class="btn-copy-table"
              @click="copyJson(parseResult.registers, '寄存器数据')"
            >
              复制 JSON
            </button>
          </div>
        </div>

        <div class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 48px;">#</th>
                <th v-if="parseResult.frameType === 'request' || parseResult.frameType === 'request/response'" style="width: 72px;">地址</th>
                <th style="width: 84px;">十六进制</th>
                <th style="width: 96px;">uint16</th>
                <th style="width: 96px;">int16</th>
                <th style="width: 120px;">uint32 (ABCD)</th>
                <th style="width: 132px;">float32 (ABCD)</th>
                <th style="width: 132px;">float32 (CDAB)</th>
                <th>16 位二进制 (Bits)</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="reg in parseResult.registers" :key="reg.index">
                <td class="idx-col">{{ reg.index }}</td>
                <td v-if="parseResult.frameType === 'request' || parseResult.frameType === 'request/response'" class="idx-col">{{ reg.address }}</td>
                <td><code class="hex-badge">0x{{ reg.hexStr }}</code></td>
                <td class="num-col">{{ reg.uint16Val }}</td>
                <td class="num-col">{{ reg.int16Val }}</td>
                <td class="num-col">
                  <span v-if="reg.hasFloat">{{ reg.uint32Abcd }}</span>
                  <span v-else class="dash">-</span>
                </td>
                <td class="float-col">
                  <span v-if="reg.hasFloat">{{ reg.float32AbcdText || reg.float32Abcd }}</span>
                  <span v-else class="dash">-</span>
                </td>
                <td class="float-col">
                  <span v-if="reg.hasFloat">{{ reg.float32CdabText || reg.float32Cdab }}</span>
                  <span v-else class="dash">-</span>
                </td>
                <td class="bin-col"><code>{{ reg.binaryStr }}</code></td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </div>
</template>
