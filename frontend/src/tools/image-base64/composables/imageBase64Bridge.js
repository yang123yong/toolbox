// imageBase64Bridge.js: 跨工具投递图片 Base64/DataURL 到「图片 Base64 编码」工具
let pendingDataUrl = ''

export function setPendingImageBase64(dataUrl) {
  pendingDataUrl = String(dataUrl || '')
}

export function getAndClearPendingImageBase64() {
  const val = pendingDataUrl
  pendingDataUrl = ''
  return val
}
