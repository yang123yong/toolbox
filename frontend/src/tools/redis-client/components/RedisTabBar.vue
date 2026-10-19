<!-- RedisTabBar.vue: Redis 客户端主工作区选项卡标签栏与自动轮询刷新控制条 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  openTabs: {
    type: Array,
    required: true,
  },
  activeRightTabId: {
    type: String,
    default: '',
  },
  autoRefreshServer: {
    type: Boolean,
    default: false,
  },
  isAutoRefreshing: {
    type: Boolean,
    default: false,
  },
  autoRefreshInterval: {
    type: Number,
    default: 3,
  },
})

const emit = defineEmits([
  'select',
  'close',
  'contextmenu',
  'toggleAutoRefresh',
])
</script>

<template>
  <div v-if="openTabs.length > 0" class="ardm-tabs-header">
    <div class="tabs-scroll-area">
      <div
        v-for="t in openTabs"
        :key="t.id"
        :class="['ardm-tab-pill', { active: activeRightTabId === t.id }]"
        @click="emit('select', t)"
        @contextmenu.prevent="emit('contextmenu', $event, t)"
      >
        <span class="tab-pill-icon">
          <!-- Info 页面图标 -->
          <svg v-if="t.type === 'info'" class="tab-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
            <polyline points="9 22 9 12 15 12 15 22"></polyline>
          </svg>
          <!-- Key 详情图标 -->
          <svg v-else-if="t.type === 'key'" class="tab-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"></path>
          </svg>
          <!-- CLI 终端图标 -->
          <svg v-else class="tab-svg-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="4 17 10 11 4 5"></polyline>
            <line x1="12" y1="19" x2="20" y2="19"></line>
          </svg>
        </span>
        <span class="tab-pill-title font-mono">{{ t.title }}</span>
        <button
          v-if="t.closable"
          class="tab-pill-close"
          title="关闭标签页"
          @click.stop="emit('close', t.id)"
        >
          <svg class="tab-close-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
      </div>
    </div>

    <!-- Auto Refresh 动态轮询开关 -->
    <div class="auto-refresh-switch">
      <label :class="['auto-ref-label', { active: autoRefreshServer }]">
        <span v-if="isAutoRefreshing" class="refresh-live-spin"><IconBase name="refresh" :size="12" /></span>
        <span>实时刷新</span>
        <span v-if="autoRefreshServer" class="refresh-cycle-badge font-mono">{{ autoRefreshInterval }}s</span>
      </label>
      <label class="switch-control">
        <input
          :checked="autoRefreshServer"
          type="checkbox"
          @change="emit('toggleAutoRefresh', $event.target.checked)"
        />
        <span class="slider-thumb"></span>
      </label>
    </div>
  </div>
</template>
