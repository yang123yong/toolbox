<!-- MQTT 消息卡片：展示单条上下行报文元信息、格式预览(JSON/TEXT/HEX)与复制/引用动作 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  msg: {
    type: Object,
    required: true,
  },
  payloadMode: {
    type: String,
    default: 'text',
  },
  topicColor: {
    type: String,
    default: 'var(--color-primary, #3b82f6)',
  },
})

const emit = defineEmits([
  'set-payload-mode',
  'copy-payload',
  'quote-publish',
])
</script>

<template>
  <div class="msg-bubble-card" :class="msg.direction">
    <!-- 消息卡片头 -->
    <div class="msg-header">
      <div class="msg-header-left">
        <!-- 方向徽章 -->
        <span class="dir-badge" :class="msg.direction">
          {{ msg.direction === 'rx' ? 'RX 接收' : (msg.direction === 'tx' ? 'TX 发送' : 'SYS 系统') }}
        </span>

        <!-- 主题徽标 -->
        <span
          class="topic-badge font-mono"
          :style="{ borderColor: topicColor, color: topicColor }"
        >
          {{ msg.topic }}
        </span>

        <!-- QoS 与 Retain 标记 -->
        <span v-if="msg.direction !== 'sys'" class="qos-pill">QoS {{ msg.qos }}</span>
        <span v-if="msg.retained" class="retain-pill">Retain</span>
        <span class="size-pill font-mono">{{ msg.size }} B</span>
      </div>

      <div class="msg-header-right">
        <span class="timestamp-text font-mono">{{ msg.time }}</span>

        <!-- 格式切换器 (JSON/TEXT/HEX) -->
        <div v-if="msg.direction !== 'sys'" class="format-mini-group">
          <button
            type="button"
            :class="{ active: payloadMode === 'json' }"
            @click="emit('set-payload-mode', msg.id, 'json')"
          >
            JSON
          </button>
          <button
            type="button"
            :class="{ active: payloadMode === 'text' }"
            @click="emit('set-payload-mode', msg.id, 'text')"
          >
            TEXT
          </button>
          <button
            type="button"
            :class="{ active: payloadMode === 'hex' }"
            @click="emit('set-payload-mode', msg.id, 'hex')"
          >
            HEX
          </button>
        </div>

        <!-- 动作按钮: 复制 & 引用发布 -->
        <div class="msg-actions">
          <button
            class="btn-msg-action btn-copy-action"
            title="复制载荷内容"
            type="button"
            @click="emit('copy-payload', msg.payload)"
          >
            <IconBase name="copy" :size="12" />
            <span>复制</span>
          </button>
          <button
            v-if="msg.direction !== 'sys'"
            class="btn-msg-action"
            title="引用此消息到发布区"
            type="button"
            @click="emit('quote-publish', msg)"
          >
            <IconBase name="undo" :size="12" />
            <span>引用</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 消息载荷正文 -->
    <div class="msg-body">
      <!-- JSON 格式预览 -->
      <pre
        v-if="payloadMode === 'json'"
        class="payload-content font-mono json-view"
      >{{ msg.payload }}</pre>

      <!-- 纯文本格式预览 -->
      <pre
        v-else-if="payloadMode === 'text'"
        class="payload-content font-mono text-view"
      >{{ msg.payload }}</pre>

      <!-- HEX 十六进制预览 -->
      <div
        v-else-if="payloadMode === 'hex'"
        class="payload-content font-mono hex-view"
      >{{ msg.hex || msg.payload }}</div>
    </div>
  </div>
</template>
