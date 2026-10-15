// usePortScanModal.js: 端口扫描弹窗多模式调度、后台轮询进度与终端日志流式输出
import { reactive } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'

export function usePortScanModal({ defaultPrefix, onCopy }) {
  const portScanModal = reactive({
    visible: false,
    targetIp: '192.168.11.1',
    singleStartPort: 1,
    singleEndPort: 65535,
    singlePortsList: '80, 443',
    tcpTimeoutMs: 50,
    rangeSubnet: '192.168.11.',
    rangeStart: 1,
    rangeEnd: 254,
    rangePorts: '25, 80, 443',
    ip1: 192,
    ip2: 168,
    ip3: 11,
    ip4: 1,
    cidrPrefix: 24,
    resultsText: '',
    isScanning: false,
    activeMode: '',
  })

  let portScanPollTimer = null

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
    stopPortScan()
    portScanModal.visible = false
  }

  function clearPortScanPoll() {
    if (portScanPollTimer) {
      clearInterval(portScanPollTimer)
      portScanPollTimer = null
    }
  }

  async function startPortScan(mode) {
    clearPortScanPoll()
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

      portScanPollTimer = setInterval(async () => {
        try {
          const res = await RunTool('lan-ip-scan', JSON.stringify({ action: 'get-port-progress' }))
          if (res) {
            if (Array.isArray(res.logs)) {
              portScanModal.resultsText = res.logs.join('\n')
              const textarea = document.getElementById('port-scan-textarea')
              if (textarea) {
                textarea.scrollTop = textarea.scrollHeight
              }
            }
            if (!res.scanning) {
              clearPortScanPoll()
              portScanModal.isScanning = false
            }
          }
        } catch (e) {
          clearPortScanPoll()
          portScanModal.isScanning = false
        }
      }, 100)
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

  return {
    portScanModal,
    openPortScanModal,
    closePortScanModal,
    startPortScan,
    stopPortScan,
    clearPortScanPoll,
  }
}
