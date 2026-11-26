<!-- SerialReceivePanel.vue: 串口数据接收窗口，支持时间戳分包流、连续原始流及 HEX 编码显示。 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  logs: {
    type: Array,
    required: true,
  },
  receiveConfig: {
    type: Object,
    required: true,
  },
})

const containerRef = defineModel('containerRef')
const { copy } = useClipboard()

function formatContinuousPiece(log) {
  if (log.direction === 'sys') {
    return `\n[SYS] ${log.text || log.hex || ''}\n`
  }
  return props.receiveConfig.hexDisplay ? (log.hex ? `${log.hex} ` : '') : (log.text || '')
}
</script>

<template>
  <div class="sscom-receive-panel">
    <div ref="containerRef" class="receive-screen">
      <!-- 空状态引导提示（完全清剿 Emoji，使用矢量图标） -->
      <div v-if="logs.length === 0" class="empty-screen-hint">
        <span class="empty-icon">
          <IconBase name="plug" :size="32" />
        </span>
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
            title="复制此包数据"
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
        >{{ formatContinuousPiece(log) }}</span>
      </div>
    </div>
  </div>
</template>
