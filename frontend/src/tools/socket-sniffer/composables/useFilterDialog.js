// 抓包过滤规则编辑、导入导出与校验逻辑 Composable
import { ref, reactive, computed, watch } from 'vue'
import {
  createDefaultFilter,
  createEmptySlot,
  loadSocketSnifferPrefs,
  normalizeSnifferFilter,
  saveSocketSnifferPrefs,
} from '../utils/socketSnifferPrefs.js'

export function useFilterDialog({ silentRun, showToast }) {
  const showFilterDialog = ref(false)
  const filterActiveTab = ref('datablock')

  const initialFilter = loadSocketSnifferPrefs().filter
  const filterDraft = reactive({
    portFilter: initialFilter.portFilter,
    dataBlockFilter: initialFilter.dataBlockFilter,
  })

  function persistFilterDraft() {
    saveSocketSnifferPrefs({
      filter: JSON.parse(JSON.stringify(filterDraft)),
    })
  }

  watch(filterDraft, persistFilterDraft, { deep: true })

  const portInput = reactive({
    start: 80,
    end: 8080,
    isRange: false,
  })

  const commonPorts = [
    { port: 80, desc: 'HTTP 超文本传输' },
    { port: 443, desc: 'HTTPS 安全传输' },
    { port: 21, desc: 'FTP 文件传输' },
    { port: 22, desc: 'SSH 安全远程登录' },
    { port: 23, desc: 'Telnet 远程终端' },
    { port: 25, desc: 'SMTP 邮件发送' },
    { port: 53, desc: 'DNS 域名解析' },
    { port: 110, desc: 'POP3 邮件接收' },
    { port: 143, desc: 'IMAP 邮件访问' },
    { port: 502, desc: 'Modbus 工业总线' },
    { port: 1883, desc: 'MQTT 物联网通信' },
    { port: 3306, desc: 'MySQL 数据库服务' },
    { port: 6379, desc: 'Redis 缓存数据库' },
    { port: 8080, desc: 'HTTP 备用/调试服务' },
    { port: 8443, desc: 'HTTPS 备用服务' },
  ]

  const selectedPortRuleId = ref('')

  // 计算生效的过滤规则数徽标
  const activeFilterCount = computed(() => {
    let count = 0
    if (filterDraft.portFilter.enabled && filterDraft.portFilter.rules.length > 0) {
      count += filterDraft.portFilter.rules.length
    }
    if (filterDraft.dataBlockFilter.enabled) {
      const activeSlots = filterDraft.dataBlockFilter.items.filter(
        it => (it.length > 0) || (it.hexData && it.hexData.trim().length > 0) || (it.textData && it.textData.trim().length > 0)
      )
      count += activeSlots.length
    }
    return count
  })

  function openFilterDialog(tab = 'port') {
    filterActiveTab.value = tab
    showFilterDialog.value = true
  }

  function addPortRule() {
    const start = parseInt(portInput.start, 10)
    if (isNaN(start) || start < 1 || start > 65535) return

    let end = start
    let label = String(start)

    if (portInput.isRange) {
      const endVal = parseInt(portInput.end, 10)
      if (!isNaN(endVal) && endVal >= start && endVal <= 65535) {
        end = endVal
        label = `${start}-${end}`
      }
    }

    const id = 'p_' + Date.now() + '_' + Math.random().toString(36).substring(2, 6)
    filterDraft.portFilter.rules.push({
      id,
      start,
      end,
      isRange: portInput.isRange && end > start,
      label,
    })
    filterDraft.portFilter.enabled = true
  }

  function deleteSelectedPortRule() {
    if (!selectedPortRuleId.value) return
    filterDraft.portFilter.rules = filterDraft.portFilter.rules.filter(r => r.id !== selectedPortRuleId.value)
    selectedPortRuleId.value = ''
  }

  function clearAllPortRules() {
    filterDraft.portFilter.rules = []
    selectedPortRuleId.value = ''
  }

  function applyCommonPort(p) {
    portInput.start = p.port
    portInput.end = p.port
    portInput.isRange = false
    addPortRule()
  }

  function onSlotOffsetChange(slot) {
    const str = String(slot.offsetHex || '').trim().toLowerCase()
    if (str.startsWith('0x')) {
      const val = parseInt(str.substring(2), 16)
      slot.offset = isNaN(val) || val < 0 ? 0 : val
    } else {
      const val = parseInt(str, 10)
      slot.offset = isNaN(val) || val < 0 ? 0 : val
    }
  }

  function onSlotHexInput(slot, e) {
    const val = e ? e.target.value : String(slot.hexData || '')
    const cleanHex = val.replace(/[^0-9a-fA-F]/g, '')
    if (!cleanHex) {
      slot.hexData = ''
      slot.textData = ''
      slot.length = 0
      return
    }

    const byteHexList = []
    for (let i = 0; i < cleanHex.length; i += 2) {
      byteHexList.push(cleanHex.substring(i, i + 2))
    }

    const hexLines = []
    const textLines = []
    for (let i = 0; i < byteHexList.length; i += 8) {
      const chunk = byteHexList.slice(i, i + 8)
      hexLines.push(chunk.join(' '))

      let tChunk = ''
      for (const bStr of chunk) {
        if (bStr.length === 2) {
          const code = parseInt(bStr, 16)
          tChunk += (code >= 32 && code <= 126) ? String.fromCharCode(code) : '.'
        } else {
          tChunk += '.'
        }
      }
      textLines.push(tChunk)
    }

    slot.hexData = hexLines.join('\n')
    slot.textData = textLines.join('\n')
    slot.length = Math.floor(cleanHex.length / 2)
  }

  function onSlotTextInput(slot, e) {
    const val = e ? e.target.value : String(slot.textData || '')
    const rawChars = val.replace(/[\r\n]/g, '')
    if (!rawChars) {
      slot.textData = ''
      slot.hexData = ''
      slot.length = 0
      return
    }

    const textLines = []
    const hexLines = []
    for (let i = 0; i < rawChars.length; i += 8) {
      const chunk = rawChars.substring(i, i + 8)
      textLines.push(chunk)

      const byteHexArr = []
      for (let j = 0; j < chunk.length; j++) {
        const code = chunk.charCodeAt(j) & 0xff
        byteHexArr.push(code.toString(16).padStart(2, '0').toLowerCase())
      }
      hexLines.push(byteHexArr.join(' '))
    }

    slot.textData = textLines.join('\n')
    slot.hexData = hexLines.join('\n')
    slot.length = rawChars.length
  }

  function getSlotLineCount(slot) {
    const len = Number(slot.length) || 0
    return Math.max(1, Math.ceil(len / 8))
  }

  function getSlotLineOffsetStr(slot, lineIdx) {
    let baseOffset = 0
    if (slot.offsetHex) {
      const hexClean = String(slot.offsetHex).replace(/^0x/i, '').trim()
      const parsed = parseInt(hexClean, 16)
      if (!isNaN(parsed) && parsed >= 0) {
        baseOffset = parsed
      }
    } else if (typeof slot.offset === 'number' && !isNaN(slot.offset)) {
      baseOffset = slot.offset
    }
    const currentOffset = baseOffset + lineIdx * 8
    return (currentOffset & 0xffff).toString(16).padStart(4, '0').toUpperCase()
  }

  function checkDataBlockEnabled() {
    return filterDraft.dataBlockFilter.items.some(
      it => (it.length > 0) || (it.hexData && it.hexData.trim().length > 0) || (it.textData && it.textData.trim().length > 0)
    )
  }

  function resetAllFilters() {
    const def = createDefaultFilter()
    filterDraft.portFilter = def.portFilter
    filterDraft.dataBlockFilter = {
      ...def.dataBlockFilter,
      items: [createEmptySlot(), createEmptySlot(), createEmptySlot()],
    }
  }

  function handleExportFilter() {
    const config = {
      portFilter: filterDraft.portFilter,
      dataBlockFilter: filterDraft.dataBlockFilter,
    }
    const data = JSON.stringify(config, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `iptool_filter_${Date.now()}.json`
    a.click()
    URL.revokeObjectURL(url)
    if (typeof showToast === 'function') {
      showToast('过滤配置已导出', 'success')
    }
  }

  function handleImportFilter() {
    const input = document.createElement('input')
    input.type = 'file'
    input.accept = '.json'
    input.onchange = (e) => {
      const file = e.target.files?.[0]
      if (!file) return
      const reader = new FileReader()
      reader.onload = (re) => {
        try {
          const parsed = JSON.parse(re.target.result)
          if (!parsed || typeof parsed !== 'object' || (!parsed.portFilter && !parsed.dataBlockFilter)) {
            throw new Error('缺少 portFilter 或 dataBlockFilter 字段')
          }
          const normalized = normalizeSnifferFilter(parsed)
          filterDraft.portFilter = normalized.portFilter
          filterDraft.dataBlockFilter = normalized.dataBlockFilter
          if (typeof showToast === 'function') {
            showToast('过滤配置导入成功', 'success')
          }
        } catch (err) {
          if (typeof showToast === 'function') {
            showToast(`导入过滤配置失败: ${err?.message || 'JSON 格式无效'}`, 'error')
          }
        }
      }
      reader.readAsText(file)
    }
    input.click()
  }

  async function applyFiltersAndClose() {
    filterDraft.portFilter.enabled = filterDraft.portFilter.rules.length > 0
    filterDraft.dataBlockFilter.enabled = checkDataBlockEnabled()

    for (const item of filterDraft.dataBlockFilter.items) {
      onSlotOffsetChange(item)
    }

    const clonedDataBlock = JSON.parse(JSON.stringify(filterDraft.dataBlockFilter))
    for (const item of clonedDataBlock.items) {
      if (item.hexData) {
        item.hexData = item.hexData.replace(/[\r\n]+/g, ' ').replace(/\s+/g, ' ').trim()
      }
      if (item.textData) {
        item.textData = item.textData.replace(/[\r\n]+/g, '')
      }
    }

    try {
      const res = await silentRun({
        action: 'set-filter',
        hasFilter: true,
        filter: {
          portFilter: filterDraft.portFilter,
          dataBlockFilter: clonedDataBlock,
        },
      })
      if (!res) {
        if (typeof showToast === 'function') {
          showToast('应用过滤规则失败', 'error')
        }
        return
      }
      if (typeof showToast === 'function') {
        showToast('过滤规则已应用', 'success')
      }
    } catch (err) {
      if (typeof showToast === 'function') {
        showToast(`应用过滤规则失败: ${err?.message || err}`, 'error')
      }
      return
    }
    showFilterDialog.value = false
  }

  return {
    showFilterDialog,
    filterActiveTab,
    filterDraft,
    portInput,
    commonPorts,
    selectedPortRuleId,
    activeFilterCount,
    openFilterDialog,
    addPortRule,
    deleteSelectedPortRule,
    clearAllPortRules,
    applyCommonPort,
    onSlotOffsetChange,
    onSlotHexInput,
    onSlotTextInput,
    getSlotLineCount,
    getSlotLineOffsetStr,
    checkDataBlockEnabled,
    resetAllFilters,
    handleExportFilter,
    handleImportFilter,
    applyFiltersAndClose,
  }
}
