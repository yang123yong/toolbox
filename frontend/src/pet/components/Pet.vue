<script setup>
/**
 * Pet.vue - 悠悠 纯净桌面萌宠核心舞台组件（位置记忆+昼夜关怀+零CPU休眠版）
 * 完备支持：
 * - 记忆上次桌面位置 (退出或下次打开自动恢复)
 * - 0.0% CPU 极低功耗休眠策略 (2分钟无交互入睡后彻底停止渲染调度)
 * - 智能昼夜问候 + 45分钟久坐喝水健康关怀
 * - 单击戳戳萌趣互动、双击呼出工具箱、悬停右上角退出
 */
import { onMounted, onUnmounted, ref, computed, watch, nextTick } from 'vue'
import { WindowSetSize } from '@wailsjs/runtime/runtime'
import '@/pet/styles/pet.css'
import { ANIMATION_STATES, getActionConfig } from '../config/petConfig.js'
import { usePetState } from '../composables/usePetState.js'
import { usePetInteraction } from '../composables/usePetInteraction.js'
import { usePetAIBehavior } from '../composables/usePetAIBehavior.js'
import { usePetCare } from '../composables/usePetCare.js'
import { usePetNeeds } from '../composables/usePetNeeds.js'
import { usePetLifeEvents } from '../composables/usePetLifeEvents.js'
import { useAI } from '@/composables/useAI.js'
import PetCharacter from './PetCharacter.vue'
import PetBubble from './PetBubble.vue'
import PetAIChat from './PetAIChat.vue'

const petCare = usePetCare({ poll: true })
const personality = computed(() => petCare.attributes.value?.personality?.id || 'discovering')
const petState = usePetState({ personality })
const interaction = usePetInteraction(petState)
let lastCareEvent = null
let localPokePending = false
watch(petCare.attributes, (state) => {
  if (!state) return
  petState.setResting(state.resting)
  const event = state.events?.[0]
  const key = event ? `${event.at}-${event.action}` : ''
  const previous = lastCareEvent
  lastCareEvent = key
  // Establish a baseline on startup; saved memories should not replay.
  if (previous === null || !key || key === previous || localPokePending || event.action === 'chat') return
  const animations = { feed: 'happy', play: 'happy', pet: 'shy', wake: 'wave' }
  if (animations[event.action]) petState.playAction(animations[event.action], undefined, { force: true, priority: 50 })
  interaction.showSpeech(event.message, 3500)
})

async function handlePetPoke() {
  if (petCare.isActing.value) return
  const wasResting = petCare.attributes.value?.resting
  if (!wasResting) petBehavior.handlePokeAI()
  localPokePending = true
  try {
    const result = await petCare.interact(wasResting ? 'wake' : 'pet')
    petState.setResting(result.attributes.resting)
    if (wasResting && result.accepted) {
      petState.playAction('wave', undefined, { force: true, priority: 50 })
      interaction.showSpeech(result.message, 3000)
    }
  } catch (err) { interaction.showSpeech(err?.message || String(err), 3500) }
  finally { localPokePending = false }
}
const { aiConfig, loadConfig } = useAI()

const isAIEnabled = computed(() => aiConfig.value?.enabled !== false)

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
const CHAT_WIDTH = 360
const CHAT_HEIGHT = 580

const isAIChatOpen = ref(false)
const petBehavior = usePetAIBehavior(petState, interaction, { aiConfig, isAIChatOpen })
usePetNeeds(petState, interaction, petCare, isAIChatOpen, petBehavior.isDeciding)
const lifeEvents = usePetLifeEvents(petState, interaction, petCare, isAIChatOpen, petBehavior.isDeciding)

async function openAIChat() {
  isAIChatOpen.value = true
  try {
    if (window?.go?.main?.App?.GetPetPosition) {
      const pos = await window.go.main.App.GetPetPosition()
      if (pos) {
        const dx = CHAT_WIDTH - pos.width
        const dy = CHAT_HEIGHT - pos.height
        const targetX = Math.max(0, pos.x - dx)
        const targetY = Math.max(0, pos.y - dy)
        if (window?.go?.main?.App?.SetPetPosition) {
          await window.go.main.App.SetPetPosition(targetX, targetY)
        }
      }
    }
    WindowSetSize(CHAT_WIDTH, CHAT_HEIGHT)
  } catch (e) {}
}

async function closeAIChat() {
  isAIChatOpen.value = false
  try {
    if (window?.go?.main?.App?.GetPetPosition) {
      const pos = await window.go.main.App.GetPetPosition()
      if (pos) {
        const dx = BASE_WIDTH - pos.width
        const dy = BASE_HEIGHT - pos.height
        const targetX = Math.max(0, pos.x - dx)
        const targetY = Math.max(0, pos.y - dy)
        if (window?.go?.main?.App?.SetPetPosition) {
          await window.go.main.App.SetPetPosition(targetX, targetY)
        }
      }
    }
    WindowSetSize(BASE_WIDTH, BASE_HEIGHT)
  } catch (e) {}
}

let aiPollTimer = null
let greetingTimer = null
let toolboxWatcherStartTimer = null
let isUnmounted = false
const redrawTimers = []

watch(isAIEnabled, (enabled) => {
  if (!enabled && isAIChatOpen.value) {
    closeAIChat()
  }
})

function toggleAIChat() {
  if (!isAIEnabled.value) {
    interaction.showSpeech('AI 智能体已关闭，可在偏好设置开启~', 3000)
    return
  }
  if (isAIChatOpen.value) {
    closeAIChat()
  } else {
    openAIChat()
  }
}

function handleAIStart() {
  petState.playAction(ANIMATION_STATES.WORKING, 0, { force: true, priority: 60 })
}

function handleAIResponse(msg) {
  petCare.refresh()
  let nextAnim = ANIMATION_STATES.NOD
  if (msg?.mood === 'shy') nextAnim = ANIMATION_STATES.SHY
  else if (msg?.mood === 'alert') nextAnim = ANIMATION_STATES.SURPRISED
  else if (msg?.mood === 'working') nextAnim = ANIMATION_STATES.WORKING
  else if (msg?.mood === 'normal') nextAnim = ANIMATION_STATES.IDLE

  petState.playAction(nextAnim, getActionConfig(nextAnim).durationMs || 3200, { force: true, priority: 60 })
  const shortText = msg?.content ? (msg.content.length > 26 ? msg.content.substring(0, 24) + '...' : msg.content) : '收到啦！'
  interaction.showSpeech(shortText, 3500)
}

function handleAIError() {
  petState.playAction(ANIMATION_STATES.SURPRISED, 3200, { force: true, priority: 60 })
  interaction.showSpeech('唔...连接出错了，检查下设置中心吧', 3500)
}

function handleDragEnd() {
  interaction.onDragEnd()
  if (typeof window !== 'undefined' && window?.go?.main?.App?.ForceRedrawPetWindow) {
    window.go.main.App.ForceRedrawPetWindow()
  }
}

watch(isSpeechVisible, () => {
  nextTick(() => {
    if (typeof window !== 'undefined' && window?.go?.main?.App?.ForceRedrawPetWindow) {
      window.go.main.App.ForceRedrawPetWindow()
    }
  })
})

onMounted(async () => {
  if (typeof document !== 'undefined') {
    document.documentElement.classList.add('pet-mode')
    document.body.classList.add('pet-mode')
    document.documentElement.style.backgroundColor = 'transparent'
    document.body.style.backgroundColor = 'transparent'
  }
  try {
    WindowSetSize(BASE_WIDTH, BASE_HEIGHT)
  } catch (err) {}
  try {
    if (window?.go?.main?.App?.RemovePetBorder) {
      window.go.main.App.RemovePetBorder()
    }
  } catch (err) {}

  // Linux 透明窗口：在 DOM 就绪后多轮触发 GTK 底板清空，
  // 防止工具箱按钮启动时父进程 WebKit 共享显存导致首帧残影。
  // 100ms / 300ms / 800ms 三个时间点覆盖 GTK 窗口初始化的不同阶段。
  if (typeof window !== 'undefined' && window?.go?.main?.App?.ForceRedrawPetWindow) {
    const redrawSchedule = [100, 300, 800]
    redrawSchedule.forEach(delay => {
      redrawTimers.push(setTimeout(() => {
        if (isUnmounted) return
        try { window.go.main.App.ForceRedrawPetWindow() } catch (_) {}
      }, delay))
    })
  }

  // 0. 加载 AI 启用状态并建立轮询与焦点同步
  try {
    await loadConfig()
  } catch (e) {}
  if (isUnmounted) return
  aiPollTimer = setInterval(() => {
    loadConfig()
  }, 2000)
  window.addEventListener('focus', loadConfig)

  // 1. 恢复上次记忆的桌面坐标
  await petState.loadAndApplyPosition()
  if (isUnmounted) return

  // 2. 启动智能昼夜问候 (唤起后立即向主人打招呼)
  greetingTimer = setTimeout(() => {
    if (!petState.isResting.value) interaction.triggerGreeting()
  }, 150)

  // 3. 启动 45 分钟久坐喝水健康关怀追踪
  interaction.startSedentaryTracker()

  // 4. 启动工具箱状态监听 (在开场问候结束后接入工作监听，避免启动时打招呼与工作动作竞争交叉)
  toolboxWatcherStartTimer = setTimeout(() => {
    interaction.startToolboxWatcher()
  }, 2200)
})

onUnmounted(() => {
  isUnmounted = true
  redrawTimers.forEach((timer) => clearTimeout(timer))
  redrawTimers.length = 0
  if (greetingTimer) {
    clearTimeout(greetingTimer)
    greetingTimer = null
  }
  if (toolboxWatcherStartTimer) {
    clearTimeout(toolboxWatcherStartTimer)
    toolboxWatcherStartTimer = null
  }
  if (aiPollTimer) {
    clearInterval(aiPollTimer)
    aiPollTimer = null
  }
  window.removeEventListener('focus', loadConfig)
})
</script>

<template>
  <div class="pet-root" @contextmenu.prevent="toggleAIChat">
    <!-- 1. 悬停微型关闭按钮 (AI 面板打开时隐藏，避免顶栏重叠) -->
    <button
      v-if="!isAIChatOpen"
      class="pet-hover-close-btn"
      title="退出桌宠"
      @click.stop="closePet"
    >
      ✕
    </button>

    <!-- 2. 微型 AI 呼唤胶囊按钮 (AI 面板打开时隐藏；全局停用时彻底隐藏) -->
    <button
      v-if="!isAIChatOpen && isAIEnabled"
      class="pet-ai-pill-btn"
      title="陪悠悠聊天（也可右键桌宠）"
      @click.stop="toggleAIChat"
    >
      ✨ AI
    </button>

    <!-- 3. 通义千问多模态智能对话面板 (展开时浮现在头顶正上方) -->
    <PetAIChat
      :open="isAIChatOpen"
      :pet-context="JSON.stringify({ animation: currentAnimation, mood, toolboxVisible: petState.isToolboxWorking.value })"
      @close="closeAIChat"
      @ai-start="handleAIStart"
      @ai-response="handleAIResponse"
      @ai-error="handleAIError"
    />

    <!-- 4. 头顶萌趣对话气泡 (带有 4 款标准表情头像贴纸联动，聊天面板打开时隐藏避免重叠) -->
    <PetBubble
      v-if="!isAIChatOpen"
      :text="speechText"
      :visible="isSpeechVisible"
      :expression-src="currentExpression"
      :choices="lifeEvents.visibleEvent.value?.choices || []"
      :busy="petCare.isActing.value"
      @close="hideSpeech"
      @choose="lifeEvents.respond"
    />

    <!-- 5. 角色核心渲染舞台 (居中紧凑渲染，足底扎根) -->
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
        @poke="handlePetPoke"
        @dblclick="handleDoubleClick"
        @dragend="handleDragEnd"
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

/* 悬停微型 AI 呼唤胶囊按钮 */
.pet-ai-pill-btn {
  position: absolute;
  top: 6px;
  left: 6px;
  height: 20px;
  padding: 0 7px;
  border-radius: 10px;
  border: 1px solid rgba(0, 150, 136, 0.45);
  background: #ffffff;
  color: #009688;
  font-size: 11px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 3px;
  cursor: pointer;
  opacity: 0.85;
  transform: scale(0.92);
  transition: all 0.2s ease;
  z-index: 500;
  outline: none;
  box-shadow: none !important;
}

.pet-root:hover .pet-ai-pill-btn,
.pet-ai-pill-btn.active {
  opacity: 1;
  transform: scale(1);
}

.pet-ai-pill-btn:hover,
.pet-ai-pill-btn.active {
  background: #009688;
  color: #ffffff;
  border-color: #009688;
  box-shadow: none !important;
}

html[data-theme="dark"] .pet-ai-pill-btn {
  background: #1e293b;
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.45);
}

html[data-theme="dark"] .pet-ai-pill-btn:hover,
html[data-theme="dark"] .pet-ai-pill-btn.active {
  background: #0284c7;
  color: #ffffff;
  border-color: #38bdf8;
  box-shadow: none !important;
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
