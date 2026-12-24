<!-- SSHClientTool.vue: SSH 远程终端与 SFTP 文件管理主入口页面 -->
<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useToast } from '@/composables/useToast.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'

import { useSSHHosts } from './composables/useSSHHosts.js'
import { useSSHSessions } from './composables/useSSHSessions.js'
import { useSFTP } from './composables/useSFTP.js'
import { useSSHSnippets } from './composables/useSSHSnippets.js'
import { useSSHSessionLogger } from './composables/useSSHSessionLogger.js'
import { useSSHMonitor } from './composables/useSSHMonitor.js'
import { useSSHController } from './composables/useSSHController.js'

import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import SSHHostSidebar from './components/SSHHostSidebar.vue'
import SSHTabBar from './components/SSHTabBar.vue'
import SSHWorkspacePane from './components/SSHWorkspacePane.vue'
import SSHSnippetParamModal from './components/SSHSnippetParamModal.vue'
import SSHSessionLogModal from './components/SSHSessionLogModal.vue'
import HostEditModal from './components/HostEditModal.vue'
import SFTPFileEditorModal from './components/SFTPFileEditorModal.vue'
import SSHSystemInfoModal from './components/SSHSystemInfoModal.vue'
import SSHHostKeyModal from './components/SSHHostKeyModal.vue'
import SSHDeleteConfirmModal from './components/SSHDeleteConfirmModal.vue'

import './styles/ssh-client.css'
import './styles/monitor.css'

const { showToast } = useToast()
const props = defineProps({ tool: { type: Object, required: true } })
const emit = defineEmits(['back', 'open-doc'])
const activeTabId = inject('activeTabId', ref(''))
const isActive = computed(() => !activeTabId.value || activeTabId.value === (props.tool?.id || 'ssh-client'))

// 主机凭据管理
const { hosts, selectedHostId, searchQuery, selectedGroup, groups, filteredHosts, saveHost, deleteHost, duplicateHost, updateLastConnected } = useSSHHosts()

// 会话日志与共享终端引用表
const sessionLogger = useSSHSessionLogger({ showToast })
const terminalRefs = new Map()

// SSH 会话管理
const { sessions, activeSessionId, activeSession, feedback, connectHost, sendInput, resizeTerminal, disconnectSession, reconnectSession, closeTab, toggleSftp } = useSSHSessions({
  onTerminalOutput: (sessionId, text) => {
    terminalRefs.get(sessionId)?.write?.(text)
    sessionLogger.appendLog(sessionId, text)
  },
  onSessionDisconnected: (sessionId) => {
    if (sessionLogger.getSessionRecord(sessionId)?.isRecording) {
      sessionLogger.stopRecording(sessionId)
    }
  },
  onSessionClosed: (sessionId) => sessionLogger.removeSession(sessionId),
  showToast,
  updateLastConnected,
})

// 存在已连接或连接中的 SSH 会话时保留实例，避免冷标签卸载触发会话断开
useTabDiscardGuard(props.tool?.id || 'ssh-client', () =>
  sessions.value.some((sess) => sess.status === 'connected' || sess.status === 'connecting')
)

// UI 控制器（解构到顶层，确保 Vue 模板自动解包 ref）
const {
  setTerminalRef,
  sidebarWidth,
  isResizing,
  isSidebarCollapsed,
  toggleSidebarCollapse,
  startResizeSidebar,
  resetSidebarWidth,
  hostModalVisible,
  editingHost,
  openAddHostModal,
  openEditHostModal,
  handleSaveHost,
  deleteHostTarget,
  handleDeleteHost,
  confirmDeleteHost,
  handleConnect,
  handlePasteCommand,
  handleRunCommand,
  handleClearTerminal,
  handleSelectTab,
  handleSelectHost,
  hostKeyConfirmRequest,
  handleConfirmHostKey,
} = useSSHController({
  sessions,
  activeSessionId,
  activeSession,
  sendInput,
  connectHost,
  selectedHostId,
  saveHost,
  deleteHost,
  hosts,
  showToast,
  terminalRefs,
})

const sftp = useSFTP({ showToast })
const { snippets, groups: snippetGroups, addSnippet, updateSnippet, deleteSnippet, resetSnippets, exportSnippetsJson, importSnippetsJson } = useSSHSnippets({ showToast })

// 抽屉与弹窗状态控制
const isSnippetDrawerOpen = ref(false)
function toggleSnippetDrawer() { isSnippetDrawerOpen.value = !isSnippetDrawerOpen.value }
const isLogModalOpen = ref(false)
const paramModalVisible = ref(false)
const paramModalSnippet = ref(null)
function handleOpenParamModal(snippet) { paramModalSnippet.value = snippet; paramModalVisible.value = true }

// 实时监控与联动
const monitor = useSSHMonitor({ showToast })
watch([isActive, activeSessionId, () => monitor.isDrawerOpen.value, () => activeSession.value?.status], ([active, sessionId, isOpen, status]) => {
  if (active && isOpen && sessionId && status === 'connected') monitor.startPolling(sessionId)
  else monitor.stopPolling()
}, { immediate: true })

const connectedHostIds = computed(() => new Set(sessions.value.filter(s => s.status === 'connected').map(s => s.hostId)))
watch(() => activeSession.value?.hostId, newHostId => { if (newHostId) selectedHostId.value = newHostId }, { immediate: true })
</script>

<template>
  <ToolLayout
    :tool="props.tool"
    :status="feedback.statusText"
    :status-level="feedback.status"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    title="SSH 终端与 SFTP"
    subtitle="远程 Linux 服务器管理利器：全功能交互式终端、多会话并发、SFTP 远程文件浏览、快速上传下载与就地文本编辑"
    doc-path="docs/SSH终端与SFTP工具使用说明.md"
  >
    <div class="ssh-client-layout">
      <!-- 1. 左侧主机侧边栏 -->
      <SSHHostSidebar
        :class="{ 'is-collapsed': isSidebarCollapsed, 'is-resizing': isResizing }"
        :style="isSidebarCollapsed ? { width: '0px', minWidth: '0px', maxWidth: '0px' } : { width: `${sidebarWidth}px`, minWidth: `${sidebarWidth}px`, maxWidth: `${sidebarWidth}px` }"
        :is-collapsed="isSidebarCollapsed"
        :hosts="filteredHosts"
        :groups="groups"
        :selected-group="selectedGroup"
        :search-query="searchQuery"
        :active-host-id="activeSession?.hostId || ''"
        :selected-host-id="selectedHostId"
        :connected-host-ids="connectedHostIds"
        @update:selected-group="selectedGroup = $event"
        @update:search-query="searchQuery = $event"
        @select-host="handleSelectHost"
        @connect="handleConnect"
        @edit="openEditHostModal"
        @delete="handleDeleteHost"
        @duplicate="duplicateHost"
        @add-new="openAddHostModal"
        @toggle-collapse="toggleSidebarCollapse"
      />

      <!-- 可拖拽分割条 -->
      <div
        v-if="!isSidebarCollapsed"
        class="sidebar-drag-handle"
        title="按住左右拖拽调整侧边栏宽度，双击恢复默认"
        @mousedown="startResizeSidebar"
        @dblclick="resetSidebarWidth"
      ></div>

      <!-- 2. 右侧主工作区 -->
      <div class="ssh-main-area">
        <button
          v-if="isSidebarCollapsed"
          class="sidebar-edge-unfold-btn"
          type="button"
          title="点击展开主机列表"
          @click="toggleSidebarCollapse"
        >
          <IconBase name="chevron" :size="12" />
        </button>

        <!-- 顶部会话标签栏 -->
        <SSHTabBar
          v-if="sessions.length > 0"
          :sessions="sessions"
          :active-session-id="activeSessionId"
          :active-session="activeSession"
          :is-sidebar-collapsed="isSidebarCollapsed"
          :is-snippet-open="isSnippetDrawerOpen"
          :is-monitor-open="monitor.isDrawerOpen.value"
          :is-recording="sessionLogger.getSessionRecord(activeSessionId)?.isRecording"
          :recording-duration="sessionLogger.formatDuration(sessionLogger.getSessionRecord(activeSessionId)?.durationSeconds || 0)"
          @toggle-sidebar="toggleSidebarCollapse"
          @select-tab="handleSelectTab"
          @close-tab="closeTab"
          @toggle-sftp="toggleSftp"
          @toggle-snippets="toggleSnippetDrawer"
          @toggle-monitor="monitor.toggleDrawer"
          @open-log-modal="isLogModalOpen = true"
          @reconnect="reconnectSession"
          @disconnect="disconnectSession"
          @clear-terminal="handleClearTerminal"
        />

        <!-- 无会话时的占位界面 -->
        <div v-if="sessions.length === 0" class="empty-session-placeholder">
          <div v-if="isSidebarCollapsed" class="empty-sidebar-collapsed-banner">
            <span>主机列表当前已向左折叠收起</span>
            <button class="empty-unfold-btn" type="button" @click="toggleSidebarCollapse">
              <IconBase name="chevron" :size="11" />
              <span>展开主机列表</span>
            </button>
          </div>
          <div class="empty-placeholder-icon"><IconBase name="terminal" :size="32" /></div>
          <h3 class="empty-placeholder-title">尚未连接任何 SSH 会话</h3>
          <p class="empty-placeholder-desc">从左侧主机列表双击选择主机发起连接，或点击下方按钮添加并连接新的远程 Linux 服务器。</p>
          <button class="empty-connect-btn" type="button" @click="openAddHostModal">
            <IconBase name="plus" :size="14" />
            <span>添加远程主机</span>
          </button>
        </div>

        <!-- 活动会话工作区 -->
        <template v-else>
          <SSHWorkspacePane
            v-for="s in sessions"
            :key="s.id"
            v-show="activeSessionId === s.id"
            :session="s"
            :sftp="sftp"
            :snippets="snippets"
            :snippet-groups="snippetGroups"
            :is-snippet-drawer-open="isSnippetDrawerOpen"
            :monitor="monitor"
            @set-terminal-ref="setTerminalRef(s.id, $event)"
            @send-input="sendInput(s.id, $event)"
            @resize-terminal="resizeTerminal(s.id, $event.cols, $event.rows)"
            @close-sftp="s.sftpOpen = false"
            @close-snippets="isSnippetDrawerOpen = false"
            @paste-command="handlePasteCommand"
            @run-command="handleRunCommand"
            @open-param-modal="handleOpenParamModal"
            @add-snippet="addSnippet"
            @edit-snippet="updateSnippet"
            @delete-snippet="deleteSnippet"
            @reset-snippets="resetSnippets"
            @export-snippets="exportSnippetsJson"
            @import-snippets="importSnippetsJson"
            @close-monitor="monitor.isDrawerOpen.value = false"
            @open-sysinfo="monitor.isSysInfoModalOpen.value = true"
          />
        </template>
      </div>
    </div>

    <!-- 弹窗组件群 -->
    <SSHSnippetParamModal :visible="paramModalVisible" :snippet="paramModalSnippet" @close="paramModalVisible = false" @paste="handlePasteCommand" @run="handleRunCommand" />
    <SSHSessionLogModal :visible="isLogModalOpen" :session="activeSession" :logger="sessionLogger" @close="isLogModalOpen = false" />
    <HostEditModal :visible="hostModalVisible" :host="editingHost" :existing-groups="groups" @close="hostModalVisible = false" @save="handleSaveHost" />
    <SFTPFileEditorModal
      :modal="sftp.editorModal"
      @close="sftp.editorModal.visible = false"
      @save="sftp.saveFileEditor"
      @download="sftp.downloadEditorFile"
    />
    <SSHSystemInfoModal :visible="monitor.isSysInfoModalOpen.value" :monitor-data="monitor.monitorData.value" @close="monitor.isSysInfoModalOpen.value = false" />
    <SSHDeleteConfirmModal :target="deleteHostTarget" @cancel="deleteHostTarget = null" @confirm="confirmDeleteHost" />
    <SSHHostKeyModal :visible="!!hostKeyConfirmRequest" :request="hostKeyConfirmRequest" @confirm="handleConfirmHostKey" @close="handleConfirmHostKey(false)" />
  </ToolLayout>
</template>
