// sysInfoPrefs.js: 系统信息面板偏好持久化（写入 toolbox.db）与报告格式化辅助函数
import { writeStorage } from '../../../utils/storage.js'

export const SYS_INFO_PREFS_STORAGE_KEY = 'toolbox.sys_info.prefs_v1'

const VALID_TABS = new Set(['overview', 'disks', 'net'])

export const DEFAULT_SYS_INFO_PREFS = {
  activeTab: 'overview',
  autoRefresh: false,
}

export function normalizeSysInfoPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_SYS_INFO_PREFS)
  }
  return {
    activeTab: VALID_TABS.has(parsed.activeTab) ? parsed.activeTab : DEFAULT_SYS_INFO_PREFS.activeTab,
    autoRefresh: typeof parsed.autoRefresh === 'boolean' ? parsed.autoRefresh : DEFAULT_SYS_INFO_PREFS.autoRefresh,
  }
}

export function loadSysInfoPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(SYS_INFO_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_SYS_INFO_PREFS)
    return normalizeSysInfoPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_SYS_INFO_PREFS)
  }
}

export function saveSysInfoPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadSysInfoPrefs()
  const next = normalizeSysInfoPrefs({ ...current, ...patch })
  try {
    writeStorage('sys-info', SYS_INFO_PREFS_STORAGE_KEY, JSON.stringify(next))
  } catch {
    // 兼容非浏览器单元测试环境
  }
}

export function buildSystemTextReport(d) {
  if (!d || !d.os) return ''
  const diskLines = Array.isArray(d.disks) && d.disks.length > 0
    ? d.disks.map(disk => `  - ${disk.drive}${disk.driveType ? ` [${disk.driveType}]` : ''} 总计 ${disk.totalGB} GB / 已用 ${disk.usedGB} GB (${disk.usedPercent}%)`).join('\n')
    : '无'

  const netLines = Array.isArray(d.netIfs) && d.netIfs.length > 0
    ? d.netIfs.map(ni => `  - ${ni.name} (${ni.isUp ? 'UP' : 'DOWN'}): MAC [${ni.mac || '无'}] IPv4 [${ni.ipv4 ? ni.ipv4.join(', ') : '无'}]`).join('\n')
    : '无'

  return `================ 系统报告 ================
采集时间: ${d.timeNow}
操作系统: ${d.os.caption} (${d.os.goarch})
主机名称: ${d.os.hostname}
登录用户: ${d.os.username}
开机时间: ${d.os.bootTimeText}
持续运行: ${d.os.uptimeText}

[ 处理器 & 内存 ]
CPU 型号: ${d.cpu.model} (${d.cpu.logicalCores} 逻辑核心)
RAM 内存: ${d.memory.totalMB} MB (已用 ${d.memory.usedMB} MB / ${d.memory.usedPercent}%)

[ 磁盘挂载 ]
${diskLines}

[ 网络网卡 ]
${netLines}
==========================================`
}
