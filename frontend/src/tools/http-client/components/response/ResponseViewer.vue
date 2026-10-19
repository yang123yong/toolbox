<!-- HTTP 客户端响应展示与结果分析容器组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import ResponseBar from './ResponseBar.vue'
import ResponseBody from './ResponseBody.vue'
import ResponseCookies from './ResponseCookies.vue'
import ResponseHeaders from './ResponseHeaders.vue'
import ResponseTiming from './ResponseTiming.vue'

defineProps({
  responseResult: {
    type: Object,
    default: null,
  },
  responseTab: {
    type: String,
    required: true,
  },
  responseBodyView: {
    type: String,
    required: true,
  },
  copySuccessMsg: {
    type: String,
    default: '',
  },
  prettyFormattedBody: {
    type: String,
    default: '',
  },
  isImageResponse: {
    type: Boolean,
    default: false,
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

const emit = defineEmits([
  'update:responseTab',
  'update:responseBodyView',
  'copy-text',
  'download-response-body',
])
</script>

<template>
  <section class="response-container">
    <ResponseBar
      :response-result="responseResult"
      :copy-success-msg="copySuccessMsg"
      :get-status-badge-class="getStatusBadgeClass"
      :format-bytes="formatBytes"
      @copy-text="emit('copy-text', $event)"
      @download-response-body="emit('download-response-body')"
    />

    <!-- 响应选项卡 (Body / Headers / Cookies / Timeline) -->
    <div v-if="responseResult" class="response-tabs-header">
      <button
        :class="['resp-tab-btn', { active: responseTab === 'body' }]"
        type="button"
        @click="emit('update:responseTab', 'body')"
      >
        Body
      </button>
      <button
        :class="['resp-tab-btn', { active: responseTab === 'headers' }]"
        type="button"
        @click="emit('update:responseTab', 'headers')"
      >
        Headers ({{ Object.keys(responseResult.headers || {}).length }})
      </button>
      <button
        :class="['resp-tab-btn', { active: responseTab === 'cookies' }]"
        type="button"
        @click="emit('update:responseTab', 'cookies')"
      >
        Cookies ({{ responseResult.cookies?.length || 0 }})
      </button>
      <button
        :class="['resp-tab-btn', { active: responseTab === 'timeline' }]"
        type="button"
        @click="emit('update:responseTab', 'timeline')"
      >
        耗时时序 (Timeline)
      </button>
    </div>

    <!-- 响应内容展示 -->
    <div class="response-body-wrapper">
      <div v-if="!responseResult" class="response-empty-placeholder">
        <div class="empty-icon-wrap">
          <IconBase name="send" :size="32" />
        </div>
        <p>在上方输入 URL 并点击「发送」开始调试接口</p>
        <span class="shortcut-tip">快捷键: 回车 Enter 或 Ctrl + Enter 快速发送</span>
      </div>

      <div v-else-if="!responseResult.success" class="response-error-card">
        <div class="err-icon-wrap">
          <IconBase name="alert" :size="24" />
        </div>
        <div class="err-text">
          <h4>请求失败</h4>
          <p>{{ responseResult.errorMessage }}</p>
        </div>
      </div>

      <!-- 1. Body 视图 -->
      <ResponseBody
        v-else-if="responseTab === 'body'"
        :response-body-view="responseBodyView"
        :response-result="responseResult"
        :is-image-response="isImageResponse"
        :pretty-formatted-body="prettyFormattedBody"
        @update:response-body-view="emit('update:responseBodyView', $event)"
      />

      <!-- 2. Headers 视图 -->
      <ResponseHeaders
        v-else-if="responseTab === 'headers'"
        :headers="responseResult.headers || {}"
      />

      <!-- 3. Cookies 视图 -->
      <ResponseCookies
        v-else-if="responseTab === 'cookies'"
        :cookies="responseResult.cookies"
      />

      <!-- 4. Timeline 视图 -->
      <ResponseTiming
        v-else-if="responseTab === 'timeline'"
        :timing="responseResult.timing"
      />
    </div>
  </section>
</template>
