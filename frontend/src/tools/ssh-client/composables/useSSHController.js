// composables/useSSHController.js: SSH 客户端 UI 控制器（侧边栏、主机管理、终端引用、指令分发、主机密钥确认）
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { EventsOff, EventsOn } from '@wailsjs/runtime/runtime'
import { RunTool } from '@wailsjs/go/main/App'
import { loadSshClientPrefs, saveSshClientPrefs } from '../utils/sshClientPrefs.js'

export function useSSHController({ sessions, activeSessionId, activeSession, sendInput, connectHost, selectedHostId, saveHost, deleteHost, hosts, showToast, terminalRefs }) {
  const prefs = loadSshClientPrefs()

  // 终端实例引用表（接受外部共享 Map，避免初始化顺序问题）
  function setTerminalRef(sessionId, el) {
    if (el) terminalRefs.set(sessionId, el)
    else terminalRefs.delete(sessionId)
  }

  // 侧边栏拖拽调宽（默认 280px，220px ~ 480px）
  const sidebarWidth = ref(prefs.sidebarWidth)
  const isResizing = ref(false)
  const isSidebarCollapsed = ref(prefs.sidebarCollapsed)

  watch(isSidebarCollapsed, (collapsed) => {
    saveSshClientPrefs({ sidebarCollapsed: collapsed })
  })

  function toggleSidebarCollapse() {
    isSidebarCollapsed.value = !isSidebarCollapsed.value
  }

  function resetSidebarWidth() {
    sidebarWidth.value = 280
    saveSshClientPrefs({ sidebarWidth: 280 })
  }

  function startResizeSidebar(e) {
    e.preventDefault()
    isResizing.value = true
    const startX = e.clientX
    const startWidth = sidebarWidth.value
    function onMouseMove(ev) {
      sidebarWidth.value = Math.max(220, Math.min(480, startWidth + ev.clientX - startX))
    }
    function onMouseUp() {
      isResizing.value = false
      window.removeEventListener('mousemove', onMouseMove)
      window.removeEventListener('mouseup', onMouseUp)
      saveSshClientPrefs({ sidebarWidth: sidebarWidth.value })
    }
    window.addEventListener('mousemove', onMouseMove)
    window.addEventListener('mouseup', onMouseUp)
  }

  // 主机编辑模态框
  const hostModalVisible = ref(false)
  const editingHost = ref(null)
  function openAddHostModal(presetGroup) {
    editingHost.value = typeof presetGroup === 'string' ? { group: presetGroup } : null
    hostModalVisible.value = true
  }
  function openEditHostModal(host) {
    editingHost.value = host
    hostModalVisible.value = true
  }
  let savingHost = false
  async function handleSaveHost(hostData) {
    if (savingHost) return
    savingHost = true
    let saved
    try {
      saved = await saveHost(hostData)
    } catch (err) {
      showToast?.(`保存主机失败: ${err?.message || err}`, 'error')
      return
    } finally {
      savingHost = false
    }
    hostModalVisible.value = false
    showToast(`主机「${saved.name}」已保存`, 'success')
  }

  // 删除主机确认
  const deleteHostTarget = ref(null)
  function handleDeleteHost(id) {
    const target = hosts.value.find(h => h.id === id)
    if (!target) return
    deleteHostTarget.value = target
  }
  async function confirmDeleteHost() {
    if (!deleteHostTarget.value) return
    const targetId = deleteHostTarget.value.id
    deleteHostTarget.value = null
    try {
      await deleteHost(targetId)
      showToast('主机已删除', 'info')
    } catch (err) {
      showToast?.(`删除主机失败: ${err?.message || err}`, 'error')
    }
  }

  // 主机连接
  async function handleConnect(host) {
    if (!host) return
    try {
      selectedHostId.value = host.id
      const realSessionId = await connectHost(host)
      if (realSessionId) activeSessionId.value = realSessionId
      nextTick(() => { const t = terminalRefs.get(activeSessionId.value); t?.focus(); t?.fit() })
    } catch {}
  }

  // 命令分发
  function handlePasteCommand(command) {
    if (!activeSessionId.value) { showToast('当前未连接任何 SSH 会话，请先连接主机', 'warn'); return }
    sendInput(activeSessionId.value, command)
    terminalRefs.get(activeSessionId.value)?.focus()
    showToast('已填入命令行，请核对后按回车执行', 'info')
  }
  function handleRunCommand(command) {
    if (!activeSessionId.value) { showToast('当前未连接任何 SSH 会话，请先连接主机', 'warn'); return }
    sendInput(activeSessionId.value, command + '\n')
    terminalRefs.get(activeSessionId.value)?.focus()
    showToast('指令已发送执行', 'success')
  }
  function handleClearTerminal(sessionId) {
    terminalRefs.get(sessionId)?.clear()
  }

  // 标签切换与主机选中同步
  function handleSelectTab(sessionId) {
    activeSessionId.value = sessionId
    const matchSession = sessions.value.find(s => s.id === sessionId)
    if (matchSession?.hostId) selectedHostId.value = matchSession.hostId
    nextTick(() => { const t = terminalRefs.get(sessionId); t?.focus(); t?.fit() })
  }
  function handleSelectHost(hostId) {
    selectedHostId.value = hostId
  }

  // 主机公钥指纹确认
  const hostKeyConfirmRequest = ref(null)
  onMounted(() => {
    EventsOff('ssh:confirm_host_key')
    EventsOn('ssh:confirm_host_key', data => { hostKeyConfirmRequest.value = data })
  })
  onUnmounted(() => {
    EventsOff('ssh:confirm_host_key')
    if (hostKeyConfirmRequest.value?.requestId) {
      handleConfirmHostKey(false)
    }
  })
  async function handleConfirmHostKey(trust) {
    const req = hostKeyConfirmRequest.value
    hostKeyConfirmRequest.value = null
    if (!req?.requestId) return
    try {
      await RunTool('ssh-client', JSON.stringify({ action: 'confirm_host_key', requestId: req.requestId, trust: Boolean(trust) }))
    } catch (err) {
      showToast?.(`主机指纹确认失败: ${err?.message || err}`, 'error')
    }
  }

  return {
    setTerminalRef,
    sidebarWidth, isResizing, isSidebarCollapsed, toggleSidebarCollapse, startResizeSidebar, resetSidebarWidth,
    hostModalVisible, editingHost, openAddHostModal, openEditHostModal, handleSaveHost,
    deleteHostTarget, handleDeleteHost, confirmDeleteHost,
    handleConnect, handlePasteCommand, handleRunCommand, handleClearTerminal,
    handleSelectTab, handleSelectHost,
    hostKeyConfirmRequest, handleConfirmHostKey,
  }
}
