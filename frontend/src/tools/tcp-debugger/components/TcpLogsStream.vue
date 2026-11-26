<!-- TcpLogsStream.vue: TCP 通信交互日志流展示面板，支持客户端/服务端模式独立展示、收发方向筛选、格式切换与单条复制 -->
<script setup>
import { ref, watch, nextTick } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  activeMode: {
    type: String,
    default: 'client',
  },
  logs: {
    type: Array,
    default: () => [],
  },
  totalCount: {
    type: Number,
    default: 0,
  },
  directionFilter: {
    type: String,
    required: true,
  },
  displayFormat: {
    type: String,
    required: true,
  },
  autoScroll: {
    type: Boolean,
    default: true,
  },
  getLogText: {
    type: Function,
    required: true,
  },
  getLogHex: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:displayFormat',
  'update:directionFilter',
  'update:autoScroll',
  'clear-logs',
  'export-logs',
  'copy-log',
])

const logsContainerEl = ref(null)

function scrollToBottom(force = false) {
  nextTick(() => {
    if (logsContainerEl.value && (props.autoScroll || force)) {
      logsContainerEl.value.scrollTop = logsContainerEl.value.scrollHeight
    }
  })
}

// 监听日志列表数量、当前模式、筛选方向、展示格式的变化，并在允许自动滚动时顺畅推至底部
watch(
  () => [props.logs.length, props.activeMode, props.directionFilter, props.displayFormat],
  ([newLen], [oldLen]) => {
    if (props.autoScroll) {
      scrollToBottom(newLen !== oldLen)
    }
  }
)

function handleAutoScrollChange(event) {
  const isChecked = event.target.checked
  emit('update:autoScroll', isChecked)
  if (isChecked) {
    scrollToBottom(true)
  }
}

defineExpose({
  scrollToBottom,
})
</script>

<template>
  <div class="card-box logs-card">
    <div class="logs-header">
      <div class="logs-title">
        <IconBase :name="activeMode === 'server' ? 'server' : 'monitor'" :size="16" />
        <span>{{ activeMode === 'server' ? '服务端交互日志流' : '客户端交互日志流' }}</span>
        <span class="log-count-badge">
          {{ directionFilter !== 'all' ? `${logs.length} / ${totalCount} 条` : `${logs.length} 条` }}
        </span>
      </div>

      <div class="logs-actions">
        <!-- 1. 方向筛选 (全部 / 接收 / 发送 / 系统) -->
        <div class="filter-pill-group">
          <span class="filter-hint">方向:</span>
          <button
            type="button"
            class="filter-pill-btn"
            :class="{ active: directionFilter === 'all' }"
            @click="$emit('update:directionFilter', 'all')"
          >
            全部
          </button>
          <button
            type="button"
            class="filter-pill-btn rx-filter"
            :class="{ active: directionFilter === 'rx' }"
            @click="$emit('update:directionFilter', 'rx')"
          >
            <IconBase name="arrow-down" :size="11" />
            <span>接收</span>
          </button>
          <button
            type="button"
            class="filter-pill-btn tx-filter"
            :class="{ active: directionFilter === 'tx' }"
            @click="$emit('update:directionFilter', 'tx')"
          >
            <IconBase name="arrow-up" :size="11" />
            <span>发送</span>
          </button>
          <button
            type="button"
            class="filter-pill-btn sys-filter"
            :class="{ active: directionFilter === 'sys' }"
            @click="$emit('update:directionFilter', 'sys')"
          >
            <IconBase name="activity" :size="11" />
            <span>系统</span>
          </button>
        </div>

        <!-- 2. 数据格式选择 (混合 / 文本 / HEX) -->
        <div class="display-format-selector">
          <button
            type="button"
            class="filter-pill-btn"
            :class="{ active: displayFormat === 'both' }"
            @click="$emit('update:displayFormat', 'both')"
          >
            混合模式
          </button>
          <button
            type="button"
            class="filter-pill-btn"
            :class="{ active: displayFormat === 'text' }"
            @click="$emit('update:displayFormat', 'text')"
          >
            文本
          </button>
          <button
            type="button"
            class="filter-pill-btn"
            :class="{ active: displayFormat === 'hex' }"
            @click="$emit('update:displayFormat', 'hex')"
          >
            HEX
          </button>
        </div>

        <label class="checkbox-label mini-check">
          <input
            :checked="autoScroll"
            type="checkbox"
            @change="handleAutoScrollChange"
          /> 滚动
        </label>

        <button
          type="button"
          class="export-log-btn"
          title="导出当前筛选结果到文本文件"
          :disabled="logs.length === 0"
          @click="$emit('export-logs')"
        >
          <IconBase name="file" :size="12" />
          <span>导出</span>
        </button>

        <button
          type="button"
          class="clear-log-btn"
          title="清空当前模式下的交互日志"
          @click="$emit('clear-logs')"
        >
          <IconBase name="trash" :size="12" />
          <span>清空</span>
        </button>
      </div>
    </div>

    <!-- 空日志提示 -->
    <div v-if="logs.length === 0" class="empty-logs">
      <p>{{ activeMode === 'server' ? '暂无服务端交互日志记录' : '暂无客户端交互日志记录' }}</p>
      <span class="empty-hint">
        {{ directionFilter !== 'all' ? '当前方向筛选条件下无匹配报文' : '建立连接并收发数据后，在此处呈现独立实时包交互记录' }}
      </span>
    </div>

    <!-- 实时日志流水列表 -->
    <div v-else ref="logsContainerEl" class="logs-stream-container">
      <div
        v-for="log in logs"
        :key="log.id"
        class="log-row"
        :class="log.direction"
      >
        <div class="log-row-meta">
          <span class="log-time">{{ log.time }}</span>
          <span class="badge-direction" :class="log.direction">
            <template v-if="log.direction === 'rx'">
              <IconBase name="arrow-down" :size="10" />
              <span>RX 接收</span>
            </template>
            <template v-else-if="log.direction === 'tx'">
              <IconBase name="arrow-up" :size="10" />
              <span>TX 发送</span>
            </template>
            <template v-else>
              <IconBase name="activity" :size="10" />
              <span>SYS 系统</span>
            </template>
          </span>
          <span class="log-remote">{{ log.remote }}</span>
          <span v-if="log.size" class="log-size">{{ log.size }} B</span>
          <button type="button" class="copy-link" @click="$emit('copy-log', log)">
            <IconBase name="copy" :size="11" />
            <span>复制</span>
          </button>
        </div>

        <div class="log-body">
          <!-- 系统通知日志：始终清晰显示文本 -->
          <div v-if="log.direction === 'sys'" class="log-content-text log-content-sys">
            {{ log.text }}
          </div>

          <!-- 普通通信数据交互日志 -->
          <template v-else>
            <!-- UTF-8 文本渲染 -->
            <div
              v-if="displayFormat === 'text' || displayFormat === 'both'"
              class="log-content-text"
            >
              {{ getLogText(log) }}
            </div>

            <!-- HEX 十六进制高亮渲染 -->
            <div
              v-if="displayFormat === 'hex' || displayFormat === 'both'"
              class="log-content-hex font-mono"
            >
              {{ getLogHex(log) }}
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
