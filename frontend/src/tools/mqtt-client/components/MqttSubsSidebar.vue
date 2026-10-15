<!-- MQTT 主题订阅侧边栏组件：展示订阅主题清单、QoS 级别徽章、专属主题色彩圆盘与快捷取消订阅操作 -->
<script setup>
defineProps({
  subscriptions: {
    type: Array,
    required: true,
  },
  filterTopic: {
    type: String,
    default: '',
  },
  quickSubTopics: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits([
  'open-add-modal',
  'update:filterTopic',
  'subscribe-quick',
  'unsubscribe',
])
</script>

<template>
  <aside class="sidebar-subs-card">
    <div class="sidebar-header">
      <div class="sidebar-title">
        <span>主题订阅 (Subscriptions)</span>
        <span class="count-badge">{{ subscriptions.length }}</span>
      </div>
      <button class="btn-primary btn-sm" type="button" @click="emit('open-add-modal')">
        + 新增订阅
      </button>
    </div>

    <!-- 订阅列表 -->
    <div class="subs-list-wrap">
      <div v-if="subscriptions.length === 0" class="empty-subs-hint">
        <div class="empty-icon">
          <svg viewBox="0 0 24 24" width="32" height="32" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
            <path d="M4.93 19.07a10 10 0 0 1 0-14.14M19.07 4.93a10 10 0 0 1 0 14.14"/>
            <path d="M7.76 16.24a6 6 0 0 1 0-8.48M16.24 7.76a6 6 0 0 1 0 8.48"/>
            <circle cx="12" cy="12" r="2" fill="currentColor"/>
          </svg>
        </div>
        <div>暂无订阅主题</div>
        <div class="empty-sub-tip">点击右上角「+ 新增订阅」或下方快捷主题开始接收消息</div>

        <div class="quick-subs-box">
          <div class="quick-title">快捷预设主题:</div>
          <div class="quick-chips">
            <button
              v-for="q in quickSubTopics"
              :key="q.topic"
              class="quick-chip font-mono"
              type="button"
              @click="emit('subscribe-quick', q.topic)"
            >
              {{ q.topic }}
            </button>
          </div>
        </div>
      </div>

      <div v-else class="subs-list">
        <div
          v-for="sub in subscriptions"
          :key="sub.topic"
          class="sub-item-card"
          :class="{ active: filterTopic === sub.topic }"
          @click="emit('update:filterTopic', filterTopic === sub.topic ? '' : sub.topic)"
        >
          <div class="sub-item-left">
            <span class="color-dot" :style="{ backgroundColor: sub.color || '#39c5bb' }"></span>
            <div class="sub-info">
              <div class="sub-topic-name font-mono" :title="sub.topic">{{ sub.topic }}</div>
              <div class="sub-meta">
                <span class="qos-tag">QoS {{ sub.qos }}</span>
                <span class="msg-count-tag">{{ sub.msgCount || 0 }} 条消息</span>
              </div>
            </div>
          </div>
          <div class="sub-item-actions" @click.stop>
            <button
              class="btn-icon-danger"
              title="取消订阅"
              type="button"
              @click="emit('unsubscribe', sub.topic)"
            >
              ✕
            </button>
          </div>
        </div>
      </div>
    </div>
  </aside>
</template>
