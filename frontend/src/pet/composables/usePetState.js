/**
 * usePetState.js - YHY 桌宠状态管理 Composable (精简纯净版)
 * 依据用户最新需求：
 * - 仅保留 4 大核心动作：待机微动 (idle)、跳跃欢呼 (happy)、害羞揉脸 (shy)、睡眠充能 (sleep)
 * - 单击桌宠 (戳一戳)：若正在睡觉，轻戳触发唤醒跳跃动作并提示醒来；若待机，随机播放 happy / shy 并伴随气泡与贴纸，2.6 秒后平滑回归待机微动
 * - 挂机自动休眠：鼠标离开桌宠超过 2 分钟无操作，角色自动趴在云朵枕头上进入 sleep 状态，点击即可唤醒
 */

import { ref, computed, onMounted, onUnmounted } from 'vue'
import { PetAnimationManager } from '../animation/PetAnimationManager.js'
import { ANIMATION_STATES, MOOD_STATES, EXPRESSION_STICKERS } from '../config/petConfig.js'

export function usePetState() {
  const animManager = new PetAnimationManager({ autoPreload: true })

  // 核心动画与渲染状态
  const currentAnimation = ref(ANIMATION_STATES.IDLE)
  const currentFrameSrc = ref('/pet/animations/idle/frame_001.webp')
  const mood = ref(MOOD_STATES.NORMAL)
  const isPreloaded = ref(false)
  const scaleLevel = ref('normal') // 'mini' | 'normal' | 'large'
  let tempActionTimer = null
  let autoSleepTimer = null

  // 尺寸缩放比例计算
  const scaleRatio = computed(() => {
    if (scaleLevel.value === 'mini') return 0.75
    if (scaleLevel.value === 'large') return 1.3
    return 1.0
  })

  // 对应头像贴纸映射（在对话气泡左侧呈现）
  const currentExpression = computed(() => {
    if (currentAnimation.value === ANIMATION_STATES.HAPPY || mood.value === MOOD_STATES.HAPPY) {
      return EXPRESSION_STICKERS.happy
    }
    if (currentAnimation.value === ANIMATION_STATES.SHY || mood.value === MOOD_STATES.SHY) {
      return EXPRESSION_STICKERS.shy
    }
    if (currentAnimation.value === ANIMATION_STATES.SLEEP || mood.value === MOOD_STATES.SLEEPY) {
      return EXPRESSION_STICKERS.sleepy
    }
    return EXPRESSION_STICKERS.normal
  })

  function setScale(level) {
    scaleLevel.value = level
  }

  // 重置挂机自动休眠计时（鼠标离开或无交互超过 2 分钟自动进入睡眠）
  function resetAutoSleepTimer() {
    if (autoSleepTimer) clearTimeout(autoSleepTimer)
    autoSleepTimer = setTimeout(() => {
      if (currentAnimation.value === ANIMATION_STATES.IDLE) {
        playAction(ANIMATION_STATES.SLEEP)
      }
    }, 120000) // 2 分钟 = 120,000 毫秒
  }

  /**
   * 切换播放指定动作
   * @param {string} actionId - 动作标识 (idle, happy, shy, sleep)
   * @param {number} [durationMs=0] - 临时动作时长 (毫秒)，若大于 0 则在时长结束后自动切回 idle
   */
  function playAction(actionId, durationMs = 0) {
    if (tempActionTimer) {
      clearTimeout(tempActionTimer)
      tempActionTimer = null
    }

    currentAnimation.value = actionId
    animManager.setAnimation(actionId)

    if (actionId === ANIMATION_STATES.HAPPY) {
      mood.value = MOOD_STATES.HAPPY
    } else if (actionId === ANIMATION_STATES.SHY) {
      mood.value = MOOD_STATES.SHY
    } else if (actionId === ANIMATION_STATES.SLEEP) {
      mood.value = MOOD_STATES.SLEEPY
    } else {
      mood.value = MOOD_STATES.NORMAL
    }

    if (durationMs > 0) {
      tempActionTimer = setTimeout(() => {
        currentAnimation.value = ANIMATION_STATES.IDLE
        mood.value = MOOD_STATES.NORMAL
        animManager.setAnimation(ANIMATION_STATES.IDLE)
        resetAutoSleepTimer()
      }, durationMs)
    } else {
      resetAutoSleepTimer()
    }
  }

  // 戳一戳互动反馈：从 happy / shy 中随机触发一段欢快萌趣动作 (持续 2.6 秒后平滑切回待机)
  function triggerPoke() {
    // 1. 如果角色正在睡觉，轻戳触发唤醒跳跃欢呼动作 (持续 2.6 秒后回归待机)
    if (currentAnimation.value === ANIMATION_STATES.SLEEP) {
      playAction(ANIMATION_STATES.HAPPY, 2600)
      return 'wake'
    }
    // 2. 待机时轻戳，随机做出 happy（跳跃欢呼）或 shy（害羞揉脸），持续 2.6 秒
    const pokeActions = [ANIMATION_STATES.HAPPY, ANIMATION_STATES.SHY]
    const chosen = pokeActions[Math.floor(Math.random() * pokeActions.length)]
    playAction(chosen, 2600)
    return chosen
  }

  // 绑定动画管理器事件
  onMounted(() => {
    animManager.on('frame', (src) => {
      currentFrameSrc.value = src
    })

    animManager.on('stateChange', ({ name }) => {
      currentAnimation.value = name
    })

    animManager.on('loadProgress', ({ progress }) => {
      if (progress >= 1.0) {
        isPreloaded.value = true
      }
    })

    // 默认启动 8 帧平滑待机循环，并启动挂机 2 分钟休眠倒计时
    animManager.setAnimation(ANIMATION_STATES.IDLE)
    resetAutoSleepTimer()
  })

  onUnmounted(() => {
    if (tempActionTimer) clearTimeout(tempActionTimer)
    if (autoSleepTimer) clearTimeout(autoSleepTimer)
    animManager.destroy()
  })

  return {
    animManager,
    currentAnimation,
    currentFrameSrc,
    mood,
    isPreloaded,
    scaleLevel,
    scaleRatio,
    currentExpression,
    setScale,
    playAction,
    triggerPoke,
    resetAutoSleepTimer,
  }
}
