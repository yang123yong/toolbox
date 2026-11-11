import { computed, onMounted, onUnmounted, ref } from 'vue'
import { createLifeEventNotifier } from '../state/petLifeEvents.js'

export function usePetLifeEvents(petState, interaction, petCare, isChatOpen, isDeciding) {
  const presented = ref(null)
  let disposed = false
  const getContext = () => ({
    attributes: petCare.attributes.value,
    hidden: document.hidden,
    chatOpen: isChatOpen.value,
    working: petState.isToolboxWorking.value,
    sleeping: petState.currentAnimation.value === 'sleep',
    speechVisible: interaction.isSpeechVisible.value,
    deciding: isDeciding.value,
    acting: petCare.isActing.value,
    revision: petState.actionRevision.value,
  })
  const visibleEvent = computed(() => {
    const event = presented.value
    const state = petCare.attributes.value
    return event && state?.life?.enabled && state.life.pending?.id === event.id &&
      interaction.isSpeechVisible.value && interaction.speechText.value === event.text ? event : null
  })
  const notifier = createLifeEventNotifier({
    getContext,
    claim: async () => (await petCare.claimLifeEvent()).event,
    display: (event) => {
      if (petState.playAction(event.animation, 3800, { priority: 18 })) {
        presented.value = event
        interaction.showSpeech(event.text, 18_000)
      }
    },
  })

  async function respond(choice) {
    const event = visibleEvent.value
    if (!event || petCare.isActing.value) return
    const revision = petState.actionRevision.value
    presented.value = null
    interaction.hideSpeech()
    try {
      const result = await petCare.respondLifeEvent(event.id, choice)
      const context = getContext()
      if (!disposed && context.revision === revision && !context.hidden && !context.deciding &&
          !context.attributes?.resting && !context.chatOpen && !context.working && !context.sleeping && !context.speechVisible) {
        petState.playAction(result.animation, 3200, { priority: 50 })
        interaction.showSpeech(result.message, 5000)
      }
    } catch {
      const context = getContext()
      if (!disposed && context.revision === revision && !context.hidden && !context.deciding &&
          !context.attributes?.resting && !context.chatOpen && !context.working && !context.sleeping && !context.speechVisible) {
        interaction.showSpeech('小事还在宠物小窝里，稍后可以再回应。', 3500)
      }
    }
  }

  let timer
  const check = () => notifier.check()
  onMounted(() => {
    timer = setInterval(check, 30_000)
    window.addEventListener('focus', check)
  })
  onUnmounted(() => {
    disposed = true
    notifier.destroy()
    clearInterval(timer)
    window.removeEventListener('focus', check)
  })
  return { visibleEvent, respond }
}
