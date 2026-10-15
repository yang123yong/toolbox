<!-- MQTT 消息发布面板：支持发布主题输入、QoS 与 Retain 勾选、JSON 格式化校验及历史发布快捷调用 -->
<script setup>
defineProps({
  publishForm: {
    type: Object,
    required: true,
  },
  autoPublish: {
    type: Object,
    required: true,
  },
  isConnected: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'format-json',
  'minify-json',
  'toggle-auto-publish',
  'publish',
])
</script>

<template>
  <div class="publish-panel-card">
    <div class="publish-header">
      <div class="pub-topic-group">
        <span class="pub-label">发布主题 (Topic):</span>
        <input
          v-model="publishForm.topic"
          placeholder="如 sensor/1/control 或 test/topic"
          class="field-input pub-topic-input font-mono"
        />
      </div>

      <div class="pub-options-group">
        <div class="pub-option-item">
          <span class="opt-label">QoS:</span>
          <select v-model.number="publishForm.qos" class="field-select select-sm">
            <option :value="0">0 (最多一次)</option>
            <option :value="1">1 (至少一次)</option>
            <option :value="2">2 (恰好一次)</option>
          </select>
        </div>

        <label class="checkbox-label retain-opt">
          <input v-model="publishForm.retained" type="checkbox" />
          <span>保留消息 (Retain)</span>
        </label>

        <div class="pub-format-group">
          <span class="opt-label">格式:</span>
          <select v-model="publishForm.format" class="field-select select-sm">
            <option value="json">JSON</option>
            <option value="text">纯文本 (Text)</option>
            <option value="hex">十六进制 (HEX)</option>
          </select>
        </div>

        <!-- JSON 辅助按钮 -->
        <button
          v-if="publishForm.format === 'json'"
          class="btn-subtle btn-sm"
          title="格式化美化 JSON"
          type="button"
          @click="emit('format-json')"
        >
          美化
        </button>
        <button
          v-if="publishForm.format === 'json'"
          class="btn-subtle btn-sm"
          title="压缩为单行"
          type="button"
          @click="emit('minify-json')"
        >
          压缩
        </button>
      </div>
    </div>

    <!-- 载荷输入框 -->
    <div class="publish-editor-area">
      <textarea
        v-model="publishForm.payload"
        placeholder="在此输入待发布的消息载荷 (Payload)，按 Ctrl+Enter 快速发送..."
        class="field-textarea payload-textarea font-mono"
        rows="4"
      ></textarea>
    </div>

    <!-- 底部发布栏 -->
    <div class="publish-footer">
      <!-- 循环定时发布配置 -->
      <div class="auto-pub-config">
        <button
          class="btn-secondary btn-sm"
          :class="{ active: autoPublish.running }"
          type="button"
          @click="emit('toggle-auto-publish')"
        >
          <span>{{ autoPublish.running ? '停止循环发送' : '定时循环发送' }}</span>
        </button>

        <div v-if="autoPublish.running" class="auto-pub-status">
          <span class="pulse-indicator"></span>
          <span class="auto-pub-counter font-mono">已发 {{ autoPublish.sentCount }} 次</span>
        </div>

        <div class="auto-pub-inputs">
          <span class="opt-label">间隔:</span>
          <input
            v-model.number="autoPublish.intervalMs"
            :disabled="autoPublish.running"
            type="number"
            min="100"
            step="500"
            class="field-input field-xs font-mono"
          />
          <span class="unit-text">ms</span>
        </div>
      </div>

      <!-- 主发布按钮 -->
      <div class="publish-action-group">
        <span class="shortcut-tip font-mono">Ctrl + Enter</span>
        <button
          class="btn-primary btn-publish"
          :disabled="!isConnected"
          type="button"
          @click="emit('publish')"
        >
          <svg class="send-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <line x1="22" y1="2" x2="11" y2="13" />
            <polygon points="22 2 15 22 11 13 2 9 22 2" />
          </svg>
          <span>发布消息</span>
        </button>
      </div>
    </div>
  </div>
</template>
