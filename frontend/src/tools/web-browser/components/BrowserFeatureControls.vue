<!-- BrowserFeatureControls.vue：小屏切换、深色开关、透明度滑块与更多操作下拉菜单 -->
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
  'toggle-immersive',
  'open-new-window',
  'open-system-browser',
  'toggle-scrollbar',
  'toggle-boss',
  'toggle-header-card',
  'auto-refresh-change',
])
</script>

<template>
  <div class="feature-controls">
    <!-- 小屏/宽屏一键切换 -->
    <button
      class="txt-btn mobile-mode-btn"
      :class="{ 'is-active': modeState.isMobileMode }"
      :title="modeState.isMobileMode ? '当前为小屏模式（移动端UA/单栏排版），点击切回宽屏' : '切换为小屏模式（移动端单栏版面，适合独立小窗口与摸鱼阅读）'"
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
      <span class="btn-text">{{ modeState.isMobileMode ? '小屏' : '宽屏' }}</span>
    </button>

    <!-- 强制深色开关 -->
    <button
      class="txt-btn dark-btn"
      :class="{ 'is-active': modeState.forceDark }"
      :title="modeState.forceDark ? '强制深色已开启（点击恢复原网页浅色）' : '强制深色：彻底改变刺眼的网页白色背景，转为舒适深色夜间模式'"
      @click="emit('toggle-dark')"
    >
      <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
      </svg>
      <span class="btn-text">深色</span>
    </button>

    <!-- 摸鱼透明度（内联控制条） -->
    <div class="opacity-control-wrap">
      <button
        class="txt-btn"
        :class="{ 'is-active': modeState.showOpacitySlider || modeState.opacity < 100 }"
        title="调节摸鱼透明度"
        @click="modeState.showOpacitySlider = !modeState.showOpacitySlider"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="6" cy="15" r="4" />
          <circle cx="18" cy="15" r="4" />
          <path d="M14 15a2 2 0 0 0-4 0" />
          <path d="M2.5 13L5 7c.7-1.3 2.1-2 3.5-2h7c1.4 0 2.8.7 3.5 2l2.5 6" />
        </svg>
        <span class="btn-text">隐身{{ modeState.opacity < 100 ? ` (${modeState.opacity}%)` : '' }}</span>
      </button>

      <div v-if="modeState.showOpacitySlider" class="inline-opacity-panel">
        <span class="opacity-val-badge">{{ modeState.opacity }}%</span>
        <input
          v-model.number="modeState.opacity"
          type="range"
          min="20"
          max="100"
          step="5"
          class="opacity-slider"
          title="拖动调节透明度"
        />
        <button
          v-if="modeState.opacity < 100"
          class="opacity-quick-btn"
          title="一键恢复 100% 不透明"
          @click="modeState.opacity = 100"
        >
          100%
        </button>
      </div>
    </div>

    <!-- 更多操作菜单 -->
    <div class="more-menu-wrapper">
      <button
        class="txt-btn more-btn"
        :class="{ 'is-active': modeState.showMoreMenu }"
        title="展开更多操作"
        @click.stop="emit('toggle-more-menu')"
      >
        <svg class="ui-svg" viewBox="0 0 24 24" fill="currentColor">
          <circle cx="5" cy="12" r="2" />
          <circle cx="12" cy="12" r="2" />
          <circle cx="19" cy="12" r="2" />
        </svg>
        <span class="btn-text">更多</span>
      </button>

      <!-- 浮层透明点击拦截遮罩 -->
      <div
        v-if="modeState.showMoreMenu"
        class="more-menu-backdrop"
        @click.stop="emit('close-more-menu')"
      ></div>

      <!-- 更多功能下拉面板 -->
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

        <div class="dropdown-item" @click="emit('toggle-bookmarks'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z" />
            </svg>
          </span>
          <span class="d-text">{{ showBookmarks ? '收起书签栏' : '展开书签栏' }}</span>
        </div>

        <div class="dropdown-item" @click="emit('toggle-proxy'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z" />
              <path d="M12 15l-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z" />
            </svg>
          </span>
          <span class="d-text">{{ useProxy ? '切换为直连模式' : '开启穿透代理模式' }}</span>
        </div>

        <div class="dropdown-item" @click="emit('toggle-immersive'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M8 3H5a2 2 0 0 0-2 2v3m18 0V5a2 2 0 0 0-2-2h-3m0 18h3a2 2 0 0 0 2-2v-3M3 16v3a2 2 0 0 0 2 2h3" />
            </svg>
          </span>
          <span class="d-text">沉浸全屏 (看小说)</span>
        </div>

        <div class="dropdown-item" @click="emit('open-new-window'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" />
              <polyline points="15 3 21 3 21 9" />
              <line x1="10" y1="14" x2="21" y2="3" />
            </svg>
          </span>
          <span class="d-text">弹出为独立小窗口</span>
        </div>

        <div class="dropdown-item" @click="emit('open-system-browser')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10" />
              <line x1="2" y1="12" x2="22" y2="12" />
              <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z" />
            </svg>
          </span>
          <span class="d-text">在系统浏览器中打开</span>
        </div>

        <div class="dropdown-item" @click="emit('toggle-scrollbar'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect x="3" y="3" width="18" height="18" rx="2" />
              <line x1="16" y1="7" x2="16" y2="17" />
            </svg>
          </span>
          <span class="d-text">{{ modeState.hideScrollbar ? '显示极细滚动条' : '完全隐藏滚动条' }}</span>
        </div>

        <div class="dropdown-divider"></div>

        <div class="dropdown-item" @click="emit('toggle-boss'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2" />
            </svg>
          </span>
          <span class="d-text">{{ modeState.isBossMode ? '恢复正常界面' : '老板键一键伪装' }}</span>
        </div>

        <div class="dropdown-item" @click="emit('toggle-header-card'); emit('close-more-menu')">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10" />
              <line x1="12" y1="16" x2="12" y2="12" />
              <line x1="12" y1="8" x2="12.01" y2="8" />
            </svg>
          </span>
          <span class="d-text">{{ modeState.hideHeaderCard ? '展开顶部说明卡片' : '折叠顶部说明卡片' }}</span>
        </div>

        <div class="dropdown-item refresh-dropdown-item">
          <span class="d-icon">
            <svg class="ui-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <circle cx="12" cy="12" r="10" />
              <polyline points="12 6 12 12 16 14" />
            </svg>
          </span>
          <span class="d-text">自动刷新:</span>
          <select
            class="dropdown-select"
            :value="modeState.autoRefreshInterval"
            @change="emit('auto-refresh-change', $event)"
          >
            <option :value="0">关闭</option>
            <option :value="15">15秒</option>
            <option :value="30">30秒</option>
            <option :value="60">1分钟</option>
          </select>
        </div>
      </div>
    </div>
  </div>
</template>
