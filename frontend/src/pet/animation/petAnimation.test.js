import assert from 'node:assert/strict'
import { test, beforeEach, afterEach } from 'node:test'
import { access } from 'node:fs/promises'
import { PetAnimationManager } from './PetAnimationManager.js'
import { PetActionScheduler } from './PetActionScheduler.js'
import { ANIMATION_CONFIGS, getActionConfig } from '../config/petConfig.js'
import { createRenderer, ref } from 'vue'
import { usePetAIBehavior } from '../composables/usePetAIBehavior.js'
import { getSleepQuote, SLEEP_QUOTES, usePetInteraction } from '../composables/usePetInteraction.js'

let now, callbacks, nextId, managers
const originalPerformance = globalThis.performance
const originalRAF = globalThis.requestAnimationFrame
const originalCancel = globalThis.cancelAnimationFrame
const originalDocument = globalThis.document
beforeEach(() => {
  now = 0; nextId = 0; callbacks = new Map(); managers = []
  globalThis.performance = { now: () => now }
  globalThis.requestAnimationFrame = (cb) => { callbacks.set(++nextId, cb); return nextId }
  globalThis.cancelAnimationFrame = (id) => callbacks.delete(id)
  globalThis.document = Object.assign(new EventTarget(), { hidden: false })
})
afterEach(() => {
  managers.forEach((m) => m.destroy())
  globalThis.performance = originalPerformance
  globalThis.requestAnimationFrame = originalRAF
  globalThis.cancelAnimationFrame = originalCancel
  globalThis.document = originalDocument
})

async function flush() { for (let i = 0; i < 30; i++) await Promise.resolve() }
async function tick(ms) {
  now += ms
  const pending = [...callbacks.values()]
  callbacks.clear()
  pending.forEach((cb) => cb(now))
  await flush()
}
function manager(loadImage = async () => ({})) {
  const m = new PetAnimationManager({ autoPreload: false, loadImage })
  managers.push(m)
  return m
}

test('enabled actions have complete local frame sets; disabled actions have enabled fallbacks', async () => {
  for (const config of Object.values(ANIMATION_CONFIGS)) {
    if (config.enabled) {
      for (const frame of config.frames) await access(new URL(`../../../public${frame}`, import.meta.url))
    } else assert.equal(getActionConfig(config.fallbackAction)?.enabled, true)
  }
})

test('a temporary action restores the latest toolbox state instead of its starting state', async () => {
  const m = manager()
  const scheduler = new PetActionScheduler(m)
  scheduler.restore(); await flush()
  scheduler.play('happy', 1000); await flush()
  scheduler.setWorking(true)
  assert.equal(m.currentAnimation, 'happy')
  await tick(1000)
  assert.equal(m.currentAnimation, 'working')
  scheduler.play('shy', 1000); await flush()
  scheduler.setWorking(false)
  await tick(1000)
  assert.equal(m.currentAnimation, 'idle')
  scheduler.destroy()
})

test('disabled new poses use existing frames without requesting missing files', async (t) => {
  if (getActionConfig('wave').enabled) return t.skip('Wave artwork is now enabled')
  const urls = []
  const m = manager(async (url) => { urls.push(url); return {} })
  const scheduler = new PetActionScheduler(m)
  scheduler.play('wave'); await flush()
  assert.equal(m.currentAnimation, 'happy')
  assert.ok(urls.every((url) => url.includes('/happy/')))
  await tick(2000)
  assert.equal(m.currentAnimation, 'idle')
  scheduler.destroy()
})

test('queues advance once and recover to the live base state', async () => {
  const m = manager()
  const scheduler = new PetActionScheduler(m)
  assert.equal(scheduler.playSequence([{ action: 'stretch', durationMs: 500 }, { action: 'drink', durationMs: 600 }]), true)
  await flush()
  scheduler.setWorking(true)
  await tick(500)
  assert.equal(scheduler.queue.length, 0)
  assert.equal(m.durationMs, 600)
  await tick(600)
  assert.equal(m.currentAnimation, 'working')
  scheduler.destroy()
})

test('user actions interrupt queues while autonomous lower priorities cannot', async () => {
  const m = manager()
  const scheduler = new PetActionScheduler(m)
  scheduler.playSequence(['stretch', 'drink'], { priority: 20 }); await flush()
  assert.equal(scheduler.play('shy', 500, { priority: 15 }), false)
  assert.equal(scheduler.play('surprised', 500, { force: true, priority: 50 }), true)
  assert.equal(scheduler.queue.length, 0)
  await flush(); await tick(500)
  assert.equal(m.currentAnimation, 'idle')
  scheduler.destroy()
})

test('invalid IDs and unbounded queues leave the active action untouched', async () => {
  const m = manager()
  const scheduler = new PetActionScheduler(m)
  scheduler.play('shy'); await flush()
  for (const id of ['missing', '__proto__', 'constructor']) assert.equal(scheduler.play(id), false)
  assert.equal(scheduler.playSequence(['happy', 'idle']), false)
  assert.equal(scheduler.playSequence([null]), false)
  assert.equal(m.currentAnimation, 'shy')
  scheduler.destroy()
})

test('late asset loading never overwrites a newer playback request', async () => {
  let release
  const gate = new Promise((resolve) => { release = resolve })
  const m = manager(async (url) => { if (url.includes('/shy/')) await gate; return {} })
  const old = m.setAnimation('shy')
  await flush()
  assert.equal(await m.setAnimation('happy'), true)
  release()
  assert.equal(await old, false)
  assert.equal(m.currentAnimation, 'happy')
})

test('an incomplete action preserves the last good frame and recovers without looping', async () => {
  const m = manager(async (url) => url.includes('/shy/frame_004') ? null : {})
  const errors = []
  const scheduler = new PetActionScheduler(m, { onError: (id) => errors.push(id) })
  scheduler.restore(); await flush()
  scheduler.play('shy'); await flush()
  assert.deepEqual(errors, ['shy'])
  assert.equal(m.currentAnimation, 'idle')
  assert.equal(m.imageCache.has('/pet/animations/shy/frame_004.webp'), false)
  scheduler.destroy()
})

test('hidden time does not consume a temporary action duration', async () => {
  const m = manager()
  let ended = 0
  m.on('animationEnd', () => ended++)
  await m.setAnimation('happy', { durationMs: 1000 })
  await tick(400)
  document.hidden = true; document.dispatchEvent(new Event('visibilitychange'))
  await tick(10000)
  assert.equal(ended, 0)
  document.hidden = false; document.dispatchEvent(new Event('visibilitychange'))
  await tick(599)
  assert.equal(ended, 0)
  await tick(1)
  assert.equal(ended, 1)
})

test('single-play poses finish on their last frame and never choose their own successor', async () => {
  const m = manager()
  let ended = 0
  m.on('animationEnd', () => ended++)
  await m.setAnimation('wave', { durationMs: 0 })
  await tick(2000)
  assert.equal(ended, 1)
  assert.equal(m.currentAnimation, 'wave')
  assert.equal(m.currentFrameSrc, ANIMATION_CONFIGS.wave.frames.at(-1))
  assert.equal(callbacks.size, 0)
  await m.setAnimation('wave', { durationMs: 3000 })
  await tick(2000)
  assert.equal(ended, 1)
  await tick(1000)
  assert.equal(ended, 2)
})

test('deep sleep stays still after visibility changes and wakes on interaction', async () => {
  const m = manager()
  await m.setAnimation('sleep')
  await tick(7000)
  assert.equal(m.isDeepSleeping, true)
  assert.equal(callbacks.size, 0)
  document.hidden = true; document.dispatchEvent(new Event('visibilitychange'))
  document.hidden = false; document.dispatchEvent(new Event('visibilitychange'))
  assert.equal(callbacks.size, 0)
  await m.setAnimation('happy')
  assert.equal(m.isDeepSleeping, false)
  assert.equal(callbacks.size, 1)
})

test('care rest takes precedence over toolbox and AI animations until explicitly woken', async () => {
  const m = manager()
  const scheduler = new PetActionScheduler(m)
  scheduler.setResting(true); await flush()
  scheduler.setWorking(true)
  assert.equal(m.currentAnimation, 'sleep')
  assert.equal(scheduler.play('happy', 1000, { force: true, priority: 60 }), false)
  await tick(7000)
  assert.equal(m.isDeepSleeping, true)
  scheduler.setResting(false); await flush()
  assert.equal(m.currentAnimation, 'working')
  scheduler.destroy()
})

test('essential preloading is deduplicated and omits rare poses', async () => {
  const urls = []
  const m = manager(async (url) => { urls.push(url); return {} })
  await Promise.all([m.preloadEssentialAssets(), m.preloadAction('idle')])
  assert.equal(urls.length, new Set(urls).size)
  assert.ok(!urls.some((url) => url.includes('/shy/') || url.includes('/wave/')))
  assert.equal(m.isPreloaded, true)
})

test('destroying during loading cancels playback and cache updates', async () => {
  let release
  const gate = new Promise((resolve) => { release = resolve })
  const m = manager(async () => { await gate; return {} })
  const pending = m.setAnimation('happy')
  await flush()
  m.destroy(); release()
  assert.equal(await pending, false)
  assert.equal(m.imageCache.size, 0)
  assert.equal(callbacks.size, 0)
})

function mountAI() {
  const renderer = createRenderer({
    createElement: () => ({}), createText: () => ({}), createComment: () => ({}),
    insert() {}, remove() {}, setText() {}, setElementText() {}, patchProp() {},
    parentNode: () => null, nextSibling: () => null,
  })
  const calls = [], speech = []
  const state = {
    currentAnimation: ref('idle'), actionRevision: ref(0), isToolboxWorking: ref(false),
    playAction: (...args) => { calls.push(args); return true },
  }
  const aiConfig = ref({ enabled: true, enableAutonomousPet: true })
  const isAIChatOpen = ref(false)
  let behavior
  const app = renderer.createApp({
    setup() {
      behavior = usePetAIBehavior(state, { showSpeech: (...args) => speech.push(args), handlePoke() {} }, { aiConfig, isAIChatOpen })
      return () => null
    },
  })
  app.mount({})
  return { app, state, behavior, aiConfig, isAIChatOpen, calls, speech }
}

test('AI results are discarded after a new interaction, disabling AI, or opening chat', async () => {
  const originalWindow = globalThis.window
  try {
    for (const change of [
      (ctx) => ctx.state.actionRevision.value++,
      (ctx) => { ctx.aiConfig.value.enabled = false },
      (ctx) => { ctx.isAIChatOpen.value = true },
    ]) {
      let release
      globalThis.window = { go: { main: { App: { DecidePetBehavior: () => new Promise((resolve) => { release = resolve }) } } } }
      const ctx = mountAI()
      try {
        const pending = ctx.behavior.triggerAIMonologue('working')
        change(ctx)
        release({ action: 'happy', speech: '你好', durationMs: 2000 })
        await pending
        assert.equal(ctx.calls.length, 0)
        assert.equal(ctx.speech.length, 0)
      } finally { ctx.app.unmount() }
    }
  } finally { globalThis.window = originalWindow }
})

test('AI respects action availability, bounds durations, and leaves sleeping pets alone', async () => {
  const originalWindow = globalThis.window
  let requests = 0
  globalThis.window = { go: { main: { App: { DecidePetBehavior: async () => { requests++; return { action: 'happy' } } } } } }
  const ctx = mountAI()
  try {
    ctx.state.currentAnimation.value = 'sleep'
    await ctx.behavior.triggerAIMonologue('night')
    assert.equal(requests, 0)
    assert.equal(ctx.behavior.executePetAction({ action: 'unknown' }), false)
    const disabled = Object.values(ANIMATION_CONFIGS).find((c) => !c.enabled)
    if (disabled) assert.equal(ctx.behavior.executePetAction({ action: disabled.id }), false)
    ctx.behavior.executePetAction({ action: 'happy', durationMs: 999999 })
    assert.equal(ctx.calls.at(-1)[1], 10000)
  } finally { ctx.app.unmount(); globalThis.window = originalWindow }
})


test('AI requests carry actual context and respect cooldown even after a failed request', async () => {
  const originalWindow = globalThis.window
  const originalNow = Date.now
  let time = originalNow()
  Date.now = () => time
  const requests = []
  globalThis.window = { go: { main: { App: { DecidePetBehavior: async (reason, context) => {
    requests.push({ reason, context: JSON.parse(context) })
    return { action: 'happy', speech: '一起玩吧', durationMs: 2000 }
  } } } } }
  const ctx = mountAI()
  try {
    ctx.state.isToolboxWorking.value = true
    await ctx.behavior.triggerAIMonologue('working')
    await ctx.behavior.triggerAIMonologue('poke')
    assert.equal(requests.length, 1)
    assert.equal(requests[0].context.animation, 'idle')
    assert.equal(requests[0].context.toolboxVisible, true)
    time += 31_000
    await ctx.behavior.triggerAIMonologue('poke')
    assert.equal(requests.length, 2)
    assert.equal(requests[1].context.previousSpeech, '一起玩吧')
    assert.equal(ctx.speech.length, 1, 'duplicate speech must not repeat')
    time += 31_000
    globalThis.window.go.main.App.DecidePetBehavior = async () => { requests.push({}); throw new Error('offline') }
    await ctx.behavior.triggerAIMonologue('poke')
    await ctx.behavior.triggerAIMonologue('poke')
    assert.equal(requests.length, 3, 'failed requests should also cool down')
  } finally {
    ctx.app.unmount()
    globalThis.window = originalWindow
    Date.now = originalNow
  }
})

test('sleep quotes are defined for personalities and trigger bubble when entering sleep', async () => {
  for (const personality of ['playful', 'affectionate', 'gentle', 'discovering', undefined]) {
    const quote = getSleepQuote(personality)
    assert.equal(typeof quote, 'string')
    assert.ok(quote.length > 0)
  }

  const renderer = createRenderer({
    createElement: () => ({}),
    patchProp: () => {},
    insert: () => {},
    remove: () => {},
    createText: () => ({}),
    createComment: () => ({}),
    setText: () => {},
    setElementText: () => {},
    parentNode: () => null,
    nextSibling: () => null,
  })

  const state = {
    currentAnimation: ref('idle'),
    actionRevision: ref(0),
    isToolboxWorking: ref(false),
    personality: ref('gentle'),
    playAction: () => true,
    resetAutoSleepTimer: () => {},
  }

  let interaction
  const app = renderer.createApp({
    setup() {
      interaction = usePetInteraction(state)
      return () => null
    },
  })
  app.mount({})

  try {
    // Before ready timer finishes, transitions shouldn't trigger sleep bubble yet
    assert.equal(interaction.isSpeechVisible.value, false)
    state.currentAnimation.value = 'sleep'
    await flush()
    assert.equal(interaction.isSpeechVisible.value, false)

    // Advance time past the 1.5s ready timer
    state.currentAnimation.value = 'idle'
    await flush()
    await new Promise((resolve) => setTimeout(resolve, 1600))

    // Transitioning into sleep should now pop up the bubble
    state.currentAnimation.value = 'sleep'
    await flush()
    assert.equal(interaction.isSpeechVisible.value, true)
    assert.ok(interaction.speechText.value.length > 0)

    // Manual trigger with custom quote
    interaction.hideSpeech()
    interaction.triggerSleep('自定义晚安台词')
    assert.equal(interaction.isSpeechVisible.value, true)
    assert.equal(interaction.speechText.value, '自定义晚安台词')
  } finally {
    app.unmount()
  }
})
