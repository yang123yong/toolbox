<script setup>
defineProps({
  status: {
    type: Object,
    required: true,
  },
  chosenNicIP: {
    type: String,
    default: '',
  },
  activeFilterCount: {
    type: Number,
    default: 0,
  },
  packetsCount: {
    type: Number,
    default: 0,
  },
  isRefreshing: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:chosenNicIP',
  'start',
  'stop',
  'open-filter',
  'clear',
  'export',
  'inject-sample',
  'refresh-status',
  'relaunch-admin',
])
</script>

<template>
  <div class="iptool-toolbar">
    <div class="toolbar-left">
      <!-- 绿色启动按钮 -->
      <button
        class="action-btn start-btn"
        type="button"
        :disabled="status.running"
        title="启动捕包"
        @click="emit('start')"
      >
        <span class="btn-icon">▶</span>
        <span class="btn-text">开始捕包</span>
      </button>

      <!-- 红色停止按钮 -->
      <button
        class="action-btn stop-btn"
        type="button"
        :disabled="!status.running"
        title="停止捕包"
        @click="emit('stop')"
      >
        <span class="btn-icon">■</span>
        <span class="btn-text">停止捕包</span>
      </button>

      <span class="divider"></span>

      <!-- 捕包分析过滤按钮 (附带激活规则徽标) -->
      <button
        class="action-btn filter-btn"
        type="button"
        title="设置端口过滤与数据块匹配规则"
        @click="emit('open-filter', 'port')"
      >
        <svg class="tool-svg-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="3" />
          <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z" />
        </svg>
        <span class="btn-text">捕包分析过滤</span>
        <span v-if="activeFilterCount > 0" class="active-badge">{{ activeFilterCount }}</span>
      </button>

      <!-- 清空报文 -->
      <button
        class="action-btn clear-btn"
        type="button"
        title="清空当前已捕获的报文列表"
        @click="emit('clear')"
      >
        <span class="clear-icon">✕</span>
        <span class="btn-text">清空</span>
      </button>

      <!-- 导出 -->
      <button
        class="action-btn export-btn"
        type="button"
        :disabled="packetsCount === 0"
        title="导出为 JSON 文件"
        @click="emit('export')"
      >
        <svg class="tool-svg-icon" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
          <polyline points="7 10 12 15 17 10" />
          <line x1="12" y1="15" x2="12" y2="3" />
        </svg>
        <span class="btn-text">导出</span>
      </button>

      <!-- 刷新状态与反馈 -->
      <button
        class="action-btn refresh-btn"
        type="button"
        :disabled="isRefreshing"
        title="刷新网卡与当前抓包状态"
        @click="emit('refresh-status')"
      >
        <svg
          class="tool-svg-icon"
          :class="{ 'spin-rotate': isRefreshing }"
          viewBox="0 0 24 24"
          width="14"
          height="14"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <path d="M21.5 2v6h-6M21.34 15.57a10 10 0 1 1-.57-8.38l5.67-5.19" />
        </svg>
        <span class="btn-text">{{ isRefreshing ? '刷新中...' : '刷新' }}</span>
      </button>
    </div>

    <div class="toolbar-right">
      <!-- 网卡快速选择 -->
      <div class="nic-selector" title="选择要监听的网卡">
        <span class="nic-label">网卡:</span>
        <select
          :value="chosenNicIP"
          class="nic-select"
          :disabled="status.running"
          @change="emit('update:chosenNicIP', $event.target.value)"
        >
          <option
            v-for="nic in status.interfaces"
            :key="nic.index + '_' + nic.ipv4"
            :value="nic.ipv4"
          >
            {{ nic.name }} ({{ nic.ipv4 }}) {{ nic.mac ? `[${nic.mac}]` : '' }}
          </option>
        </select>
      </div>

      <!-- 快捷模拟注入 -->
      <button
        class="mock-btn"
        type="button"
        title="生成模拟网络数据包进行解析与过滤验证"
        @click="emit('inject-sample')"
      >
        + 测试数据
      </button>

      <!-- 管理员权限提示胶囊 -->
      <div
        v-if="!status.isAdmin"
        class="admin-notice clickable"
        title="Windows 原始套接字网卡捕包受系统安全策略限制。点击可直接弹出 Windows UAC 确认框以管理员重启 Toolbox，无需手动鼠标右键！"
        @click="emit('relaunch-admin')"
      >
        <span class="notice-icon">🛡️</span>
        <span class="notice-text">点此以管理员重启</span>
      </div>
      <div v-else class="admin-notice admin-active" title="已获得 Windows 管理员权限，支持原生网卡混杂抓包">
        <span class="notice-icon">🛡️</span>
        <span class="notice-text">管理员模式已就绪</span>
      </div>
    </div>
  </div>

  <!-- 错误/权限提示横幅 -->
  <div v-if="status.errorMessage" class="error-banner">
    <span class="error-icon">⚠️</span>
    <span class="error-text">{{ status.errorMessage }}</span>
    <button v-if="!status.isAdmin" class="admin-elevate-btn" type="button" @click="emit('relaunch-admin')">
      🛡️ 一键以管理员重启
    </button>
    <button class="ghost-link" type="button" @click="emit('inject-sample')">
      注入测试报文
    </button>
  </div>
</template>

<style scoped>
.tool-svg-icon {
  flex-shrink: 0;
  display: inline-block;
  vertical-align: middle;
}

.spin-rotate {
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
