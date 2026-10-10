<script setup>
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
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

// 连接状态与配置
const isConnected = ref(false)
const isConnecting = ref(false)
const currentDB = ref(0)
const dbList = ref([]) // [{ db: 0, keys: 10, expires: 1 }]
const serverInfo = ref({})

const connForm = reactive({
  host: '127.0.0.1',
  port: 6379,
  username: '',
  password: '',
  useTls: false,
  timeout: 3000,
})

const showAuthModal = ref(false)

// 连接收藏夹管理 (本地存储)
const BOOKMARKS_STORAGE_KEY = 'toolbox_redis_bookmarks'
const savedProfiles = ref([])
const showProfilesModal = ref(false)

function loadBookmarks() {
  try {
    const raw = localStorage.getItem(BOOKMARKS_STORAGE_KEY)
    if (raw) {
      savedProfiles.value = JSON.parse(raw)
    } else {
      savedProfiles.value = [
        { id: 'p_local', name: '本地默认 (127.0.0.1:6379)', host: '127.0.0.1', port: 6379, username: '', password: '', useTls: false, db: 0 },
        { id: 'p_docker', name: 'Docker 本地 (localhost:6379)', host: 'localhost', port: 6379, username: '', password: '', useTls: false, db: 0 },
      ]
      saveBookmarks()
    }
  } catch (e) {
    savedProfiles.value = []
  }
}

function saveBookmarks() {
  localStorage.setItem(BOOKMARKS_STORAGE_KEY, JSON.stringify(savedProfiles.value))
}

function applyProfile(p) {
  connForm.host = p.host || '127.0.0.1'
  connForm.port = Number(p.port) || 6379
  connForm.username = p.username || ''
  connForm.password = p.password || ''
  connForm.useTls = Boolean(p.useTls)
  currentDB.value = Number(p.db) || 0
  showToast(`已载入配置: ${p.name}`, 'info')
}

function addCurrentAsProfile() {
  const name = prompt('请输入新连接配置名称:', `${connForm.host}:${connForm.port}`)
  if (!name || !name.trim()) return
  savedProfiles.value.push({
    id: 'p_' + Date.now(),
    name: name.trim(),
    host: connForm.host,
    port: Number(connForm.port) || 6379,
    username: connForm.username,
    password: connForm.password,
    useTls: connForm.useTls,
    db: currentDB.value,
  })
  saveBookmarks()
  showToast('已保存到连接收藏夹', 'success')
}

function removeProfile(idx) {
  savedProfiles.value.splice(idx, 1)
  saveBookmarks()
  showToast('已删除收藏', 'info')
}

// 快速 URI 解析 (如 redis://:pwd@host:port/db)
const rawUriInput = ref('')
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
    currentDB.value = db
    rawUriInput.value = ''
    showToast(`解析成功: ${connForm.host}:${connForm.port}`, 'success')
  } catch (e) {
    showToast(`解析失败: ${e.message}`, 'error')
  }
}

// 独立连通性测试 (Ping)
const isTestingConn = ref(false)
async function handleTestPing() {
  if (isTestingConn.value) return
  isTestingConn.value = true
  try {
    const res = await silentRun({
      action: 'test-connect',
      options: {
        host: connForm.host,
        port: Number(connForm.port) || 6379,
        username: connForm.username,
        password: connForm.password,
        db: currentDB.value,
        useTls: connForm.useTls,
        timeout: connForm.timeout || 3000,
      },
    })
    if (res && res.success) {
      showToast(res.message || '连接测试通过 (PING PONG)！', 'success')
    } else {
      showToast('连接测试未通过', 'error')
    }
  } catch (err) {
    showToast(`连接测试失败: ${err?.message || err}`, 'error')
  } finally {
    isTestingConn.value = false
  }
}

// 常用快捷连接预设
const presets = [
  { name: '本地默认 (127.0.0.1:6379)', host: '127.0.0.1', port: 6379 },
  { name: 'Docker 默认', host: 'localhost', port: 6379 },
]

// 搜索、过滤与 Key 列表
const searchPattern = ref('*')
const clientFilter = ref('')
const currentCursor = ref(0)
const hasMoreKeys = ref(false)
const isLoadingKeys = ref(false)
const keyList = ref([]) // [{ key, type, ttl }]
const viewMode = ref('tree') // 'tree' | 'flat'

// 客户端快速过滤 Key 列表
const filteredKeyList = computed(() => {
  if (!clientFilter.value.trim()) return keyList.value
  const kw = clientFilter.value.trim().toLowerCase()
  return keyList.value.filter(k => k.key.toLowerCase().includes(kw))
})

// 选中的当前 Key 详情
const activeKeyName = ref('')
const activeKeyDetail = ref(null)
const isLoadingDetail = ref(false)
const isSaving = ref(false)

// String 编辑器状态 (text | json | hex | base64)
const stringFormat = ref('text')
const stringEditValue = ref('')

// Stream 数据结构状态
const streamEntries = ref([])

// Hash 编辑器状态
const hashFilter = ref('')
const hashFields = ref([]) // [{ field, value }]
const newHashField = reactive({ field: '', value: '' })

// List 编辑器状态
const listItems = ref([]) // string[]
const newListItem = ref('')

// Set 编辑器状态
const setMembers = ref([]) // string[]
const newSetMember = ref('')

// ZSet 编辑器状态
const zsetMembers = ref([]) // [{ member, score }]
const newZSet = reactive({ member: '', score: 0 })

// TTL 快速编辑弹窗
const showTtlModal = ref(false)
const editTtlVal = ref(-1)

// 新建 Key 模态框
const showNewKeyModal = ref(false)
const newKeyForm = reactive({
  key: '',
  type: 'string',
  ttl: -1,
  value: '',
})

// 重命名模态框
const showRenameModal = ref(false)
const renameTargetKey = ref('')

// 慢查询 (Slowlog) 查看器状态
const showSlowlogModal = ref(false)
const slowlogList = ref([])
const isLoadingSlowlog = ref(false)

// 活跃客户端列表查看状态
const showClientListModal = ref(false)
const clientList = ref([])
const isLoadingClients = ref(false)

// 清空当前 DB 模态框
const showFlushModal = ref(false)
const flushConfirmInput = ref('')

// 底部 CLI 控制台状态
const showCliConsole = ref(false)
const cliInput = ref('')
const cliHistory = ref([])
const cliHistoryIndex = ref(-1)
const cliLogs = ref([]) // [{ time, cmd, result, success, durationMs }]
const cliOutputRef = ref(null)

// 树形结构展开节点记录
const expandedNodes = reactive(new Set())

// TTL 倒计时微心跳定时器
let ttlTicker = null

// 初始化获取状态
onMounted(async () => {
  loadBookmarks()
  await fetchStatus()
  ttlTicker = setInterval(() => {
    if (activeKeyDetail.value && typeof activeKeyDetail.value.ttl === 'number' && activeKeyDetail.value.ttl > 0) {
      activeKeyDetail.value.ttl--
    }
  }, 1000)
})

onUnmounted(() => {
  if (ttlTicker) clearInterval(ttlTicker)
})

async function fetchStatus() {
  try {
    const res = await silentRun({ action: 'status' })
    if (res && res.connected) {
      isConnected.value = true
      currentDB.value = res.currentDb || 0
      serverInfo.value = res.info || {}
      if (res.options) {
        Object.assign(connForm, res.options)
      }
      await refreshDBs()
      await refreshKeys(true)
    }
  } catch (e) {
    // 静默忽略
  }
}

// 连接 Redis
async function handleConnect() {
  if (isConnecting.value) return
  isConnecting.value = true

  try {
    const res = await run({
      action: 'connect',
      options: {
        host: connForm.host,
        port: Number(connForm.port) || 6379,
        username: connForm.username,
        password: connForm.password,
        db: currentDB.value,
        useTls: connForm.useTls,
        timeout: connForm.timeout,
      },
    }, '连接 Redis 成功')

    if (res && res.connected) {
      isConnected.value = true
      serverInfo.value = res.info || {}
      dbList.value = res.dbs || []
      showToast(`已成功连接 Redis (${connForm.host}:${connForm.port})`, 'success')
      await refreshKeys(true)
    }
  } catch (err) {
    showToast(`连接失败: ${err?.message || err}`, 'error')
  } finally {
    isConnecting.value = false
  }
}

// 断开连接
async function handleDisconnect() {
  try {
    await run({ action: 'disconnect' }, '已断开连接')
    isConnected.value = false
    activeKeyName.value = ''
    activeKeyDetail.value = null
    keyList.value = []
    showToast('已断开与 Redis 的连接', 'info')
  } catch (err) {
    showToast(`断开连接失败: ${err?.message || err}`, 'error')
  }
}

// 刷新 DB 统计
async function refreshDBs() {
  try {
    const res = await silentRun({ action: 'list-dbs' })
    if (res && res.dbs) {
      dbList.value = res.dbs
    }
  } catch (e) {}
}

// 切换 DB
async function selectDatabase(dbIndex) {
  if (dbIndex === currentDB.value) return
  try {
    await run({ action: 'select-db', db: dbIndex }, `已切换至 DB ${dbIndex}`)
    currentDB.value = dbIndex
    activeKeyName.value = ''
    activeKeyDetail.value = null
    await refreshKeys(true)
    await refreshDBs()
  } catch (err) {
    showToast(`切换数据库失败: ${err?.message || err}`, 'error')
  }
}

// 检索 Keys (基于 SCAN 游标，安全不阻塞)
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
      pattern: searchPattern.value.trim() || '*',
      count: 200,
    })

    if (res) {
      currentCursor.value = res.cursor || 0
      hasMoreKeys.value = res.cursor !== 0

      if (resetCursor) {
        keyList.value = res.keys || []
      } else {
        // 追加不重复的 key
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

// 查看指定 Key 详情
async function selectKey(keyName) {
  if (!keyName) return
  activeKeyName.value = keyName
  isLoadingDetail.value = true

  try {
    const res = await silentRun({ action: 'get-key', key: keyName })
    if (res && res.exists) {
      activeKeyDetail.value = res
      editTtlVal.value = res.ttl

      // 分类型初始化本地可编辑模型
      if (res.type === 'string') {
        stringEditValue.value = String(res.value ?? '')
        if (res.isBinary) {
          stringFormat.value = 'hex'
        } else {
          try {
            JSON.parse(stringEditValue.value)
            stringFormat.value = 'json'
          } catch {
            stringFormat.value = 'text'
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
    }
  } catch (err) {
    showToast(`读取 Key 详情失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingDetail.value = false
  }
}

// 保存当前 Key 的更改 (具备防截断覆盖保护)
async function saveActiveKey(force = false) {
  if (!activeKeyDetail.value || isSaving.value) return

  // 截断覆盖安全确认
  if (activeKeyDetail.value.truncated && !force) {
    const confirmMsg = `该 Key 当前数据项较多且仅加载了前部分内容。\n\n全量写入将导致未加载的元素丢失！确认要强制保存覆盖吗？`
    if (!confirm(confirmMsg)) return
    force = true
  }

  isSaving.value = true

  try {
    let payloadValue = null
    const kType = activeKeyDetail.value.type

    if (kType === 'string') {
      payloadValue = stringEditValue.value
    } else if (kType === 'hash') {
      const obj = {}
      for (const item of hashFields.value) {
        if (item.field.trim()) obj[item.field.trim()] = item.value
      }
      payloadValue = obj
    } else if (kType === 'list') {
      payloadValue = listItems.value
    } else if (kType === 'set') {
      payloadValue = setMembers.value
    } else if (kType === 'zset') {
      payloadValue = zsetMembers.value
    }

    await run({
      action: 'set-key',
      key: activeKeyName.value,
      type: kType,
      ttl: activeKeyDetail.value.ttl > 0 ? activeKeyDetail.value.ttl : 0,
      force: force,
      value: payloadValue,
    }, '保存成功')

    showToast(`Key「${activeKeyName.value}」保存成功`, 'success')
    await selectKey(activeKeyName.value)
  } catch (err) {
    showToast(`保存失败: ${err?.message || err}`, 'error')
  } finally {
    isSaving.value = false
  }
}

// 删除单个 Key
async function deleteKey(keyName) {
  if (!keyName) return
  if (!confirm(`确认要删除 Key「${keyName}」吗？此操作不可逆。`)) return

  try {
    await run({ action: 'del-keys', keys: [keyName] }, '删除成功')
    showToast(`已删除 Key「${keyName}」`, 'success')
    keyList.value = keyList.value.filter(k => k.key !== keyName)
    if (activeKeyName.value === keyName) {
      activeKeyName.value = ''
      activeKeyDetail.value = null
    }
    await refreshDBs()
  } catch (err) {
    showToast(`删除 Key 失败: ${err?.message || err}`, 'error')
  }
}

// 批量删除整个命名空间下的 Key
async function deleteNamespaceKeys(folderPath, count) {
  if (!confirm(`确认要删除命名空间「${folderPath}:*」下的所有 Key 吗（约 ${count} 项）？此操作不可逆！`)) return
  const prefix = folderPath + ':'
  const targets = keyList.value.filter(k => k.key.startsWith(prefix)).map(k => k.key)
  if (targets.length === 0) return

  try {
    await run({ action: 'del-keys', keys: targets }, `已删除 ${targets.length} 项`)
    showToast(`已删除 ${folderPath}:* 命名空间下的 ${targets.length} 个 Key`, 'success')
    keyList.value = keyList.value.filter(k => !k.key.startsWith(prefix))
    if (activeKeyName.value.startsWith(prefix)) {
      activeKeyName.value = ''
      activeKeyDetail.value = null
    }
    await refreshDBs()
  } catch (err) {
    showToast(`删除命名空间失败: ${err?.message || err}`, 'error')
  }
}

// 更新 TTL
async function updateTtl(ttlSeconds) {
  if (!activeKeyName.value) return
  try {
    await run({
      action: 'set-ttl',
      key: activeKeyName.value,
      ttl: ttlSeconds,
    }, ttlSeconds < 0 ? '已设为永久保存' : `已更新 TTL 为 ${ttlSeconds} 秒`)

    showTtlModal.value = false
    showToast(ttlSeconds < 0 ? '已持久化该 Key' : `TTL 已更新为 ${ttlSeconds}s`, 'success')
    await selectKey(activeKeyName.value)
  } catch (err) {
    showToast(`更新 TTL 失败: ${err?.message || err}`, 'error')
  }
}

// 创建新 Key
async function createNewKey() {
  if (!newKeyForm.key.trim()) {
    showToast('请输入 Key 名称', 'warn')
    return
  }

  try {
    let val = newKeyForm.value
    if (newKeyForm.type === 'hash') {
      val = { 'default_field': 'default_value' }
    } else if (newKeyForm.type === 'list') {
      val = ['item_1']
    } else if (newKeyForm.type === 'set') {
      val = ['member_1']
    } else if (newKeyForm.type === 'zset') {
      val = [{ member: 'item_1', score: 1 }]
    }

    await run({
      action: 'set-key',
      key: newKeyForm.key.trim(),
      type: newKeyForm.type,
      ttl: newKeyForm.ttl,
      value: val,
    }, '创建 Key 成功')

    showToast(`已创建 Key「${newKeyForm.key}」`, 'success')
    showNewKeyModal.value = false
    const createdKey = newKeyForm.key.trim()
    newKeyForm.key = ''
    newKeyForm.value = ''

    await refreshKeys(true)
    await selectKey(createdKey)
    await refreshDBs()
  } catch (err) {
    showToast(`创建 Key 失败: ${err?.message || err}`, 'error')
  }
}

// 执行重命名
async function executeRename() {
  if (!renameTargetKey.value.trim()) return
  try {
    await run({
      action: 'rename-key',
      key: activeKeyName.value,
      newKey: renameTargetKey.value.trim(),
    }, '重命名成功')

    const newK = renameTargetKey.value.trim()
    showRenameModal.value = false
    showToast(`重命名成功: ${newK}`, 'success')
    await refreshKeys(true)
    await selectKey(newK)
  } catch (err) {
    showToast(`重命名失败: ${err?.message || err}`, 'error')
  }
}

// 慢日志查询与清空
async function openSlowlogModal() {
  showSlowlogModal.value = true
  await fetchSlowlog()
}

async function fetchSlowlog() {
  isLoadingSlowlog.value = true
  try {
    const res = await silentRun({ action: 'slowlog-get', count: 50 })
    if (res && res.logs) {
      slowlogList.value = res.logs
    }
  } catch (err) {
    showToast(`获取慢日志失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingSlowlog.value = false
  }
}

async function resetSlowlog() {
  if (!confirm('确认要重置并清空当前 Redis 慢查询日志缓存吗？')) return
  try {
    await run({ action: 'slowlog-reset' }, '慢日志已清空')
    slowlogList.value = []
    showToast('慢日志已清空', 'success')
  } catch (err) {
    showToast(`清空慢日志失败: ${err?.message || err}`, 'error')
  }
}

// 活跃客户端列表
async function openClientListModal() {
  showClientListModal.value = true
  isLoadingClients.value = true
  try {
    const res = await silentRun({ action: 'client-list' })
    if (res && res.clients) {
      clientList.value = res.clients
    }
  } catch (err) {
    showToast(`获取客户端列表失败: ${err?.message || err}`, 'error')
  } finally {
    isLoadingClients.value = false
  }
}

// 清空当前数据库
async function executeFlushDB() {
  if (flushConfirmInput.value.trim() !== `db${currentDB.value}`) {
    showToast(`请输入正确的验证码 db${currentDB.value} 以确认清空`, 'warn')
    return
  }
  try {
    await run({ action: 'flush-db' }, '数据库已清空')
    showToast(`已清空 db${currentDB.value} 中的所有数据`, 'success')
    showFlushModal.value = false
    flushConfirmInput.value = ''
    activeKeyName.value = ''
    activeKeyDetail.value = null
    await refreshKeys(true)
    await refreshDBs()
  } catch (err) {
    showToast(`清空失败: ${err?.message || err}`, 'error')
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

// 处理 CLI 历史命令切换 (上下方向键)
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

// JSON 格式化与压缩辅助
function formatJsonString() {
  try {
    const parsed = JSON.parse(stringEditValue.value)
    stringEditValue.value = JSON.stringify(parsed, null, 2)
    showToast('JSON 美化格式化成功', 'success')
  } catch (e) {
    showToast('内容不是有效的 JSON 格式', 'warn')
  }
}

function compressJsonString() {
  try {
    const parsed = JSON.parse(stringEditValue.value)
    stringEditValue.value = JSON.stringify(parsed)
    showToast('JSON 压缩成功', 'success')
  } catch (e) {
    showToast('内容不是有效的 JSON 格式', 'warn')
  }
}

// Hex & Base64 转换器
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

// Hex 与 Base64 双向视图绑定
const stringHexView = computed({
  get: () => stringToHex(stringEditValue.value),
  set: (val) => {
    stringEditValue.value = hexToString(val)
  },
})

const stringBase64View = computed({
  get: () => stringToBase64(stringEditValue.value),
  set: (val) => {
    stringEditValue.value = base64ToString(val)
  },
})

// 构筑命名空间树形结构（基于快速过滤后的 Key 集合）
const keyTree = computed(() => {
  const root = { name: '', children: {}, keys: [] }

  for (const item of filteredKeyList.value) {
    const parts = item.key.split(':')
    if (parts.length === 1) {
      root.keys.push(item)
    } else {
      let curr = root
      for (let i = 0; i < parts.length - 1; i++) {
        const seg = parts[i]
        if (!curr.children[seg]) {
          curr.children[seg] = {
            name: seg,
            path: parts.slice(0, i + 1).join(':'),
            children: {},
            keys: [],
          }
        }
        curr = curr.children[seg]
      }
      curr.keys.push(item)
    }
  }

  return root
})

// 展开/收起命名空间节点
function toggleTreeNode(path) {
  if (expandedNodes.has(path)) {
    expandedNodes.delete(path)
  } else {
    expandedNodes.add(path)
  }
}

function expandAllTree() {
  function traverse(folder) {
    if (folder.path) expandedNodes.add(folder.path)
    for (const sub of Object.values(folder.children || {})) {
      traverse(sub)
    }
  }
  for (const f of Object.values(keyTree.value.children || {})) {
    traverse(f)
  }
  showToast('已展开所有节点', 'info')
}

function collapseAllTree() {
  expandedNodes.clear()
  showToast('已折叠所有节点', 'info')
}

// 格式化 TTL
function formatTtl(seconds) {
  if (seconds === -1 || seconds === undefined) return '永久'
  if (seconds <= 0) return '已过期'
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m`
  if (seconds < 86400) return `${(seconds / 3600).toFixed(1)}h`
  return `${(seconds / 86400).toFixed(1)}d`
}

// 过滤后的 Hash 字段
const filteredHashFields = computed(() => {
  if (!hashFilter.value.trim()) return hashFields.value
  const kw = hashFilter.value.trim().toLowerCase()
  return hashFields.value.filter(item =>
    item.field.toLowerCase().includes(kw) || item.value.toLowerCase().includes(kw)
  )
})
</script>

<template>
  <ToolLayout :tool="props.tool" @back="emit('back')" @open-doc="emit('open-doc')">
    <div class="redis-tool-container">
      <!-- 顶部控制与连接卡片 -->
      <header class="top-card">
        <div class="conn-main-row">
          <!-- 状态指示点 -->
          <span :class="['status-dot', isConnected ? 'online' : 'offline']"></span>

          <!-- Host & Port -->
          <div class="addr-input-group">
            <span class="addr-prefix">redis://</span>
            <input
              v-model="connForm.host"
              :disabled="isConnected"
              placeholder="主机名或 IP"
              class="field-input host-input"
            />
            <span class="addr-sep">:</span>
            <input
              v-model.number="connForm.port"
              :disabled="isConnected"
              placeholder="端口"
              class="field-input port-input"
            />
          </div>

          <!-- 鉴权配置入口 -->
          <button
            class="txt-btn auth-toggle-btn"
            :class="{ active: connForm.password || connForm.username }"
            :disabled="isConnected"
            title="配置鉴权密码与用户名"
            @click="showAuthModal = true"
          >
            🔑 鉴权{{ connForm.password ? ' (已配置)' : '' }}
          </button>

          <!-- 连接收藏夹 -->
          <button
            class="txt-btn btn-bookmark-btn"
            :disabled="isConnected"
            title="管理已保存的 Redis 连接配置"
            @click="showProfilesModal = true"
          >
            ⭐ 收藏夹
          </button>

          <!-- DB 选择下拉 -->
          <div class="db-selector-wrap">
            <span class="field-label">DB:</span>
            <select
              :value="currentDB"
              :disabled="!isConnected"
              class="db-select"
              @change="(e) => selectDatabase(Number(e.target.value))"
            >
              <option v-for="d in 16" :key="d-1" :value="d-1">
                db{{ d-1 }}{{ (dbList[d-1]?.keys > 0) ? ` (${dbList[d-1].keys})` : '' }}
              </option>
            </select>
          </div>

          <!-- 快捷预设 -->
          <div class="preset-dropdown-wrap">
            <select
              :disabled="isConnected"
              class="field-select preset-select"
              @change="(e) => {
                const p = presets.find(item => item.name === e.target.value);
                if (p) { connForm.host = p.host; connForm.port = p.port; }
                e.target.value = '';
              }"
            >
              <option value="" disabled selected>快捷预设</option>
              <option v-for="p in presets" :key="p.name" :value="p.name">
                {{ p.name }}
              </option>
            </select>
          </div>

          <!-- 连接 / 断开按钮 -->
          <div class="action-buttons">
            <button
              v-if="!isConnected"
              :disabled="isConnecting"
              class="btn-connect"
              @click="handleConnect"
            >
              {{ isConnecting ? '连接中…' : '连接 Redis' }}
            </button>
            <button
              v-else
              class="btn-disconnect"
              @click="handleDisconnect"
            >
              断开连接
            </button>
          </div>
        </div>

        <!-- 连接信息概要条 (连接成功时展示) -->
        <div v-if="isConnected && serverInfo.redis_version" class="server-info-bar">
          <span class="info-tag">版本: <b>v{{ serverInfo.redis_version }}</b></span>
          <span class="info-tag">内存占用: <b>{{ serverInfo.used_memory_human || '-' }}</b></span>
          <span class="info-tag">客户端连接: <b>{{ serverInfo.connected_clients || 1 }}</b></span>
          <span class="info-tag">OS: <b>{{ serverInfo.os || 'Linux' }}</b></span>
          <div class="server-info-tools">
            <button class="txt-btn sub-tool-btn" title="查看慢查询日志 (SLOWLOG)" @click="openSlowlogModal">
              🐢 慢查询日志
            </button>
            <button class="txt-btn sub-tool-btn" title="查看当前活跃连接列表 (CLIENT LIST)" @click="openClientListModal">
              👥 客户端列表
            </button>
            <button class="txt-btn danger-btn sub-tool-btn" title="清空当前 DB 下的所有数据 (FLUSHDB)" @click="showFlushModal = true">
              🗑️ 清空 DB{{ currentDB }}
            </button>
            <button
              class="txt-btn btn-toggle-cli"
              :class="{ active: showCliConsole }"
              @click="showCliConsole = !showCliConsole"
            >
              📟 {{ showCliConsole ? '收起控制台' : '打开控制台' }}
            </button>
          </div>
        </div>
      </header>

      <!-- 主工作区：左侧 Key 目录树 + 右侧 Value 详细编辑器 -->
      <main class="workbench-layout">
        <!-- 左侧 Key 浏览器 -->
        <aside class="keys-panel">
          <div class="keys-header">
            <!-- 检索输入框 -->
            <div class="search-input-wrap">
              <input
                v-model="searchPattern"
                :disabled="!isConnected"
                placeholder="扫描模式 (如 * 或 user:*)"
                class="search-input font-mono"
                @keydown.enter="refreshKeys(true)"
              />
              <button
                :disabled="!isConnected"
                class="search-btn"
                title="向服务端发起 SCAN 扫描"
                @click="refreshKeys(true)"
              >
                🔍
              </button>
            </div>

            <!-- 本地即时过滤框 -->
            <div class="local-filter-wrap">
              <input
                v-model="clientFilter"
                :disabled="!isConnected"
                placeholder="⚡ 实时过滤已加载 Key…"
                class="local-filter-input font-mono"
              />
              <span v-if="clientFilter" class="clear-filter-icon" @click="clientFilter = ''">✕</span>
            </div>

            <!-- 工具操作条 -->
            <div class="keys-toolbar">
              <div class="view-switch-group">
                <button
                  :class="['view-btn', { active: viewMode === 'tree' }]"
                  title="树状层级视图"
                  @click="viewMode = 'tree'"
                >
                  🌲 树形
                </button>
                <button
                  :class="['view-btn', { active: viewMode === 'flat' }]"
                  title="平铺列表视图"
                  @click="viewMode = 'flat'"
                >
                  📋 平铺
                </button>
              </div>

              <!-- 树形展开/收起快捷按钮 -->
              <div v-if="viewMode === 'tree'" class="tree-expand-tools">
                <button class="txt-btn mini-btn" title="展开所有命名空间目录" @click="expandAllTree">展开</button>
                <button class="txt-btn mini-btn" title="折叠所有命名空间目录" @click="collapseAllTree">折叠</button>
              </div>

              <div class="toolbar-actions">
                <button
                  :disabled="!isConnected"
                  class="icon-action-btn"
                  title="新建 Key"
                  @click="showNewKeyModal = true"
                >
                  ➕ 新建
                </button>
                <button
                  :disabled="!isConnected || isLoadingKeys"
                  class="icon-action-btn"
                  title="刷新当前列表"
                  @click="refreshKeys(true)"
                >
                  ⟳ 刷新
                </button>
              </div>
            </div>
          </div>

          <!-- Key 列表容器 -->
          <div class="keys-scroll-area">
            <div v-if="!isConnected" class="empty-tip">
              <span>请先连接 Redis 数据库</span>
            </div>
            <div v-else-if="isLoadingKeys && keyList.length === 0" class="empty-tip">
              <span>正在扫描加载 Key 列表…</span>
            </div>
            <div v-else-if="keyList.length === 0" class="empty-tip">
              <span>未匹配到任何 Key (当前 DB 为空)</span>
            </div>

            <!-- 平铺列表视图 -->
            <div v-else-if="viewMode === 'flat'" class="flat-key-list">
              <div
                v-for="k in filteredKeyList"
                :key="k.key"
                :class="['key-item', { active: activeKeyName === k.key }]"
                @click="selectKey(k.key)"
              >
                <span :class="['type-badge', k.type]">{{ k.type.toUpperCase() }}</span>
                <span class="key-name font-mono" :title="k.key">{{ k.key }}</span>
                <span class="ttl-badge">{{ formatTtl(k.ttl) }}</span>
              </div>
            </div>

            <!-- 命名空间树形视图 -->
            <div v-else class="tree-key-view">
              <!-- 文件夹节点递归渲染 -->
              <template v-for="(folder, folderName) in keyTree.children" :key="folder.path">
                <div class="tree-folder">
                  <div class="folder-header" @click="toggleTreeNode(folder.path)">
                    <span class="folder-arrow">{{ expandedNodes.has(folder.path) ? '▾' : '▸' }}</span>
                    <span class="folder-icon">📁</span>
                    <span class="folder-name">{{ folderName }}</span>
                    <span class="folder-count">({{ Object.keys(folder.children).length + folder.keys.length }})</span>
                    <span
                      class="folder-del-action"
                      title="删除此命名空间下的所有 Key"
                      @click.stop="deleteNamespaceKeys(folder.path, Object.keys(folder.children).length + folder.keys.length)"
                    >
                      🗑️
                    </span>
                  </div>

                  <!-- 展开后的子层级 -->
                  <div v-if="expandedNodes.has(folder.path)" class="folder-body">
                    <!-- 子命名空间 -->
                    <template v-for="(subFolder, subName) in folder.children" :key="subFolder.path">
                      <div class="tree-folder sub">
                        <div class="folder-header" @click="toggleTreeNode(subFolder.path)">
                          <span class="folder-arrow">{{ expandedNodes.has(subFolder.path) ? '▾' : '▸' }}</span>
                          <span class="folder-icon">📁</span>
                          <span class="folder-name">{{ subName }}</span>
                          <span class="folder-count">({{ subFolder.keys.length }})</span>
                          <span
                            class="folder-del-action"
                            title="删除此子命名空间下的所有 Key"
                            @click.stop="deleteNamespaceKeys(subFolder.path, subFolder.keys.length)"
                          >
                            🗑️
                          </span>
                        </div>
                        <div v-if="expandedNodes.has(subFolder.path)" class="folder-body">
                          <div
                            v-for="k in subFolder.keys"
                            :key="k.key"
                            :class="['key-item', { active: activeKeyName === k.key }]"
                            @click="selectKey(k.key)"
                          >
                            <span :class="['type-badge', k.type]">{{ k.type.toUpperCase() }}</span>
                            <span class="key-name font-mono" :title="k.key">{{ k.key.split(':').pop() }}</span>
                            <span class="ttl-badge">{{ formatTtl(k.ttl) }}</span>
                          </div>
                        </div>
                      </div>
                    </template>

                    <!-- 当前文件夹直属 Key -->
                    <div
                      v-for="k in folder.keys"
                      :key="k.key"
                      :class="['key-item', { active: activeKeyName === k.key }]"
                      @click="selectKey(k.key)"
                    >
                      <span :class="['type-badge', k.type]">{{ k.type.toUpperCase() }}</span>
                      <span class="key-name font-mono" :title="k.key">{{ k.key.split(':').pop() }}</span>
                      <span class="ttl-badge">{{ formatTtl(k.ttl) }}</span>
                    </div>
                  </div>
                </div>
              </template>

              <!-- 根节点直接包含的无命名空间 Key -->
              <div
                v-for="k in keyTree.keys"
                :key="k.key"
                :class="['key-item', { active: activeKeyName === k.key }]"
                @click="selectKey(k.key)"
              >
                <span :class="['type-badge', k.type]">{{ k.type.toUpperCase() }}</span>
                <span class="key-name font-mono" :title="k.key">{{ k.key }}</span>
                <span class="ttl-badge">{{ formatTtl(k.ttl) }}</span>
              </div>
            </div>

            <!-- 加载更多 Key 按钮 -->
            <div v-if="hasMoreKeys && isConnected" class="load-more-wrap">
              <button
                :disabled="isLoadingKeys"
                class="btn-load-more"
                @click="refreshKeys(false)"
              >
                {{ isLoadingKeys ? '加载中…' : '加载更多 Key (SCAN)' }}
              </button>
            </div>
          </div>
        </aside>

        <!-- 右侧 Value 检查与编辑器 -->
        <section class="value-inspector">
          <!-- 尚未选择 Key 时的空状态 -->
          <div v-if="!activeKeyDetail" class="empty-inspector">
            <div class="empty-icon">⚡</div>
            <h3>请选择或新建一个 Key</h3>
            <p>在左侧列表中点击任意 Key 查看详情，或点击顶部「➕ 新建」创建新的键值对</p>
          </div>

          <div v-else class="inspector-content">
            <!-- 顶部 Key 信息条 -->
            <div class="key-meta-bar">
              <div class="key-title-group">
                <span :class="['type-badge lg', activeKeyDetail.type]">
                  {{ activeKeyDetail.type.toUpperCase() }}
                </span>
                <span class="active-key-text font-mono" :title="activeKeyName">
                  {{ activeKeyName }}
                </span>
                <button
                  class="btn-icon-copy"
                  title="复制完整 Key 名称"
                  @click="copy(activeKeyName, '已复制 Key')"
                >
                  📋
                </button>
              </div>

              <!-- 操作功能组 -->
              <div class="key-actions">
                <!-- TTL 状态与修改 -->
                <div class="ttl-info-wrap" @click="showTtlModal = true" title="点击修改过期时间">
                  <span class="ttl-label">TTL:</span>
                  <span class="ttl-value">{{ formatTtl(activeKeyDetail.ttl) }}</span>
                  <span class="ttl-edit-icon">✏️</span>
                </div>

                <!-- 大小/成员数 -->
                <div class="size-badge">
                  <span>{{ activeKeyDetail.type === 'string' ? `${activeKeyDetail.size} B` : `${activeKeyDetail.size} 项` }}</span>
                </div>

                <button
                  class="txt-btn ghost-btn"
                  title="重命名该 Key"
                  @click="renameTargetKey = activeKeyName; showRenameModal = true"
                >
                  重命名
                </button>

                <button
                  class="txt-btn danger-btn"
                  title="删除此 Key"
                  @click="deleteKey(activeKeyName)"
                >
                  删除
                </button>

                <button
                  :disabled="isSaving"
                  class="btn-save-primary"
                  @click="saveActiveKey"
                >
                  {{ isSaving ? '保存中…' : '保存修改' }}
                </button>
              </div>
            </div>

            <!-- 数据截断保护提示条 -->
            <div v-if="activeKeyDetail.truncated" class="truncated-warning-banner">
              <span>⚠️ 数据保护：该 Key 包含较多元素（共 {{ activeKeyDetail.size }} 项），为保障客户端性能仅加载了前部分内容。全量覆盖保存已触发防截断拦截，防止未加载数据意外丢失。</span>
            </div>

            <!-- 数据结构主体编辑视图 -->
            <div class="data-editor-container">
              <!-- 1. STRING 结构编辑器 -->
              <div v-if="activeKeyDetail.type === 'string'" class="string-editor-box">
                <div class="editor-sub-bar">
                  <div class="format-radios">
                    <button
                      :class="['format-tab-btn', { active: stringFormat === 'text' }]"
                      @click="stringFormat = 'text'"
                    >
                      纯文本 (Text)
                    </button>
                    <button
                      :class="['format-tab-btn', { active: stringFormat === 'json' }]"
                      @click="stringFormat = 'json'"
                    >
                      JSON 视图
                    </button>
                    <button
                      :class="['format-tab-btn', { active: stringFormat === 'hex' }]"
                      @click="stringFormat = 'hex'"
                    >
                      Hex 十六进制
                    </button>
                    <button
                      :class="['format-tab-btn', { active: stringFormat === 'base64' }]"
                      @click="stringFormat = 'base64'"
                    >
                      Base64 编码
                    </button>
                  </div>
                  <div v-if="stringFormat === 'json'" class="json-actions">
                    <button class="txt-btn small-btn" @click="formatJsonString">美化格式化</button>
                    <button class="txt-btn small-btn" @click="compressJsonString">压缩一行</button>
                  </div>
                  <span v-if="activeKeyDetail.isBinary" class="binary-warn-badge">⚠️ 检测到二进制控制字符</span>
                </div>
                <!-- 纯文本与 JSON 视图 -->
                <textarea
                  v-if="stringFormat === 'text' || stringFormat === 'json'"
                  v-model="stringEditValue"
                  class="code-textarea font-mono"
                  placeholder="请输入 String 字符串值…"
                ></textarea>
                <!-- Hex 视图 -->
                <textarea
                  v-else-if="stringFormat === 'hex'"
                  v-model="stringHexView"
                  class="code-textarea font-mono"
                  placeholder="十六进制 Hex 视图 (如 48 65 6C 6C 6F)…"
                ></textarea>
                <!-- Base64 视图 -->
                <textarea
                  v-else-if="stringFormat === 'base64'"
                  v-model="stringBase64View"
                  class="code-textarea font-mono"
                  placeholder="Base64 编码内容…"
                ></textarea>
              </div>

              <!-- 2. HASH 结构编辑器 -->
              <div v-else-if="activeKeyDetail.type === 'hash'" class="hash-editor-box">
                <div class="editor-sub-bar">
                  <input
                    v-model="hashFilter"
                    placeholder="过滤字段 (Field)…"
                    class="field-input sub-search font-mono"
                  />
                  <div class="add-inline-row">
                    <input
                      v-model="newHashField.field"
                      placeholder="新字段名 (Field)"
                      class="field-input add-f font-mono"
                    />
                    <input
                      v-model="newHashField.value"
                      placeholder="字段值 (Value)"
                      class="field-input add-v font-mono"
                    />
                    <button
                      class="txt-btn btn-add"
                      @click="() => {
                        if (newHashField.field.trim()) {
                          hashFields.push({ field: newHashField.field.trim(), value: newHashField.value });
                          newHashField.field = '';
                          newHashField.value = '';
                        }
                      }"
                    >
                      ➕ 添加
                    </button>
                  </div>
                </div>

                <div class="table-view-scroll">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th style="width: 35%">字段 (Field)</th>
                        <th>值 (Value)</th>
                        <th style="width: 60px">操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(item, idx) in filteredHashFields" :key="idx">
                        <td>
                          <input v-model="item.field" class="cell-input font-mono" />
                        </td>
                        <td>
                          <input v-model="item.value" class="cell-input font-mono" />
                        </td>
                        <td style="text-align: center">
                          <button
                            class="btn-row-del"
                            title="删除该字段"
                            @click="hashFields = hashFields.filter(f => f !== item)"
                          >
                            ✕
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- 3. LIST 结构编辑器 -->
              <div v-else-if="activeKeyDetail.type === 'list'" class="list-editor-box">
                <div class="editor-sub-bar">
                  <div class="add-inline-row" style="width: 100%">
                    <input
                      v-model="newListItem"
                      placeholder="输入新元素值…"
                      class="field-input font-mono"
                      style="flex: 1"
                    />
                    <button
                      class="txt-btn btn-add"
                      @click="() => {
                        if (newListItem) {
                          listItems.unshift(newListItem);
                          newListItem = '';
                        }
                      }"
                    >
                      ⬆ 头部插入 (LPush)
                    </button>
                    <button
                      class="txt-btn btn-add"
                      @click="() => {
                        if (newListItem) {
                          listItems.push(newListItem);
                          newListItem = '';
                        }
                      }"
                    >
                      ⬇ 尾部追加 (RPush)
                    </button>
                  </div>
                </div>

                <div class="table-view-scroll">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th style="width: 80px">索引 (Index)</th>
                        <th>元素值 (Value)</th>
                        <th style="width: 60px">操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(val, idx) in listItems" :key="idx">
                        <td class="font-mono" style="color: var(--text-dim)">#{{ idx }}</td>
                        <td>
                          <input v-model="listItems[idx]" class="cell-input font-mono" />
                        </td>
                        <td style="text-align: center">
                          <button
                            class="btn-row-del"
                            title="移除该项"
                            @click="listItems.splice(idx, 1)"
                          >
                            ✕
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- 4. SET 结构编辑器 -->
              <div v-else-if="activeKeyDetail.type === 'set'" class="set-editor-box">
                <div class="editor-sub-bar">
                  <div class="add-inline-row" style="width: 100%">
                    <input
                      v-model="newSetMember"
                      placeholder="输入新成员 (Member)…"
                      class="field-input font-mono"
                      style="flex: 1"
                    />
                    <button
                      class="txt-btn btn-add"
                      @click="() => {
                        if (newSetMember && !setMembers.includes(newSetMember)) {
                          setMembers.push(newSetMember);
                          newSetMember = '';
                        }
                      }"
                    >
                      ➕ 添加成员
                    </button>
                  </div>
                </div>

                <div class="table-view-scroll">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th>成员 (Member)</th>
                        <th style="width: 60px">操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(m, idx) in setMembers" :key="idx">
                        <td>
                          <input v-model="setMembers[idx]" class="cell-input font-mono" />
                        </td>
                        <td style="text-align: center">
                          <button
                            class="btn-row-del"
                            title="移除此成员"
                            @click="setMembers.splice(idx, 1)"
                          >
                            ✕
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- 5. ZSET 结构编辑器 -->
              <div v-else-if="activeKeyDetail.type === 'zset'" class="zset-editor-box">
                <div class="editor-sub-bar">
                  <div class="add-inline-row" style="width: 100%">
                    <input
                      v-model="newZSet.member"
                      placeholder="成员名 (Member)"
                      class="field-input font-mono"
                      style="flex: 1"
                    />
                    <input
                      v-model.number="newZSet.score"
                      type="number"
                      placeholder="分值 (Score)"
                      class="field-input font-mono"
                      style="width: 110px"
                    />
                    <button
                      class="txt-btn btn-add"
                      @click="() => {
                        if (newZSet.member) {
                          zsetMembers.push({ member: newZSet.member, score: Number(newZSet.score) || 0 });
                          newZSet.member = '';
                          newZSet.score = 0;
                        }
                      }"
                    >
                      ➕ 添加
                    </button>
                  </div>
                </div>

                <div class="table-view-scroll">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th style="width: 140px">分值 (Score)</th>
                        <th>成员 (Member)</th>
                        <th style="width: 60px">操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(zm, idx) in zsetMembers" :key="idx">
                        <td>
                          <input v-model.number="zm.score" type="number" class="cell-input font-mono" />
                        </td>
                        <td>
                          <input v-model="zm.member" class="cell-input font-mono" />
                        </td>
                        <td style="text-align: center">
                          <button
                            class="btn-row-del"
                            title="移除此项"
                            @click="zsetMembers.splice(idx, 1)"
                          >
                            ✕
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>

              <!-- 6. STREAM 结构查看器 -->
              <div v-else-if="activeKeyDetail.type === 'stream'" class="stream-editor-box">
                <div class="editor-sub-bar">
                  <span class="stream-meta-tip">
                    Stream 消息队列（共 {{ activeKeyDetail.size }} 条消息，展示最近 100 条）：
                  </span>
                </div>
                <div class="table-view-scroll">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th style="width: 200px">消息 ID (Entry ID)</th>
                        <th>消息键值对 (Field-Value)</th>
                        <th style="width: 70px">操作</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="(entry, eIdx) in streamEntries" :key="eIdx">
                        <td class="font-mono text-bold" style="color: var(--accent)">{{ entry.id }}</td>
                        <td class="font-mono cell-json-preview">{{ JSON.stringify(entry.values) }}</td>
                        <td style="text-align: center">
                          <button
                            class="txt-btn small"
                            title="复制消息 JSON"
                            @click="copy(JSON.stringify(entry.values, null, 2), '已复制消息内容')"
                          >
                            📋
                          </button>
                        </td>
                      </tr>
                      <tr v-if="streamEntries.length === 0">
                        <td colspan="3" style="text-align: center; color: var(--text-dim); padding: 24px">
                          当前 Stream 暂无消息数据
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </div>
        </section>
      </main>

      <!-- 底部交互式 CLI 控制台抽屉 -->
      <footer v-if="showCliConsole" class="cli-console-drawer">
        <div class="cli-header">
          <div class="cli-title">
            <span class="cli-dot"></span>
            <span>Redis 交互终端 (CLI Console)</span>
          </div>
          <button class="btn-clear-cli" @click="cliLogs = []">清空终端</button>
        </div>

        <div ref="cliOutputRef" class="cli-output font-mono">
          <div v-for="(log, idx) in cliLogs" :key="idx" class="cli-line">
            <div class="cli-cmd-row">
              <span class="cli-prompt">&gt;</span>
              <span class="cli-cmd-text">{{ log.cmd }}</span>
              <span class="cli-dur">{{ log.durationMs }}ms</span>
            </div>
            <pre :class="['cli-res-text', log.success ? 'success' : 'fail']">{{ log.result }}</pre>
          </div>
          <div v-if="cliLogs.length === 0" class="cli-empty-tip">
            输入任意 Redis 原生命令（如 PING、INFO MEMORY、DBSIZE 等），回车即可执行
          </div>
        </div>

        <div class="cli-input-bar">
          <span class="cli-prompt-icon">&gt;</span>
          <input
            v-model="cliInput"
            placeholder="输入 Redis 命令并回车执行 (支持上下方向键历史)…"
            class="cli-input-field font-mono"
            @keydown.enter="executeCliCmd"
            @keydown="handleCliKeydown"
          />
          <button class="btn-exec-cli" @click="executeCliCmd">执行</button>
        </div>
      </footer>

      <!-- 模态框 1: 鉴权与高级选项配置 -->
      <div v-if="showAuthModal" class="modal-backdrop" @click.self="showAuthModal = false">
        <div class="modal-card">
          <div class="modal-header">
            <h3>Redis 鉴权与安全设置</h3>
            <button class="modal-close-btn" @click="showAuthModal = false">✕</button>
          </div>
          <div class="modal-body">
            <!-- 快速 URI 粘贴解析 -->
            <div class="form-group uri-import-group">
              <label>快速导入连接串 (URI)</label>
              <div class="uri-input-row">
                <input
                  v-model="rawUriInput"
                  placeholder="redis://:password@host:port/db"
                  class="field-input font-mono uri-input-box"
                  @keydown.enter="parseAndApplyUri"
                />
                <button class="txt-btn uri-parse-btn" @click="parseAndApplyUri">解析应用</button>
              </div>
            </div>

            <div class="form-group">
              <label>用户名 (ACL Username，可选)</label>
              <input v-model="connForm.username" placeholder="默认无需填写" class="field-input font-mono" />
            </div>
            <div class="form-group">
              <label>访问密码 (Password)</label>
              <input v-model="connForm.password" type="password" placeholder="未设置密码留空" class="field-input font-mono" />
            </div>
            <div class="form-group checkbox-group">
              <label>
                <input v-model="connForm.useTls" type="checkbox" />
                <span>启用 TLS / SSL 安全加密传输</span>
              </label>
            </div>
          </div>
          <div class="modal-footer modal-footer-split">
            <button
              class="txt-btn btn-test-ping"
              :disabled="isTestingConn"
              title="独立向该目标发送 PING 测试连通性"
              @click="handleTestPing"
            >
              {{ isTestingConn ? '正在测试…' : '⚡ 测试连接 (Ping)' }}
            </button>
            <button class="btn-confirm" @click="showAuthModal = false">确定</button>
          </div>
        </div>
      </div>

      <!-- 模态框 2: 连接收藏夹管理 -->
      <div v-if="showProfilesModal" class="modal-backdrop" @click.self="showProfilesModal = false">
        <div class="modal-card modal-lg">
          <div class="modal-header">
            <h3>⭐ Redis 连接收藏夹</h3>
            <button class="modal-close-btn" @click="showProfilesModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="profile-actions-bar">
              <span class="profile-tip">已保存的连接会话（保存在本地存储中）：</span>
              <button class="txt-btn btn-add-profile" @click="addCurrentAsProfile">
                ➕ 将当前配置保存为新收藏
              </button>
            </div>
            <div class="profile-list-wrap">
              <div
                v-for="(p, pIdx) in savedProfiles"
                :key="p.id || pIdx"
                class="profile-card"
              >
                <div class="profile-main">
                  <div class="profile-name font-mono">{{ p.name }}</div>
                  <div class="profile-desc font-mono">
                    {{ p.useTls ? 'rediss://' : 'redis://' }}{{ p.username ? p.username + '@' : '' }}{{ p.host }}:{{ p.port }}/db{{ p.db || 0 }}
                  </div>
                </div>
                <div class="profile-btns">
                  <button class="txt-btn small" title="将此配置应用到当前连接表单" @click="applyProfile(p); showProfilesModal = false">
                    应用
                  </button>
                  <button class="txt-btn small danger-btn" title="删除该收藏" @click="removeProfile(pIdx)">
                    删除
                  </button>
                </div>
              </div>
              <div v-if="savedProfiles.length === 0" class="empty-tip">
                暂无保存的连接，点击上方按钮将当前配置保存为常用收藏
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn-confirm" @click="showProfilesModal = false">关闭</button>
          </div>
        </div>
      </div>

      <!-- 模态框 3: 新建 Key 模态框 -->
      <div v-if="showNewKeyModal" class="modal-backdrop" @click.self="showNewKeyModal = false">
        <div class="modal-card">
          <div class="modal-header">
            <h3>➕ 新建 Key (DB {{ currentDB }})</h3>
            <button class="modal-close-btn" @click="showNewKeyModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label>Key 名称 (支持冒号命名空间，如 user:1001)</label>
              <input v-model="newKeyForm.key" placeholder="如 cache:orders" class="field-input font-mono" />
            </div>
            <div class="form-group">
              <label>数据类型</label>
              <select v-model="newKeyForm.type" class="field-select">
                <option value="string">String (字符串)</option>
                <option value="hash">Hash (哈希表)</option>
                <option value="list">List (列表)</option>
                <option value="set">Set (集合)</option>
                <option value="zset">ZSet (有序集合)</option>
              </select>
            </div>
            <div class="form-group">
              <label>过期时间 (TTL 秒数，-1 为永久)</label>
              <input v-model.number="newKeyForm.ttl" type="number" class="field-input font-mono" />
            </div>
            <div v-if="newKeyForm.type === 'string'" class="form-group">
              <label>初始字符串值</label>
              <textarea v-model="newKeyForm.value" rows="3" class="field-input font-mono" placeholder="输入初始值…"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="txt-btn" @click="showNewKeyModal = false">取消</button>
            <button class="btn-confirm" @click="createNewKey">立即创建</button>
          </div>
        </div>
      </div>

      <!-- 模态框 4: 修改 TTL 模态框 -->
      <div v-if="showTtlModal" class="modal-backdrop" @click.self="showTtlModal = false">
        <div class="modal-card">
          <div class="modal-header">
            <h3>设置过期时间 (TTL)</h3>
            <button class="modal-close-btn" @click="showTtlModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label>秒数 (-1 为永久保存)</label>
              <input v-model.number="editTtlVal" type="number" class="field-input font-mono" />
            </div>
            <div class="quick-ttl-row">
              <button class="txt-btn small" @click="editTtlVal = -1">设为永久 (-1)</button>
              <button class="txt-btn small" @click="editTtlVal = 60">1 分钟</button>
              <button class="txt-btn small" @click="editTtlVal = 3600">1 小时</button>
              <button class="txt-btn small" @click="editTtlVal = 86400">1 天</button>
            </div>
          </div>
          <div class="modal-footer">
            <button class="txt-btn" @click="showTtlModal = false">取消</button>
            <button class="btn-confirm" @click="updateTtl(editTtlVal)">更新 TTL</button>
          </div>
        </div>
      </div>

      <!-- 模态框 5: 重命名 Key 模态框 -->
      <div v-if="showRenameModal" class="modal-backdrop" @click.self="showRenameModal = false">
        <div class="modal-card">
          <div class="modal-header">
            <h3>重命名 Key</h3>
            <button class="modal-close-btn" @click="showRenameModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label>新 Key 名称</label>
              <input v-model="renameTargetKey" class="field-input font-mono" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="txt-btn" @click="showRenameModal = false">取消</button>
            <button class="btn-confirm" @click="executeRename">确认修改</button>
          </div>
        </div>
      </div>

      <!-- 模态框 6: 慢查询日志查看器 (Slowlog) -->
      <div v-if="showSlowlogModal" class="modal-backdrop" @click.self="showSlowlogModal = false">
        <div class="modal-card modal-xl">
          <div class="modal-header">
            <div class="modal-title-with-badge">
              <h3>🐢 Redis 慢查询日志 (SLOWLOG)</h3>
              <span class="count-tag">{{ slowlogList.length }} 条记录</span>
            </div>
            <button class="modal-close-btn" @click="showSlowlogModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="slowlog-toolbar">
              <span class="slowlog-tip">仅展示超过 slowlog-log-slower-than 阈值的操作记录：</span>
              <div class="slowlog-tools">
                <button :disabled="isLoadingSlowlog" class="txt-btn" @click="fetchSlowlog">
                  {{ isLoadingSlowlog ? '加载中…' : '⟳ 刷新日志' }}
                </button>
                <button class="txt-btn danger-btn" @click="resetSlowlog">清空慢日志 (RESET)</button>
              </div>
            </div>
            <div class="table-view-scroll slowlog-table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th style="width: 70px">ID</th>
                    <th style="width: 160px">记录时间</th>
                    <th style="width: 100px">耗时</th>
                    <th>执行命令与参数</th>
                    <th style="width: 150px">客户端地址</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="log in slowlogList" :key="log.id">
                    <td class="font-mono">#{{ log.id }}</td>
                    <td class="font-mono text-dim">{{ log.time }}</td>
                    <td class="font-mono" style="color: #ef4444; font-weight: 600">{{ log.durationMs }} ms</td>
                    <td class="font-mono text-pre">{{ log.cmd }}</td>
                    <td class="font-mono text-dim">{{ log.clientAddr || '-' }}</td>
                  </tr>
                  <tr v-if="slowlogList.length === 0">
                    <td colspan="5" style="text-align: center; color: var(--text-dim); padding: 30px">
                      暂无慢查询记录（当前实例运行健康）
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn-confirm" @click="showSlowlogModal = false">关闭</button>
          </div>
        </div>
      </div>

      <!-- 模态框 7: 客户端活跃连接列表 -->
      <div v-if="showClientListModal" class="modal-backdrop" @click.self="showClientListModal = false">
        <div class="modal-card modal-xl">
          <div class="modal-header">
            <div class="modal-title-with-badge">
              <h3>👥 Redis 活跃客户端列表 (CLIENT LIST)</h3>
              <span class="count-tag">{{ clientList.length }} 个活跃连接</span>
            </div>
            <button class="modal-close-btn" @click="showClientListModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="table-view-scroll slowlog-table-wrap">
              <table class="data-table">
                <thead>
                  <tr>
                    <th style="width: 70px">ID</th>
                    <th style="width: 180px">IP & 端口 (Addr)</th>
                    <th style="width: 80px">DB</th>
                    <th style="width: 90px">连接时长</th>
                    <th style="width: 90px">空闲时长</th>
                    <th>最近执行命令 (Cmd)</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="c in clientList" :key="c.id">
                    <td class="font-mono">{{ c.id }}</td>
                    <td class="font-mono font-bold">{{ c.addr }}</td>
                    <td class="font-mono">db{{ c.db || 0 }}</td>
                    <td class="font-mono text-dim">{{ c.age }}s</td>
                    <td class="font-mono text-dim">{{ c.idle }}s</td>
                    <td class="font-mono text-bold">{{ c.cmd }}</td>
                  </tr>
                  <tr v-if="clientList.length === 0">
                    <td colspan="6" style="text-align: center; color: var(--text-dim); padding: 30px">
                      暂无客户端连接信息
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn-confirm" @click="showClientListModal = false">关闭</button>
          </div>
        </div>
      </div>

      <!-- 模态框 8: 清空数据库确认 (FLUSHDB) -->
      <div v-if="showFlushModal" class="modal-backdrop" @click.self="showFlushModal = false">
        <div class="modal-card">
          <div class="modal-header">
            <h3 style="color: #ef4444">⚠️ 高危操作：清空当前数据库 (FLUSHDB)</h3>
            <button class="modal-close-btn" @click="showFlushModal = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin: 0 0 12px; font-size: 13px; line-height: 1.6; color: var(--text-main)">
              此操作将彻底删除当前选中的 <b>DB {{ currentDB }}</b> 中的所有数据，且<b>不可恢复</b>！
            </p>
            <div class="form-group">
              <label>为防止误操作，请在下方输入验证码 <code>db{{ currentDB }}</code>：</label>
              <input
                v-model="flushConfirmInput"
                :placeholder="`输入 db${currentDB}`"
                class="field-input font-mono"
                style="border: 1px solid #ef4444"
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="txt-btn" @click="showFlushModal = false">取消</button>
            <button
              :disabled="flushConfirmInput.trim() !== `db${currentDB}`"
              class="txt-btn danger-btn"
              @click="executeFlushDB"
            >
              确认彻底清空
            </button>
          </div>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.redis-tool-container {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: 100%;
  box-sizing: border-box;
}

/* 顶部配置卡片 */
.top-card {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}

.conn-main-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: nowrap;
}

.status-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  flex-shrink: 0;
}
.status-dot.online {
  background: #10b981;
  box-shadow: 0 0 8px rgba(16, 185, 129, 0.6);
}
.status-dot.offline {
  background: #94a3b8;
}

.addr-input-group {
  display: flex;
  align-items: center;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow: hidden;
  flex: 0 1 260px;
  min-width: 170px;
}

.addr-prefix {
  font-size: 11.5px;
  font-weight: 600;
  color: #ef4444;
  padding-left: 8px;
}

.field-input {
  border: none;
  background: transparent;
  color: var(--text-main);
  outline: none;
  font-size: 12.5px;
}

.host-input {
  flex: 1;
  min-width: 80px;
  padding: 5px 6px;
}

.addr-sep {
  color: var(--text-dim);
  font-weight: bold;
}

.port-input {
  width: 48px;
  padding: 5px 4px;
  text-align: center;
}

.txt-btn {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 5px 10px;
  font-size: 12px;
  color: var(--text-main);
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
}
.txt-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}
.txt-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.txt-btn.active {
  border-color: var(--accent);
  color: var(--accent);
  background: rgba(59, 130, 246, 0.1);
}

.db-selector-wrap {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.field-label {
  font-size: 11.5px;
  color: var(--text-dim);
}

.db-select {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 4px 6px;
  font-size: 12px;
  color: var(--text-main);
  cursor: pointer;
}

.preset-dropdown-wrap .preset-select {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 5px 8px;
  font-size: 12px;
  color: var(--text-main);
  cursor: pointer;
  max-width: 130px;
}

.action-buttons {
  margin-left: auto;
  flex-shrink: 0;
}

.btn-connect {
  background: var(--accent);
  color: #ffffff;
  border: none;
  border-radius: 6px;
  padding: 6px 14px;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}
.btn-connect:hover:not(:disabled) {
  opacity: 0.9;
}

.btn-disconnect {
  background: rgba(239, 68, 68, 0.12);
  color: #ef4444;
  border: 1px solid rgba(239, 68, 68, 0.3);
  border-radius: 6px;
  padding: 5px 12px;
  font-size: 12.5px;
  cursor: pointer;
  white-space: nowrap;
}
.btn-disconnect:hover {
  background: #ef4444;
  color: #ffffff;
}

/* 状态条 */
.server-info-bar {
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 11.5px;
  color: var(--text-dim);
  border-top: 1px dashed var(--border);
  padding-top: 6px;
}
.server-info-bar b {
  color: var(--text-main);
}
.btn-toggle-cli {
  margin-left: auto;
  font-size: 11px;
  padding: 2px 8px;
}

/* 工作区双栏布局 */
.workbench-layout {
  display: grid;
  grid-template-columns: 290px 1fr;
  gap: 10px;
  flex: 1;
  min-height: 0;
}

/* 左侧 Key 目录 */
.keys-panel {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.keys-header {
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-card);
}

.search-input-wrap {
  display: flex;
  align-items: center;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
  overflow: hidden;
}
.search-input {
  flex: 1;
  padding: 5px 8px;
  font-size: 12px;
  border: none;
  background: transparent;
  color: var(--text-main);
  outline: none;
}
.search-btn {
  background: transparent;
  border: none;
  padding: 4px 8px;
  cursor: pointer;
  opacity: 0.8;
}

.keys-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.view-switch-group {
  display: inline-flex;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 1px;
}
.view-btn {
  border: none;
  background: transparent;
  padding: 2px 6px;
  font-size: 11px;
  color: var(--text-dim);
  cursor: pointer;
  border-radius: 3px;
}
.view-btn.active {
  background: var(--accent);
  color: #fff;
}

.toolbar-actions {
  display: flex;
  gap: 4px;
}
.icon-action-btn {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 2px 6px;
  font-size: 11px;
  cursor: pointer;
  color: var(--text-main);
}
.icon-action-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
}

.keys-scroll-area {
  flex: 1;
  overflow-y: auto;
  padding: 6px 4px;
}

.empty-tip {
  text-align: center;
  padding: 40px 10px;
  font-size: 12px;
  color: var(--text-dim);
}

/* Key 项 */
.key-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
  transition: background 0.15s;
  font-size: 12px;
}
.key-item:hover {
  background: var(--bg-hover);
}
.key-item.active {
  background: rgba(59, 130, 246, 0.15);
  color: var(--accent);
  font-weight: 500;
}
.key-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 类型徽章 */
.type-badge {
  font-size: 9.5px;
  font-weight: 700;
  padding: 1px 4px;
  border-radius: 3px;
  text-transform: uppercase;
  flex-shrink: 0;
}
.type-badge.string { background: rgba(59, 130, 246, 0.15); color: #3b82f6; }
.type-badge.hash { background: rgba(16, 185, 129, 0.15); color: #10b981; }
.type-badge.list { background: rgba(245, 158, 11, 0.15); color: #f59e0b; }
.type-badge.set { background: rgba(139, 92, 246, 0.15); color: #8b5cf6; }
.type-badge.zset { background: rgba(236, 72, 153, 0.15); color: #ec4899; }
.type-badge.lg { font-size: 11px; padding: 2px 6px; }

.ttl-badge {
  font-size: 10px;
  color: var(--text-dim);
  flex-shrink: 0;
}

/* 树形视图文件夹 */
.tree-folder {
  margin-bottom: 2px;
}
.folder-header {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px 6px;
  cursor: pointer;
  border-radius: 4px;
  font-size: 12px;
  color: var(--text-main);
}
.folder-header:hover {
  background: var(--bg-hover);
}
.folder-arrow {
  font-size: 10px;
  color: var(--text-dim);
  width: 10px;
}
.folder-icon { font-size: 12px; }
.folder-count { font-size: 10px; color: var(--text-dim); }
.folder-body {
  padding-left: 12px;
  border-left: 1px dashed var(--border);
  margin-left: 8px;
}

.load-more-wrap {
  text-align: center;
  padding: 8px;
}
.btn-load-more {
  background: transparent;
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 4px 10px;
  font-size: 11px;
  color: var(--text-dim);
  cursor: pointer;
}
.btn-load-more:hover {
  border-color: var(--accent);
  color: var(--accent);
}

/* 右侧检查器 */
.value-inspector {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.empty-inspector {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--text-dim);
  gap: 8px;
}
.empty-icon { font-size: 36px; opacity: 0.5; }

.inspector-content {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.key-meta-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-card);
  gap: 10px;
}

.key-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.active-key-text {
  font-size: 13.5px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.btn-icon-copy {
  background: transparent;
  border: none;
  cursor: pointer;
  opacity: 0.7;
}
.btn-icon-copy:hover { opacity: 1; }

.key-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.ttl-info-wrap {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 8px;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 4px;
  font-size: 11.5px;
  cursor: pointer;
}
.ttl-info-wrap:hover {
  border-color: var(--accent);
}
.ttl-label { color: var(--text-dim); }
.ttl-value { font-weight: 600; color: #f59e0b; }
.ttl-edit-icon { font-size: 10px; opacity: 0.6; }

.size-badge {
  font-size: 11px;
  color: var(--text-dim);
  background: var(--bg-main);
  padding: 3px 6px;
  border-radius: 4px;
  border: 1px solid var(--border);
}

.ghost-btn {
  font-size: 11.5px;
  padding: 4px 8px;
}
.danger-btn {
  background: rgba(239, 68, 68, 0.1);
  color: #ef4444;
  border: 1px solid rgba(239, 68, 68, 0.25);
  font-size: 11.5px;
  padding: 4px 8px;
}
.danger-btn:hover {
  background: #ef4444;
  color: #fff;
}
.btn-save-primary {
  background: var(--accent);
  color: #fff;
  border: none;
  border-radius: 4px;
  padding: 4px 12px;
  font-size: 12px;
  cursor: pointer;
  font-weight: 500;
}
.btn-save-primary:hover:not(:disabled) { opacity: 0.9; }

/* 结构编辑器内容区 */
.data-editor-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 10px;
}

.editor-sub-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  gap: 8px;
}

.format-radios {
  display: inline-flex;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 1px;
}
.format-tab-btn {
  background: transparent;
  border: none;
  padding: 3px 8px;
  font-size: 11px;
  cursor: pointer;
  color: var(--text-dim);
  border-radius: 3px;
}
.format-tab-btn.active {
  background: var(--accent);
  color: #fff;
}

.json-actions {
  display: flex;
  gap: 4px;
}
.small-btn {
  font-size: 11px;
  padding: 2px 6px;
}

.code-textarea {
  flex: 1;
  width: 100%;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-main);
  color: var(--text-main);
  padding: 10px;
  font-size: 12.5px;
  line-height: 1.5;
  outline: none;
  resize: none;
  box-sizing: border-box;
}

/* 表格化编辑 (Hash / List / Set / ZSet) */
.string-editor-box,
.hash-editor-box,
.list-editor-box,
.set-editor-box,
.zset-editor-box {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.sub-search {
  width: 140px;
  padding: 4px 6px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--bg-main);
  font-size: 11.5px;
}

.add-inline-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
.add-f, .add-v {
  padding: 4px 6px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--bg-main);
  font-size: 11.5px;
}
.btn-add {
  font-size: 11.5px;
  padding: 4px 8px;
}

.table-view-scroll {
  flex: 1;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-main);
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.data-table th {
  background: var(--bg-card);
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
  text-align: left;
  font-weight: 600;
  color: var(--text-dim);
}
.data-table td {
  padding: 4px 8px;
  border-bottom: 1px solid var(--border);
}
.cell-input {
  width: 100%;
  border: 1px solid transparent;
  background: transparent;
  color: var(--text-main);
  padding: 3px 4px;
  font-size: 12px;
  outline: none;
  border-radius: 4px;
}
.cell-input:focus {
  border-color: var(--accent);
  background: var(--bg-card);
}
.btn-row-del {
  background: transparent;
  border: none;
  color: var(--text-dim);
  cursor: pointer;
  padding: 2px 6px;
}
.btn-row-del:hover {
  color: #ef4444;
}

/* 底部 CLI 抽屉 */
.cli-console-drawer {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  height: 180px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  flex-shrink: 0;
}

.cli-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-card);
}
.cli-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  font-weight: 600;
}
.cli-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #10b981;
}
.btn-clear-cli {
  background: transparent;
  border: none;
  font-size: 11px;
  color: var(--text-dim);
  cursor: pointer;
}
.btn-clear-cli:hover { color: var(--text-main); }

.cli-output {
  flex: 1;
  overflow-y: auto;
  padding: 6px 10px;
  background: #0f172a;
  color: #f8fafc;
  font-size: 12px;
  line-height: 1.4;
}
.cli-line { margin-bottom: 6px; }
.cli-cmd-row {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #38bdf8;
}
.cli-prompt { font-weight: bold; }
.cli-dur { margin-left: auto; font-size: 10px; color: #64748b; }
.cli-res-text {
  margin: 2px 0 0 12px;
  white-space: pre-wrap;
  font-family: inherit;
}
.cli-res-text.success { color: #94a3b8; }
.cli-res-text.fail { color: #f87171; }
.cli-empty-tip { color: #475569; padding: 20px 0; text-align: center; }

.cli-input-bar {
  display: flex;
  align-items: center;
  background: #020617;
  padding: 4px 8px;
  gap: 6px;
  border-top: 1px solid #1e293b;
}
.cli-prompt-icon { color: #38bdf8; font-weight: bold; }
.cli-input-field {
  flex: 1;
  border: none;
  background: transparent;
  color: #f8fafc;
  outline: none;
  font-size: 12px;
}
.btn-exec-cli {
  background: #2563eb;
  color: #fff;
  border: none;
  border-radius: 4px;
  padding: 2px 8px;
  font-size: 11px;
  cursor: pointer;
}

/* 模态框通用 */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.modal-card {
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 8px;
  width: 420px;
  max-width: 90vw;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.25);
  overflow: hidden;
}
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-bottom: 1px solid var(--border);
}
.modal-header h3 { margin: 0; font-size: 13.5px; }
.modal-close-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  color: var(--text-dim);
}
.modal-body {
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.form-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.form-group label {
  font-size: 11.5px;
  color: var(--text-dim);
}
.form-group input, .form-group select, .form-group textarea {
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 5px;
  padding: 6px 8px;
  color: var(--text-main);
  font-size: 12px;
  outline: none;
}
.checkbox-group label {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  color: var(--text-main);
}
.quick-ttl-row {
  display: flex;
  gap: 6px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 10px 14px;
  border-top: 1px solid var(--border);
}
.modal-footer-split {
  justify-content: space-between;
}
.btn-confirm {
  background: var(--accent);
  color: #fff;
  border: none;
  border-radius: 5px;
  padding: 5px 14px;
  font-size: 12px;
  cursor: pointer;
}

/* 顶部与辅助操作栏扩展 */
.server-info-tools {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
}
.sub-tool-btn {
  font-size: 11px;
  padding: 3px 8px;
}
.local-filter-wrap {
  position: relative;
  margin-top: 4px;
  display: flex;
  align-items: center;
}
.local-filter-input {
  width: 100%;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 5px;
  padding: 4px 22px 4px 7px;
  font-size: 11.5px;
  color: var(--text-main);
  outline: none;
}
.local-filter-input:focus {
  border-color: var(--accent);
}
.clear-filter-icon {
  position: absolute;
  right: 6px;
  color: var(--text-dim);
  cursor: pointer;
  font-size: 11px;
}
.tree-expand-tools {
  display: flex;
  gap: 4px;
}
.mini-btn {
  padding: 2px 6px;
  font-size: 10.5px;
}
.folder-del-action {
  margin-left: auto;
  opacity: 0;
  transition: opacity 0.15s;
  cursor: pointer;
  font-size: 11px;
  padding: 0 4px;
}
.tree-folder .folder-header:hover .folder-del-action {
  opacity: 0.65;
}
.folder-del-action:hover {
  opacity: 1 !important;
}

/* 截断警告与状态标签 */
.truncated-warning-banner {
  background: rgba(245, 158, 11, 0.12);
  border-left: 3px solid #f59e0b;
  padding: 6px 10px;
  font-size: 11.5px;
  color: #d97706;
  margin-bottom: 8px;
  border-radius: 4px;
  line-height: 1.5;
}
.binary-warn-badge {
  font-size: 11px;
  color: #ef4444;
  margin-left: 8px;
  font-weight: 500;
}

/* Stream 编辑器与预览 */
.stream-editor-box {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.stream-meta-tip {
  font-size: 12px;
  color: var(--text-dim);
}
.cell-json-preview {
  max-width: 460px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11.5px;
}

/* 模态框尺寸与增强元素 */
.modal-card.modal-lg {
  width: 580px;
}
.modal-card.modal-xl {
  width: 760px;
}
.btn-test-ping {
  color: #3b82f6;
  border-color: rgba(59, 130, 246, 0.3);
}
.btn-test-ping:hover {
  background: rgba(59, 130, 246, 0.08);
}
.uri-import-group {
  background: rgba(0, 0, 0, 0.03);
  padding: 8px 10px;
  border-radius: 6px;
  border: 1px dashed var(--border);
}
.uri-input-row {
  display: flex;
  gap: 6px;
}
.uri-input-box {
  flex: 1;
}
.profile-actions-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.profile-tip {
  font-size: 12px;
  color: var(--text-dim);
}
.profile-list-wrap {
  max-height: 300px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.profile-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background: var(--bg-main);
  border: 1px solid var(--border);
  border-radius: 6px;
}
.profile-name {
  font-weight: 600;
  font-size: 12.5px;
}
.profile-desc {
  font-size: 11px;
  color: var(--text-dim);
  margin-top: 2px;
}
.profile-btns {
  display: flex;
  gap: 6px;
}
.slowlog-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.slowlog-tools {
  display: flex;
  gap: 6px;
}
.slowlog-tip {
  font-size: 12px;
  color: var(--text-dim);
}
.slowlog-table-wrap {
  max-height: 400px;
  overflow-y: auto;
}
.modal-title-with-badge {
  display: flex;
  align-items: center;
  gap: 8px;
}
.count-tag {
  background: var(--bg-main);
  border: 1px solid var(--border);
  font-size: 11px;
  padding: 2px 7px;
  border-radius: 4px;
  color: var(--text-dim);
}
.text-pre {
  white-space: pre-wrap;
  word-break: break-all;
}
.text-bold {
  font-weight: 600;
}
.text-dim {
  color: var(--text-dim);
}

@media (max-width: 768px) {
  .workbench-layout {
    grid-template-columns: 1fr;
  }
}
</style>
