<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import KeyTreeNode from './KeyTreeNode.vue'
import JsonTreeNode from './JsonTreeNode.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('redis-client')
const { copy } = useClipboard()
const { showToast } = useToast()

const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'redis-client'))

// 连接配置与持久化存储 (多连接管理)
const BOOKMARKS_STORAGE_KEY = 'toolbox_redis_bookmarks'
const connections = ref([])
const activeConnId = ref('')
const connectionFilter = ref('')

// 当前活跃连接与状态
const isConnected = ref(false)
const isConnecting = ref(false)
const connectingConnId = ref('')
const failedConnId = ref('')
const lastAttemptedConn = ref(null)
const connectionError = ref('')
const currentDB = ref(0)
const dbList = ref([]) // [{ db: 0, keys: 10, expires: 1, avgTtl: 0 }]
const serverInfo = ref({})

const connForm = reactive({
  id: '',
  name: '',
  host: '127.0.0.1',
  port: 6379,
  username: '',
  password: '',
  useTls: false,
  timeout: 3000,
  db: 0,
})

// 模态框控制
const showNewConnModal = ref(false)
const isTestingConn = ref(false)
const rawUriInput = ref('')
const isEditingConn = ref(false)
const showScanConfigModal = ref(false)

// 多连接展开状态集合 (Set of connection IDs)
const expandedConns = reactive(new Set())

// ARDM 风格右侧选项卡 (Tabs): [{ id, connId, type: 'info'|'key'|'cli', title, keyName, closable }]
const openTabs = ref([])
const activeRightTabId = ref('')

// 自动刷新开关与定时器
const autoRefreshServer = ref(false)
const autoRefreshInterval = ref(3) // 默认 3 秒刷新一次
const isAutoRefreshing = ref(false)
let autoRefreshTimer = null

// Key 浏览器状态
const keyFilter = ref('')
const scanPattern = ref('*')
const scanCount = ref(200)
const currentCursor = ref(0)
const hasMoreKeys = ref(false)
const isLoadingKeys = ref(false)
const keyList = ref([]) // [{ key, type, ttl }]
const isTreeView = ref(true) // 复选框: true 树状模式, false 平铺模式
const expandedNodes = reactive(new Set())

// 当前选中的 Key 数据与编辑器状态
const activeKeyName = ref('')
const activeKeyDetail = ref(null)
const isLoadingDetail = ref(false)
const isSaving = ref(false)

// 编辑 Key 名称暂存与重命名
const editingKeyName = ref('')
const editTtlVal = ref(-1)

// String 编辑器格式与视图 (Text | JSON | Hex | Base64)
const stringFormat = ref('Text')
const stringEditValue = ref('')
const jsonViewMode = ref('tree') // 'tree' | 'code'
const jsonCollapsedPaths = reactive(new Set())

// 其它数据结构编辑状态
const hashFilter = ref('')
const hashFields = ref([]) // [{ field, value }]
const newHashField = reactive({ field: '', value: '' })
const listItems = ref([])
const newListItem = ref('')
const setMembers = ref([])
const newSetMember = ref('')
const zsetMembers = ref([])
const newZSet = reactive({ member: '', score: 0 })
const streamEntries = ref([])

// 新建 Key 模态框
const showNewKeyModal = ref(false)
const newKeyForm = reactive({ key: '', type: 'string', ttl: -1, value: '' })

// 运维诊断弹窗状态
const showSlowlogModal = ref(false)
const slowlogList = ref([])
const isLoadingSlowlog = ref(false)
const showClientListModal = ref(false)
const clientList = ref([])
const isLoadingClients = ref(false)
const showFlushModal = ref(false)
const flushConfirmInput = ref('')

// 通用优雅确认模态弹窗状态 (替代浏览器原生丑陋的 confirm)
const confirmModal = reactive({
  visible: false,
  title: '确认操作',
  message: '',
  confirmText: '确定',
  cancelText: '取消',
  type: 'danger',
  onConfirm: null,
})

function showConfirm({ title = '确认操作', message, confirmText = '确定', cancelText = '取消', type = 'danger', onConfirm }) {
  confirmModal.title = title
  confirmModal.message = message
  confirmModal.confirmText = confirmText
  confirmModal.cancelText = cancelText
  confirmModal.type = type
  confirmModal.onConfirm = onConfirm
  confirmModal.visible = true
}

function handleConfirmOk() {
  const cb = confirmModal.onConfirm
  confirmModal.visible = false
  if (cb) cb()
}

// CLI 控制台
const cliInput = ref('')
const cliHistory = ref([])
const cliHistoryIndex = ref(-1)
const cliLogs = ref([])
const cliOutputRef = ref(null)

// Server Info 页面内部排序与搜索
const allInfoFilter = ref('')
const allInfoSortKey = ref('key')
const allInfoSortAsc = ref(true)

const keyStatsSortKey = ref('db')
const keyStatsSortAsc = ref(true)

// TTL 动态递减倒计时
let ttlTicker = null

onMounted(async () => {
  loadConnections()
  await fetchStatus()
  ttlTicker = setInterval(() => {
    if (activeKeyDetail.value && typeof activeKeyDetail.value.ttl === 'number' && activeKeyDetail.value.ttl > 0) {
      activeKeyDetail.value.ttl--
    }
  }, 1000)
})

onUnmounted(() => {
  if (ttlTicker) clearInterval(ttlTicker)
  if (autoRefreshTimer) clearInterval(autoRefreshTimer)
})

// 触发自动刷新执行器
async function triggerAutoRefresh() {
  if (!isConnected.value || isAutoRefreshing.value) return
  isAutoRefreshing.value = true
  try {
    if (activeRightTabId.value.startsWith('info_')) {
      // 刷新服务器状态与仪表盘指标 (Memory, Clients, Ops, DB keys)
      await refreshDBs()
    } else if (activeRightTabId.value.startsWith('key_') && activeKeyName.value) {
      // 刷新当前选中的 Key 详情 (TTL 与最新值)
      const res = await silentRun({ action: 'get-key', key: activeKeyName.value })
      if (res && res.exists) {
        activeKeyDetail.value.ttl = res.ttl
        activeKeyDetail.value.size = res.size
        editTtlVal.value = res.ttl
        if (res.type === 'string' && !res.isBinary) {
          try {
            if (stringFormat.value === 'JSON') {
              const p = JSON.parse(res.value)
              stringEditValue.value = JSON.stringify(p, null, 2)
            } else {
              stringEditValue.value = String(res.value ?? '')
            }
          } catch {
            stringEditValue.value = String(res.value ?? '')
          }
        } else if (res.type !== 'string') {
          activeKeyDetail.value.value = res.value
        }
      }
    } else {
      // 默认静默刷新当前活跃连接状态与各 DB Key 数量
      await refreshDBs()
    }
  } catch (err) {
    console.warn('Auto refresh error:', err)
  } finally {
    setTimeout(() => {
      isAutoRefreshing.value = false
    }, 400)
  }
}

watch(autoRefreshServer, (val) => {
  if (autoRefreshTimer) {
    clearInterval(autoRefreshTimer)
    autoRefreshTimer = null
  }
  if (val) {
    // 开启时立即执行一次刷新
    triggerAutoRefresh()
    // 随后按设定的秒数 (3s) 周期执行
    autoRefreshTimer = setInterval(triggerAutoRefresh, autoRefreshInterval.value * 1000)
    showToast(`自动刷新已开启 (每 ${autoRefreshInterval.value} 秒刷新一次)`, 'info')
  } else {
    showToast('自动刷新已关闭', 'info')
  }
})

// 读取与保存连接列表
function loadConnections() {
  try {
    const raw = localStorage.getItem(BOOKMARKS_STORAGE_KEY)
    if (raw) {
      connections.value = JSON.parse(raw)
    } else {
      connections.value = [
        { id: 'c_local', name: '127.0.0.1@6379', host: '127.0.0.1', port: 6379, username: '', password: '', useTls: false, db: 0 }
      ]
      saveConnections()
    }
  } catch (e) {
    connections.value = []
  }
}

function saveConnections() {
  localStorage.setItem(BOOKMARKS_STORAGE_KEY, JSON.stringify(connections.value))
}

const filteredConnections = computed(() => {
  if (!connectionFilter.value.trim()) return connections.value
  const kw = connectionFilter.value.trim().toLowerCase()
  return connections.value.filter(c =>
    (c.name || '').toLowerCase().includes(kw) ||
    c.host.toLowerCase().includes(kw) ||
    String(c.port).includes(kw)
  )
})

// 初始状态拉取
async function fetchStatus() {
  try {
    const res = await silentRun({ action: 'status' })
    if (res && res.connected) {
      isConnected.value = true
      currentDB.value = res.currentDb || 0
      serverInfo.value = res.info || {}
      if (res.dbs) dbList.value = res.dbs
      if (res.options) {
        Object.assign(connForm, res.options)
        const matched = connections.value.find(c => c.host === res.options.host && c.port === res.options.port)
        if (matched) {
          activeConnId.value = matched.id
          expandedConns.add(matched.id)
        }
      }
      openInfoTab()
      await refreshDBs()
      await refreshKeys(true)
    }
  } catch (e) {}
}

// 连接指定配置
async function connectProfile(c) {
  if (isConnecting.value) return
  isConnecting.value = true
  connectingConnId.value = c.id
  lastAttemptedConn.value = c
  connectionError.value = ''
  Object.assign(connForm, c)

  try {
    const res = await run({
      action: 'connect',
      options: {
        host: c.host,
        port: Number(c.port) || 6379,
        username: c.username || '',
        password: c.password || '',
        db: Number(c.db) || 0,
        useTls: Boolean(c.useTls),
        timeout: c.timeout || 3000,
      },
    }, '连接 Redis 成功')

    if (res && res.connected) {
      isConnected.value = true
      activeConnId.value = c.id
      failedConnId.value = ''
      expandedConns.add(c.id)
      connectionError.value = ''
      currentDB.value = c.db || 0
      serverInfo.value = res.info || {}
      dbList.value = res.dbs || []
      openInfoTab()
      showToast(`已成功连接 Redis (${c.name || `${c.host}:${c.port}`})`, 'success')
      await refreshKeys(true)
    } else {
      const err = runner.error || res?.error || '无法建立连接，请确认 Redis 服务是否已启动且网络通畅'
      failedConnId.value = c.id
      isConnected.value = false
      connectionError.value = `连接失败 (${c.name || `${c.host}:${c.port}`}): ${err}`
      openTabs.value = []
      activeRightTabId.value = ''
      serverInfo.value = {}
      dbList.value = []
      keyList.value = []
      showToast(connectionError.value, 'error')
    }
  } catch (err) {
    failedConnId.value = c.id
    isConnected.value = false
    const errMsg = `连接异常: ${err?.message || err}`
    connectionError.value = errMsg
    openTabs.value = []
    activeRightTabId.value = ''
    serverInfo.value = {}
    dbList.value = []
    keyList.value = []
    showToast(errMsg, 'error')
  } finally {
    isConnecting.value = false
    connectingConnId.value = ''
  }
}

function retryLastConnection() {
  if (lastAttemptedConn.value) {
    connectProfile(lastAttemptedConn.value)
  }
}

function editLastConnection() {
  if (lastAttemptedConn.value) {
    editConn(lastAttemptedConn.value)
  }
}

// 切换连接节点展开/收起
async function toggleConnectionNode(c) {
  if (isConnecting.value) return
  if (activeConnId.value === c.id && isConnected.value) {
    if (expandedConns.has(c.id)) {
      expandedConns.delete(c.id)
    } else {
      expandedConns.add(c.id)
    }
  } else {
    await connectProfile(c)
  }
}

async function switchAndOpenInfo(c) {
  if (activeConnId.value !== c.id || !isConnected.value) {
    await connectProfile(c)
  } else {
    openInfoTab()
  }
}

async function switchAndOpenCli(c) {
  if (activeConnId.value !== c.id || !isConnected.value) {
    await connectProfile(c)
  }
  openCliTab()
}

// 刷新该连接 (强制重新连接最新配置并同步状态)
async function switchAndRefresh(c) {
  await connectProfile(c)
}

function editConn(c) {
  isEditingConn.value = true
  Object.assign(connForm, c)
  showNewConnModal.value = true
}

// 断开连接
async function handleDisconnect() {
  try {
    await run({ action: 'disconnect' }, '已断开连接')
    isConnected.value = false
    activeKeyName.value = ''
    activeKeyDetail.value = null
    keyList.value = []
    openTabs.value = []
    activeRightTabId.value = ''
    showToast('已断开连接', 'info')
  } catch (err) {
    showToast(`断开连接失败: ${err?.message || err}`, 'error')
  }
}

// 刷新 DB 统计与 Info
async function refreshDBs() {
  try {
    const res = await silentRun({ action: 'list-dbs' })
    if (res) {
      if (res.dbs) dbList.value = res.dbs
      if (res.info) serverInfo.value = res.info
    }
  } catch (e) {}
}

// 切换 DB
async function selectDatabase(dbIndex) {
  if (dbIndex === currentDB.value && isConnected.value) return
  try {
    await run({ action: 'select-db', db: dbIndex }, `已切换至 DB ${dbIndex}`)
    currentDB.value = dbIndex
    // 切换 DB 后，关闭之前 DB 的 Key 单例 Tab
    const keyTab = openTabs.value.find(t => t.type === 'key' && t.connId === activeConnId.value)
    if (keyTab) {
      closeTab(keyTab.id)
    }
    await refreshKeys(true)
    await refreshDBs()
  } catch (err) {
    showToast(`切换数据库失败: ${err?.message || err}`, 'error')
  }
}

// 检索 Keys (基于 SCAN)
async function refreshKeys(resetCursor = true) {
  if (!isConnected.value || isLoadingKeys.value) return
  isLoadingKeys.value = true

  if (resetCursor) {
    currentCursor.value = 0
    keyList.value = []
  }

  try {
    const res = await silentRun({
      action: 'scan-keys',
      cursor: currentCursor.value,
      pattern: scanPattern.value || '*',
      count: scanCount.value || 200,
    })

    if (res) {
      currentCursor.value = res.cursor || 0
      hasMoreKeys.value = res.cursor !== 0

      if (resetCursor) {
        keyList.value = res.keys || []
      } else {
        const existing = new Set(keyList.value.map(k => k.key))
        for (const item of (res.keys || [])) {
          if (!existing.has(item.key)) {
            keyList.value.push(item)
          }
        }
      }
    }
  } catch (err) {
    showToast(`检索 Key 失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingKeys.value = false
  }
}

// 加载更多 Key (Load More)
async function loadMoreKeys() {
  if (!hasMoreKeys.value || isLoadingKeys.value) return
  await refreshKeys(false)
}

// 全部加载 (Load All)
async function loadAllKeys() {
  if (isLoadingKeys.value || !isConnected.value) return
  isLoadingKeys.value = true
  try {
    let loopCount = 0
    while (hasMoreKeys.value && loopCount < 50) {
      loopCount++
      const res = await silentRun({
        action: 'scan-keys',
        cursor: currentCursor.value,
        pattern: scanPattern.value || '*',
        count: 500,
      })
      if (!res) break
      currentCursor.value = res.cursor || 0
      hasMoreKeys.value = res.cursor !== 0
      const existing = new Set(keyList.value.map(k => k.key))
      for (const item of (res.keys || [])) {
        if (!existing.has(item.key)) {
          keyList.value.push(item)
        }
      }
      if (!hasMoreKeys.value) break
    }
    showToast(`已加载完成 (共 ${keyList.value.length} 个 Key)`, 'success')
  } catch (err) {
    showToast(`加载全部 Key 失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingKeys.value = false
  }
}

// 查看指定 Key 详情并打开 Tab (同一个连接下复用单个 Key 标签单例)
async function selectKey(keyName) {
  if (!keyName) return
  activeKeyName.value = keyName
  editingKeyName.value = keyName
  isLoadingDetail.value = true

  const connLabel = connForm.name || `${connForm.host}:${connForm.port}`
  const tabId = `key_${activeConnId.value || 'default'}`
  const title = `${keyName} | ${connLabel} | DB${currentDB.value}`

  const existingTab = openTabs.value.find(t => t.type === 'key' && t.connId === activeConnId.value)
  if (existingTab) {
    existingTab.id = tabId
    existingTab.keyName = keyName
    existingTab.title = title
    activeRightTabId.value = tabId
  } else {
    openTabs.value.push({
      id: tabId,
      connId: activeConnId.value,
      type: 'key',
      title,
      keyName,
      closable: true,
    })
    activeRightTabId.value = tabId
  }

  try {
    const res = await silentRun({ action: 'get-key', key: keyName })
    if (res && res.exists) {
      activeKeyDetail.value = res
      editTtlVal.value = res.ttl

      if (res.type === 'string') {
        const raw = String(res.value ?? '')
        if (res.isBinary) {
          stringEditValue.value = raw
          stringFormat.value = 'Hex'
        } else {
          try {
            const parsed = JSON.parse(raw)
            stringFormat.value = 'JSON'
            stringEditValue.value = JSON.stringify(parsed, null, 2)
          } catch {
            stringFormat.value = 'Text'
            stringEditValue.value = raw
          }
        }
      } else if (res.type === 'hash') {
        const obj = res.value || {}
        hashFields.value = Object.keys(obj).map(f => ({ field: f, value: String(obj[f]) }))
      } else if (res.type === 'list') {
        listItems.value = [...(res.value || [])]
      } else if (res.type === 'set') {
        setMembers.value = [...(res.value || [])]
      } else if (res.type === 'zset') {
        zsetMembers.value = (res.value || []).map(item => ({
          member: item.member,
          score: item.score,
        }))
      } else if (res.type === 'stream') {
        streamEntries.value = res.value || []
      }
    } else {
      activeKeyDetail.value = null
      showToast(`Key「${keyName}」已不存在或已过期`, 'warn')
      keyList.value = keyList.value.filter(k => k.key !== keyName)
      closeTab(tabId)
    }
  } catch (err) {
    showToast(`读取 Key 详情失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingDetail.value = false
  }
}

// 打开 Server Info 选项卡 (按连接区分)
function openInfoTab() {
  const connLabel = connForm.name || `${connForm.host}@${connForm.port}`
  const tabId = `info_${connLabel}`
  const title = connLabel
  const existing = openTabs.value.find(t => t.id === tabId)
  if (!existing) {
    openTabs.value.unshift({
      id: tabId,
      connId: activeConnId.value,
      type: 'info',
      title,
      closable: true,
    })
  } else {
    existing.title = title
  }
  activeRightTabId.value = tabId
}

// 打开 CLI 控制台 Tab
function openCliTab() {
  const connLabel = connForm.name || `${connForm.host}@${connForm.port}`
  const tabId = `cli_${connLabel}`
  const title = `>_ Console | ${connLabel}`
  const existing = openTabs.value.find(t => t.id === tabId)
  if (!existing) {
    openTabs.value.push({
      id: tabId,
      connId: activeConnId.value,
      type: 'cli',
      title,
      closable: true,
    })
  }
  activeRightTabId.value = tabId
}

// 关闭右侧 Tab
function closeTab(tabId) {
  const idx = openTabs.value.findIndex(t => t.id === tabId)
  if (idx < 0) return
  openTabs.value.splice(idx, 1)
  if (activeRightTabId.value === tabId) {
    if (openTabs.value.length > 0) {
      activeRightTabId.value = openTabs.value[Math.max(0, idx - 1)].id
      const nextTab = openTabs.value.find(t => t.id === activeRightTabId.value)
      if (nextTab && nextTab.type === 'key') {
        selectKey(nextTab.keyName)
      }
    } else {
      activeRightTabId.value = ''
      activeKeyDetail.value = null
      activeKeyName.value = ''
    }
  }
}

// 保存当前 Key (带防截断保护)
async function saveActiveKey(force = false) {
  const isForce = force === true
  if (!activeKeyDetail.value || isSaving.value) return

  if (activeKeyDetail.value.truncated && !isForce) {
    showConfirm({
      title: '⚠️ 数据截断风险警告',
      message: '该 Key 包含较多元素且未完全加载，全量覆盖保存将导致未展示的数据被永久丢失！确认强制保存吗？',
      confirmText: '强制保存',
      type: 'danger',
      onConfirm: () => saveActiveKey(true),
    })
    return
  }

  isSaving.value = true

  try {
    let payloadValue = null
    const kType = activeKeyDetail.value.type

    if (kType === 'string') {
      payloadValue = String(stringEditValue.value ?? '')
    } else if (kType === 'hash') {
      const obj = {}
      for (const item of hashFields.value) {
        if (item.field && item.field.trim()) {
          obj[item.field.trim()] = String(item.value ?? '')
        }
      }
      payloadValue = obj
    } else if (kType === 'list') {
      payloadValue = listItems.value.map(item => String(item ?? ''))
    } else if (kType === 'set') {
      payloadValue = setMembers.value.map(item => String(item ?? ''))
    } else if (kType === 'zset') {
      payloadValue = zsetMembers.value.map(item => ({
        member: String(item.member ?? ''),
        score: Number(item.score) || 0,
      }))
    }

    const res = await run({
      action: 'set-key',
      key: activeKeyName.value,
      type: kType,
      ttl: Number(editTtlVal.value) ?? -1,
      value: payloadValue,
      force: isForce,
    }, 'Key 保存成功')

    if (res && res.success) {
      showToast('Key 数据已成功保存', 'success')
      await selectKey(activeKeyName.value)
    } else {
      const err = runner.error || res?.error || '保存未生效，请检查网络或后端日志'
      showToast(`保存失败: ${err}`, 'error')
    }
  } catch (err) {
    showToast(`保存失败: ${err?.message || err}`, 'error')
  } finally {
    isSaving.value = false
  }
}

// 更新 TTL
async function updateTtl(val) {
  if (!activeKeyName.value) return
  try {
    await run({ action: 'set-ttl', key: activeKeyName.value, ttl: Number(val) }, 'TTL 设置成功')
    if (activeKeyDetail.value) activeKeyDetail.value.ttl = Number(val)
    showToast(`TTL 已更新为: ${val === -1 ? '永久' : `${val}s`}`, 'success')
  } catch (err) {
    showToast(`设置 TTL 失败: ${err?.message || err}`, 'error')
  }
}

// 重命名 Key
async function executeRename() {
  const oldName = activeKeyName.value
  const newName = editingKeyName.value.trim()
  if (!newName || newName === oldName) return

  try {
    await run({ action: 'rename-key', key: oldName, newKey: newName }, `已重命名为「${newName}」`)
    showToast(`Key 已重命名为: ${newName}`, 'success')
    await refreshKeys(true)
    await selectKey(newName)
  } catch (err) {
    showToast(`重命名失败: ${err?.message || err}`, 'error')
  }
}

// 删除单个 Key
function deleteKey(keyName) {
  if (!keyName) return
  showConfirm({
    title: '删除 Key',
    message: `确认删除 Key「${keyName}」吗？此操作不可逆。`,
    confirmText: '删除',
    type: 'danger',
    onConfirm: async () => {
      try {
        await run({ action: 'del-keys', keys: [keyName] }, '删除成功')
        showToast(`已成功删除 Key: ${keyName}`, 'success')
        const keyTab = openTabs.value.find(t => t.type === 'key' && t.connId === activeConnId.value)
        if (keyTab) closeTab(keyTab.id)
        keyList.value = keyList.value.filter(k => k.key !== keyName)
      } catch (err) {
        showToast(`删除 Key 失败: ${err?.message || err}`, 'error')
      }
    },
  })
}

// 新建 Key
async function handleCreateNewKey() {
  const k = newKeyForm.key.trim()
  if (!k) {
    showToast('请输入有效的 Key 名称', 'warn')
    return
  }

  try {
    let val = newKeyForm.value
    if (newKeyForm.type === 'hash') val = {}
    else if (newKeyForm.type === 'list' || newKeyForm.type === 'set' || newKeyForm.type === 'zset') val = []

    const res = await run({
      action: 'set-key',
      key: k,
      type: newKeyForm.type,
      ttl: Number(newKeyForm.ttl) || -1,
      value: val,
    }, '新建 Key 成功')

    if (res && res.success) {
      showToast(`Key「${k}」创建成功`, 'success')
      showNewKeyModal.value = false
      newKeyForm.key = ''
      newKeyForm.value = ''
      newKeyForm.ttl = -1
      await refreshKeys(true)
      await selectKey(k)
    } else {
      const err = runner.error || res?.error || '创建失败'
      showToast(`创建失败: ${err}`, 'error')
    }
  } catch (err) {
    showToast(`创建失败: ${err?.message || err}`, 'error')
  }
}

// 清空当前数据库 (Flush DB)
async function executeFlushDB() {
  if (flushConfirmInput.value.trim() !== `db${currentDB.value}`) {
    showToast(`请输入 db${currentDB.value} 确认清空`, 'warn')
    return
  }

  try {
    await run({ action: 'flush-db' }, `DB${currentDB.value} 已清空`)
    showToast(`已清空 DB${currentDB.value} 全部数据`, 'success')
    showFlushModal.value = false
    flushConfirmInput.value = ''
    keyList.value = []
    activeKeyDetail.value = null
    activeKeyName.value = ''
    await refreshKeys(true)
    await refreshDBs()
  } catch (err) {
    showToast(`清空失败: ${err?.message || err}`, 'error')
  }
}

// 测试连接配置
async function testConnectionConfig() {
  isTestingConn.value = true
  try {
    const res = await run({
      action: 'test-connect',
      options: {
        host: connForm.host,
        port: Number(connForm.port) || 6379,
        username: connForm.username || '',
        password: connForm.password || '',
        db: Number(connForm.db) || 0,
        useTls: Boolean(connForm.useTls),
        timeout: connForm.timeout || 3000,
      },
    })
    if (res && res.success) {
      showToast('连接测试成功: PING PONG 响应正常', 'success')
    } else {
      const err = runner.error || res?.error || '连接失败，无法连接到目标 Redis'
      showToast(`连接测试失败: ${err}`, 'error')
    }
  } catch (err) {
    showToast(`连接测试异常: ${err?.message || err}`, 'error')
  } finally {
    isTestingConn.value = false
  }
}

// 保存连接配置
function saveConnectionProfile() {
  if (!connForm.host.trim()) {
    showToast('主机名不可为空', 'warn')
    return
  }
  const id = connForm.id || `c_${Date.now()}`
  const profile = {
    id,
    name: connForm.name.trim() || `${connForm.host}@${connForm.port}`,
    host: connForm.host.trim(),
    port: Number(connForm.port) || 6379,
    username: connForm.username.trim(),
    password: connForm.password,
    useTls: Boolean(connForm.useTls),
    timeout: Number(connForm.timeout) || 3000,
    db: Number(connForm.db) || 0,
  }

  const idx = connections.value.findIndex(c => c.id === id)
  if (idx >= 0) {
    connections.value[idx] = profile
  } else {
    connections.value.push(profile)
  }

  saveConnections()
  showNewConnModal.value = false
  showToast('连接配置已保存', 'success')

  // 若保存的配置为当前正在激活/连接的实例，立即应用新配置重新连接
  if (activeConnId.value === id) {
    connectProfile(profile)
  }
}

// 删除连接配置
function deleteConnectionProfile(id) {
  const c = connections.value.find(item => item.id === id)
  const name = c ? (c.name || `${c.host}:${c.port}`) : '该连接'
  showConfirm({
    title: '删除连接配置',
    message: `确认删除连接配置「${name}」吗？`,
    confirmText: '删除',
    type: 'danger',
    onConfirm: () => {
      connections.value = connections.value.filter(item => item.id !== id)
      saveConnections()
      if (activeConnId.value === id) {
        handleDisconnect()
      }
      showToast('已删除连接配置', 'info')
    },
  })
}

// 快速 URI 解析
function parseAndApplyUri() {
  const uri = rawUriInput.value.trim()
  if (!uri) return
  try {
    let clean = uri
    const useTls = clean.startsWith('rediss://')
    clean = clean.replace(/^redis(s)?:\/\//, '')
    let user = ''
    let pass = ''
    if (clean.includes('@')) {
      const atParts = clean.split('@')
      const authPart = atParts[0]
      clean = atParts[1]
      if (authPart.includes(':')) {
        const authParts = authPart.split(':')
        user = decodeURIComponent(authParts[0])
        pass = decodeURIComponent(authParts[1])
      } else {
        pass = decodeURIComponent(authPart)
      }
    }
    let host = clean
    let port = 6379
    let db = 0
    if (host.includes('/')) {
      const slashParts = host.split('/')
      host = slashParts[0]
      db = parseInt(slashParts[1], 10) || 0
    }
    if (host.includes(':')) {
      const colonParts = host.split(':')
      host = colonParts[0]
      port = parseInt(colonParts[1], 10) || 6379
    }
    connForm.host = host || '127.0.0.1'
    connForm.port = port
    connForm.username = user
    connForm.password = pass
    connForm.useTls = useTls
    connForm.db = db
    connForm.name = `${host}@${port}`
    rawUriInput.value = ''
    showToast(`解析成功: ${connForm.host}:${connForm.port}`, 'success')
  } catch (e) {
    showToast(`解析失败: ${e.message}`, 'error')
  }
}

// 执行 CLI 命令
async function executeCliCmd() {
  const cmd = cliInput.value.trim()
  if (!cmd || !isConnected.value) return

  cliHistory.value.push(cmd)
  cliHistoryIndex.value = cliHistory.value.length
  cliInput.value = ''

  try {
    const res = await silentRun({ action: 'exec-cmd', command: cmd })
    const item = {
      time: new Date().toLocaleTimeString(),
      cmd,
      success: res?.success ?? false,
      result: res?.success ? res.result : (res?.error || '执行出错'),
      durationMs: res?.durationMs || 0,
    }
    cliLogs.value.push(item)

    nextTick(() => {
      if (cliOutputRef.value) {
        cliOutputRef.value.scrollTop = cliOutputRef.value.scrollHeight
      }
    })
  } catch (err) {
    cliLogs.value.push({
      time: new Date().toLocaleTimeString(),
      cmd,
      success: false,
      result: err?.message || String(err),
      durationMs: 0,
    })
  }
}

function handleCliKeydown(e) {
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (cliHistoryIndex.value > 0) {
      cliHistoryIndex.value--
      cliInput.value = cliHistory.value[cliHistoryIndex.value] || ''
    }
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (cliHistoryIndex.value < cliHistory.value.length - 1) {
      cliHistoryIndex.value++
      cliInput.value = cliHistory.value[cliHistoryIndex.value] || ''
    } else {
      cliHistoryIndex.value = cliHistory.value.length
      cliInput.value = ''
    }
  }
}

// 慢日志查询与清空
async function openSlowlogModal() {
  showSlowlogModal.value = true
  isLoadingSlowlog.value = true
  try {
    const res = await silentRun({ action: 'slowlog-get', count: 50 })
    if (res && res.logs) slowlogList.value = res.logs
  } catch (err) {
    showToast(`获取慢日志失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingSlowlog.value = false
  }
}

async function resetSlowlog() {
  showConfirm({
    title: '清空慢查询记录',
    message: '确认清空 Redis 慢查询日志 (Slowlog) 吗？此操作将重置慢日志计数。',
    confirmText: '清空',
    type: 'danger',
    onConfirm: async () => {
      try {
        await run({ action: 'slowlog-reset' }, '慢日志已清空')
        showToast('已清空慢查询记录', 'success')
        slowlogList.value = []
      } catch (err) {
        showToast(`清空失败: ${err?.message || err}`, 'error')
      }
    },
  })
}

// 活跃客户端列表
async function openClientListModal() {
  showClientListModal.value = true
  isLoadingClients.value = true
  try {
    const res = await silentRun({ action: 'client-list' })
    if (res && res.clients) clientList.value = res.clients
  } catch (err) {
    showToast(`获取客户端列表失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingClients.value = false
  }
}

// 编码转换辅助
function stringToHex(str) {
  let res = ''
  for (let i = 0; i < str.length; i++) {
    const hex = str.charCodeAt(i).toString(16).padStart(2, '0')
    res += hex + ' '
  }
  return res.trim().toUpperCase()
}

function hexToString(hex) {
  const clean = hex.replace(/[\s\r\n]+/g, '')
  let res = ''
  for (let i = 0; i < clean.length; i += 2) {
    const code = parseInt(clean.substr(i, 2), 16)
    if (!isNaN(code)) res += String.fromCharCode(code)
  }
  return res
}

function stringToBase64(str) {
  try {
    return btoa(unescape(encodeURIComponent(str)))
  } catch {
    return btoa(str)
  }
}

function base64ToString(b64) {
  try {
    return decodeURIComponent(escape(atob(b64.trim())))
  } catch {
    try {
      return atob(b64.trim())
    } catch {
      return b64
    }
  }
}

const stringHexView = computed({
  get: () => stringToHex(stringEditValue.value),
  set: (val) => { stringEditValue.value = hexToString(val) },
})

const stringBase64View = computed({
  get: () => stringToBase64(stringEditValue.value),
  set: (val) => { stringEditValue.value = base64ToString(val) },
})

// 监听格式切换为 JSON 时自动尝试格式化美化
watch(stringFormat, (newFmt) => {
  if (newFmt === 'JSON' && stringEditValue.value) {
    try {
      const parsed = JSON.parse(stringEditValue.value)
      stringEditValue.value = JSON.stringify(parsed, null, 2)
    } catch {}
  }
})

// 一键美化 JSON
function formatJsonValue(indent = 2) {
  try {
    const parsed = JSON.parse(stringEditValue.value)
    stringEditValue.value = JSON.stringify(parsed, null, indent)
    showToast('JSON 格式化成功', 'success')
  } catch (err) {
    showToast(`JSON 语法解析失败: ${err.message}`, 'error')
  }
}

// 一键压缩 JSON 为单行紧凑形式
function compactJsonValue() {
  try {
    const parsed = JSON.parse(stringEditValue.value)
    stringEditValue.value = JSON.stringify(parsed)
    showToast('已压缩为单行紧凑 JSON', 'success')
  } catch (err) {
    showToast(`JSON 语法解析失败: ${err.message}`, 'error')
  }
}

// 实时校验当前文本框的 JSON 语法状态
const jsonValidateState = computed(() => {
  if (stringFormat.value !== 'JSON' || !stringEditValue.value.trim()) return null
  try {
    JSON.parse(stringEditValue.value)
    return { valid: true, error: '' }
  } catch (e) {
    return { valid: false, error: e.message }
  }
})

// 解析 JSON 对象
const parsedJsonObject = computed(() => {
  if (stringFormat.value !== 'JSON') return null
  try {
    return JSON.parse(stringEditValue.value)
  } catch {
    return null
  }
})

// 切换某个 JSON 节点的展开/折叠路径
function toggleJsonPath(p) {
  if (jsonCollapsedPaths.has(p)) {
    jsonCollapsedPaths.delete(p)
  } else {
    jsonCollapsedPaths.add(p)
  }
}

// 全部展开 JSON
function expandAllJson() {
  jsonCollapsedPaths.clear()
}

// 全部折叠 JSON
function collapseAllJson() {
  jsonCollapsedPaths.clear()
  if (!parsedJsonObject.value) return
  function collectPaths(obj, currentPath) {
    if (obj !== null && typeof obj === 'object') {
      jsonCollapsedPaths.add(currentPath)
      const entries = Array.isArray(obj) ? obj.map((v, i) => [i, v]) : Object.entries(obj)
      for (const [k, v] of entries) {
        collectPaths(v, `${currentPath}.${k}`)
      }
    }
  }
  collectPaths(parsedJsonObject.value, '$')
}

// 过滤后的 Key 集合
const filteredKeyList = computed(() => {
  if (!keyFilter.value.trim()) return keyList.value
  const kw = keyFilter.value.trim().toLowerCase()
  return keyList.value.filter(k => k.key.toLowerCase().includes(kw))
})

// 构筑命名空间树形结构 (支持任意多层级嵌套与精确子项计数)
const keyTree = computed(() => {
  const root = { name: '', path: '', children: {}, keys: [], totalCount: 0 }
  for (const item of filteredKeyList.value) {
    const parts = item.key.split(':')
    if (parts.length === 1) {
      root.keys.push(item)
      root.totalCount++
    } else {
      let curr = root
      curr.totalCount++
      for (let i = 0; i < parts.length - 1; i++) {
        const seg = parts[i]
        const currPath = parts.slice(0, i + 1).join(':')
        if (!curr.children[seg]) {
          curr.children[seg] = {
            name: seg,
            path: currPath,
            children: {},
            keys: [],
            totalCount: 0,
          }
        }
        curr = curr.children[seg]
        curr.totalCount++
      }
      curr.keys.push(item)
    }
  }
  return root
})

function toggleTreeNode(path) {
  if (expandedNodes.has(path)) expandedNodes.delete(path)
  else expandedNodes.add(path)
}

function formatTtl(seconds) {
  if (seconds === -1 || seconds === undefined) return '永久'
  if (seconds <= 0) return '已过期'
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`
  if (seconds < 86400) return `${(seconds / 3600).toFixed(1)}h`
  return `${(seconds / 86400).toFixed(1)}d`
}

const filteredHashFields = computed(() => {
  if (!hashFilter.value.trim()) return hashFields.value
  const kw = hashFilter.value.trim().toLowerCase()
  return hashFields.value.filter(item =>
    item.field.toLowerCase().includes(kw) || item.value.toLowerCase().includes(kw)
  )
})

// All Redis Info 过滤与排序
const allInfoList = computed(() => {
  const entries = Object.entries(serverInfo.value || {}).map(([k, v]) => ({ key: k, value: v }))
  let list = entries
  if (allInfoFilter.value.trim()) {
    const kw = allInfoFilter.value.trim().toLowerCase()
    list = list.filter(item => item.key.toLowerCase().includes(kw) || String(item.value).toLowerCase().includes(kw))
  }
  list.sort((a, b) => {
    const va = a[allInfoSortKey.value] ?? ''
    const vb = b[allInfoSortKey.value] ?? ''
    if (allInfoSortKey.value === 'key') {
      return allInfoSortAsc.value ? String(va).localeCompare(String(vb)) : String(vb).localeCompare(String(va))
    }
    return 0
  })
  return list
})

function sortAllInfo(key) {
  if (allInfoSortKey.value === key) {
    allInfoSortAsc.value = !allInfoSortAsc.value
  } else {
    allInfoSortKey.value = key
    allInfoSortAsc.value = true
  }
}

// Key Statistics 列表与排序
const keyStatsList = computed(() => {
  const list = [...(dbList.value || [])].filter(d => (d.keys || 0) > 0)
  list.sort((a, b) => {
    const va = a[keyStatsSortKey.value] ?? 0
    const vb = b[keyStatsSortKey.value] ?? 0
    return keyStatsSortAsc.value ? (va - vb) : (vb - va)
  })
  return list
})

function sortKeyStats(key) {
  if (keyStatsSortKey.value === key) {
    keyStatsSortAsc.value = !keyStatsSortAsc.value
  } else {
    keyStatsSortKey.value = key
    keyStatsSortAsc.value = true
  }
}
</script>

<template>
  <ToolLayout :tool="props.tool" @back="emit('back')" @open-doc="emit('open-doc')">
    <div class="ardm-container">
      <!-- ARDM 左侧边栏 (多连接列表常驻 + 当前连接展开树) -->
      <aside class="ardm-sidebar">
        <!-- 顶部操作条 (New Connection + 2个浅蓝功能按钮) -->
        <div class="sidebar-top-bar">
          <button
            class="btn-new-conn"
            @click="isEditingConn = false; Object.assign(connForm, { id: '', name: '', host: '127.0.0.1', port: 6379, username: '', password: '', useTls: false, db: 0 }); showNewConnModal = true"
          >
            <span class="icon-circle-minus">⊖</span>
            <span>New Connection</span>
          </button>
          <button
            class="btn-icon-square"
            title="慢查询日志 (Slowlog)"
            :disabled="!isConnected"
            @click="openSlowlogModal"
          >
            <span class="square-ico">⚙</span>
          </button>
          <button
            class="btn-icon-square"
            title="活跃客户端监控 (Client List)"
            :disabled="!isConnected"
            @click="openClientListModal"
          >
            <span class="square-ico">🕒</span>
          </button>
        </div>

        <!-- 连接搜索过滤框 -->
        <div class="conn-search-bar">
          <input
            v-model="connectionFilter"
            placeholder="Search Connection..."
            class="input-search-conn font-mono"
          />
          <span class="search-glass-ico">🔍</span>
        </div>

        <!-- 多个连接并存的滚动树列表 -->
        <div class="connections-tree-scroll">
          <div
            v-for="c in filteredConnections"
            :key="c.id"
            :class="['connection-node-box', { 
              'is-expanded': expandedConns.has(c.id) && activeConnId === c.id && isConnected,
              'is-active': activeConnId === c.id
            }]"
          >
            <!-- 连接节点条目头 -->
            <div
              :class="['connection-item-header', { 
                active: activeConnId === c.id && isConnected,
                connecting: connectingConnId === c.id,
                failed: failedConnId === c.id && !isConnected,
              }]"
              @click="toggleConnectionNode(c)"
            >
              <span class="conn-tree-arrow">
                <span v-if="connectingConnId === c.id" class="inline-spinner"></span>
                <span v-else>{{ (expandedConns.has(c.id) && activeConnId === c.id && isConnected) ? '▾' : '▸' }}</span>
              </span>
              <span :class="['conn-status-dot', { 
                online: activeConnId === c.id && isConnected,
                connecting: connectingConnId === c.id,
                failed: failedConnId === c.id && !isConnected,
              }]"></span>
              <span class="conn-title-text font-mono" :title="c.name || `${c.host}@${c.port}`">
                {{ c.name || `${c.host}@${c.port}` }}
              </span>
              <span v-if="connectingConnId === c.id" class="badge-conn-state connecting">连接中…</span>
              <span v-else-if="failedConnId === c.id && !isConnected" class="badge-conn-state failed" title="最近连接失败，点击重试">失败</span>

              <!-- 连接项右侧操作图标 -->
              <div class="conn-actions-wrap" @click.stop>
                <span class="act-link green" title="服务器信息 (Home)" @click="switchAndOpenInfo(c)">🏠</span>
                <span class="act-link" title="控制台 (CLI)" @click="switchAndOpenCli(c)"><b>&gt;_</b></span>
                <span :class="['act-link', { spinning: connectingConnId === c.id }]" title="重新连接 / 刷新" @click="switchAndRefresh(c)">🔄</span>
                <span class="act-link" title="清空数据库 (Flush DB)" @click="connectProfile(c); showFlushModal = true">⚏</span>
                <span class="act-link" title="编辑配置" @click="editConn(c)">✏️</span>
                <span class="act-link danger" title="删除连接" @click="deleteConnectionProfile(c.id)">✕</span>
              </div>
            </div>

            <!-- 当前展开且处于激活连接的 DB 与 Key 浏览面板 -->
            <div
              v-if="expandedConns.has(c.id) && activeConnId === c.id && isConnected"
              class="active-conn-expanded-panel"
            >
              <!-- DB 切换与 New Key 行 -->
              <div class="db-control-bar">
                <select
                  :value="currentDB"
                  class="db-select font-mono"
                  @change="selectDatabase(Number($event.target.value))"
                >
                  <option v-for="d in 16" :key="d-1" :value="d-1">
                    DB{{ d-1 }} ({{ dbList[d-1]?.keys || 0 }})
                  </option>
                </select>
                <button class="btn-new-key" @click="showNewKeyModal = true">
                  + New Key
                </button>
              </div>

              <!-- 搜索输入框行 (Enter To Search) -->
              <div class="sidebar-search-row">
                <input
                  v-model="keyFilter"
                  placeholder="Enter To Search"
                  class="input-search-key font-mono"
                  @keydown.enter="refreshKeys(true)"
                />
                <div class="search-addons">
                  <span v-if="keyFilter" class="addon-ico clear-ico" title="清空搜索" @click="keyFilter = ''">✕</span>
                  <span class="addon-ico" title="SCAN 设置" @click="showScanConfigModal = true">⚙</span>
                  <label class="tree-checkbox-wrap" title="切换树状模式/平铺模式">
                    <input v-model="isTreeView" type="checkbox" class="tree-chk" />
                  </label>
                </div>
              </div>

              <!-- Key 列表视图区 -->
              <div class="keys-list-viewport">
                <!-- 无数据状态 -->
                <div v-if="filteredKeyList.length === 0" class="no-data-placeholder">
                  No Data
                </div>

                <!-- 树形模式 (递归多层级渲染，100% 对齐 ARDM 原版) -->
                <div v-else-if="isTreeView" class="keys-tree-view">
                  <KeyTreeNode
                    v-for="(folderNode, folderName) in keyTree.children"
                    :key="folderNode.path"
                    :node="folderNode"
                    :depth="0"
                    :expanded-nodes="expandedNodes"
                    :active-key-name="activeKeyName"
                    @toggle-node="toggleTreeNode"
                    @select-key="selectKey"
                  />
                  <!-- 根级别 keys (无冒号独立 Key) -->
                  <div
                    v-for="k in keyTree.keys"
                    :key="k.key"
                    :class="['tree-root-key-leaf-row', { active: activeKeyName === k.key }]"
                    @click="selectKey(k.key)"
                  >
                    <span class="tree-key-text font-mono" :title="k.key">{{ k.key }}</span>
                  </div>
                </div>

                <!-- 平铺模式 -->
                <div v-else class="keys-flat-view">
                  <div
                    v-for="k in filteredKeyList"
                    :key="k.key"
                    :class="['key-list-item', { active: activeKeyName === k.key }]"
                    @click="selectKey(k.key)"
                  >
                    <span :class="['type-pill', k.type]">{{ k.type.toUpperCase() }}</span>
                    <span class="key-name font-mono" :title="k.key">{{ k.key }}</span>
                  </div>
                </div>
              </div>

              <!-- 左侧底部操作栏 (load more / load all) -->
              <div class="sidebar-bottom-bar">
                <button
                  class="btn-load-more"
                  :disabled="!hasMoreKeys || isLoadingKeys"
                  @click="loadMoreKeys"
                >
                  <span class="btn-spin-ico">⚙</span>
                  <span>load more</span>
                </button>
                <button
                  class="btn-load-all"
                  :disabled="isLoadingKeys"
                  @click="loadAllKeys"
                >
                  load all
                </button>
              </div>
            </div>
          </div>
        </div>
      </aside>

      <!-- 垂直分隔线手柄 -->
      <div class="ardm-resizer-line"></div>

      <!-- ARDM 右侧工作区 -->
      <main class="ardm-main-content">
        <!-- 顶部 Tab 选项卡栏 -->
        <div class="ardm-tabs-header">
          <div class="tabs-scroll-area">
            <div
              v-for="tab in openTabs"
              :key="tab.id"
              :class="['ardm-tab-pill', { active: activeRightTabId === tab.id }]"
              @click="activeRightTabId = tab.id; if (tab.type === 'key') selectKey(tab.keyName);"
            >
              <span class="tab-pill-icon">
                {{ tab.type === 'info' ? 'ℹ' : (tab.type === 'cli' ? '>_' : '🔍') }}
              </span>
              <span class="tab-pill-title font-mono">{{ tab.title }}</span>
              <span
                v-if="tab.closable"
                class="tab-pill-close"
                title="关闭标签"
                @click.stop="closeTab(tab.id)"
              >
                ✕
              </span>
            </div>
          </div>

          <!-- 右侧 Auto Refresh 开关 -->
          <div
            class="auto-refresh-switch"
            :title="autoRefreshServer ? `自动刷新已开启 (每 ${autoRefreshInterval} 秒刷新一次当前数据)` : '开启后每 3 秒自动轮询刷新当前页数据'"
          >
            <span :class="['auto-ref-label', { active: autoRefreshServer }]">
              Auto Refresh
              <span class="refresh-cycle-badge">{{ autoRefreshInterval }}s</span>
            </span>
            <span v-if="autoRefreshServer && isAutoRefreshing" class="refresh-live-spin" title="正在拉取最新数据…">🔄</span>
            <label class="switch-control">
              <input v-model="autoRefreshServer" type="checkbox" />
              <span class="slider-thumb"></span>
            </label>
          </div>
        </div>

        <!-- 选项卡 1: Server Info 仪表盘 (100% 对齐用户截图) -->
        <div v-if="activeRightTabId.startsWith('info_')" class="ardm-dashboard-viewport">
          <!-- 顶部三大信息卡片 (Server, Memory, Stats) -->
          <div class="dashboard-cards-grid">
            <!-- 1. Server -->
            <div class="dash-card">
              <div class="dash-card-header">
                <span class="card-ico">🖥</span>
                <span class="card-title">Server</span>
              </div>
              <div class="dash-card-body">
                <div class="info-field-box">
                  <span class="field-label">Redis Version:</span>
                  <span class="field-value font-mono">{{ serverInfo.redis_version || '-' }}</span>
                </div>
                <div class="info-field-box">
                  <span class="field-label">OS:</span>
                  <span class="field-value font-mono">{{ serverInfo.os || '-' }}</span>
                </div>
                <div class="info-field-box">
                  <span class="field-label">Process ID:</span>
                  <span class="field-value font-mono">{{ serverInfo.process_id || '-' }}</span>
                </div>
              </div>
            </div>

            <!-- 2. Memory -->
            <div class="dash-card">
              <div class="dash-card-header">
                <span class="card-ico">📱</span>
                <span class="card-title">Memory</span>
              </div>
              <div class="dash-card-body">
                <div class="info-field-box">
                  <span class="field-label">Used Memory:</span>
                  <span class="field-value font-mono text-green">{{ serverInfo.used_memory_human || serverInfo.used_memory || '0' }}</span>
                </div>
                <div class="info-field-box">
                  <span class="field-label">Used Memory Peak:</span>
                  <span class="field-value font-mono text-green">{{ serverInfo.used_memory_peak_human || serverInfo.used_memory_peak || '0' }}</span>
                </div>
                <div class="info-field-box">
                  <span class="field-label">Used Memory Lua:</span>
                  <span class="field-value font-mono text-green">{{ serverInfo.used_memory_lua_human || serverInfo.used_memory_lua || '0' }}</span>
                </div>
              </div>
            </div>

            <!-- 3. Stats -->
            <div class="dash-card">
              <div class="dash-card-header">
                <span class="card-ico">📋</span>
                <span class="card-title">Stats</span>
              </div>
              <div class="dash-card-body">
                <div class="info-field-box">
                  <span class="field-label">Connected Clients:</span>
                  <span class="field-value font-mono">{{ serverInfo.connected_clients || '-' }}</span>
                </div>
                <div class="info-field-box">
                  <span class="field-label">Total Connections:</span>
                  <span class="field-value font-mono">{{ serverInfo.total_connections_received || '-' }}</span>
                </div>
                <div class="info-field-box">
                  <span class="field-label">Total Commands:</span>
                  <span class="field-value font-mono">{{ serverInfo.total_commands_processed || '-' }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- 中间面板: Key Statistics 表格 -->
          <div class="dash-section-panel">
            <div class="section-panel-header">
              <span class="sec-ico">📊</span>
              <span class="sec-title">Key Statistics</span>
            </div>
            <div class="section-table-wrapper">
              <table class="dash-data-table">
                <thead>
                  <tr>
                    <th class="sortable" @click="sortKeyStats('db')">DB ⬍</th>
                    <th class="sortable" @click="sortKeyStats('keys')">Keys ⬍</th>
                    <th class="sortable" @click="sortKeyStats('expires')">Expires ⬍</th>
                    <th class="sortable" @click="sortKeyStats('avgTtl')">Avg TTL ⬍</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="keyStatsList.length === 0">
                    <td colspan="4" class="table-no-data">No Data</td>
                  </tr>
                  <tr
                    v-for="item in keyStatsList"
                    :key="item.db"
                    class="clickable-row"
                    title="点击切换到该数据库"
                    @click="selectDatabase(item.db)"
                  >
                    <td class="font-mono" style="font-weight: 600; color: #409eff">DB{{ item.db }}</td>
                    <td class="font-mono">{{ item.keys }}</td>
                    <td class="font-mono text-dim">{{ item.expires }}</td>
                    <td class="font-mono">{{ item.avgTtl ? formatTtl(Math.round(item.avgTtl / 1000)) : '-' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- 底部面板: All Redis Info 表格 (带搜索过滤) -->
          <div class="dash-section-panel">
            <div class="section-panel-header with-search">
              <div class="sec-title-group">
                <span class="sec-ico">ℹ</span>
                <span class="sec-title">All Redis Info</span>
              </div>
              <div class="info-filter-input-wrap">
                <input
                  v-model="allInfoFilter"
                  placeholder="Search info..."
                  class="input-all-info-filter font-mono"
                />
                <span class="filter-glass-ico">🔍</span>
              </div>
            </div>
            <div class="section-table-wrapper info-table-scroll">
              <table class="dash-data-table">
                <thead>
                  <tr>
                    <th style="width: 320px" class="sortable" @click="sortAllInfo('key')">Key ⬍</th>
                    <th>Value</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="allInfoList.length === 0">
                    <td colspan="2" class="table-no-data">No Data</td>
                  </tr>
                  <tr
                    v-for="item in allInfoList"
                    :key="item.key"
                    class="info-item-row"
                    @dblclick="copy(item.value, '已复制值')"
                  >
                    <td class="font-mono key-col">{{ item.key }}</td>
                    <td class="font-mono val-col">{{ item.value }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- 选项卡 2: Key 详情与可视化编辑器 -->
        <div
          v-else-if="activeRightTabId.startsWith('key_') && activeKeyDetail"
          class="ardm-key-viewport"
        >
          <!-- Key 头部工具栏 -->
          <div class="key-meta-toolbar">
            <div class="ardm-type-badge font-mono">
              {{ activeKeyDetail.type.charAt(0).toUpperCase() + activeKeyDetail.type.slice(1) }}
            </div>

            <div class="key-name-input-group">
              <input
                v-model="editingKeyName"
                class="ardm-key-input font-mono"
                @keydown.enter="executeRename"
              />
              <button class="btn-inline-apply" title="确认重命名该 Key" @click="executeRename">
                ✓
              </button>
            </div>

            <div class="ttl-control-group">
              <span class="ttl-label font-mono">TTL</span>
              <input
                v-model.number="editTtlVal"
                type="number"
                class="ardm-ttl-input font-mono"
                @keydown.enter="updateTtl(editTtlVal)"
              />
              <button class="btn-ttl-action clear" title="设为永久 (-1)" @click="editTtlVal = -1; updateTtl(-1)">
                ✕
              </button>
              <button class="btn-ttl-action confirm" title="更新 TTL" @click="updateTtl(editTtlVal)">
                ✓
              </button>
            </div>

            <div class="meta-right-buttons">
              <button
                class="btn-tool-square red"
                title="删除该 Key (Delete)"
                @click="deleteKey(activeKeyName)"
              >
                🗑
              </button>
              <button
                class="btn-tool-square green"
                title="重新加载 (Reload)"
                @click="selectKey(activeKeyName)"
              >
                🔄
              </button>
              <button
                class="btn-tool-square blue"
                title="复制原始数据"
                @click="copy(stringEditValue || JSON.stringify(activeKeyDetail.value), '已复制')"
              >
                &lt;&gt;
              </button>
            </div>
          </div>

          <!-- 子工具栏 (格式切换、JSON专属美化压缩、大小标识、复制) -->
          <div class="key-sub-format-bar">
            <div class="format-dropdown-wrap">
              <span class="fmt-ico">🗂</span>
              <select v-model="stringFormat" class="format-select font-mono">
                <option value="Text">Text</option>
                <option value="JSON">JSON</option>
                <option value="Hex">Hex</option>
                <option value="Base64">Base64</option>
              </select>
            </div>

            <!-- JSON 专属格式化工具按钮组 -->
            <template v-if="activeKeyDetail.type === 'string' && stringFormat === 'JSON'">
              <!-- 视图模式切换: Tree 树状 vs Code 代码 -->
              <div class="view-mode-toggle">
                <button
                  :class="['btn-toggle-item', { active: jsonViewMode === 'tree' }]"
                  title="层级可折叠展开的 JSON 树状图"
                  @click="jsonViewMode = 'tree'"
                >
                  🌲 Tree
                </button>
                <button
                  :class="['btn-toggle-item', { active: jsonViewMode === 'code' }]"
                  title="文本源码编辑"
                  @click="jsonViewMode = 'code'"
                >
                  📝 Code
                </button>
              </div>

              <!-- Tree 模式下的展开全部与折叠全部 -->
              <template v-if="jsonViewMode === 'tree' && parsedJsonObject !== null">
                <button class="btn-fmt-action" title="展开全部层级" @click="expandAllJson">
                  <span>▾ 全部展开</span>
                </button>
                <button class="btn-fmt-action" title="折叠全部层级" @click="collapseAllJson">
                  <span>▸ 全部折叠</span>
                </button>
              </template>

              <!-- Code 模式下的格式化与压缩 -->
              <template v-else>
                <button class="btn-fmt-action" title="格式化为缩进美化 JSON (2 空格)" @click="formatJsonValue(2)">
                  <span>✨ 格式化</span>
                </button>
                <button class="btn-fmt-action" title="压缩为单行紧凑 JSON" @click="compactJsonValue">
                  <span>⇥⇤ 压缩</span>
                </button>
              </template>

              <span v-if="jsonValidateState" :class="['json-status-pill', jsonValidateState.valid ? 'valid' : 'invalid']" :title="jsonValidateState.error">
                {{ jsonValidateState.valid ? '✓ Valid' : '✕ 语法错误' }}
              </span>
            </template>

            <div class="size-pill font-mono">
              Size: {{ activeKeyDetail.type === 'string' ? `${activeKeyDetail.size}B` : `${activeKeyDetail.size}项` }}
            </div>

            <button
              class="btn-link-copy"
              @click="copy(stringEditValue || JSON.stringify(activeKeyDetail.value, null, 2), '已复制内容')"
            >
              📄Copy
            </button>

            <span v-if="activeKeyDetail.truncated" class="trunc-pill">
              ⚠️ 仅展示前部分项，保存将受截断保护
            </span>
          </div>

          <!-- 编辑器主体内容 -->
          <div class="ardm-editor-canvas">
            <!-- 1. String -->
            <div v-if="activeKeyDetail.type === 'string'" class="editor-string-wrapper">
              <!-- JSON 树状交互视图 -->
              <div
                v-if="stringFormat === 'JSON' && jsonViewMode === 'tree' && parsedJsonObject !== null"
                class="json-tree-container"
              >
                <JsonTreeNode
                  :value="parsedJsonObject"
                  :collapsed-paths="jsonCollapsedPaths"
                  path="$"
                  @toggle-path="toggleJsonPath"
                  @copy="copy($event, '已复制到剪贴板')"
                />
              </div>

              <!-- JSON 语法异常错误回退引导 -->
              <div
                v-else-if="stringFormat === 'JSON' && jsonViewMode === 'tree' && parsedJsonObject === null"
                class="json-error-fallback"
              >
                <div class="json-err-title">⚠️ 当前内容无法解析为有效的 JSON 树</div>
                <div class="json-err-desc font-mono">{{ jsonValidateState?.error || 'JSON 语法错误' }}</div>
                <button class="btn-switch-code" @click="jsonViewMode = 'code'">切换至 Code 视图排查修改</button>
              </div>

              <!-- 常规文本/代码编辑器 -->
              <textarea
                v-else-if="stringFormat === 'Text' || stringFormat === 'JSON'"
                v-model="stringEditValue"
                class="ardm-textarea font-mono"
                spellcheck="false"
              ></textarea>
              <textarea
                v-else-if="stringFormat === 'Hex'"
                v-model="stringHexView"
                class="ardm-textarea font-mono"
                spellcheck="false"
              ></textarea>
              <textarea
                v-else-if="stringFormat === 'Base64'"
                v-model="stringBase64View"
                class="ardm-textarea font-mono"
                spellcheck="false"
              ></textarea>
            </div>

            <!-- 2. Hash -->
            <div v-else-if="activeKeyDetail.type === 'hash'" class="editor-table-wrapper">
              <div class="table-action-row">
                <input v-model="hashFilter" placeholder="Filter fields…" class="table-filter-input font-mono" />
                <input v-model="newHashField.field" placeholder="New Field" class="table-add-input font-mono" />
                <input v-model="newHashField.value" placeholder="New Value" class="table-add-input font-mono" />
                <button class="btn-table-add" @click="() => { if (newHashField.field.trim()) { hashFields.push({ field: newHashField.field.trim(), value: newHashField.value }); newHashField.field = ''; newHashField.value = ''; } }">
                  + Add
                </button>
              </div>
              <div class="ardm-table-scroll">
                <table class="ardm-data-table">
                  <thead>
                    <tr><th style="width: 35%">Field</th><th>Value</th><th style="width: 50px"></th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(item, idx) in filteredHashFields" :key="idx">
                      <td><input v-model="item.field" class="cell-inp font-mono" /></td>
                      <td><input v-model="item.value" class="cell-inp font-mono" /></td>
                      <td style="text-align: center">
                        <button class="btn-cell-del" @click="hashFields = hashFields.filter(f => f !== item)">✕</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- 3. List -->
            <div v-else-if="activeKeyDetail.type === 'list'" class="editor-table-wrapper">
              <div class="table-action-row">
                <input v-model="newListItem" placeholder="New element value…" class="table-add-input font-mono" style="flex: 1" />
                <button class="btn-table-add" @click="() => { if (newListItem) { listItems.unshift(newListItem); newListItem = ''; } }">LPush</button>
                <button class="btn-table-add" @click="() => { if (newListItem) { listItems.push(newListItem); newListItem = ''; } }">RPush</button>
              </div>
              <div class="ardm-table-scroll">
                <table class="ardm-data-table">
                  <thead>
                    <tr><th style="width: 80px">Index</th><th>Value</th><th style="width: 50px"></th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(val, idx) in listItems" :key="idx">
                      <td class="font-mono text-dim">#{{ idx }}</td>
                      <td><input v-model="listItems[idx]" class="cell-inp font-mono" /></td>
                      <td style="text-align: center">
                        <button class="btn-cell-del" @click="listItems.splice(idx, 1)">✕</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- 4. Set -->
            <div v-else-if="activeKeyDetail.type === 'set'" class="editor-table-wrapper">
              <div class="table-action-row">
                <input v-model="newSetMember" placeholder="New member…" class="table-add-input font-mono" style="flex: 1" />
                <button class="btn-table-add" @click="() => { if (newSetMember && !setMembers.includes(newSetMember)) { setMembers.push(newSetMember); newSetMember = ''; } }">+ Add Member</button>
              </div>
              <div class="ardm-table-scroll">
                <table class="ardm-data-table">
                  <thead>
                    <tr><th>Member</th><th style="width: 50px"></th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(m, idx) in setMembers" :key="idx">
                      <td><input v-model="setMembers[idx]" class="cell-inp font-mono" /></td>
                      <td style="text-align: center">
                        <button class="btn-cell-del" @click="setMembers.splice(idx, 1)">✕</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- 5. ZSet -->
            <div v-else-if="activeKeyDetail.type === 'zset'" class="editor-table-wrapper">
              <div class="table-action-row">
                <input v-model.number="newZSet.score" type="number" placeholder="Score" class="table-add-input font-mono" style="width: 100px" />
                <input v-model="newZSet.member" placeholder="Member" class="table-add-input font-mono" style="flex: 1" />
                <button class="btn-table-add" @click="() => { if (newZSet.member) { zsetMembers.push({ member: newZSet.member, score: Number(newZSet.score) || 0 }); newZSet.member = ''; newZSet.score = 0; } }">+ Add</button>
              </div>
              <div class="ardm-table-scroll">
                <table class="ardm-data-table">
                  <thead>
                    <tr><th style="width: 120px">Score</th><th>Member</th><th style="width: 50px"></th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(zm, idx) in zsetMembers" :key="idx">
                      <td><input v-model.number="zm.score" type="number" class="cell-inp font-mono" /></td>
                      <td><input v-model="zm.member" class="cell-inp font-mono" /></td>
                      <td style="text-align: center">
                        <button class="btn-cell-del" @click="zsetMembers.splice(idx, 1)">✕</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- 6. Stream -->
            <div v-else-if="activeKeyDetail.type === 'stream'" class="editor-table-wrapper">
              <div class="ardm-table-scroll">
                <table class="ardm-data-table">
                  <thead>
                    <tr><th style="width: 220px">Entry ID</th><th>Fields / Values</th><th style="width: 60px"></th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="(entry, eIdx) in streamEntries" :key="eIdx">
                      <td class="font-mono" style="font-weight: 600; color: #409eff">{{ entry.id }}</td>
                      <td class="font-mono text-dim">{{ JSON.stringify(entry.values) }}</td>
                      <td style="text-align: center">
                        <button class="btn-link-copy" @click="copy(JSON.stringify(entry.values, null, 2), '已复制')">Copy</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <!-- ARDM 底部右下角 Save 按钮 -->
          <div class="ardm-bottom-action-bar">
            <button
              :disabled="isSaving"
              class="ardm-btn-save"
              @click="saveActiveKey(false)"
            >
              {{ isSaving ? 'Saving…' : 'Save' }}
            </button>
          </div>
        </div>

        <!-- 选项卡 3: CLI 交互终端视图 -->
        <div
          v-else-if="activeRightTabId.startsWith('cli_')"
          class="ardm-cli-viewport font-mono"
        >
          <div class="cli-top-header">
            <span>Console | {{ connForm.name || `${connForm.host}:${connForm.port}` }} (db{{ currentDB }})</span>
            <button class="btn-clear-term" @click="cliLogs = []">Clear</button>
          </div>
          <div ref="cliOutputRef" class="cli-terminal-body">
            <div v-for="(log, idx) in cliLogs" :key="idx" class="cli-term-line">
              <div class="term-cmd-row">
                <span class="term-arrow">&gt;</span>
                <span class="term-cmd">{{ log.cmd }}</span>
                <span class="term-ms">{{ log.durationMs }}ms</span>
              </div>
              <pre :class="['term-res', log.success ? 'succ' : 'err']">{{ log.result }}</pre>
            </div>
            <div v-if="cliLogs.length === 0" class="cli-empty-text">
              Type any Redis command (e.g. PING, INFO MEMORY, DBSIZE) and press Enter
            </div>
          </div>
          <div class="cli-input-wrapper">
            <span class="term-arrow">&gt;</span>
            <input
              v-model="cliInput"
              placeholder="Type Redis command..."
              class="term-input"
              @keydown.enter="executeCliCmd"
              @keydown="handleCliKeydown"
            />
            <button class="btn-term-exec" @click="executeCliCmd">Run</button>
          </div>
        </div>

        <!-- 空白/状态反馈视口 (连接中反馈 / 错误诊断卡片 / 默认选择提示) -->
        <div v-else class="ardm-empty-viewport">
          <!-- 1. 正在连接中的居中反馈卡片 -->
          <div v-if="isConnecting" class="conn-feedback-card connecting">
            <div class="feedback-spinner"></div>
            <h3 class="feedback-title">正在连接 Redis 服务器...</h3>
            <div class="feedback-sub font-mono">{{ connForm.name || `${connForm.host}:${connForm.port}` }}</div>
            <p class="feedback-tip">正在测试 TCP 网络连通性并校验身份认证，请稍候…</p>
          </div>

          <!-- 2. 连接失败诊断卡片 -->
          <div v-else-if="connectionError" class="conn-feedback-card failed">
            <div class="feedback-err-icon">⚠️</div>
            <h3 class="feedback-title-err">Redis 连接失败</h3>
            <div class="feedback-sub font-mono">
              目标: {{ lastAttemptedConn?.name || `${connForm.host}:${connForm.port}` }} (DB {{ connForm.db }})
            </div>
            <div class="feedback-err-box font-mono">
              {{ connectionError }}
            </div>
            
            <div class="feedback-troubleshoot">
              <div class="troubleshoot-title">💡 常见排查指引:</div>
              <ul class="troubleshoot-list">
                <li>检查目标 Redis 服务是否正常运行并监听对应端口；</li>
                <li>检查主机地址 (Host) 与端口 (Port) 是否输入正确；</li>
                <li>若设置了密码或 ACL 用户名，请核对是否正确填写；</li>
                <li>如果是远程服务器，请检查防火墙、云安全组及 redis.conf 中的 bind/protected-mode 设置；</li>
                <li>如果服务器启用了 SSL/TLS，请确保在连接设置中勾选了 Enable TLS / SSL。</li>
              </ul>
            </div>

            <div class="feedback-actions">
              <button class="btn-fb-retry" @click="retryLastConnection">
                🔄 重试连接
              </button>
              <button class="btn-fb-edit" @click="editLastConnection">
                ✏️ 修改连接配置
              </button>
            </div>
          </div>

          <!-- 3. 常规初始状态 -->
          <div v-else class="empty-default-box">
            <div class="empty-big-ico">⚡</div>
            <p v-if="isConnected">Please select a Key or open Server Info</p>
            <p v-else>请在左侧边栏双击或展开一个 Redis 实例以开始管理</p>
          </div>
        </div>
      </main>
    </div>

    <!-- 模态框 1: 新建连接 / 编辑连接配置 -->
    <div v-if="showNewConnModal" class="modal-overlay" @click.self="showNewConnModal = false">
      <div class="modal-dialog">
        <div class="dialog-header">
          <h3>{{ isEditingConn ? 'Edit Connection' : 'New Connection' }}</h3>
          <button class="btn-dialog-close" @click="showNewConnModal = false">✕</button>
        </div>
        <div class="dialog-body">
          <div class="dialog-field uri-field">
            <label>Quick URI Parse:</label>
            <div class="uri-row">
              <input
                v-model="rawUriInput"
                placeholder="redis://:pass@host:port/0"
                class="dlg-input font-mono"
              />
              <button class="btn-dlg-secondary" @click="parseAndApplyUri">Parse</button>
            </div>
          </div>
          <div class="dialog-field">
            <label>Connection Name:</label>
            <input v-model="connForm.name" placeholder="e.g. Local Redis" class="dlg-input" />
          </div>
          <div class="dialog-row">
            <div class="dialog-field" style="flex: 2">
              <label>Host:</label>
              <input v-model="connForm.host" placeholder="127.0.0.1" class="dlg-input font-mono" />
            </div>
            <div class="dialog-field" style="flex: 1">
              <label>Port:</label>
              <input v-model.number="connForm.port" type="number" class="dlg-input font-mono" />
            </div>
          </div>
          <div class="dialog-row">
            <div class="dialog-field" style="flex: 1">
              <label>Username (ACL):</label>
              <input v-model="connForm.username" placeholder="default" class="dlg-input font-mono" />
            </div>
            <div class="dialog-field" style="flex: 1">
              <label>Password:</label>
              <input v-model="connForm.password" type="password" placeholder="optional" class="dlg-input font-mono" />
            </div>
          </div>
          <div class="dialog-row">
            <div class="dialog-field" style="flex: 1">
              <label>Default DB:</label>
              <input v-model.number="connForm.db" type="number" min="0" max="15" class="dlg-input font-mono" />
            </div>
            <div class="dialog-field" style="flex: 1; justify-content: center">
              <label class="chk-label">
                <input v-model="connForm.useTls" type="checkbox" />
                <span>Enable TLS / SSL</span>
              </label>
            </div>
          </div>
        </div>
        <div class="dialog-footer">
          <button :disabled="isTestingConn" class="btn-dlg-secondary" @click="testConnectionConfig">
            {{ isTestingConn ? 'Testing…' : 'Test Connection' }}
          </button>
          <div class="dialog-footer-right">
            <button class="btn-dlg-cancel" @click="showNewConnModal = false">Cancel</button>
            <button class="btn-dlg-primary" @click="saveConnectionProfile">Save</button>
          </div>
        </div>
      </div>
    </div>

    <!-- 模态框 2: 新建 Key -->
    <div v-if="showNewKeyModal" class="modal-overlay" @click.self="showNewKeyModal = false">
      <div class="modal-dialog">
        <div class="dialog-header">
          <h3>+ New Key (in DB {{ currentDB }})</h3>
          <button class="btn-dialog-close" @click="showNewKeyModal = false">✕</button>
        </div>
        <div class="dialog-body">
          <div class="dialog-field">
            <label>Key Name:</label>
            <input v-model="newKeyForm.key" placeholder="e.g. user:1001:info" class="dlg-input font-mono" />
          </div>
          <div class="dialog-row">
            <div class="dialog-field" style="flex: 1">
              <label>Type:</label>
              <select v-model="newKeyForm.type" class="dlg-select font-mono">
                <option value="string">String</option>
                <option value="hash">Hash</option>
                <option value="list">List</option>
                <option value="set">Set</option>
                <option value="zset">ZSet</option>
              </select>
            </div>
            <div class="dialog-field" style="flex: 1">
              <label>TTL (Seconds, -1 is permanent):</label>
              <input v-model.number="newKeyForm.ttl" type="number" class="dlg-input font-mono" />
            </div>
          </div>
          <div v-if="newKeyForm.type === 'string'" class="dialog-field">
            <label>Initial Value:</label>
            <textarea v-model="newKeyForm.value" class="dlg-textarea font-mono" placeholder="Value..."></textarea>
          </div>
        </div>
        <div class="dialog-footer" style="justify-content: flex-end">
          <button class="btn-dlg-cancel" @click="showNewKeyModal = false">Cancel</button>
          <button class="btn-dlg-primary" @click="handleCreateNewKey">Create</button>
        </div>
      </div>
    </div>

    <!-- 模态框 3: SCAN 参数配置 -->
    <div v-if="showScanConfigModal" class="modal-overlay" @click.self="showScanConfigModal = false">
      <div class="modal-dialog" style="max-width: 360px">
        <div class="dialog-header">
          <h3>SCAN Settings</h3>
          <button class="btn-dialog-close" @click="showScanConfigModal = false">✕</button>
        </div>
        <div class="dialog-body">
          <div class="dialog-field">
            <label>Match Pattern (通配符):</label>
            <input v-model="scanPattern" placeholder="*" class="dlg-input font-mono" />
          </div>
          <div class="dialog-field">
            <label>Batch Count (单批步长):</label>
            <input v-model.number="scanCount" type="number" class="dlg-input font-mono" />
          </div>
        </div>
        <div class="dialog-footer" style="justify-content: flex-end">
          <button class="btn-dlg-primary" @click="showScanConfigModal = false; refreshKeys(true)">Apply &amp; Scan</button>
        </div>
      </div>
    </div>

    <!-- 模态框 4: Slowlog 慢查询 -->
    <div v-if="showSlowlogModal" class="modal-overlay" @click.self="showSlowlogModal = false">
      <div class="modal-dialog" style="max-width: 760px">
        <div class="dialog-header">
          <h3>🐢 Slow Query Log (Slowlog)</h3>
          <button class="btn-dialog-close" @click="showSlowlogModal = false">✕</button>
        </div>
        <div class="dialog-body">
          <div class="slowlog-top-actions">
            <button class="btn-dlg-secondary" @click="openSlowlogModal">🔄 Refresh</button>
            <button class="btn-dlg-danger" @click="resetSlowlog">🗑 Reset Slowlog</button>
          </div>
          <div class="dialog-table-scroll">
            <table class="ardm-data-table">
              <thead>
                <tr>
                  <th style="width: 60px">ID</th>
                  <th style="width: 140px">Time</th>
                  <th style="width: 90px">Duration</th>
                  <th>Command Arguments</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="slowlogList.length === 0">
                  <td colspan="4" class="table-no-data">{{ isLoadingSlowlog ? 'Loading…' : 'No Slow Query Records' }}</td>
                </tr>
                <tr v-for="log in slowlogList" :key="log.id">
                  <td class="font-mono text-dim">#{{ log.id }}</td>
                  <td class="font-mono text-dim">{{ log.time }}</td>
                  <td class="font-mono" style="color: #e6a23c; font-weight: 600">{{ log.durationMicros }}µs</td>
                  <td class="font-mono">{{ (log.args || []).join(' ') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>

    <!-- 模态框 5: 活跃客户端监控 -->
    <div v-if="showClientListModal" class="modal-overlay" @click.self="showClientListModal = false">
      <div class="modal-dialog" style="max-width: 800px">
        <div class="dialog-header">
          <h3>👥 Connected Clients (Client List)</h3>
          <button class="btn-dialog-close" @click="showClientListModal = false">✕</button>
        </div>
        <div class="dialog-body">
          <div class="slowlog-top-actions">
            <button class="btn-dlg-secondary" @click="openClientListModal">🔄 Refresh</button>
          </div>
          <div class="dialog-table-scroll">
            <table class="ardm-data-table">
              <thead>
                <tr>
                  <th style="width: 60px">ID</th>
                  <th>Client Address</th>
                  <th style="width: 80px">Age</th>
                  <th style="width: 80px">Idle</th>
                  <th>Last Command</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="clientList.length === 0">
                  <td colspan="5" class="table-no-data">{{ isLoadingClients ? 'Loading…' : 'No Clients' }}</td>
                </tr>
                <tr v-for="cli in clientList" :key="cli.id">
                  <td class="font-mono text-dim">#{{ cli.id }}</td>
                  <td class="font-mono" style="font-weight: 600; color: #409eff">{{ cli.addr }}</td>
                  <td class="font-mono text-dim">{{ cli.age }}s</td>
                  <td class="font-mono text-dim">{{ cli.idle }}s</td>
                  <td class="font-mono">{{ cli.cmd }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>

    <!-- 模态框 6: Flush DB 确认 -->
    <div v-if="showFlushModal" class="modal-overlay" @click.self="showFlushModal = false">
      <div class="modal-dialog">
        <div class="dialog-header">
          <h3 style="color: #f56c6c">⚠️ Flush DB {{ currentDB }}</h3>
          <button class="btn-dialog-close" @click="showFlushModal = false">✕</button>
        </div>
        <div class="dialog-body">
          <p style="font-size: 13px; color: #606266; margin: 0 0 10px">This will delete all keys in DB {{ currentDB }}. This action cannot be undone.</p>
          <div class="dialog-field">
            <label>Type <code>db{{ currentDB }}</code> to confirm:</label>
            <input v-model="flushConfirmInput" :placeholder="`db${currentDB}`" class="dlg-input font-mono" style="border-color: #f56c6c" />
          </div>
        </div>
        <div class="dialog-footer" style="justify-content: flex-end">
          <button class="btn-dlg-cancel" @click="showFlushModal = false">Cancel</button>
          <button :disabled="flushConfirmInput.trim() !== `db${currentDB}`" class="btn-dlg-danger" @click="executeFlushDB">Flush Now</button>
        </div>
      </div>
    </div>

    <!-- 模态框 7: 通用优雅确认模态弹窗 (替代浏览器原生丑陋的 confirm) -->
    <div v-if="confirmModal.visible" class="modal-overlay" @click.self="confirmModal.visible = false">
      <div class="modal-dialog" style="max-width: 420px">
        <div class="dialog-header">
          <h3 :style="{ color: confirmModal.type === 'danger' ? '#f56c6c' : '#303133' }">
            {{ confirmModal.title }}
          </h3>
          <button class="btn-dialog-close" @click="confirmModal.visible = false">✕</button>
        </div>
        <div class="dialog-body">
          <p style="font-size: 13.5px; color: #5a5e66; line-height: 1.6; margin: 0">
            {{ confirmModal.message }}
          </p>
        </div>
        <div class="dialog-footer" style="justify-content: flex-end">
          <button class="btn-dlg-cancel" @click="confirmModal.visible = false">
            {{ confirmModal.cancelText }}
          </button>
          <button
            :class="confirmModal.type === 'danger' ? 'btn-dlg-danger' : 'btn-dlg-primary'"
            @click="handleConfirmOk"
          >
            {{ confirmModal.confirmText }}
          </button>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
/* ARDM 整体容器 */
.ardm-container {
  display: flex;
  height: 100%;
  width: 100%;
  background: #ffffff;
  color: #2c3e50;
  overflow: hidden;
  box-sizing: border-box;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
}

/* 左侧边栏 (多连接列表常驻) */
.ardm-sidebar {
  width: 290px;
  min-width: 250px;
  max-width: 400px;
  background: #ffffff;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #e4e7ed;
  flex-shrink: 0;
}

/* 顶部操作条 (New Connection + 2个浅蓝按钮) */
.sidebar-top-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px 8px;
}

.btn-new-conn {
  flex: 1;
  background: #8b929d;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 6px 12px;
  font-size: 12.5px;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  cursor: pointer;
  transition: background 0.15s;
}
.btn-new-conn:hover {
  background: #757c87;
}
.icon-circle-minus {
  font-size: 13px;
}

.btn-icon-square {
  background: #ecf5ff;
  border: 1px solid #d9ecff;
  border-radius: 4px;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: #409eff;
  transition: all 0.15s;
}
.btn-icon-square:hover:not(:disabled) {
  background: #409eff;
  color: #ffffff;
}
.btn-icon-square:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

/* 连接搜索框 */
.conn-search-bar {
  margin: 0 12px 6px;
  position: relative;
  display: flex;
  align-items: center;
}
.input-search-conn {
  width: 100%;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 5px 26px 5px 8px;
  font-size: 12px;
  outline: none;
  color: #606266;
}
.input-search-conn:focus {
  border-color: #409eff;
}
.search-glass-ico {
  position: absolute;
  right: 8px;
  font-size: 11px;
  color: #909399;
  pointer-events: none;
}

/* 多连接并存的滚动树列表 */
.connections-tree-scroll {
  flex: 1;
  overflow-y: auto;
  padding: 4px 6px 12px;
}
.connection-node-box {
  margin-bottom: 4px;
  border-radius: 6px;
  transition: all 0.2s ease;
  border: 1px solid transparent;
}
.connection-node-box.is-expanded {
  margin-top: 4px;
  margin-bottom: 12px;
  background: #f8fafc;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  overflow: hidden;
}

/* 连接节点条目头 */
.connection-item-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 8px;
  border-radius: 5px;
  cursor: pointer;
  transition: background 0.15s;
}
.connection-item-header:hover {
  background: #f5f7fa;
}
.connection-item-header.active {
  background: #e6f1fc;
}
.connection-node-box.is-expanded .connection-item-header {
  background: #eaf2fb;
  border-bottom: 1px solid #dce6f2;
  border-bottom-left-radius: 0;
  border-bottom-right-radius: 0;
  padding: 7px 8px;
}
.conn-tree-arrow {
  font-size: 10px;
  color: #909399;
  width: 10px;
  user-select: none;
}
.conn-status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #c0c4cc;
  flex-shrink: 0;
}
.conn-status-dot.online {
  background: #67c23a;
}
.conn-status-dot.connecting {
  background: #409eff;
  animation: pulse-dot 1s infinite alternate;
}
.conn-status-dot.failed {
  background: #f56c6c;
}

@keyframes pulse-dot {
  from { opacity: 0.4; }
  to { opacity: 1; }
}

.badge-conn-state {
  font-size: 11px;
  padding: 1px 5px;
  border-radius: 3px;
  font-weight: 500;
  margin-right: 4px;
}
.badge-conn-state.connecting {
  background: #ecf5ff;
  color: #409eff;
  border: 1px solid #d9ecff;
}
.badge-conn-state.failed {
  background: #fef0f0;
  color: #f56c6c;
  border: 1px solid #fde2e2;
}

.inline-spinner {
  display: inline-block;
  width: 9px;
  height: 9px;
  border: 1.5px solid #dcdfe6;
  border-top-color: #409eff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
.conn-title-text {
  flex: 1;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.connection-item-header.active .conn-title-text {
  color: #1a1a1a;
}
.conn-actions-wrap {
  display: flex;
  align-items: center;
  gap: 5px;
}
.act-link {
  font-size: 12px;
  color: #909399;
  cursor: pointer;
  padding: 1px 2px;
}
.act-link:hover {
  color: #409eff;
}
.act-link.green {
  color: #67c23a;
}
.act-link.danger:hover {
  color: #f56c6c;
}
.act-link.spinning {
  display: inline-block;
  animation: spin 0.8s linear infinite;
  pointer-events: none;
}

/* 激活连接展开内容 */
.active-conn-expanded-panel {
  padding: 6px 6px 4px;
}

/* DB 切换与 New Key 行 */
.db-control-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px 6px;
}
.db-select {
  flex: 1;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 4px 6px;
  font-size: 12px;
  color: #606266;
  outline: none;
  background: #ffffff;
}
.btn-new-key {
  border: 1px solid #dcdfe6;
  background: #ffffff;
  border-radius: 4px;
  padding: 4px 10px;
  font-size: 11.5px;
  color: #606266;
  cursor: pointer;
  transition: all 0.15s;
}
.btn-new-key:hover {
  border-color: #409eff;
  color: #409eff;
}

/* 搜索框行 */
.sidebar-search-row {
  margin: 0 6px 6px;
  display: flex;
  align-items: center;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 0 6px;
  background: #ffffff;
}
.sidebar-search-row:focus-within {
  border-color: #409eff;
}
.input-search-key {
  flex: 1;
  border: none;
  outline: none;
  padding: 5px 4px;
  font-size: 12px;
  color: #606266;
}
.search-addons {
  display: flex;
  align-items: center;
  gap: 5px;
}
.addon-ico {
  font-size: 11.5px;
  color: #909399;
  cursor: pointer;
}
.addon-ico:hover {
  color: #409eff;
}
.addon-ico.clear-ico {
  font-size: 11px;
}
.tree-checkbox-wrap {
  display: flex;
  align-items: center;
  cursor: pointer;
}
.tree-chk {
  cursor: pointer;
  margin: 0;
}

/* Key 列表视口 */
.keys-list-viewport {
  max-height: 380px;
  overflow-y: auto;
  padding: 2px 6px;
}
.no-data-placeholder {
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 500;
  color: #b0b4ba;
}

/* 列表条目与独立根节点条目 */
.tree-root-key-leaf-row {
  display: flex;
  align-items: center;
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
  transition: background 0.1s;
}
.tree-root-key-leaf-row:hover {
  background: #f0f2f5;
  color: #303133;
}
.tree-root-key-leaf-row.active {
  background: #e6f1fc;
  color: #409eff;
  font-weight: 600;
}

.key-list-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
}
.key-list-item:hover {
  background: #f5f7fa;
}
.key-list-item.active {
  background: #e6f1fc;
  color: #409eff;
  font-weight: 600;
}
.key-name {
  flex: 1;
  color: #606266;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 树形视图 */
.tree-dir-node {
  margin-bottom: 2px;
}
.dir-header-row {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px 6px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
}
.dir-header-row:hover {
  background: #f5f7fa;
}
.dir-arrow-ico {
  font-size: 10px;
  color: #909399;
  width: 10px;
}
.dir-folder-ico {
  font-size: 12px;
}
.dir-title-text {
  font-weight: 500;
}
.dir-badge {
  font-size: 11px;
  color: #909399;
}
.dir-sub-items {
  padding-left: 12px;
}

.tree-root-key-leaf-row {
  display: flex;
  align-items: center;
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  color: #606266;
  transition: background 0.1s;
}
.tree-root-key-leaf-row:hover {
  background: #f0f2f5;
  color: #303133;
}
.tree-root-key-leaf-row.active {
  background: #e4e7ed;
  color: #1a1a1a;
  font-weight: 500;
}

/* 类型徽标 */
.type-pill {
  font-size: 9px;
  font-weight: 600;
  padding: 1px 4px;
  border-radius: 3px;
  color: #ffffff;
  min-width: 30px;
  text-align: center;
}
.type-pill.string { background: #409eff; }
.type-pill.hash { background: #67c23a; }
.type-pill.list { background: #e6a23c; }
.type-pill.set { background: #909399; }
.type-pill.zset { background: #f56c6c; }
.type-pill.stream { background: #20b2aa; }

/* 底部操作栏 (load more / load all) */
.sidebar-bottom-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 6px 8px;
  border-top: 1px solid #ebeef5;
  margin-top: 4px;
}
.btn-load-more {
  flex: 1;
  background: #ffffff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 5px;
  font-size: 11.5px;
  color: #606266;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  cursor: pointer;
  transition: all 0.15s;
}
.btn-load-more:hover:not(:disabled) {
  border-color: #409eff;
  color: #409eff;
}
.btn-load-more:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.btn-spin-ico {
  font-size: 11px;
}
.btn-load-all {
  flex: 1;
  background: #f7a9a9;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 5px;
  font-size: 11.5px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s;
}
.btn-load-all:hover:not(:disabled) {
  background: #f56c6c;
}
.btn-load-all:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 分隔线 */
.ardm-resizer-line {
  width: 1px;
  background: #e4e7ed;
  flex-shrink: 0;
}

/* 右侧主工作区 */
.ardm-main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #fafbfc;
}

/* 顶部 Tab 栏 */
.ardm-tabs-header {
  height: 38px;
  background: #ffffff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  flex-shrink: 0;
}
.tabs-scroll-area {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  flex: 1;
}
.ardm-tab-pill {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border-radius: 4px;
  font-size: 12px;
  color: #606266;
  cursor: pointer;
  background: #f4f4f5;
  transition: all 0.15s;
  white-space: nowrap;
}
.ardm-tab-pill:hover {
  background: #e9e9eb;
}
.ardm-tab-pill.active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 600;
}
.tab-pill-icon {
  font-size: 12px;
}
.tab-pill-close {
  font-size: 11px;
  color: #909399;
  border-radius: 50%;
  width: 14px;
  height: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.tab-pill-close:hover {
  background: #dcdfe6;
  color: #606266;
}

/* Auto Refresh 开关 */
.auto-refresh-switch {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #606266;
  margin-left: 10px;
}
.auto-ref-label {
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  user-select: none;
  transition: color 0.15s;
}
.auto-ref-label.active {
  color: #409eff;
  font-weight: 600;
}
.refresh-cycle-badge {
  font-size: 10px;
  padding: 0 4px;
  border-radius: 3px;
  background: rgba(0, 0, 0, 0.06);
  color: #909399;
}
.auto-ref-label.active .refresh-cycle-badge {
  background: rgba(64, 158, 255, 0.15);
  color: #409eff;
  font-weight: 600;
}
.refresh-live-spin {
  font-size: 11px;
  display: inline-block;
  animation: spin 0.8s linear infinite;
}
.switch-control {
  position: relative;
  display: inline-block;
  width: 32px;
  height: 18px;
}
.switch-control input {
  opacity: 0;
  width: 0;
  height: 0;
}
.slider-thumb {
  position: absolute;
  cursor: pointer;
  top: 0; left: 0; right: 0; bottom: 0;
  background-color: #dcdfe6;
  transition: .3s;
  border-radius: 18px;
}
.slider-thumb:before {
  position: absolute;
  content: "";
  height: 14px;
  width: 14px;
  left: 2px;
  bottom: 2px;
  background-color: white;
  transition: .3s;
  border-radius: 50%;
}
.switch-control input:checked + .slider-thumb {
  background-color: #409eff;
}
.switch-control input:checked + .slider-thumb:before {
  transform: translateX(14px);
}

/* 仪表盘 Dashboard (Server Info) */
.ardm-dashboard-viewport {
  flex: 1;
  overflow-y: auto;
  padding: 16px 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* 3 列信息卡片网格 */
.dashboard-cards-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}
.dash-card {
  background: #ffffff;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.03);
  padding: 14px 16px;
}
.dash-card-header {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 12px;
}
.card-ico {
  font-size: 14px;
}
.card-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #303133;
}
.dash-card-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.info-field-box {
  background: #f4f5f7;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 6px 10px;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.field-label {
  color: #909399;
}
.field-value {
  color: #303133;
  font-weight: 500;
}
.text-green {
  color: #67c23a !important;
  font-weight: 600;
}

/* 表格面板 */
.dash-section-panel {
  background: #ffffff;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.03);
  padding: 14px 16px;
}
.section-panel-header {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 12px;
}
.section-panel-header.with-search {
  justify-content: space-between;
}
.sec-title-group {
  display: flex;
  align-items: center;
  gap: 6px;
}
.sec-ico {
  font-size: 14px;
}
.sec-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #303133;
}
.info-filter-input-wrap {
  position: relative;
  display: flex;
  align-items: center;
}
.input-all-info-filter {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 4px 24px 4px 8px;
  font-size: 11.5px;
  outline: none;
  width: 160px;
  background: #ffffff;
}
.input-all-info-filter:focus {
  border-color: #409eff;
}
.filter-glass-ico {
  position: absolute;
  right: 6px;
  font-size: 11px;
  color: #909399;
  pointer-events: none;
}
.section-table-wrapper {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  overflow: hidden;
}
.info-table-scroll {
  max-height: 280px;
  overflow-y: auto;
}
.dash-data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  text-align: left;
}
.dash-data-table th {
  background: #fafafa;
  color: #909399;
  font-weight: 500;
  padding: 8px 12px;
  border-bottom: 1px solid #ebeef5;
}
.dash-data-table th.sortable {
  cursor: pointer;
  user-select: none;
}
.dash-data-table th.sortable:hover {
  color: #409eff;
}
.dash-data-table td {
  padding: 8px 12px;
  border-bottom: 1px solid #ebeef5;
  color: #606266;
}
.dash-data-table tr:last-child td {
  border-bottom: none;
}
.table-no-data {
  text-align: center;
  color: #b0b4ba;
  padding: 30px !important;
  font-size: 13px;
}
.clickable-row {
  cursor: pointer;
}
.clickable-row:hover {
  background: #f5f7fa;
}
.info-item-row:hover {
  background: #f5f7fa;
}
.key-col {
  color: #303133;
  font-weight: 500;
}
.val-col {
  color: #606266;
}

/* Key 详情视口 */
.ardm-key-viewport {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.key-meta-toolbar {
  height: 48px;
  background: #ffffff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  padding: 0 16px;
  gap: 12px;
}
.ardm-type-badge {
  background: #ffba00;
  color: #ffffff;
  font-size: 11px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 4px;
}
.key-name-input-group {
  flex: 1;
  display: flex;
  align-items: center;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  background: #ffffff;
  padding-right: 4px;
}
.key-name-input-group:focus-within {
  border-color: #409eff;
}
.ardm-key-input {
  flex: 1;
  border: none;
  outline: none;
  padding: 6px 10px;
  font-size: 12.5px;
  color: #303133;
}
.btn-inline-apply {
  background: none;
  border: none;
  color: #67c23a;
  font-size: 14px;
  cursor: pointer;
  padding: 2px 6px;
}
.ttl-control-group {
  display: flex;
  align-items: center;
  gap: 4px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 2px 6px;
  background: #ffffff;
}
.ttl-label {
  font-size: 11.5px;
  font-weight: 600;
  color: #909399;
}
.ardm-ttl-input {
  width: 65px;
  border: none;
  outline: none;
  font-size: 12px;
  color: #606266;
}
.btn-ttl-action {
  background: none;
  border: none;
  font-size: 11px;
  cursor: pointer;
  padding: 2px 4px;
}
.btn-ttl-action.clear { color: #f56c6c; }
.btn-ttl-action.confirm { color: #67c23a; }

.meta-right-buttons {
  display: flex;
  gap: 6px;
}
.btn-tool-square {
  width: 30px;
  height: 30px;
  border-radius: 4px;
  border: none;
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  cursor: pointer;
  transition: opacity 0.15s;
}
.btn-tool-square:hover { opacity: 0.85; }
.btn-tool-square.red { background: #f56c6c; }
.btn-tool-square.green { background: #67c23a; }
.btn-tool-square.blue { background: #409eff; }

/* 子工具栏 */
.key-sub-format-bar {
  height: 36px;
  background: #ffffff;
  border-bottom: 1px solid #ebeef5;
  display: flex;
  align-items: center;
  padding: 0 16px;
  gap: 16px;
}
.format-dropdown-wrap {
  display: flex;
  align-items: center;
  gap: 4px;
}
.fmt-ico { font-size: 12px; }
.format-select {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 2px 8px;
  font-size: 11.5px;
  outline: none;
  color: #606266;
  background: #ffffff;
}
.btn-fmt-action {
  background: #f0f2f5;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 2px 8px;
  font-size: 11.5px;
  color: #606266;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 3px;
  transition: all 0.15s;
}
.btn-fmt-action:hover {
  background: #ecf5ff;
  border-color: #c6e2ff;
  color: #409eff;
}
.json-status-pill {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 3px;
  font-weight: 500;
}
.json-status-pill.valid {
  background: #f0f9eb;
  color: #67c23a;
  border: 1px solid #e1f3d8;
}
.json-status-pill.invalid {
  background: #fef0f0;
  color: #f56c6c;
  border: 1px solid #fde2e2;
}

/* JSON 视图模式切换器 (Tree vs Code) */
.view-mode-toggle {
  display: flex;
  background: #f0f2f5;
  padding: 2px;
  border-radius: 4px;
  border: 1px solid #dcdfe6;
}
.btn-toggle-item {
  background: none;
  border: none;
  padding: 2px 7px;
  font-size: 11.5px;
  color: #606266;
  border-radius: 3px;
  cursor: pointer;
  transition: all 0.15s;
}
.btn-toggle-item:hover {
  color: #303133;
}
.btn-toggle-item.active {
  background: #ffffff;
  color: #409eff;
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

/* JSON 树容器与回退 */
.json-tree-container {
  flex: 1;
  overflow: auto;
  background: #ffffff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 10px 14px;
}
.json-error-fallback {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: #ffffff;
  border: 1px dashed #f56c6c;
  border-radius: 4px;
  padding: 24px;
}
.json-err-title {
  color: #f56c6c;
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 6px;
}
.json-err-desc {
  font-size: 12px;
  color: #909399;
  margin-bottom: 14px;
}
.btn-switch-code {
  background: #409eff;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 6px 14px;
  font-size: 12px;
  cursor: pointer;
}
.btn-switch-code:hover {
  background: #66b1ff;
}
.size-pill {
  font-size: 11.5px;
  color: #909399;
}
.btn-link-copy {
  background: none;
  border: none;
  color: #409eff;
  font-size: 11.5px;
  cursor: pointer;
}
.trunc-pill {
  font-size: 11px;
  color: #e6a23c;
  background: #fdf6ec;
  padding: 2px 6px;
  border-radius: 3px;
}

/* 编辑器画布 */
.ardm-editor-canvas {
  flex: 1;
  overflow: hidden;
  padding: 12px 16px;
  display: flex;
  flex-direction: column;
}
.editor-string-wrapper {
  flex: 1;
  display: flex;
}
.ardm-textarea {
  flex: 1;
  width: 100%;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 10px 12px;
  font-size: 12.5px;
  line-height: 1.5;
  outline: none;
  resize: none;
  background: #ffffff;
  color: #303133;
}
.ardm-textarea:focus { border-color: #409eff; }

/* 表格类数据结构编辑器 (Hash/List/Set/ZSet) */
.editor-table-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.table-action-row {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}
.table-filter-input, .table-add-input {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 5px 8px;
  font-size: 12px;
  outline: none;
}
.table-filter-input:focus, .table-add-input:focus { border-color: #409eff; }
.btn-table-add {
  background: #409eff;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 5px 12px;
  font-size: 12px;
  cursor: pointer;
}
.ardm-table-scroll {
  flex: 1;
  overflow-y: auto;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  background: #ffffff;
}
.ardm-data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.ardm-data-table th {
  background: #fafafa;
  color: #909399;
  font-weight: 500;
  padding: 8px 10px;
  border-bottom: 1px solid #ebeef5;
  text-align: left;
}
.ardm-data-table td {
  padding: 6px 10px;
  border-bottom: 1px solid #ebeef5;
}
.cell-inp {
  width: 100%;
  border: 1px solid transparent;
  padding: 3px 6px;
  font-size: 12px;
  outline: none;
  border-radius: 3px;
}
.cell-inp:hover { border-color: #dcdfe6; }
.cell-inp:focus { border-color: #409eff; background: #ffffff; }
.btn-cell-del {
  background: none;
  border: none;
  color: #f56c6c;
  cursor: pointer;
  font-size: 12px;
}

/* 底部 Save 按钮 */
.ardm-bottom-action-bar {
  height: 48px;
  background: #ffffff;
  border-top: 1px solid #ebeef5;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 16px;
}
.ardm-btn-save {
  background: #409eff;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 7px 24px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s;
}
.ardm-btn-save:hover:not(:disabled) { background: #66b1ff; }
.ardm-btn-save:disabled { opacity: 0.5; cursor: not-allowed; }

/* CLI 控制台 */
.ardm-cli-viewport {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  color: #d4d4d4;
  overflow: hidden;
}
.cli-top-header {
  height: 36px;
  background: #252526;
  border-bottom: 1px solid #333333;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 14px;
  font-size: 12px;
  color: #858585;
}
.btn-clear-term {
  background: none;
  border: 1px solid #444444;
  color: #858585;
  border-radius: 3px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
}
.btn-clear-term:hover { color: #ffffff; border-color: #666666; }
.cli-terminal-body {
  flex: 1;
  overflow-y: auto;
  padding: 12px 14px;
  font-size: 12.5px;
  line-height: 1.5;
}
.cli-term-line { margin-bottom: 10px; }
.term-cmd-row {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #4ec9b0;
}
.term-arrow { color: #dcdcaa; }
.term-ms { font-size: 11px; color: #6a9955; margin-left: auto; }
.term-res {
  margin: 4px 0 0 14px;
  white-space: pre-wrap;
  word-break: break-all;
}
.term-res.succ { color: #ce9178; }
.term-res.err { color: #f48771; }
.cli-empty-text { color: #666666; font-style: italic; }
.cli-input-wrapper {
  height: 42px;
  background: #252526;
  border-top: 1px solid #333333;
  display: flex;
  align-items: center;
  padding: 0 14px;
  gap: 8px;
}
.term-input {
  flex: 1;
  background: transparent;
  border: none;
  outline: none;
  color: #ffffff;
  font-family: inherit;
  font-size: 12.5px;
}
.btn-term-exec {
  background: #0e639c;
  color: #ffffff;
  border: none;
  border-radius: 3px;
  padding: 4px 12px;
  font-size: 11.5px;
  cursor: pointer;
}

/* 空白视口与连接状态诊断卡片 */
.ardm-empty-viewport {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  overflow-y: auto;
  min-height: 0;
  box-sizing: border-box;
  padding: 16px 20px 24px;
  background: #fbfcfd;
}
.empty-default-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin: auto 0;
}
.empty-big-ico { font-size: 48px; margin-bottom: 12px; opacity: 0.4; }

/* 反馈诊断卡片通用 */
.conn-feedback-card {
  background: #ffffff;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 18px 24px 20px;
  max-width: 580px;
  width: 100%;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.04);
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  margin: auto 0;
  flex-shrink: 0;
  box-sizing: border-box;
}
.conn-feedback-card.failed {
  border-color: #fde2e2;
}
.conn-feedback-card.connecting {
  border-color: #d9ecff;
}

.feedback-spinner {
  width: 36px;
  height: 36px;
  border: 3px solid #ebeef5;
  border-top-color: #409eff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
  margin-bottom: 12px;
}
.feedback-title {
  margin: 0 0 4px;
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}
.feedback-err-icon {
  font-size: 32px;
  color: #f56c6c;
  margin-bottom: 6px;
  line-height: 1;
}
.feedback-title-err {
  margin: 0 0 4px;
  font-size: 16px;
  font-weight: 600;
  color: #f56c6c;
}
.feedback-sub {
  font-size: 12.5px;
  color: #606266;
  margin-bottom: 8px;
}
.feedback-tip {
  margin: 0;
  font-size: 12px;
  color: #909399;
}
.feedback-err-box {
  background: #fef0f0;
  border: 1px solid #fde2e2;
  color: #f56c6c;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 12px;
  text-align: left;
  width: 100%;
  box-sizing: border-box;
  margin-bottom: 12px;
  word-break: break-all;
  white-space: pre-wrap;
  line-height: 1.45;
  max-height: 80px;
  overflow-y: auto;
}
.feedback-troubleshoot {
  background: #fafafa;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  padding: 10px 14px;
  width: 100%;
  box-sizing: border-box;
  text-align: left;
  margin-bottom: 16px;
}
.troubleshoot-title {
  font-size: 12px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 6px;
}
.troubleshoot-list {
  margin: 0;
  padding-left: 18px;
  font-size: 11.5px;
  color: #606266;
  line-height: 1.55;
}
.feedback-actions {
  display: flex;
  gap: 12px;
  width: 100%;
  justify-content: center;
  margin-top: 2px;
}
.btn-fb-retry {
  background: #409eff;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 7px 22px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s;
}
.btn-fb-retry:hover { background: #66b1ff; }
.btn-fb-edit {
  background: #ffffff;
  color: #606266;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 7px 20px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.15s;
}
.btn-fb-edit:hover {
  border-color: #c6e2ff;
  color: #409eff;
  background: #ecf5ff;
}

/* 模态框通用 */
.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.modal-dialog {
  background: #ffffff;
  border-radius: 6px;
  width: 90%;
  max-width: 520px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.dialog-header {
  padding: 12px 16px;
  border-bottom: 1px solid #ebeef5;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.dialog-header h3 { margin: 0; font-size: 14px; color: #303133; }
.btn-dialog-close { background: none; border: none; font-size: 14px; color: #909399; cursor: pointer; }
.dialog-body { padding: 16px; display: flex; flex-direction: column; gap: 12px; }
.dialog-field { display: flex; flex-direction: column; gap: 6px; }
.dialog-field label { font-size: 12px; color: #606266; }
.dialog-row { display: flex; gap: 10px; }
.dlg-input, .dlg-select {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 6px 10px;
  font-size: 12.5px;
  outline: none;
  color: #303133;
}
.dlg-input:focus, .dlg-select:focus { border-color: #409eff; }
.dlg-textarea {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 8px 10px;
  font-size: 12px;
  outline: none;
  min-height: 80px;
  resize: vertical;
}
.chk-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  cursor: pointer;
}
.uri-field { background: #fafafa; padding: 8px 10px; border-radius: 4px; border: 1px dashed #dcdfe6; }
.uri-row { display: flex; gap: 6px; }
.dialog-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 16px;
  border-top: 1px solid #ebeef5;
  background: #fafafa;
}
.dialog-footer-right { display: flex; gap: 8px; }
.btn-dlg-secondary {
  background: #ffffff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 5px 12px;
  font-size: 12px;
  color: #606266;
  cursor: pointer;
}
.btn-dlg-cancel {
  background: #ffffff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 5px 14px;
  font-size: 12px;
  color: #606266;
  cursor: pointer;
}
.btn-dlg-primary {
  background: #409eff;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 5px 16px;
  font-size: 12px;
  cursor: pointer;
}
.btn-dlg-danger {
  background: #f56c6c;
  color: #ffffff;
  border: none;
  border-radius: 4px;
  padding: 5px 14px;
  font-size: 12px;
  cursor: pointer;
}
.slowlog-top-actions { display: flex; gap: 8px; margin-bottom: 8px; }
.dialog-table-scroll { max-height: 400px; overflow-y: auto; border: 1px solid #ebeef5; border-radius: 4px; }

</style>

<style>
/* ==========================================================================
   Redis Client 暗黑主题全局规则 (Dark Theme Global Overrides)
   ========================================================================== */
html[data-theme="dark"] .ardm-container {
  background: var(--bg, #1b2636) !important;
  color: var(--text, #eaf0f7) !important;
}

html[data-theme="dark"] .ardm-sidebar {
  background: var(--bg-panel, #223047) !important;
  border-right-color: var(--border, rgba(255, 255, 255, 0.08)) !important;
}

html[data-theme="dark"] .ardm-resizer-line {
  background: var(--border, rgba(255, 255, 255, 0.08)) !important;
}

html[data-theme="dark"] .ardm-main-content {
  background: var(--bg, #1b2636) !important;
}

/* 侧边栏顶部按钮与搜索框 */
html[data-theme="dark"] .btn-new-conn {
  background: #334155 !important;
  color: #f8fafc !important;
  border: 1px solid rgba(255, 255, 255, 0.12) !important;
}
html[data-theme="dark"] .btn-new-conn:hover {
  background: #475569 !important;
}

html[data-theme="dark"] .btn-icon-square {
  background: rgba(90, 169, 255, 0.12) !important;
  border-color: rgba(90, 169, 255, 0.25) !important;
  color: #5aa9ff !important;
}
html[data-theme="dark"] .btn-icon-square:hover:not(:disabled) {
  background: #409eff !important;
  color: #ffffff !important;
}

html[data-theme="dark"] .input-search-conn {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .input-search-conn:focus {
  border-color: #5aa9ff !important;
}
html[data-theme="dark"] .search-glass-ico {
  color: #94a3b8 !important;
}

/* 连接树节点列表与卡片式展开高对比度适配 */
html[data-theme="dark"] .connections-tree-scroll {
  background: transparent !important;
}
html[data-theme="dark"] .connection-node-box {
  border: 1px solid transparent !important;
}
html[data-theme="dark"] .connection-node-box:hover:not(.is-expanded) {
  background: rgba(255, 255, 255, 0.04) !important;
  border-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .connection-node-box.is-expanded {
  background: rgba(0, 0, 0, 0.28) !important;
  border: 1px solid rgba(90, 169, 255, 0.35) !important;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4) !important;
  margin-top: 6px !important;
  margin-bottom: 14px !important;
}
html[data-theme="dark"] .connection-node-box.is-expanded .connection-item-header {
  background: rgba(90, 169, 255, 0.16) !important;
  border-bottom: 1px solid rgba(90, 169, 255, 0.25) !important;
}
html[data-theme="dark"] .connection-node-box.is-expanded .conn-title-text {
  color: #5aa9ff !important;
  font-weight: 700 !important;
}
html[data-theme="dark"] .connection-node-box.is-expanded .conn-tree-arrow {
  color: #5aa9ff !important;
}
html[data-theme="dark"] .connection-item-header:hover {
  background: rgba(255, 255, 255, 0.05) !important;
}
html[data-theme="dark"] .connection-item-header.active {
  background: rgba(90, 169, 255, 0.18) !important;
}
html[data-theme="dark"] .conn-title-text,
html[data-theme="dark"] .conn-name-text {
  color: #e2e8f0 !important;
}
html[data-theme="dark"] .connection-item-header.active .conn-title-text,
html[data-theme="dark"] .connection-item-header.active .conn-name-text {
  color: #ffffff !important;
}
html[data-theme="dark"] .act-link {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .act-link:hover {
  color: #5aa9ff !important;
}

/* DB 选择框与 Key 搜索框 */
html[data-theme="dark"] .db-select {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .btn-new-key {
  background: rgba(255, 255, 255, 0.06) !important;
  border-color: rgba(255, 255, 255, 0.14) !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .btn-new-key:hover {
  background: rgba(90, 169, 255, 0.15) !important;
  border-color: #5aa9ff !important;
  color: #5aa9ff !important;
}

/* Key 搜索输入框行 (Enter To Search) */
html[data-theme="dark"] .sidebar-search-row {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
}
html[data-theme="dark"] .sidebar-search-row:focus-within {
  border-color: #5aa9ff !important;
}
html[data-theme="dark"] .input-search-key {
  background: transparent !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .addon-ico {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .addon-ico:hover {
  color: #5aa9ff !important;
}
html[data-theme="dark"] .tree-checkbox-wrap {
  color: #94a3b8 !important;
}

/* 树形模式与平铺模式 Key 悬停及激活选中效果 */
html[data-theme="dark"] .tree-root-key-leaf-row,
html[data-theme="dark"] .tree-key-leaf-row,
html[data-theme="dark"] .key-list-item {
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .tree-root-key-leaf-row:hover,
html[data-theme="dark"] .tree-key-leaf-row:hover,
html[data-theme="dark"] .key-list-item:hover {
  background: rgba(255, 255, 255, 0.08) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .tree-root-key-leaf-row.active,
html[data-theme="dark"] .tree-key-leaf-row.active,
html[data-theme="dark"] .key-list-item.active {
  background: rgba(90, 169, 255, 0.25) !important;
  color: #5aa9ff !important;
  font-weight: 600 !important;
  box-shadow: inset 2px 0 0 #5aa9ff !important;
}

html[data-theme="dark"] .btn-load-more {
  background: rgba(255, 255, 255, 0.06) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #94a3b8 !important;
}
html[data-theme="dark"] .btn-load-more:hover {
  background: rgba(255, 255, 255, 0.1) !important;
  color: #ffffff !important;
}

/* 选项卡栏 Tabs Header */
html[data-theme="dark"] .ardm-tabs-header {
  background: var(--bg-panel, #223047) !important;
  border-bottom-color: var(--border, rgba(255, 255, 255, 0.08)) !important;
}
html[data-theme="dark"] .ardm-tab-pill {
  background: rgba(255, 255, 255, 0.06) !important;
  color: #94a3b8 !important;
}
html[data-theme="dark"] .ardm-tab-pill:hover {
  background: rgba(255, 255, 255, 0.1) !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .ardm-tab-pill.active {
  background: var(--bg, #1b2636) !important;
  color: #5aa9ff !important;
  box-shadow: inset 0 -2px 0 #5aa9ff !important;
}
html[data-theme="dark"] .tab-pill-close:hover {
  background: rgba(255, 255, 255, 0.15) !important;
  color: #ffffff !important;
}
html[data-theme="dark"] .auto-refresh-switch {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .auto-ref-label {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .auto-ref-label.active {
  color: #5aa9ff !important;
  font-weight: 600 !important;
}
html[data-theme="dark"] .refresh-cycle-badge {
  background: rgba(255, 255, 255, 0.08) !important;
  color: #94a3b8 !important;
}
html[data-theme="dark"] .auto-ref-label.active .refresh-cycle-badge {
  background: rgba(90, 169, 255, 0.22) !important;
  color: #5aa9ff !important;
}
html[data-theme="dark"] .slider-thumb {
  background-color: #374151 !important;
}
html[data-theme="dark"] .slider-thumb:before {
  background-color: #9ca3af !important;
}
html[data-theme="dark"] .switch-control input:checked + .slider-thumb {
  background-color: #2563eb !important;
}
html[data-theme="dark"] .switch-control input:checked + .slider-thumb:before {
  background-color: #ffffff !important;
  transform: translateX(14px) !important;
}

/* Key 详情工具栏 */
html[data-theme="dark"] .key-meta-toolbar {
  background: var(--bg-panel, #223047) !important;
  border-bottom-color: var(--border, rgba(255, 255, 255, 0.08)) !important;
}
html[data-theme="dark"] .key-name-input-group {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.15) !important;
}
html[data-theme="dark"] .key-name-input-group:focus-within {
  border-color: #5aa9ff !important;
}
html[data-theme="dark"] .ardm-key-input {
  background: transparent !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .ttl-control-group {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.15) !important;
}
html[data-theme="dark"] .ardm-ttl-input {
  background: transparent !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .btn-tool-square {
  background: rgba(255, 255, 255, 0.06) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .btn-tool-square:hover {
  background: rgba(90, 169, 255, 0.15) !important;
  border-color: #5aa9ff !important;
  color: #5aa9ff !important;
}

/* 切换 Value 展示与格式控制栏 (key-sub-format-bar) */
html[data-theme="dark"] .key-sub-format-bar {
  background: var(--bg-panel, #223047) !important;
  border-bottom-color: var(--border, rgba(255, 255, 255, 0.08)) !important;
}
html[data-theme="dark"] .format-select {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.15) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .view-mode-toggle {
  background: rgba(0, 0, 0, 0.25) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
}
html[data-theme="dark"] .btn-toggle-item {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .btn-toggle-item:hover {
  color: #f8fafc !important;
}
html[data-theme="dark"] .btn-toggle-item.active {
  background: var(--bg-card, #223047) !important;
  color: #5aa9ff !important;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3) !important;
}
html[data-theme="dark"] .btn-fmt-action {
  background: rgba(255, 255, 255, 0.06) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .btn-fmt-action:hover {
  background: rgba(90, 169, 255, 0.15) !important;
  border-color: #5aa9ff !important;
  color: #5aa9ff !important;
}
html[data-theme="dark"] .size-pill {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .btn-link-copy {
  color: #5aa9ff !important;
}
html[data-theme="dark"] .btn-link-copy:hover {
  color: #80bdff !important;
}
html[data-theme="dark"] .json-status-pill.valid {
  background: rgba(34, 197, 94, 0.15) !important;
  color: #4ade80 !important;
  border-color: rgba(34, 197, 94, 0.25) !important;
}
html[data-theme="dark"] .json-status-pill.invalid {
  background: rgba(239, 68, 68, 0.15) !important;
  color: #f87171 !important;
  border-color: rgba(239, 68, 68, 0.25) !important;
}
html[data-theme="dark"] .json-tree-container {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .ardm-textarea {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .ardm-bottom-action-bar {
  background: var(--bg-panel, #223047) !important;
  border-top-color: var(--border, rgba(255, 255, 255, 0.08)) !important;
}

/* 数据表格 (Hash / List / Set / ZSet) */
html[data-theme="dark"] .ardm-table-scroll {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .table-filter-input,
html[data-theme="dark"] .table-add-input {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .btn-table-add {
  background: rgba(90, 169, 255, 0.15) !important;
  border-color: rgba(90, 169, 255, 0.3) !important;
  color: #5aa9ff !important;
}
html[data-theme="dark"] .ardm-data-table th {
  background: rgba(255, 255, 255, 0.04) !important;
  color: #94a3b8 !important;
  border-bottom-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .ardm-data-table td {
  border-bottom-color: rgba(255, 255, 255, 0.06) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .cell-inp {
  background: transparent !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .cell-inp:hover,
html[data-theme="dark"] .cell-inp:focus {
  background: var(--bg-input, #16202e) !important;
  border-color: #5aa9ff !important;
}

/* 仪表盘卡片与空状态 */
html[data-theme="dark"] .dash-card,
html[data-theme="dark"] .dash-section-panel {
  background: var(--bg-card, #223047) !important;
  border-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .dash-card-header,
html[data-theme="dark"] .section-panel-header {
  background: rgba(255, 255, 255, 0.03) !important;
  border-bottom-color: rgba(255, 255, 255, 0.06) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .dash-card-header .card-title,
html[data-theme="dark"] .sec-title {
  color: #f8fafc !important;
}
html[data-theme="dark"] .info-field-box {
  background: rgba(0, 0, 0, 0.22) !important;
  border-color: rgba(255, 255, 255, 0.05) !important;
}
html[data-theme="dark"] .field-label {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .field-value {
  color: #f8fafc !important;
}
html[data-theme="dark"] .dash-data-table th {
  background: rgba(255, 255, 255, 0.04) !important;
  color: #94a3b8 !important;
  border-bottom-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .dash-data-table td {
  border-bottom-color: rgba(255, 255, 255, 0.06) !important;
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .info-item-row:hover {
  background: rgba(255, 255, 255, 0.05) !important;
}
html[data-theme="dark"] .key-col {
  color: #f8fafc !important;
}
html[data-theme="dark"] .val-col {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .input-all-info-filter,
html[data-theme="dark"] .input-search-info {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  color: #f8fafc !important;
}

/* 空视口与诊断卡片 */
html[data-theme="dark"] .ardm-empty-viewport {
  background: var(--bg, #1b2636) !important;
  color: #94a3b8 !important;
}
html[data-theme="dark"] .empty-default-box p {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .conn-feedback-card {
  background: var(--bg-card, #223047) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
}
html[data-theme="dark"] .feedback-title {
  color: #f8fafc !important;
}
html[data-theme="dark"] .feedback-sub {
  color: #cbd5e1 !important;
}
html[data-theme="dark"] .feedback-troubleshoot {
  background: rgba(0, 0, 0, 0.22) !important;
  border-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .troubleshoot-title {
  color: #f8fafc !important;
}
html[data-theme="dark"] .troubleshoot-list {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .btn-fb-edit {
  background: rgba(255, 255, 255, 0.06) !important;
  border-color: rgba(255, 255, 255, 0.15) !important;
  color: #e2e8f0 !important;
}

/* 模态弹窗 */
html[data-theme="dark"] .modal-dialog {
  background: var(--bg-panel, #223047) !important;
  color: #f8fafc !important;
  border: 1px solid rgba(255, 255, 255, 0.12) !important;
}
html[data-theme="dark"] .dialog-header {
  border-bottom-color: rgba(255, 255, 255, 0.08) !important;
}
html[data-theme="dark"] .dialog-header h3 {
  color: #f8fafc !important;
}
html[data-theme="dark"] .btn-dialog-close {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .dialog-field label {
  color: #94a3b8 !important;
}
html[data-theme="dark"] .dlg-input,
html[data-theme="dark"] .dlg-select,
html[data-theme="dark"] .dlg-textarea {
  background: var(--bg-input, #16202e) !important;
  border-color: rgba(255, 255, 255, 0.15) !important;
  color: #f8fafc !important;
}
html[data-theme="dark"] .uri-field {
  background: rgba(0, 0, 0, 0.2) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
}
html[data-theme="dark"] .dialog-footer {
  border-top-color: rgba(255, 255, 255, 0.08) !important;
  background: rgba(0, 0, 0, 0.16) !important;
}
html[data-theme="dark"] .btn-dlg-secondary,
html[data-theme="dark"] .btn-dlg-cancel {
  background: rgba(255, 255, 255, 0.06) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  color: #cbd5e1 !important;
}
</style>
