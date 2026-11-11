const MINUTE = 60_000

// The server claims a reminder atomically; this controller only decides when it
// is polite to ask and rejects replies that arrive after the user starts acting.
export function createNeedNotifier({ getContext, claim, display, now = Date.now }) {
  const started = now()
  let lastCheck = null
  let busy = false
  let disposed = false

  function available(context) {
    return context?.attributes && !context.hidden && !context.chatOpen && !context.working &&
      !context.sleeping && !context.speechVisible && !context.deciding && !context.acting &&
      context.attributes.reminders?.enabled && !context.attributes.resting
  }

  async function check() {
    if (disposed || busy || now() - started < 2 * MINUTE) return
    const context = getContext()
    if (!available(context)) return
    const prefs = context.attributes.reminders
    if (prefs.snoozedUntil > now()) return
    const { energy, satiety, happiness } = context.attributes
    if (!(energy < 25 || satiety < 30 || happiness < 40)) return
    if (lastCheck !== null && now() - lastCheck < MINUTE) return
    lastCheck = now()
    busy = true
    try {
      const notice = await claim()
      const current = getContext()
      if (!disposed && notice && available(current) && current.revision === context.revision &&
          !(current.attributes.reminders.snoozedUntil > now())) display(notice)
    } catch { /* Local storage or a missing bridge should never interrupt play. */ }
    finally { busy = false }
  }

  return { check, destroy() { disposed = true } }
}
