<!-- ConfirmDialog.vue: 全局通用确认弹窗，替代原生 window.confirm，统一项目内二次确认交互与主题风格 -->
<script setup>
import { onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  title: {
    type: String,
    default: '确认操作',
  },
  message: {
    type: String,
    default: '',
  },
  confirmText: {
    type: String,
    default: '确定',
  },
  cancelText: {
    type: String,
    default: '取消',
  },
  danger: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['confirm', 'cancel'])

function handleCancel() {
  emit('cancel')
}

function handleConfirm() {
  emit('confirm')
}

function handleKeydown(e) {
  if (!props.open) return
  if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    handleCancel()
  } else if (e.key === 'Enter') {
    e.preventDefault()
    e.stopPropagation()
    handleConfirm()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="confirm-dialog-backdrop"
      @click.self="handleCancel"
    >
      <div
        class="confirm-dialog-card"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
      >
        <div class="confirm-dialog-header">
          <span class="confirm-dialog-icon" :class="{ 'is-danger': danger }">
            <IconBase :name="danger ? 'alert' : 'alert-circle'" :size="16" />
          </span>
          <span class="confirm-dialog-title">{{ title }}</span>
        </div>
        <p class="confirm-dialog-message">{{ message }}</p>
        <div class="confirm-dialog-footer">
          <button class="confirm-dialog-btn ghost" type="button" @click="handleCancel">
            {{ cancelText }}
          </button>
          <button
            class="confirm-dialog-btn"
            :class="danger ? 'danger' : 'primary'"
            type="button"
            @click="handleConfirm"
          >
            {{ confirmText }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.confirm-dialog-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(6, 12, 22, 0.58);
  backdrop-filter: blur(2px);
}

.confirm-dialog-card {
  width: min(420px, 100%);
  padding: 18px 20px 16px;
  border-radius: 12px;
  border: 1px solid var(--border-strong, var(--border));
  background: var(--bg-panel);
  color: var(--text);
  box-shadow: var(--shadow, 0 18px 40px rgba(0, 0, 0, 0.35));
  animation: confirm-dialog-in 0.16s ease-out;
}

@keyframes confirm-dialog-in {
  from {
    opacity: 0;
    transform: translateY(6px) scale(0.98);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.confirm-dialog-header {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 10px;
}

.confirm-dialog-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  border-radius: 8px;
  color: var(--accent);
  background: var(--accent-subtle, rgba(90, 169, 255, 0.16));
}

.confirm-dialog-icon.is-danger {
  color: var(--danger, #ef4444);
  background: rgba(239, 68, 68, 0.14);
}

.confirm-dialog-title {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
}

.confirm-dialog-message {
  margin: 0 0 18px;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--text-dim);
  white-space: pre-wrap;
  word-break: break-word;
}

.confirm-dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.confirm-dialog-btn {
  min-width: 74px;
  height: 30px;
  padding: 0 14px;
  border-radius: 7px;
  border: 1px solid var(--border);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
}

.confirm-dialog-btn.ghost {
  color: var(--text-dim);
  background: var(--code-bg);
}

.confirm-dialog-btn.ghost:hover {
  color: var(--text);
  background: var(--bg-elevated);
}

.confirm-dialog-btn.primary {
  color: var(--btn-text, #0d1727);
  background: var(--accent);
  border-color: var(--accent);
}

.confirm-dialog-btn.primary:hover {
  background: var(--accent-hover, #4599f5);
}

.confirm-dialog-btn.danger {
  color: #ffffff;
  background: var(--danger, #ef4444);
  border-color: var(--danger, #ef4444);
}

.confirm-dialog-btn.danger:hover {
  filter: brightness(1.08);
}
</style>
