<!-- HTTP 客户端响应状态、耗时、数据包大小统计与复制保存工具条组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  responseResult: {
    type: Object,
    default: null,
  },
  runner: {
    type: Object,
    default: null,
  },
  copySuccessMsg: {
    type: String,
    default: '',
  },
  getStatusBadgeClass: {
    type: Function,
    required: true,
  },
  formatBytes: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['copy-text', 'download-response-body'])
</script>

<template>
  <div class="response-header-bar">
    <div class="resp-status-group">
      <span class="resp-label">Response:</span>
      <template v-if="responseResult">
        <span :class="['status-code-badge', getStatusBadgeClass(responseResult.statusCode)]">
          {{ responseResult.statusCode }} {{ responseResult.statusText }}
        </span>
        <span class="metric-pill">
          <IconBase name="clock" :size="12" />
          <span>{{ responseResult.timing?.totalDurationMs || 0 }} ms</span>
        </span>
        <span class="metric-pill">
          <IconBase name="package" :size="12" />
          <span>{{ formatBytes(responseResult.bodyBytes) }}</span>
        </span>
      </template>
      <span v-else-if="runner?.running" class="resp-running-text">
        <IconBase name="refresh" :size="12" class="spin-icon" />
        <span>正在请求中...</span>
      </span>
      <span v-else class="resp-idle-text">未发送请求</span>
    </div>

    <div v-if="responseResult" class="resp-action-group">
      <button class="resp-act-btn" title="复制响应 Body 到剪贴板" @click="emit('copy-text', responseResult.bodyText)">
        <IconBase name="copy" :size="12" />
        <span>复制响应</span>
      </button>
      <button class="resp-act-btn" title="保存响应 Body 为文件" @click="emit('download-response-body')">
        <IconBase name="download" :size="12" />
        <span>另存文件</span>
      </button>
      <span v-if="copySuccessMsg" class="copy-tip-msg">{{ copySuccessMsg }}</span>
    </div>
  </div>
</template>
