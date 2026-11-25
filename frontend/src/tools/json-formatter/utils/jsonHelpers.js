// jsonHelpers.js: JSONPath 安全构造、祖先解析、宽松 JSON 修复、Key 排序、去转义及偏好持久化
import { writeStorage } from '../../../utils/storage.js'

export const JSON_PREFS_STORAGE_KEY = 'toolbox.json_formatter.prefs_v1'

export const DEFAULT_JSON_PREFS = {
  viewMode: 'code',
  indent: 2,
}

/** 读取 json-formatter 持久化偏好 */
export function loadJsonPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(JSON_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_JSON_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_JSON_PREFS }
    return {
      viewMode: parsed.viewMode === 'tree' ? 'tree' : 'code',
      indent: [2, 4].includes(Number(parsed.indent)) ? Number(parsed.indent) : 2,
    }
  } catch {
    return { ...DEFAULT_JSON_PREFS }
  }
}

/** 局部保存 json-formatter 偏好到 localStorage 与 toolbox.db */
export function saveJsonPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadJsonPrefs(), ...patch }
  writeStorage('json-formatter', JSON_PREFS_STORAGE_KEY, JSON.stringify(next))
}

const SIMPLE_IDENT_RE = /^[A-Za-z_$][A-Za-z0-9_$]*$/

/** 安全拼接 JSONPath（含点号/中括号/空格等特殊字符自动使用 $["key"] 语法） */
export function joinJsonPath(parentPath, key) {
  if (typeof key === 'number') {
    return `${parentPath}[${key}]`
  }
  const keyStr = String(key)
  if (SIMPLE_IDENT_RE.test(keyStr)) {
    return `${parentPath}.${keyStr}`
  }
  return `${parentPath}[${JSON.stringify(keyStr)}]`
}

/** 提取 JSONPath 的所有祖先路径列表（用于树视图搜索定位自动展开父节点） */
export function getJsonPathAncestors(targetPath) {
  if (!targetPath || !targetPath.startsWith('$')) return []
  const ancestors = []
  let i = 1 // 跳过根节点 '$'
  const n = targetPath.length

  while (i < n) {
    ancestors.push(targetPath.slice(0, i))
    if (targetPath[i] === '.') {
      i++
      while (i < n && targetPath[i] !== '.' && targetPath[i] !== '[') {
        i++
      }
    } else if (targetPath[i] === '[') {
      i++
      if (i < n && targetPath[i] === '"') {
        i++
        while (i < n) {
          if (targetPath[i] === '\\' && i + 1 < n) {
            i += 2
            continue
          }
          if (targetPath[i] === '"') {
            i++
            break
          }
          i++
        }
        while (i < n && targetPath[i] !== ']') i++
        if (i < n && targetPath[i] === ']') i++
      } else {
        while (i < n && targetPath[i] !== ']') i++
        if (i < n && targetPath[i] === ']') i++
      }
    } else {
      break
    }
  }
  return ancestors
}

/** 检测原始 JSON 文本中是否包含超过 JS Number.MAX_SAFE_INTEGER (2^53-1) 的大整数 */
export function detectUnsafeBigInt(raw) {
  if (!raw || typeof raw !== 'string') return false
  const n = raw.length
  let i = 0
  while (i < n) {
    const ch = raw[i]
    if (ch === '"') {
      i++
      while (i < n) {
        if (raw[i] === '\\' && i + 1 < n) {
          i += 2
          continue
        }
        if (raw[i] === '"') {
          i++
          break
        }
        i++
      }
      continue
    }
    if ((ch === '-' && i + 1 < n && raw[i + 1] >= '0' && raw[i + 1] <= '9') || (ch >= '0' && ch <= '9')) {
      const start = i
      if (ch === '-') i++
      while (i < n && raw[i] >= '0' && raw[i] <= '9') i++
      const isFloat = i < n && (raw[i] === '.' || raw[i] === 'e' || raw[i] === 'E')
      if (isFloat) {
        while (i < n && /[0-9eE+\-.]/.test(raw[i])) i++
        continue
      }
      const token = raw.slice(start, i)
      const digitsOnly = token[0] === '-' ? token.slice(1) : token
      if (digitsOnly.length >= 16) {
        try {
          const bi = BigInt(token)
          if (bi > 9007199254740991n || bi < -9007199254740991n) {
            return true
          }
        } catch {
          // 忽略非整数格式
        }
      }
      continue
    }
    i++
  }
  return false
}

/** 递归按键名字典序排序对象（数组保持元素顺序） */
export function sortJsonValue(val) {
  if (Array.isArray(val)) {
    return val.map(sortJsonValue)
  }
  if (val && typeof val === 'object') {
    const sorted = {}
    const keys = Object.keys(val).sort((a, b) => (a < b ? -1 : a > b ? 1 : 0))
    for (const k of keys) {
      sorted[k] = sortJsonValue(val[k])
    }
    return sorted
  }
  return val
}

function skipWSAndCommentsJS(src, idx) {
  const n = src.length
  while (idx < n) {
    const ch = src[idx]
    if (ch === ' ' || ch === '\t' || ch === '\r' || ch === '\n') {
      idx++
      continue
    }
    if (ch === '/' && src[idx + 1] === '/') {
      idx += 2
      while (idx < n && src[idx] !== '\n') idx++
      continue
    }
    if (ch === '/' && src[idx + 1] === '*') {
      idx += 2
      while (idx + 1 < n && !(src[idx] === '*' && src[idx + 1] === '/')) idx++
      idx = idx + 1 < n ? idx + 2 : n
      continue
    }
    break
  }
  return idx
}

/** 宽松修复非标准 JSON（去除 BOM/注释/尾逗号、单引号与未加引号 Key 修复、Python 字面量） */
export function repairLooseJSON(raw) {
  const src = String(raw ?? '').replace(/^\uFEFF/, '')
  const n = src.length
  const out = []
  let i = 0

  while (i < n) {
    const ch = src[i]
    if (ch === '/' && src[i + 1] === '/') {
      i += 2
      while (i < n && src[i] !== '\n') i++
      continue
    }
    if (ch === '/' && src[i + 1] === '*') {
      i += 2
      while (i + 1 < n && !(src[i] === '*' && src[i + 1] === '/')) i++
      i = i + 1 < n ? i + 2 : n
      continue
    }
    if (ch === '"' || ch === "'") {
      const quote = ch
      out.push('"')
      i++
      while (i < n) {
        const c = src[i]
        if (c === '\\' && i + 1 < n) {
          const next = src[i + 1]
          out.push(quote === "'" && next === "'" ? "'" : `\\${next}`)
          i += 2
          continue
        }
        if (c === quote) {
          i++
          break
        }
        if (c === '"') out.push('\\"')
        else if (c === '\n') out.push('\\n')
        else if (c === '\r') out.push('\\r')
        else if (c === '\t') out.push('\\t')
        else out.push(c)
        i++
      }
      out.push('"')
      continue
    }
    if (ch === ',') {
      const j = skipWSAndCommentsJS(src, i + 1)
      if (j < n && (src[j] === ']' || src[j] === '}')) {
        i++
        continue
      }
      out.push(',')
      i++
      continue
    }
    if (/[A-Za-z_$\p{L}]/u.test(ch)) {
      const start = i
      i++
      while (i < n && /[A-Za-z0-9_$\-\p{L}\p{N}]/u.test(src[i])) i++
      const word = src.slice(start, i)
      const afterWS = skipWSAndCommentsJS(src, i)
      if (afterWS < n && src[afterWS] === ':') {
        out.push(`"${word}"`)
        continue
      }
      if (word === 'True') out.push('true')
      else if (word === 'False') out.push('false')
      else if (word === 'None' || word === 'undefined' || word === 'NaN' || word === 'Infinity') out.push('null')
      else out.push(word)
      continue
    }
    out.push(ch)
    i++
  }
  return out.join('')
}

/** 单遍安全去转义（支持 JSON 包裹字符串解包及单遍反转义） */
export function unescapeJsonText(raw) {
  const trimmed = String(raw ?? '').trim()
  if (!trimmed) return { text: '', unwrapped: false }

  if (trimmed.startsWith('"') && trimmed.endsWith('"')) {
    try {
      const parsed = JSON.parse(trimmed)
      if (typeof parsed === 'string') {
        return { text: parsed, unwrapped: true }
      }
    } catch {
      // 回落到单遍替换
    }
  } else {
    try {
      const parsed = JSON.parse(`"${trimmed}"`)
      if (typeof parsed === 'string') {
        return { text: parsed, unwrapped: true }
      }
    } catch {
      // 回落到单遍替换
    }
  }

  const singlePass = trimmed.replace(/\\([\\/"bfnrt]|u[0-9a-fA-F]{4})/g, (match, seq) => {
    switch (seq) {
      case '\\': return '\\'
      case '"': return '"'
      case '/': return '/'
      case 'b': return '\b'
      case 'f': return '\f'
      case 'n': return '\n'
      case 'r': return '\r'
      case 't': return '\t'
      default:
        if (seq.startsWith('u')) {
          return String.fromCharCode(parseInt(seq.slice(1), 16))
        }
        return match
    }
  })
  return { text: singlePass, unwrapped: false }
}
