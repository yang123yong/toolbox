<!-- ShortcutPromptModal.vue: 首次打开引导用户创建桌面快捷方式的高质感弹窗 -->
<script setup>
import AppLogo from '@/components/AppLogo.vue'
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits(['confirm', 'cancel'])
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="shortcut-modal-backdrop" @click="emit('cancel')">
      <div class="shortcut-modal-card" @click.stop>
        <!-- 头部图标与品牌展示 -->
        <div class="shortcut-modal-hero">
          <div class="logo-outer-glow">
            <AppLogo :size="48" :rounded="14" />
          </div>
          <h3 class="modal-title">创建桌面快捷方式</h3>
          <p class="modal-subtitle">
            检测到您当前桌面上暂无快捷方式，是否为 <strong>Toolbox 工具箱</strong> 生成桌面快捷方式，以便下次一键快速启动？
          </p>
        </div>

        <!-- 优势特点微型列表 -->
        <div class="shortcut-feature-box">
          <div class="feature-item">
            <IconBase name="activity" :size="14" class="feature-icon" />
            <span>常驻桌面，无需深入文件夹翻找应用程序</span>
          </div>
          <div class="feature-item">
            <IconBase name="grid" :size="14" class="feature-icon" />
            <span>多工具秒级直达，随用随走</span>
          </div>
        </div>

        <!-- 底部操作按钮 -->
        <div class="shortcut-modal-actions">
          <button
            class="action-btn cancel-btn"
            type="button"
            :disabled="loading"
            @click="emit('cancel')"
          >
            暂不需要
          </button>

          <button
            class="action-btn confirm-btn"
            type="button"
            :disabled="loading"
            @click="emit('confirm')"
          >
            <IconBase v-if="!loading" name="plus" :size="13" />
            <span>{{ loading ? '正在创建...' : '立即创建桌面快捷方式' }}</span>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.shortcut-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 999999;
  background: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  animation: fadeIn 0.18s ease-out;
}

.shortcut-modal-card {
  width: 90%;
  max-width: 440px;
  background: var(--bg-primary, #ffffff);
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 14px;
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.25);
  padding: 24px;
  box-sizing: border-box;
  animation: slideUp 0.2s cubic-bezier(0.16, 1, 0.3, 1);
}

.shortcut-modal-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.logo-outer-glow {
  padding: 8px;
  border-radius: 20px;
  background: rgba(59, 130, 246, 0.08);
  margin-bottom: 12px;
}

.modal-title {
  margin: 0 0 8px;
  font-size: 17px;
  font-weight: 600;
  color: var(--text, #1e293b);
}

.modal-subtitle {
  margin: 0;
  font-size: 13px;
  color: var(--text-secondary, #64748b);
  line-height: 1.5;
}

.shortcut-feature-box {
  margin: 18px 0;
  padding: 12px 14px;
  background: var(--bg-secondary, #f8fafc);
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--text-secondary, #64748b);
}

.feature-icon {
  color: #2563eb;
  flex-shrink: 0;
}

.shortcut-modal-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.action-btn {
  flex: 1;
  height: 36px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: all 0.15s ease;
}

.cancel-btn {
  background: transparent;
  border: 1px solid var(--border-color, #cbd5e1);
  color: var(--text-secondary, #64748b);
}

.cancel-btn:hover {
  background: var(--bg-hover, #f1f5f9);
  color: var(--text, #1e293b);
}

.confirm-btn {
  background: #2563eb;
  border: 1px solid #1d4ed8;
  color: #ffffff;
  box-shadow: 0 2px 6px rgba(37, 99, 235, 0.25);
}

.confirm-btn:hover {
  background: #1d4ed8;
}

.confirm-btn:disabled,
.cancel-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

@keyframes slideUp {
  from { opacity: 0; transform: translateY(12px) scale(0.96); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}

/* 暗色模式适配 */
html[data-theme="dark"] .shortcut-modal-card {
  background: #161b22;
  border-color: #30363d;
}

html[data-theme="dark"] .modal-title {
  color: #f0f6fc;
}

html[data-theme="dark"] .modal-subtitle {
  color: #8b949e;
}

html[data-theme="dark"] .shortcut-feature-box {
  background: #0d1117;
  border-color: #30363d;
}

html[data-theme="dark"] .feature-item {
  color: #8b949e;
}

html[data-theme="dark"] .cancel-btn {
  border-color: #30363d;
  color: #8b949e;
}

html[data-theme="dark"] .cancel-btn:hover {
  background: #21262d;
  color: #f0f6fc;
}
</style>

