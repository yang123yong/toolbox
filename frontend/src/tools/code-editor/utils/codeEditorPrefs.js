// codeEditorPrefs.js: code-editor 编辑器偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const CODE_EDITOR_PREFS_STORAGE_KEY = 'toolbox.code_editor.prefs_v1'

export const DEFAULT_CODE_EDITOR_PREFS = {
  isLineWrapping: true,
}

export function loadCodeEditorPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(CODE_EDITOR_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_CODE_EDITOR_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_CODE_EDITOR_PREFS }
    return {
      isLineWrapping:
        typeof parsed.isLineWrapping === 'boolean'
          ? parsed.isLineWrapping
          : DEFAULT_CODE_EDITOR_PREFS.isLineWrapping,
    }
  } catch {
    return { ...DEFAULT_CODE_EDITOR_PREFS }
  }
}

export function saveCodeEditorPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadCodeEditorPrefs(), ...patch }
  writeStorage('code-editor', CODE_EDITOR_PREFS_STORAGE_KEY, JSON.stringify(next))
}
