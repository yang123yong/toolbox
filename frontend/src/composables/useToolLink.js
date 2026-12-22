// useToolLink.js: 跨工具内容投递通道（「发送到…」）
// 发送方调用 sendToTool 写入模块级待处理载荷，目标工具挂载或激活时通过 consumeToolLink 一次性消费。
import { ref } from 'vue'

export const pendingLink = ref(null)

export function sendToTool(toolId, text, options = {}) {
  if (!toolId) return
  pendingLink.value = {
    toolId,
    text: String(text ?? ''),
    label: options.label || '',
    ts: Date.now(),
  }
}

export function consumeToolLink(toolId) {
  const link = pendingLink.value
  if (!link || link.toolId !== toolId) return null
  pendingLink.value = null
  return link
}

export function peekToolLink(toolId) {
  const link = pendingLink.value
  return link && link.toolId === toolId ? link : null
}

export function clearToolLink() {
  pendingLink.value = null
}

export function useToolLink() {
  return { pendingLink, sendToTool, consumeToolLink, peekToolLink, clearToolLink }
}
