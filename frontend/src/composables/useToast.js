import { ref } from 'vue'

const toastMessage = ref('')
const toastType = ref('success') // 'success' | 'error' | 'info' | 'warn'
const toastVisible = ref(false)
let toastTimer = null

export function useToast() {
    function showToast(message, type = 'success', duration = 2200) {
        if (toastTimer) {
            clearTimeout(toastTimer)
        }
        toastMessage.value = message
        toastType.value = type
        toastVisible.value = true
        toastTimer = setTimeout(() => {
            toastVisible.value = false
        }, duration)
    }

    return {
        toastMessage,
        toastType,
        toastVisible,
        showToast,
    }
}
