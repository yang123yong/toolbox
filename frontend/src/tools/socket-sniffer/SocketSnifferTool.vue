<script setup>
import { computed, inject, onMounted, onUnmounted, reactive, ref, watch, nextTick } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { RelaunchAsAdmin } from '@wailsjs/go/main/App'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

defineEmits(['back', 'open-doc'])

const { silentRun } = useToolRunner('socket-sniffer')
const { copy } = useClipboard()
const { theme } = usePreferences()

// 抓包工具外观自动与工具箱全局主题保持联动
const currentTheme = computed(() => theme.value === 'light' ? 'light' : 'dark')

// 运行状态与统计
const status = reactive({
  running: false,
  isAdmin: false,
  selectedNic: '',
  selectedIP: '',
  startTime: '',
  totalPackets: 0,
  totalBytes: 0,
  displayedCount: 0,
  packets: [],
  interfaces: [],
  errorMessage: '',
})

// 选定网卡
const chosenNicIP = ref('')

// 数据包与选择
const packets = ref([])
const selectedIndex = ref(-1)
const autoScroll = ref(true)
const searchKeyword = ref('')
const copySuccessMsg = ref('')

// 视图显示开关 (中栏)
const showBinaryData = ref(true)
const showTextData = ref(true)

// 协议树展开状态、选定节点与字节区间高亮联动
const expandedNodes = ref(new Set())
const selectedNodeKey = ref('')
const highlightRange = ref({ start: -1, end: -1 })

// 过滤弹窗控制
const showFilterDialog = ref(false)
const filterActiveTab = ref('datablock') // 默认直接打开 'datablock' 或 'port'

// 过滤配置 (本地编辑草稿 - 严格契合 IPTool 经典三槽位架构)
const filterDraft = reactive({
  portFilter: {
    enabled: false,
    mode: 'include', // 'include' | 'exclude'
    rules: [],
  },
  dataBlockFilter: {
    enabled: false,
    matchMode: 'specific', // 'specific' (特定位置的数据块匹配) | 'anywhere' (任意位置的数据块匹配)
    items: [
      { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 },
      { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 },
      { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 },
    ],
    op1: 'or', // 'or' (或者) | 'and' (并且)
    op2: 'or', // 'or' (或者) | 'and' (并且)
  },
})

// 端口过滤录入输入框
const portInput = reactive({
  start: 80,
  end: 8080,
  isRange: false,
})

// 常用协议端口速查表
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

// 选中的端口规则 ID (用于删除)
const selectedPortRuleId = ref('')

const tableBodyRef = ref(null)
let pollTimer = null

// 格式化内存/字节大小
function formatBytes(bytes) {
  if (bytes <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
}

// 计算生效的过滤规则数徽标
const activeFilterCount = computed(() => {
  let count = 0
  if (filterDraft.portFilter.enabled && filterDraft.portFilter.rules.length > 0) {
    count += filterDraft.portFilter.rules.length
  }
  if (filterDraft.dataBlockFilter.enabled) {
    const activeSlots = filterDraft.dataBlockFilter.items.filter(it => (it.length > 0) || (it.hexData && it.hexData.trim().length > 0) || (it.textData && it.textData.trim().length > 0))
    count += activeSlots.length
  }
  return count
})

// 过滤后的数据包列表 (前端快速模糊搜索)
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
  // 限制 DOM 渲染节点数，只渲染最近 500 条数据包，避免大吞吐量抓包时界面由于数万个 DOM 节点导致重绘卡死
  if (list.length > 500) {
    return list.slice(-500)
  }
  return list
})

// 当前选中的数据包
const currentPacket = computed(() => {
  if (selectedIndex.value < 0 || packets.value.length === 0) return null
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

// Data (Payload) 展示与复制逻辑
const payloadViewFormat = ref('text') // 默认以文本展示: 'text' | 'hex'
const copyDataSuccess = ref(false)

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
  setTimeout(() => { copyDataSuccess.value = false }, 2000)
}

// 初始化与智能按需轮询 (仅当处于运行状态且为当前活动标签时轮询，避免后台消耗)
const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'socket-sniffer'))

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    if (status.running && isActive.value) {
      fetchStatus()
    } else if (!status.running) {
      stopPolling()
    }
  }, 800)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

watch(isActive, (active) => {
  if (active) {
    fetchStatus()
    if (status.running) {
      startPolling()
    }
  } else {
    stopPolling()
  }
})

onMounted(async () => {
  await fetchStatus()
  if (status.running && isActive.value) {
    startPolling()
  }
})

onUnmounted(() => {
  stopPolling()
})

async function fetchStatus() {
  try {
    const res = await silentRun({ action: 'status' })
    if (!res) return

    status.running = res.running
    status.isAdmin = res.isAdmin
    status.selectedNic = res.selectedNic
    status.selectedIP = res.selectedIP
    status.startTime = res.startTime
    status.totalPackets = res.totalPackets || 0
    status.totalBytes = res.totalBytes || 0
    status.displayedCount = res.displayedCount || 0
    status.interfaces = res.interfaces || []
    status.errorMessage = res.errorMessage || ''

    if (!chosenNicIP.value && res.selectedIP) {
      chosenNicIP.value = res.selectedIP
    } else if (!chosenNicIP.value && status.interfaces.length > 0) {
      const activeNic = status.interfaces.find(n => n.supportsRaw) || status.interfaces[0]
      if (activeNic) chosenNicIP.value = activeNic.ipv4
    }

    if (res.packets) {
      const prevLen = packets.value.length
      packets.value = res.packets

      // 如果未选中任何包，默认选中最新或首个
      if (selectedIndex.value === -1 && packets.value.length > 0) {
        selectPacket(packets.value[0].index)
      }

      // 自动滚屏
      if (autoScroll.value && packets.value.length > prevLen) {
        await nextTick()
        scrollToBottom()
      }
    }
  } catch (err) {
    console.error('获取抓包状态失败:', err)
  }
}

function cleanLabel(label) {
  if (!label) return ''
  return label.replace(/^\[[-+]\]\s*/, '')
}

function selectPacket(index) {
  selectedIndex.value = index
  const pkt = packets.value.find(p => p.index === index) || null
  if (!pkt) return

  // 默认协议结构只展开 Data 节点，并高亮右侧 Data 字节
  const dataNode = pkt.tree?.find(n => n.label && n.label.includes('Data'))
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

function scrollToBottom() {
  if (tableBodyRef.value) {
    tableBodyRef.value.scrollTop = tableBodyRef.value.scrollHeight
  }
}

// 启动抓包
async function handleStart() {
  status.errorMessage = ''
  try {
    let nicName = ''
    if (chosenNicIP.value) {
      const nic = status.interfaces.find(i => i.ipv4 === chosenNicIP.value)
      if (nic) nicName = nic.name
    }

    const payload = {
      action: 'start',
      nicName: nicName,
      nicIP: chosenNicIP.value,
      filter: {
        portFilter: filterDraft.portFilter,
        dataBlockFilter: filterDraft.dataBlockFilter,
      },
    }

    const res = await silentRun(payload)
    if (res) {
      status.running = res.running
      status.errorMessage = res.errorMessage || ''
      if (res.running && isActive.value) {
        startPolling()
      }
    }
  } catch (err) {
    status.errorMessage = String(err)
  }
}

// 停止抓包
async function handleStop() {
  try {
    const res = await silentRun({ action: 'stop' })
    if (res) {
      status.running = res.running
      stopPolling()
    }
  } catch (err) {
    console.error('停止抓包失败:', err)
  }
}

// 清空报文
async function handleClear() {
  try {
    const res = await silentRun({ action: 'clear' })
    if (res) {
      packets.value = []
      selectedIndex.value = -1
      selectedNodeKey.value = ''
      highlightRange.value = { start: -1, end: -1 }
      status.totalPackets = 0
      status.totalBytes = 0
      status.displayedCount = 0
    }
  } catch (err) {
    console.error('清空失败:', err)
  }
}

// 注入测试仿真包
async function handleInjectSample() {
  try {
    await silentRun({ action: 'inject-sample', sampleCount: 5 })
    await fetchStatus()
  } catch (err) {
    console.error('注入仿真包失败:', err)
  }
}

// 快速上一包 / 下一包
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

// 全部展开 / 折叠协议树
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
  if (expandedNodes.value.has(label)) {
    expandedNodes.value.delete(label)
  } else {
    expandedNodes.value.add(label)
  }
}

// 关键联动：点击协议层节点高亮右侧对应 HEX 与 ASCII 字节
function onTreeNodeClick(node) {
  selectedNodeKey.value = node.label
  if (node.start >= 0 && node.end > node.start) {
    highlightRange.value = { start: node.start, end: node.end }
  } else {
    highlightRange.value = { start: -1, end: -1 }
  }
}

// 点击右侧 HEX/ASCII 字节高亮单字节
function onByteClick(byteIdx) {
  if (byteIdx < 0) return
  highlightRange.value = { start: byteIdx, end: byteIdx + 1 }
}

// 过滤配置弹窗逻辑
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

// 解析槽位偏移输入 (支持 0x0000 格式十六进制或十进制)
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

// 用户在 HEX 数据区输入：每 8 个字节换一行，并同步更新文本与长度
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

// 用户在文本数据区输入：每 8 个字符换一行，自动转换为十六进制并更新长度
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

// 获取当前槽位占用的行数 (每 8 字节为一行，最少 1 行)
function getSlotLineCount(slot) {
  const len = Number(slot.length) || 0
  return Math.max(1, Math.ceil(len / 8))
}

// 计算某行的十六进制偏移字符串 (如 0000, 0008, 0010...)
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

// 检查数据块过滤是否有激活的槽位
function checkDataBlockEnabled() {
  return filterDraft.dataBlockFilter.items.some(
    it => (it.length > 0) || (it.hexData && it.hexData.trim().length > 0) || (it.textData && it.textData.trim().length > 0)
  )
}

function resetAllFilters() {
  filterDraft.portFilter.enabled = false
  filterDraft.portFilter.mode = 'include'
  filterDraft.portFilter.rules = []
  filterDraft.dataBlockFilter.enabled = false
  filterDraft.dataBlockFilter.matchMode = 'specific'
  filterDraft.dataBlockFilter.items = [
    { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 },
    { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 },
    { offsetHex: '0x0000', offset: 0, hexData: '', textData: '', length: 0 },
  ]
  filterDraft.dataBlockFilter.op1 = 'or'
  filterDraft.dataBlockFilter.op2 = 'or'
}

// 导出过滤配置 (对应 导出(X) 按钮)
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
}

// 导入过滤配置 (对应 导入(I) 按钮)
function handleImportFilter() {
  const input = document.createElement('input')
  input.type = 'file'
  input.accept = '.json'
  input.onchange = (e) => {
    const file = e.target.files[0]
    if (!file) return
    const reader = new FileReader()
    reader.onload = (re) => {
      try {
        const parsed = JSON.parse(re.target.result)
        if (parsed.portFilter) {
          Object.assign(filterDraft.portFilter, parsed.portFilter)
        }
        if (parsed.dataBlockFilter) {
          Object.assign(filterDraft.dataBlockFilter, parsed.dataBlockFilter)
        }
      } catch (err) {
        console.error('导入过滤配置失败:', err)
      }
    }
    reader.readAsText(file)
  }
  input.click()
}

async function applyFiltersAndClose() {
  filterDraft.portFilter.enabled = filterDraft.portFilter.rules.length > 0
  filterDraft.dataBlockFilter.enabled = checkDataBlockEnabled()

  // 确保所有槽位的数值偏移量解析正确
  for (const item of filterDraft.dataBlockFilter.items) {
    onSlotOffsetChange(item)
  }

  // 复制并剔除 HexData 和 TextData 中的展示用换行符，保证向后端发送标准连续字节数据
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
    await silentRun({
      action: 'set-filter',
      filter: {
        portFilter: filterDraft.portFilter,
        dataBlockFilter: clonedDataBlock,
      },
    })
  } catch (err) {
    console.error('应用过滤失败:', err)
  }
  showFilterDialog.value = false
}

// 导出报文记录
function handleExport() {
  if (packets.value.length === 0) return
  const data = JSON.stringify(packets.value, null, 2)
  const blob = new Blob([data], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `packets_${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function copySelectedSummary() {
  if (!currentPacket.value) return
  copy(currentPacket.value.summary)
  copySuccessMsg.value = '会话已复制'
  setTimeout(() => { copySuccessMsg.value = '' }, 2000)
}

// 自动请求 Windows UAC 提权以管理员身份重启自身
async function handleRelaunchAsAdmin() {
  try {
    await RelaunchAsAdmin()
  } catch (err) {
    status.errorMessage = '请求管理员权限重启失败: ' + String(err)
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="status.running ? '捕包中' : '就绪'"
    :status-level="status.running ? 'running' : 'idle'"
  >
    <div :class="['iptool-container', `theme-${currentTheme}`]">
      <!-- 1. 顶部操作栏 (Toolbar) -->
      <div class="iptool-toolbar">
        <div class="toolbar-left">
          <!-- 绿色启动按钮 -->
          <button
            class="action-btn start-btn"
            type="button"
            :disabled="status.running"
            title="启动捕包"
            @click="handleStart"
          >
            <span class="btn-icon">▶</span>
            <span class="btn-text">开始捕包</span>
          </button>

          <!-- 红色停止按钮 -->
          <button
            class="action-btn stop-btn"
            type="button"
            :disabled="!status.running"
            title="停止捕包"
            @click="handleStop"
          >
            <span class="btn-icon">■</span>
            <span class="btn-text">停止捕包</span>
          </button>

          <span class="divider"></span>

          <!-- 捕包分析过滤按钮 (附带激活规则徽标) -->
          <button
            class="action-btn filter-btn"
            type="button"
            title="设置端口过滤与数据块匹配规则"
            @click="openFilterDialog('port')"
          >
            <span class="filter-icon">⚙</span>
            <span class="btn-text">捕包分析过滤</span>
            <span v-if="activeFilterCount > 0" class="active-badge">{{ activeFilterCount }}</span>
          </button>

          <!-- 清空报文 -->
          <button
            class="action-btn clear-btn"
            type="button"
            title="清空当前已捕获的报文列表"
            @click="handleClear"
          >
            <span class="clear-icon">✕</span>
            <span class="btn-text">清空</span>
          </button>

          <!-- 导出 -->
          <button
            class="action-btn export-btn"
            type="button"
            :disabled="packets.length === 0"
            title="导出为 JSON 文件"
            @click="handleExport"
          >
            <span class="btn-text">导出</span>
          </button>
        </div>

        <div class="toolbar-right">
          <!-- 网卡快速选择 -->
          <div class="nic-selector" title="选择要监听的网卡">
            <span class="nic-label">网卡:</span>
            <select v-model="chosenNicIP" class="nic-select" :disabled="status.running">
              <option
                v-for="nic in status.interfaces"
                :key="nic.index + '_' + nic.ipv4"
                :value="nic.ipv4"
              >
                {{ nic.name }} ({{ nic.ipv4 }}) {{ nic.mac ? `[${nic.mac}]` : '' }}
              </option>
            </select>
          </div>

          <!-- 快捷模拟注入 (便于无管理员权限时直接演示) -->
          <button
            class="mock-btn"
            type="button"
            title="生成模拟网络数据包进行解析与过滤验证"
            @click="handleInjectSample"
          >
            + 测试数据
          </button>

          <!-- 管理员权限提示胶囊 -->
          <div
            v-if="!status.isAdmin"
            class="admin-notice clickable"
            title="Windows 原始套接字网卡捕包受系统安全策略限制。点击可直接弹出 Windows UAC 确认框以管理员重启 Toolbox，无需手动鼠标右键！"
            @click="handleRelaunchAsAdmin"
          >
            <span class="notice-icon">🛡️</span>
            <span class="notice-text">点此以管理员重启</span>
          </div>
          <div v-else class="admin-notice admin-active" title="已获得 Windows 管理员权限，支持原生网卡混杂抓包">
            <span class="notice-icon">🛡️</span>
            <span class="notice-text">管理员模式已就绪</span>
          </div>
        </div>
      </div>

      <!-- 错误/权限提示横幅 (若有) -->
      <div v-if="status.errorMessage" class="error-banner">
        <span class="error-icon">⚠️</span>
        <span class="error-text">{{ status.errorMessage }}</span>
        <button v-if="!status.isAdmin" class="admin-elevate-btn" type="button" @click="handleRelaunchAsAdmin">
          🛡️ 一键以管理员重启
        </button>
        <button class="ghost-link" type="button" @click="handleInjectSample">
          注入测试报文
        </button>
      </div>

      <!-- 2. 上半部分：抓包数据表格 (Packet Table) -->
      <div class="iptool-upper">
        <div class="table-tools">
          <div class="quick-search">
            <span class="search-icon">🔍</span>
            <input
              v-model="searchKeyword"
              type="text"
              placeholder="搜索 IP、端口、协议或概要..."
              class="search-input"
            />
          </div>
          <label class="autoscroll-toggle">
            <input v-model="autoScroll" type="checkbox" />
            <span>自动滚屏</span>
          </label>
        </div>

        <div ref="tableBodyRef" class="packet-table-wrapper">
          <table class="packet-table">
            <thead>
              <tr>
                <th class="col-idx">序号</th>
                <th class="col-time">时间</th>
                <th class="col-proto">类型</th>
                <th class="col-len">长度</th>
                <th class="col-ip">源IP</th>
                <th class="col-port">源端口</th>
                <th class="col-mac">源MAC</th>
                <th class="col-ip">目的IP</th>
                <th class="col-port">目的端口</th>
                <th class="col-mac">目的MAC</th>
                <th class="col-seq">SEQ</th>
                <th class="col-ack">ACK</th>
                <th class="col-flags">标志位</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="p in filteredPackets"
                :key="p.index"
                :class="['packet-row', { active: p.index === selectedIndex }]"
                @click="selectPacket(p.index)"
              >
                <td class="col-idx">{{ p.index }}</td>
                <td class="col-time">{{ p.time }}</td>
                <td class="col-proto">
                  <span :class="['proto-tag', p.protoType?.toLowerCase()]">
                    {{ p.protoType }}
                  </span>
                </td>
                <td class="col-len">{{ p.length }}</td>
                <td class="col-ip font-mono">{{ p.srcIP }}</td>
                <td class="col-port font-mono">{{ p.srcPort || '-' }}</td>
                <td class="col-mac font-mono">{{ p.srcMAC || '-' }}</td>
                <td class="col-ip font-mono">{{ p.dstIP }}</td>
                <td class="col-port font-mono">{{ p.dstPort || '-' }}</td>
                <td class="col-mac font-mono">{{ p.dstMAC || '-' }}</td>
                <td class="col-seq font-mono">{{ p.seq || 0 }}</td>
                <td class="col-ack font-mono">{{ p.ack || 0 }}</td>
                <td class="col-flags font-mono">{{ p.flags || '-' }}</td>
              </tr>
              <tr v-if="filteredPackets.length === 0" class="empty-row">
                <td colspan="13">
                  <div class="empty-tip">
                    <span v-if="status.running">正在监听网络流量中，暂未截获满足过滤条件的数据包...</span>
                    <span v-else>未开始捕包。点击「开始捕包」或「+ 测试数据」启动抓包分析。</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 3. 中间导航/概要条 (Middle Control Bar) -->
      <div class="iptool-middle">
        <div class="middle-nav">
          <button class="nav-btn" type="button" title="上一条报文" @click="prevPacket">&lt;</button>
          <button class="nav-btn" type="button" title="下一条报文" @click="nextPacket">&gt;</button>
          <span class="middle-sep">|</span>
          <button class="nav-btn" type="button" title="全部展开" @click="expandAllTree">+</button>
          <button class="nav-btn" type="button" title="全部折叠" @click="collapseAllTree">-</button>
        </div>

        <div class="middle-summary" @click="copySelectedSummary" title="点击复制会话概要">
          <span class="summary-text font-mono">
            {{ currentPacket ? currentPacket.summary : '未选择数据包' }}
          </span>
          <span v-if="copySuccessMsg" class="copy-tip">{{ copySuccessMsg }}</span>
        </div>

        <div class="middle-views">
          <label class="view-checkbox">
            <input v-model="showBinaryData" type="checkbox" />
            <span>二进制数据 (HEX)</span>
          </label>
          <label class="view-checkbox">
            <input v-model="showTextData" type="checkbox" />
            <span>文本数据 (ASCII)</span>
          </label>
        </div>
      </div>

      <!-- 4. 下半部分：双栏联动详情 (Protocol Tree + Hex/Text Dump) -->
      <div class="iptool-lower">
        <!-- 4.1 左侧：协议层级结构树 -->
        <div class="protocol-tree-panel">
          <div class="panel-header">
            <span class="header-title">协议结构分析</span>
            <span class="header-tip">点击协议层联动高亮 HEX 字节</span>
          </div>

          <div class="tree-content">
            <div v-if="!currentPacket" class="tree-empty">
              请从上方列表中点选一条数据包查看协议结构
            </div>
            <div v-else class="tree-root">
              <template v-for="(node, nIdx) in currentPacket.tree" :key="nIdx">
                <div class="tree-item">
                  <div
                    :class="['tree-node-header', { selected: selectedNodeKey === node.label }]"
                    @click="toggleTreeNode(node.label); onTreeNodeClick(node)"
                  >
                    <span class="tree-expander">
                      {{ expandedNodes.has(node.label) ? '[-]' : '[+]' }}
                    </span>
                    <span class="tree-node-label">{{ cleanLabel(node.label) }}</span>
                  </div>

                  <!-- 二级子节点 -->
                  <div v-if="expandedNodes.has(node.label) && node.children" class="tree-children">
                    <template v-for="(child, cIdx) in node.children" :key="cIdx">
                      <div class="tree-child-item">
                        <div
                          :class="['tree-node-header child-header', { selected: selectedNodeKey === child.label }]"
                          @click="toggleTreeNode(child.label); onTreeNodeClick(child)"
                        >
                          <span v-if="child.children" class="tree-expander">
                            {{ expandedNodes.has(child.label) ? '[-]' : '[+]' }}
                          </span>
                          <span v-else class="tree-dot">·</span>
                          <span class="tree-child-label">{{ cleanLabel(child.label) }}</span>
                        </div>

                        <!-- 三级子节点 -->
                        <div v-if="expandedNodes.has(child.label) && child.children" class="tree-subchildren">
                          <div
                            v-for="(sub, sIdx) in child.children"
                            :key="sIdx"
                            :class="['tree-subchild-header', { selected: selectedNodeKey === sub.label }]"
                            @click="onTreeNodeClick(sub)"
                          >
                            <span class="tree-dot">·</span>
                            <span class="tree-subchild-label">{{ cleanLabel(sub.label) }}</span>
                          </div>
                        </div>
                      </div>
                    </template>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </div>

        <!-- 4.2 右侧：十六进制与文本对照 + 底部 Data (Payload) 复制框 -->
        <div class="hexdump-panel">
          <!-- 上半区：HEX & 文本对照视图 -->
          <div class="hexdump-section">
            <div class="panel-header">
              <span class="header-title">报文十六进制与文本数据</span>
              <span v-if="highlightRange.start >= 0" class="header-highlight-info font-mono">
                高亮: 偏移 {{ highlightRange.start }} ~ {{ highlightRange.end - 1 }} (共 {{ highlightRange.end - highlightRange.start }} 字节)
              </span>
            </div>

            <div class="hexdump-content">
              <div v-if="!currentPacket" class="hexdump-empty">
                无数据展示
              </div>
              <div v-else class="hexdump-table font-mono">
                <div v-for="row in hexDumpRows" :key="row.offsetStr" class="dump-row">
                  <!-- 地址偏移 0000, 0010... -->
                  <span class="dump-offset">{{ row.offsetStr }}</span>

                  <!-- 十六进制字节列 -->
                  <div v-if="showBinaryData" class="dump-hex-col">
                    <template v-for="(item, idx) in row.hexItems" :key="'h_' + item.byteIdx">
                      <span
                        :class="['hex-byte', { highlighted: item.isHighlighted, empty: !item.exists }]"
                        :title="item.exists ? `偏移: ${item.byteIdx} (0x${item.byteIdx.toString(16).toUpperCase()}), HEX: 0x${item.hex}` : ''"
                        @click="item.exists && onByteClick(item.byteIdx)"
                      >
                        {{ item.hex }}
                      </span>
                      <span v-if="idx === 7" class="hex-gap"></span>
                    </template>
                  </div>

                  <!-- ASCII 文本列 -->
                  <div v-if="showTextData" class="dump-ascii-col">
                    <span class="ascii-fence">|</span>
                    <span
                      v-for="item in row.asciiItems"
                      :key="'a_' + item.byteIdx"
                      :class="['ascii-char', { highlighted: item.isHighlighted, empty: !item.exists }]"
                      :title="item.exists ? `偏移: ${item.byteIdx}, 字符: '${item.char}'` : ''"
                      @click="item.exists && onByteClick(item.byteIdx)"
                    >
                      {{ item.char }}
                    </span>
                    <span class="ascii-fence">|</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 下半区：Data (Payload) 应用层数据文本展示与复制框 -->
          <div class="payload-section">
            <div class="panel-header payload-header">
              <div class="payload-header-left">
                <span class="header-title">应用层数据区 (Data / Payload)</span>
                <span class="payload-badge">
                  {{ currentPacket ? currentPacket.payloadLen : 0 }} 字节
                </span>
              </div>
              <div class="payload-header-right">
                <!-- 格式切换：文本形式 (默认) 与 HEX 十六进制 -->
                <div class="payload-format-tabs">
                  <button
                    :class="['format-btn', { active: payloadViewFormat === 'text' }]"
                    type="button"
                    title="以可见文本形式展示"
                    @click="payloadViewFormat = 'text'"
                  >
                    文本形式
                  </button>
                  <button
                    :class="['format-btn', { active: payloadViewFormat === 'hex' }]"
                    type="button"
                    title="以 HEX 十六进制展示"
                    @click="payloadViewFormat = 'hex'"
                  >
                    HEX
                  </button>
                </div>

                <!-- 复制 Data 按钮 -->
                <button
                  class="copy-data-btn"
                  type="button"
                  :disabled="!currentPacket || currentPacket.payloadLen <= 0"
                  title="复制 Data 负载内容到剪贴板"
                  @click="copyPayloadData"
                >
                  <span v-if="copyDataSuccess" class="copy-success-icon">✓ 已复制</span>
                  <span v-else>复制 Data</span>
                </button>
              </div>
            </div>

            <div class="payload-content">
              <textarea
                readonly
                class="payload-textarea font-mono"
                :value="payloadDisplayContent"
                :placeholder="currentPacket && currentPacket.payloadLen > 0 ? '' : '当前数据包无应用层有效负载 (Data)'"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 5. 底部状态栏 (Status Bar) -->
      <div class="iptool-statusbar">
        <div class="status-left">
          <span :class="['status-indicator', { active: status.running }]">●</span>
          <span class="status-text">
            {{ status.running ? `正在捕包: ${status.selectedNic || chosenNicIP}` : '就绪' }}
          </span>
          <span v-if="chosenNicIP" class="status-nic-tag">IP: {{ chosenNicIP }}</span>
        </div>

        <div class="status-right">
          <span class="stat-item">包总数: <b>{{ status.totalPackets }}</b></span>
          <span class="stat-item">当前已展示: <b>{{ filteredPackets.length }}</b></span>
          <span class="stat-item">总流量占用: <b>{{ formatBytes(status.totalBytes) }}</b></span>
          <span class="stat-item filter-stat">
            过滤规则: <b>{{ activeFilterCount }} 条生效</b>
          </span>
        </div>
      </div>

      <!-- 6. 捕包分析过滤弹窗 (Modal) -->
      <div v-if="showFilterDialog" class="filter-modal-overlay" @click.self="showFilterDialog = false">
        <div :class="['filter-dialog', `theme-${currentTheme}`]">
          <!-- 弹窗标题 -->
          <div class="dialog-header">
            <span class="dialog-title">捕包分析过滤</span>
            <button class="dialog-close" type="button" @click="showFilterDialog = false">✕</button>
          </div>

          <!-- 弹窗主体：左侧竖向 Tab + 右侧设置区 -->
          <div class="dialog-body">
            <!-- 左侧导航 (仅保留 端口过滤 和 数据块过滤) -->
            <div class="dialog-nav">
              <button
                :class="['nav-item', { active: filterActiveTab === 'port' }]"
                type="button"
                @click="filterActiveTab = 'port'"
              >
                <span class="tab-icon">🔌</span>
                <span>端口过滤</span>
                <span v-if="filterDraft.portFilter.rules.length > 0" class="nav-badge">
                  {{ filterDraft.portFilter.rules.length }}
                </span>
              </button>

              <button
                :class="['nav-item', { active: filterActiveTab === 'datablock' }]"
                type="button"
                @click="filterActiveTab = 'datablock'"
              >
                <span class="tab-icon">🔍</span>
                <span>数据块过滤</span>
                <span v-if="checkDataBlockEnabled()" class="nav-badge">
                  {{ activeFilterCount }}
                </span>
              </button>
            </div>

            <!-- 右侧内容区 -->
            <div class="dialog-content">
              <!-- Tab 1: 端口过滤 (参照经典 IPTool) -->
              <div v-if="filterActiveTab === 'port'" class="tab-panel port-panel">
                <div class="mode-selector">
                  <label class="radio-label">
                    <input v-model="filterDraft.portFilter.mode" type="radio" value="include" />
                    <span>仅包含 (白名单)</span>
                  </label>
                  <label class="radio-label">
                    <input v-model="filterDraft.portFilter.mode" type="radio" value="exclude" />
                    <span>除外 (黑名单)</span>
                  </label>
                </div>

                <div class="port-grid">
                  <!-- 左侧：已生效规则列表 -->
                  <div class="grid-col rules-col">
                    <div class="col-title">已配置端口过滤规则</div>
                    <div class="rules-box">
                      <div
                        v-for="r in filterDraft.portFilter.rules"
                        :key="r.id"
                        :class="['rule-item font-mono', { selected: selectedPortRuleId === r.id }]"
                        @click="selectedPortRuleId = r.id"
                      >
                        {{ r.label }}
                      </div>
                      <div v-if="filterDraft.portFilter.rules.length === 0" class="rule-empty">
                        暂无端口过滤规则 (放行全部端口)
                      </div>
                    </div>
                    <div class="col-actions">
                      <button
                        class="dialog-btn small"
                        type="button"
                        :disabled="!selectedPortRuleId"
                        @click="deleteSelectedPortRule"
                      >
                        &lt;&lt; 删除
                      </button>
                      <button
                        class="dialog-btn small"
                        type="button"
                        :disabled="filterDraft.portFilter.rules.length === 0"
                        @click="clearAllPortRules"
                      >
                        &lt;&lt; 清空
                      </button>
                    </div>
                  </div>

                  <!-- 中间：端口输入框 -->
                  <div class="grid-col input-col">
                    <div class="input-fieldset">
                      <div class="field-row">
                        <label class="field-label">开始端口:</label>
                        <input
                          v-model.number="portInput.start"
                          type="number"
                          min="1"
                          max="65535"
                          class="port-num-input font-mono"
                        />
                      </div>
                      <div class="field-row">
                        <label class="field-label">结束端口:</label>
                        <input
                          v-model.number="portInput.end"
                          type="number"
                          min="1"
                          max="65535"
                          :disabled="!portInput.isRange"
                          class="port-num-input font-mono"
                        />
                      </div>
                      <label class="range-checkbox">
                        <input v-model="portInput.isRange" type="checkbox" />
                        <span>取范围端口</span>
                      </label>
                      <button class="dialog-btn primary-btn add-btn" type="button" @click="addPortRule">
                        &lt;&lt; 添加到规则
                      </button>
                    </div>
                  </div>

                  <!-- 右侧：常用端口参考表 -->
                  <div class="grid-col presets-col">
                    <div class="col-title">常用端口速查 (双击一键添加)</div>
                    <div class="presets-box">
                      <table class="presets-table">
                        <thead>
                          <tr>
                            <th class="pcol-port">端口</th>
                            <th class="pcol-desc">协议描述</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr
                            v-for="p in commonPorts"
                            :key="p.port"
                            class="preset-row"
                            @click="applyCommonPort(p)"
                          >
                            <td class="pcol-port font-mono">{{ p.port }}</td>
                            <td class="pcol-desc">{{ p.desc }}</td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Tab 2: 数据块过滤 (完全参照 IPTool 截图精准复刻) -->
              <div v-if="filterActiveTab === 'datablock'" class="tab-panel iptool-datablock-panel">
                <!-- 顶部蓝色横幅标题 -->
                <div class="iptool-blue-banner">
                  数据块匹配
                </div>

                <!-- 模式单选 -->
                <div class="iptool-mode-row">
                  <label class="iptool-radio">
                    <input
                      v-model="filterDraft.dataBlockFilter.matchMode"
                      type="radio"
                      value="specific"
                    />
                    <span>特定位置的数据块匹配</span>
                  </label>
                  <label class="iptool-radio">
                    <input
                      v-model="filterDraft.dataBlockFilter.matchMode"
                      type="radio"
                      value="anywhere"
                    />
                    <span>任意位置的数据块匹配</span>
                  </label>
                </div>

                <!-- 表头：◆偏移 ◆二进制数据区 ◆文本数据区 长度 -->
                <div class="iptool-db-header">
                  <span class="db-hdr-offset">◆偏移</span>
                  <span class="db-hdr-hex">◆二进制数据区</span>
                  <span class="db-hdr-text">◆文本数据区</span>
                  <span class="db-hdr-len">长度</span>
                </div>

                <!-- 3 个数据块规则槽位与逻辑连接器 -->
                <div class="iptool-slots-wrapper">
                  <!-- 槽位 0 -->
                  <div class="iptool-slot-row">
                    <input
                      v-model="filterDraft.dataBlockFilter.items[0].offsetHex"
                      class="iptool-offset-input font-mono"
                      type="text"
                      placeholder="0x0000"
                      @change="onSlotOffsetChange(filterDraft.dataBlockFilter.items[0])"
                    />
                    <div class="iptool-dark-box">
                      <div class="dark-line-col">
                        <div
                          v-for="lineIdx in getSlotLineCount(filterDraft.dataBlockFilter.items[0])"
                          :key="lineIdx"
                          class="dark-line-num font-mono"
                        >
                          {{ getSlotLineOffsetStr(filterDraft.dataBlockFilter.items[0], lineIdx - 1) }}
                        </div>
                      </div>
                      <textarea
                        v-model="filterDraft.dataBlockFilter.items[0].hexData"
                        class="dark-hex-textarea font-mono"
                        :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[0])"
                        placeholder="73 63 6c 77"
                        wrap="off"
                        spellcheck="false"
                        @input="onSlotHexInput(filterDraft.dataBlockFilter.items[0], $event)"
                      />
                      <textarea
                        v-model="filterDraft.dataBlockFilter.items[0].textData"
                        class="dark-text-textarea font-mono"
                        :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[0])"
                        placeholder="sclw"
                        wrap="off"
                        spellcheck="false"
                        @input="onSlotTextInput(filterDraft.dataBlockFilter.items[0], $event)"
                      />
                      <div
                        v-if="getSlotLineCount(filterDraft.dataBlockFilter.items[0]) === 1"
                        class="dark-scrollbar-mock"
                      >
                        <span class="scroll-arrow">▲</span>
                        <div class="scroll-track"></div>
                        <span class="scroll-arrow">▼</span>
                      </div>
                    </div>
                    <input
                      v-model.number="filterDraft.dataBlockFilter.items[0].length"
                      class="iptool-len-input font-mono"
                      type="number"
                      min="0"
                      readonly
                    />
                  </div>

                  <!-- 运算符 1: 或者 / 并且 -->
                  <div class="iptool-connector-row">
                    <div class="connector-box">
                      <label class="iptool-radio small">
                        <input
                          v-model="filterDraft.dataBlockFilter.op1"
                          type="radio"
                          value="or"
                        />
                        <span>或者</span>
                      </label>
                      <label class="iptool-radio small">
                        <input
                          v-model="filterDraft.dataBlockFilter.op1"
                          type="radio"
                          value="and"
                        />
                        <span>并且</span>
                      </label>
                    </div>
                  </div>

                  <!-- 槽位 1 -->
                  <div class="iptool-slot-row">
                    <input
                      v-model="filterDraft.dataBlockFilter.items[1].offsetHex"
                      class="iptool-offset-input font-mono"
                      type="text"
                      placeholder="0x0000"
                      @change="onSlotOffsetChange(filterDraft.dataBlockFilter.items[1])"
                    />
                    <div class="iptool-dark-box">
                      <div class="dark-line-col">
                        <div
                          v-for="lineIdx in getSlotLineCount(filterDraft.dataBlockFilter.items[1])"
                          :key="lineIdx"
                          class="dark-line-num font-mono"
                        >
                          {{ getSlotLineOffsetStr(filterDraft.dataBlockFilter.items[1], lineIdx - 1) }}
                        </div>
                      </div>
                      <textarea
                        v-model="filterDraft.dataBlockFilter.items[1].hexData"
                        class="dark-hex-textarea font-mono"
                        :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[1])"
                        placeholder=""
                        wrap="off"
                        spellcheck="false"
                        @input="onSlotHexInput(filterDraft.dataBlockFilter.items[1], $event)"
                      />
                      <textarea
                        v-model="filterDraft.dataBlockFilter.items[1].textData"
                        class="dark-text-textarea font-mono"
                        :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[1])"
                        placeholder=""
                        wrap="off"
                        spellcheck="false"
                        @input="onSlotTextInput(filterDraft.dataBlockFilter.items[1], $event)"
                      />
                      <div
                        v-if="getSlotLineCount(filterDraft.dataBlockFilter.items[1]) === 1"
                        class="dark-scrollbar-mock"
                      >
                        <span class="scroll-arrow">▲</span>
                        <div class="scroll-track"></div>
                        <span class="scroll-arrow">▼</span>
                      </div>
                    </div>
                    <input
                      v-model.number="filterDraft.dataBlockFilter.items[1].length"
                      class="iptool-len-input font-mono"
                      type="number"
                      min="0"
                      readonly
                    />
                  </div>

                  <!-- 运算符 2: 或者 / 并且 -->
                  <div class="iptool-connector-row">
                    <div class="connector-box">
                      <label class="iptool-radio small">
                        <input
                          v-model="filterDraft.dataBlockFilter.op2"
                          type="radio"
                          value="or"
                        />
                        <span>或者</span>
                      </label>
                      <label class="iptool-radio small">
                        <input
                          v-model="filterDraft.dataBlockFilter.op2"
                          type="radio"
                          value="and"
                        />
                        <span>并且</span>
                      </label>
                    </div>
                  </div>

                  <!-- 槽位 2 -->
                  <div class="iptool-slot-row">
                    <input
                      v-model="filterDraft.dataBlockFilter.items[2].offsetHex"
                      class="iptool-offset-input font-mono"
                      type="text"
                      placeholder="0x0000"
                      @change="onSlotOffsetChange(filterDraft.dataBlockFilter.items[2])"
                    />
                    <div class="iptool-dark-box">
                      <div class="dark-line-col">
                        <div
                          v-for="lineIdx in getSlotLineCount(filterDraft.dataBlockFilter.items[2])"
                          :key="lineIdx"
                          class="dark-line-num font-mono"
                        >
                          {{ getSlotLineOffsetStr(filterDraft.dataBlockFilter.items[2], lineIdx - 1) }}
                        </div>
                      </div>
                      <textarea
                        v-model="filterDraft.dataBlockFilter.items[2].hexData"
                        class="dark-hex-textarea font-mono"
                        :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[2])"
                        placeholder=""
                        wrap="off"
                        spellcheck="false"
                        @input="onSlotHexInput(filterDraft.dataBlockFilter.items[2], $event)"
                      />
                      <textarea
                        v-model="filterDraft.dataBlockFilter.items[2].textData"
                        class="dark-text-textarea font-mono"
                        :rows="getSlotLineCount(filterDraft.dataBlockFilter.items[2])"
                        placeholder=""
                        wrap="off"
                        spellcheck="false"
                        @input="onSlotTextInput(filterDraft.dataBlockFilter.items[2], $event)"
                      />
                      <div
                        v-if="getSlotLineCount(filterDraft.dataBlockFilter.items[2]) === 1"
                        class="dark-scrollbar-mock"
                      >
                        <span class="scroll-arrow">▲</span>
                        <div class="scroll-track"></div>
                        <span class="scroll-arrow">▼</span>
                      </div>
                    </div>
                    <input
                      v-model.number="filterDraft.dataBlockFilter.items[2].length"
                      class="iptool-len-input font-mono"
                      type="number"
                      min="0"
                      readonly
                    />
                  </div>
                </div>

                <!-- 底部说明标注 -->
                <div class="iptool-note-text">
                  “偏移”：从IP包数据区起点计算的相对位置。“并且”高于“或者”的优先级。
                </div>
              </div>
            </div>
          </div>

          <!-- 弹窗底部操作按钮 (与截图完全一致: 导入(I) 导出(X) 确定(O) 取消(C)) -->
          <div class="dialog-footer iptool-footer">
            <div class="footer-left">
              <button class="iptool-dialog-btn" type="button" @click="handleImportFilter">
                导入 (I)
              </button>
              <button class="iptool-dialog-btn" type="button" @click="handleExportFilter">
                导出 (X)
              </button>
              <button class="iptool-dialog-btn ghost" type="button" @click="resetAllFilters">
                重置
              </button>
            </div>
            <div class="footer-right">
              <button class="iptool-dialog-btn iptool-btn-primary" type="button" @click="applyFiltersAndClose">
                确定 (O)
              </button>
              <button class="iptool-dialog-btn" type="button" @click="showFilterDialog = false">
                取消 (C)
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* 容器全屏弹性布局 */
.iptool-container {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  height: 100%;
  background: #1e2430;
  color: #e2e8f0;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  overflow: hidden;
  user-select: none;
}

/* 等宽字体类 */
.font-mono {
  font-family: "JetBrains Mono", "Consolas", "Courier New", monospace;
}

/* 1. 顶部操作栏 */
.iptool-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  background: #252d3d;
  border-bottom: 1px solid #333f52;
  gap: 12px;
  flex-shrink: 0;
}

.toolbar-left, .toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: nowrap;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border: 1px solid #3b485e;
  border-radius: 4px;
  background: #2a3447;
  color: #e2e8f0;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
  flex-shrink: 0;
}

.action-btn:hover:not(:disabled) {
  background: #344259;
  border-color: #4a5c78;
}

.action-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.start-btn {
  background: #1e4620;
  border-color: #2e7d32;
  color: #a5d6a7;
}

.start-btn:hover:not(:disabled) {
  background: #27592a;
  border-color: #388e3c;
}

.stop-btn {
  background: #4a1e1e;
  border-color: #c62828;
  color: #ef9a9a;
}

.stop-btn:hover:not(:disabled) {
  background: #5c2424;
}

.filter-btn {
  position: relative;
}

.active-badge {
  background: #2563eb;
  color: #fff;
  border-radius: 10px;
  font-size: 11px;
  padding: 1px 6px;
  font-weight: bold;
}

.divider {
  width: 1px;
  height: 20px;
  background: #3b485e;
  margin: 0 4px;
}

.nic-selector {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #94a3b8;
}

.nic-select {
  padding: 4px 8px;
  background: #1a202c;
  color: #e2e8f0;
  border: 1px solid #3b485e;
  border-radius: 4px;
  font-size: 12px;
  max-width: 220px;
}

.mock-btn {
  padding: 4px 10px;
  background: #2d3748;
  border: 1px dashed #4a5568;
  color: #90cdf4;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
}

.mock-btn:hover {
  background: #374151;
  border-color: #60a5fa;
}

.admin-notice {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  padding: 3px 8px;
  border-radius: 4px;
  background: rgba(234, 179, 8, 0.15);
  border: 1px solid rgba(234, 179, 8, 0.3);
  color: #fde047;
}

.admin-notice.clickable {
  cursor: pointer;
  background: rgba(2, 132, 199, 0.2);
  border-color: rgba(2, 132, 199, 0.5);
  color: #38bdf8;
  transition: all 0.15s;
}

.admin-notice.clickable:hover {
  background: rgba(2, 132, 199, 0.35);
  transform: translateY(-1px);
}

.admin-active {
  background: rgba(34, 197, 94, 0.15);
  border-color: rgba(34, 197, 94, 0.3);
  color: #86efac;
}

/* 错误横幅 */
.error-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  background: #451a1a;
  color: #fca5a5;
  padding: 6px 14px;
  font-size: 12px;
  border-bottom: 1px solid #7f1d1d;
}

.admin-elevate-btn {
  background: #0284c7;
  border: 1px solid #0ea5e9;
  color: #ffffff;
  border-radius: 3px;
  padding: 2px 10px;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s;
}

.admin-elevate-btn:hover {
  background: #0369a1;
}

.ghost-link {
  background: none;
  border: 1px solid #f87171;
  color: #fecaca;
  border-radius: 3px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
}

/* 2. 上半部分：抓包数据表格 */
.iptool-upper {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 120px;
  max-height: calc(50% - 15px);
  border-bottom: 1px solid #333f52;
  overflow: hidden;
}

.table-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 12px;
  background: #1f2735;
  border-bottom: 1px solid #2d3748;
}

.quick-search {
  display: flex;
  align-items: center;
  gap: 6px;
}

.search-input {
  background: #141a24;
  border: 1px solid #333f52;
  border-radius: 4px;
  padding: 3px 8px;
  color: #e2e8f0;
  font-size: 12px;
  width: 260px;
}

.autoscroll-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #94a3b8;
  cursor: pointer;
}

.packet-table-wrapper {
  flex: 1;
  min-height: 0;
  max-height: 100%;
  overflow-y: auto;
  overflow-x: auto;
}

.packet-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  text-align: left;
}

.packet-table th {
  position: sticky;
  top: 0;
  background: #252d3d;
  color: #94a3b8;
  font-weight: 600;
  padding: 6px 8px;
  border-bottom: 1px solid #3b485e;
  border-right: 1px solid #2d3748;
  white-space: nowrap;
  z-index: 1;
}

.packet-row {
  border-bottom: 1px solid #283244;
  cursor: pointer;
  transition: background 0.1s;
}

.packet-row:hover {
  background: #2a3547;
}

.packet-row.active {
  background: #1d4ed8 !important;
  color: #ffffff !important;
}

.packet-row.active td {
  color: #ffffff !important;
}

.packet-table td {
  padding: 4px 8px;
  white-space: nowrap;
  border-right: 1px solid #283244;
}

/* 协议标签色系 */
.proto-tag {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 11px;
  font-weight: bold;
}

.proto-tag.tcp {
  background: rgba(59, 130, 246, 0.25);
  color: #93c5fd;
}

.proto-tag.udp {
  background: rgba(16, 185, 129, 0.25);
  color: #6ee7b7;
}

.proto-tag.icmp {
  background: rgba(245, 158, 11, 0.25);
  color: #fcd34d;
}

.empty-tip {
  padding: 40px;
  text-align: center;
  color: #64748b;
  font-size: 13px;
}

/* 3. 中间导航/概要条 */
.iptool-middle {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 5px 12px;
  background: var(--bg-header, #252d3d);
  border-top: 1px solid var(--border, #333f52);
  border-bottom: 1px solid var(--border, #333f52);
  color: var(--text, #e2e8f0);
  font-size: 12px;
  flex-shrink: 0;
}

.middle-nav {
  display: flex;
  align-items: center;
  gap: 4px;
}

.nav-btn {
  padding: 2px 8px;
  background: var(--bg-card, #1a202c);
  border: 1px solid var(--border, #3b485e);
  color: var(--text, #cbd5e1);
  border-radius: 3px;
  cursor: pointer;
  font-weight: bold;
}

.nav-btn:hover {
  background: #2d3748;
}

.middle-sep {
  color: #475569;
  margin: 0 4px;
}

.middle-summary {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: #93c5fd;
}

.middle-summary:hover .summary-text {
  text-decoration: underline;
}

.copy-tip {
  color: #4ade80;
  font-size: 11px;
}

.middle-views {
  display: flex;
  align-items: center;
  gap: 14px;
}

.view-checkbox {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #cbd5e1;
  cursor: pointer;
}

/* 4. 下半部分：双栏联动详情 */
.iptool-lower {
  display: flex;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.protocol-tree-panel {
  flex: 1;
  min-width: 320px;
  min-height: 0;
  border-right: 1px solid #333f52;
  display: flex;
  flex-direction: column;
  background: #1a202c;
  overflow: hidden;
}

.hexdump-panel {
  flex: 1.2;
  min-width: 380px;
  min-height: 0;
  display: flex;
  flex-direction: column;
  background: #161b22;
  overflow: hidden;
}

.hexdump-section {
  flex: 1.2;
  min-height: 0;
  display: flex;
  flex-direction: column;
  border-bottom: 1px solid #2d3748;
  overflow: hidden;
}

.payload-section {
  flex: 1;
  min-height: 0;
  max-height: 220px;
  display: flex;
  flex-direction: column;
  background: #181f2a;
  overflow: hidden;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 10px;
  background: #202736;
  border-bottom: 1px solid #2d3748;
  font-size: 11px;
  color: #94a3b8;
  font-weight: 600;
  flex-shrink: 0;
}

.payload-header {
  background: #1f2736;
}

.payload-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.payload-badge {
  background: #0369a1;
  color: #e0f2fe;
  padding: 1px 6px;
  border-radius: 10px;
  font-size: 10px;
  font-weight: bold;
}

.payload-header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.payload-format-tabs {
  display: flex;
  border: 1px solid #334155;
  border-radius: 4px;
  overflow: hidden;
}

.format-btn {
  padding: 2px 8px;
  background: #1e293b;
  border: none;
  color: #94a3b8;
  font-size: 11px;
  cursor: pointer;
  transition: all 0.1s;
}

.format-btn:hover {
  color: #e2e8f0;
}

.format-btn.active {
  background: #0284c7;
  color: #ffffff;
  font-weight: 600;
}

.copy-data-btn {
  padding: 2px 10px;
  background: #16a34a;
  border: 1px solid #22c55e;
  color: #ffffff;
  border-radius: 3px;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s;
}

.copy-data-btn:hover:not(:disabled) {
  background: #15803d;
}

.copy-data-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.copy-success-icon {
  color: #ffffff;
  font-weight: bold;
}

.payload-content {
  flex: 1;
  min-height: 0;
  display: flex;
  padding: 6px;
  background: #141a24;
  overflow: hidden;
}

.payload-textarea {
  width: 100%;
  height: 100%;
  max-height: 100%;
  overflow-y: auto;
  background: transparent;
  border: none;
  outline: none;
  resize: none;
  color: #e2e8f0;
  font-size: 12px;
  line-height: 1.5;
  padding: 4px;
  box-sizing: border-box;
}

.payload-textarea::placeholder {
  color: #475569;
}

.header-highlight-info {
  color: #38bdf8;
  font-size: 11px;
}

.tree-content, .hexdump-content {
  flex: 1;
  overflow-y: auto;
  padding: 6px 10px;
}

.tree-empty, .hexdump-empty {
  padding: 30px;
  text-align: center;
  color: #64748b;
  font-size: 12px;
}

/* 协议树样式 (经典 Win32 树视图风骨) */
.tree-item {
  margin-bottom: 3px;
}

.tree-node-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 3px 6px;
  border-radius: 3px;
  cursor: pointer;
  font-size: 12px;
  color: #cbd5e1;
  transition: background 0.1s, color 0.1s;
}

.tree-node-header:hover {
  background: #2d3748;
  color: #60a5fa;
}

.tree-node-header.selected,
.child-header.selected,
.tree-subchild-header.selected {
  background: #1e3a8a !important;
  color: #93c5fd !important;
  font-weight: 600;
}

.tree-expander {
  font-family: monospace;
  color: #94a3b8;
  font-weight: bold;
  font-size: 11px;
  user-select: none;
}

.tree-node-label {
  font-weight: 500;
}

.tree-children {
  padding-left: 18px;
  border-left: 1px dashed #334155;
  margin-left: 8px;
}

.tree-child-item {
  margin: 2px 0;
}

.child-header {
  font-size: 12px;
}

.tree-dot {
  color: #64748b;
  font-weight: bold;
}

.tree-child-label {
  color: #cbd5e1;
}

.tree-subchildren {
  padding-left: 16px;
  border-left: 1px dashed #334155;
  margin-left: 6px;
}

.tree-subchild-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 4px;
  font-size: 11px;
  color: #94a3b8;
  cursor: pointer;
  border-radius: 2px;
  transition: background 0.1s, color 0.1s;
}

.tree-subchild-header:hover {
  background: #252e40;
  color: #38bdf8;
}

/* Hex Dump 交互表格 */
.hexdump-table {
  display: flex;
  flex-direction: column;
  font-size: 12px;
  line-height: 20px;
}

.dump-row {
  display: flex;
  align-items: center;
  white-space: nowrap;
  padding: 1px 0;
}

.dump-offset {
  color: #64748b;
  width: 48px;
  flex-shrink: 0;
  user-select: none;
}

.dump-hex-col {
  display: flex;
  align-items: center;
  gap: 3px;
  margin-right: 14px;
}

.hex-byte {
  display: inline-block;
  width: 20px;
  text-align: center;
  color: #cbd5e1;
  border-radius: 2px;
  cursor: pointer;
  transition: background 0.08s, color 0.08s;
}

.hex-byte:hover:not(.empty) {
  background: #334155;
  color: #ffffff;
}

.hex-gap {
  width: 8px;
}

.dump-ascii-col {
  display: flex;
  align-items: center;
}

.ascii-fence {
  color: #475569;
  user-select: none;
}

.ascii-char {
  display: inline-block;
  width: 8.5px;
  text-align: center;
  color: #94a3b8;
  border-radius: 2px;
  cursor: pointer;
  transition: background 0.08s, color 0.08s;
}

.ascii-char:hover:not(.empty) {
  background: #334155;
  color: #ffffff;
}

/* 核心联动高亮样式：醒目蓝色背景与白色文本 */
.hex-byte.highlighted {
  background: #0284c7 !important;
  color: #ffffff !important;
  font-weight: 700;
  box-shadow: 0 0 3px rgba(2, 132, 199, 0.6);
}

.ascii-char.highlighted {
  background: #0284c7 !important;
  color: #ffffff !important;
  font-weight: 700;
}

.hex-byte.empty, .ascii-char.empty {
  visibility: hidden;
  pointer-events: none;
}

/* 5. 底部状态栏 */
.iptool-statusbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 12px;
  background: #252d3d;
  border-top: 1px solid #333f52;
  font-size: 11px;
  color: #94a3b8;
  flex-shrink: 0;
}

.status-left, .status-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-indicator {
  color: #64748b;
  font-size: 14px;
}

.status-indicator.active {
  color: #22c55e;
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0% { opacity: 0.5; }
  50% { opacity: 1; }
  100% { opacity: 0.5; }
}

.status-nic-tag {
  background: #1e293b;
  padding: 1px 6px;
  border-radius: 3px;
  color: #38bdf8;
}

.stat-item b {
  color: #e2e8f0;
}

/* 6. 过滤弹窗 (Modal) */
.filter-modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
}

.filter-dialog {
  width: 780px;
  max-width: 95vw;
  background: #1e2430;
  border: 1px solid #3b485e;
  border-radius: 8px;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.5), 0 10px 10px -5px rgba(0, 0, 0, 0.4);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  background: #252d3d;
  border-bottom: 1px solid #333f52;
}

.dialog-title {
  font-weight: 600;
  font-size: 14px;
  color: #f1f5f9;
}

.dialog-close {
  background: none;
  border: none;
  color: #94a3b8;
  font-size: 16px;
  cursor: pointer;
}

.dialog-close:hover {
  color: #f87171;
}

.dialog-body {
  display: flex;
  height: 420px;
}

.dialog-nav {
  width: 160px;
  background: #181f2a;
  border-right: 1px solid #333f52;
  display: flex;
  flex-direction: column;
  padding: 8px 0;
}

.nav-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  background: none;
  border: none;
  color: #94a3b8;
  font-size: 13px;
  cursor: pointer;
  text-align: left;
  border-left: 3px solid transparent;
}

.nav-item:hover {
  background: #202838;
  color: #e2e8f0;
}

.nav-item.active {
  background: #252e40;
  color: #38bdf8;
  border-left-color: #38bdf8;
  font-weight: 600;
}

.nav-badge {
  background: #0284c7;
  color: #fff;
  border-radius: 8px;
  padding: 1px 6px;
  font-size: 10px;
}

.dialog-content {
  flex: 1;
  padding: 14px;
  overflow-y: auto;
  background: #1e2430;
}

/* 模式单选 */
.mode-selector {
  display: flex;
  gap: 20px;
  margin-bottom: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid #2d3748;
}

.radio-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  cursor: pointer;
  color: #e2e8f0;
}

/* 端口过滤三栏布局 */
.port-grid {
  display: flex;
  gap: 12px;
  height: 310px;
}

.grid-col {
  display: flex;
  flex-direction: column;
}

.rules-col {
  flex: 1.2;
}

.input-col {
  flex: 1.1;
  justify-content: center;
}

.presets-col {
  flex: 1.5;
}

.col-title {
  font-size: 11px;
  color: #94a3b8;
  margin-bottom: 6px;
  font-weight: 600;
}

.rules-box, .presets-box {
  flex: 1;
  background: #141a24;
  border: 1px solid #333f52;
  border-radius: 4px;
  overflow-y: auto;
  padding: 4px;
}

.rule-item {
  padding: 5px 8px;
  font-size: 12px;
  border-radius: 3px;
  cursor: pointer;
  margin-bottom: 2px;
}

.rule-item:hover {
  background: #252e40;
}

.rule-item.selected {
  background: #0284c7;
  color: #fff;
}

.rule-empty {
  padding: 20px;
  text-align: center;
  color: #64748b;
  font-size: 11px;
}

.col-actions {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}

.input-fieldset {
  background: #18202c;
  border: 1px solid #2d3748;
  border-radius: 6px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.field-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.field-label {
  font-size: 12px;
  color: #cbd5e1;
}

.port-num-input {
  width: 90px;
  padding: 4px 6px;
  background: #141a24;
  border: 1px solid #333f52;
  border-radius: 4px;
  color: #f8fafc;
  font-size: 12px;
}

.range-checkbox {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #94a3b8;
  cursor: pointer;
}

.add-btn {
  margin-top: 6px;
  width: 100%;
}

.presets-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11px;
}

.presets-table th {
  background: #1e2430;
  padding: 4px 6px;
  text-align: left;
  color: #64748b;
  border-bottom: 1px solid #2d3748;
}

.preset-row {
  cursor: pointer;
  border-bottom: 1px solid #1a222e;
}

.preset-row:hover {
  background: #252e40;
  color: #38bdf8;
}

.preset-row td {
  padding: 3px 6px;
}

.pcol-port {
  font-weight: bold;
  color: #93c5fd;
  width: 55px;
}

/* IPTool 数据块匹配面板精准样式 (像素级复刻经典界面) */
.iptool-datablock-panel {
  display: flex;
  flex-direction: column;
}

.iptool-blue-banner {
  background: linear-gradient(90deg, #0056c7 0%, #0078d7 100%);
  color: #ffffff;
  font-weight: bold;
  font-size: 13px;
  padding: 5px 12px;
  margin-bottom: 12px;
  border-radius: 2px;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.2);
}

.iptool-mode-row {
  display: flex;
  align-items: center;
  gap: 28px;
  margin-bottom: 12px;
  padding-left: 4px;
}

.iptool-radio {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #e2e8f0;
  cursor: pointer;
}

.iptool-radio.small {
  font-size: 11px;
}

.iptool-radio input[type="radio"] {
  accent-color: #0078d7;
  cursor: pointer;
}

.iptool-db-header {
  display: flex;
  align-items: center;
  font-size: 12px;
  color: #e2e8f0;
  margin-bottom: 6px;
  font-weight: 500;
  user-select: none;
}

.db-hdr-offset {
  width: 78px;
  text-align: left;
  padding-left: 2px;
}

.db-hdr-hex {
  width: 220px;
  text-align: left;
  padding-left: 26px;
}

.db-hdr-text {
  flex: 1;
  text-align: left;
  padding-left: 10px;
}

.db-hdr-len {
  width: 50px;
  text-align: center;
}

.iptool-slots-wrapper {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.iptool-slot-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.iptool-offset-input {
  width: 72px;
  height: 28px;
  padding: 2px 6px;
  background: #ffffff;
  color: #0f172a;
  border: 1px solid #7a8a9e;
  border-radius: 2px;
  font-size: 12px;
  outline: none;
  margin-top: 2px;
}

.iptool-offset-input:focus {
  border-color: #0078d7;
}

.iptool-dark-box {
  flex: 1;
  min-height: 32px;
  max-height: 96px;
  background: #000028;
  border: 1px solid #4a5c78;
  border-radius: 2px;
  display: flex;
  align-items: flex-start;
  padding: 5px 6px;
  gap: 8px;
  box-shadow: inset 0 1px 3px rgba(0, 0, 0, 0.7);
  overflow-y: auto;
}

.dark-line-col {
  display: flex;
  flex-direction: column;
  width: 34px;
  flex-shrink: 0;
  user-select: none;
}

.dark-line-num {
  color: #5599ff;
  font-size: 12px;
  height: 20px;
  line-height: 20px;
  padding-left: 2px;
  letter-spacing: 0.5px;
}

.dark-hex-textarea {
  width: 210px;
  flex-shrink: 0;
  height: auto;
  min-height: 20px;
  background: transparent;
  border: none;
  color: #ffffff;
  font-size: 12px;
  line-height: 20px;
  letter-spacing: 1px;
  outline: none;
  resize: none;
  padding: 0;
  margin: 0;
  overflow: hidden;
  white-space: pre;
}

.dark-text-textarea {
  flex: 1;
  min-width: 80px;
  height: auto;
  min-height: 20px;
  background: transparent;
  border: none;
  color: #6ee7b7;
  font-size: 12px;
  line-height: 20px;
  letter-spacing: 1px;
  outline: none;
  resize: none;
  padding: 0;
  margin: 0;
  overflow: hidden;
  white-space: pre;
}

.dark-scrollbar-mock {
  width: 16px;
  height: 24px;
  background: #232c3d;
  border-left: 1px solid #334155;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: center;
  font-size: 7px;
  color: #94a3b8;
  user-select: none;
  cursor: pointer;
  flex-shrink: 0;
  margin-left: auto;
}

.scroll-arrow {
  line-height: 1;
  padding: 1px 0;
}

.scroll-track {
  flex: 1;
  width: 100%;
  background: #19212d;
}

.iptool-len-input {
  width: 44px;
  height: 28px;
  background: #ffffff;
  color: #0f172a;
  border: 1px solid #7a8a9e;
  border-radius: 2px;
  font-size: 12px;
  text-align: center;
  outline: none;
}

.iptool-connector-row {
  display: flex;
  justify-content: center;
  margin: 1px 0;
}

.connector-box {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 2px 20px;
  background: #182232;
  border: 1px solid #334259;
  border-radius: 3px;
}

.iptool-note-text {
  margin-top: 14px;
  font-size: 12px;
  color: #cbd5e1;
  line-height: 1.5;
  padding-left: 2px;
}

/* 简易面板占位符 (协议过滤 / IP过滤 / 数据区大小 / 结束条件) */
.simple-panel {
  padding: 6px;
}

.simple-placeholder {
  margin-top: 10px;
  padding: 18px;
  background: #18202c;
  border: 1px solid #2d3748;
  border-radius: 6px;
  font-size: 12px;
  color: #94a3b8;
  line-height: 1.7;
}

/* 网卡列表卡片 */
.nic-panel .panel-banner {
  font-size: 12px;
  color: #94a3b8;
  margin-bottom: 12px;
}

.nic-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 300px;
  overflow-y: auto;
}

.nic-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  background: #18202c;
  border: 1px solid #2d3748;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
}

.nic-card:hover {
  background: #232c3d;
  border-color: #3b485e;
}

.nic-card.selected {
  background: #1d3356;
  border-color: #38bdf8;
}

.nic-card-name {
  font-weight: 600;
  font-size: 13px;
  color: #f1f5f9;
}

.nic-card-ip {
  color: #38bdf8;
  font-size: 12px;
}

.nic-card-mac {
  color: #64748b;
  font-size: 11px;
}

/* 弹窗底部操作栏 */
.dialog-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  background: #252d3d;
  border-top: 1px solid #333f52;
}

.footer-left, .footer-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.iptool-dialog-btn {
  padding: 4px 16px;
  min-width: 72px;
  height: 28px;
  background: #2a3447;
  border: 1px solid #4a5c78;
  color: #f1f5f9;
  border-radius: 3px;
  font-size: 12px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
}

.iptool-dialog-btn:hover {
  background: #36445c;
  border-color: #607394;
}

.iptool-dialog-btn.ghost {
  background: none;
  border-color: transparent;
  color: #94a3b8;
}

.iptool-dialog-btn.ghost:hover {
  color: #e2e8f0;
  background: #1f2735;
}

.iptool-btn-primary {
  background: #0284c7;
  border-color: #38bdf8;
  color: #ffffff;
  font-weight: 600;
}

.iptool-btn-primary:hover {
  background: #0369a1;
}

/* ==================== 统一现代浅色主题 (Theme: Light / Classic) ==================== */
.iptool-container.theme-light,
.iptool-container.theme-classic {
  background: #ffffff;
  color: #0f172a;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
}

/* 顶部工具栏 */
.iptool-container.theme-light .iptool-toolbar,
.iptool-container.theme-classic .iptool-toolbar {
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.iptool-container.theme-light .action-btn,
.iptool-container.theme-classic .action-btn {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #0f172a;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
  font-weight: 500;
  white-space: nowrap;
}

.iptool-container.theme-light .action-btn:disabled,
.iptool-container.theme-classic .action-btn:disabled {
  background: #f8fafc;
  border-color: #e2e8f0;
  color: #64748b;
  opacity: 0.6;
}

.iptool-container.theme-light .action-btn:hover:not(:disabled),
.iptool-container.theme-classic .action-btn:hover:not(:disabled) {
  background: #f1f5f9;
  border-color: #94a3b8;
  color: #0f172a;
}

.iptool-container.theme-light .start-btn,
.iptool-container.theme-classic .start-btn {
  background: #ecfdf5;
  border-color: #059669;
  color: #047857;
  font-weight: 600;
}

.iptool-container.theme-light .start-btn:hover:not(:disabled),
.iptool-container.theme-classic .start-btn:hover:not(:disabled) {
  background: #d1fae5;
  border-color: #047857;
  color: #065f46;
}

.iptool-container.theme-light .stop-btn:not(:disabled),
.iptool-container.theme-classic .stop-btn:not(:disabled) {
  background: #fef2f2;
  border-color: #dc2626;
  color: #b91c1c;
  font-weight: 600;
}

.iptool-container.theme-light .stop-btn:hover:not(:disabled),
.iptool-container.theme-classic .stop-btn:hover:not(:disabled) {
  background: #fee2e2;
  border-color: #b91c1c;
}

.iptool-container.theme-light .filter-btn,
.iptool-container.theme-classic .filter-btn {
  border-color: #3b82f6;
  color: #1d4ed8;
  background: #eff6ff;
  font-weight: 600;
}

.iptool-container.theme-light .filter-btn:hover,
.iptool-container.theme-classic .filter-btn:hover {
  background: #dbeafe;
  border-color: #2563eb;
}

.iptool-container.theme-light .divider,
.iptool-container.theme-classic .divider {
  background: #cbd5e1;
}

.iptool-container.theme-light .nic-selector,
.iptool-container.theme-classic .nic-selector {
  color: #0f172a;
  font-weight: 600;
  white-space: nowrap;
}

.iptool-container.theme-light .nic-select,
.iptool-container.theme-classic .nic-select {
  background: #ffffff;
  color: #0f172a;
  border: 1px solid #cbd5e1;
}

.iptool-container.theme-light .mock-btn,
.iptool-container.theme-classic .mock-btn {
  background: #f0f9ff;
  border: 1px dashed #0284c7;
  color: #0284c7;
  font-weight: 600;
  white-space: nowrap;
}

.iptool-container.theme-light .mock-btn:hover,
.iptool-container.theme-classic .mock-btn:hover {
  background: #e0f2fe;
  border-color: #0369a1;
}

.iptool-container.theme-light .admin-notice,
.iptool-container.theme-classic .admin-notice {
  background: #fef9c3;
  border: 1px solid #fde047;
  color: #854d0e;
  white-space: nowrap;
}

.iptool-container.theme-light .admin-notice.clickable,
.iptool-container.theme-classic .admin-notice.clickable {
  background: #e0f2fe;
  border-color: #38bdf8;
  color: #0369a1;
  font-weight: 600;
  white-space: nowrap;
}

.iptool-container.theme-light .admin-active,
.iptool-container.theme-classic .admin-active {
  background: #dcfce7;
  border-color: #86efac;
  color: #15803d;
  white-space: nowrap;
}

/* 上半部分：抓包数据表格 */
.iptool-container.theme-light .iptool-upper,
.iptool-container.theme-classic .iptool-upper {
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
}

.iptool-container.theme-light .table-tools,
.iptool-container.theme-classic .table-tools {
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.iptool-container.theme-light .search-input,
.iptool-container.theme-classic .search-input {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #0f172a;
}

.iptool-container.theme-light .search-input:focus,
.iptool-container.theme-classic .search-input:focus {
  border-color: #2563eb;
}

.iptool-container.theme-light .autoscroll-toggle,
.iptool-container.theme-classic .autoscroll-toggle {
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .empty-tip,
.iptool-container.theme-classic .empty-tip {
  color: #334155;
  font-weight: 500;
}

.iptool-container.theme-light .packet-table-wrapper,
.iptool-container.theme-classic .packet-table-wrapper {
  background: #ffffff;
}

.iptool-container.theme-light .packet-table,
.iptool-container.theme-classic .packet-table {
  background: #ffffff;
  color: #0f172a;
}

.iptool-container.theme-light .packet-table th,
.iptool-container.theme-classic .packet-table th {
  background: #f1f5f9;
  color: #0f172a;
  font-weight: 700;
  border-bottom: 1px solid #cbd5e1;
  border-right: 1px solid #e2e8f0;
}

.iptool-container.theme-light .packet-row,
.iptool-container.theme-classic .packet-row {
  border-bottom: 1px solid #f1f5f9;
  color: #0f172a;
  background: #ffffff;
}

.iptool-container.theme-light .packet-row:nth-child(even),
.iptool-container.theme-classic .packet-row:nth-child(even) {
  background: #fbfcfe;
}

.iptool-container.theme-light .packet-row:hover,
.iptool-container.theme-classic .packet-row:hover {
  background: #eff6ff;
}

.iptool-container.theme-light .packet-row.active,
.iptool-container.theme-classic .packet-row.active {
  background: #2563eb !important;
  color: #ffffff !important;
}

.iptool-container.theme-light .packet-row.active td,
.iptool-container.theme-classic .packet-row.active td {
  color: #ffffff !important;
  border-right-color: #3b82f6;
}

.iptool-container.theme-light .packet-row.active .proto-tag,
.iptool-container.theme-classic .packet-row.active .proto-tag {
  background: rgba(255, 255, 255, 0.25) !important;
  color: #ffffff !important;
}

.iptool-container.theme-light .packet-table td,
.iptool-container.theme-classic .packet-table td {
  border-right: 1px solid #f1f5f9;
}

/* 中间控制栏 */
.iptool-container.theme-light .iptool-middle,
.iptool-container.theme-classic .iptool-middle {
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
  border-bottom: 1px solid #e2e8f0;
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .nav-btn,
.iptool-container.theme-classic .nav-btn {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #0f172a;
  font-weight: 600;
}

.iptool-container.theme-light .nav-btn:hover,
.iptool-container.theme-classic .nav-btn:hover {
  background: #f1f5f9;
  color: #2563eb;
}

.iptool-container.theme-light .middle-summary,
.iptool-container.theme-classic .middle-summary {
  color: #0369a1;
  font-weight: 600;
}

.iptool-container.theme-light .middle-sep,
.iptool-container.theme-classic .middle-sep {
  color: #cbd5e1;
}

.iptool-container.theme-light .view-checkbox,
.iptool-container.theme-classic .view-checkbox {
  color: #0f172a;
  font-weight: 500;
}

/* 下半部分：双栏联动详情 */
.iptool-container.theme-light .iptool-lower,
.iptool-container.theme-classic .iptool-lower {
  background: #ffffff;
}

.iptool-container.theme-light .protocol-tree-panel,
.iptool-container.theme-classic .protocol-tree-panel {
  background: #ffffff;
  border-right: 1px solid #e2e8f0;
}

.iptool-container.theme-light .panel-header,
.iptool-container.theme-classic .panel-header {
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
  color: #0f172a;
}

.iptool-container.theme-light .header-title,
.iptool-container.theme-classic .header-title {
  color: #0f172a;
  font-weight: 600;
}

.iptool-container.theme-light .header-tip,
.iptool-container.theme-classic .header-tip {
  color: #334155;
  font-weight: 500;
}

.iptool-container.theme-light .tree-content,
.iptool-container.theme-classic .tree-content {
  background: #ffffff;
}

.iptool-container.theme-light .tree-empty,
.iptool-container.theme-classic .tree-empty {
  color: #334155;
  font-weight: 500;
}

.iptool-container.theme-light .tree-node-header,
.iptool-container.theme-classic .tree-node-header {
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .tree-node-header:hover,
.iptool-container.theme-classic .tree-node-header:hover {
  background: #f1f5f9;
  color: #2563eb;
}

.iptool-container.theme-light .tree-node-header.selected,
.iptool-container.theme-classic .tree-node-header.selected,
.iptool-container.theme-light .child-header.selected,
.iptool-container.theme-classic .child-header.selected,
.iptool-container.theme-light .tree-subchild-header.selected,
.iptool-container.theme-classic .tree-subchild-header.selected {
  background: #2563eb !important;
  color: #ffffff !important;
}

.iptool-container.theme-light .tree-expander,
.iptool-container.theme-classic .tree-expander {
  color: #0284c7;
}

.iptool-container.theme-light .tree-children,
.iptool-container.theme-classic .tree-children {
  border-left: 1px dashed #cbd5e1;
}

.iptool-container.theme-light .tree-child-label,
.iptool-container.theme-classic .tree-child-label {
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .tree-subchildren,
.iptool-container.theme-classic .tree-subchildren {
  border-left: 1px dashed #cbd5e1;
}

.iptool-container.theme-light .tree-subchild-header,
.iptool-container.theme-classic .tree-subchild-header {
  color: #1e293b;
  font-weight: 500;
}

.iptool-container.theme-light .tree-subchild-header:hover,
.iptool-container.theme-classic .tree-subchild-header:hover {
  background: #f1f5f9;
  color: #2563eb;
}

/* 十六进制与文本对照区 */
.iptool-container.theme-light .hexdump-panel,
.iptool-container.theme-classic .hexdump-panel {
  background: #ffffff;
}

.iptool-container.theme-light .hexdump-section,
.iptool-container.theme-classic .hexdump-section {
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
}

.iptool-container.theme-light .hexdump-content,
.iptool-container.theme-classic .hexdump-content {
  background: #ffffff;
}

.iptool-container.theme-light .hexdump-empty,
.iptool-container.theme-classic .hexdump-empty {
  color: #334155;
  font-weight: 500;
}

.iptool-container.theme-light .dump-offset,
.iptool-container.theme-classic .dump-offset {
  color: #0369a1;
  font-weight: 600;
}

.iptool-container.theme-light .hex-byte,
.iptool-container.theme-classic .hex-byte {
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .hex-byte:hover:not(.empty),
.iptool-container.theme-classic .hex-byte:hover:not(.empty) {
  background: #dbeafe;
  color: #1d4ed8;
}

.iptool-container.theme-light .hex-byte.highlighted,
.iptool-container.theme-classic .hex-byte.highlighted {
  background: #2563eb !important;
  color: #ffffff !important;
}

.iptool-container.theme-light .ascii-fence,
.iptool-container.theme-classic .ascii-fence {
  color: #94a3b8;
}

.iptool-container.theme-light .ascii-char,
.iptool-container.theme-classic .ascii-char {
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .ascii-char:hover:not(.empty),
.iptool-container.theme-classic .ascii-char:hover:not(.empty) {
  background: #dbeafe;
  color: #1d4ed8;
}

.iptool-container.theme-light .ascii-char.highlighted,
.iptool-container.theme-classic .ascii-char.highlighted {
  background: #2563eb !important;
  color: #ffffff !important;
}

.iptool-container.theme-light .header-highlight-info,
.iptool-container.theme-classic .header-highlight-info {
  color: #0284c7;
}

/* 应用层数据区 (Data / Payload) */
.iptool-container.theme-light .payload-section,
.iptool-container.theme-classic .payload-section {
  background: #ffffff;
}

.iptool-container.theme-light .payload-header,
.iptool-container.theme-classic .payload-header {
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.iptool-container.theme-light .payload-badge,
.iptool-container.theme-classic .payload-badge {
  background: #dbeafe;
  color: #1d4ed8;
}

.iptool-container.theme-light .payload-format-tabs,
.iptool-container.theme-classic .payload-format-tabs {
  border: 1px solid #cbd5e1;
  background: #ffffff;
}

.iptool-container.theme-light .format-btn,
.iptool-container.theme-classic .format-btn {
  background: #ffffff;
  color: #1e293b;
  font-weight: 500;
}

.iptool-container.theme-light .format-btn:hover,
.iptool-container.theme-classic .format-btn:hover {
  background: #f1f5f9;
  color: #0f172a;
}

.iptool-container.theme-light .format-btn.active,
.iptool-container.theme-classic .format-btn.active {
  background: #2563eb;
  color: #ffffff;
}

.iptool-container.theme-light .copy-data-btn,
.iptool-container.theme-classic .copy-data-btn {
  background: #16a34a;
  border: 1px solid #15803d;
  color: #ffffff;
}

.iptool-container.theme-light .copy-data-btn:disabled,
.iptool-container.theme-classic .copy-data-btn:disabled {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #64748b;
  opacity: 1;
}

.iptool-container.theme-light .copy-data-btn:hover:not(:disabled),
.iptool-container.theme-classic .copy-data-btn:hover:not(:disabled) {
  background: #15803d;
}

.iptool-container.theme-light .payload-content,
.iptool-container.theme-classic .payload-content {
  background: #ffffff;
}

.iptool-container.theme-light .payload-textarea,
.iptool-container.theme-classic .payload-textarea {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 4px;
  color: #0f172a;
}

.iptool-container.theme-light .payload-textarea::placeholder,
.iptool-container.theme-classic .payload-textarea::placeholder {
  color: #94a3b8;
}

/* 底部状态栏 */
.iptool-container.theme-light .iptool-statusbar,
.iptool-container.theme-classic .iptool-statusbar {
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
  color: #0f172a;
  font-weight: 500;
}

.iptool-container.theme-light .status-nic-tag,
.iptool-container.theme-classic .status-nic-tag {
  background: #e0f2fe;
  color: #0369a1;
  font-weight: 600;
}

.iptool-container.theme-light .stat-item b,
.iptool-container.theme-classic .stat-item b {
  color: #0f172a;
  font-weight: 700;
}

/* 捕包过滤弹窗 */
.filter-dialog.theme-light,
.filter-dialog.theme-classic {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  box-shadow: 0 16px 36px rgba(15, 23, 42, 0.15);
  color: #0f172a;
}

.filter-dialog.theme-light .dialog-header,
.filter-dialog.theme-classic .dialog-header {
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
}

.filter-dialog.theme-light .dialog-title,
.filter-dialog.theme-classic .dialog-title {
  color: #0f172a;
  font-weight: 600;
}

.filter-dialog.theme-light .dialog-nav,
.filter-dialog.theme-classic .dialog-nav {
  background: #f1f5f9;
  border-right: 1px solid #e2e8f0;
}

.filter-dialog.theme-light .nav-item,
.filter-dialog.theme-classic .nav-item {
  color: #1e293b;
  font-weight: 500;
}

.filter-dialog.theme-light .nav-item:hover,
.filter-dialog.theme-classic .nav-item:hover {
  background: #e2e8f0;
}

.filter-dialog.theme-light .nav-item.active,
.filter-dialog.theme-classic .nav-item.active {
  background: #ffffff;
  color: #2563eb;
  border-left-color: #2563eb;
}

.filter-dialog.theme-light .dialog-content,
.filter-dialog.theme-classic .dialog-content {
  background: #ffffff;
  color: #0f172a;
}

.filter-dialog.theme-light .rules-box,
.filter-dialog.theme-light .presets-box,
.filter-dialog.theme-classic .rules-box,
.filter-dialog.theme-classic .presets-box {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.filter-dialog.theme-light .rule-item,
.filter-dialog.theme-classic .rule-item {
  color: #0f172a;
}

.filter-dialog.theme-light .rule-item:hover,
.filter-dialog.theme-classic .rule-item:hover {
  background: #e2e8f0;
}

.filter-dialog.theme-light .rule-item.selected,
.filter-dialog.theme-classic .rule-item.selected {
  background: #2563eb;
  color: #ffffff;
}

.filter-dialog.theme-light .presets-table th,
.filter-dialog.theme-classic .presets-table th {
  background: #f1f5f9;
  color: #334155;
  border-bottom: 1px solid #cbd5e1;
}

.filter-dialog.theme-light .preset-row,
.filter-dialog.theme-classic .preset-row {
  border-bottom: 1px solid #f1f5f9;
  color: #0f172a;
}

.filter-dialog.theme-light .preset-row:hover,
.filter-dialog.theme-classic .preset-row:hover {
  background: #f1f5f9;
}

.filter-dialog.theme-light .pcol-port,
.filter-dialog.theme-classic .pcol-port {
  color: #2563eb;
}

.filter-dialog.theme-light .input-fieldset,
.filter-dialog.theme-classic .input-fieldset {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.filter-dialog.theme-light .field-label,
.filter-dialog.theme-light .range-checkbox,
.filter-dialog.theme-light .radio-label,
.filter-dialog.theme-light .iptool-radio,
.filter-dialog.theme-classic .field-label,
.filter-dialog.theme-classic .range-checkbox,
.filter-dialog.theme-classic .radio-label,
.filter-dialog.theme-classic .iptool-radio {
  color: #0f172a;
}

.filter-dialog.theme-light .port-num-input,
.filter-dialog.theme-light .filter-text-input,
.filter-dialog.theme-classic .port-num-input,
.filter-dialog.theme-classic .filter-text-input {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #0f172a;
}

.filter-dialog.theme-light .dialog-footer,
.filter-dialog.theme-classic .dialog-footer {
  background: #f8fafc;
  border-top: 1px solid #e2e8f0;
}

.filter-dialog.theme-light .iptool-dialog-btn,
.filter-dialog.theme-classic .iptool-dialog-btn {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #334155;
}

.filter-dialog.theme-light .iptool-dialog-btn:hover,
.filter-dialog.theme-classic .iptool-dialog-btn:hover {
  background: #f1f5f9;
  border-color: #94a3b8;
}

.filter-dialog.theme-light .iptool-dialog-btn.iptool-btn-primary,
.filter-dialog.theme-classic .iptool-dialog-btn.iptool-btn-primary {
  background: #2563eb;
  border-color: #1d4ed8;
  color: #ffffff;
}

/* 数据块过滤在浅色/经典主题下的适配 */
.filter-dialog.theme-light .iptool-db-header,
.filter-dialog.theme-classic .iptool-db-header {
  color: #475569;
}

.filter-dialog.theme-light .iptool-offset-input,
.filter-dialog.theme-classic .iptool-offset-input {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #0f172a;
}
.filter-dialog.theme-light .iptool-offset-input:focus,
.filter-dialog.theme-classic .iptool-offset-input:focus {
  border-color: #2563eb;
}

.filter-dialog.theme-light .iptool-dark-box,
.filter-dialog.theme-classic .iptool-dark-box {
  background: #f8fafc;
  border: 1px solid #cbd5e1;
  box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.05);
}

.filter-dialog.theme-light .dark-line-num,
.filter-dialog.theme-classic .dark-line-num {
  color: #2563eb;
  font-weight: 600;
}

.filter-dialog.theme-light .dark-hex-textarea,
.filter-dialog.theme-classic .dark-hex-textarea {
  color: #0f172a;
}
.filter-dialog.theme-light .dark-hex-textarea::placeholder,
.filter-dialog.theme-classic .dark-hex-textarea::placeholder {
  color: #94a3b8;
}

.filter-dialog.theme-light .dark-text-textarea,
.filter-dialog.theme-classic .dark-text-textarea {
  color: #047857;
  font-weight: 500;
}
.filter-dialog.theme-light .dark-text-textarea::placeholder,
.filter-dialog.theme-classic .dark-text-textarea::placeholder {
  color: #94a3b8;
}

.filter-dialog.theme-light .dark-scrollbar-mock,
.filter-dialog.theme-classic .dark-scrollbar-mock {
  background: #f1f5f9;
  border-left: 1px solid #cbd5e1;
  color: #64748b;
}

.filter-dialog.theme-light .scroll-track,
.filter-dialog.theme-classic .scroll-track {
  background: #e2e8f0;
}

.filter-dialog.theme-light .iptool-len-input,
.filter-dialog.theme-classic .iptool-len-input {
  background: #f8fafc;
  border: 1px solid #cbd5e1;
  color: #0f172a;
}

.filter-dialog.theme-light .connector-box,
.filter-dialog.theme-classic .connector-box {
  background: #f1f5f9;
  border: 1px solid #cbd5e1;
}

.filter-dialog.theme-light .connector-box .iptool-radio,
.filter-dialog.theme-classic .connector-box .iptool-radio {
  color: #334155;
}

.filter-dialog.theme-light .iptool-note-text,
.filter-dialog.theme-classic .iptool-note-text {
  color: #64748b;
}
</style>
