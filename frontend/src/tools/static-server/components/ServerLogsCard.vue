<!-- ServerLogsCard.vue: 静态文件服务器实时 HTTP 请求访问日志表格、筛选与自动滚动控制组件 -->
<script setup>
import { computed, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  logs: {
    type: Array,
    default: () => [],
  },
  reqCount: {
    type: Number,
    default: 0,
  },
  autoScroll: {
    type: Boolean,
    default: true,
  },
  getStatusBadgeClass: {
    type: Function,
    required: true,
  },
  getMethodBadgeClass: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['update:autoScroll', 'clearLogs'])

const logsContainerEl = ref(null)
const keyword = ref('')
const statusFilter = ref('all') // 'all' | '2xx' | '3xx' | '4xx' | '5xx'

const filteredLogs = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  const sf = statusFilter.value
  return props.logs.filter((log) => {
    if (sf !== 'all') {
      const code = Number(log.status) || 0
      if (sf === '2xx' && (code < 200 || code >= 300)) return false
      if (sf === '3xx' && (code < 300 || code >= 400)) return false
      if (sf === '4xx' && (code < 400 || code >= 500)) return false
      if (sf === '5xx' && code < 500) return false
    }
    if (kw) {
      const haystack = `${log.path || ''} ${log.method || ''} ${log.ip || ''} ${log.status || ''}`.toLowerCase()
      if (!haystack.includes(kw)) return false
    }
    return true
  })
})

defineExpose({
  logsContainerEl,
})
</script>

<template>
  <div class="card-box logs-card">
    <div class="logs-header">
      <div class="logs-title-group">
        <h3 class="card-title">
          <IconBase name="activity" :size="15" />
          <span>实时 HTTP 请求日志</span>
        </h3>
        <span class="req-count-badge">总请求: {{ reqCount }} 次</span>
      </div>
      <div class="logs-header-actions">
        <label class="checkbox-label mini-check">
          <input
            :checked="autoScroll"
            type="checkbox"
            @change="emit('update:autoScroll', $event.target.checked)"
          />
          自动滚动
        </label>
        <button class="ghost micro-btn" type="button" @click="emit('clearLogs')">
          <IconBase name="trash" :size="12" />
          <span>清空日志</span>
        </button>
      </div>
    </div>

    <div class="logs-filter-bar">
      <div class="logs-search-wrap">
        <IconBase name="search" :size="12" class="logs-search-icon" />
        <input
          v-model="keyword"
          type="text"
          class="logs-filter-input"
          placeholder="筛选路径 / 方法 / IP..."
          spellcheck="false"
        />
        <button
          v-if="keyword"
          type="button"
          class="logs-search-clear"
          title="清空筛选"
          @click="keyword = ''"
        >
          <IconBase name="close" :size="11" />
        </button>
      </div>
      <select v-model="statusFilter" class="logs-status-select" title="按状态码筛选">
        <option value="all">全部状态</option>
        <option value="2xx">2xx 成功</option>
        <option value="3xx">3xx 重定向</option>
        <option value="4xx">4xx 客户端错误</option>
        <option value="5xx">5xx 服务端错误</option>
      </select>
    </div>

    <div v-if="logs.length === 0" class="empty-logs">
      <p>暂无 HTTP 访问日志</p>
      <span class="empty-hint">启动服务后，在浏览器访问页面即可在此实时查看请求流</span>
    </div>

    <div v-else-if="filteredLogs.length === 0" class="empty-logs">
      <p>没有匹配当前筛选条件的日志</p>
      <span class="empty-hint">共 {{ logs.length }} 条日志，可清空关键字或切换状态筛选</span>
    </div>

    <div v-else ref="logsContainerEl" class="logs-table-wrapper">
      <table class="logs-table">
        <thead>
          <tr>
            <th>时间</th>
            <th>Method</th>
            <th>请求路径</th>
            <th>Status</th>
            <th>客户端 IP</th>
            <th>耗时</th>
            <th>大小</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="log in filteredLogs" :key="log.id">
            <td class="log-time">{{ log.time }}</td>
            <td>
              <span class="method-badge" :class="getMethodBadgeClass(log.method)">
                {{ log.method }}
              </span>
            </td>
            <td class="log-path" :title="log.path">{{ log.path }}</td>
            <td>
              <span class="status-badge-cell" :class="getStatusBadgeClass(log.status)">
                {{ log.status }}
              </span>
            </td>
            <td class="log-ip">{{ log.ip }}</td>
            <td class="log-elapsed">{{ log.elapsedMs }} ms</td>
            <td class="log-size">{{ log.size }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
