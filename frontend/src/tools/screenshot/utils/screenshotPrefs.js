// screenshotPrefs.js: 屏幕截图偏好持久化与画布几何/马赛克纯函数辅助
import { writeStorage } from '../../../utils/storage.js'

export const SCREENSHOT_PREFS_KEY = 'toolbox.screenshot.prefs_v1'

const VALID_DELAYS = new Set([0, 1, 3, 5])
const VALID_STROKE_WIDTHS = new Set([2, 4, 6])
const VALID_FORMATS = new Set(['png', 'jpeg'])

export const ANNOTATION_COLORS = [
  '#ef4444',
  '#f59e0b',
  '#10b981',
  '#3b82f6',
  '#a855f7',
  '#ffffff',
  '#0f172a',
]

export const DEFAULT_SCREENSHOT_PREFS = {
  hideWindow: true,
  delaySec: 0,
  autoCopy: true,
  autoConfirm: true,
  overlayEdit: true,
  color: '#ef4444',
  strokeWidth: 4,
  format: 'png',
}

export function normalizeScreenshotPrefs(raw) {
  const src = raw && typeof raw === 'object' ? raw : {}
  const delaySec = Number(src.delaySec)
  const strokeWidth = Number(src.strokeWidth)
  return {
    hideWindow: typeof src.hideWindow === 'boolean' ? src.hideWindow : DEFAULT_SCREENSHOT_PREFS.hideWindow,
    delaySec: VALID_DELAYS.has(delaySec) ? delaySec : DEFAULT_SCREENSHOT_PREFS.delaySec,
    autoCopy: typeof src.autoCopy === 'boolean' ? src.autoCopy : DEFAULT_SCREENSHOT_PREFS.autoCopy,
    autoConfirm: typeof src.autoConfirm === 'boolean' ? src.autoConfirm : DEFAULT_SCREENSHOT_PREFS.autoConfirm,
    overlayEdit: typeof src.overlayEdit === 'boolean' ? src.overlayEdit : DEFAULT_SCREENSHOT_PREFS.overlayEdit,
    color: typeof src.color === 'string' && /^#[0-9a-fA-F]{6}$/.test(src.color)
      ? src.color
      : DEFAULT_SCREENSHOT_PREFS.color,
    strokeWidth: VALID_STROKE_WIDTHS.has(strokeWidth) ? strokeWidth : DEFAULT_SCREENSHOT_PREFS.strokeWidth,
    format: VALID_FORMATS.has(src.format) ? src.format : DEFAULT_SCREENSHOT_PREFS.format,
  }
}

export function loadScreenshotPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(SCREENSHOT_PREFS_KEY)
    if (!raw) return structuredClone(DEFAULT_SCREENSHOT_PREFS)
    return normalizeScreenshotPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_SCREENSHOT_PREFS)
  }
}

export function saveScreenshotPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeScreenshotPrefs({ ...loadScreenshotPrefs(), ...patch })
  try {
    writeStorage('screenshot', SCREENSHOT_PREFS_KEY, JSON.stringify(next))
  } catch {
    // 兼容非浏览器单测环境
  }
}

export function normalizeRectCoords(x1, y1, x2, y2, maxW, maxH) {
  const clamp = (v, max) => Math.max(0, Math.min(max, Math.round(v)))
  const ax = clamp(x1, maxW)
  const ay = clamp(y1, maxH)
  const bx = clamp(x2, maxW)
  const by = clamp(y2, maxH)
  return {
    x: Math.min(ax, bx),
    y: Math.min(ay, by),
    width: Math.abs(bx - ax),
    height: Math.abs(by - ay),
  }
}

export function computeArrowHead(x1, y1, x2, y2, headLen = 14) {
  const angle = Math.atan2(y2 - y1, x2 - x1)
  return {
    left: {
      x: x2 - headLen * Math.cos(angle - Math.PI / 6),
      y: y2 - headLen * Math.sin(angle - Math.PI / 6),
    },
    right: {
      x: x2 - headLen * Math.cos(angle + Math.PI / 6),
      y: y2 - headLen * Math.sin(angle + Math.PI / 6),
    },
  }
}
