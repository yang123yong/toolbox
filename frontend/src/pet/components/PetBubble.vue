<script setup>
/**
 * PetBubble.vue - YHY 桌宠萌趣对话气泡
 * 依据手册第八章 8.2 与设计规范：
 * - 位于角色头顶正上方，带有科技白卡片与向下指示三角
 * - 左侧呈现当前情绪专属 128×128 原生透明表情头像（7款表情联动）
 * - 自动定时淡出，支持单击立即关闭
 */
const props = defineProps({
  text: {
    type: String,
    default: '',
  },
  visible: {
    type: Boolean,
    default: false,
  },
  expressionSrc: {
    type: String,
    default: '/pet/expressions/normal.webp',
  },
})

const emit = defineEmits(['close'])
</script>

<template>
  <transition name="bubble-pop">
    <div
      v-if="visible && text"
      class="pet-speech-bubble"
      style="--wails-draggable: no-drag;"
      @click.stop="emit('close')"
    >
      <div v-if="expressionSrc" class="bubble-avatar-wrapper">
        <img
          :src="expressionSrc"
          alt="表情"
          class="bubble-avatar-img"
          draggable="false"
        />
      </div>
      <div class="bubble-content">
        <span class="bubble-text">{{ text }}</span>
      </div>
      <!-- 气泡下方指向角色头部的箭头 -->
      <div class="bubble-arrow"></div>
    </div>
  </transition>
</template>

<style scoped>
.pet-speech-bubble {
  position: absolute;
  top: 8px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(255, 255, 255, 0.98);
  border: 1.5px solid #009688;
  border-radius: 14px;
  padding: 7px 11px;
  width: 172px;
  max-width: 180px;
  box-shadow: 0 4px 16px rgba(0, 150, 136, 0.25), 0 2px 8px rgba(0, 0, 0, 0.1);
  z-index: 100;
  cursor: pointer;
  user-select: none;
  -webkit-user-select: none;
  pointer-events: auto;
}

html[data-theme="dark"] .pet-speech-bubble {
  background: rgba(15, 23, 42, 0.96);
  border-color: #38bdf8;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.5), 0 0 14px rgba(56, 189, 248, 0.3);
}

.bubble-avatar-wrapper {
  flex-shrink: 0;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  overflow: hidden;
  background: rgba(0, 150, 136, 0.1);
  border: 1px solid rgba(0, 150, 136, 0.35);
  display: flex;
  align-items: center;
  justify-content: center;
}

html[data-theme="dark"] .bubble-avatar-wrapper {
  background: rgba(56, 189, 248, 0.15);
  border-color: rgba(56, 189, 248, 0.4);
}

.bubble-avatar-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.bubble-content {
  flex: 1;
}

.bubble-text {
  font-size: 11.5px;
  line-height: 1.4;
  color: #0f172a;
  font-weight: 500;
  word-break: break-word;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

html[data-theme="dark"] .bubble-text {
  color: #f1f5f9;
}

.bubble-arrow {
  position: absolute;
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  width: 0;
  height: 0;
  border-left: 6px solid transparent;
  border-right: 6px solid transparent;
  border-top: 7px solid #009688;
}

html[data-theme="dark"] .bubble-arrow {
  border-top-color: #38bdf8;
}

/* 动效过渡 */
.bubble-pop-enter-active,
.bubble-pop-leave-active {
  transition: all 0.22s cubic-bezier(0.34, 1.56, 0.64, 1);
}

.bubble-pop-enter-from,
.bubble-pop-leave-to {
  opacity: 0;
  transform: translateX(-50%) translateY(6px) scale(0.92);
}
</style>
