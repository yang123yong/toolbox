// 系统信息采集与硬件指标状态管理 Composable
import { onMounted, ref } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

export function useSysInfo() {
  const { state: runner, run } = useToolRunner('sys-info')
  const { copied, copy } = useClipboard()

  const sysData = ref(null)
  const activeTab = ref('overview') // 'overview' | 'disks' | 'net'

  async function fetchSysInfo() {
    runner.running = true
    runner.status = 'running'
    runner.statusText = '正在采集本地系统硬件与运行信息...'

    try {
      const res = await run({ action: 'get-sys-info' })
      if (res && res.os) {
        sysData.value = res
        runner.running = false
        runner.status = 'ok'
        runner.statusText = `系统信息已更新 · ${res.timeNow}`
      } else {
        runner.running = false
        runner.status = 'error'
        runner.statusText = '采集系统信息失败'
      }
    } catch (e) {
      runner.running = false
      runner.status = 'error'
      runner.statusText = `采集异常: ${e?.message || e}`
    }
  }

  function getMemoryStatusColor(pct) {
    if (pct >= 85) return '#ef4444' // red
    if (pct >= 70) return '#f59e0b' // yellow
    return '#10b981' // green
  }

  async function copyReport() {
    if (!sysData.value) return
    const d = sysData.value
    const diskLines = d.disks
      ? d.disks.map(disk => `  - ${disk.drive} 总计 ${disk.totalGB} GB / 已用 ${disk.usedGB} GB (${disk.usedPercent}%)`).join('\n')
      : '无'

    const netLines = d.netIfs
      ? d.netIfs.map(ni => `  - ${ni.name}: MAC [${ni.mac}] IPv4 [${ni.ipv4 ? ni.ipv4.join(', ') : '无'}]`).join('\n')
      : '无'

    const report = `================ 系统报告 ================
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

    await copy(report, '系统报告已成功复制到剪贴板！')
  }

  onMounted(() => {
    fetchSysInfo()
  })

  return {
    runner,
    copied,
    sysData,
    activeTab,
    fetchSysInfo,
    getMemoryStatusColor,
    copyReport,
  }
}
