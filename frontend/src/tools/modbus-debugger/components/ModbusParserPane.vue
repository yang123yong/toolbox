<!-- ModbusParserPane.vue: Modbus 报文智能解析、测试用例载入、状态摘要与寄存器多格式换算 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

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

defineEmits(['update:protocol', 'update:rawHex', 'load-sample', 'clear'])

const { showToast } = useToast()

function copyJson(registers) {
  navigator.clipboard
    .writeText(JSON.stringify(registers, null, 2))
    .then(() => {
      showToast('已复制寄存器数据 JSON')
    })
    .catch(() => {
      showToast('复制失败', 'error')
    })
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
          <span class="sample-label">载入测试示例:</span>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'read-req')">03 读取请求</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'read-resp')">03 正常响应</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'exception')">03 异常响应</button>
          <button type="button" class="btn-sample" @click="$emit('load-sample', 'tcp-req')">TCP 请求</button>
        </div>
      </div>

      <div class="input-area-wrap">
        <textarea
          :value="rawHex"
          class="hex-textarea"
          placeholder="在此粘贴 Modbus 十六进制报文，例如：01 03 04 01 02 03 04 5B 32（支持空格、0x 等各种格式）"
          rows="3"
          @input="$emit('update:rawHex', $event.target.value)"
        ></textarea>
        <div class="textarea-footer">
          <span class="byte-count-tip">字符数: {{ rawHex.length }}</span>
          <button v-if="rawHex" type="button" class="btn-clear" @click="$emit('clear')">清空输入</button>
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
      </section>

      <!-- 异常响应诊断卡片 -->
      <section v-if="parseResult.isException" class="card-box exception-card">
        <div class="exception-header">
          <IconBase name="alert" :size="20" />
          <h4>从站异常告警诊断</h4>
        </div>
        <p class="exception-detail">{{ parseResult.exceptionMsg }}</p>
      </section>

      <!-- 寄存器多格式换算表 (03/04 响应) -->
      <section v-if="parseResult.registers && parseResult.registers.length > 0" class="card-box registers-card">
        <div class="card-header-row">
          <h4>寄存器数值深度解析 (共 {{ parseResult.registers.length }} 个寄存器 / {{ parseResult.byteCount }} 字节)</h4>
          <button
            type="button"
            class="btn-copy-table"
            @click="copyJson(parseResult.registers)"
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
        <h4>请求参数拆解</h4>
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
</template>
