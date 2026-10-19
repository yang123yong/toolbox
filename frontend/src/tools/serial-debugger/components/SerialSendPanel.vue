<!-- SerialSendPanel.vue: 串口发送控制面板，包含 HEX/ASCII 切换、定时连发、校验码计算与大发送按钮。 -->
<script setup>
defineProps({
  sendConfig: {
    type: Object,
    required: true,
  },
  connected: {
    type: Boolean,
    default: false,
  },
  actionLoading: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'toggle-auto-send',
  'append-checksum',
  'send-data',
])

function handleToolbarWheel(e) {
  const el = e.currentTarget
  if (el && e.deltaY !== 0) {
    el.scrollLeft += e.deltaY
  }
}
</script>

<template>
  <div class="send-control-box">
    <!-- 发送控制选项行 -->
    <div class="send-options-toolbar" @wheel.passive="handleToolbarWheel">
      <label class="opt-check">
        <input v-model="sendConfig.hexSend" type="checkbox" />
        <span class="opt-text font-bold">HEX发送</span>
      </label>

      <div class="auto-send-group">
        <label class="opt-check">
          <input
            v-model="sendConfig.autoSend"
            type="checkbox"
            :disabled="!connected"
            @change="emit('toggle-auto-send')"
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
          title="计算校验码并追加到输入框末尾"
          @click="emit('append-checksum')"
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
        @keydown.ctrl.enter.prevent="emit('send-data')"
      ></textarea>

      <!-- 经典 SSCOM 大发送按钮 -->
      <button
        type="button"
        class="sscom-send-btn"
        :disabled="!connected || actionLoading"
        title="发送当前数据帧 (Ctrl+Enter)"
        @click="emit('send-data')"
      >
        <span class="send-text">发 送</span>
      </button>
    </div>
  </div>
</template>
