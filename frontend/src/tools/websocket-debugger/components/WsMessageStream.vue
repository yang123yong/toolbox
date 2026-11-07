<!-- WsMessageStream.vue: WebSocket 消息实时流面板、多维过滤与报文气泡展示 -->
<script setup>
import { nextTick, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  logs: { type: Array, required: true },
  filterDir: { type: String, required: true },
  filterType: { type: String, required: true },
  searchQuery: { type: String, required: true },
  autoScroll: { type: Boolean, default: true },
  activeMode: { type: String, required: true }, // 'client' | 'server'
})

const emit = defineEmits([
  'update:filterDir',
  'update:filterType',
  'update:searchQuery',
  'update:autoScroll',
  'clear',
  'export',
  'open-detail',
])

const { copy } = useClipboard()
const streamBoxRef = ref(null)
const copiedId = ref(null)

function scrollToBottom() {
  nextTick(() => {
    if (streamBoxRef.value) {
      streamBoxRef.value.scrollTop = streamBoxRef.value.scrollHeight
    }
  })
}

defineExpose({
  scrollToBottom,
})

function handleCopy(item) {
  copy(item.data || '')
  copiedId.value = item.id
  setTimeout(() => {
    copiedId.value = null
  }, 1500)
}
</script>

<template>
  <div class="ws-stream-wrapper">
    <!-- 过滤工具栏 -->
    <div class="stream-toolbar">
      <!-- 方向筛选 Pills -->
      <div class="filter-group">
        <span class="group-label">方向:</span>
        <div class="pills-box">
          <button
            class="pill-btn"
            :class="{ active: filterDir === 'all' }"
            type="button"
            @click="emit('update:filterDir', 'all')"
          >
            全部
          </button>
          <button
            class="pill-btn rx-pill"
            :class="{ active: filterDir === 'rx' }"
            type="button"
            @click="emit('update:filterDir', 'rx')"
          >
            接收 (RX)
          </button>
          <button
            class="pill-btn tx-pill"
            :class="{ active: filterDir === 'tx' }"
            type="button"
            @click="emit('update:filterDir', 'tx')"
          >
            发送 (TX)
          </button>
          <button
            class="pill-btn sys-pill"
            :class="{ active: filterDir === 'sys' }"
            type="button"
            @click="emit('update:filterDir', 'sys')"
          >
            系统 (SYS)
          </button>
        </div>
      </div>

      <!-- 类型筛选 Pills -->
      <div class="filter-group">
        <span class="group-label">类型:</span>
        <div class="pills-box">
          <button
            class="pill-btn"
            :class="{ active: filterType === 'all' }"
            type="button"
            @click="emit('update:filterType', 'all')"
          >
            全部
          </button>
          <button
            class="pill-btn"
            :class="{ active: filterType === 'text' }"
            type="button"
            @click="emit('update:filterType', 'text')"
          >
            文本/JSON
          </button>
          <button
            class="pill-btn"
            :class="{ active: filterType === 'binary' }"
            type="button"
            @click="emit('update:filterType', 'binary')"
          >
            十六进制 (Hex)
          </button>
          <button
            class="pill-btn"
            :class="{ active: filterType === 'ping' }"
            type="button"
            @click="emit('update:filterType', 'ping')"
          >
            Ping/Pong
          </button>
        </div>
      </div>

      <!-- 搜索框 -->
      <div class="search-box">
        <IconBase name="search" :size="13" class="search-icon" />
        <input
          :value="searchQuery"
          class="ws-search-input"
          placeholder="过滤消息内容..."
          @input="emit('update:searchQuery', $event.target.value)"
        />
        <button
          v-if="searchQuery"
          class="ws-btn-icon-square clear-search-btn"
          type="button"
          title="清空搜索"
          @click="emit('update:searchQuery', '')"
        >
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <!-- 快捷动作组 -->
      <div class="actions-group">
        <label class="auto-scroll-toggle" title="新消息到达时自动滚动到底部">
          <input
            :checked="autoScroll"
            type="checkbox"
            @change="emit('update:autoScroll', $event.target.checked)"
          />
          <span>自动滚屏</span>
        </label>

        <button
          class="ws-btn-subtle"
          type="button"
          title="导出消息日志记录"
          :disabled="logs.length === 0"
          @click="emit('export')"
        >
          <IconBase name="download" :size="13" />
          <span>导出</span>
        </button>

        <button
          class="ws-btn-subtle"
          type="button"
          title="清空当前消息列表"
          :disabled="logs.length === 0"
          @click="emit('clear')"
        >
          <IconBase name="trash" :size="13" />
          <span>清空</span>
        </button>
      </div>
    </div>

    <!-- 消息列表滚动区 -->
    <div ref="streamBoxRef" class="stream-scroll-box">
      <div v-if="logs.length === 0" class="stream-empty-state">
        <div class="empty-icon-wrap">
          <IconBase name="network" :size="36" />
        </div>
        <p class="empty-title">暂无消息记录</p>
        <p class="empty-desc">
          {{ activeMode === 'client' ? '连接至 WebSocket 服务端后，收发数据将在此处实时滚动展示' : '启动本地 Mock 服务端后，接入客户端的消息将在此处集中流转' }}
        </p>
      </div>

      <div v-else class="stream-items-list">
        <div
          v-for="item in logs"
          :key="item.id"
          class="stream-item"
          :class="[item.direction, item.type]"
        >
          <!-- 头部行 -->
          <div class="item-header">
            <div class="header-left">
              <span class="dir-badge" :class="item.direction">
                {{ item.direction === 'tx' ? 'TX' : (item.direction === 'rx' ? 'RX' : 'SYS') }}
              </span>
              <span class="type-badge">{{ item.type.toUpperCase() }}</span>
              <span class="time-tag">{{ item.time }}</span>

              <span v-if="item.clientId" class="client-id-tag">
                [{{ item.clientId }}]
              </span>
              <span v-if="item.remoteAddr" class="addr-tag">
                {{ item.remoteAddr }}
              </span>
            </div>

            <div class="header-right">
              <span v-if="item.length" class="len-tag">{{ item.length }} B</span>
              <button
                class="ws-btn-icon-square item-action-btn"
                type="button"
                :title="copiedId === item.id ? '已复制' : '复制内容'"
                @click="handleCopy(item)"
              >
                <IconBase :name="copiedId === item.id ? 'check' : 'copy'" :size="12" />
              </button>
              <button
                class="ws-btn-icon-square item-action-btn"
                type="button"
                title="查看详情与 Hex 视图"
                @click="emit('open-detail', item)"
              >
                <IconBase name="eye" :size="12" />
              </button>
            </div>
          </div>

          <!-- 内容主体 -->
          <div class="item-body" @dblclick="emit('open-detail', item)">
            <pre class="item-text" :class="{ 'is-json': item.isJson }">{{ item.data }}</pre>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

