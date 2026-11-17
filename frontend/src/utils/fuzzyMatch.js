// fuzzyMatch.js: 数据库连接/库名/表名连续子串模糊匹配工具函数 (大小写不敏感，支持空格分隔多词)

/**
 * 模糊匹配判断 (连续包含匹配 LIKE '%keyword%')
 * @param {string} query 用户搜索字符串
 * @param {string} target 目标待匹配字符串
 * @returns {boolean} 是否匹配
 */
export function fuzzyMatch(query, target) {
  if (!query || !target) return false
  const q = String(query).trim().toLowerCase()
  const t = String(target).toLowerCase()
  if (!q || !t) return false

  // 连续包含匹配 (LIKE '%keyword%')
  // 支持空格分隔多个关键词，每个关键词都必须作为完整连续子串包含
  const tokens = q.split(/\s+/).filter(Boolean)
  if (tokens.length > 1) {
    return tokens.every(token => t.includes(token))
  }

  return t.includes(q)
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
