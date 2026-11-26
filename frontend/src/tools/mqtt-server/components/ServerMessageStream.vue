<!-- ServerMessageStream.vue: 全局 MQTT 数据报文抓包监控流、保留消息缓存查看与格式化视图 -->
<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  logs: {
    type: Array,
    required: true,
  },
  retainedMessages: {
    type: Array,
    default: () => [],
  },
  searchQuery: {
    type: String,
    required: true,
  },
  typeFilter: {
    type: String,
    required: true,
  },
  formatMode: {
    type: String,
    required: true,
  },
  autoScroll: {
    type: Boolean,
    required: true,
  },
  formatPayload: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:searchQuery',
  'update:typeFilter',
  'update:formatMode',
  'update:autoScroll',
  'clear-logs',
  'clear-retained',
  'copy-payload',
])

// 标签页切换: 'stream' (抓包流水) | 'retained' (保留消息缓存)
const activeTab = ref('stream')

// 保留消息管理：是否展示 $SYS 系统内置统计主题、主题/内容搜索过滤
const showSysRetained = ref(false)
const retainedSearchQuery = ref('')

// 用户业务保留消息数量（排除 $SYS/ 开头的服务端运行状态指标）
const userRetainedCount = computed(() => {
  return props.retainedMessages.filter((m) => !m.is_system).length
})

// $SYS 系统指标消息数量
const sysRetainedCount = computed(() => {
  return props.retainedMessages.filter((m) => m.is_system).length
})

// 根据搜索关键词与系统指标开关过滤保留消息
const filteredRetainedMessages = computed(() => {
  let list = props.retainedMessages
  if (!showSysRetained.value) {
    list = list.filter((m) => !m.is_system)
  }
  const q = retainedSearchQuery.value.trim().toLowerCase()
  if (q) {
    list = list.filter(
      (m) =>
        m.topic.toLowerCase().includes(q) ||
        (m.payload && m.payload.toLowerCase().includes(q))
    )
  }
  return list
})

// 列表 DOM 引用与自动滚动
const listEl = ref(null)

function scrollToBottom() {
  if (listEl.value) {
    listEl.value.scrollTop = listEl.value.scrollHeight
  }
}

// 核心：当日志条数或末尾 ID 变化且 autoScroll 为 true 时，自动滚到底部（兼容 maxLogs 滑窗滚动）
watch(
  [() => props.logs.length, () => props.logs[props.logs.length - 1]?.id],
  () => {
    if (activeTab.value === 'stream' && props.autoScroll) {
      nextTick(() => {
        scrollToBottom()
      })
    }
  },
  { flush: 'post' }
)

defineExpose({
  scrollToBottom,
})

// 当用户重新点击开启 autoScroll 时，立即滚到底部
watch(
  () => props.autoScroll,
  (val) => {
    if (val && activeTab.value === 'stream') {
      nextTick(() => {
        scrollToBottom()
      })
    }
  }
)

// 监听用户手动滚动，用户向上滑动时自动暂停，滑到底部时恢复
function handleScroll(e) {
  const el = e.target
  if (!el) return
  const isAtBottom = el.scrollHeight - el.scrollTop - el.clientHeight <= 30
  if (!isAtBottom && props.autoScroll) {
    emit('update:autoScroll', false)
  } else if (isAtBottom && !props.autoScroll) {
    emit('update:autoScroll', true)
  }
}
</script>

<template>
  <div class="ms-messages-card">
    <!-- 头部工具栏 -->
    <div class="ms-card-header">
      <!-- 左侧：标题与子选项卡切换 -->
      <div class="ms-stream-header-left">
        <div class="ms-stream-tabs">
          <button
            class="ms-stream-tab-btn"
            :class="{ 'is-active': activeTab === 'stream' }"
            @click="activeTab = 'stream'"
          >
            <IconBase name="activity" :size="13" />
            <span>实时抓包流水</span>
            <span class="ms-tab-badge">{{ logs.length }}</span>
          </button>

          <button
            class="ms-stream-tab-btn"
            :class="{ 'is-active': activeTab === 'retained' }"
            :title="`查看当前 Broker 内存中的保留消息 (业务保留: ${userRetainedCount} 条，系统内置指标: ${sysRetainedCount} 条)`"
            @click="activeTab = 'retained'"
          >
            <IconBase name="pin" :size="13" />
            <span>保留消息 (Retained)</span>
            <span
              class="ms-tab-badge"
              :style="{
                background: userRetainedCount > 0 ? 'var(--ms-warning-bg)' : 'inherit',
                color: userRetainedCount > 0 ? 'var(--ms-warning)' : 'inherit',
              }"
            >
              {{ userRetainedCount }}
            </span>
          </button>
        </div>
      </div>

      <!-- 右侧：搜索与控制工具组（严格单行，绝不折行） -->
      <div class="ms-stream-toolbar">
        <template v-if="activeTab === 'stream'">
          <!-- 搜索 -->
          <input
            :value="searchQuery"
            type="text"
            class="ms-input ms-search-input"
            placeholder="搜索主题/客户端/内容..."
            @input="emit('update:searchQuery', $event.target.value)"
          />

          <!-- 类型筛选 -->
          <select
            :value="typeFilter"
            class="ms-select ms-select-filter"
            @change="emit('update:typeFilter', $event.target.value)"
          >
            <option value="all">全部事件</option>
            <option value="publish">仅发布 (Publish)</option>
            <option value="lifecycle">上下线 (Connect/Disconnect)</option>
            <option value="sub">订阅变更 (Sub/Unsub)</option>
          </select>

          <!-- 视图格式 -->
          <select
            :value="formatMode"
            class="ms-select ms-select-fmt"
            title="切换负载显示格式"
            @change="emit('update:formatMode', $event.target.value)"
          >
            <option value="utf8">UTF-8 文本</option>
            <option value="json">JSON 格式化</option>
            <option value="hex">HEX 字节码</option>
          </select>

          <!-- 自动滚动切换 -->
          <button
            class="ms-icon-btn"
            :title="autoScroll ? '已开启内容自动滚动（点击暂停）' : '已暂停自动滚动（点击开启并滚到底部）'"
            :class="{ 'is-active': autoScroll }"
            @click="emit('update:autoScroll', !autoScroll)"
          >
            <IconBase :name="autoScroll ? 'arrow-down' : 'play'" :size="13" />
          </button>

          <!-- 清空日志 -->
          <button
            class="ms-icon-btn ms-icon-btn-danger"
            title="清空当前消息抓包记录"
            @click="emit('clear-logs')"
          >
            <IconBase name="trash" :size="13" />
          </button>
        </template>

        <template v-else>
          <!-- 保留消息模式下的搜索 -->
          <input
            v-model="retainedSearchQuery"
            type="text"
            class="ms-input ms-search-input"
            placeholder="搜索保留主题或内容..."
          />

          <!-- 切换显示 $SYS 内部监控指标 -->
          <label
            class="ms-checkbox-label ms-sys-filter-toggle"
            title="MQTT 规范内建的 $SYS/broker/... 服务端运行状态监控主题（如在线数、吞吐量等）"
          >
            <input v-model="showSysRetained" type="checkbox" />
            <span>显示 $SYS 系统指标 ({{ sysRetainedCount }})</span>
          </label>

          <!-- 格式切换 -->
          <select
            :value="formatMode"
            class="ms-select ms-select-fmt"
            title="切换负载显示格式"
            @change="emit('update:formatMode', $event.target.value)"
          >
            <option value="utf8">UTF-8 文本</option>
            <option value="json">JSON 格式化</option>
            <option value="hex">HEX 字节码</option>
          </select>
        </template>
      </div>
    </div>

    <!-- 视图 1：抓包流水流式列表 -->
    <div
      v-if="activeTab === 'stream'"
      ref="listEl"
      class="ms-msg-list"
      @scroll="handleScroll"
    >
      <template v-if="logs.length > 0">
        <div
          v-for="item in logs"
          :key="item.id"
          class="ms-msg-item"
          :class="`is-${item.type}`"
        >
          <!-- 消息顶栏 -->
          <div class="ms-msg-header">
            <div class="ms-msg-badges">
              <!-- 类型徽章 -->
              <span class="ms-type-badge" :class="`type-${item.type}`">
                {{ item.type }}
              </span>

              <!-- 主题名称 -->
              <span v-if="item.topic" class="ms-topic-badge" :title="item.topic">
                {{ item.topic }}
              </span>

              <!-- QoS 与 Retain 标记 -->
              <span v-if="item.type === 'publish'" class="ms-mini-tag">
                QoS {{ item.qos }}
              </span>
              <span
                v-if="item.retained"
                class="ms-mini-tag ms-retain-tag"
                title="此消息带有 Retain 标记，已被 Broker 暂存为保留消息"
              >
                Retained 保留
              </span>

              <!-- 发送方 -->
              <span class="ms-sender-tag">
                来自: {{ item.isServer ? '服务端 (Server)' : item.clientId }}
              </span>
            </div>

            <!-- 右侧时间戳与快捷复制 -->
            <div class="ms-msg-actions-right">
              <span class="ms-time-stamp">{{ item.time }}</span>
              <button
                v-if="item.payload"
                class="ms-icon-btn ms-copy-mini-btn"
                title="复制消息内容"
                @click="emit('copy-payload', item.payload)"
              >
                <IconBase name="copy" :size="12" />
              </button>
            </div>
          </div>

          <!-- Payload 展现框 -->
          <pre
            v-if="item.payload"
            class="ms-msg-payload-box"
          >{{ formatPayload(item.payload, formatMode) }}</pre>

          <!-- 附加说明（上下线、订阅变更） -->
          <div v-if="item.detail" class="ms-msg-detail">
            <span>{{ item.detail }}</span>
          </div>
        </div>
      </template>

      <!-- 空状态 -->
      <div v-else class="ms-empty-state">
        <IconBase name="activity" :size="32" style="opacity: 0.35" />
        <span v-if="searchQuery || typeFilter !== 'all'">未找到符合筛选条件的消息记录</span>
        <span v-else>暂无 MQTT 数据报文或事件日志，等待客户端收发数据...</span>
      </div>
    </div>

    <!-- 视图 2：保留消息缓存管理器 -->
    <div v-else class="ms-retained-panel">
      <!-- 规范原理解释条 -->
      <div class="ms-info-tip-bar">
        <IconBase name="info" :size="14" style="flex-shrink: 0" />
        <span>
          <strong>MQTT 保留消息 (Retained) 说明</strong>：
          1. <strong>业务保留消息</strong>：发布消息勾选 Retain 时，Broker 会暂存该主题的最新消息。<strong>仅当客户端【订阅 (Subscribe)】该主题</strong>时，Broker 才会立即推送该保留消息。
          2. <strong>系统监控主题 ($SYS)</strong>：MQTT 规范定义了 <code>$SYS/broker/...</code> 系列内置监控指标（如在线数、吞吐量等），由 Broker 自动维护。默认已为您折叠隐藏，勾选右上角可展开查看。
        </span>
      </div>

      <!-- 保留消息列表 -->
      <div class="ms-retained-list">
        <template v-if="filteredRetainedMessages.length > 0">
          <div
            v-for="ret in filteredRetainedMessages"
            :key="ret.topic"
            class="ms-retained-item"
            :class="{ 'is-sys-item': ret.is_system }"
          >
            <div class="ms-retained-top">
              <div style="display: flex; align-items: center; gap: 8px">
                <span class="ms-topic-badge" style="font-size: 13px">{{ ret.topic }}</span>
                <span
                  v-if="ret.is_system"
                  class="ms-mini-tag ms-sys-badge"
                  title="MQTT 规范内建的服务端运行指标主题，由 Broker 自动维护"
                >
                  系统指标 ($SYS)
                </span>
                <span class="ms-mini-tag">QoS {{ ret.qos }}</span>
                <span class="ms-mini-tag" style="color: var(--ms-text-muted)">{{ ret.size }} 字节</span>
              </div>

              <div style="display: flex; align-items: center; gap: 6px">
                <button
                  class="ms-btn ms-btn-outline"
                  style="padding: 2px 8px; font-size: 11px"
                  title="复制保留消息内容"
                  @click="emit('copy-payload', ret.payload)"
                >
                  <IconBase name="copy" :size="12" />
                  <span>复制</span>
                </button>

                <button
                  v-if="!ret.is_system"
                  class="ms-btn ms-btn-danger"
                  style="padding: 2px 8px; font-size: 11px"
                  title="从当前 Broker 中清除该主题的保留消息"
                  @click="emit('clear-retained', ret.topic)"
                >
                  <IconBase name="trash" :size="12" />
                  <span>清除保留</span>
                </button>
                <span
                  v-else
                  class="ms-sys-tag-hint"
                  title="系统指标由 Broker 核心自动维护，无法手动清除"
                >
                  Broker 维护
                </span>
              </div>
            </div>

            <!-- 负载展示 -->
            <pre class="ms-msg-payload-box" style="margin-top: 6px">{{ formatPayload(ret.payload, formatMode) }}</pre>
          </div>
        </template>

        <div v-else class="ms-empty-state">
          <IconBase name="pin" :size="32" style="opacity: 0.35" />
          <span v-if="retainedSearchQuery">未找到匹配搜索条件的保留消息</span>
          <template v-else>
            <span>当前 Broker 暂无用户发布的业务保留消息</span>
            <span style="font-size: 11px; opacity: 0.7">
              您可在顶部点击【模拟发布】，勾选「Retain (保留消息)」发布一条测试消息，它将暂存在此；
              <template v-if="sysRetainedCount > 0 && !showSysRetained">
                或勾选右上角<strong>「显示 $SYS 系统指标 ({{ sysRetainedCount }})」</strong>查看 Broker 运行统计。
              </template>
            </span>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
