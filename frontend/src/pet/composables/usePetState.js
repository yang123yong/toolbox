/**
 * usePetState.js - 悠悠 桌宠状态管理 Composable
 * 核心功能：
 * - 6 大核心动作：待机微动 (idle)、跳跃欢呼 (happy)、害羞揉脸 (shy)、警觉惊讶 (surprised)、认真工作 (working)、睡眠充能 (sleep)
 * - 戳一戳互动反馈：睡眠时唤醒，待机/工作中随机 happy / shy / surprised，2.6 秒后平滑切回原状态
 * - 工作状态自动联动：打开工具箱自动进入 working，隐藏/最小化/退出时自动切回 idle
 * - 挂机自动休眠：鼠标离开桌宠超过 2 分钟无操作自动进入睡眠（工作中不休眠）
 * - 记忆桌面位置：启动自动恢复历史桌面位置 (或右下角)
 */

import { ref, computed, onMounted, onUnmounted } from 'vue'
import { PetAnimationManager } from '../animation/PetAnimationManager.js'
import { PetActionScheduler } from '../animation/PetActionScheduler.js'
import { ANIMATION_STATES, MOOD_STATES, EXPRESSION_STICKERS, getActionConfig } from '../config/petConfig.js'
import { readKVFromSQLite, syncKVToSQLite } from '../../utils/sqliteStore.js'

export function usePetState({ personality = ref('discovering') } = {}) {
  const animManager = new PetAnimationManager({ autoPreload: false })

  // 核心动画与渲染状态
  const currentAnimation = ref(ANIMATION_STATES.IDLE)
  const actionRevision = ref(0)
  const currentFrameSrc = ref('/pet/animations/idle/frame_001.webp')
  const mood = ref(MOOD_STATES.NORMAL)
  const isPreloaded = ref(false)
  const scaleLevel = ref('normal') // 'mini' | 'normal' | 'large'
  const isToolboxWorking = ref(false)
  const isResting = ref(false)
  let autoSleepTimer = null

  // 尺寸缩放比例计算
  const scaleRatio = computed(() => {
    if (scaleLevel.value === 'mini') return 0.75
    if (scaleLevel.value === 'large') return 1.3
    return 1.0
  })

  const currentExpression = computed(() => EXPRESSION_STICKERS[getActionConfig(currentAnimation.value)?.expression] || EXPRESSION_STICKERS.normal)

  const scheduler = new PetActionScheduler(animManager, {
    onChange(id, config) {
      actionRevision.value++
      currentAnimation.value = id
      mood.value = config.mood || MOOD_STATES.NORMAL
      resetAutoSleepTimer()
    },
    onError(id) { console.warn(`桌宠动作素材加载失败: ${id}`) },
  })

  function setScale(level) {
    if (['mini', 'normal', 'large'].includes(level)) scaleLevel.value = level
  }

  // 重置挂机自动休眠计时（工作中不触发休眠；鼠标离开或无交互超过 2 分钟进入睡眠）
  function resetAutoSleepTimer() {
    if (autoSleepTimer) clearTimeout(autoSleepTimer)
    if (isToolboxWorking.value || isResting.value) {
      return
    }
    autoSleepTimer = setTimeout(() => {
      if (currentAnimation.value === ANIMATION_STATES.IDLE && !isToolboxWorking.value) {
        playAction(ANIMATION_STATES.SLEEP)
      }
    }, 120000) // 2 分钟 = 120,000 毫秒
  }

  function playAction(actionId, durationMs, options = {}) {
    return scheduler.play(actionId, durationMs, options)
  }

  function playSequence(steps, options = {}) {
    return scheduler.playSequence(steps, options)
  }

  function setToolboxWorking(active) {
    isToolboxWorking.value = Boolean(active)
    scheduler.setWorking(active)
    resetAutoSleepTimer()
  }

  function setResting(active) {
    if (isResting.value === Boolean(active)) return
    isResting.value = Boolean(active)
    scheduler.setResting(active)
    resetAutoSleepTimer()
  }

  /**
   * 保存桌面位置到本地存储与 toolbox.db
   */
  function savePosition(x, y) {
    try {
      const serialized = JSON.stringify({ x, y, timestamp: Date.now() })
      localStorage.setItem('yhy_pet_desktop_pos', serialized)
      syncKVToSQLite('yhy_pet_desktop_pos', serialized)
    } catch (e) {}
  }

  /**
   * 恢复并校验桌面位置，若无历史记录默认靠屏幕右下角
   */
  async function loadAndApplyPosition() {
    let saved = null
    try {
      const dbRaw = await readKVFromSQLite('yhy_pet_desktop_pos')
      const raw = dbRaw || localStorage.getItem('yhy_pet_desktop_pos')
      if (raw) {
        saved = JSON.parse(raw)
        if (dbRaw) localStorage.setItem('yhy_pet_desktop_pos', dbRaw)
      }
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
      playAction(ANIMATION_STATES.WAVE, undefined, { force: true, priority: 50 })
      return 'wake'
    }

    // 2. 待机或工作中戳一戳：三选一随机触发
    const defaultActions = [
      ANIMATION_STATES.HAPPY,
      ANIMATION_STATES.SHY,
      ANIMATION_STATES.SURPRISED,
    ]
    const pokeActions = {
      playful: [ANIMATION_STATES.HAPPY, ANIMATION_STATES.HAPPY, ANIMATION_STATES.SURPRISED],
      affectionate: [ANIMATION_STATES.SHY, ANIMATION_STATES.SHY, ANIMATION_STATES.HAPPY],
      gentle: [ANIMATION_STATES.SHY, ANIMATION_STATES.HAPPY],
    }[personality.value] || defaultActions
    const chosen = pokeActions[Math.floor(Math.random() * pokeActions.length)]
    playAction(chosen, 2600, { force: true, priority: 50 })
    return chosen
  }

  // 绑定动画管理器事件
  onMounted(() => {
    animManager.on('frame', (src) => {
      currentFrameSrc.value = src
    })

    animManager.preloadEssentialAssets().then((success) => { isPreloaded.value = success })
    scheduler.restore()
    resetAutoSleepTimer()
  })

  onUnmounted(() => {
    if (autoSleepTimer) clearTimeout(autoSleepTimer)
    scheduler.destroy()
    animManager.destroy()
  })

  return {
    animManager,
    currentAnimation,
    actionRevision,
    currentFrameSrc,
    mood,
    isPreloaded,
    scaleLevel,
    scaleRatio,
    currentExpression,
    isToolboxWorking,
    personality,
    isResting,
    setResting,
    setToolboxWorking,
    setScale,
    playAction,
    playSequence,
    triggerPoke,
    resetAutoSleepTimer,
    savePosition,
    loadAndApplyPosition,
  }
}
