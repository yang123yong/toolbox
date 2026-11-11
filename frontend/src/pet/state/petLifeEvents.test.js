import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createLifeEventNotifier } from './petLifeEvents.js'

function setup(run) {
  let time = 0, calls = 0
  const shown = []
  const context = { attributes: {
    energy: 70, satiety: 75, happiness: 75, life: { enabled: true, pending: null }, reminders: {},
  }, revision: 0 }
  const event = { id: 'life-1', expiresAt: 12 * 3600_000 }
  const notifier = createLifeEventNotifier({
    getContext: () => ({ ...context }), now: () => time,
    claim: async () => {
      calls++
      if (run) await run()
      context.attributes.life.pending = event
      return event
    },
    display: (story) => shown.push(story),
  })
  return { notifier, context, shown, event, calls: () => calls, advance: (ms) => { time += ms } }
}

test('life stories wait through startup and pending stories are never replayed', async () => {
  const s = setup()
  await s.notifier.check()
  assert.equal(s.calls(), 0)
  s.advance(60_000)
  await s.notifier.check()
  assert.equal(s.shown.length, 1)
  s.advance(3600_000)
  await s.notifier.check()
  assert.equal(s.calls(), 1)
})

test('life stories stay quiet during activity, unmet needs and disabled or snoozed settings', async () => {
  for (const blocked of ['hidden', 'chatOpen', 'working', 'sleeping', 'speechVisible', 'deciding', 'acting']) {
    const s = setup()
    s.advance(60_000)
    s.context[blocked] = true
    await s.notifier.check()
    assert.equal(s.calls(), 0, blocked)
  }
  for (const change of [
    (a) => { a.life.enabled = false },
    (a) => { a.resting = true },
    (a) => { a.energy = 24 },
    (a) => { a.satiety = 29 },
    (a) => { a.happiness = 39 },
    (a) => { a.reminders.snoozedUntil = 3600_000 },
  ]) {
    const s = setup()
    s.advance(60_000)
    change(s.context.attributes)
    await s.notifier.check()
    assert.equal(s.calls(), 0)
  }
})

test('late story replies remain saved without interrupting newer activity', async () => {
  for (const change of [
    (s) => s.context.revision++,
    (s) => { s.context.chatOpen = true },
    (s) => { s.context.attributes.life.enabled = false },
    (s) => s.notifier.destroy(),
    (s) => { s.event.expiresAt = 0 },
  ]) {
    let release
    const s = setup(() => new Promise((resolve) => { release = resolve }))
    s.advance(60_000)
    const pending = s.notifier.check()
    change(s)
    release()
    await pending
    assert.equal(s.shown.length, 0)
    assert.equal(s.context.attributes.life.pending.id, 'life-1')
  }
})

test('life checks serialize and throttle failures without interrupting the pet', async () => {
  let release
  const s = setup(() => new Promise((resolve) => { release = resolve }))
  s.advance(60_000)
  const first = s.notifier.check()
  await s.notifier.check()
  assert.equal(s.calls(), 1)
  release()
  await first
  const failed = setup(() => { throw new Error('save busy') })
  failed.advance(60_000)
  await failed.notifier.check()
  await failed.notifier.check()
  assert.equal(failed.calls(), 1)
  failed.advance(60_000)
  await failed.notifier.check()
  assert.equal(failed.calls(), 2)
  assert.equal(failed.shown.length, 0)
})
