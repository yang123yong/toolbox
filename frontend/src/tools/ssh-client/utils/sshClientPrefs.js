// sshClientPrefs.js: ssh-client 侧边栏布局、主机筛选、SFTP 排序与监控面板偏好持久化（写入 toolbox.db）
import { writeStorage } from '../../../utils/storage.js'

export const SSH_CLIENT_PREFS_STORAGE_KEY = 'toolbox.ssh_client.prefs_v1'

const LEGACY_KEYS = {
  sidebarWidth: 'toolbox.ssh.sidebar_width',
  sidebarCollapsed: 'toolbox.ssh.sidebar_collapsed',
  monitorDrawerOpen: 'toolbox.ssh.monitor_drawer_open',
}

const VALID_SFTP_SORT_BY = new Set(['name', 'size', 'time'])
const VALID_PROCESS_SORT_BY = new Set(['cpu', 'mem'])

export const DEFAULT_SSH_CLIENT_PREFS = {
  sidebarWidth: 280,
  sidebarCollapsed: false,
  selectedGroup: 'all',
  monitorDrawerOpen: false,
  monitorSelectedIface: 'all',
  monitorProcessSortBy: 'cpu',
  sftpSortBy: 'name',
  sftpSortAsc: true,
}

export function normalizeSshClientPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return { ...DEFAULT_SSH_CLIENT_PREFS }
  }

  const rawWidth = Number(parsed.sidebarWidth)
  const sidebarWidth = Number.isFinite(rawWidth)
    ? Math.min(480, Math.max(220, Math.round(rawWidth)))
    : DEFAULT_SSH_CLIENT_PREFS.sidebarWidth

  return {
    sidebarWidth,
    sidebarCollapsed: typeof parsed.sidebarCollapsed === 'boolean'
      ? parsed.sidebarCollapsed
      : DEFAULT_SSH_CLIENT_PREFS.sidebarCollapsed,
    selectedGroup: typeof parsed.selectedGroup === 'string' && parsed.selectedGroup
      ? parsed.selectedGroup.slice(0, 128)
      : DEFAULT_SSH_CLIENT_PREFS.selectedGroup,
    monitorDrawerOpen: typeof parsed.monitorDrawerOpen === 'boolean'
      ? parsed.monitorDrawerOpen
      : DEFAULT_SSH_CLIENT_PREFS.monitorDrawerOpen,
    monitorSelectedIface: typeof parsed.monitorSelectedIface === 'string' && parsed.monitorSelectedIface.trim()
      ? parsed.monitorSelectedIface.trim().slice(0, 64)
      : DEFAULT_SSH_CLIENT_PREFS.monitorSelectedIface,
    monitorProcessSortBy: VALID_PROCESS_SORT_BY.has(parsed.monitorProcessSortBy)
      ? parsed.monitorProcessSortBy
      : DEFAULT_SSH_CLIENT_PREFS.monitorProcessSortBy,
    sftpSortBy: VALID_SFTP_SORT_BY.has(parsed.sftpSortBy)
      ? parsed.sftpSortBy
      : DEFAULT_SSH_CLIENT_PREFS.sftpSortBy,
    sftpSortAsc: typeof parsed.sftpSortAsc === 'boolean'
      ? parsed.sftpSortAsc
      : DEFAULT_SSH_CLIENT_PREFS.sftpSortAsc,
  }
}

function readLegacyPrefs(storage) {
  try {
    const rawW = storage.getItem(LEGACY_KEYS.sidebarWidth)
    const rawC = storage.getItem(LEGACY_KEYS.sidebarCollapsed)
    const rawM = storage.getItem(LEGACY_KEYS.monitorDrawerOpen)
    return {
      sidebarWidth: rawW ? Number(rawW) : undefined,
      sidebarCollapsed: rawC === 'true' ? true : rawC === 'false' ? false : undefined,
      monitorDrawerOpen: rawM === 'true' ? true : rawM === 'false' ? false : undefined,
    }
  } catch {
    return null
  }
}

export function loadSshClientPrefs() {
  const storage = globalThis.localStorage || window.localStorage
  try {
    const raw = storage.getItem(SSH_CLIENT_PREFS_STORAGE_KEY)
    if (raw) {
      return normalizeSshClientPrefs(JSON.parse(raw))
    }
    return normalizeSshClientPrefs(readLegacyPrefs(storage))
  } catch {
    return { ...DEFAULT_SSH_CLIENT_PREFS }
  }
}

export function saveSshClientPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = normalizeSshClientPrefs({ ...loadSshClientPrefs(), ...patch })
  writeStorage('ssh-client', SSH_CLIENT_PREFS_STORAGE_KEY, JSON.stringify(next))
}
