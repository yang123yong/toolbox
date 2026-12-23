// useLanScanner.js: 局域网 IP 扫描引擎调度、增量 Diff 状态维护、实时持续监测与 CSV 导出
import { computed, reactive, ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'
import { loadLanIpScanPrefs, saveLanIpScanPrefs } from '../utils/lanIpScanPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useLanScanner({ runner, silentRun, onOpenPortScan, isActive }) {
  const initialPrefs = loadLanIpScanPrefs()
  const initialPrefix = initialPrefs.prefix || '192.168.11'
  const { showToast } = useToast()

  const scanState = reactive({
    prefix: initialPrefix,
    savedPrefix: initialPrefs.prefix,
    viewMode: initialPrefs.viewMode, // 'grid' | 'list'
    isScanning: false,   // 是否处于单次扫描进行中
    showOnline: false,   // 上线筛选
    showOffline: false,  // 下线筛选
    isMonitoring: false, // 实时监测状态
    intervalSec: initialPrefs.intervalSec, // 轮询间隔秒数
    round: 0,            // 轮次
    searchQuery: '',
    activeHost: null,
    timeoutMs: 300,
  })

  watch(
    () => ({
      prefix: scanState.prefix,
      viewMode: scanState.viewMode,
      intervalSec: scanState.intervalSec,
    }),
    (prefs) => {
      saveLanIpScanPrefs(prefs)
    }
  )

  let pollTimer = null
  let pollToken = 0
  let activePollResume = null
  const changedTimers = new Map()
  const visibilityGate = createVisibilityGate()

  // 标签失活时暂停进度轮询，切回本工具标签后立即补拉一次
  if (isActive) {
    watch(isActive, (active) => {
      if (active && activePollResume) {
        const resume = activePollResume
        activePollResume = null
        resume()
      }
    })
  }

  // 初始化 1~254 网格节点
  const items = ref(
    Array.from({ length: 254 }, (_, i) => ({
      host: i + 1,
      ip: `${initialPrefix}.${i + 1}`,
      status: 'unscanned', // 'unscanned' | 'online' | 'offline'
      rttMs: -1,
      mac: '',
      changed: false,
    }))
  )

  // 统计数量
  const totalOnline = computed(() => items.value.filter(i => i.status === 'online').length)
  const totalOffline = computed(() => items.value.filter(i => i.status === 'offline').length)
  const totalUnscanned = computed(() => items.value.filter(i => i.status === 'unscanned').length)
  const scannedCount = computed(() => 254 - totalUnscanned.value)

  // 基准监测模式
  const isBaseline = computed(() => (!scanState.showOnline && !scanState.showOffline) || (scanState.showOnline && scanState.showOffline))

  function resetBaseline() {
    scanState.showOnline = false
    scanState.showOffline = false
  }

  function isItemVisible(item) {
    if (isBaseline.value) return true
    if (scanState.showOnline && !scanState.showOffline) return item.status === 'online'
    if (!scanState.showOnline && scanState.showOffline) return item.status === 'offline'
    return true
  }

  const filteredItems = computed(() => {
    return items.value.filter(item => {
      if (!isItemVisible(item)) return false
      if (scanState.searchQuery.trim()) {
        const q = scanState.searchQuery.trim().toLowerCase()
        const matchIp = item.ip.toLowerCase().includes(q)
        const matchMac = item.mac.toLowerCase().includes(q)
        const matchHost = String(item.host) === q
        return matchIp || matchMac || matchHost
      }
      return true
    })
  })

  function updateGridPrefix(newPrefix) {
    const cleanPrefix = newPrefix.replace(/\.+$/, '').trim()
    scanState.prefix = cleanPrefix
    items.value = Array.from({ length: 254 }, (_, i) => ({
      host: i + 1,
      ip: `${cleanPrefix}.${i + 1}`,
      status: 'unscanned',
      rttMs: -1,
      mac: '',
      changed: false,
    }))
    scanState.round = 0
  }

  function clearPoll() {
    visibilityGate.dispose()
    pollToken += 1
    activePollResume = null
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    for (const timer of changedTimers.values()) {
      clearTimeout(timer)
    }
    changedTimers.clear()
  }

  async function startSingleScan() {
    if (scanState.isScanning || runner.running || scanState.isMonitoring) return
    await runScanTask(false)
  }

  async function toggleRealtimeMonitor() {
    if (scanState.isMonitoring) {
      await stopScan()
    } else {
      if (scanState.isScanning || runner.running) return
      scanState.isMonitoring = true
      await runScanTask(true)
    }
  }

  async function runScanTask(isContinuous) {
    const cleanPrefix = scanState.prefix.replace(/\.+$/, '').trim()
    if (!cleanPrefix) {
      scanState.isScanning = false
      scanState.isMonitoring = false
      runner.running = false
      runner.status = 'error'
      runner.statusText = '请输入有效的网段前缀'
      return
    }

    clearPoll()

    if (totalUnscanned.value === 254) {
      updateGridPrefix(cleanPrefix)
    }

    if (!isContinuous) {
      scanState.isScanning = true
    }
    runner.running = true
    runner.status = 'running'
    runner.statusText = isContinuous ? '正在开启实时持续监测...' : '正在进行单次极速扫描...'

    const token = ++pollToken
    const startRes = await silentRun({
      action: 'start-scan',
      prefix: cleanPrefix,
      timeoutMs: Number(scanState.timeoutMs) || 300,
      intervalMs: Math.max(100, Math.round((Number(scanState.intervalSec) || 5) * 1000)),
      continuous: isContinuous,
    })

    if (!startRes) {
      scanState.isScanning = false
      scanState.isMonitoring = false
      runner.running = false
      return
    }

    // 启动请求返回前若已停止扫描/组件卸载/被新任务取代，则不再建立轮询；
    // 若当前没有新的扫描任务在运行，顺带确保后端扫描已停止，避免后台空转。
    if (token !== pollToken) {
      if (!runner.running && !scanState.isMonitoring) {
        silentRun({ action: 'stop-scan' }).catch(() => {})
      }
      return
    }

    const scheduleNext = () => {
      if (token !== pollToken) return
      if (isPageHidden()) {
        // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
        visibilityGate.pause(() => {
          if (token !== pollToken) return
          pollOnce()
        })
        return
      }
      if (isActive && !isActive.value) {
        // 工具标签失活时暂停进度轮询，切回后由 isActive 监听立即补拉
        activePollResume = () => {
          activePollResume = null
          if (token !== pollToken) return
          pollOnce()
        }
        return
      }
      activePollResume = null
      visibilityGate.dispose()
      pollTimer = setTimeout(pollOnce, 60)
    }

    const pollOnce = async () => {
      if (token !== pollToken) return
      if (isPageHidden()) {
        scheduleNext()
        return
      }
      try {
        const raw = await RunTool('lan-ip-scan', JSON.stringify({ action: 'get-progress' }))
        if (token !== pollToken) return
        if (raw && Array.isArray(raw.items)) {
          const currentList = items.value
          scanState.round = raw.round || 0

          // 增量 Diff：只刷新变动节点并动画高亮
          raw.items.forEach((newItem, idx) => {
            const oldItem = currentList[idx]
            if (!oldItem) return

            if (oldItem.status !== newItem.status) {
              if (oldItem.status !== 'unscanned') {
                oldItem.changed = true
                const prevTimer = changedTimers.get(idx)
                if (prevTimer) clearTimeout(prevTimer)
                changedTimers.set(idx, setTimeout(() => {
                  oldItem.changed = false
                  changedTimers.delete(idx)
                }, 2500))
              }
              oldItem.status = newItem.status
              oldItem.rttMs = newItem.rttMs
              oldItem.mac = newItem.mac || oldItem.mac
            } else {
              oldItem.rttMs = newItem.rttMs
              if (newItem.mac) oldItem.mac = newItem.mac
            }
          })

          if (raw.scanning) {
            if (!scanState.isMonitoring) {
              scanState.isScanning = true
            }
            runner.running = true
            runner.status = 'running'
            if (scanState.isMonitoring) {
              runner.statusText = `实时监测中 (第 ${raw.round || 1} 轮) · 上线 ${raw.totalOnline}，下线 ${raw.totalOffline}`
            } else {
              runner.statusText = `扫描中 (${raw.scannedCount}/254) · 上线 ${raw.totalOnline}，下线 ${raw.totalOffline}`
            }
            scheduleNext()
          } else {
            clearPoll()
            scanState.isScanning = false
            runner.running = false
            runner.status = 'ok'
            runner.statusText = `扫描完成：上线 ${raw.totalOnline} 个，下线 ${raw.totalOffline} 个`
          }
        } else {
          scheduleNext()
        }
      } catch (e) {
        if (token !== pollToken) return
        clearPoll()
        scanState.isScanning = false
        runner.running = false
        scanState.isMonitoring = false
        runner.status = 'error'
        runner.statusText = String(e?.message || e)
      }
    }

    scheduleNext()
  }

  async function stopScan() {
    clearPoll()
    await silentRun({ action: 'stop-scan' })
    scanState.isScanning = false
    runner.running = false
    scanState.isMonitoring = false
    runner.status = 'idle'
    runner.statusText = `已停止监测 (已完成 ${scanState.round || 1} 轮监测)`
  }

  async function exportData() {
    try {
      const csvContent = await RunTool('lan-ip-scan', JSON.stringify({
        action: 'export',
        prefix: scanState.prefix,
        items: items.value,
      }))

      if (!csvContent) {
        showToast('暂无可导出的扫描数据', 'warning')
        return
      }

      const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8;' })
      const link = document.createElement('a')
      link.href = URL.createObjectURL(blob)
      link.download = `LAN_IP_Scan_${scanState.prefix}_${Date.now()}.csv`
      link.click()
      URL.revokeObjectURL(link.href)
      showToast('扫描结果 CSV 已导出', 'success')
    } catch (e) {
      const msg = e?.message || String(e)
      runner.status = 'error'
      runner.statusText = `导出失败: ${msg}`
      showToast(`导出 CSV 失败: ${msg}`, 'error')
    }
  }

  // 右键菜单状态
  const contextMenu = reactive({
    visible: false,
    x: 0,
    y: 0,
    item: null,
  })

  function onGridRightClick(event, item) {
    event.preventDefault()
    contextMenu.item = item

    const mouseX = event.clientX
    const mouseY = event.clientY
    const winWidth = window.innerWidth
    const winHeight = window.innerHeight

    contextMenu.x = mouseX + 200 > winWidth ? winWidth - 210 : mouseX
    contextMenu.y = mouseY + 360 > winHeight ? winHeight - 365 : mouseY
    contextMenu.visible = true
  }

  function closeContextMenu() {
    contextMenu.visible = false
  }

  async function execCmd(cmdType) {
    if (!contextMenu.item || !contextMenu.item.ip) return
    const ip = contextMenu.item.ip
    closeContextMenu()

    if (cmdType === 'portscan') {
      if (typeof onOpenPortScan === 'function') {
        onOpenPortScan(ip)
      }
      return
    }

    try {
      await RunTool('lan-ip-scan', JSON.stringify({
        action: 'exec-cmd',
        cmdType: cmdType,
        targetIp: ip,
      }))
    } catch (e) {
      runner.statusText = `执行失败: ${e.message || e}`
    }
  }

  function inspectHost(item) {
    scanState.activeHost = item
  }

  return {
    scanState,
    items,
    totalOnline,
    totalOffline,
    totalUnscanned,
    scannedCount,
    isBaseline,
    filteredItems,
    isItemVisible,
    resetBaseline,
    updateGridPrefix,
    startSingleScan,
    toggleRealtimeMonitor,
    stopScan,
    exportData,
    clearPoll,
    // 上下文菜单与详情
    contextMenu,
    onGridRightClick,
    closeContextMenu,
    execCmd,
    inspectHost,
  }
}
