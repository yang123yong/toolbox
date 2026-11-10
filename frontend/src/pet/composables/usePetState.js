/**
 * usePetState.js - YHY 桌宠状态管理 Composable
 * 核心功能：
 * - 6 大核心动作：待机微动 (idle)、跳跃欢呼 (happy)、害羞揉脸 (shy)、警觉惊讶 (surprised)、认真工作 (working)、睡眠充能 (sleep)
 * - 戳一戳互动反馈：睡眠时唤醒，待机/工作中随机 happy / shy / surprised，2.6 秒后平滑切回原状态
 * - 工作状态自动联动：打开工具箱自动进入 working，隐藏/最小化/退出时自动切回 idle
 * - 挂机自动休眠：鼠标离开桌宠超过 2 分钟无操作自动进入睡眠（工作中不休眠）
 * - 记忆桌面位置：启动自动恢复历史桌面位置 (或右下角)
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
  const isToolboxWorking = ref(false)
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
    if (currentAnimation.value === ANIMATION_STATES.SURPRISED || mood.value === MOOD_STATES.ALERT) {
      return EXPRESSION_STICKERS.surprised
    }
    if (currentAnimation.value === ANIMATION_STATES.SLEEP || mood.value === MOOD_STATES.SLEEPY) {
      return EXPRESSION_STICKERS.sleepy
    }
    return EXPRESSION_STICKERS.normal
  })

  function setScale(level) {
    scaleLevel.value = level
  }

  // 根据动作同步情绪状态
  function updateMoodByAction(actionId) {
    if (actionId === ANIMATION_STATES.HAPPY) {
      mood.value = MOOD_STATES.HAPPY
    } else if (actionId === ANIMATION_STATES.SHY) {
      mood.value = MOOD_STATES.SHY
    } else if (actionId === ANIMATION_STATES.SURPRISED) {
      mood.value = MOOD_STATES.ALERT
    } else if (actionId === ANIMATION_STATES.WORKING) {
      mood.value = MOOD_STATES.WORKING
    } else if (actionId === ANIMATION_STATES.SLEEP) {
      mood.value = MOOD_STATES.SLEEPY
    } else {
      mood.value = MOOD_STATES.NORMAL
    }
  }

  // 重置挂机自动休眠计时（工作中不触发休眠；鼠标离开或无交互超过 2 分钟进入睡眠）
  function resetAutoSleepTimer() {
    if (autoSleepTimer) clearTimeout(autoSleepTimer)
    if (isToolboxWorking.value) {
      return
    }
    autoSleepTimer = setTimeout(() => {
      if (currentAnimation.value === ANIMATION_STATES.IDLE && !isToolboxWorking.value) {
        playAction(ANIMATION_STATES.SLEEP)
      }
    }, 120000) // 2 分钟 = 120,000 毫秒
  }

  /**
   * 切换播放指定动作
   */
  function playAction(actionId, durationMs = 0) {
    const nextAction = isToolboxWorking.value ? ANIMATION_STATES.WORKING : ANIMATION_STATES.IDLE
    playActionWithNext(actionId, durationMs, nextAction)
  }

  function playActionWithNext(actionId, durationMs = 0, nextAction = ANIMATION_STATES.IDLE) {
    if (tempActionTimer) {
      clearTimeout(tempActionTimer)
      tempActionTimer = null
    }

    currentAnimation.value = actionId
    updateMoodByAction(actionId)
    animManager.setAnimation(actionId)

    if (durationMs > 0) {
      tempActionTimer = setTimeout(() => {
        currentAnimation.value = nextAction
        updateMoodByAction(nextAction)
        animManager.setAnimation(nextAction)
        if (nextAction !== ANIMATION_STATES.WORKING) {
          resetAutoSleepTimer()
        }
      }, durationMs)
    } else if (actionId !== ANIMATION_STATES.WORKING) {
      resetAutoSleepTimer()
    }
  }

  /**
   * 联动工具箱主窗口状态
   * 当打开工具箱时进入 working 工作状态，隐藏/退出时切回 idle
   */
  function setToolboxWorking(active) {
    isToolboxWorking.value = active
    if (active) {
      if (autoSleepTimer) clearTimeout(autoSleepTimer)
      playActionWithNext(ANIMATION_STATES.WORKING, 0)
    } else {
      if (currentAnimation.value === ANIMATION_STATES.WORKING) {
        playActionWithNext(ANIMATION_STATES.IDLE, 0)
      }
      resetAutoSleepTimer()
    }
  }

  /**
   * 保存桌面位置到本地存储
   */
  function savePosition(x, y) {
    try {
      localStorage.setItem('yhy_pet_desktop_pos', JSON.stringify({ x, y, timestamp: Date.now() }))
    } catch (e) {}
  }

  /**
   * 恢复并校验桌面位置，若无历史记录默认靠屏幕右下角
   */
  async function loadAndApplyPosition() {
    let saved = null
    try {
      const raw = localStorage.getItem('yhy_pet_desktop_pos')
      if (raw) saved = JSON.parse(raw)
    } catch (e) {}

    let workArea = null
    try {
      if (window?.go?.main?.App?.GetScreenWorkArea) {
        workArea = await window.go.main.App.GetScreenWorkArea()
      }
    } catch (e) {}

    const screenW = workArea?.width || window.screen.availWidth || 1920
    const screenH = workArea?.height || window.screen.availHeight || 1080
    const winW = 200
    const winH = 240

    let targetX = screenW - winW - 25
    let targetY = screenH - winH - 60

    if (saved && typeof saved.x === 'number' && typeof saved.y === 'number') {
      targetX = Math.max(0, Math.min(screenW - winW, saved.x))
      targetY = Math.max(0, Math.min(screenH - winH, saved.y))
    }

    try {
      if (window?.go?.main?.App?.SetPetPosition) {
        await window.go.main.App.SetPetPosition(targetX, targetY)
      }
    } catch (e) {}

    return { x: targetX, y: targetY }
  }

  // 戳一戳互动反馈：从 happy (欢呼) / shy (害羞) / surprised (惊讶) 中随机触发，持续 2.6 秒后平滑切回
  function triggerPoke() {
    // 1. 如果角色正在睡觉，轻戳触发唤醒跳跃欢呼动作 (持续 2.6 秒后回归对应状态)
    if (currentAnimation.value === ANIMATION_STATES.SLEEP) {
      playAction(ANIMATION_STATES.HAPPY, 2600)
      return 'wake'
    }

    // 2. 待机或工作中戳一戳：三选一随机触发
    const pokeActions = [
      ANIMATION_STATES.HAPPY,
      ANIMATION_STATES.SHY,
      ANIMATION_STATES.SURPRISED,
    ]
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
    isToolboxWorking,
    setToolboxWorking,
    setScale,
    playAction,
    triggerPoke,
    resetAutoSleepTimer,
    savePosition,
    loadAndApplyPosition,
  }
}