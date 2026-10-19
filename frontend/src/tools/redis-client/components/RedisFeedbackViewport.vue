<!-- RedisFeedbackViewport.vue: Redis 客户端空白视口、连接中过渡加载与连接异常诊断排查引导组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  isConnecting: {
    type: Boolean,
    default: false,
  },
  failedConnId: {
    type: String,
    default: '',
  },
  isConnected: {
    type: Boolean,
    default: false,
  },
  lastAttemptedConn: {
    type: Object,
    default: null,
  },
  connectionError: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['retry', 'edit'])
</script>

<template>
  <div class="ardm-empty-viewport">
    <!-- 1. 连接建立中 (Connecting) 反馈诊断状态 -->
    <div v-if="isConnecting" class="conn-feedback-card connecting">
      <div class="feedback-spinner"></div>
      <h4 class="feedback-title">正在连接 Redis 服务...</h4>
      <div class="feedback-sub font-mono">
        {{ lastAttemptedConn?.name || (lastAttemptedConn ? `${lastAttemptedConn.host}:${lastAttemptedConn.port}` : '') }}
      </div>
      <p class="feedback-tip">正在建立 TCP 连接与握手验证，请稍候</p>
    </div>

    <!-- 2. 连接失败 (Failed) 诊断排错与一键重试卡片 -->
    <div v-else-if="failedConnId && !isConnected" class="conn-feedback-card failed">
      <div class="feedback-err-icon"><IconBase name="alert" :size="24" /></div>
      <h4 class="feedback-title-err">Redis 连接失败</h4>
      <div class="feedback-sub font-mono">
        {{ lastAttemptedConn?.name || (lastAttemptedConn ? `${lastAttemptedConn.host}:${lastAttemptedConn.port}` : '') }}
      </div>
      <div class="feedback-err-box font-mono">{{ connectionError }}</div>
      <div class="feedback-troubleshoot">
        <div class="troubleshoot-title">常见排查建议:</div>
        <ul class="troubleshoot-list">
          <li>确认本地或远程 Redis 服务进程已正常启动并在监听对应端口</li>
          <li>确认配置的主机地址 (Host) 与端口 (Port) 正确无误</li>
          <li>若开启了密码认证 (requirepass) 或 ACL 用户体系，请核对凭证</li>
          <li>检查防火墙、云服务器安全组是否放行 Redis 端口</li>
        </ul>
      </div>
      <div class="feedback-actions">
        <button class="btn-fb-retry" @click="emit('retry')">重新尝试连接</button>
        <button class="btn-fb-edit" @click="emit('edit')">修改连接配置</button>
      </div>
    </div>

    <!-- 3. 默认空白引导视口 -->
    <div v-else class="empty-default-box">
      <div class="empty-big-ico">
        <svg class="empty-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
          <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
          <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
          <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
        </svg>
      </div>
      <p>
        {{ isConnected ? '请在左侧选择要查看或编辑的 Key，或点击顶部「服务信息」查看服务状态' : '请先在左侧选择或新建一个 Redis 连接' }}
      </p>
    </div>
  </div>
</template>
