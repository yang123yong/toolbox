<!-- Redis 慢查询日志 Slowlog 监控弹窗组件：查看各条慢指令明细、执行时间与微秒耗时并支持一键清空 -->
<template>
  <div v-if="visible" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-dialog" style="max-width: 800px">
      <div class="dialog-header">
        <div class="dlg-title-with-icon">
          <svg class="title-svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <circle cx="12" cy="12" r="10"></circle>
            <polyline points="12 6 12 12 16 14"></polyline>
          </svg>
          <h3>Redis 慢查询日志 (Slowlog)</h3>
        </div>
        <button class="btn-dialog-close" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <div class="slowlog-top-actions">
          <button class="btn-dlg-secondary" @click="openSlowlog">
            <svg class="btn-svg-mini" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M23 4v6h-6"></path>
              <path d="M1 20v-6h6"></path>
              <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
            </svg>
            <span>刷新日志</span>
          </button>
          <button class="btn-dlg-danger" @click="resetSlowlog">
            <svg class="btn-svg-mini" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <polyline points="3 6 5 6 21 6"></polyline>
              <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
            </svg>
            <span>清空慢查询记录</span>
          </button>
        </div>
        <div class="dialog-table-scroll">
          <table class="ardm-data-table">
            <thead>
              <tr>
                <th style="width: 70px">ID</th>
                <th style="width: 150px">记录时间</th>
                <th style="width: 100px">执行耗时</th>
                <th>命令及参数</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="slowlogList.length === 0">
                <td colspan="4" class="table-no-data">
                  {{ isLoading ? '正在读取慢日志…' : '暂无超出阈值的慢查询记录' }}
                </td>
              </tr>
              <tr v-for="log in slowlogList" :key="log.id">
                <td class="font-mono text-dim">#{{ log.id }}</td>
                <td class="font-mono text-dim">{{ log.time }}</td>
                <td class="font-mono slow-duration-text">{{ log.durationMicros }}µs</td>
                <td class="font-mono">{{ (log.args || []).join(' ') }}</td>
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
  slowlogList: { type: Array, default: () => [] },
  isLoading: { type: Boolean, default: false },
  openSlowlog: { type: Function, required: true },
  resetSlowlog: { type: Function, required: true },
})

defineEmits(['close'])
</script>
