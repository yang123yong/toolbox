import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createPetCareStore } from './petCareStore.js'

test('an older poll cannot overwrite a completed care interaction', async () => {
  let resolveRead
  const store = createPetCareStore(() => ({
    GetPetAttributes: () => new Promise((resolve) => { resolveRead = resolve }),
    InteractWithPet: async () => ({ accepted: true, attributes: { affection: 23 } }),
  }))
  const poll = store.refresh()
  await store.interact('play')
  resolveRead({ affection: 20 })
  await poll
  assert.equal(store.attributes.value.affection, 23)
  assert.equal(store.isLoading.value, false)
})

test('cooldown rejection still supplies the current shared state', async () => {
  const store = createPetCareStore(() => ({
    GetPetAttributes: async () => ({ affection: 20 }),
    InteractWithPet: async () => ({ accepted: false, message: '稍后再来', attributes: { affection: 21 } }),
  }))
  const result = await store.interact('pet')
  assert.equal(result.accepted, false)
  assert.equal(result.message, '稍后再来')
  assert.equal(store.attributes.value.affection, 21)
})

test('failed writes preserve the last state and release the interaction guard', async () => {
  const store = createPetCareStore(() => ({
    GetPetAttributes: async () => ({ satiety: 75 }),
    InteractWithPet: async () => { throw new Error('存档忙') },
  }))
  await store.refresh()
  await assert.rejects(store.interact('feed'), /存档忙/)
  assert.equal(store.attributes.value.satiety, 75)
  assert.equal(store.error.value, '存档忙')
  assert.equal(store.isActing.value, false)
})

test('duplicate clicks cannot issue overlapping writes', async () => {
  let finish, calls = 0
  const store = createPetCareStore(() => ({
    GetPetAttributes: async () => ({}),
    InteractWithPet: () => { calls++; return new Promise((resolve) => { finish = resolve }) },
  }))
  const first = store.interact('pet')
  await assert.rejects(store.interact('pet'), /上一次互动/)
  finish({ accepted: true, attributes: { affection: 21 } })
  await first
  assert.equal(calls, 1)
})

test('missing backend displays a real error without inventing attributes', async () => {
  const store = createPetCareStore(() => null)
  await store.refresh()
  assert.equal(store.attributes.value, null)
  assert.match(store.error.value, /重新编译/)
})

test('reminder settings update shared attributes without counting a care interaction', async () => {
  let saved
  const store = createPetCareStore(() => ({
    GetPetAttributes: async () => ({ affection: 20 }),
    InteractWithPet: async () => { throw new Error('should not be called') },
    UpdatePetReminders: async (preferences) => { saved = preferences; return { affection: 20, reminders: preferences } },
  }))
  await store.updateReminders({ enabled: false, quietStart: 22, quietEnd: 8, snoozedUntil: 0 })
  assert.equal(saved.enabled, false)
  assert.equal(store.attributes.value.reminders.enabled, false)
  assert.equal(store.attributes.value.affection, 20)
})

test('life claims invalidate older polls and responses consume the shared pending story', async () => {
  let resolveRead
  const event = { id: 'leaf-1', choices: [{ id: 'keep' }] }
  const calls = []
  const store = createPetCareStore(() => ({
    GetPetAttributes: () => new Promise((resolve) => { resolveRead = resolve }),
    InteractWithPet: () => { throw new Error('not a care interaction') },
    ClaimPetLifeEvent: async () => ({ event, attributes: { life: { enabled: true, pending: event } } }),
    RespondPetLifeEvent: async (id, choice) => {
      calls.push([id, choice])
      return { accepted: true, attributes: { life: { enabled: true, pending: null } } }
    },
    SetPetLifeEventsEnabled: async (enabled) => ({ life: { enabled, pending: null } }),
  }))
  const poll = store.refresh()
  await store.claimLifeEvent()
  resolveRead({ life: { pending: null } })
  await poll
  assert.equal(store.attributes.value.life.pending.id, 'leaf-1')
  await store.respondLifeEvent(event.id, 'keep')
  assert.deepEqual(calls, [['leaf-1', 'keep']])
  assert.equal(store.attributes.value.life.pending, null)
  await store.setLifeEventsEnabled(false)
  assert.equal(store.attributes.value.life.enabled, false)
})
