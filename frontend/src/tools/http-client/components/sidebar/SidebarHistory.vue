<script setup>
import { METHOD_COLORS } from '../../constants.js'

defineProps({
  currentProjectHistory: {
    type: Array,
    required: true,
  },
  getStatusBadgeClass: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['load-history-item', 'clear-history'])
</script>

<template>
  <div class="sidebar-history-view">
    <div class="history-top-bar">
      <span>最近请求</span>
      <button v-if="currentProjectHistory.length > 0" class="ghost-link danger" @click="emit('clear-history')">
        <svg class="btn-svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <polyline points="3 6 5 6 21 6"></polyline>
          <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
        </svg>
        <span>清空</span>
      </button>
    </div>
    <div class="history-scroll-wrapper">
      <div v-if="currentProjectHistory.length === 0" class="tree-empty-tip">
        暂无历史记录。发送请求后将自动记录
      </div>
      <div
        v-for="item in currentProjectHistory"
        :key="item.id"
        class="history-item-row"
        @click="emit('load-history-item', item)"
      >
        <div class="history-left">
          <span
            class="method-badge small"
            :style="{ color: METHOD_COLORS[item.method] || '#64748b' }"
          >
            {{ item.method }}
          </span>
          <span class="hist-url" :title="item.url">{{ item.url }}</span>
        </div>
        <div class="history-right">
          <span :class="['hist-code', getStatusBadgeClass(item.statusCode)]">
            {{ item.statusCode || 'ERR' }}
          </span>
          <span class="hist-time">{{ item.durationMs }}ms</span>
        </div>
      </div>
    </div>
  </div>
</template>
