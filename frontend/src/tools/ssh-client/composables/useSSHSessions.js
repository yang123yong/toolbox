// useSSHSessions.js: 管理多会话并发连接、终端输入输出与 Wails 事件绑定
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {useToolFeedback, errorMessage, recordToolError} from '../../../composables/toolFeedback.js'
import { RunTool } from '@wailsjs/go/main/App'
import { EventsOff, EventsOn } from '@wailsjs/runtime/runtime'

export function useSSHSessions({ onTerminalOutput, showToast, updateLastConnected, onSessionClosed, onSessionDisconnected }) {
  const sessions = ref([])
  const activeSessionId = ref('')
  const feedback = useToolFeedback('ssh-client')
  let isUnmounted = false
  watch(sessions, () => {
    const connected = sessions.value.filter(s => s.status === 'connected').length
    const connecting = sessions.value.some(s => s.status === 'connecting')
    feedback.connection = connecting ? 'connecting' : connected ? 'connected' : 'disconnected'
    feedback.connectionText = connecting ? '正在连接…' : connected ? `已连接 ${connected} 个会话` : '未连接'
  }, {deep: true, immediate: true})

  const activeSession = computed(() => {
    return sessions.value.find((s) => s.id === activeSessionId.value) || null
  })

  // 同步当前激活会话的状态到底部状态栏，确保连接成功或切换到正常会话时及时清除历史报错
  function syncActiveFeedback() {
    const cur = activeSession.value
    if (!cur) {
      const isConnecting = sessions.value.some(s => s.status === 'connecting')
      if (!isConnecting) {
        Object.assign(feedback, { status: 'idle', statusText: '就绪', error: '' })
      }
      return
    }
    if (cur.status === 'connected') {
      Object.assign(feedback, { status: 'idle', statusText: '就绪', error: '' })
    } else if (cur.status === 'connecting') {
      Object.assign(feedback, { status: 'running', statusText: `正在连接 ${cur.title}…`, error: '' })
    } else if (cur.status === 'disconnected' && cur.errorMessage) {
      Object.assign(feedback, { status: 'error', statusText: cur.errorMessage, error: cur.errorMessage })
    } else {
      Object.assign(feedback, { status: 'idle', statusText: '就绪', error: '' })
    }
  }

  watch(
    () => [activeSessionId.value, sessions.value.map(s => `${s.id}:${s.status}:${s.errorMessage}`).join('|')],
    () => {
      syncActiveFeedback()
    },
    { immediate: true }
  )

  // 建立新会话
  async function connectHost(hostConfig) {
    // 检查是否已有此主机的已连接会话，若有直接激活或新建
    const tempSessionId = `temp_${Date.now()}`
    const newSession = {
      id: tempSessionId,
      hostId: hostConfig.id,
      title: hostConfig.name || `${hostConfig.username}@${hostConfig.host}`,
      host: hostConfig.host,
      port: hostConfig.port || 22,
      username: hostConfig.username || 'root',
      status: 'connecting', // 'connecting' | 'connected' | 'disconnected'
      sftpOpen: false,
      hostConfig: { ...hostConfig },
      connectedAt: null,
      errorMessage: '',
    }

    sessions.value.push(newSession)
    activeSessionId.value = tempSessionId
    Object.assign(feedback, { status: 'running', statusText: `正在连接 ${newSession.title}…`, error: '' })

    try {
      const payload = {
        action: 'connect',
        host: hostConfig.host,
        port: Number(hostConfig.port) || 22,
        username: hostConfig.username || 'root',
        authType: hostConfig.authType || 'password',
        password: hostConfig.password || '',
        privateKey: hostConfig.privateKey || '',
        passphrase: hostConfig.passphrase || '',
      }

      const res = await RunTool('ssh-client', JSON.stringify(payload))
      let data = res
      if (typeof res === 'string') {
        try {
          data = JSON.parse(res)
        } catch {}
      }
      const realSessionId = data?.sessionId || res?.sessionId
      if (!realSessionId) throw new Error(data?.error || '服务器未返回有效会话，连接未建立')

      if (isUnmounted) {
        RunTool('ssh-client', JSON.stringify({ action: 'close_session', sessionId: realSessionId })).catch(() => {})
        const targetSession = sessions.value.find((s) => s.id === tempSessionId)
        if (targetSession) {
          targetSession.id = realSessionId
          targetSession.status = 'disconnected'
        }
        return realSessionId
      }

      // 同步更新真实 session ID 到响应式状态
      const targetSession = sessions.value.find((s) => s.id === tempSessionId)
      if (targetSession) {
        targetSession.id = realSessionId
        targetSession.status = 'connected'
        targetSession.connectedAt = Date.now()
        targetSession.errorMessage = ''
      }
      newSession.id = realSessionId
      newSession.status = 'connected'
      newSession.connectedAt = Date.now()
      newSession.errorMessage = ''
      activeSessionId.value = realSessionId
      Object.assign(feedback, { status: 'idle', statusText: '就绪', error: '' })

      // 注册 Wails 双向事件监听
      EventsOn(`ssh:output:${realSessionId}`, (base64Chunk) => {
        if (!base64Chunk) return
        try {
          const binaryStr = atob(base64Chunk)
          const bytes = new Uint8Array(binaryStr.length)
          for (let i = 0; i < binaryStr.length; i++) {
            bytes[i] = binaryStr.charCodeAt(i)
          }
          const text = new TextDecoder('utf-8').decode(bytes)
          onTerminalOutput?.(realSessionId, text)
        } catch (e) {
          console.error('解码终端输出失败:', e)
        }
      })

      EventsOn(`ssh:close:${realSessionId}`, () => {
        const session = sessions.value.find(s => s.id === realSessionId)
        if (session) session.status = 'disconnected'
        EventsOff(`ssh:output:${realSessionId}`)
        EventsOff(`ssh:close:${realSessionId}`)
        showToast?.(`主机 ${newSession.title} 连接已断开`, 'warn')
      })

      updateLastConnected?.(hostConfig.id)
      showToast?.(`已成功连接至 ${newSession.title}`, 'success')
      return realSessionId
    } catch (err) {
      const failed = sessions.value.find(s => s.id === tempSessionId) || newSession
      failed.status = 'disconnected'
      failed.errorMessage = errorMessage(err)
      Object.assign(feedback, {status: 'error', statusText: failed.errorMessage, error: failed.errorMessage})
      recordToolError('ssh-client', 'connect', err)
      newSession.errorMessage = failed.errorMessage
      showToast?.(`连接失败: ${newSession.errorMessage}`, 'error')
      throw err
    }
  }

  // 发送击键与输入到后端终端
  async function sendInput(sessionId, text) {
    if (!sessionId || !text) return
    const sess = sessions.value.find((s) => s.id === sessionId)
    if (sess && sess.status !== 'connected') return
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'write_input',
          sessionId,
          input: text,
        })
      )
    } catch (err) {
      showToast?.(`发送终端输入失败: ${errorMessage(err)}`, 'error')
    }
  }

  // 动态同步调整终端视口尺寸
  async function resizeTerminal(sessionId, cols, rows) {
    if (!sessionId || cols <= 0 || rows <= 0) return
    const sess = sessions.value.find((s) => s.id === sessionId)
    if (!sess || sess.status !== 'connected') return
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'resize_pty',
          sessionId,
          cols,
          rows,
        })
      )
    } catch (err) {
      // 忽略调窗静默错误
    }
  }

  // 主动断开当前会话
  async function disconnectSession(sessionId) {
    const sess = sessions.value.find((s) => s.id === sessionId)
    if (!sess) return

    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'close_session',
          sessionId,
        })
      )
    } catch (e) {
      // 忽略关闭异常
    } finally {
      sess.status = 'disconnected'
      EventsOff(`ssh:output:${sessionId}`)
      EventsOff(`ssh:close:${sessionId}`)
      onSessionDisconnected?.(sessionId)
    }
  }

  // 重新连接会话
  async function reconnectSession(sessionId) {
    const sess = sessions.value.find((s) => s.id === sessionId)
    if (!sess) return

    await disconnectSession(sessionId)
    closeTab(sessionId)
    return connectHost(sess.hostConfig)
  }

  // 关闭会话标签页
  async function closeTab(sessionId) {
    const idx = sessions.value.findIndex((s) => s.id === sessionId)
    if (idx === -1) return

    await disconnectSession(sessionId)
    sessions.value.splice(idx, 1)
    onSessionClosed?.(sessionId)

    if (activeSessionId.value === sessionId) {
      if (sessions.value.length > 0) {
        activeSessionId.value = sessions.value[Math.max(0, idx - 1)].id
      } else {
        activeSessionId.value = ''
      }
    }
  }

  // 切换 SFTP 面板显示
  function toggleSftp(sessionId) {
    const target = (sessionId && sessions.value.find((s) => s.id === sessionId)) || activeSession.value
    if (target) {
      target.sftpOpen = !target.sftpOpen
    }
  }

  function cleanupOnClose() {
    isUnmounted = true
    sessions.value.forEach((sess) => {
      if (sess.id && !String(sess.id).startsWith('temp_')) {
        disconnectSession(sess.id)
      } else {
        sess.status = 'disconnected'
      }
    })
  }

  onMounted(() => {
    if (typeof window !== 'undefined') {
      window.addEventListener('beforeunload', cleanupOnClose)
    }
  })

  onUnmounted(() => {
    if (typeof window !== 'undefined') {
      window.removeEventListener('beforeunload', cleanupOnClose)
    }
    cleanupOnClose()
  })

  return {
    sessions,
    activeSessionId,
    activeSession,
    feedback,
    connectHost,
    sendInput,
    resizeTerminal,
    disconnectSession,
    reconnectSession,
    closeTab,
    toggleSftp,
  }
}
