// petChatMarkdown.js: 桌宠 AI 对话的思考标签解析与 Markdown 安全渲染
import { marked } from 'marked'
import { sanitizeMarkdownHtml, escapeHtmlText } from '../../utils/markdown.js'

// 配置 marked 解析规则（与桌宠聊天面板展示保持一致）
marked.setOptions({
  gfm: true,
  breaks: true,
})

// 格式化输出: 支持思考过程折叠解析（配合打字机流式光标跟随）
export function formatThinkTags(text, { enableThinking = false, isTyping = false } = {}) {
  if (!text) return text
  let formatted = text

  // 1. 若当前未开启深度思考模式，彻底剥除并过滤所有 <think> 思考内容，绝不显示思考卡片
  if (!enableThinking) {
    formatted = formatted.replace(/<think>[\s\S]*?<\/think>/g, '').trim()
    if (formatted.includes('<think>')) {
      formatted = formatted.split('<think>')[0].trim()
    }
    return formatted
  }

  // 2. 开启思考模式时，流式打字若包含未闭合的 <think>，临时补齐标签以确保结构稳定
  if (formatted.includes('<think>') && !formatted.includes('</think>')) {
    formatted += '\n</think>'
  }

  // 将 <think>...</think> 转换为定制可折叠卡片
  formatted = formatted.replace(
    /<think>([\s\S]*?)<\/think>/g,
    (match, thinkContent) => {
      const trimmed = thinkContent.trim()
      if (!trimmed && isTyping) {
        return '<details class="pet-think-card" open><summary class="pet-think-summary"><span>💭</span><span>思考中...</span></summary><div class="pet-think-content">▌</div></details>\n\n'
      }
      return `<details class="pet-think-card" open><summary class="pet-think-summary"><span>💭</span><span>深度思考过程</span></summary><div class="pet-think-content">\n\n${trimmed}\n\n</div></details>\n\n`
    }
  )

  return formatted
}

// 渲染 AI 回复为可安全插入页面的 HTML（支持 Markdown 与打字机光标）
export function renderChatMarkdown(rawText, { enableThinking = false, isTyping = false } = {}) {
  if (!rawText) {
    return isTyping ? '<span class="typing-cursor">▌</span>' : ''
  }
  try {
    let textToParse = formatThinkTags(rawText, { enableThinking, isTyping })
    if (isTyping) {
      textToParse += ' ▌'
    }
    let html = marked.parse(textToParse)
    if (isTyping) {
      html = html.replace(/▌(?=[^▌]*$)/, '<span class="typing-cursor">▌</span>')
    }
    // AI 回复属于远端内容，插入页面前必须净化，避免事件属性/脚本通过 v-html 进入 WebView
    return sanitizeMarkdownHtml(html)
  } catch (e) {
    // 解析异常时按纯文本转义回退，绝不直接拼接原始 HTML
    return escapeHtmlText(rawText) + (isTyping ? '<span class="typing-cursor">▌</span>' : '')
  }
}
