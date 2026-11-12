<!-- SSHHostKeyModal.vue: SSH 主机公钥指纹首次连接信任确认模态框 (替代 Win32 默认弹窗) -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  visible: { type: Boolean, default: false },
  request: { type: Object, default: () => null },
})

const emit = defineEmits(['confirm', 'close'])

const { copy, copied } = useClipboard()

function handleCopyFingerprint() {
  if (props.request?.fingerprint) {
    copy(props.request.fingerprint)
  }
}
</script>

<template>
  <div v-if="visible && request" class="ssh-modal-backdrop" @click.self="emit('confirm', false)">
    <div class="ssh-mini-modal hostkey-confirm-modal" @click.stop>
      <!-- 模态框顶部：安全护盾图标与标题 -->
      <div class="confirm-modal-header">
        <div class="confirm-modal-icon security">
          <IconBase name="shield" :size="18" />
        </div>
        <div class="modal-title-wrap">
          <h4 class="mini-modal-title">确认 SSH 主机公钥指纹</h4>
          <span class="modal-sub-tag">首次连接安全认证</span>
        </div>
      </div>

      <!-- 模态框正文说明 -->
      <p class="confirm-modal-desc">
        正在尝试首次连接到目标服务器，请核对该主机的公钥指纹以防范中间人攻击：
      </p>

      <!-- 目标主机信息卡片 -->
      <div class="hostkey-info-card">
        <div class="info-row">
          <span class="info-label">目标主机</span>
          <span class="info-val host-address">
            <IconBase name="server" :size="12" />
            {{ request.hostname }} ({{ request.remote }})
          </span>
        </div>
        <div v-if="request.keyType" class="info-row">
          <span class="info-label">密钥算法</span>
          <span class="info-val key-type-badge">{{ request.keyType }}</span>
        </div>
      </div>

      <!-- 指纹代码展示框 -->
      <div class="fingerprint-box">
        <div class="fingerprint-head">
          <span class="fp-title">公钥指纹 (SHA256)</span>
          <button
            class="fp-copy-btn"
            type="button"
            :title="copied ? '已复制到剪贴板' : '复制完整指纹字符串'"
            @click="handleCopyFingerprint"
          >
            <IconBase :name="copied ? 'check' : 'copy'" :size="11" />
            <span>{{ copied ? '已复制' : '复制' }}</span>
          </button>
        </div>
        <div class="fingerprint-code" :title="request.fingerprint">
          {{ request.fingerprint }}
        </div>
      </div>

      <!-- 安全说明 -->
      <p class="hostkey-security-tip">
        确认信任后，该公钥将保存至本地 <code>known_hosts</code> 记录中。后续连接若指纹发生非预期变动将自动阻止并发出警报。
      </p>

      <!-- 底部操作按钮 -->
      <div class="mini-modal-footer">
        <button
          class="ssh-btn cancel-btn"
          type="button"
          @click="emit('confirm', false)"
        >
          取消连接
        </button>
        <button
          class="ssh-btn primary-btn"
          type="button"
          @click="emit('confirm', true)"
        >
          <IconBase name="shield" :size="13" />
          <span>信任并继续连接</span>
        </button>
      </div>
    </div>
  </div>
</template>

