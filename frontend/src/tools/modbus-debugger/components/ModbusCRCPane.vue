<!-- ModbusCRCPane.vue: 独立 Modbus CRC-16 校验计算与完整报文追加生成器 -->
<script setup>
import { useToast } from '@/composables/useToast.js'

defineProps({
  crcInput: {
    type: String,
    default: '',
  },
  crcResult: {
    type: Object,
    default: null,
  },
})

defineEmits(['update:crcInput'])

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
</template>
