// 业务逻辑组合式函数：负责 MQTT 连接参数配置、密码可见性切换、随机 Client ID 生成与断线重连生命周期管理
import { reactive, ref, onMounted, onUnmounted, watch } from 'vue'
import { loadMqttClientPrefs, saveMqttClientPrefs } from '../utils/mqttClientPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useMqttConnection({ run, silentRun, runnerState, isActive, showToast, onStatusSync, onDisconnectCleanup, getLogSinceId }) {
  const prefs = loadMqttClientPrefs().connConfig

  // 快捷公共 Broker 预设
  const brokerPresets = [
    { name: 'EMQX 公共 Broker', broker: 'broker.emqx.io', port: 1883, protocol: 'tcp' },
    { name: 'Mosquitto 官方测试', broker: 'test.mosquitto.org', port: 1883, protocol: 'tcp' },
    { name: 'HiveMQ 公共集群', broker: 'broker.hivemq.com', port: 1883, protocol: 'tcp' },
    { name: '本地服务 (Localhost)', broker: '127.0.0.1', port: 1883, protocol: 'tcp' },
  ]

  // 连接表单配置
  const config = reactive({
    broker: prefs.broker,
    port: prefs.port,
    protocol: prefs.protocol, // tcp | ssl | ws | wss
    clientId: prefs.clientId || generateRandomClientId(),
    username: prefs.username,
    password: '',
    keepAlive: prefs.keepAlive,
    cleanSession: prefs.cleanSession,
    autoReconnect: prefs.autoReconnect,
    tlsInsecure: prefs.tlsInsecure,
    willEnabled: prefs.willEnabled,
    willTopic: prefs.willTopic,
    willQoS: prefs.willQoS,
    willRetain: prefs.willRetain,
    willPayload: prefs.willPayload,
  })

  // 高级配置抽屉折叠展开
  const showAdvancedConfig = ref(prefs.showAdvancedConfig)

  watch(
    () => [
      config.broker, config.port, config.protocol, config.clientId, config.username,
      config.keepAlive, config.cleanSession, config.autoReconnect, config.tlsInsecure,
      config.willEnabled, config.willTopic, config.willQoS, config.willRetain, config.willPayload,
      showAdvancedConfig.value,
    ],
    () => {
      saveMqttClientPrefs({
        connConfig: {
          broker: config.broker,
          port: config.port,
          protocol: config.protocol,
          clientId: config.clientId,
          username: config.username,
          keepAlive: config.keepAlive,
          cleanSession: config.cleanSession,
          autoReconnect: config.autoReconnect,
          tlsInsecure: config.tlsInsecure,
          willEnabled: config.willEnabled,
          willTopic: config.willTopic,
          willQoS: config.willQoS,
          willRetain: config.willRetain,
          willPayload: config.willPayload,
          showAdvancedConfig: showAdvancedConfig.value,
        },
      })
    }
  )

  // 运行状态数据
  const isConnecting = ref(false)
  const isConnected = ref(false)
  const isRefreshing = ref(false)
  const serverUptimeSec = ref(0)
  const connectTime = ref('')
  const brokerURL = ref('')
  const lastError = ref('')

  // 统计信息
  const stats = reactive({
    rxCount: 0,
    rxBytes: 0,
    txCount: 0,
    txBytes: 0,
  })

  let pollTimer = null
  let pollToken = 0
  let isFetching = false
  let refreshTimer = null
  let manualToastTimer = null
  let isUnmounted = false
  const visibilityGate = createVisibilityGate()

  // 客户端随机 Client ID 生成
  function generateRandomClientId() {
    const rand = Math.floor(100000 + Math.random() * 900000)
    return `toolbox_${rand}`
  }

  function randomizeClientId() {
    config.clientId = generateRandomClientId()
    showToast('已生成新的客户端标识 (Client ID)', 'info')
  }

  // 应用 Broker 预设
  function applyBrokerPreset(preset) {
    config.broker = preset.broker
    config.port = preset.port
    config.protocol = preset.protocol
    showToast(`已应用预设: ${preset.name}`, 'info')
  }

  // 格式化时长
  function formatUptime(seconds) {
    if (!seconds || seconds <= 0) return '0s'
    const m = Math.floor(seconds / 60)
    const s = seconds % 60
    if (m === 0) return `${s}s`
    const h = Math.floor(m / 60)
    const remM = m % 60
    if (h === 0) return `${remM}m ${s}s`
    return `${h}h ${remM}m`
  }

  // 格式化数据大小
  function formatBytes(bytes) {
    if (bytes === 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return `${(bytes / Math.pow(k, i)).toFixed(1)} ${sizes[i]}`
  }

  // 处理状态回填
  function applyStatus(res, incremental = false) {
    if (!res) return
    const wasConnected = isConnected.value
    isConnected.value = !!res.connected
    brokerURL.value = res.brokerUrl || ''
    connectTime.value = res.connectTime || ''
    serverUptimeSec.value = res.uptimeSec || 0
    lastError.value = res.lastError || ''

    stats.rxCount = res.rxCount || 0
    stats.rxBytes = res.rxBytes || 0
    stats.txCount = res.txCount || 0
    stats.txBytes = res.txBytes || 0

    if (wasConnected && !isConnected.value && typeof onDisconnectCleanup === 'function') {
      onDisconnectCleanup()
    }

    if (typeof onStatusSync === 'function') {
      onStatusSync(res, incremental)
    }
  }

  async function fetchStatus(manual = false) {
    if (isFetching && !manual) return null
    const startTime = Date.now()
    if (manual) {
      isRefreshing.value = true
    }

    isFetching = true
    try {
      const sinceId = typeof getLogSinceId === 'function' ? (getLogSinceId() || 0) : 0
      const res = await silentRun({ action: 'status', sinceId })
      if (res) {
        applyStatus(res, sinceId > 0)
      }
      if (manual && typeof showToast === 'function') {
        if (!res) {
          showToast(runnerState?.error || '获取状态失败', 'error')
        } else {
          const elapsed = Date.now() - startTime
          const delay = Math.max(0, 400 - elapsed)
          if (manualToastTimer) clearTimeout(manualToastTimer)
          manualToastTimer = setTimeout(() => {
            manualToastTimer = null
            showToast(`MQTT 状态已同步：${isConnected.value ? '已连接' : '未连接'} (${stats.rxCount} 收 / ${stats.txCount} 发)`, 'success')
          }, delay)
        }
      }
      return res
    } finally {
      isFetching = false
      if (manual) {
        const elapsed = Date.now() - startTime
        const delay = Math.max(0, 400 - elapsed)
        if (refreshTimer) clearTimeout(refreshTimer)
        refreshTimer = setTimeout(() => {
          refreshTimer = null
          isRefreshing.value = false
        }, delay)
      }
    }
  }

  // 轮询状态与拉取日志（串行 setTimeout 防并发堆积）
  function startPolling() {
    stopPolling()
    if (isActive && !isActive.value) return
    const token = ++pollToken

    const scheduleNext = () => {
      if (token !== pollToken || (isActive && !isActive.value)) return
      if (isPageHidden()) {
        // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
        visibilityGate.pause(() => {
          if (token !== pollToken || (isActive && !isActive.value)) return
          void fetchStatus()
          scheduleNext()
        })
        return
      }
      visibilityGate.dispose()
      pollTimer = setTimeout(async () => {
        pollTimer = null
        if (token !== pollToken || (isActive && !isActive.value)) return
        if (isPageHidden()) {
          scheduleNext()
          return
        }
        await fetchStatus()
        scheduleNext()
      }, 1000)
    }

    scheduleNext()
  }

  function stopPolling() {
    pollToken++
    visibilityGate.dispose()
    if (pollTimer) {
      clearTimeout(pollTimer)
      pollTimer = null
    }
    if (refreshTimer) {
      clearTimeout(refreshTimer)
      refreshTimer = null
      isRefreshing.value = false
    }
    if (manualToastTimer) {
      clearTimeout(manualToastTimer)
      manualToastTimer = null
    }
  }

  if (isActive) {
    watch(isActive, (active) => {
      if (active) {
        fetchStatus()
        startPolling()
      } else {
        stopPolling()
      }
    })
  }

  function cleanupOnClose() {
    stopPolling()
    if (typeof onDisconnectCleanup === 'function') {
      onDisconnectCleanup()
    }
    if (isConnected.value || isConnecting.value) {
      isConnected.value = false
      isConnecting.value = false
      silentRun({ action: 'disconnect' }).catch(() => {})
    }
  }

  onMounted(async () => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
    await fetchStatus()
    if (!isUnmounted && (!isActive || isActive.value)) {
      startPolling()
    }
  })

  onUnmounted(() => {
    isUnmounted = true
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  // 建立连接
  async function handleConnect() {
    if (isConnecting.value) return false
    const broker = String(config.broker || '').trim()
    if (!broker) {
      showToast('请输入 Broker 主机地址', 'warn')
      return false
    }
    const port = Number(config.port) || 1883
    if (!Number.isInteger(port) || port < 1 || port > 65535) {
      showToast('端口号必须为 1-65535 之间的整数', 'warn')
      return false
    }

    isConnecting.value = true
    lastError.value = ''

    try {
      const res = await run({
        action: 'connect',
        config: {
          broker,
          port,
          protocol: config.protocol,
          clientId: config.clientId.trim(),
          username: config.username.trim(),
          password: config.password,
          keepAlive: Number(config.keepAlive) || 60,
          cleanSession: config.cleanSession,
          autoReconnect: config.autoReconnect,
          tlsInsecure: config.tlsInsecure,
          willEnabled: config.willEnabled,
          willTopic: config.willTopic.trim(),
          willQoS: Number(config.willQoS) || 0,
          willRetain: config.willRetain,
          willPayload: config.willPayload,
          connectTimeout: 8,
        },
      }, '成功连接至 MQTT Broker')

      if (isUnmounted) {
        if (res) {
          silentRun({ action: 'disconnect' }).catch(() => {})
        }
        return false
      }

      if (!res) {
        await fetchStatus()
        lastError.value = runnerState?.error || lastError.value || '连接 Broker 失败'
        if (!isConnected.value) {
          showToast(`连接失败: ${lastError.value}`, 'error')
        } else {
          showToast('已同步为已连入状态', 'info')
        }
        return false
      }
      applyStatus(res)
      return true
    } finally {
      isConnecting.value = false
    }
  }

  // 断开连接
  async function handleDisconnect() {
    if (typeof onDisconnectCleanup === 'function') {
      onDisconnectCleanup()
    }

    try {
      const res = await run({ action: 'disconnect' }, '已断开 MQTT 连接')
      if (!res) {
        showToast(runnerState?.error || '断开连接异常', 'error')
        return false
      }
      applyStatus(res)
      return true
    } finally {
      await fetchStatus()
    }
  }

  return {
    brokerPresets,
    config,
    showAdvancedConfig,
    isConnecting,
    isConnected,
    isRefreshing,
    serverUptimeSec,
    connectTime,
    brokerURL,
    lastError,
    stats,
    randomizeClientId,
    applyBrokerPreset,
    formatUptime,
    formatBytes,
    applyStatus,
    fetchStatus,
    handleConnect,
    handleDisconnect,
  }
}
