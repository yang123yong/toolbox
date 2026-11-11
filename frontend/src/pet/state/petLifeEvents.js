const MINUTE = 60_000

// A server claim persists the story once across processes. Late replies stay in
// the pet home rather than interrupting a newer interaction.
export function createLifeEventNotifier({ getContext, claim, display, now = Date.now }) {
  const started = now()
  let lastCheck = null
  let busy = false
  let disposed = false

  function available(context) {
    const state = context?.attributes
    return state?.life?.enabled && !state.resting && !context.hidden && !context.chatOpen &&
      !context.working && !context.sleeping && !context.speechVisible && !context.deciding &&
      !context.acting && !(state.reminders?.snoozedUntil > now()) &&
      state.energy >= 25 && state.satiety >= 30 && state.happiness >= 40
  }

  async function check() {
    if (disposed || busy || now() - started < MINUTE) return
    const context = getContext()
    if (!available(context) || context.attributes.life.pending) return
    if (lastCheck !== null && now() - lastCheck < MINUTE) return
    lastCheck = now()
    busy = true
    try {
      const event = await claim()
      const current = getContext()
      if (!disposed && event && event.expiresAt > now() && available(current) &&
          current.revision === context.revision && current.attributes.life.pending?.id === event.id) display(event)
    } catch { /* Background checks remain quiet on a missing bridge or a busy save. */ }
    finally { busy = false }
  }

  return { check, destroy() { disposed = true } }
}
