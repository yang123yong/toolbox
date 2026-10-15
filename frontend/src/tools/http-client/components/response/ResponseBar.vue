<script setup>
defineProps({
  responseResult: {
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
          <svg class="metric-icon" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10"></circle>
            <polyline points="12 6 12 12 16 14"></polyline>
          </svg>
          <span>{{ responseResult.timing?.totalDurationMs || 0 }} ms</span>
        </span>
        <span class="metric-pill">
          <svg class="metric-icon" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"></path>
            <polyline points="3.27 6.96 12 12.01 20.73 6.96"></polyline>
            <line x1="12" y1="22.08" x2="12" y2="12"></line>
          </svg>
          <span>{{ formatBytes(responseResult.bodyBytes) }}</span>
        </span>
      </template>
      <span v-else class="resp-idle-text">未发送请求</span>
    </div>

    <div v-if="responseResult" class="resp-action-group">
      <button class="resp-act-btn" title="复制响应 Body 到剪贴板" @click="emit('copy-text', responseResult.bodyText)">
        <svg class="btn-svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
          <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
        </svg>
        <span>复制响应</span>
      </button>
      <button class="resp-act-btn" title="保存响应 Body 为文件" @click="emit('download-response-body')">
        <svg class="btn-svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
          <polyline points="7 10 12 15 17 10"></polyline>
          <line x1="12" y1="15" x2="12" y2="3"></line>
        </svg>
        <span>另存文件</span>
      </button>
      <span v-if="copySuccessMsg" class="copy-tip-msg">{{ copySuccessMsg }}</span>
    </div>
  </div>
</template>
