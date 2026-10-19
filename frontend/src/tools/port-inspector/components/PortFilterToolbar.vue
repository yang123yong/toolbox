<!-- PortFilterToolbar.vue: 端口搜索过滤卡片、协议/状态切换胶囊、统计指示与导出刷新工具栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  keyword: {
    type: String,
    default: '',
  },
  protocolFilter: {
    type: String,
    default: 'ALL',
  },
  stateFilter: {
    type: String,
    default: 'ALL',
  },
  autoRefresh: {
    type: Boolean,
    default: false,
  },
  loading: {
    type: Boolean,
    default: false,
  },
  matchedCount: {
    type: Number,
    default: 0,
  },
  stats: {
    type: Object,
    default: () => ({ total: 0, listening: 0, established: 0 }),
  },
})

defineEmits([
  'update:keyword',
  'update:protocolFilter',
  'update:stateFilter',
  'update:autoRefresh',
  'refresh',
  'export',
])
</script>

<template>
  <section class="filter-card">
    <div class="filter-row">
      <!-- 关键词搜索 -->
      <div class="search-input-wrap">
        <IconBase name="search" :size="15" class="search-icon" />
        <input
          :value="keyword"
          type="text"
          placeholder="搜索端口号 (如 8080)、进程名 (如 node) 或 PID..."
          class="search-input"
          @input="$emit('update:keyword', $event.target.value)"
        />
        <button
          v-if="keyword"
          class="clear-btn"
          type="button"
          title="清除搜索内容"
          @click="$emit('update:keyword', '')"
        >
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <!-- 协议筛选 -->
      <div class="segment-group">
        <button
          v-for="p in ['ALL', 'TCP', 'UDP']"
          :key="p"
          type="button"
          class="segment-btn"
          :class="{ active: protocolFilter === p }"
          @click="$emit('update:protocolFilter', p)"
        >
          {{ p === 'ALL' ? '全部协议' : p }}
        </button>
      </div>

      <!-- 状态筛选 -->
      <div class="segment-group">
        <button
          v-for="s in ['ALL', 'LISTENING', 'ESTABLISHED']"
          :key="s"
          type="button"
          class="segment-btn"
          :class="{ active: stateFilter === s }"
          @click="$emit('update:stateFilter', s)"
        >
          {{ s === 'ALL' ? '全部状态' : s === 'LISTENING' ? '仅监听' : '已连接' }}
        </button>
      </div>

      <!-- 刷新与操作 -->
      <div class="action-wrap">
        <label class="auto-refresh-toggle">
          <input
            :checked="autoRefresh"
            type="checkbox"
            @change="$emit('update:autoRefresh', $event.target.checked)"
          />
          <span class="toggle-text">自动刷新 (3s)</span>
        </label>

        <button
          type="button"
          class="export-btn"
          :disabled="matchedCount === 0"
          title="导出当前筛选结果为 CSV 文件"
          @click="$emit('export')"
        >
          <IconBase name="download" :size="14" />
          <span>导出 CSV</span>
        </button>

        <button
          type="button"
          class="refresh-btn"
          :disabled="loading"
          title="重新扫描并列出本机端口占用"
          @click="$emit('refresh')"
        >
          <IconBase name="refresh" :size="14" :class="{ spinning: loading }" />
          <span>刷新</span>
        </button>
      </div>
    </div>

    <!-- 统计摘要行 -->
    <div class="stats-bar">
      <span class="stat-tag">匹配结果: <strong>{{ matchedCount }}</strong> 项</span>
      <span class="stat-tag listening">监听中 (LISTENING): <strong>{{ stats.listening }}</strong></span>
      <span class="stat-tag established">已建立连接 (ESTABLISHED): <strong>{{ stats.established }}</strong></span>
    </div>
  </section>
</template>
