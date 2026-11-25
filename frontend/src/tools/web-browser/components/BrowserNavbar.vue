<!-- BrowserNavbar.vue：内嵌网页浏览器顶部导航栏与地址控制条 -->
<script setup>
defineProps({
  navState: {
    type: Object,
    required: true,
  },
  isStandalone: {
    type: Boolean,
    default: false,
  },
  isMobileMode: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'back',
  'forward',
  'refresh',
  'home',
  'navigate',
  'copy-url',
])
</script>

<template>
  <div class="browser-navbar" :class="{ 'is-mobile-ui': isMobileMode }">
    <!-- 导航基础动作组（支持真实浏览器上一页/下一页/刷新/主页） -->
    <div class="nav-btn-group">
      <button
        class="txt-btn nav-icon-btn"
        :disabled="navState.historyIndex <= 0"
        title="后退到上一页"
        @click="emit('back')"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="15 18 9 12 15 6" />
        </svg>
      </button>

      <button
        class="txt-btn nav-icon-btn"
        :disabled="navState.historyIndex >= navState.historyStack.length - 1"
        title="前进到下一页"
        @click="emit('forward')"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="9 18 15 12 9 6" />
        </svg>
      </button>

      <button
        class="txt-btn nav-icon-btn"
        :class="{ rotating: navState.loading }"
        title="刷新当前页面"
        @click="emit('refresh')"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
          <path d="M3 3v5h5" />
          <path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16" />
          <path d="M16 21h5v-5" />
        </svg>
      </button>

      <button
        class="txt-btn nav-icon-btn"
        title="回到常用主页"
        @click="emit('home')"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
          <polyline points="9 22 9 12 15 12 15 22" />
        </svg>
      </button>
    </div>

    <!-- 智能地址栏（弹性自适应填充） -->
    <div class="address-bar-wrap">
      <select v-model="navState.searchEngine" class="engine-select" title="选择默认搜索引擎">
        <option value="bing">必应</option>
        <option value="baidu">百度</option>
        <option value="google">谷歌</option>
      </select>

      <input
        v-model="navState.inputUrl"
        type="text"
        class="address-input"
        placeholder="输入网址或搜索词，回车前往…"
        @keyup.enter="emit('navigate', navState.inputUrl)"
      />

      <button v-if="navState.inputUrl" class="address-inline-btn clear-btn" title="清空输入" @click="navState.inputUrl = ''">
        <svg class="ui-svg mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round">
          <line x1="18" y1="6" x2="6" y2="18" />
          <line x1="6" y1="6" x2="18" y2="18" />
        </svg>
      </button>

      <button class="go-btn" title="立即前往" @click="emit('navigate', navState.inputUrl)">
        前往
      </button>

      <button class="address-inline-btn copy-btn" title="复制当前网页链接" @click="emit('copy-url', navState.currentUrl)">
        <svg class="ui-svg mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
          <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
        </svg>
      </button>
    </div>

    <!-- 右侧功能区插槽（挂载小屏、深色模式、隐身滑块与更多操作菜单） -->
    <slot name="controls" />
  </div>
</template>
