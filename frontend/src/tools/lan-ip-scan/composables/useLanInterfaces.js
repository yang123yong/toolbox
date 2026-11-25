// useLanInterfaces.js: 局域网网卡接口发现、物理网卡智能识别与网段前缀提取
import { reactive } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'

export function useLanInterfaces({ initialPrefix = '', onPrefixChange }) {
  const ifaceState = reactive({
    interfaces: [],
    selectedIface: '',
    prefix: initialPrefix || '192.168.11',
  })

  // 获取本机网卡
  async function loadInterfaces() {
    try {
      const raw = await RunTool('lan-ip-scan', JSON.stringify({ action: 'get-interfaces' }))
      if (Array.isArray(raw) && raw.length > 0) {
        ifaceState.interfaces = raw
        const matchedSaved = initialPrefix ? raw.find(i => i.prefix === initialPrefix) : null
        const physical = raw.find(i => !i.virtual)
        const defaultIface = matchedSaved || physical || raw[0]
        ifaceState.selectedIface = defaultIface.name

        if (!initialPrefix) {
          ifaceState.prefix = defaultIface.prefix || '192.168.1'
          if (typeof onPrefixChange === 'function') {
            onPrefixChange(ifaceState.prefix)
          }
        }
      }
    } catch (e) {
      console.warn('获取网卡接口列表失败:', e)
    }
  }

  // 选择网卡变更
  function onIfaceChange() {
    const found = ifaceState.interfaces.find(i => i.name === ifaceState.selectedIface)
    if (found && found.prefix) {
      ifaceState.prefix = found.prefix
      if (typeof onPrefixChange === 'function') {
        onPrefixChange(found.prefix)
      }
    }
  }

  return {
    ifaceState,
    loadInterfaces,
    onIfaceChange,
  }
}
