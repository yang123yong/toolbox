// qrHelpers.js: 二维码工具纯函数（参数归一化、文件类型判断与配色校验），便于独立单测

export const QR_SIZE_OPTIONS = [200, 256, 320, 400, 512]
export const QR_ECC_OPTIONS = ['L', 'M', 'Q', 'H']
export const QR_MAX_IMAGE_SIZE = 10 * 1024 * 1024
export const QR_MAX_IMAGE_EDGE = 2000

const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/

export function normalizeQrEcc(value) {
  const v = String(value || '').toUpperCase()
  return QR_ECC_OPTIONS.includes(v) ? v : 'M'
}

export function normalizeQrSize(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return 320
  return Math.min(1024, Math.max(120, Math.round(n)))
}

export function normalizeQrMargin(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return 2
  return Math.min(10, Math.max(0, Math.round(n)))
}

export function normalizeHexColor(value, fallback) {
  const v = String(value || '').trim()
  return HEX_COLOR_RE.test(v) ? v.toLowerCase() : fallback
}

export function buildQrRenderOptions({ size, margin, errorCorrectionLevel, dark, light } = {}) {
  return {
    width: normalizeQrSize(size),
    margin: normalizeQrMargin(margin),
    errorCorrectionLevel: normalizeQrEcc(errorCorrectionLevel),
    color: {
      dark: normalizeHexColor(dark, '#000000'),
      light: normalizeHexColor(light, '#ffffff'),
    },
  }
}

export function isSupportedImageFile(file) {
  if (!file) return false
  if (file.type && file.type.startsWith('image/')) return true
  return /\.(png|jpe?g|webp|bmp|gif|svg)$/i.test(file.name || '')
}

export function buildQrFileName(date = new Date()) {
  const pad = (n) => String(n).padStart(2, '0')
  const stamp = `${date.getFullYear()}${pad(date.getMonth() + 1)}${pad(date.getDate())}-${pad(date.getHours())}${pad(date.getMinutes())}${pad(date.getSeconds())}`
  return `qrcode-${stamp}.png`
}
