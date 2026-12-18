// markdown.js: 公共 Markdown 渲染安全工具（HTML 净化 + 文本转义）
// 供随手记、桌宠 AI 对话、使用说明查看弹窗等所有 marked -> v-html 的渲染路径复用。
// 注意：marked 默认放行原始 HTML，任何远端或用户输入内容在插入页面前都必须经过 sanitizeMarkdownHtml。

const BLOCKED_TAG_NAMES = 'script|style|iframe|object|embed|form|base|meta|link|svg|math|template'

const BLOCKED_PAIRED_RE = new RegExp(
  `<\\s*(${BLOCKED_TAG_NAMES})\\b[^>]*>[\\s\\S]*?<\\s*/\\s*\\1\\s*>`,
  'gi'
)

const BLOCKED_STRAY_RE = new RegExp(
  `<\\s*/?\\s*(${BLOCKED_TAG_NAMES})\\b[^>]*>`,
  'gi'
)

const EVENT_ATTR_RE = /\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi

const SRCDOC_ATTR_RE = /\s+srcdoc\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)/gi

const URL_ATTR_RE = /\b(href|src|xlink:href|action|formaction|poster|background)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+))/gi

const DANGEROUS_SCHEMES = [
  'javascript:',
  'vbscript:',
  'data:text/html',
  'data:application/xhtml',
  'data:image/svg+xml',
]

function decodeHtmlEntities(value) {
  return String(value)
    .replace(/&#x([0-9a-f]+);?/gi, (match, hex) => {
      const code = parseInt(hex, 16)
      return Number.isFinite(code) && code > 0 && code <= 0x10ffff ? String.fromCodePoint(code) : match
    })
    .replace(/&#(\d+);?/g, (match, dec) => {
      const code = parseInt(dec, 10)
      return Number.isFinite(code) && code > 0 && code <= 0x10ffff ? String.fromCodePoint(code) : match
    })
    .replace(/&colon;/gi, ':')
    .replace(/&tab;/gi, '\t')
    .replace(/&newline;/gi, '\n')
}

function isDangerousUrl(value) {
  const normalized = decodeHtmlEntities(value)
    .replace(/[\u0000-\u0020\u007f-\u009f]/g, '')
    .toLowerCase()
  return DANGEROUS_SCHEMES.some((scheme) => normalized.startsWith(scheme))
}

// sanitizeMarkdownHtml 净化 marked 生成的 HTML，移除脚本类标签、事件属性与危险协议链接。
// 保留 details/summary（桌宠思考卡片）、任务列表复选框等正常 Markdown 产物。
export function sanitizeMarkdownHtml(html = '') {
  if (html == null) return ''
  let out = String(html)

  // 1. 移除成对的危险标签及其内部内容（script/style/iframe/svg 等）
  out = out.replace(BLOCKED_PAIRED_RE, '')
  // 2. 移除残留的孤立危险标签（未闭合或自闭合写法）
  out = out.replace(BLOCKED_STRAY_RE, '')
  // 3. 移除所有内联事件属性 on*（双引号 / 单引号 / 无引号写法）
  out = out.replace(EVENT_ATTR_RE, '')
  // 4. 移除 iframe srcdoc 内嵌文档属性
  out = out.replace(SRCDOC_ATTR_RE, '')
  // 5. 中和 URL 属性中的危险协议（javascript: / vbscript: / data:text/html 等，兼容引号与无引号写法）
  out = out.replace(URL_ATTR_RE, (match, attr, doubleQuoted, singleQuoted, unquoted) => {
    const raw = doubleQuoted ?? singleQuoted ?? unquoted ?? ''
    if (!isDangerousUrl(raw)) return match
    const quote = doubleQuoted !== undefined ? '"' : singleQuoted !== undefined ? "'" : '"'
    return `${attr}=${quote}#${quote}`
  })

  return out
}

// escapeHtmlText 将纯文本转义为可安全插入 innerHTML/v-html 的形式（用于渲染异常时的降级回退）
export function escapeHtmlText(text = '') {
  if (text == null) return ''
  return String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}
