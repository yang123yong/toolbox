// useStaticServerState.js: 静态文件服务器核心状态管理、轮询监听与启停控制
import { onMounted, onUnmounted, reactive, watch } from 'vue'

export function useStaticServerState({ run, silentRun, isActive, onNewLogs }) {
  const state = reactive({
    running: false,
    dir: '',
    port: 8080,
    enableCors: true,
    enableDirList: true,
    enableSpa: false,
    urls: [],
    reqCount: 0,
    logs: [],
    loading: false,
    autoScroll: true,
  })

  let pollTimer = null

  function startPolling() {
    if (pollTimer) return
    pollTimer = setInterval(() => {
      if (state.running && isActive.value) {
        fetchStatus()
      } else if (!state.running) {
        stopPolling()
      }
    }, 1000)
  }

  function stopPolling() {
    if (pollTimer) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  async function fetchStatus() {
    const res = await silentRun({ action: 'status' })
    if (res) {
      state.running = res.running
      if (state.running || !state.dir) {
        state.dir = res.dir
      }
      state.port = res.port
      state.enableCors = res.enableCors
      state.enableDirList = res.enableDirList
      state.enableSpa = res.enableSpa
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
  }

  async function startServer() {
    state.loading = true
    const res = await run(
      {
        action: 'start',
        dir: state.dir,
        port: state.port,
        enableCors: state.enableCors,
        enableDirList: state.enableDirList,
        enableSpa: state.enableSpa,
      },
      '启动静态文件服务器'
    )
    state.loading = false
    if (res) {
      state.running = res.running
      state.urls = res.urls || []
      state.logs = res.logs || []
      state.reqCount = res.reqCount || 0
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
      fetchStatus()
      if (state.running) {
        startPolling()
      }
    } else {
      stopPolling()
    }
  })

  onMounted(async () => {
    await fetchStatus()
    if (state.running && isActive.value) {
      startPolling()
    }
  })

  onUnmounted(() => {
    stopPolling()
  })

  return {
    state,
    fetchStatus,
    startServer,
    stopServer,
  }
}
