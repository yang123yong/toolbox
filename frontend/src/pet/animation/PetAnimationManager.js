/** Frame playback only; PetActionScheduler owns action transitions and recovery. */
import { ANIMATION_CONFIGS, IDLE_FRAMES, EXPRESSION_STICKERS, getActionConfig } from '../config/petConfig.js'

export class PetAnimationManager {
  constructor(options = {}) {
    this.currentAnimation = 'idle'
    this.currentFrameSrc = IDLE_FRAMES[0]
    this.currentFrameIndex = 0
    this.isPlaying = false
    this.isPaused = false
    this.isPreloaded = false
    this.isDeepSleeping = false
    this.customFps = null
    this.imageCache = new Map()
    this.pendingImages = new Map()
    this.listeners = { frame: [], stateChange: [], animationEnd: [], loadProgress: [] }
    this.rafId = null
    this.requestId = 0
    this.destroyed = false
    this.loadImage = options.loadImage || ((url) => new Promise((resolve) => {
      const img = new Image()
      const timeout = setTimeout(() => done(null), 8000)
      const done = (result) => {
        clearTimeout(timeout)
        img.onload = img.onerror = null
        resolve(result)
      }
      img.onload = () => done(img)
      img.onerror = () => done(null)
      img.src = url
    }))
    this._handleVisibilityChange = this._handleVisibilityChange.bind(this)
    if (typeof document !== 'undefined') document.addEventListener('visibilitychange', this._handleVisibilityChange)
    if (options.autoPreload !== false) this.preloadEssentialAssets()
  }

  async preloadUrls(urls, report = false) {
    const unique = [...new Set(urls)]
    let loaded = 0
    const results = await Promise.all(unique.map(async (url) => {
      let img = this.imageCache.get(url)
      if (!img) {
        if (!this.pendingImages.has(url)) {
          const promise = Promise.resolve().then(() => this.loadImage(url)).catch(() => null).then((result) => {
            if (result && !this.destroyed) this.imageCache.set(url, result)
            this.pendingImages.delete(url)
            return result
          })
          this.pendingImages.set(url, promise)
        }
        img = await this.pendingImages.get(url)
      }
      loaded++
      if (report && !this.destroyed) this._emit('loadProgress', { loaded, total: unique.length, progress: loaded / unique.length })
      return Boolean(img)
    }))
    return results.every(Boolean)
  }

  async preloadEssentialAssets() {
    const urls = Object.values(ANIMATION_CONFIGS).filter((c) => c.enabled && c.preload).flatMap((c) => c.frames || [c.src])
    const success = await this.preloadUrls([...urls, ...Object.values(EXPRESSION_STICKERS)], true)
    if (!this.destroyed) this.isPreloaded = success
    return success
  }

  preloadAction(id) {
    const config = getActionConfig(id)
    return config ? this.preloadUrls(config.frames || [config.src]) : Promise.resolve(false)
  }

  preloadAllAssets() {
    return this.preloadUrls([...Object.values(ANIMATION_CONFIGS).filter((c) => c.enabled).flatMap((c) => c.frames || [c.src]), ...Object.values(EXPRESSION_STICKERS)])
  }

  on(event, callback) {
    this.listeners[event]?.push(callback)
    return () => this.off(event, callback)
  }

  off(event, callback) {
    if (this.listeners[event]) this.listeners[event] = this.listeners[event].filter((cb) => cb !== callback)
  }

  _emit(event, payload) {
    this.listeners[event]?.slice().forEach((callback) => {
      try { callback(payload) }
      catch (error) { console.error('[PetAnimationManager] Event callback failed:', error) }
    })
  }

  async setAnimation(id, options = {}) {
    const config = getActionConfig(id)
    if (!config || this.destroyed) return false
    const request = ++this.requestId
    this._stopSequenceLoop()
    this.isPlaying = false
    // Keep the last good image visible until every new frame is ready.
    const ready = await this.preloadAction(id)
    if (request !== this.requestId || this.destroyed) return false
    if (!ready) return false
    this.currentAnimation = id
    this.currentFrameIndex = 0
    this.currentFrameSrc = config.frames?.[0] || config.src
    this.durationMs = Math.max(0, options.durationMs ?? config.durationMs ?? 0)
    this.elapsedMs = 0
    this.frameElapsedMs = 0
    this.loopCount = 0
    this.isDeepSleeping = false
    this.isPlaying = true
    this.isPaused = typeof document !== 'undefined' && document.hidden
    this._emit('stateChange', { name: id, config })
    this._emit('frame', this.currentFrameSrc)
    if (!this.isPaused) this._startSequenceLoop()
    return true
  }

  play(id, options) { return this.setAnimation(id, options) }

  _finish() {
    this._stopSequenceLoop()
    this.isPlaying = false
    this._emit('animationEnd', this.currentAnimation)
  }

  _startSequenceLoop() {
    this._stopSequenceLoop()
    this.lastFrameTime = performance.now()
    const step = (timestamp) => {
      this.rafId = null
      if (!this.isPlaying || this.isPaused || this.destroyed) return
      const config = getActionConfig(this.currentAnimation)
      const delta = Math.max(0, timestamp - this.lastFrameTime)
      this.lastFrameTime = timestamp
      this.elapsedMs += delta
      this.frameElapsedMs += delta
      if (this.durationMs > 0 && this.elapsedMs >= this.durationMs) {
        this._finish()
        return
      }
      if (config.frames) {
        const interval = 1000 / (this.customFps || config.fps || 8)
        const steps = Math.floor(this.frameElapsedMs / interval)
        if (steps > 0) {
          this.frameElapsedMs %= interval
          const nextIndex = this.currentFrameIndex + steps
          if (!config.loop && nextIndex >= config.frames.length) {
            this.currentFrameIndex = config.frames.length - 1
            this.currentFrameSrc = config.frames[this.currentFrameIndex]
            this._emit('frame', this.currentFrameSrc)
            if (this.durationMs === 0) { this._finish(); return }
          } else {
            this.loopCount += Math.floor(nextIndex / config.frames.length)
            this.currentFrameIndex = nextIndex % config.frames.length
            if (config.maxLoops && this.loopCount >= config.maxLoops && this.durationMs === 0) {
              this.currentFrameIndex = config.frames.length - 1
              this.isDeepSleeping = true
            }
            this.currentFrameSrc = config.frames[this.currentFrameIndex]
            this._emit('frame', this.currentFrameSrc)
            if (this.isDeepSleeping) return
          }
        }
      }
      this.rafId = requestAnimationFrame(step)
    }
    this.rafId = requestAnimationFrame(step)
  }

  _stopSequenceLoop() {
    if (this.rafId !== null) cancelAnimationFrame(this.rafId)
    this.rafId = null
  }

  pause() { this.isPaused = true; this._stopSequenceLoop() }

  resume() {
    if (!this.isPaused || !this.isPlaying || this.isDeepSleeping) return
    this.isPaused = false
    this._startSequenceLoop()
  }

  stop() {
    ++this.requestId
    this._stopSequenceLoop()
    this.isPlaying = false
    this.isPaused = false
    this.currentAnimation = 'idle'
    this.currentFrameIndex = 0
    this.currentFrameSrc = IDLE_FRAMES[0]
  }

  setFrameRate(fps) { if (Number.isFinite(fps) && fps > 0 && fps <= 60) this.customFps = fps }

  _handleVisibilityChange() { if (document.hidden) this.pause(); else this.resume() }

  destroy() {
    this.destroyed = true
    this.stop()
    if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', this._handleVisibilityChange)
    Object.keys(this.listeners).forEach((event) => { this.listeners[event] = [] })
    this.imageCache.clear()
    this.pendingImages.clear()
  }
}
