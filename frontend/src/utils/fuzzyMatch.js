// fuzzyMatch.js: 高性能多模式模糊搜索与关键词高亮工具函数，支持包含匹配、字符子序列匹配与分词首字母缩写匹配

/**
 * 模糊匹配判断
 * @param {string} query 用户搜索字符串
 * @param {string} target 目标待匹配字符串
 * @returns {boolean} 是否匹配
 */
export function fuzzyMatch(query, target) {
  if (!query || !target) return false
  const q = String(query).trim().toLowerCase()
  const t = String(target).toLowerCase()
  if (!q || !t) return false

  // 1. 快速精确/包含匹配 (最常见且优先级最高)
  if (t.includes(q)) return true

  // 2. 多词组合匹配 (例如空格分隔 "job ticket")
  const tokens = q.split(/\s+/).filter(Boolean)
  if (tokens.length > 1) {
    return tokens.every(token => fuzzyMatchSingle(token, t))
  }

  return fuzzyMatchSingle(q, t)
}

/**
 * 单词模糊匹配：支持连续子串、非连续子序列（如 jtt 匹配 jobticket_ticket）、下划线/驼峰分词前缀匹配
 */
function fuzzyMatchSingle(pattern, text) {
  if (text.includes(pattern)) return true

  // 单词首字母/分词缩写匹配 (例如: "jt" 匹配 "job_ticket" 或 "jobTicket" 或 "job-ticket")
  const words = text.split(/[-_.\s]+|(?=[A-Z])/).filter(Boolean)
  if (words.length > 1) {
    const acronym = words.map(w => w[0]?.toLowerCase()).join('')
    if (acronym.includes(pattern)) return true
  }

  // 子序列模糊匹配 (按字符相对顺序出现即可)
  let pIdx = 0
  for (let i = 0; i < text.length && pIdx < pattern.length; i++) {
    if (text[i].toLowerCase() === pattern[pIdx]) {
      pIdx++
    }
  }
  return pIdx === pattern.length
}

/**
 * highlightMatch: 生成高亮 HTML 标记（已对非高亮文本与匹配文本进行严格 HTML 转义）
 * @param {string} text 目标文本
 * @param {string} query 搜索词
 * @returns {string} 安全的包含 <mark class="search-highlight"> 的 HTML 字符串
 */
export function highlightMatch(text, query) {
  if (!text) return ''
  if (!query) return escapeHtml(text)

  const q = String(query).trim().toLowerCase()
  const t = String(text)
  const lowerT = t.toLowerCase()

  // 1. 若目标直接包含完整关键词，连续高亮整段（视觉效果最佳）
  const directIdx = lowerT.indexOf(q)
  if (directIdx !== -1) {
    const before = escapeHtml(t.slice(0, directIdx))
    const match = escapeHtml(t.slice(directIdx, directIdx + q.length))
    const after = escapeHtml(t.slice(directIdx + q.length))
    return `${before}<mark class="search-highlight">${match}</mark>${after}`
  }

  // 2. 如果包含多个词（空格隔开），按词逐个查找标记
  const tokens = q.split(/\s+/).filter(Boolean)
  if (tokens.length > 1) {
    const ranges = []
    for (const token of tokens) {
      let startPos = 0
      while (startPos < lowerT.length) {
        const found = lowerT.indexOf(token, startPos)
        if (found === -1) break
        ranges.push([found, found + token.length])
        startPos = found + token.length
      }
    }
    if (ranges.length > 0) {
      ranges.sort((a, b) => a[0] - b[0])
      const merged = [ranges[0]]
      for (let i = 1; i < ranges.length; i++) {
        const curr = ranges[i]
        const prev = merged[merged.length - 1]
        if (curr[0] <= prev[1]) {
          prev[1] = Math.max(prev[1], curr[1])
        } else {
          merged.push(curr)
        }
      }
      let res = ''
      let lastIdx = 0
      for (const [s, e] of merged) {
        res += escapeHtml(t.slice(lastIdx, s))
        res += `<mark class="search-highlight">${escapeHtml(t.slice(s, e))}</mark>`
        lastIdx = e
      }
      res += escapeHtml(t.slice(lastIdx))
      return res
    }
  }

  // 3. 子序列高亮 (如 jtt 匹配 jobticket_ticket)
  let qIdx = 0
  let res = ''
  for (let i = 0; i < t.length; i++) {
    const ch = t[i]
    if (qIdx < q.length && ch.toLowerCase() === q[qIdx]) {
      res += `<mark class="search-highlight">${escapeHtml(ch)}</mark>`
      qIdx++
    } else {
      res += escapeHtml(ch)
    }
  }
  return res
}

/**
 * 基础 HTML 实体转义
 */
export function escapeHtml(str) {
  if (str == null) return ''
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;')
}
