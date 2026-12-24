<!-- LogLinesView.vue: 日志行虚拟列表（固定行高渲染、级别着色、关键字高亮、双击复制与翻页控制） -->
<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { ROW_HEIGHT, computeVisibleRange, levelOf, splitHighlight } from '../utils/logBuffer.js'

const props = defineProps({
  lines: {
    type: Array,
    default: () => [],
  },
  loading: {
    type: Boolean,
    default: false,
  },
  loadingOlder: {
    type: Boolean,
    default: false,
  },
  hasMoreBefore: {
    type: Boolean,
    default: false,
  },
  limitReached: {
    type: Boolean,
    default: false,
  },
  errorMsg: {
    type: String,
    default: '',
  },
  selectedNo: {
    type: Number,
    default: 0,
  },
  matchNo: {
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
  follow: {
    type: Boolean,
    default: false,
  },
  hasMeta: {
    type: Boolean,
    default: false,
  },
  recentPaths: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['load-older', 'copy-line', 'select-line', 'select-file', 'open-path', 'back-to-tail'])

const scrollRef = ref(null)
const scrollTop = ref(0)
const viewportHeight = ref(600)
const notAtBottom = ref(false)
let resizeObserver = null

const total = computed(() => props.lines.length)

const range = computed(() => computeVisibleRange(scrollTop.value, viewportHeight.value, ROW_HEIGHT, total.value, 8))

const visibleRows = computed(() => {
  const rows = []
  const { start, end } = range.value
  for (let i = start; i < end; i += 1) {
    const line = props.lines[i]
    if (!line) continue
    rows.push({
      line,
      level: levelOf(line.text),
      segments: splitHighlight(line.text, props.keyword, {
        regex: props.useRegex,
        caseSensitive: props.caseSensitive,
      }),
    })
  }
  return rows
})

const showBackToBottom = computed(() => props.hasMeta && !props.loading && props.lines.length > 0 && notAtBottom.value)

function syncMetrics() {
  const el = scrollRef.value
  if (!el) return
  viewportHeight.value = el.clientHeight || viewportHeight.value
  scrollTop.value = el.scrollTop
  notAtBottom.value = el.scrollHeight - el.scrollTop - el.clientHeight > 40
}

function onScroll() {
  syncMetrics()
}

function rowClasses(row) {
  return [
    row.level ? `lv-${row.level}` : '',
    {
      selected: row.line.no === props.selectedNo,
      match: row.line.no === props.matchNo,
      truncated: row.line.truncated,
    },
  ]
}

function handleDblClick(line) {
  emit('copy-line', line)
}

function scrollToBottom() {
  const el = scrollRef.value
  if (!el) return
  el.scrollTop = el.scrollHeight
  syncMetrics()
}

function scrollToLine(no) {
  const idx = props.lines.findIndex((line) => line.no === no)
  const el = scrollRef.value
  if (idx < 0 || !el) return
  const target = Math.max(0, idx * ROW_HEIGHT - el.clientHeight / 2 + ROW_HEIGHT / 2)
  el.scrollTop = target
  syncMetrics()
}

function captureScroll() {
  const el = scrollRef.value
  if (!el) return null
  return { scrollTop: el.scrollTop, scrollHeight: el.scrollHeight }
}

function restoreScroll(prev) {
  const el = scrollRef.value
  if (!el || !prev) return
  el.scrollTop = prev.scrollTop + (el.scrollHeight - prev.scrollHeight)
  syncMetrics()
}

function isAtBottom() {
  const el = scrollRef.value
  if (!el) return true
  return el.scrollHeight - el.scrollTop - el.clientHeight < ROW_HEIGHT * 2
}

onMounted(() => {
  syncMetrics()
  const el = scrollRef.value
  if (el && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      syncMetrics()
    })
    resizeObserver.observe(el)
  }
})

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
})

defineExpose({
  scrollToBottom,
  scrollToLine,
  captureScroll,
  restoreScroll,
  isAtBottom,
})
</script>

<template>
  <div class="log-viewer-pane">
    <!-- 加载态：打开文件或统计行数 -->
    <div v-if="loading && lines.length === 0" class="log-state">
      <span class="log-spinner"></span>
      <span>正在打开日志并统计行数…</span>
    </div>

    <!-- 错误态 -->
    <div v-else-if="errorMsg && lines.length === 0" class="log-state log-state-error">
      <IconBase name="alert-circle" :size="28" />
      <span class="log-state-text">{{ errorMsg }}</span>
      <button class="ghost small" type="button" @click="emit('select-file')">
        <IconBase name="folder-open" :size="14" />重新选择文件
      </button>
    </div>

    <!-- 空状态：欢迎页 -->
    <div v-else-if="!hasMeta" class="log-welcome">
      <div class="log-welcome-icon">
        <IconBase name="file" :size="34" />
      </div>
      <h3>打开 GB 级日志文件</h3>
      <p>按块从文件尾部流式读取，不把整个文件载入内存；支持关键字 / 正则搜索、实时跟踪与 UTF-8 / GBK 自动识别。</p>
      <button class="log-welcome-btn" type="button" @click="emit('select-file')">
        <IconBase name="folder-open" :size="15" />选择日志文件
      </button>
      <div v-if="recentPaths.length" class="log-recent">
        <span class="log-recent-title">最近打开</span>
        <button
          v-for="p in recentPaths"
          :key="p"
          class="log-recent-item"
          type="button"
          :title="p"
          @click="emit('open-path', p)"
        >
          <IconBase name="history" :size="13" /><span>{{ p }}</span>
        </button>
      </div>
      <p class="log-welcome-tip">也可以在顶部输入框直接粘贴完整路径后回车；暂不支持 UTF-16 与二进制文件。</p>
    </div>

    <!-- 日志内容 -->
    <template v-else>
      <div v-if="hasMoreBefore && !limitReached" class="log-more-bar">
        <button class="ghost small" type="button" :disabled="loadingOlder" @click="emit('load-older')">
          <IconBase name="arrow-up" :size="13" />{{ loadingOlder ? '加载中…' : '加载更早的日志' }}
        </button>
        <span class="log-more-hint">当前起始行：第 {{ lines[0]?.no }} 行</span>
      </div>
      <div v-else-if="limitReached" class="log-more-bar">
        <span class="log-more-hint">已加载 {{ lines.length }} 行（内存上限），更早内容请使用搜索定位</span>
      </div>

      <div class="log-scroll-wrap">
        <div ref="scrollRef" class="log-scroll" @scroll.passive="onScroll">
          <div :style="{ height: range.start * ROW_HEIGHT + 'px' }"></div>
          <div
            v-for="row in visibleRows"
            :key="row.line.no"
            class="log-row"
            :class="rowClasses(row)"
            @click="emit('select-line', row.line.no)"
            @dblclick="handleDblClick(row.line)"
          >
            <span class="log-no">{{ row.line.no }}</span>
            <span class="log-text"><template v-for="(seg, i) in row.segments" :key="i"><mark v-if="seg.hit" class="log-hit">{{ seg.text }}</mark><template v-else>{{ seg.text }}</template></template></span>
          </div>
          <div :style="{ height: Math.max(0, total - range.end) * ROW_HEIGHT + 'px' }"></div>
        </div>

        <div v-if="loading" class="log-overlay">
          <span class="log-spinner"></span>加载中…
        </div>

        <button
          v-if="showBackToBottom"
          class="ghost small log-back-bottom"
          type="button"
          title="重新加载文件末尾"
          @click="emit('back-to-tail')"
        >
          <IconBase name="arrow-down" :size="13" />回到末尾
        </button>
      </div>
    </template>
  </div>
</template>
