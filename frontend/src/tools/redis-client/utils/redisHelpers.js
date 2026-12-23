// redisHelpers.js: Redis 客户端 UTF-8 Hex 编解码与完整 Redis URI 解析工具

const textEncoder = new TextEncoder()
const textDecoder = new TextDecoder('utf-8', { fatal: false })

export function stringToUtf8Hex(str) {
  const bytes = textEncoder.encode(String(str ?? ''))
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0').toUpperCase()).join(' ')
}

export function utf8HexToString(hex) {
  const clean = String(hex ?? '').replace(/[\s\r\n]+/g, '')
  if (!clean) return ''
  const bytes = new Uint8Array(Math.floor(clean.length / 2))
  let outLen = 0
  for (let i = 0; i + 1 < clean.length; i += 2) {
    const val = parseInt(clean.slice(i, i + 2), 16)
    if (!Number.isNaN(val)) {
      bytes[outLen++] = val
    }
  }
  return textDecoder.decode(bytes.subarray(0, outLen))
}

function decodeUriPartSafe(value) {
  try {
    return decodeURIComponent(value)
  } catch {
    // 未做百分号转义的原始密码（如含单独的 %）解析失败时按原文保留，避免整个 URI 解析报错
    return value
  }
}

export function parseRedisUri(rawUri) {
  const uri = String(rawUri ?? '').trim()
  if (!uri) {
    throw new Error('URI 不能为空')
  }

  let rest = uri
  const useTls = /^rediss:\/\//i.test(rest)
  rest = rest.replace(/^redis(s)?:\/\//i, '')

  let username = ''
  let password = ''
  const atIdx = rest.lastIndexOf('@')
  if (atIdx !== -1) {
    const authPart = rest.slice(0, atIdx)
    rest = rest.slice(atIdx + 1)
    const colonIdx = authPart.indexOf(':')
    if (colonIdx !== -1) {
      username = decodeUriPartSafe(authPart.slice(0, colonIdx))
      password = decodeUriPartSafe(authPart.slice(colonIdx + 1))
    } else {
      password = decodeUriPartSafe(authPart)
    }
  }

  let db = 0
  const slashIdx = rest.indexOf('/')
  if (slashIdx !== -1) {
    const dbPart = rest.slice(slashIdx + 1).split(/[?#]/)[0]
    if (dbPart) {
      const parsedDb = parseInt(dbPart, 10)
      if (!Number.isNaN(parsedDb) && parsedDb >= 0) {
        db = parsedDb
      }
    }
    rest = rest.slice(0, slashIdx)
  }

  let host = rest.trim()
  let port = 6379
  if (host.startsWith('[')) {
    const endBracket = host.indexOf(']')
    if (endBracket === -1) {
      throw new Error('IPv6 地址缺少右括号 ]')
    }
    const after = host.slice(endBracket + 1)
    host = host.slice(1, endBracket)
    if (after.startsWith(':')) {
      const p = parseInt(after.slice(1), 10)
      if (!Number.isNaN(p) && p >= 1 && p <= 65535) port = p
    }
  } else {
    const lastColon = host.lastIndexOf(':')
    if (lastColon !== -1 && host.indexOf(':') === lastColon) {
      const p = parseInt(host.slice(lastColon + 1), 10)
      if (!Number.isNaN(p) && p >= 1 && p <= 65535) {
        port = p
      }
      host = host.slice(0, lastColon)
    }
  }

  host = host.trim() || '127.0.0.1'
  return { host, port, username, password, useTls, db }
}
