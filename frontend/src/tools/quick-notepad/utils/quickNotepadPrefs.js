// quickNotepadPrefs.js: quick-notepad 视图模式持久化（写入 toolbox.db）与 Markdown HTML 净化/任务行切换工具
import { writeStorage } from '../../../utils/storage.js'

export const QUICK_NOTEPAD_PREFS_STORAGE_KEY = 'toolbox.quick_notepad.prefs_v1'

const VALID_VIEW_MODES = ['edit', 'split', 'preview']

export const DEFAULT_QUICK_NOTEPAD_PREFS = {
  viewMode: 'edit',
}

export function loadQuickNotepadPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(QUICK_NOTEPAD_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_QUICK_NOTEPAD_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_QUICK_NOTEPAD_PREFS }
    const viewMode = VALID_VIEW_MODES.includes(parsed.viewMode) ? parsed.viewMode : 'edit'
    return { ...DEFAULT_QUICK_NOTEPAD_PREFS, viewMode }
  } catch {
    return { ...DEFAULT_QUICK_NOTEPAD_PREFS }
  }
}

export function saveQuickNotepadPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadQuickNotepadPrefs(), ...patch }
  writeStorage('quick-notepad', QUICK_NOTEPAD_PREFS_STORAGE_KEY, JSON.stringify(next))
}

export function sanitizeMarkdownHtml(html = '') {
  return String(html)
    .replace(/<\s*(script|style|iframe|object|embed|form|base|meta)\b[^>]*>[\s\S]*?<\/\s*\1\s*>/gi, '')
    .replace(/<\s*(iframe|object|embed|base|meta)\b[^>]*\/?>/gi, '')
    .replace(/\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi, '')
    .replace(/\b(href|src)\s*=\s*(["'])\s*(?:javascript:|vbscript:|data:text\/html)[^"']*\2/gi, '$1=$2#$2')
}

const TASK_LINE_RE = /^(\s*(?:[-*+]|\d+\.)\s+\[)[ xX](\])/

export function toggleMarkdownTaskByIndex(markdownText, targetIndex, checked) {
  if (typeof markdownText !== 'string' || !Number.isInteger(targetIndex) || targetIndex < 0) {
    return markdownText
  }
  const lines = markdownText.split('\n')
  let idx = 0
  let inFence = false
  for (let i = 0; i < lines.length; i++) {
    const trimmed = lines[i].trim()
    if (trimmed.startsWith('```') || trimmed.startsWith('~~~')) {
      inFence = !inFence
      continue
    }
    if (inFence) continue
    if (TASK_LINE_RE.test(lines[i])) {
      if (idx === targetIndex) {
        lines[i] = lines[i].replace(TASK_LINE_RE, `$1${checked ? 'x' : ' '}$2`)
        return lines.join('\n')
      }
      idx++
    }
  }
  return markdownText
}
