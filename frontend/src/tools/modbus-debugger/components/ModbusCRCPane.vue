<!-- ModbusCRCPane.vue: 独立 Modbus CRC-16 校验计算与完整报文追加生成器 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import { formatCompactHex } from '../utils/modbusDebuggerPrefs.js'

defineProps({
  crcInput: {
    type: String,
    default: '',
  },
  crcResult: {
    type: Object,
    default: null,
  },
  crcError: {
    type: String,
    default: '',
  },
})

defineEmits(['update:crcInput', 'format-hex', 'clear', 'send-to-parse'])

const { showToast } = useToast()

function copyText(str, tip = '已复制') {
  navigator.clipboard
    .writeText(str)
    .then(() => {
      showToast(tip)
    })
    .catch(() => {
      showToast('复制失败', 'error')
    })
}
</script>

<template>
  <div class="tab-pane">
    <section class="card-box">
      <div class="crc-box-header">
        <h4>Modbus CRC-16 独立校验计算器</h4>
        <p class="sub-text">标准工控 Modbus CRC-16 规范（多项式 0xA001，初始值 0xFFFF，低字节在前）</p>
      </div>

      <div class="crc-input-row">
        <textarea
          :value="crcInput"
          class="hex-textarea"
          placeholder="输入需要计算校验码的十六进制原始字节序列，例如：01 03 00 00 00 02"
          rows="3"
          @input="$emit('update:crcInput', $event.target.value)"
        ></textarea>
        <div class="textarea-footer">
          <span class="byte-count-tip">
            字符数: {{ crcInput.length }} · 字节: {{ Math.floor(formatCompactHex(crcInput).length / 2) }}
          </span>
          <div class="footer-actions">
            <button v-if="crcInput" type="button" class="btn-footer-action" @click="$emit('format-hex')">格式化空格</button>
            <button v-if="crcInput" type="button" class="btn-clear" @click="$emit('clear')">清空输入</button>
          </div>
        </div>
      </div>

      <div v-if="crcError" class="alert-box error">
        <IconBase name="alert-circle" :size="18" />
        <span>{{ crcError }}</span>
      </div>

      <div v-if="crcResult" class="crc-calc-result">
        <div class="result-tile">
          <span class="tile-title">CRC-16 十六进制 (低字节在前)</span>
          <div class="combined-copy-row">
            <span class="tile-val highlight">{{ crcResult.crcLow }} {{ crcResult.crcHigh }}</span>
            <button
              type="button"
              class="btn-copy-small"
              @click="copyText(`${crcResult.crcLow} ${crcResult.crcHigh}`, '已复制 CRC 校验码')"
            >
              复制 CRC
            </button>
          </div>
          <span class="tile-sub">Low: {{ crcResult.crcLow }} &nbsp;|&nbsp; High: {{ crcResult.crcHigh }} &nbsp;|&nbsp; 输入 {{ crcResult.inputByteLen }} 字节</span>
        </div>

        <div class="result-tile wide">
          <span class="tile-title">附加校验码后的完整 RTU 报文</span>
          <div class="combined-copy-row">
            <code class="combined-hex">{{ crcResult.combinedHex }}</code>
            <div class="crc-tile-actions">
              <button
                type="button"
                class="btn-copy-small"
                @click="copyText(crcResult.combinedHex, '已复制完整报文')"
              >
                复制完整报文
              </button>
              <button
                type="button"
                class="btn-copy-small accent-outline"
                @click="$emit('send-to-parse')"
              >
                带入报文解析
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
