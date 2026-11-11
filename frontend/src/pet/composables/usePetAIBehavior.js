/**
 * usePetAIBehavior.js - 悠悠 桌宠 AI 自主感知与灵动行为驱动器 (第一步核心)
 *
 * 核心机制：
 * 1. 动作指令分发协议 (Action Protocol Dispatcher)：
 *    - 接收结构化 Intent: { action, expression, speech, mood, durationMs }
 *    - 协调状态机 (idle, happy, shy, surprised, working, sleep) 与对话气泡
 *
 * 2. 情境自言自语决策 (Autonomous Monologue)：
 *    - 基于环境情境（时间段、工作状态、闲置发呆、深夜关怀）异步请求大模型
 *    - 防抖与互斥：AI 聊天面板开启时不打扰；自主互动至少间隔 3 分钟，戳一戳请求间隔 30 秒
 *    - 优雅降级：网络波动或无 Key 时无缝降级为本地趣味语录，绝对零报错
 *
 * 3. 灵动心跳轮询 (Living Heartbeat)：
 *    - 随机抖动心跳（3 ~ 6 分钟），像活生生的电子桌面小精灵一样偶尔动一动、说句话
 */

import { ref, onMounted, onUnmounted } from 'vue'
import { ANIMATION_STATES, getActionConfig } from '../config/petConfig.js'

export function usePetAIBehavior(petState, interaction, options = {}) {
  const { aiConfig, isAIChatOpen } = options

  // 上次自言自语时间戳
  let lastMonologueTime = 0
  let lastRequestTime = 0
  let lastSpeech = ''
  let loopTimer = null
  let greetingTimer = null
  let disposed = false
  const isDeciding = ref(false)

  /**
   * 执行动作意图 (Action Protocol Dispatcher)
   * @param {Object} intent 动作意图对象
   */
  function executePetAction(intent, { allowSpeech = false } = {}) {
    if (!intent) return
    if (intent.speech && intent.speech === lastSpeech) return false

    const config = getActionConfig(intent.action)
    if (!config?.enabled || !config.aiEnabled) return false
    const durationMs = Number.isFinite(intent.durationMs)
      ? Math.max(500, Math.min(10000, intent.durationMs))
      : (config.durationMs || 3800)
    const accepted = petState.playAction(config.id, durationMs, { priority: 15 })
    if ((accepted || allowSpeech) && intent.speech) {
      lastSpeech = intent.speech
      interaction.showSpeech(intent.speech, durationMs)
    }
    return accepted
  }

  /**
   * 触发情景自言自语
   * @param {string} reason 触发原因: 'idle' | 'poke' | 'working' | 'night' | 'sedentary'
   * @param {string} extraContext 额外补充上下文
   */
  async function triggerAIMonologue(reason = 'idle', extraContext = '') {
    // 互斥与冷却判定
    if (isAIChatOpen?.value) return // 正在对话时不打扰
    if (petState.isResting?.value) return
    if (petState.currentAnimation.value === ANIMATION_STATES.SLEEP && reason !== 'poke') return
    if (aiConfig?.value?.enabled === false) return
    if (aiConfig?.value?.enableAutonomousPet === false) return

    const revisionAtRequest = petState.actionRevision.value
    const now = Date.now()
    const cooldown = reason === 'poke' ? 30 * 1000 : 3 * 60 * 1000
    if (lastRequestTime && now - lastRequestTime < cooldown) return
    if (reason !== 'poke' && lastMonologueTime && now - lastMonologueTime < cooldown) return

    if (isDeciding.value) return
    isDeciding.value = true
    lastRequestTime = now

    try {
      if (window?.go?.main?.App?.DecidePetBehavior) {
        const context = JSON.stringify({
          animation: petState.currentAnimation.value,
          toolboxVisible: !!petState.isToolboxWorking?.value,
          previousSpeech: lastSpeech,
          note: String(extraContext).slice(0, 400),
        })
        const intent = await window.go.main.App.DecidePetBehavior(reason, context)
        if (!disposed && intent && !isAIChatOpen?.value && aiConfig?.value?.enabled !== false &&
            aiConfig?.value?.enableAutonomousPet !== false && petState.actionRevision.value === revisionAtRequest) {
          lastMonologueTime = Date.now()
          executePetAction(intent, { allowSpeech: reason === 'poke' })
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
    // Always acknowledge locally, including the confirmation of a rest reminder.
    interaction.handlePoke()
    const isSpecial = Math.random() < 0.35 // 偶尔请求 AI，其余互动在本地即时回应
    if (isSpecial && !isDeciding.value && aiConfig?.value?.enabled !== false && aiConfig?.value?.enableAutonomousPet !== false) {
      // 关键体验优化：先由小脑即时触发身体物理反馈 (0ms 无延迟)，再异步由 AI 呈现独创台词
      triggerAIMonologue('poke')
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
      if (!disposed) scheduleNextTick()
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
    greetingTimer = setTimeout(() => {
      const hour = new Date().getHours()
      if (hour >= 23 || hour < 5) {
        triggerAIMonologue('night')
      }
    }, 25000)

    startAutonomousLoop()
  })

  onUnmounted(() => {
    disposed = true
    if (greetingTimer) clearTimeout(greetingTimer)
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

