<!-- MQTT 消息流式接收面板：支持主题/内容即时搜索、报文暂停接收、清空、自动滚屏跟随与消息复制引用 -->
<script setup>
import { ref, watch, nextTick, onMounted } from 'vue'

const props = defineProps({
  filteredLogs: {
    type: Array,
    required: true,
  },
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
  getTopicColor: {
    type: Function,
    required: true,
  },
  getPayloadMode: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:filterDirection',
  'update:filterTopic',
  'update:filterKeyword',
  'update:autoScroll',
  'clear-logs',
  'export-logs',
  'set-payload-mode',
  'copy-payload',
  'quote-publish',
])

const containerRef = ref(null)

function scrollToBottom() {
  nextTick(() => {
    if (containerRef.value) {
      containerRef.value.scrollTop = containerRef.value.scrollHeight
    }
  })
}

// 当新消息进入且开启自动滚屏时，滚到最新
watch(
  () => props.filteredLogs.length,
  (newLen, oldLen) => {
    if (props.autoScroll && newLen > (oldLen || 0)) {
      scrollToBottom()
    }
  }
)

// 当用户勾选自动滚屏时，立刻滚到底部
watch(
  () => props.autoScroll,
  (val) => {
    if (val) {
      scrollToBottom()
    }
  }
)

onMounted(() => {
  if (props.autoScroll) {
    scrollToBottom()
  }
})
</script>

<template>
  <div class="messages-stream-card">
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
            @click="emit('update:filterTopic', '')"
          >
            ✕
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
            @click="emit('update:filterKeyword', '')"
          >
            ✕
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
          清空
        </button>
        <button
          class="btn-secondary btn-sm"
          title="导出为 JSON 文件"
          type="button"
          @click="emit('export-logs')"
        >
          导出
        </button>
      </div>
    </div>

    <!-- 消息流列表 -->
    <div ref="containerRef" class="stream-list-container">
      <div v-if="filteredLogs.length === 0" class="empty-logs-hint">
        <div class="empty-icon">
          <svg viewBox="0 0 24 24" width="34" height="34" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
          </svg>
        </div>
        <div>暂无符合条件的消息流</div>
        <div class="empty-sub-tip">请确保已成功连接 Broker，并订阅了相应主题或发布了测试消息</div>
      </div>

      <div v-else class="logs-stream-inner">
        <div
          v-for="msg in filteredLogs"
          :key="msg.id"
          class="msg-bubble-card"
          :class="msg.direction"
        >
          <!-- 消息卡片头 -->
          <div class="msg-header">
            <div class="msg-header-left">
              <!-- 方向徽章 -->
              <span class="dir-badge" :class="msg.direction">
                {{ msg.direction === 'rx' ? 'RX 接收' : (msg.direction === 'tx' ? 'TX 发送' : 'SYS 系统') }}
              </span>

              <!-- 主题徽标 -->
              <span
                class="topic-badge font-mono"
                :style="{ borderColor: getTopicColor(msg.topic), color: getTopicColor(msg.topic) }"
              >
                {{ msg.topic }}
              </span>

              <!-- QoS 与 Retain 标记 -->
              <span v-if="msg.direction !== 'sys'" class="qos-pill">QoS {{ msg.qos }}</span>
              <span v-if="msg.retained" class="retain-pill">Retain</span>
              <span class="size-pill font-mono">{{ msg.size }} B</span>
            </div>

            <div class="msg-header-right">
              <span class="timestamp-text font-mono">{{ msg.time }}</span>

              <!-- 格式切换器 (JSON/TEXT/HEX) -->
              <div v-if="msg.direction !== 'sys'" class="format-mini-group">
                <button
                  type="button"
                  :class="{ active: getPayloadMode(msg) === 'json' }"
                  @click="emit('set-payload-mode', msg.id, 'json')"
                >
                  JSON
                </button>
                <button
                  type="button"
                  :class="{ active: getPayloadMode(msg) === 'text' }"
                  @click="emit('set-payload-mode', msg.id, 'text')"
                >
                  TEXT
                </button>
                <button
                  type="button"
                  :class="{ active: getPayloadMode(msg) === 'hex' }"
                  @click="emit('set-payload-mode', msg.id, 'hex')"
                >
                  HEX
                </button>
              </div>

              <!-- 动作按钮: 复制 & 引用发布 -->
              <div class="msg-actions">
                <button
                  class="btn-msg-action btn-copy-action"
                  title="复制载荷内容"
                  type="button"
                  @click="emit('copy-payload', msg.payload)"
                >
                  <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
                    <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
                  </svg>
                  <span>复制</span>
                </button>
                <button
                  v-if="msg.direction !== 'sys'"
                  class="btn-msg-action"
                  title="引用此消息到发布区"
                  type="button"
                  @click="emit('quote-publish', msg)"
                >
                  <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <polyline points="9 14 4 9 9 4" />
                    <path d="M20 20v-7a4 4 0 0 0-4-4H4" />
                  </svg>
                  <span>引用</span>
                </button>
              </div>
            </div>
          </div>

          <!-- 消息载荷正文 -->
          <div class="msg-body">
            <!-- JSON 格式预览 -->
            <pre
              v-if="getPayloadMode(msg) === 'json'"
              class="payload-content font-mono json-view"
            >{{ msg.payload }}</pre>

            <!-- 纯文本格式预览 -->
            <pre
              v-else-if="getPayloadMode(msg) === 'text'"
              class="payload-content font-mono text-view"
            >{{ msg.payload }}</pre>

            <!-- HEX 十六进制预览 -->
            <div
              v-else-if="getPayloadMode(msg) === 'hex'"
              class="payload-content font-mono hex-view"
            >{{ msg.hex || msg.payload }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
