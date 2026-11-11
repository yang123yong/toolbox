import { onMounted, onUnmounted, unref, watch } from 'vue'
import { createPetCareStore } from '../state/petCareStore.js'

const store = createPetCareStore(() => window?.go?.main?.App)

export function usePetCare({ poll = false, active = true } = {}) {
  if (poll) {
    let timer
    const refresh = () => {
      if (unref(active) && !document.hidden) store.refresh()
    }
    watch(() => unref(active), (value) => { if (value) refresh() })
    onMounted(() => {
      refresh()
      timer = setInterval(refresh, 5000)
      window.addEventListener('focus', refresh)
      document.addEventListener('visibilitychange', refresh)
    })
    onUnmounted(() => {
      clearInterval(timer)
      window.removeEventListener('focus', refresh)
      document.removeEventListener('visibilitychange', refresh)
    })
  }
  return store
}
