<!-- BrowserViewport.vue：主浏览视口容器、iframe 嵌入与老板键伪装终端 -->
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

const emit = defineEmits([
  'toggle-immersive',
  'toggle-boss',
  'iframe-load',
])

const iframeRef = ref(null)

defineExpose({
  iframeRef,
})
</script>

<template>
  <!-- 沉浸全屏看小说模式：右下角悬浮退出胶囊 -->
  <div v-if="modeState.isImmersive" class="immersive-bottom-exit">
    <button class="exit-capsule-btn" title="退出沉浸全屏模式 (按 Esc 或点击)" @click="emit('toggle-immersive')">
      <svg class="ui-svg mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
        <line x1="18" y1="6" x2="6" y2="18" />
        <line x1="6" y1="6" x2="18" y2="18" />
      </svg>
      <span>退出全屏</span>
    </button>
  </div>

  <!-- 主浏览视口区域（100% 自适应充满，不留任何黑边或多余边框） -->
  <div class="browser-viewport-wrapper" :style="{ opacity: modeState.opacity / 100 }">
    <!-- 老板键伪装覆盖界面 -->
    <div v-if="modeState.isBossMode" class="boss-camouflage-view" @click="emit('toggle-boss')">
      <div class="cam-terminal-header">
        <span class="cam-dot red"></span>
        <span class="cam-dot yellow"></span>
        <span class="cam-dot green"></span>
        <span class="cam-title">Administrator: Windows PowerShell (toolbox worker daemon)</span>
      </div>
      <div class="cam-terminal-body">
        <p class="cam-line">[INFO] 2026-09-22 - Loading core runtime pipeline...</p>
        <p class="cam-line">[INFO] Initializing RPC connection to cluster node [127.0.0.1:9040]</p>
        <p class="cam-line">[OK] Memory pool allocated: 256MB heap, 16 worker goroutines active.</p>
        <p class="cam-line">[DEBUG] Socket protocol verified. Network telemetry streaming...</p>
        <p class="cam-line">[INFO] Building dependency tree: 147 assets compiled in 218ms.</p>
        <p class="cam-line prompt">&gt; System diagnostic task running normally... <span class="blink">_</span></p>
      </div>
      <div class="cam-hint">（已启用一键紧急伪装，点击任意位置或右上角“恢复”切回）</div>
    </div>

    <!-- 纯净网页浏览视口（支持强制深色与小屏模式） -->
    <div
      v-else
      class="browser-viewport-frame"
      :class="{
        'force-dark': modeState.forceDark,
        'mobile-viewport-mode': modeState.isMobileMode,
      }"
    >
      <!-- 加载指示条 -->
      <div v-if="loading" class="browser-loading-bar">
        <div class="loading-progress"></div>
      </div>

      <!-- 网页主 iframe -->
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
          智能穿透代理已准备就绪，已自动解除各大网站的 X-Frame-Options 限制并支持平滑翻页。
        </div>
      </div>
    </div>
  </div>
</template>
