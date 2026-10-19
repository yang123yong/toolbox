<!-- SerialStatusBar.vue: 串口底部状态栏，实时展示串口连接状态、参数概要、RX/TX 字节统计与计数复位。 -->
<script setup>
defineProps({
  serialState: {
    type: Object,
    required: true,
  },
  formatBytes: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['reset-counts'])
</script>

<template>
  <div class="sscom-statusbar">
    <div class="status-left">
      <span class="com-indicator" :class="{ active: serialState.connected }">
        <span class="status-bullet" :class="{ online: serialState.connected }"></span>
        <span>{{ serialState.connected ? `已打开 ${serialState.port}` : '串口未打开' }}</span>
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
      <button
        type="button"
        class="reset-count-btn"
        title="清零当前收发统计字节数"
        @click="emit('reset-counts')"
      >
        复位计数
      </button>
    </div>
  </div>
</template>
