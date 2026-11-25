import { useToolFeedback, errorMessage, recordToolError } from '../composables/toolFeedback.js'
import { useToast } from '../composables/useToast.js'
import { isSQLiteBackendAvailable, syncKVToSQLite } from './sqliteStore.js'

export function writeStorage(toolId, key, value, options = {}) {
  const state = useToolFeedback(toolId)
  state.saveState = 'saving'
  const strVal = String(value ?? '')
  try {
    ;(globalThis.localStorage || window.localStorage).setItem(key, strVal)
    syncKVToSQLite(key, strVal)
    state.saveState = 'saved'
    state.saveError = ''
    return true
  } catch (error) {
    if (options.allowSQLiteOnlyOnQuota && isSQLiteBackendAvailable()) {
      syncKVToSQLite(key, strVal)
      state.saveState = 'saved'
      state.saveError = ''
      return true
    }
    syncKVToSQLite(key, strVal)
    state.saveState = 'error'
    state.saveError = `保存失败：${errorMessage(error)}`
    recordToolError(toolId, 'save-settings', error)
    useToast().showToast(state.saveError, 'error', 6000)
    throw error
  }
}
