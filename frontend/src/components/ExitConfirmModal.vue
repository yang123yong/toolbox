<!-- ExitConfirmModal.vue: 应用程序退出/最小化确认弹窗，提供行为选择、偏好记忆与双主题优雅交互 -->
<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import AppLogo from '@/components/AppLogo.vue'
import IconBase from '@/components/IconBase.vue'
import './styles/exit-modal.css'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  defaultAction: {
    type: String,
    default: 'quit', // 'quit' | 'minimize'
  },
})

const emit = defineEmits(['close', 'confirm-quit', 'confirm-minimize', 'remember-preference'])

const selectedAction = ref(props.defaultAction || 'quit')
const rememberChoice = ref(false)

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    selectedAction.value = props.defaultAction || 'quit'
    rememberChoice.value = false
  }
})

function handleCancel() {
  emit('close')
}

function handleConfirm() {
  if (rememberChoice.value) {
    emit('remember-preference', selectedAction.value)
  }
  if (selectedAction.value === 'minimize') {
    emit('confirm-minimize')
  } else {
    emit('confirm-quit')
  }
}

function handleKeydown(e) {
  if (!props.open) return
  if (e.key === 'Escape') {
    e.preventDefault()
    handleCancel()
  } else if (e.key === 'Enter') {
    e.preventDefault()
    handleConfirm()
  } else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') {
    e.preventDefault()
    selectedAction.value = 'minimize'
  } else if (e.key === 'ArrowDown' || e.key === 'ArrowRight') {
    e.preventDefault()
    selectedAction.value = 'quit'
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
      class="exit-modal-backdrop"
      @click.self="handleCancel"
    >
      <div class="exit-modal-card" @click.stop>
        <!-- 弹窗顶栏 -->
        <div class="exit-modal-header">
          <div class="header-left">
            <AppLogo :size="20" :rounded="5" />
            <div class="header-text">
              <span class="header-title">Toolbox 工具箱</span>
              <span class="header-badge">退出确认</span>
            </div>
          </div>
          <button
            class="exit-close-btn"
            type="button"
            title="关闭 (Esc)"
            @click="handleCancel"
          >
            <IconBase name="close" :size="14" />
          </button>
        </div>

        <!-- 弹窗主体内容 -->
        <div class="exit-modal-body">
          <h3 class="exit-prompt-title">您希望如何关闭应用程序？</h3>
          <p class="exit-prompt-sub">请选择关闭方式。若后台正在运行服务或有未保存内容，请谨慎退出。</p>

          <!-- 选项选择卡片列表 -->
          <div class="exit-options-grid">
            <!-- 选项 1：最小化到任务栏 -->
            <div
              class="exit-option-card"
              :class="{ active: selectedAction === 'minimize' }"
              @click="selectedAction = 'minimize'"
            >
              <div class="option-icon-box minimize-icon">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M4 14h6m-6 0v6m0-6l7 7M20 10h-6m6 0V4m0 6l-7-7" />
                </svg>
              </div>
              <div class="option-info">
                <div class="option-title-row">
                  <span class="option-title">最小化到任务栏</span>
                  <span class="option-tag recommend">推荐</span>
                </div>
                <span class="option-desc">隐藏主窗口，保持后台服务 (MQTT、静态站点等) 继续运行</span>
              </div>
              <div class="option-radio">
                <span class="radio-circle" :class="{ checked: selectedAction === 'minimize' }"></span>
              </div>
            </div>

            <!-- 选项 2：直接退出程序 -->
            <div
              class="exit-option-card danger"
              :class="{ active: selectedAction === 'quit' }"
              @click="selectedAction = 'quit'"
            >
              <div class="option-icon-box quit-icon">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M18.36 6.64a9 9 0 1 1-12.73 0" />
                  <line x1="12" y1="2" x2="12" y2="12" />
                </svg>
              </div>
              <div class="option-info">
                <div class="option-title-row">
                  <span class="option-title">彻底退出 Toolbox</span>
                </div>
                <span class="option-desc">关闭所有窗口并终止后台进程与网络调试服务</span>
              </div>
              <div class="option-radio">
                <span class="radio-circle" :class="{ checked: selectedAction === 'quit' }"></span>
              </div>
            </div>
          </div>

          <!-- 底部记忆选项 -->
          <label class="remember-choice-row">
            <input
              v-model="rememberChoice"
              type="checkbox"
              class="remember-checkbox"
            />
            <span class="remember-label">记住我的选择，下次点击关闭直接执行 (可在设置中随时修改)</span>
          </label>
        </div>

        <!-- 弹窗底栏操作按钮 -->
        <div class="exit-modal-footer">
          <div class="footer-tip">
            <kbd class="key-hint">Esc</kbd> 取消 &nbsp;·&nbsp; <kbd class="key-hint">Enter</kbd> 确认
          </div>
          <div class="footer-actions">
            <button class="exit-btn cancel-btn" type="button" @click="handleCancel">
              取消
            </button>
            <button
              class="exit-btn confirm-btn"
              :class="selectedAction === 'quit' ? 'danger' : 'primary'"
              type="button"
              @click="handleConfirm"
            >
              {{ selectedAction === 'quit' ? '彻底退出' : '最小化窗口' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
