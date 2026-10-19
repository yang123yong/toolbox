<!-- ServerLogsCard.vue: 静态文件服务器实时 HTTP 请求访问日志表格与自动滚动控制组件 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

defineProps({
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

    <div v-if="logs.length === 0" class="empty-logs">
      <p>暂无 HTTP 访问日志</p>
      <span class="empty-hint">启动服务后，在浏览器访问页面即可在此实时查看请求流</span>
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
          <tr v-for="log in logs" :key="log.id">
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
