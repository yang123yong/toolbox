// logBuffer.js: 日志查看器纯函数工具（体积格式化、级别识别、高亮切分、虚拟列表区间、缓冲区裁剪）

export const ROW_HEIGHT = 22

// formatBytes: 把字节数格式化为 B / KB / MB / GB / TB
export function formatBytes(bytes) {
  const n = Number(bytes) || 0
  if (n < 1024) return `${Math.max(0, Math.round(n))} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let value = n
  let idx = -1
  do {
    value /= 1024
    idx += 1
  } while (value >= 1024 && idx < units.length - 1)
  const digits = value >= 100 ? 0 : value >= 10 ? 1 : 2
  return `${value.toFixed(digits)} ${units[idx]}`
}

// formatDateTime: 毫秒时间戳格式化为 YYYY-MM-DD HH:mm:ss
export function formatDateTime(ms) {
  const n = Number(ms) || 0
  if (!n) return '-'
  const d = new Date(n)
  if (Number.isNaN(d.getTime())) return '-'
  const pad = (v) => String(v).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// levelOf: 按日志级别关键字推断行类型，用于着色
export function levelOf(text) {
  const s = String(text ?? '')
  if (/\b(FATAL|PANIC|ERROR|ERR)\b/i.test(s)) return 'error'
  if (/\b(WARN|WARNING)\b/i.test(s)) return 'warn'
  if (/\b(DEBUG|TRACE)\b/i.test(s)) return 'debug'
  if (/\bINFO\b/i.test(s)) return 'info'
  return ''
}

// splitHighlight: 把文本按关键字 / 正则切分为高亮片段，正则非法时降级为纯文本
export function splitHighlight(text, keyword, { regex = false, caseSensitive = false } = {}) {
  const src = String(text ?? '')
  const kw = String(keyword ?? '')
  if (!kw) return [{ text: src, hit: false }]
  let re
  try {
    const pattern = regex ? kw : kw.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    re = new RegExp(pattern, caseSensitive ? 'g' : 'gi')
  } catch (_) {
    return [{ text: src, hit: false }]
  }
  const parts = []
  let last = 0
  let guard = 0
  let m
  while ((m = re.exec(src)) !== null) {
    if (m[0] === '') {
      re.lastIndex += 1
      if (re.lastIndex > src.length) break
      continue
    }
    if (m.index > last) parts.push({ text: src.slice(last, m.index), hit: false })
    parts.push({ text: m[0], hit: true })
    last = m.index + m[0].length
    guard += 1
    if (guard >= 500) break
  }
  if (last < src.length) parts.push({ text: src.slice(last), hit: false })
  if (parts.length === 0) return [{ text: src, hit: false }]
  return parts
}

// computeVisibleRange: 固定行高虚拟列表的可视区间（带上下缓冲行）
export function computeVisibleRange(scrollTop, viewportHeight, rowHeight, total, overscan = 6) {
  if (!total || rowHeight <= 0) return { start: 0, end: 0 }
  const top = Math.max(0, Number(scrollTop) || 0)
  const height = Math.max(rowHeight, Number(viewportHeight) || 0)
  const start = Math.min(total, Math.max(0, Math.floor(top / rowHeight) - overscan))
  const end = Math.min(total, Math.max(start, Math.ceil((top + height) / rowHeight) + overscan))
  return { start, end }
}

// trimFollowLines: 实时跟踪追加后保留最新 maxLines 行，返回被丢弃的最早行数
export function trimFollowLines(lines, maxLines) {
  const list = Array.isArray(lines) ? lines : []
  const limit = Math.max(1, Number(maxLines) || 0)
  if (list.length <= limit) return { lines: list, dropped: 0 }
  return { lines: list.slice(list.length - limit), dropped: list.length - limit }
}

// normalizeEncodingChoice: 归一化编码选项为 auto / utf-8 / gbk
export function normalizeEncodingChoice(value) {
  const key = String(value ?? '').trim().toLowerCase()
  if (key === 'utf-8' || key === 'utf8') return 'utf-8'
  if (key === 'gbk' || key === 'gb18030' || key === 'gb2312') return 'gbk'
  return 'auto'
}
