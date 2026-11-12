import { useToolFeedback, errorMessage, recordToolError } from '../composables/toolFeedback.js'
import { useToast } from '../composables/useToast.js'

export function writeStorage(toolId, key, value) {
  const state = useToolFeedback(toolId)
  state.saveState = 'saving'
  try {
    ;(globalThis.localStorage || window.localStorage).setItem(key, value)
    state.saveState = 'saved'
    state.saveError = ''
    return true
  } catch (error) {
    state.saveState = 'error'
    state.saveError = `保存失败：${errorMessage(error)}`
    recordToolError(toolId, 'save-settings', error)
    useToast().showToast(state.saveError, 'error', 6000)
    throw error
  }
}
