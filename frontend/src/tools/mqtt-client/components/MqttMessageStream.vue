<!-- MQTT 消息流式接收面板：支持主题/内容即时搜索、报文暂停接收、清空、自动滚屏跟随与消息复制引用 -->
<script setup>
import { ref, watch, nextTick, onMounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import MqttStreamToolbar from './stream/MqttStreamToolbar.vue'
import MqttMessageCard from './stream/MqttMessageCard.vue'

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
    <!-- 流式控制工具栏 -->
    <MqttStreamToolbar
      :logs-count="logsCount"
      :rx-count="rxCount"
      :tx-count="txCount"
      :filter-direction="filterDirection"
      :filter-topic="filterTopic"
      :filter-keyword="filterKeyword"
      :auto-scroll="autoScroll"
      @update:filter-direction="emit('update:filterDirection', $event)"
      @update:filter-topic="emit('update:filterTopic', $event)"
      @update:filter-keyword="emit('update:filterKeyword', $event)"
      @update:auto-scroll="emit('update:autoScroll', $event)"
      @clear-logs="emit('clear-logs')"
      @export-logs="emit('export-logs')"
    />

    <!-- 消息流列表 -->
    <div ref="containerRef" class="stream-list-container">
      <div v-if="filteredLogs.length === 0" class="empty-logs-hint">
        <div class="empty-icon">
          <IconBase name="mqtt" :size="34" />
        </div>
        <div>暂无符合条件的消息流</div>
        <div class="empty-sub-tip">请确保已成功连接 Broker，并订阅了相应主题或发布了测试消息</div>
      </div>

      <div v-else class="logs-stream-inner">
        <MqttMessageCard
          v-for="msg in filteredLogs"
          :key="msg.id"
          :msg="msg"
          :payload-mode="getPayloadMode(msg)"
          :topic-color="getTopicColor(msg.topic)"
          @set-payload-mode="(id, mode) => emit('set-payload-mode', id, mode)"
          @copy-payload="(payload) => emit('copy-payload', payload)"
          @quote-publish="(m) => emit('quote-publish', m)"
        />
      </div>
    </div>
  </div>
</template>
