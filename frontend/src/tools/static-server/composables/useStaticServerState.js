// useStaticServerState.js: 静态文件服务器核心状态管理、轮询监听、配置持久化与启停控制
import { computed, onMounted, onUnmounted, reactive, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { loadStaticServerPrefs, saveStaticServerPrefs } from '../utils/staticServerPrefs.js'
import { createVisibilityGate, isPageHidden } from '../../../utils/pageVisibility.js'

export function useStaticServerState({ run, silentRun, isActive, onNewLogs }) {
  const { showToast } = useToast()
  const prefs = loadStaticServerPrefs()

  const state = reactive({
    running: false,
    dir: prefs.dir,
    port: prefs.port,
    enableCors: prefs.enableCors,
    enableDirList: prefs.enableDirList,
    enableSpa: prefs.enableSpa,
    urls: [],
    reqCount: 0,
    logs: [],
    loading: false,
    autoScroll: prefs.autoScroll,
  })

  const activeConfig = reactive({
    dir: '',
    port: 8080,
    enableCors: true,
    enableDirList: true,
    enableSpa: false,
  })

  watch(
    () => [state.dir, state.port, state.enableCors, state.enableDirList, state.enableSpa, state.autoScroll],
    ([dir, port, enableCors, enableDirList, enableSpa, autoScroll]) => {
      saveStaticServerPrefs({ dir, port, enableCors, enableDirList, enableSpa, autoScroll })
    }
  )

  const hasPendingConfig = computed(() => {
    if (!state.running) return false
    return (
      state.dir.trim() !== activeConfig.dir ||
      Number(state.port) !== Number(activeConfig.port) ||
      Boolean(state.enableCors) !== Boolean(activeConfig.enableCors) ||
      Boolean(state.enableDirList) !== Boolean(activeConfig.enableDirList) ||
      Boolean(state.enableSpa) !== Boolean(activeConfig.enableSpa)
    )
  })

  let pollTimer = null
  let isUnmounted = false
  let isStarting = false
  const visibilityGate = createVisibilityGate()

  function cleanupOnClose() {
    isUnmounted = true
    stopPolling()
    if ((state.running || isStarting) && typeof silentRun === 'function') {
      state.running = false
      state.urls = []
      silentRun({ action: 'stop' }).catch(() => {})
    }
  }

  function startPolling() {
    if (pollTimer) return
    if (isPageHidden()) {
      // 窗口最小化/切后台时暂停定时器，恢复可见后立即补拉并继续轮询
      visibilityGate.pause(() => {
        if (!state.running || !isActive.value) return
        startPolling()
        fetchStatus(true)
      })
      return
    }
    visibilityGate.dispose()
    pollTimer = setInterval(() => {
      if (isPageHidden()) {
        stopPolling()
        startPolling()
        return
      }
      if (state.running && isActive.value) {
        fetchStatus(true)
      } else if (!state.running) {
        stopPolling()
      }
    }, 1000)
  }

  function stopPolling() {
    visibilityGate.dispose()
    if (pollTimer) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  function syncActiveConfigFromRes(res) {
    activeConfig.dir = res.dir || ''
    activeConfig.port = res.port || 8080
    activeConfig.enableCors = Boolean(res.enableCors)
    activeConfig.enableDirList = Boolean(res.enableDirList)
    activeConfig.enableSpa = Boolean(res.enableSpa)
  }

  async function fetchStatus(isPoll = false) {
    const res = await silentRun({ action: 'status' })
    if (!res) return

    state.running = Boolean(res.running)
    if (res.running) {
      syncActiveConfigFromRes(res)
      if (!isPoll) {
        state.dir = res.dir
        state.port = res.port
        state.enableCors = res.enableCors
        state.enableDirList = res.enableDirList
        state.enableSpa = res.enableSpa
      }
    } else if (!state.dir && res.dir) {
      state.dir = res.dir
    }

    const newUrls = res.urls || []
    if (newUrls.length !== state.urls.length || JSON.stringify(newUrls) !== JSON.stringify(state.urls)) {
      state.urls = newUrls
    }
    state.reqCount = res.reqCount || 0

    const newLogs = res.logs || []
    const lastOldId = state.logs.length > 0 ? state.logs[state.logs.length - 1].id : null
    const lastNewId = newLogs.length > 0 ? newLogs[newLogs.length - 1].id : null
    if (newLogs.length !== state.logs.length || lastNewId !== lastOldId) {
      const isAppended = newLogs.length > state.logs.length || lastNewId !== lastOldId
      state.logs = newLogs
      if (isAppended) {
        onNewLogs?.()
      }
    }

    if (state.running && isActive.value) {
      startPolling()
    } else if (!state.running) {
      stopPolling()
    }
  }

  async function startServer() {
    const portNum = Number(state.port)
    if (!Number.isInteger(portNum) || portNum < 1 || portNum > 65535) {
      showToast('端口号必须为 1–65535 之间的整数', 'warn')
      return
    }

    state.loading = true
    isStarting = true
    const wasRunning = state.running
    let res = null
    try {
      res = await run(
        {
          action: 'start',
          dir: state.dir,
          port: portNum,
          enableCors: state.enableCors,
          enableDirList: state.enableDirList,
          enableSpa: state.enableSpa,
        },
        wasRunning ? '已重启静态文件服务器' : '启动静态文件服务器'
      )
    } finally {
      isStarting = false
      state.loading = false
    }

    if (isUnmounted) {
      if (res?.running && typeof silentRun === 'function') {
        silentRun({ action: 'stop' }).catch(() => {})
      }
      return
    }

    if (res) {
      state.running = res.running
      state.dir = res.dir || state.dir
      state.port = res.port || portNum
      state.urls = res.urls || []
      state.logs = res.logs || []
      state.reqCount = res.reqCount || 0
      syncActiveConfigFromRes(res)

      if (res.portFallbackFrom) {
        showToast(`端口 ${res.portFallbackFrom} 已被占用，已自动切换至可用端口 ${res.port}`, 'warn')
      } else if (wasRunning) {
        showToast(`服务已重启（端口 ${state.port}）`, 'success')
      }

      if (state.running && isActive.value) {
        startPolling()
      }
    }
  }

  async function stopServer() {
    state.loading = true
    const res = await run({ action: 'stop' }, '已停止服务')
    state.loading = false
    if (res) {
      state.running = res.running
      state.urls = []
      stopPolling()
    }
  }

  watch(isActive, (active) => {
    if (active) {
      fetchStatus(false)
      if (state.running) {
        startPolling()
      }
    } else {
      stopPolling()
    }
  })

  onMounted(async () => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
    await fetchStatus(false)
    if (state.running && isActive.value) {
      startPolling()
    }
  })

  onUnmounted(() => {
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  return {
    state,
    activeConfig,
    hasPendingConfig,
    fetchStatus,
    startServer,
    stopServer,
  }
}
