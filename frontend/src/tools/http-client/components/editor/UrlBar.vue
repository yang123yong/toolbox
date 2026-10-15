<script setup>
import { HTTP_METHODS, METHOD_COLORS } from '../../constants.js'

defineProps({
  currentReq: {
    type: Object,
    required: true,
  },
  activeEnv: {
    type: Object,
    default: null,
  },
  resolvedFullURL: {
    type: String,
    default: '',
  },
  isRelativeUrl: {
    type: Boolean,
    default: false,
  },
  runner: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'handle-save',
  'open-save-as-modal',
  'open-curl-modal',
  'send-request',
  'open-env-modal',
])
</script>

<template>
  <div class="url-bar-section">
    <!-- 顶栏：接口标题与保存操作 -->
    <div class="main-top-toolbar">
      <div class="api-title-input-wrapper">
        <input
          v-model="currentReq.name"
          type="text"
          class="api-title-input"
          placeholder="接口名称 (如: 获取用户详情)"
        />
      </div>
      <div class="top-action-buttons">
        <button class="primary-act-btn save-btn" title="保存当前修改 (Ctrl+S)" @click="emit('handle-save')">
          <svg class="act-icon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"></path>
            <polyline points="17 21 17 13 7 13 7 21"></polyline>
            <polyline points="7 3 7 8 15 8"></polyline>
          </svg>
          <span>保存</span>
        </button>
        <button class="normal-act-btn" title="另存为新接口" @click="emit('open-save-as-modal')">
          另存为...
        </button>
        <button class="normal-act-btn" title="导入或导出 cURL 命令行" @click="emit('open-curl-modal', 'import')">
          cURL 导入/导出
        </button>
      </div>
    </div>

    <!-- 请求栏 (Request Bar: Method + Base URL Badge + URL + Send) -->
    <div class="request-bar-container">
      <!-- Method 下拉选择 -->
      <div class="method-select-box">
        <select
          v-model="currentReq.method"
          class="method-select"
          :style="{ color: METHOD_COLORS[currentReq.method] || '#64748b' }"
        >
          <option v-for="m in HTTP_METHODS" :key="m" :value="m">
            {{ m }}
          </option>
        </select>
      </div>

      <!-- URL 输入组合框 -->
      <div class="url-input-group">
        <span
          v-if="isRelativeUrl && activeEnv?.baseUrl"
          class="base-url-pill"
          :title="`当前项目 Base URL: ${activeEnv.baseUrl} (右上角可随时切换配置)`"
          @click="emit('open-env-modal')"
        >
          {{ activeEnv.baseUrl }}
        </span>
        <input
          v-model="currentReq.url"
          type="text"
          class="url-input font-mono"
          placeholder="输入完整 URL (如 https://...) 或相对路径 (如 /users)"
          @keydown.enter="emit('send-request')"
        />
      </div>

      <!-- 发送按钮 (Send Button) -->
      <button
        class="send-btn"
        :disabled="runner.running"
        title="发送请求 (Enter / Ctrl+Enter)"
        @click="emit('send-request')"
      >
        <span v-if="runner.running" class="send-loading-state">
          <svg class="send-spinner-svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="12" y1="2" x2="12" y2="6"></line>
            <line x1="12" y1="18" x2="12" y2="22"></line>
            <line x1="4.93" y1="4.93" x2="7.76" y2="7.76"></line>
            <line x1="16.24" y1="16.24" x2="19.07" y2="19.07"></line>
            <line x1="2" y1="12" x2="6" y2="12"></line>
            <line x1="18" y1="12" x2="22" y2="12"></line>
            <line x1="4.93" y1="19.07" x2="7.76" y2="16.24"></line>
            <line x1="16.24" y1="7.76" x2="19.07" y2="4.93"></line>
          </svg>
          <span>发送中...</span>
        </span>
        <span v-else class="send-normal-state">
          <svg class="send-icon" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
            <polygon points="5 3 19 12 5 21 5 3"></polygon>
          </svg>
          <span>发送</span>
        </span>
      </button>
    </div>

    <!-- 提示栏 (提示拼接后的完整 URL) -->
    <div v-if="isRelativeUrl && activeEnv?.baseUrl" class="resolved-url-hint">
      <span>实际目标地址：</span>
      <span class="resolved-text font-mono">{{ resolvedFullURL }}</span>
    </div>
  </div>
</template>
