// mqttServerHelpers.js: mqtt-server 端口/配置校验及 HEX 负载校验辅助

export function validateMqttServerConfig(cfg) {
  const host = typeof cfg?.host === 'string' && cfg.host.trim() ? cfg.host.trim() : '0.0.0.0'
  const port = Number(cfg?.port)
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    return { ok: false, error: 'TCP 监听端口号必须为 1-65535 之间的整数' }
  }
  const enableWs = Boolean(cfg?.enableWs)
  const wsPort = Number(cfg?.wsPort)
  if (enableWs) {
    if (!Number.isInteger(wsPort) || wsPort < 1 || wsPort > 65535) {
      return { ok: false, error: 'WebSocket 监听端口号必须为 1-65535 之间的整数' }
    }
    if (wsPort === port) {
      return { ok: false, error: `WebSocket 端口 (${wsPort}) 不能与 TCP 端口 (${port}) 相同` }
    }
  }
  if (cfg?.allowAnonymous === false && !String(cfg?.authUser || '').trim()) {
    return { ok: false, error: '关闭匿名访问时，认证用户名不能为空' }
  }
  return { ok: true, host, port, wsPort: enableWs ? wsPort : 0, error: '' }
}

export function parseMqttServerHex(raw) {
  if (typeof raw !== 'string') {
    return { ok: false, normalized: '', error: 'HEX 负载不能为空' }
  }
  const tokens = raw.trim().split(/[\s,;]+/).filter(Boolean)
  const cleanHex = tokens.map((tok) => tok.replace(/^0x/i, '')).join('')

  if (!cleanHex) {
    return { ok: false, normalized: '', error: 'HEX 负载不能为空' }
  }
  if (/[^0-9a-fA-F]/.test(cleanHex)) {
    return {
      ok: false,
      normalized: '',
      error: 'HEX 数据包含非法字符（仅支持 0-9 / A-F、空格、逗号、分号及 0x 前缀）',
    }
  }
  if (cleanHex.length % 2 !== 0) {
    return {
      ok: false,
      normalized: '',
      error: `HEX 字符串长度必须为偶数位（当前 ${cleanHex.length} 位）`,
    }
  }
  return { ok: true, normalized: cleanHex.toUpperCase(), error: '' }
}
