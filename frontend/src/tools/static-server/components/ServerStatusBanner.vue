<!-- ServerStatusBanner.vue: 静态文件服务器顶部状态指示横幅与服务启停大按钮组件 -->
<script setup>
defineProps({
  running: {
    type: Boolean,
    default: false,
  },
  port: {
    type: Number,
    default: 8080,
  },
  dir: {
    type: String,
    default: '',
  },
  loading: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['start', 'stop'])
</script>

<template>
  <div class="status-banner" :class="{ active: running }">
    <div class="status-info">
      <div class="status-badge" :class="{ running: running }">
        <span class="pulse-dot"></span>
        {{ running ? 'HTTP 服务运行中 (Running)' : '服务未启动 (Stopped)' }}
      </div>
      <p class="status-desc">
        {{ running ? `已在端口 ${port} 监听文件，物理路径: ${dir}` : '选择本地包含 html/css/js/图片/视频 的文件夹，一键开启局域网 HTTP 访问' }}
      </p>
    </div>
    <div class="banner-actions">
      <button v-if="!running" class="primary-big-btn" :disabled="loading" @click="emit('start')">
        ▶ 启动静态服务
      </button>
      <button v-else class="stop-big-btn" :disabled="loading" @click="emit('stop')">
        ⏹ 停止服务
      </button>
    </div>
  </div>
</template>
