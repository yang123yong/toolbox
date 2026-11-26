// portInspectorPrefs.js: 端口占用排查工具偏好持久化与快捷地址构造辅助
import { writeStorage } from '../../../utils/storage.js'

export const PORT_INSPECTOR_PREFS_KEY = 'toolbox.port_inspector.prefs_v1'

const VALID_PROTOCOLS = new Set(['ALL', 'TCP', 'UDP'])
const VALID_STATES = new Set(['ALL', 'LISTENING', 'ESTABLISHED'])
const VALID_PAGE_SIZES = new Set([0, 20, 50, 100, 200])
const VALID_SORT_FIELDS = new Set(['protocol', 'localPort', 'foreignAddr', 'state', 'pid', 'processName'])
const VALID_SORT_ORDERS = new Set(['asc', 'desc'])

export const DEFAULT_PORT_INSPECTOR_PREFS = {
  protocolFilter: 'ALL',
  stateFilter: 'ALL',
  pageSize: 50,
  sortField: 'localPort',
  sortOrder: 'asc',
  autoRefresh: false,
}

export function normalizePortInspectorPrefs(raw) {
  const src = raw && typeof raw === 'object' ? raw : {}
  const pageSizeNum = Number(src.pageSize)
  return {
    protocolFilter: VALID_PROTOCOLS.has(src.protocolFilter) ? src.protocolFilter : DEFAULT_PORT_INSPECTOR_PREFS.protocolFilter,
    stateFilter: VALID_STATES.has(src.stateFilter) ? src.stateFilter : DEFAULT_PORT_INSPECTOR_PREFS.stateFilter,
    pageSize: VALID_PAGE_SIZES.has(pageSizeNum) ? pageSizeNum : DEFAULT_PORT_INSPECTOR_PREFS.pageSize,
    sortField: VALID_SORT_FIELDS.has(src.sortField) ? src.sortField : DEFAULT_PORT_INSPECTOR_PREFS.sortField,
    sortOrder: VALID_SORT_ORDERS.has(src.sortOrder) ? src.sortOrder : DEFAULT_PORT_INSPECTOR_PREFS.sortOrder,
    autoRefresh: Boolean(src.autoRefresh),
  }
}

export function loadPortInspectorPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(PORT_INSPECTOR_PREFS_KEY)
    if (!raw) return structuredClone(DEFAULT_PORT_INSPECTOR_PREFS)
    return normalizePortInspectorPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_PORT_INSPECTOR_PREFS)
  }
}

export function savePortInspectorPrefs(prefs) {
  if (!prefs || typeof prefs !== 'object') return
  const next = normalizePortInspectorPrefs({ ...loadPortInspectorPrefs(), ...prefs })
  try {
    writeStorage('port-inspector', PORT_INSPECTOR_PREFS_KEY, JSON.stringify(next))
  } catch {
    // 兼容非浏览器单元测试环境
  }
}

export function buildPortBrowserUrl(item) {
  if (!item || !item.localPort) return ''
  const port = Number(item.localPort)
  const protocol = port === 443 ? 'https' : 'http'
  const rawAddr = String(item.localAddr || '').trim()
  let host = 'localhost'
  const ipv6Match = rawAddr.match(/^\[([^\]]+)\]:\d+$/)
  if (ipv6Match) {
    const ip = ipv6Match[1]
    if (ip && ip !== '::' && ip !== '::1' && ip !== '0:0:0:0:0:0:0:0' && ip !== '0:0:0:0:0:0:0:1') {
      host = `[${ip}]`
    }
  } else {
    const colonIdx = rawAddr.lastIndexOf(':')
    if (colonIdx > 0) {
      const ip = rawAddr.slice(0, colonIdx)
      if (ip && ip !== '0.0.0.0' && ip !== '127.0.0.1' && ip !== '*') {
        host = ip
      }
    }
  }
  return `${protocol}://${host}:${port}`
}
