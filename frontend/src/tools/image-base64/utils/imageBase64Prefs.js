// imageBase64Prefs.js: image-base64 偏好持久化（写入 toolbox.db）及纯辅助函数
import { writeStorage } from '../../../utils/storage.js'

export const IMAGE_BASE64_PREFS_STORAGE_KEY = 'toolbox.image_base64.prefs_v1'

export const DEFAULT_IMAGE_BASE64_PREFS = {
  activeTab: 'img2b64',
}

export function loadImageBase64Prefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(IMAGE_BASE64_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_IMAGE_BASE64_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_IMAGE_BASE64_PREFS }
    const activeTab = parsed.activeTab === 'b642img' ? 'b642img' : 'img2b64'
    return { ...DEFAULT_IMAGE_BASE64_PREFS, activeTab }
  } catch {
    return { ...DEFAULT_IMAGE_BASE64_PREFS }
  }
}

export function saveImageBase64Prefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadImageBase64Prefs(), ...patch }
  writeStorage('image-base64', IMAGE_BASE64_PREFS_STORAGE_KEY, JSON.stringify(next))
}

const EXT_MIME_MAP = {
  png: 'image/png',
  jpg: 'image/jpeg',
  jpeg: 'image/jpeg',
  gif: 'image/gif',
  webp: 'image/webp',
  svg: 'image/svg+xml',
  ico: 'image/x-icon',
  bmp: 'image/bmp',
  avif: 'image/avif',
  tiff: 'image/tiff',
  tif: 'image/tiff',
}

const MIME_EXT_MAP = {
  'image/png': 'png',
  'image/jpeg': 'jpg',
  'image/jpg': 'jpg',
  'image/gif': 'gif',
  'image/webp': 'webp',
  'image/svg+xml': 'svg',
  'image/x-icon': 'ico',
  'image/vnd.microsoft.icon': 'ico',
  'image/bmp': 'bmp',
  'image/avif': 'avif',
  'image/tiff': 'tiff',
}

export function inferMimeFromFileName(fileName = '') {
  const m = String(fileName).trim().toLowerCase().match(/\.([a-z0-9]+)$/)
  if (!m) return ''
  return EXT_MIME_MAP[m[1]] || ''
}

export function isSupportedImageFile(file) {
  if (!file) return false
  if (file.type && file.type.startsWith('image/')) return true
  return Boolean(inferMimeFromFileName(file.name))
}

export function mimeToExtension(mimeType = '') {
  const norm = String(mimeType).split(';')[0].trim().toLowerCase()
  if (MIME_EXT_MAP[norm]) return MIME_EXT_MAP[norm]
  if (norm.startsWith('image/')) {
    const sub = norm.slice(6).split('+')[0]
    if (sub && sub !== 'x-icon') return sub
  }
  return 'png'
}

export function escapeHtmlAttr(value = '') {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

export function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

export function normalizeDataUrlMime(rawDataUrl, targetMime) {
  if (!rawDataUrl || !targetMime) return rawDataUrl
  const commaIdx = rawDataUrl.indexOf(';base64,')
  if (commaIdx === -1) return rawDataUrl
  const currentMime = rawDataUrl.slice(5, commaIdx)
  if (currentMime && currentMime.startsWith('image/')) return rawDataUrl
  return `data:${targetMime};base64,${rawDataUrl.slice(commaIdx + 8)}`
}
