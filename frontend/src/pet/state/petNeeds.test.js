import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createNeedNotifier } from './petNeeds.js'

function setup(claimResult = { id: 'hungry', speech: '一点小零食', animation: 'shy' }) {
  let clock = 0, calls = 0
  const shown = []
  const context = {
    attributes: { energy: 60, satiety: 20, happiness: 75, reminders: { enabled: true } },
    revision: 0,
  }
  const notifier = createNeedNotifier({
    getContext: () => ({ ...context }),
    now: () => clock,
    claim: async () => { calls++; return typeof claimResult === 'function' ? claimResult() : claimResult },
    display: (notice) => shown.push(notice),
  })
  return { context, notifier, shown, calls: () => calls, advance: (ms) => { clock += ms } }
}

test('needs wait through startup and avoid calls when the pet has no unmet needs', async () => {
  const ctx = setup()
  await ctx.notifier.check()
  assert.equal(ctx.calls(), 0)
  ctx.advance(120_000)
  ctx.context.attributes.satiety = 60
  await ctx.notifier.check()
  assert.equal(ctx.calls(), 0)
  ctx.context.attributes.satiety = 20
  await ctx.notifier.check()
  assert.equal(ctx.shown.length, 1)
})

test('needs respect chat, work, sleep, existing speech, pending interactions and settings', async () => {
  for (const block of ['chatOpen', 'working', 'sleeping', 'speechVisible', 'hidden', 'deciding', 'acting']) {
    const ctx = setup()
    ctx.advance(120_000)
    ctx.context[block] = true
    await ctx.notifier.check()
    assert.equal(ctx.calls(), 0, block)
    ctx.notifier.destroy()
  }
  for (const preferences of [{ enabled: false }, { enabled: true, snoozedUntil: 3600_000 }]) {
    const ctx = setup()
    ctx.advance(120_000)
    ctx.context.attributes.reminders = preferences
    await ctx.notifier.check()
    assert.equal(ctx.calls(), 0)
  }
})

test('late claims never interrupt a new action, a chat, or an unmounted pet', async () => {
  for (const change of [
    (ctx) => ctx.context.revision++,
    (ctx) => { ctx.context.chatOpen = true },
    (ctx) => { ctx.context.attributes.reminders.enabled = false },
    (ctx) => ctx.notifier.destroy(),
  ]) {
    let release
    const ctx = setup(() => new Promise((resolve) => { release = resolve }))
    ctx.advance(120_000)
    const pending = ctx.notifier.check()
    change(ctx)
    release({ id: 'hungry', animation: 'shy', speech: '你好' })
    await pending
    assert.equal(ctx.shown.length, 0)
  }
})

test('checks are serialized and throttled even if the backend is unavailable', async () => {
  let release
  const ctx = setup(() => new Promise((resolve) => { release = resolve }))
  ctx.advance(120_000)
  const pending = ctx.notifier.check()
  ctx.advance(60_000)
  await ctx.notifier.check()
  assert.equal(ctx.calls(), 1)
  release(null)
  await pending
  const next = ctx.notifier.check()
  assert.equal(ctx.calls(), 2)
  release(null)
  await next
})

test('claim errors stay quiet and enter a retry cooldown', async () => {
  const ctx = setup(() => { throw new Error('storage busy') })
  ctx.advance(120_000)
  await ctx.notifier.check()
  await ctx.notifier.check()
  assert.equal(ctx.calls(), 1)
  assert.equal(ctx.shown.length, 0)
  ctx.advance(60_000)
  await ctx.notifier.check()
  assert.equal(ctx.calls(), 2)
})
