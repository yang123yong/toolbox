import { onMounted, onUnmounted } from 'vue'
import { createNeedNotifier } from '../state/petNeeds.js'

export function usePetNeeds(petState, interaction, petCare, isChatOpen, isDeciding) {
  const notifier = createNeedNotifier({
    getContext: () => ({
      attributes: petCare.attributes.value,
      hidden: document.hidden,
      chatOpen: isChatOpen.value,
      working: petState.isToolboxWorking.value,
      sleeping: petState.currentAnimation.value === 'sleep',
      speechVisible: interaction.isSpeechVisible.value,
      deciding: isDeciding.value,
      acting: petCare.isActing.value,
      revision: petState.actionRevision.value,
    }),
    claim: () => window?.go?.main?.App?.ClaimPetNeed?.(),
    display: (notice) => {
      if (petState.playAction(notice.animation, 3800, { priority: 18 })) {
        interaction.showSpeech(notice.speech, 5000)
      }
    },
  })
  let timer
  const check = () => notifier.check()
  onMounted(() => {
    timer = setInterval(check, 30_000)
    window.addEventListener('focus', check)
  })
  onUnmounted(() => {
    notifier.destroy()
    clearInterval(timer)
    window.removeEventListener('focus', check)
  })
}
