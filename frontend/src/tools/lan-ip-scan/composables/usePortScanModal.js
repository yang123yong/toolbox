// usePortScanModal.js: 端口扫描弹窗多模式调度、后台轮询进度与终端日志流式输出
import { onUnmounted, reactive, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { loadLanIpScanPrefs, saveLanIpScanPrefs } from '../utils/lanIpScanPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function usePortScanModal({ defaultPrefix }) {
  const initialPrefs = loadLanIpScanPrefs()

  const portScanModal = reactive({
    visible: false,
    targetIp: '192.168.11.1',
    singleStartPort: initialPrefs.singleStartPort,
    singleEndPort: initialPrefs.singleEndPort,
    singlePortsList: initialPrefs.singlePortsList,
    tcpTimeoutMs: initialPrefs.tcpTimeoutMs,
    rangeSubnet: '192.168.11.',
    rangeStart: 1,
    rangeEnd: 254,
    rangePorts: initialPrefs.rangePorts,
    ip1: 192,
    ip2: 168,
    ip3: 11,
    ip4: 1,
    cidrPrefix: 24,
    resultsText: '',
    isScanning: false,
    activeMode: '',
  })

  watch(
    () => ({
      singleStartPort: portScanModal.singleStartPort,
      singleEndPort: portScanModal.singleEndPort,
      singlePortsList: portScanModal.singlePortsList,
      tcpTimeoutMs: portScanModal.tcpTimeoutMs,
      rangePorts: portScanModal.rangePorts,
    }),
    (prefs) => {
      saveLanIpScanPrefs(prefs)
    }
  )

  let portScanPollTimer = null
  let portScanPollToken = 0
  const visibilityGate = createVisibilityGate()

  function openPortScanModal(ip) {
    const target = ip || (defaultPrefix.value ? defaultPrefix.value + '.1' : '192.168.11.1')
    portScanModal.targetIp = target

    const parts = target.split('.').map(n => parseInt(n, 10))
    if (parts.length === 4 && !parts.some(isNaN)) {
      portScanModal.ip1 = parts[0]
      portScanModal.ip2 = parts[1]
      portScanModal.ip3 = parts[2]
      portScanModal.ip4 = parts[3]
      portScanModal.rangeSubnet = `${parts[0]}.${parts[1]}.${parts[2]}.`
    }

    portScanModal.visible = true
  }

  function closePortScanModal() {
    clearPortScanPoll()
    if (portScanModal.isScanning) {
      stopPortScan()
    }
    portScanModal.visible = false
  }

  function clearPortScanPoll() {
    portScanPollToken += 1
    visibilityGate.dispose()
    if (portScanPollTimer) {
      clearTimeout(portScanPollTimer)
      portScanPollTimer = null
    }
  }

  async function startPortScan(mode) {
    clearPortScanPoll()
    const token = ++portScanPollToken
    portScanModal.isScanning = true
    portScanModal.activeMode = mode
    portScanModal.resultsText = `[${new Date().toLocaleTimeString()}] 开始端口扫描...\n`

    const payload = {
      action: 'port-scan',
      mode: mode,
      timeoutMs: Number(portScanModal.tcpTimeoutMs) || 50,
    }

    if (mode === 'single-range') {
      payload.targetIp = portScanModal.targetIp
      payload.startPort = Number(portScanModal.singleStartPort) || 1
      payload.endPort = Number(portScanModal.singleEndPort) || 65535
    } else if (mode === 'single-list') {
      payload.targetIp = portScanModal.targetIp
      payload.portListStr = portScanModal.singlePortsList
    } else if (mode === 'subnet-list') {
      payload.subnet = portScanModal.rangeSubnet
      payload.startHost = Number(portScanModal.rangeStart) || 1
      payload.endHost = Number(portScanModal.rangeEnd) || 254
      payload.portListStr = portScanModal.rangePorts
    } else if (mode === 'cidr-list') {
      payload.mode = 'cidr'
      payload.ip1 = portScanModal.ip1
      payload.ip2 = portScanModal.ip2
      payload.ip3 = portScanModal.ip3
      payload.ip4 = portScanModal.ip4
      payload.cidr = portScanModal.cidrPrefix
      payload.portListStr = portScanModal.rangePorts
    }

    try {
      await RunTool('lan-ip-scan', JSON.stringify(payload))
      // 启动请求返回前若已关闭弹窗/停止扫描/组件卸载，则不再建立轮询
      if (token !== portScanPollToken) return

      const scheduleNext = () => {
        if (token !== portScanPollToken) return
        if (isPageHidden()) {
          // 窗口最小化/切后台时暂停 100ms 轮询，恢复可见后立即补拉并继续轮询
          visibilityGate.pause(() => {
            if (token !== portScanPollToken) return
            pollOnce()
          })
          return
        }
        visibilityGate.dispose()
        portScanPollTimer = setTimeout(pollOnce, 100)
      }

      const pollOnce = async () => {
        if (token !== portScanPollToken) return
        if (isPageHidden()) {
          scheduleNext()
          return
        }
        try {
          const res = await RunTool('lan-ip-scan', JSON.stringify({ action: 'get-port-progress' }))
          if (token !== portScanPollToken) return
          if (res) {
            if (Array.isArray(res.logs)) {
              portScanModal.resultsText = res.logs.join('\n')
              const textarea = document.getElementById('port-scan-textarea')
              if (textarea) {
                textarea.scrollTop = textarea.scrollHeight
              }
            }
            if (res.scanning) {
              scheduleNext()
            } else {
              clearPortScanPoll()
              portScanModal.isScanning = false
            }
          } else {
            scheduleNext()
          }
        } catch {
          if (token !== portScanPollToken) return
          clearPortScanPoll()
          portScanModal.isScanning = false
        }
      }

      scheduleNext()
    } catch (e) {
      portScanModal.isScanning = false
      portScanModal.resultsText += `启动失败: ${e.message || e}\n`
    }
  }

  async function stopPortScan() {
    clearPortScanPoll()
    try {
      await RunTool('lan-ip-scan', JSON.stringify({ action: 'stop-port-scan' }))
    } catch (e) {}
    portScanModal.isScanning = false
    portScanModal.resultsText += `[${new Date().toLocaleTimeString()}] 已停止扫描。\n`
  }

  onUnmounted(() => {
    clearPortScanPoll()
  })

  return {
    portScanModal,
    openPortScanModal,
    closePortScanModal,
    startPortScan,
    stopPortScan,
    clearPortScanPoll,
  }
}
