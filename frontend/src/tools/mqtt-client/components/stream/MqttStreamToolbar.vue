<!-- MQTT 消息流工具栏：方向筛选、主题/关键词搜索、自动滚屏及清空/导出控制 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  logsCount: {
    type: Number,
    default: 0,
  },
  rxCount: {
    type: Number,
    default: 0,
  },
  txCount: {
    type: Number,
    default: 0,
  },
  filterDirection: {
    type: String,
    default: 'all',
  },
  filterTopic: {
    type: String,
    default: '',
  },
  filterKeyword: {
    type: String,
    default: '',
  },
  autoScroll: {
    type: Boolean,
    default: true,
  },
})

const emit = defineEmits([
  'update:filterDirection',
  'update:filterTopic',
  'update:filterKeyword',
  'update:autoScroll',
  'clear-logs',
  'export-logs',
])
</script>

<template>
  <div class="stream-toolbar">
    <!-- 筛选器组 -->
    <div class="filter-group">
      <!-- 方向切换 -->
      <div class="segmented-control">
        <button
          type="button"
          :class="{ active: filterDirection === 'all' }"
          @click="emit('update:filterDirection', 'all')"
        >
          全部 ({{ logsCount }})
        </button>
        <button
          type="button"
          :class="{ active: filterDirection === 'rx' }"
          @click="emit('update:filterDirection', 'rx')"
        >
          接收 RX ({{ rxCount }})
        </button>
        <button
          type="button"
          :class="{ active: filterDirection === 'tx' }"
          @click="emit('update:filterDirection', 'tx')"
        >
          发送 TX ({{ txCount }})
        </button>
      </div>

      <!-- 主题模糊搜索 -->
      <div class="search-input-wrap">
        <input
          :value="filterTopic"
          placeholder="按主题筛选 (Topic)..."
          class="field-input field-sm font-mono"
          @input="emit('update:filterTopic', $event.target.value)"
        />
        <button
          v-if="filterTopic"
          class="btn-clear-input"
          type="button"
          title="清空主题筛选"
          @click="emit('update:filterTopic', '')"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>

      <!-- 关键词搜索 -->
      <div class="search-input-wrap">
        <input
          :value="filterKeyword"
          placeholder="搜索载荷内容..."
          class="field-input field-sm"
          @input="emit('update:filterKeyword', $event.target.value)"
        />
        <button
          v-if="filterKeyword"
          class="btn-clear-input"
          type="button"
          title="清空关键词搜索"
          @click="emit('update:filterKeyword', '')"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>
    </div>

    <!-- 工具按钮组 -->
    <div class="toolbar-actions">
      <label class="checkbox-label auto-scroll-label" title="有新消息时自动滚动到底部">
        <input
          :checked="autoScroll"
          type="checkbox"
          @change="emit('update:autoScroll', $event.target.checked)"
        />
        <span>自动滚屏</span>
      </label>
      <button
        class="btn-secondary btn-sm"
        title="清空当前消息流"
        type="button"
        @click="emit('clear-logs')"
      >
        <IconBase name="trash" :size="13" />
        <span>清空</span>
      </button>
      <button
        class="btn-secondary btn-sm"
        title="导出为 JSON 文件"
        type="button"
        @click="emit('export-logs')"
      >
        <IconBase name="download" :size="13" />
        <span>导出</span>
      </button>
    </div>
  </div>
</template>
