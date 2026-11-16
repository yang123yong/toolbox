<!-- HTTP 客户端请求 URL 地址栏、请求方法选择与发送操作栏组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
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
  'cancel-request',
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
          <IconBase name="save" :size="14" />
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

      <!-- 发送/取消按钮 (Send / Cancel Button) -->
      <button
        v-if="runner.running"
        class="send-btn cancel-btn"
        title="取消当前请求 (Esc)"
        type="button"
        @click="emit('cancel-request')"
      >
        <span class="send-loading-state">
          <IconBase name="close" :size="13" />
          <span>取消</span>
        </span>
      </button>
      <button
        v-else
        class="send-btn"
        title="发送请求 (Enter / Ctrl+Enter)"
        type="button"
        @click="emit('send-request')"
      >
        <span class="send-normal-state">
          <IconBase name="send" :size="13" />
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
