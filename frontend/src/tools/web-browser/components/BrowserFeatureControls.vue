<!-- BrowserFeatureControls.vue：桌面/移动视图切换、网页深色开关、书签开关与更多操作下拉菜单 -->
<script setup>
defineProps({
  modeState: {
    type: Object,
    required: true,
  },
  useProxy: {
    type: Boolean,
    default: true,
  },
  showBookmarks: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'toggle-mobile',
  'toggle-dark',
  'toggle-more-menu',
  'close-more-menu',
  'go-home',
  'toggle-bookmarks',
  'toggle-proxy',
  'open-new-window',
  'open-system-browser',
])
</script>

<template>
  <div class="feature-controls">
    <!-- 书签栏开关 -->
    <button
      class="txt-btn"
      :class="{ 'is-active': showBookmarks }"
      :title="showBookmarks ? '收起书签栏' : '展开书签栏'"
      @click="emit('toggle-bookmarks')"
    >
      <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
      </svg>
      <span class="btn-text">书签</span>
    </button>

    <!-- 桌面/移动视图切换 -->
    <button
      class="txt-btn mobile-mode-btn"
      :class="{ 'is-active': modeState.isMobileMode }"
      :title="modeState.isMobileMode ? '当前为移动端 UA 视图，点击切换回桌面版' : '切换为移动端 UA 视图'"
      @click="emit('toggle-mobile')"
    >
      <svg v-if="modeState.isMobileMode" class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <rect x="5" y="2" width="14" height="20" rx="2" ry="2" />
        <line x1="12" y1="18" x2="12.01" y2="18" />
      </svg>
      <svg v-else class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <rect x="2" y="3" width="20" height="14" rx="2" ry="2" />
        <line x1="8" y1="21" x2="16" y2="21" />
        <line x1="12" y1="17" x2="12" y2="21" />
      </svg>
      <span class="btn-text">{{ modeState.isMobileMode ? '移动版' : '桌面版' }}</span>
    </button>

    <!-- 网页深色模式开关 -->
    <button
      class="txt-btn dark-btn"
      :class="{ 'is-active': modeState.forceDark }"
      :title="modeState.forceDark ? '网页深色模式已开启（点击关闭）' : '开启网页深色模式'"
      @click="emit('toggle-dark')"
    >
      <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
      </svg>
      <span class="btn-text">深色</span>
    </button>

    <!-- 更多操作菜单 -->
    <div class="more-menu-wrapper">
      <button
        class="txt-btn more-btn"
        :class="{ 'is-active': modeState.showMoreMenu }"
        title="更多操作"
        @click.stop="emit('toggle-more-menu')"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="currentColor">
          <circle cx="5" cy="12" r="2" />
          <circle cx="12" cy="12" r="2" />
          <circle cx="19" cy="12" r="2" />
        </svg>
        <span class="btn-text">更多</span>
      </button>

      <div
        v-if="modeState.showMoreMenu"
        class="more-menu-backdrop"
        @click.stop="emit('close-more-menu')"
      ></div>

      <div v-if="modeState.showMoreMenu" class="more-dropdown-panel" @click.stop>
        <div class="dropdown-item" @click="emit('go-home'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
              <polyline points="9 22 9 12 15 12 15 22" />
            </svg>
          </span>
          <span class="d-text">回到主页</span>
        </div>

        <div class="dropdown-item" @click="emit('toggle-proxy'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z" />
              <path d="M12 15l-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z" />
            </svg>
          </span>
          <span class="d-text">{{ useProxy ? '切换为直连模式' : '开启代理穿透模式' }}</span>
        </div>

        <div class="dropdown-item" @click="emit('open-new-window'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" />
              <polyline points="15 3 21 3 21 9" />
              <line x1="10" y1="14" x2="21" y2="3" />
            </svg>
          </span>
          <span class="d-text">在独立窗口打开</span>
        </div>

        <div class="dropdown-item" @click="emit('open-system-browser'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10" />
              <line x1="2" y1="12" x2="22" y2="12" />
              <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" />
            </svg>
          </span>
          <span class="d-text">在系统浏览器中打开</span>
        </div>
      </div>
    </div>
  </div>
</template>
