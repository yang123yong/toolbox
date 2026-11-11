import { getActionConfig } from '../config/petConfig.js'

/** One owner for priorities, queues, completion, and live base-state recovery. */
export class PetActionScheduler {
  constructor(manager, { onChange = () => {}, onError = () => {} } = {}) {
    this.manager = manager
    this.onChange = onChange
    this.onError = onError
    this.isWorking = false
    this.isResting = false
    this.active = null
    this.queue = []
    this.revision = 0
    this.destroyed = false
    this.unsubscribe = manager.on('animationEnd', (id) => {
      if (id === this.active?.id) this._advance()
    })
  }

  play(id, durationMs, options = {}) {
    const requested = getActionConfig(id)
    if (!requested || this.destroyed) return false
    if (this.isResting && id !== 'sleep') return false
    // New poses can be wired before their artwork arrives, without broken URLs.
    const config = requested.enabled ? requested : getActionConfig(requested.fallbackAction)
    if (!config?.enabled) return false
    id = config.id
    const priority = options.priority ?? requested.priority
    if (!options.force && this.active && (!this.active.interruptible || priority < this.active.priority)) return false
    const duration = Number.isFinite(durationMs) ? Math.max(0, Math.min(60000, durationMs)) : requested.durationMs
    if (!options.keepQueue) this.queue = []
    this.active = { id, priority, interruptible: requested.interruptible, isBase: options.isBase === true }
    this.onChange(id, config)
    const revision = ++this.revision
    this.manager.setAnimation(id, { durationMs: duration }).then((success) => {
      if (success || this.destroyed || revision !== this.revision) return
      this.onError(id)
      // Missing base assets must not trigger an endless recovery loop.
      if (this.active.isBase) {
        if (id !== 'idle') this.play('idle', 0, { force: true, isBase: true })
        return
      }
      this._advance()
    })
    return true
  }

  playSequence(steps, options = {}) {
    if (!Array.isArray(steps) || !steps.length || steps.length > 16) return false
    const normalized = steps.map((step) => typeof step === 'string' ? { action: step } : step)
    if (normalized.some((step) => {
      const config = getActionConfig(step?.action)
      return !config || ((step.durationMs ?? config.durationMs) === 0 && config.loop)
    })) return false
    const [first, ...rest] = normalized
    if (!this.play(first.action, first.durationMs, options)) return false
    const priority = this.active.priority
    this.queue = rest.map((step) => ({ ...step, priority }))
    // Warm the next action without loading the entire library.
    if (rest.length) {
      const config = getActionConfig(rest[0].action)
      this.manager.preloadAction(config.enabled ? config.id : config.fallbackAction)
    }
    return true
  }

  _advance() {
    if (this.destroyed) return
    const next = this.queue.shift()
    if (next) this.play(next.action, next.durationMs, { force: true, keepQueue: true, priority: next.priority })
    else this.restore()
  }

  restore() {
    return this.play(this.isResting ? 'sleep' : this.isWorking ? 'working' : 'idle', 0, { force: true, isBase: true })
  }

  setResting(active) {
    if (this.isResting === Boolean(active)) return
    this.isResting = Boolean(active)
    this.restore()
  }

  setWorking(active) {
    this.isWorking = Boolean(active)
    if (this.isResting) return
    if (!this.active || this.active.isBase || (active && this.active.id === 'sleep')) this.restore()
  }

  destroy() {
    this.destroyed = true
    ++this.revision
    this.queue = []
    this.unsubscribe()
  }
}
