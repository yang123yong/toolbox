<!-- LogSearchPanel.vue: 搜索结果侧栏（匹配列表、扫描进度、加载更多与定位跳转） -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { formatBytes, splitHighlight } from '../utils/logBuffer.js'

const props = defineProps({
  results: {
    type: Array,
    default: () => [],
  },
  searching: {
    type: Boolean,
    default: false,
  },
  done: {
    type: Boolean,
    default: false,
  },
  hasMore: {
    type: Boolean,
    default: false,
  },
  limitReached: {
    type: Boolean,
    default: false,
  },
  scanned: {
    type: Number,
    default: 0,
  },
  totalBytes: {
    type: Number,
    default: 0,
  },
  keyword: {
    type: String,
    default: '',
  },
  useRegex: {
    type: Boolean,
    default: false,
  },
  caseSensitive: {
    type: Boolean,
    default: false,
  },
  lastMatchNo: {
    type: Number,
    default: 0,
  },
})

const emit = defineEmits(['jump', 'more', 'close'])

const scanPercent = computed(() => {
  if (!props.totalBytes) return 0
  return Math.min(100, Math.round((props.scanned / props.totalBytes) * 100))
})

const decorated = computed(() => props.results.map((item) => ({
  item,
  segments: splitHighlight(item.text, props.keyword, { regex: props.useRegex, caseSensitive: props.caseSensitive }),
})))
</script>

<template>
  <aside class="log-search-panel">
    <header class="log-panel-head">
      <div class="log-panel-title">
        搜索结果
        <span class="log-panel-count">{{ results.length }}{{ hasMore ? '+' : '' }}</span>
      </div>
      <button class="icon-btn log-panel-close" type="button" title="关闭搜索结果" @click="emit('close')">
        <IconBase name="close" :size="14" />
      </button>
    </header>

    <div v-if="totalBytes > 0" class="log-panel-progress">
      <div class="log-progress-track">
        <div class="log-progress-fill" :style="{ width: scanPercent + '%' }"></div>
      </div>
      <span>已扫描 {{ scanPercent }}%（{{ formatBytes(scanned) }} / {{ formatBytes(totalBytes) }}）</span>
    </div>

    <div v-if="results.length === 0 && !searching && done" class="log-panel-empty">未找到匹配内容</div>
    <div v-else class="log-panel-list">
      <button
        v-for="row in decorated"
        :key="row.item.no + '-' + row.item.off"
        class="log-result-item"
        :class="{ active: row.item.no === lastMatchNo }"
        type="button"
        :title="'点击定位到第 ' + row.item.no + ' 行'"
        @click="emit('jump', row.item)"
      >
        <span class="log-result-no">{{ row.item.no }}</span>
        <span class="log-result-text"><template v-for="(seg, i) in row.segments" :key="i"><mark v-if="seg.hit" class="log-hit">{{ seg.text }}</mark><template v-else>{{ seg.text }}</template></template></span>
      </button>
      <div v-if="searching" class="log-panel-loading">
        <span class="log-spinner"></span>正在扫描…
      </div>
    </div>

    <footer class="log-panel-foot">
      <button v-if="hasMore && !limitReached" class="ghost small" type="button" :disabled="searching" @click="emit('more')">
        加载更多结果
      </button>
      <span v-else-if="limitReached" class="log-panel-hint">已达 {{ results.length }} 条上限，可细化关键字后重新搜索</span>
      <span v-else-if="done" class="log-panel-hint">已扫描完整个文件</span>
    </footer>
  </aside>
</template>
