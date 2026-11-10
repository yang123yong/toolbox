<script setup>
/**
 * Pet.vue - YHY 纯净桌面萌宠核心舞台组件（位置记忆+昼夜关怀+零CPU休眠版）
 * 完备支持：
 * - 记忆上次桌面位置 (退出或下次打开自动恢复)
 * - 0.0% CPU 极低功耗休眠策略 (2分钟无交互入睡后彻底停止渲染调度)
 * - 智能昼夜问候 + 45分钟久坐喝水健康关怀
 * - 单击戳戳萌趣互动、双击呼出工具箱、悬停右上角退出
 */
import { onMounted } from 'vue'
import { WindowSetSize } from '@wailsjs/runtime/runtime'
import '@/pet/styles/pet.css'
import { usePetState } from '../composables/usePetState.js'
import { usePetInteraction } from '../composables/usePetInteraction.js'
import PetCharacter from './PetCharacter.vue'
import PetBubble from './PetBubble.vue'

const petState = usePetState()
const interaction = usePetInteraction(petState)

const {
  currentAnimation,
  currentFrameSrc,
  mood,
  scaleRatio,
  currentExpression,
} = petState

const {
  speechText,
  isSpeechVisible,
  showSpeech,
  hideSpeech,
  handlePoke,
  handleDoubleClick,
  handleMouseEnter,
  handleMouseLeave,
  closePet,
} = interaction

const BASE_WIDTH = 200
const BASE_HEIGHT = 240

onMounted(async () => {
  try {
    WindowSetSize(BASE_WIDTH, BASE_HEIGHT)
  } catch (err) {}
  try {
    if (window?.go?.main?.App?.RemovePetBorder) {
      window.go.main.App.RemovePetBorder()
    }
  } catch (err) {}

  // 1. 恢复上次记忆的桌面坐标
  await petState.loadAndApplyPosition()

  // 2. 启动智能昼夜问候
  setTimeout(() => {
    interaction.triggerGreeting()
  }, 1000)

  // 3. 启动 45 分钟久坐喝水健康关怀追踪
  interaction.startSedentaryTracker()

  // 4. 启动工具箱状态监听 (打开进入工作，隐藏/退出退出工作)
  interaction.startToolboxWatcher()
})
</script>

<template>
  <div class="pet-root" @contextmenu.prevent>
    <!-- 1. 悬停微型关闭按钮 (仅在鼠标悬停宠物时浮现，轻点即可退出) -->
    <button
      class="pet-hover-close-btn"
      title="退出桌宠"
      @click.stop="closePet"
    >
      ✕
    </button>

    <!-- 2. 头顶萌趣对话气泡 (带有 4 款标准表情头像贴纸联动) -->
    <PetBubble
      :text="speechText"
      :visible="isSpeechVisible"
      :expression-src="currentExpression"
      @close="hideSpeech"
    />

    <!-- 3. 角色核心渲染舞台 (居中紧凑渲染，足底扎根) -->
    <div
      class="pet-character-container"
      @mouseenter="handleMouseEnter"
      @mouseleave="handleMouseLeave"
    >
      <PetCharacter
        :frame-src="currentFrameSrc"
        :animation-state="currentAnimation"
        :mood="mood"
        :scale-ratio="scaleRatio"
        @poke="handlePoke"
        @dblclick="handleDoubleClick"
        @dragend="interaction.onDragEnd"
      />
    </div>
  </div>
</template>

<style scoped>
.pet-root {
  position: relative;
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  background: transparent !important;
  overflow: hidden;
  user-select: none;
  -webkit-user-select: none;
}

/* 悬停微型关闭按钮 */
.pet-hover-close-btn {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 1px solid rgba(0, 150, 136, 0.4);
  background: rgba(255, 255, 255, 0.85);
  color: #64748b;
  font-size: 11px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  opacity: 0;
  transform: scale(0.85);
  transition: all 0.2s ease;
  z-index: 500;
  padding: 0;
  outline: none;
}

.pet-root:hover .pet-hover-close-btn {
  opacity: 0.75;
  transform: scale(1);
}

.pet-hover-close-btn:hover {
  opacity: 1 !important;
  color: #ef4444;
  border-color: #ef4444;
  background: #ffffff;
}

html[data-theme="dark"] .pet-hover-close-btn {
  background: rgba(30, 41, 59, 0.88);
  color: #94a3b8;
  border-color: rgba(56, 189, 248, 0.4);
}

html[data-theme="dark"] .pet-hover-close-btn:hover {
  color: #f87171;
  border-color: #f87171;
  background: #0f172a;
}

.pet-character-container {
  position: relative;
  width: 100%;
  height: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  outline: none !important;
  border: none !important;
}
</style>