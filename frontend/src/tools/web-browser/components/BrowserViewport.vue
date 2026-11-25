<!-- BrowserViewport.vue：内嵌网页浏览器主视口容器与 iframe 嵌入 -->
<script setup>
import { ref } from 'vue'

defineProps({
  modeState: {
    type: Object,
    required: true,
  },
  actualIframeSrc: {
    type: String,
    default: '',
  },
  loading: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['iframe-load'])

const iframeRef = ref(null)

defineExpose({
  iframeRef,
})
</script>

<template>
  <div class="browser-viewport-wrapper">
    <div
      class="browser-viewport-frame"
      :class="{
        'force-dark': modeState.forceDark,
        'mobile-viewport-mode': modeState.isMobileMode,
      }"
    >
      <div v-if="loading" class="browser-loading-bar">
        <div class="loading-progress"></div>
      </div>

      <iframe
        v-if="actualIframeSrc"
        ref="iframeRef"
        :src="actualIframeSrc"
        class="embedded-iframe"
        sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-downloads allow-modals"
        @load="emit('iframe-load')"
      ></iframe>

      <div v-else class="empty-browser-placeholder">
        <div class="empty-icon">
          <svg class="ui-svg large" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="12" r="10" />
            <line x1="2" y1="12" x2="22" y2="12" />
            <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" />
          </svg>
        </div>
        <div class="empty-title">在上方输入网址或点击书签开始浏览</div>
        <div class="empty-sub">
          本地代理已就绪，可正常内嵌浏览常见网页并支持书签收藏。
        </div>
      </div>
    </div>
  </div>
</template>
