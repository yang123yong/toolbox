<!-- LanListView.vue: 局域网主机表格列表视图组件，支持关键字实时搜索过滤与 IP 复制反馈 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  filteredItems: {
    type: Array,
    required: true,
  },
  searchQuery: {
    type: String,
    default: '',
  },
  copyKey: {
    type: String,
    default: '',
  },
})

defineEmits([
  'update:searchQuery',
  'copy-ip',
])
</script>

<template>
  <div class="list-view-wrapper">
    <div class="list-search-bar">
      <input
        :value="searchQuery"
        type="text"
        placeholder="搜索 IP 地址 / MAC 地址 / 主机号..."
        class="search-input"
        @input="$emit('update:searchQuery', $event.target.value)"
      />
    </div>

    <table class="data-table">
      <thead>
        <tr>
          <th style="width: 80px">主机号</th>
          <th>IP 地址</th>
          <th style="width: 120px">状态</th>
          <th style="width: 120px">响应延迟</th>
          <th>MAC 地址</th>
          <th style="width: 100px">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in filteredItems" :key="item.host">
          <td class="td-center">{{ item.host }}</td>
          <td class="td-mono">{{ item.ip }}</td>
          <td>
            <span v-if="item.status === 'online'" class="status-badge online">上线</span>
            <span v-else-if="item.status === 'offline'" class="status-badge offline">下线</span>
            <span v-else class="status-badge unscanned">未监测</span>
          </td>
          <td class="td-mono">
            {{ item.rttMs >= 0 ? item.rttMs + ' ms' : '-' }}
          </td>
          <td class="td-mono">{{ item.mac || '-' }}</td>
          <td>
            <button
              :class="['ghost small', { 'btn-copied': copyKey === item.ip }]"
              type="button"
              @click="$emit('copy-ip', item.ip)"
            >
              <span v-if="copyKey === item.ip" class="copied-wrap"><IconBase name="check" :size="12" /> 已复制</span>
              <span v-else>复制 IP</span>
            </button>
          </td>
        </tr>
        <tr v-if="filteredItems.length === 0">
          <td colspan="6" class="empty-tip">未找到匹配的主机记录</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
