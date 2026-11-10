/**
 * PetAnimationManager.js - YHY 桌面宠物核心动画控制器
 * 严格按照《YHY 桌宠素材使用与开发手册》第六章标准实现：
 * - 纯净 JavaScript 定时帧切换 + 状态机
 * - 逐帧与立绘状态统一管理
 * - 图片资源高阶预加载防闪烁
 * - requestAnimationFrame + delta time 高精度帧率调度
 * - 页面/窗口可见性自动休眠与恢复 (节能无损)
 */

import {
  ANIMATION_STATES,
  ANIMATION_CONFIGS,
  IDLE_FRAMES,
  EXPRESSION_STICKERS,
} from '../config/petConfig.js'

export class PetAnimationManager {
  constructor(options = {}) {
    this.currentAnimation = ANIMATION_STATES.IDLE
    this.currentFrameIndex = 0
    this.currentFrameSrc = IDLE_FRAMES[0] || '/pet/animations/idle/frame_001.webp'
    this.isPlaying = false
    this.isPaused = false
    this.customFps = null

    // 调度内部变量
    this.rafId = null
    this.lastFrameTime = 0
    this.stateTimer = null
    this.isDeepSleeping = false
    this.sleepLoopCount = 0

    // 预加载缓存集合
    this.imageCache = new Map()
    this.isPreloaded = false

    // 事件侦听回调
    this.listeners = {
      frame: [],
      stateChange: [],
      animationEnd: [],
      loadProgress: [],
    }

    // 可见性监听绑定 (页面休眠时暂停，恢复时唤醒)
    this._handleVisibilityChange = this._handleVisibilityChange.bind(this)
    if (typeof document !== 'undefined') {
      document.addEventListener('visibilitychange', this._handleVisibilityChange)
    }

    // 自动启动全量素材预加载
    if (options.autoPreload !== false) {
      this.preloadAllAssets()
    }
  }

  /**
   * 预加载所有生产素材 (8帧待机、10步行走、5全套立绘、7表情贴纸)
   * 确保切换帧和状态瞬间就绪，彻底杜绝闪烁或白屏
   */
  async preloadAllAssets() {
    const urlsToPreload = [
      ...Object.values(ANIMATION_CONFIGS).flatMap((c) => c.frames || []),
      ...Object.values(EXPRESSION_STICKERS),
    ]

    let loadedCount = 0
    const total = urlsToPreload.length

    const loadPromises = urlsToPreload.map((url) => {
      return new Promise((resolve) => {
        if (this.imageCache.has(url)) {
          loadedCount++
          resolve(this.imageCache.get(url))
          return
        }
        const img = new Image()
        img.src = url
        img.onload = () => {
          this.imageCache.set(url, img)
          loadedCount++
          this._emit('loadProgress', { loaded: loadedCount, total, progress: loadedCount / total })
          resolve(img)
        }
        img.onerror = () => {
          console.warn(`[PetAnimationManager] 预加载资源失败: ${url}`)
          loadedCount++
          this._emit('loadProgress', { loaded: loadedCount, total, progress: loadedCount / total })
          resolve(null)
        }
      })
    })

    await Promise.all(loadPromises)
    this.isPreloaded = true
    return true
  }

  /**
   * 注册事件回调 ('frame' | 'stateChange' | 'animationEnd' | 'loadProgress')
   */
  on(event, callback) {
    if (this.listeners[event]) {
      this.listeners[event].push(callback)
    }
    return () => this.off(event, callback)
  }

  off(event, callback) {
    if (this.listeners[event]) {
      this.listeners[event] = this.listeners[event].filter((cb) => cb !== callback)
    }
  }

  _emit(event, payload) {
    if (this.listeners[event]) {
      this.listeners[event].forEach((cb) => {
        try {
          cb(payload)
        } catch (e) {
          console.error(`[PetAnimationManager] 回调执行异常:`, e)
        }
      })
    }
  }

  /**
   * 切换动画 (setAnimation / play)
   * @param {string} animName - 目标动画名称 ('idle' | 'happy' | 'working' | 'sleep' | 'surprised' | 'walk')
   * @param {object} [overrideOptions] - 临时覆盖配置 (如 fps, duration)
   */
  setAnimation(animName, overrideOptions = {}) {
    this.isDeepSleeping = false
    this.sleepLoopCount = 0
    const config = ANIMATION_CONFIGS[animName]
    if (!config) {
      console.warn(`[PetAnimationManager] 未知的动画状态: ${animName}`)
      return false
    }

    // 清理正在运行的状态定时器
    if (this.stateTimer) {
      clearTimeout(this.stateTimer)
      this.stateTimer = null
    }

    this.currentAnimation = animName
    this.currentFrameIndex = 0
    this.lastFrameTime = performance.now()
    this.isPaused = false

    this._emit('stateChange', {
      name: animName,
      config,
    })

    if (config.type === 'sequence') {
      // 逐帧序列动画 (如 8 帧待机、10 步行走)
      this.currentFrameSrc = config.frames[0]
      this._emit('frame', this.currentFrameSrc)
      this._startSequenceLoop()
    } else {
      // 独立立绘姿态 (如 working, sleep, peek, cuddle)
      this._stopSequenceLoop()
      this.currentFrameSrc = config.src || IDLE_FRAMES[0] || '/pet/animations/idle/frame_001.webp'
      this._emit('frame', this.currentFrameSrc)

      // 若非循环动作，在指定时长后自动过渡到下一个动作
      if (!config.loop && config.duration) {
        const duration = overrideOptions.duration || config.duration
        this.stateTimer = setTimeout(() => {
          this._emit('animationEnd', animName)
          const next = config.nextAnimation || ANIMATION_STATES.IDLE
          this.setAnimation(next)
        }, duration)
      }
    }

    this.isPlaying = true
    return true
  }

  play(animName, overrideOptions) {
    return this.setAnimation(animName, overrideOptions)
  }

  /**
   * 逐帧序列动画核心调度循环 (高精度 requestAnimationFrame + delta time)
   */
  _startSequenceLoop() {
    this._stopSequenceLoop()

    const step = (timestamp) => {
      if (!this.isPlaying || this.isPaused) {
        return
      }

      const config = ANIMATION_CONFIGS[this.currentAnimation]
      if (!config || config.type !== 'sequence') {
        return
      }

      const targetFps = this.customFps || config.fps || 8
      const frameInterval = 1000 / targetFps
      const delta = timestamp - this.lastFrameTime

      if (delta >= frameInterval) {
        // 允许推进帧
        this.currentFrameIndex++
        if (this.currentFrameIndex >= config.frames.length) {
          if (config.loop) {
            // 极致节能策略：若处于 SLEEP 睡眠充能状态，在播放满 5 轮入睡呼吸动画后停留在静谧睡姿帧，彻底停止 RAF 调度循环，实现 0.0% CPU 零能耗
            if (this.currentAnimation === ANIMATION_STATES.SLEEP) {
              this.sleepLoopCount++
              if (this.sleepLoopCount >= 5) {
                this.currentFrameIndex = config.frames.length - 1
                this.currentFrameSrc = config.frames[this.currentFrameIndex]
                this._emit('frame', this.currentFrameSrc)
                this._stopSequenceLoop()
                this.isDeepSleeping = true
                return
              }
            }
            this.currentFrameIndex = 0
          } else {
            this.currentFrameIndex = config.frames.length - 1
            this._stopSequenceLoop()
            this._emit('animationEnd', this.currentAnimation)
            const next = config.nextAnimation || ANIMATION_STATES.IDLE
            this.setAnimation(next)
            return
          }
        }

        this.currentFrameSrc = config.frames[this.currentFrameIndex]
        this._emit('frame', this.currentFrameSrc)
        // 补偿微小时间抖动，确保帧率极度均匀稳定
        this.lastFrameTime = timestamp - (delta % frameInterval)
      }

      this.rafId = requestAnimationFrame(step)
    }

    this.lastFrameTime = performance.now()
    this.rafId = requestAnimationFrame(step)
  }

  _stopSequenceLoop() {
    if (this.rafId) {
      cancelAnimationFrame(this.rafId)
      this.rafId = null
    }
  }

  /**
   * 暂停动画播放 (保留当前帧与状态)
   */
  pause() {
    this.isPaused = true
    this._stopSequenceLoop()
  }

  /**
   * 恢复动画播放
   */
  resume() {
    if (!this.isPaused) return
    this.isPaused = false
    const config = ANIMATION_CONFIGS[this.currentAnimation]
    if (config && config.type === 'sequence') {
      this.lastFrameTime = performance.now()
      this._startSequenceLoop()
    }
  }

  /**
   * 停止当前动画并复位至默认待机
   */
  stop() {
    this.pause()
    this.isPlaying = false
    if (this.stateTimer) {
      clearTimeout(this.stateTimer)
      this.stateTimer = null
    }
    this.currentAnimation = ANIMATION_STATES.IDLE
    this.currentFrameIndex = 0
    this.currentFrameSrc = IDLE_FRAMES[0] || '/pet/animations/idle/frame_001.webp'
    this._emit('frame', this.currentFrameSrc)
  }

  /**
   * 动态设定帧率 (FPS)
   */
  setFrameRate(fps) {
    if (fps > 0 && fps <= 60) {
      this.customFps = fps
    }
  }

  /**
   * 页面休眠感知处理 (隐藏窗口/最小化时自动暂停逐帧动画，节约 GPU/CPU)
   */
  _handleVisibilityChange() {
    if (document.hidden) {
      this.pause()
    } else {
      this.resume()
    }
  }

  /**
   * 销毁控制器 (清理定时器、RAF 与全局事件侦听)
   */
  destroy() {
    this.stop()
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', this._handleVisibilityChange)
    }
    this.listeners = {
      frame: [],
      stateChange: [],
      animationEnd: [],
      loadProgress: [],
    }
    this.imageCache.clear()
  }
}

