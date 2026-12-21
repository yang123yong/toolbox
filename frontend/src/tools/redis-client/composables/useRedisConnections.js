import { readProfiles, saveProfiles } from '../../../utils/secureProfiles.js'
import { loadRedisClientPrefs, saveRedisClientPrefs } from '../utils/redisClientPrefs.js'
import { parseRedisUri } from '../utils/redisHelpers.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'
// Redis 连接管理与生命周期 Composable：负责多连接存储、连接断开重连、DB 列表与统计、自动刷新调度
import { computed, reactive, ref, watch, getCurrentScope, onScopeDispose } from 'vue'

export function useRedisConnections({
  runner,
  run,
  silentRun,
  showToast,
  showConfirm,
  openTabs,
  activeRightTabId,
  isActive,
  openInfoTab,
  openCliTab,
  closeTab,
  refreshKeys,
}) {
  const BOOKMARKS_STORAGE_KEY = 'toolbox_redis_bookmarks'
  const initialPrefs = loadRedisClientPrefs()
  let loaded = false
  const connections = ref([])
  const activeConnId = ref('')
  const connectionFilter = ref('')

  // 当前活跃连接与状态
  const isConnected = ref(false)
  const isConnecting = ref(false)
  let isUnmounted = false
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
    useTls: false, skipTlsVerify: false,
    timeout: 3000,
    db: 0,
  })

  // 模态框显隐控制
  const showNewConnModal = ref(false)
  const isTestingConn = ref(false)
  const rawUriInput = ref('')
  const isEditingConn = ref(false)
  const showScanConfigModal = ref(false)

  // 多连接展开状态集合 (Set of connection IDs)
  const expandedConns = reactive(new Set())

  // 自动刷新开关与定时器
  const autoRefreshServer = ref(false)
  const autoRefreshInterval = ref(initialPrefs.autoRefreshInterval) // 默认 3 秒刷新一次
  const isAutoRefreshing = ref(false)
  let autoRefreshTimer = null
  let lastRefreshActiveKeyFn = null
  const visibilityGate = createVisibilityGate()

  watch(autoRefreshInterval, (sec) => {
    saveRedisClientPrefs({ autoRefreshInterval: sec })
  })

  // 读取与保存连接列表
  async function loadConnections() {
    try {
      const raw = await readProfiles(BOOKMARKS_STORAGE_KEY, null)
      loaded = true
      if (raw) {
        connections.value = raw
      } else {
        connections.value = [
          { id: 'c_local', name: '127.0.0.1@6379', host: '127.0.0.1', port: 6379, username: '', password: '', useTls: false, db: 0 }
        ]
      }
    } catch (e) {
      showToast('读取连接配置失败：' + e.message, 'error')
    }
  }

  async function saveConnections() {
    if (!loaded) throw new Error('连接配置尚未成功读取，请重新打开工具后重试')
    await saveProfiles('redis-client', BOOKMARKS_STORAGE_KEY, connections.value)
  }

  if (typeof window !== 'undefined') {
    const restored = () => loadConnections()
    window.addEventListener('toolbox:data-restored', restored)
    if (getCurrentScope()) onScopeDispose(() => window.removeEventListener('toolbox:data-restored', restored))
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
      if (res && !res.connected) {
        isConnected.value = false
        serverInfo.value = {}
        dbList.value = []
        return
      }
      if (isUnmounted) {
        if (res && res.connected) {
          silentRun({ action: 'disconnect' }).catch(() => {})
        }
        return
      }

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
        openInfoTab(activeConnId.value, connForm)
        await refreshDBs()
        if (refreshKeys) await refreshKeys(true)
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
          useTls: Boolean(c.useTls), skipTlsVerify: Boolean(c.skipTlsVerify),
          timeout: c.timeout || 3000,
        },
      }, '连接 Redis 成功')

      if (isUnmounted) {
        if (res && res.connected) {
          silentRun({ action: 'disconnect' }).catch(() => {})
        }
        return
      }

      if (res && res.connected) {
        isConnected.value = true
        activeConnId.value = c.id
        failedConnId.value = ''
        expandedConns.add(c.id)
        connectionError.value = ''
        currentDB.value = c.db || 0
        serverInfo.value = res.info || {}
        dbList.value = res.dbs || []
        openInfoTab(c.id, c)
        showToast(`已成功连接 Redis (${c.name || `${c.host}:${c.port}`})`, 'success')
        if (refreshKeys) await refreshKeys(true)
      } else {
        const err = res?.error || runner?.error || '无法建立连接，请确认 Redis 服务是否已启动且网络通畅'
        failedConnId.value = c.id
        isConnected.value = false
        connectionError.value = `连接失败 (${c.name || `${c.host}:${c.port}`}): ${err}`
        openTabs.value = []
        activeRightTabId.value = ''
        serverInfo.value = {}
        dbList.value = []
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
      openInfoTab(c.id, c)
    }
  }

  async function switchAndOpenCli(c) {
    if (activeConnId.value !== c.id || !isConnected.value) {
      await connectProfile(c)
    }
    openCliTab(c.id, c)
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

  function openCreateConnModal() {
    isEditingConn.value = false
    Object.assign(connForm, { id: '', name: '', host: '127.0.0.1', port: 6379, username: '', password: '', useTls: false, skipTlsVerify: false, timeout: 3000, db: 0 })
    rawUriInput.value = ''
    showNewConnModal.value = true
  }

  // 断开连接
  async function handleDisconnect() {
    try {
      const res = await run({ action: 'disconnect' }, '已断开连接')
      if (!res) {
        showToast(`断开连接失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      isConnected.value = false
      openTabs.value = []
      activeRightTabId.value = ''
      serverInfo.value = {}
      dbList.value = []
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
      const res = await run({ action: 'select-db', db: dbIndex }, `已切换至 DB ${dbIndex}`)
      if (!res) {
        showToast(`切换数据库失败: ${runner?.error || '未知错误'}`, 'error')
        return
      }
      currentDB.value = dbIndex
      // 切换 DB 后，关闭之前 DB 的 Key 单例 Tab
      const keyTab = openTabs.value.find(t => t.type === 'key' && t.connId === activeConnId.value)
      if (keyTab) {
        closeTab(keyTab.id)
      }
      if (refreshKeys) await refreshKeys(true)
      await refreshDBs()
    } catch (err) {
      showToast(`切换数据库失败: ${err?.message || err}`, 'error')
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
          useTls: Boolean(connForm.useTls), skipTlsVerify: Boolean(connForm.skipTlsVerify),
          timeout: connForm.timeout || 3000,
        },
      }, '连接测试成功')
      if (res && res.success) {
        showToast('连接测试成功: PING PONG 响应正常', 'success')
      } else {
        const err = res?.error || runner?.error || '连接失败，无法连接到目标 Redis'
        showToast(`连接测试失败: ${err}`, 'error')
      }
    } catch (err) {
      showToast(`连接测试异常: ${err?.message || err}`, 'error')
    } finally {
      isTestingConn.value = false
    }
  }

  // 保存连接配置
  async function saveConnectionProfile() {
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
      skipTlsVerify: Boolean(connForm.skipTlsVerify),
      timeout: Number(connForm.timeout) || 3000,
      db: Number(connForm.db) || 0,
    }

    const previous = [...connections.value]
    const idx = connections.value.findIndex(c => c.id === id)
    if (idx >= 0) {
      connections.value[idx] = profile
    } else {
      connections.value.push(profile)
    }

    try { await saveConnections() } catch { connections.value = previous; return }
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
      onConfirm: async () => {
        const previous = connections.value
        connections.value = connections.value.filter(item => item.id !== id)
        try { await saveConnections() } catch { connections.value = previous; return }
        if (activeConnId.value === id) {
          handleDisconnect()
        }
        showToast('已删除连接配置', 'info')
      },
    })
  }

  // 快速 URI 解析（支持含 @/: 的密码与 IPv6 [::1]:port）
  function parseAndApplyUri() {
    const uri = rawUriInput.value.trim()
    if (!uri) return
    try {
      const parsed = parseRedisUri(uri)
      connForm.host = parsed.host
      connForm.port = parsed.port
      connForm.username = parsed.username
      connForm.password = parsed.password
      connForm.useTls = parsed.useTls
      connForm.db = parsed.db
      connForm.name = `${parsed.host}@${parsed.port}`
      rawUriInput.value = ''
      showToast(`解析成功: ${connForm.host}:${connForm.port}`, 'success')
    } catch (e) {
      showToast(`解析失败: ${e.message}`, 'error')
    }
  }

  // 触发自动刷新执行器
  async function triggerAutoRefresh(refreshActiveKeyFn) {
    if (!isConnected.value || isAutoRefreshing.value) return
    isAutoRefreshing.value = true
    try {
      if (activeRightTabId.value.startsWith('info_')) {
        await refreshDBs()
      } else if (activeRightTabId.value.startsWith('key_') && refreshActiveKeyFn) {
        await refreshActiveKeyFn()
      } else {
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

  function stopAutoRefresh() {
    visibilityGate.dispose()
    if (autoRefreshTimer) {
      clearInterval(autoRefreshTimer)
      autoRefreshTimer = null
    }
  }

  function startAutoRefresh(refreshActiveKeyFn) {
    if (typeof refreshActiveKeyFn === 'function') {
      lastRefreshActiveKeyFn = refreshActiveKeyFn
    }
    stopAutoRefresh()
    if (!autoRefreshServer.value) return
    if (isPageHidden() || (isActive && !isActive.value)) {
      // 页面隐藏或 Redis 标签失活时暂停自动刷新，恢复后立即补刷并继续
      visibilityGate.pause(() => {
        if (!autoRefreshServer.value || (isActive && !isActive.value)) return
        startAutoRefresh(lastRefreshActiveKeyFn)
      })
      return
    }
    triggerAutoRefresh(lastRefreshActiveKeyFn)
    autoRefreshTimer = setInterval(() => {
      if (isPageHidden() || (isActive && !isActive.value)) {
        stopAutoRefresh()
        startAutoRefresh(lastRefreshActiveKeyFn)
        return
      }
      triggerAutoRefresh(lastRefreshActiveKeyFn)
    }, Math.max(1, Number(autoRefreshInterval.value) || 3) * 1000)
  }

  function cleanupOnClose() {
    isUnmounted = true
    stopAutoRefresh()
    if (isConnected.value || isConnecting.value) {
      isConnected.value = false
      silentRun({ action: 'disconnect' }).catch(() => {})
    }
  }

  return {
    BOOKMARKS_STORAGE_KEY,
    connections,
    activeConnId,
    connectionFilter,
    filteredConnections,
    isConnected,
    isConnecting,
    connectingConnId,
    failedConnId,
    lastAttemptedConn,
    connectionError,
    currentDB,
    dbList,
    serverInfo,
    connForm,
    showNewConnModal,
    isTestingConn,
    rawUriInput,
    isEditingConn,
    showScanConfigModal,
    expandedConns,
    autoRefreshServer,
    autoRefreshInterval,
    isAutoRefreshing,
    loadConnections,
    saveConnections,
    fetchStatus,
    connectProfile,
    retryLastConnection,
    editLastConnection,
    toggleConnectionNode,
    switchAndOpenInfo,
    switchAndOpenCli,
    switchAndRefresh,
    editConn,
    openCreateConnModal,
    handleDisconnect,
    refreshDBs,
    selectDatabase,
    testConnectionConfig,
    saveConnectionProfile,
    deleteConnectionProfile,
    parseAndApplyUri,
    triggerAutoRefresh,
    startAutoRefresh,
    stopAutoRefresh,
    cleanupOnClose,
  }
}
