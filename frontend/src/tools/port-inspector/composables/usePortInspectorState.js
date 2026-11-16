// usePortInspectorState.js: 端口监控数据加载、定时轮询、过滤统计与排序核心状态管理
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'

export function usePortInspectorState() {
  const { showToast } = useToast()

  const loading = ref(false)
  const rawPortItems = ref([])
  const executionMs = ref(0)

  // 过滤筛选状态
  const keyword = ref('')
  const protocolFilter = ref('ALL') // ALL | TCP | UDP
  const stateFilter = ref('ALL')    // ALL | LISTENING | ESTABLISHED
  const autoRefresh = ref(false)
  let timer = null
  let isMounted = false

  // 分页状态与安全渲染控制（防止海量连接卡死浏览器）
  const page = ref(1)
  const pageSize = ref(50) // 20 | 50 | 100 | 200 | 0 (全部)

  // 监听过滤与排序变动重置分页
  watch([keyword, protocolFilter, stateFilter], () => {
    page.value = 1
  })

  // 统计信息：基于当前筛选匹配结果实时统计
  const stats = computed(() => {
    let listening = 0
    let established = 0
    for (const item of portItems.value) {
      if (item.state === 'LISTENING') listening++
      else if (item.state === 'ESTABLISHED') established++
    }
    return {
      total: rawPortItems.value.length,
      listening,
      established,
    }
  })

  // 排序状态与处理
  const sortField = ref('localPort') // 'protocol' | 'localPort' | 'foreignAddr' | 'state' | 'pid' | 'processName'
  const sortOrder = ref('asc')       // 'asc' | 'desc'

  function handleSort(field) {
    if (sortField.value === field) {
      sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
    } else {
      sortField.value = field
      sortOrder.value = 'asc'
    }
    page.value = 1
  }

  // 响应式即时过滤与排序：0ms 延迟过滤并根据用户指定列排序
  const portItems = computed(() => {
    const kw = keyword.value.trim().toLowerCase()
    const cleanKw = kw.startsWith(':') ? kw.slice(1) : kw
    const proto = protocolFilter.value
    const st = stateFilter.value

    const list = rawPortItems.value.filter((item) => {
      // 协议筛选
      if (proto !== 'ALL' && item.protocol !== proto) return false

      // 状态筛选
      if (st !== 'ALL' && item.state !== st) return false

      // 关键字筛选
      if (kw) {
        const portStr = String(item.localPort)
        const portMatch = portStr === cleanKw || portStr.includes(cleanKw)
        const localMatch = (item.localAddr || '').toLowerCase().includes(kw)
        const foreignMatch = (item.foreignAddr || '').toLowerCase().includes(kw)
        const nameMatch = (item.processName || '').toLowerCase().includes(kw)
        const pidStr = String(item.pid)
        const pidMatch = pidStr === cleanKw || pidStr.includes(cleanKw)

        if (!portMatch && !localMatch && !foreignMatch && !nameMatch && !pidMatch) {
          return false
        }
      }
      return true
    })

    // 列排序
    const field = sortField.value
    const factor = sortOrder.value === 'desc' ? -1 : 1
    return list.sort((a, b) => {
      let valA = a[field]
      let valB = b[field]

      if (field === 'localPort' || field === 'pid') {
        valA = Number(valA) || 0
        valB = Number(valB) || 0
        if (valA === valB) {
          return a.localPort - b.localPort
        }
        return (valA - valB) * factor
      }

      const strA = String(valA || '').toLowerCase()
      const strB = String(valB || '').toLowerCase()
      const cmp = strA.localeCompare(strB)
      if (cmp === 0) {
        return a.localPort - b.localPort
      }
      return cmp * factor
    })
  })

  // 分页计算与当前页切片
  const totalPages = computed(() => {
    if (pageSize.value <= 0) return 1
    return Math.max(1, Math.ceil(portItems.value.length / pageSize.value))
  })

  const paginatedPortItems = computed(() => {
    if (pageSize.value <= 0) return portItems.value
    const start = (page.value - 1) * pageSize.value
    return portItems.value.slice(start, start + pageSize.value)
  })

  function handlePageChange(newPage) {
    if (newPage < 1) newPage = 1
    if (newPage > totalPages.value) newPage = totalPages.value
    page.value = newPage
  }

  function handlePageSizeChange(newSize) {
    pageSize.value = Number(newSize)
    page.value = 1
  }

  // 获取端口列表（支持静默轮询与带动画的手动刷新）
  async function fetchPorts(isSilent = false) {
    if (!isMounted) return
    const startTime = Date.now()
    if (!isSilent) {
      loading.value = true
    }

    try {
      const payload = JSON.stringify({
        action: 'list-ports',
        protocol: 'ALL',
        state: 'ALL',
        keyword: '',
      })
      const res = await RunTool('port-inspector', payload)
      if (!isMounted) return
      if (res && Array.isArray(res.items)) {
        rawPortItems.value = res.items
      }
      executionMs.value = Date.now() - startTime
      if (!isSilent) {
        // 双重反馈规范：主动刷新成功时显示明确提示并附带响应耗时
        showToast(`端口数据已刷新，共检索到 ${rawPortItems.value.length} 条记录 (${executionMs.value}ms)`, 'success')
      }
    } catch (err) {
      if (!isMounted) return
      showToast(`获取端口信息失败: ${err?.message || err}`, 'error')
    } finally {
      if (!isSilent) {
        // 保证微动画至少持续 350ms，避免闪烁
        const elapsed = Date.now() - startTime
        if (elapsed < 350) {
          await new Promise((r) => setTimeout(r, 350 - elapsed))
        }
        if (isMounted) {
          loading.value = false
        }
      }
    }
  }

  // 导出 CSV 功能
  function exportCSV() {
    if (portItems.value.length === 0) {
      showToast('当前无匹配的端口数据可导出', 'warn')
      return
    }
    const headers = ['协议', '本地端口', '本地地址', '外部地址', '连接状态', 'PID', '占用进程名称', '系统核心进程']
    const rows = portItems.value.map((item) => [
      `"${item.protocol}"`,
      item.localPort,
      `"${item.localAddr}"`,
      `"${item.foreignAddr}"`,
      `"${item.state}"`,
      item.pid,
      `"${(item.processName || '').replace(/"/g, '""')}"`,
      item.isSystem ? '"是"' : '"否"',
    ])
    const csvContent = '\ufeff' + [headers.join(','), ...rows.map((r) => r.join(','))].join('\r\n')
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    const now = new Date()
    const pad = (n) => String(n).padStart(2, '0')
    const timeStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
    a.href = url
    a.download = `端口占用记录_${timeStr}.csv`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
    showToast(`已成功导出 ${portItems.value.length} 条端口数据为 CSV`, 'success')
  }

  watch(autoRefresh, (enabled) => {
    if (timer) clearInterval(timer)
    if (enabled) {
      timer = setInterval(() => {
        fetchPorts(true)
      }, 3000)
      showToast('已开启 3 秒自动刷新', 'info')
    } else {
      showToast('已停止自动刷新', 'info')
    }
  })

  onMounted(() => {
    isMounted = true
    fetchPorts()
  })

  onUnmounted(() => {
    isMounted = false
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  })

  return {
    loading,
    rawPortItems,
    keyword,
    protocolFilter,
    stateFilter,
    autoRefresh,
    sortField,
    sortOrder,
    portItems,
    paginatedPortItems,
    page,
    pageSize,
    totalPages,
    executionMs,
    stats,
    handleSort,
    handlePageChange,
    handlePageSizeChange,
    fetchPorts,
    exportCSV,
  }
}
