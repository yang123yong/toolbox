<!-- Redis 服务信息仪表盘视图：核心硬件与进程监控指标、Key 空间统计表与全局 Info 参数检索 -->
<template>
  <div class="ardm-dashboard-viewport">
    <!-- 顶部三大信息卡片 (Server, Memory, Stats) -->
    <div class="dashboard-cards-grid">
      <!-- 1. Server -->
      <div class="dash-card">
        <div class="dash-card-header">
          <span class="card-ico">
            <svg class="card-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="2" y="2" width="20" height="8" rx="2" ry="2"></rect>
              <rect x="2" y="14" width="20" height="8" rx="2" ry="2"></rect>
              <line x1="6" y1="6" x2="6.01" y2="6"></line>
              <line x1="6" y1="18" x2="6.01" y2="18"></line>
            </svg>
          </span>
          <span class="card-title">Server</span>
        </div>
        <div class="dash-card-body">
          <div class="info-field-box">
            <span class="field-label">Redis Version:</span>
            <span class="field-value font-mono">{{ serverInfo.redis_version || '-' }}</span>
          </div>
          <div class="info-field-box">
            <span class="field-label">OS:</span>
            <span class="field-value font-mono">{{ serverInfo.os || '-' }}</span>
          </div>
          <div class="info-field-box">
            <span class="field-label">Process ID:</span>
            <span class="field-value font-mono">{{ serverInfo.process_id || '-' }}</span>
          </div>
        </div>
      </div>

      <!-- 2. Memory -->
      <div class="dash-card">
        <div class="dash-card-header">
          <span class="card-ico text-green">
            <svg class="card-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="4" y="4" width="16" height="16" rx="2"></rect>
              <rect x="9" y="9" width="6" height="6"></rect>
              <line x1="9" y1="1" x2="9" y2="4"></line>
              <line x1="15" y1="1" x2="15" y2="4"></line>
              <line x1="9" y1="20" x2="9" y2="23"></line>
              <line x1="15" y1="20" x2="15" y2="23"></line>
              <line x1="20" y1="9" x2="23" y2="9"></line>
              <line x1="20" y1="14" x2="23" y2="14"></line>
              <line x1="1" y1="9" x2="4" y2="9"></line>
              <line x1="1" y1="14" x2="4" y2="14"></line>
            </svg>
          </span>
          <span class="card-title">Memory</span>
        </div>
        <div class="dash-card-body">
          <div class="info-field-box">
            <span class="field-label">Used Memory:</span>
            <span class="field-value font-mono text-green">{{ serverInfo.used_memory_human || serverInfo.used_memory || '0' }}</span>
          </div>
          <div class="info-field-box">
            <span class="field-label">Used Memory Peak:</span>
            <span class="field-value font-mono text-green">{{ serverInfo.used_memory_peak_human || serverInfo.used_memory_peak || '0' }}</span>
          </div>
          <div class="info-field-box">
            <span class="field-label">Used Memory Lua:</span>
            <span class="field-value font-mono text-green">{{ serverInfo.used_memory_lua_human || serverInfo.used_memory_lua || '0' }}</span>
          </div>
        </div>
      </div>

      <!-- 3. Stats -->
      <div class="dash-card">
        <div class="dash-card-header">
          <span class="card-ico text-blue">
            <svg class="card-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"></polyline>
            </svg>
          </span>
          <span class="card-title">Stats</span>
        </div>
        <div class="dash-card-body">
          <div class="info-field-box">
            <span class="field-label">Connected Clients:</span>
            <span class="field-value font-mono">{{ serverInfo.connected_clients || '-' }}</span>
          </div>
          <div class="info-field-box">
            <span class="field-label">Total Connections:</span>
            <span class="field-value font-mono">{{ serverInfo.total_connections_received || '-' }}</span>
          </div>
          <div class="info-field-box">
            <span class="field-label">Total Commands:</span>
            <span class="field-value font-mono">{{ serverInfo.total_commands_processed || '-' }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 中间面板: Key Statistics 表格 -->
    <div class="dash-section-panel">
      <div class="section-panel-header">
        <span class="sec-ico">
          <svg class="sec-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <line x1="18" y1="20" x2="18" y2="10"></line>
            <line x1="12" y1="20" x2="12" y2="4"></line>
            <line x1="6" y1="20" x2="6" y2="14"></line>
          </svg>
        </span>
        <span class="sec-title">Key Statistics</span>
      </div>
      <div class="section-table-wrapper">
        <table class="dash-data-table">
          <thead>
            <tr>
              <th class="sortable" @click="sortKeyStats('db')">DB ⬍</th>
              <th class="sortable" @click="sortKeyStats('keys')">Keys ⬍</th>
              <th class="sortable" @click="sortKeyStats('expires')">Expires ⬍</th>
              <th class="sortable" @click="sortKeyStats('avgTtl')">Avg TTL ⬍</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="keyStatsList.length === 0">
              <td colspan="4" class="table-no-data">暂无数据库 Key 统计</td>
            </tr>
            <tr
              v-for="item in keyStatsList"
              :key="item.db"
              class="clickable-row"
              title="点击切换到该数据库"
              @click="selectDatabase(item.db)"
            >
              <td class="font-mono db-cell-text">DB{{ item.db }}</td>
              <td class="font-mono">{{ item.keys }}</td>
              <td class="font-mono text-dim">{{ item.expires }}</td>
              <td class="font-mono">{{ item.avgTtl ? formatTtl(Math.round(item.avgTtl / 1000)) : '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 底部面板: All Redis Info 表格 (带搜索过滤) -->
    <div class="dash-section-panel">
      <div class="section-panel-header with-search">
        <div class="sec-title-group">
          <span class="sec-ico">
            <svg class="sec-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="10"></circle>
              <line x1="12" y1="16" x2="12" y2="12"></line>
              <line x1="12" y1="8" x2="12.01" y2="8"></line>
            </svg>
          </span>
          <span class="sec-title">All Redis Info</span>
        </div>
        <div class="info-filter-input-wrap">
          <input
            v-model="allInfoFilter"
            placeholder="搜索 Info 参数或数值..."
            class="input-all-info-filter font-mono"
          />
          <span class="filter-glass-ico">
            <svg class="filter-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
          </span>
        </div>
      </div>
      <div class="section-table-wrapper info-table-scroll">
        <table class="dash-data-table">
          <thead>
            <tr>
              <th style="width: 320px" class="sortable" @click="sortAllInfo('key')">Key ⬍</th>
              <th>Value</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="allInfoList.length === 0">
              <td colspan="2" class="table-no-data">暂无匹配信息</td>
            </tr>
            <tr
              v-for="item in allInfoList"
              :key="item.key"
              class="info-item-row"
              title="双击复制参数值"
              @dblclick="copy(item.value, '已复制值')"
            >
              <td class="font-mono key-col">{{ item.key }}</td>
              <td class="font-mono val-col">{{ item.value }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  serverInfo: { type: Object, default: () => ({}) },
  dbList: { type: Array, default: () => [] },
  selectDatabase: { type: Function, required: true },
  formatTtl: { type: Function, required: true },
  copy: { type: Function, required: true },
})

const allInfoFilter = ref('')
const allInfoSortKey = ref('key')
const allInfoSortAsc = ref(true)

const keyStatsSortKey = ref('db')
const keyStatsSortAsc = ref(true)

// All Redis Info 过滤与排序
const allInfoList = computed(() => {
  const entries = Object.entries(props.serverInfo || {}).map(([k, v]) => ({ key: k, value: v }))
  let list = entries
  if (allInfoFilter.value.trim()) {
    const kw = allInfoFilter.value.trim().toLowerCase()
    list = list.filter(item => item.key.toLowerCase().includes(kw) || String(item.value).toLowerCase().includes(kw))
  }
  list.sort((a, b) => {
    const va = a[allInfoSortKey.value] ?? ''
    const vb = b[allInfoSortKey.value] ?? ''
    if (allInfoSortKey.value === 'key') {
      return allInfoSortAsc.value ? String(va).localeCompare(String(vb)) : String(vb).localeCompare(String(va))
    }
    return 0
  })
  return list
})

function sortAllInfo(key) {
  if (allInfoSortKey.value === key) {
    allInfoSortAsc.value = !allInfoSortAsc.value
  } else {
    allInfoSortKey.value = key
    allInfoSortAsc.value = true
  }
}

// Key Statistics 列表与排序
const keyStatsList = computed(() => {
  const list = [...(props.dbList || [])].filter(d => (d.keys || 0) > 0)
  list.sort((a, b) => {
    const va = a[keyStatsSortKey.value] ?? 0
    const vb = b[keyStatsSortKey.value] ?? 0
    return keyStatsSortAsc.value ? (va - vb) : (vb - va)
  })
  return list
})

function sortKeyStats(key) {
  if (keyStatsSortKey.value === key) {
    keyStatsSortAsc.value = !keyStatsSortAsc.value
  } else {
    keyStatsSortKey.value = key
    keyStatsSortAsc.value = true
  }
}
</script>
