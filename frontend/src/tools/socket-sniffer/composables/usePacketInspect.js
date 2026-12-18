// 抓包封包树状结构深度解析与十六进制转储查看 Composable
import { ref, shallowRef, computed, nextTick, onUnmounted, watch } from 'vue'
import { loadSocketSnifferPrefs, saveSocketSnifferPrefs } from '../utils/socketSnifferPrefs.js'

export function usePacketInspect({ copy, tableBodyRef, showToast, silentRun }) {
  const initialPrefs = loadSocketSnifferPrefs()
  const packets = shallowRef([])
  const selectedIndex = ref(-1)
  // 当前选中数据包的完整详情（协议树/HexDump/原始字节），按需从后端拉取，使用 shallowRef 避免大对象深层代理开销
  const currentPacketDetail = shallowRef(null)
  let detailToken = 0
  const autoScroll = ref(initialPrefs.autoScroll)
  const searchKeyword = ref('')
  const copySuccessMsg = ref('')

  // 视图显示开关
  const showBinaryData = ref(initialPrefs.showBinaryData)
  const showTextData = ref(initialPrefs.showTextData)

  // 协议树与高亮联动
  const expandedNodes = ref(new Set())
  const selectedNodeKey = ref('')
  const highlightRange = ref({ start: -1, end: -1 })

  // Payload 展示与复制
  const payloadViewFormat = ref(initialPrefs.payloadViewFormat)
  const copyDataSuccess = ref(false)
  let copyDataTimer = null
  let copySummaryTimer = null

  watch(
    [autoScroll, showBinaryData, showTextData, payloadViewFormat],
    ([scroll, bin, txt, fmt]) => {
      saveSocketSnifferPrefs({
        autoScroll: scroll,
        showBinaryData: bin,
        showTextData: txt,
        payloadViewFormat: fmt,
      })
    }
  )

  onUnmounted(() => {
    detailToken++
    if (copyDataTimer) {
      clearTimeout(copyDataTimer)
      copyDataTimer = null
    }
    if (copySummaryTimer) {
      clearTimeout(copySummaryTimer)
      copySummaryTimer = null
    }
  })

  // 过滤后的数据包列表 (快速搜索过滤)
  const filteredPackets = computed(() => {
    const kw = searchKeyword.value.trim().toLowerCase()
    let list = packets.value
    if (kw) {
      list = list.filter(p => {
        return p.srcIP?.includes(kw) ||
          p.dstIP?.includes(kw) ||
          String(p.srcPort).includes(kw) ||
          String(p.dstPort).includes(kw) ||
          p.protoType?.toLowerCase().includes(kw) ||
          p.flags?.toLowerCase().includes(kw) ||
          p.summary?.toLowerCase().includes(kw)
      })
    }
    // 限制 DOM 渲染节点数，只渲染最近 500 条数据包
    if (list.length > 500) {
      return list.slice(-500)
    }
    return list
  })

  // 当前选中的数据包：优先使用按需拉取的完整详情，未返回前先用列表摘要兜底
  const currentPacket = computed(() => {
    if (selectedIndex.value < 0 || packets.value.length === 0) return null
    if (currentPacketDetail.value && currentPacketDetail.value.index === selectedIndex.value) {
      return currentPacketDetail.value
    }
    return packets.value.find(p => p.index === selectedIndex.value) || null
  })

  // 将 Base64 还原为原始字节数组
  function getRawBytes(rawB64) {
    if (!rawB64) return []
    try {
      const binStr = atob(rawB64)
      const len = binStr.length
      const arr = new Uint8Array(len)
      for (let i = 0; i < len; i++) {
        arr[i] = binStr.charCodeAt(i)
      }
      return arr
    } catch (e) {
      return []
    }
  }

  // 动态计算十六进制与文本对照行 (支持区间高亮联动)
  const hexDumpRows = computed(() => {
    if (!currentPacket.value || !currentPacket.value.rawBytesB64) return []
    const bytes = getRawBytes(currentPacket.value.rawBytesB64)
    const rows = []
    const hlStart = highlightRange.value.start
    const hlEnd = highlightRange.value.end

    for (let offset = 0; offset < bytes.length; offset += 16) {
      const hexItems = []
      const asciiItems = []

      for (let j = 0; j < 16; j++) {
        const byteIdx = offset + j
        if (byteIdx < bytes.length) {
          const b = bytes[byteIdx]
          const isHl = hlStart >= 0 && hlEnd > hlStart && byteIdx >= hlStart && byteIdx < hlEnd
          const hexStr = b.toString(16).toUpperCase().padStart(2, '0')
          const charStr = (b >= 32 && b <= 126) ? String.fromCharCode(b) : '.'

          hexItems.push({
            byteIdx,
            hex: hexStr,
            isHighlighted: isHl,
            exists: true,
          })
          asciiItems.push({
            byteIdx,
            char: charStr,
            isHighlighted: isHl,
            exists: true,
          })
        } else {
          hexItems.push({
            byteIdx,
            hex: '  ',
            isHighlighted: false,
            exists: false,
          })
          asciiItems.push({
            byteIdx,
            char: ' ',
            isHighlighted: false,
            exists: false,
          })
        }
      }

      rows.push({
        offsetStr: offset.toString(16).toUpperCase().padStart(4, '0'),
        hexItems,
        asciiItems,
      })
    }

    return rows
  })

  const payloadDisplayContent = computed(() => {
    if (!currentPacket.value || currentPacket.value.payloadLen <= 0) return ''
    if (payloadViewFormat.value === 'hex') {
      return currentPacket.value.payloadHex || ''
    }
    return currentPacket.value.payloadText || ''
  })

  function copyPayloadData() {
    if (!payloadDisplayContent.value) return
    copy(payloadDisplayContent.value)
    copyDataSuccess.value = true
    if (copyDataTimer) clearTimeout(copyDataTimer)
    copyDataTimer = setTimeout(() => {
      copyDataSuccess.value = false
      copyDataTimer = null
    }, 2000)
  }

  function cleanLabel(label) {
    if (!label) return ''
    return label.replace(/^\[[-+]\]\s*/, '')
  }

  // 默认协议结构只展开 Data 节点，并高亮右侧 Data 字节
  function applyDefaultTreeSelection(pkt) {
    const dataNode = pkt?.tree?.find(n => n.label && n.label.includes('Data'))
    if (dataNode && dataNode.start >= 0 && dataNode.end > dataNode.start) {
      expandedNodes.value = new Set([dataNode.label])
      selectedNodeKey.value = dataNode.label
      highlightRange.value = { start: dataNode.start, end: dataNode.end }
    } else {
      expandedNodes.value = new Set()
      selectedNodeKey.value = ''
      highlightRange.value = { start: -1, end: -1 }
    }
  }

  async function loadPacketDetail(index) {
    const token = ++detailToken
    currentPacketDetail.value = null
    if (typeof silentRun !== 'function') return
    try {
      const detail = await silentRun({ action: 'packet-detail', index })
      if (token !== detailToken || selectedIndex.value !== index) return
      if (!detail || detail.index !== index) return
      currentPacketDetail.value = detail
      applyDefaultTreeSelection(detail)
    } catch (e) {
      // 详情拉取失败时保留列表摘要展示
    }
  }

  function selectPacket(index) {
    selectedIndex.value = index
    const pkt = packets.value.find(p => p.index === index) || null
    if (!pkt) return
    loadPacketDetail(index)
  }

  function scrollToBottom() {
    if (tableBodyRef && tableBodyRef.value) {
      tableBodyRef.value.scrollTop = tableBodyRef.value.scrollHeight
    }
  }

  async function setPackets(newPackets) {
    const prevLen = packets.value.length
    packets.value = Array.isArray(newPackets) ? newPackets : []

    if (packets.value.length === 0) {
      selectedIndex.value = -1
      currentPacketDetail.value = null
      detailToken++
      selectedNodeKey.value = ''
      highlightRange.value = { start: -1, end: -1 }
    } else if (
      selectedIndex.value === -1 ||
      !packets.value.some(p => p.index === selectedIndex.value)
    ) {
      selectPacket(packets.value[0].index)
    }

    if (autoScroll.value && packets.value.length > prevLen) {
      await nextTick()
      scrollToBottom()
    }
  }

  function clearPackets() {
    packets.value = []
    selectedIndex.value = -1
    currentPacketDetail.value = null
    detailToken++
    selectedNodeKey.value = ''
    highlightRange.value = { start: -1, end: -1 }
  }

  function prevPacket() {
    if (filteredPackets.value.length === 0) return
    const curIdx = filteredPackets.value.findIndex(p => p.index === selectedIndex.value)
    if (curIdx > 0) {
      selectPacket(filteredPackets.value[curIdx - 1].index)
    }
  }

  function nextPacket() {
    if (filteredPackets.value.length === 0) return
    const curIdx = filteredPackets.value.findIndex(p => p.index === selectedIndex.value)
    if (curIdx >= 0 && curIdx < filteredPackets.value.length - 1) {
      selectPacket(filteredPackets.value[curIdx + 1].index)
    }
  }

  function expandAllTree() {
    if (!currentPacket.value?.tree) return
    const set = new Set()
    function collect(nodes) {
      for (const n of nodes) {
        set.add(n.label)
        if (n.children) collect(n.children)
      }
    }
    collect(currentPacket.value.tree)
    expandedNodes.value = set
  }

  function collapseAllTree() {
    expandedNodes.value = new Set()
  }

  function toggleTreeNode(label) {
    const next = new Set(expandedNodes.value)
    if (next.has(label)) {
      next.delete(label)
    } else {
      next.add(label)
    }
    expandedNodes.value = next
  }

  function onTreeNodeClick(node) {
    selectedNodeKey.value = node.label
    if (node.start >= 0 && node.end > node.start) {
      highlightRange.value = { start: node.start, end: node.end }
    } else {
      highlightRange.value = { start: -1, end: -1 }
    }
  }

  function onByteClick(byteIdx) {
    if (byteIdx < 0) return
    highlightRange.value = { start: byteIdx, end: byteIdx + 1 }
  }

  function copySelectedSummary() {
    if (!currentPacket.value) return
    copy(currentPacket.value.summary)
    copySuccessMsg.value = '会话已复制'
    if (copySummaryTimer) clearTimeout(copySummaryTimer)
    copySummaryTimer = setTimeout(() => {
      copySuccessMsg.value = ''
      copySummaryTimer = null
    }, 2000)
  }

  async function handleExport() {
    if (packets.value.length === 0) return
    let fullPackets = packets.value
    // 列表状态仅含摘要，导出时按需向后端拉取完整报文详情
    if (typeof silentRun === 'function') {
      try {
        const exported = await silentRun({ action: 'export-packets' })
        if (Array.isArray(exported)) fullPackets = exported
      } catch (e) {
        // 后端导出失败时退回导出当前列表
      }
    }
    const data = JSON.stringify(fullPackets, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `packets_${Date.now()}.json`
    a.click()
    URL.revokeObjectURL(url)
    if (typeof showToast === 'function') {
      showToast(`已导出 ${fullPackets.length} 条抓包记录 (JSON)`, 'success')
    }
  }

  return {
    packets,
    selectedIndex,
    autoScroll,
    searchKeyword,
    copySuccessMsg,
    showBinaryData,
    showTextData,
    expandedNodes,
    selectedNodeKey,
    highlightRange,
    payloadViewFormat,
    copyDataSuccess,
    filteredPackets,
    currentPacket,
    hexDumpRows,
    payloadDisplayContent,
    copyPayloadData,
    cleanLabel,
    selectPacket,
    setPackets,
    clearPackets,
    prevPacket,
    nextPacket,
    expandAllTree,
    collapseAllTree,
    toggleTreeNode,
    onTreeNodeClick,
    onByteClick,
    copySelectedSummary,
    handleExport,
  }
}
