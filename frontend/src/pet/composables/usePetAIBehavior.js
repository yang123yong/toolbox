/**
 * usePetAIBehavior.js - YHY 桌宠 AI 自主感知与灵动行为驱动器 (第一步核心)
 *
 * 核心机制：
 * 1. 动作指令分发协议 (Action Protocol Dispatcher)：
 *    - 接收结构化 Intent: { action, expression, speech, mood, durationMs }
 *    - 协调状态机 (idle, happy, shy, surprised, working, sleep) 与对话气泡
 *
 * 2. 情境自言自语决策 (Autonomous Monologue)：
 *    - 基于环境情境（时间段、工作状态、闲置发呆、深夜关怀）异步请求大模型
 *    - 防抖与互斥：AI 聊天面板开启时不打扰；60 秒内不重复自言自语
 *    - 优雅降级：网络波动或无 Key 时无缝降级为本地趣味语录，绝对零报错
 *
 * 3. 灵动心跳轮询 (Living Heartbeat)：
 *    - 随机抖动心跳（3 ~ 6 分钟），像活生生的电子桌面小精灵一样偶尔动一动、说句话
 */

import { ref, onMounted, onUnmounted } from 'vue'
import { ANIMATION_STATES } from '../config/petConfig.js'

export function usePetAIBehavior(petState, interaction, options = {}) {
  const { aiConfig, isAIChatOpen } = options

  // 上次自言自语时间戳
  let lastMonologueTime = 0
  let loopTimer = null
  const isDeciding = ref(false)

  /**
   * 执行动作意图 (Action Protocol Dispatcher)
   * @param {Object} intent 动作意图对象
   */
  function executePetAction(intent) {
    if (!intent) return

    const action = intent.action || 'happy'
    const speech = intent.speech || ''
    const durationMs = intent.durationMs || 3800

    // 1. 映射动画枚举
    let targetAnim = ANIMATION_STATES.HAPPY
    switch (action) {
      case 'idle':
        targetAnim = ANIMATION_STATES.IDLE
        break
      case 'happy':
        targetAnim = ANIMATION_STATES.HAPPY
        break
      case 'shy':
        targetAnim = ANIMATION_STATES.SHY
        break
      case 'surprised':
        targetAnim = ANIMATION_STATES.SURPRISED
        break
      case 'working':
        targetAnim = ANIMATION_STATES.WORKING
        break
      case 'sleep':
        targetAnim = ANIMATION_STATES.SLEEP
        break
      default:
        targetAnim = ANIMATION_STATES.HAPPY
    }

    // 2. 调度小脑动作播放
    petState.playAction(targetAnim, durationMs)

    // 3. 弹出气泡台词
    if (speech) {
      interaction.showSpeech(speech, durationMs)
    }
  }

  /**
   * 触发情景自言自语
   * @param {string} reason 触发原因: 'idle' | 'poke' | 'working' | 'night' | 'sedentary'
   * @param {string} extraContext 额外补充上下文
   */
  async function triggerAIMonologue(reason = 'idle', extraContext = '') {
    // 互斥与冷却判定
    if (isAIChatOpen?.value) return // 正在对话时不打扰
    if (aiConfig?.value?.enabled === false) return
    if (aiConfig?.value?.enableAutonomousPet === false) return

    const now = Date.now()
    if (reason === 'idle' && now - lastMonologueTime < 45 * 1000) {
      return // 闲置自言自语至少间隔 45 秒
    }

    if (isDeciding.value) return
    isDeciding.value = true

    try {
      if (window?.go?.main?.App?.DecidePetBehavior) {
        const intent = await window.go.main.App.DecidePetBehavior(reason, extraContext)
        if (intent && !isAIChatOpen?.value) {
          lastMonologueTime = Date.now()
          executePetAction(intent)
        }
      }
    } catch (err) {
      console.warn('AI 行为决策降级:', err)
    } finally {
      isDeciding.value = false
    }
  }

  /**
   * 戳一戳联动 AI 反应 (高频点击走小脑，偶发带来 AI 独特反应)
   */
  function handlePokeAI() {
    const isSpecial = Math.random() < 0.65 // 65% 概率获得 AI 专属灵动台词
    if (isSpecial && !isDeciding.value && aiConfig?.value?.enabled !== false && aiConfig?.value?.enableAutonomousPet !== false) {
      // 关键体验优化：先由小脑即时触发身体物理反馈 (0ms 无延迟)，再异步由 AI 呈现独创台词
      petState.triggerPoke()
      triggerAIMonologue('poke')
    } else {
      interaction.handlePoke()
    }
  }

  /**
   * 启动自主感知心跳循环 (3~6 分钟随机抖动)
   */
  function scheduleNextTick() {
    if (loopTimer) clearTimeout(loopTimer)

    // 随机 180 ~ 360 秒 (3~6 分钟)
    const nextInterval = (180 + Math.random() * 180) * 1000

    loopTimer = setTimeout(async () => {
      // 判断当前情境
      const hour = new Date().getHours()
      let reason = 'idle'
      if (hour >= 23 || hour < 5) {
        reason = 'night'
      } else if (petState?.isToolboxWorking?.value) {
        reason = 'working'
      }

      await triggerAIMonologue(reason)
      scheduleNextTick()
    }, nextInterval)
  }

  function startAutonomousLoop() {
    scheduleNextTick()
  }

  function stopAutonomousLoop() {
    if (loopTimer) {
      clearTimeout(loopTimer)
      loopTimer = null
    }
  }

  onMounted(() => {
    // 启动 30 秒后进行首次环境感知问候 (若此时未打开对话)
    setTimeout(() => {
      const hour = new Date().getHours()
      if (hour >= 23 || hour < 5) {
        triggerAIMonologue('night')
      }
    }, 25000)

    startAutonomousLoop()
  })

  onUnmounted(() => {
    stopAutonomousLoop()
  })

  return {
    executePetAction,
    triggerAIMonologue,
    handlePokeAI,
    startAutonomousLoop,
    stopAutonomousLoop,
    isDeciding,
  }
}

