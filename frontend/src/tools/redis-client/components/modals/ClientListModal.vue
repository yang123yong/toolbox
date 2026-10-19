<!-- Redis 客户端连接监控 Client List 弹窗组件：实时查看当前连接的所有 Client IP、运行时间、闲置状态与最后执行命令 -->
<template>
  <div v-if="visible" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-dialog" style="max-width: 840px">
      <div class="dialog-header">
        <div class="dlg-title-with-icon">
          <svg class="title-svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
            <circle cx="9" cy="7" r="4"></circle>
            <path d="M23 21v-2a4 4 0 0 0-3-3.87"></path>
            <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
          </svg>
          <h3>在线客户端监控 (Client List)</h3>
        </div>
        <button class="btn-dialog-close" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <div class="slowlog-top-actions">
          <button class="btn-dlg-secondary" @click="refreshClientList">
            <svg class="btn-svg-mini" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M23 4v6h-6"></path>
              <path d="M1 20v-6h6"></path>
              <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
            </svg>
            <span>刷新连接列表</span>
          </button>
        </div>
        <div class="dialog-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr>
                <th style="width: 70px">ID</th>
                <th>客户端地址 (Addr)</th>
                <th style="width: 90px">连接时长</th>
                <th style="width: 90px">空闲时长</th>
                <th>最后执行指令</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="clientList.length === 0">
                <td colspan="5" class="table-no-data">
                  {{ isLoading ? '正在拉取活跃客户端…' : '暂无客户端连接信息' }}
                </td>
              </tr>
              <tr v-for="cli in clientList" :key="cli.id">
                <td class="font-mono text-dim">#{{ cli.id }}</td>
                <td class="font-mono client-addr-text">{{ cli.addr }}</td>
                <td class="font-mono text-dim">{{ cli.age }}s</td>
                <td class="font-mono text-dim">{{ cli.idle }}s</td>
                <td class="font-mono">{{ cli.cmd }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  clientList: { type: Array, default: () => [] },
  isLoading: { type: Boolean, default: false },
  refreshClientList: { type: Function, required: true },
})

defineEmits(['close'])
</script>
