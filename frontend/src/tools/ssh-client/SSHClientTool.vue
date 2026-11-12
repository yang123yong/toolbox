<!-- SSHClientTool.vue: SSH 远程终端与 SFTP 文件管理主入口页面 -->
<script setup>
import { writeStorage } from '../../utils/storage.js'

import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { EventsOff, EventsOn } from '@wailsjs/runtime/runtime'
import { RunTool } from '@wailsjs/go/main/App'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

import { useSSHHosts } from './composables/useSSHHosts.js'
import { useSSHSessions } from './composables/useSSHSessions.js'
import { useSFTP } from './composables/useSFTP.js'
import { useSSHSnippets } from './composables/useSSHSnippets.js'
import { useSSHSessionLogger } from './composables/useSSHSessionLogger.js'
import { useSSHMonitor } from './composables/useSSHMonitor.js'

import SSHHostSidebar from './components/SSHHostSidebar.vue'
import SSHTabBar from './components/SSHTabBar.vue'
import SSHWorkspacePane from './components/SSHWorkspacePane.vue'
import SSHSnippetParamModal from './components/SSHSnippetParamModal.vue'
import SSHSessionLogModal from './components/SSHSessionLogModal.vue'
import HostEditModal from './components/HostEditModal.vue'
import SFTPFileEditorModal from './components/SFTPFileEditorModal.vue'
import SSHSystemInfoModal from './components/SSHSystemInfoModal.vue'
import SSHHostKeyModal from './components/SSHHostKeyModal.vue'

import './styles/ssh-client.css'
import './styles/monitor.css'

const { showToast } = useToast()
const props = defineProps({tool: {type: Object, required: true}})
const emit = defineEmits(['back', 'open-doc'])

// 1. 主机凭据管理
const {
  hosts,
  selectedHostId,
  searchQuery,
  selectedGroup,
  groups,
  filteredHosts,
  saveHost,
  deleteHost,
  duplicateHost,
  updateLastConnected,
} = useSSHHosts()

// 终端实例引用表：sessionId -> SSHTerminalView component instance
const terminalRefs = new Map()

function setTerminalRef(sessionId, el) {
  if (el) {
    terminalRefs.set(sessionId, el)
  } else {
    terminalRefs.delete(sessionId)
  }
}

// 4. 会话日志录制管理器
const sessionLogger = useSSHSessionLogger({ showToast })

// 终端输出分发回调
function handleTerminalOutput(sessionId, text) {
  const term = terminalRefs.get(sessionId)
  if (term) {
    term.write(text)
  }
  sessionLogger.appendLog(sessionId, text)
}

// 2. SSH 会话管理
const {
  sessions,
  activeSessionId,
  activeSession,
  connectHost,
  sendInput,
  resizeTerminal,
  disconnectSession,
  reconnectSession,
  closeTab,
  toggleSftp,
} = useSSHSessions({
  onTerminalOutput: handleTerminalOutput,
  showToast,
  updateLastConnected,
})

// 3. SFTP 文件管理
const sftp = useSFTP({ showToast })

// 5. 常用指令簿管理
const {
  snippets,
  groups: snippetGroups,
  addSnippet,
  updateSnippet,
  deleteSnippet,
  resetSnippets,
  exportSnippetsJson,
  importSnippetsJson,
} = useSSHSnippets({ showToast })

// 常用指令簿抽屉折叠展开控制 (默认收起不弹出，点击顶部「常用指令」按钮时才按需展开)
const isSnippetDrawerOpen = ref(false)

function toggleSnippetDrawer() {
  isSnippetDrawerOpen.value = !isSnippetDrawerOpen.value
}

// 会话日志弹窗控制
const isLogModalOpen = ref(false)

// 动态参数替换弹窗控制
const paramModalVisible = ref(false)
const paramModalSnippet = ref(null)

function handleOpenParamModal(snippet) {
  paramModalSnippet.value = snippet
  paramModalVisible.value = true
}

// 6. Linux 服务器实时性能监控 (FinalShell 风格)
const monitor = useSSHMonitor({ showToast })

// 监听当前活跃会话与监控面板展开状态，自适应启停轮询
watch(
  [activeSessionId, () => monitor.isDrawerOpen.value, () => activeSession.value?.status],
  ([sessionId, isOpen, status]) => {
    if (isOpen && sessionId && status === 'connected') {
      monitor.startPolling(sessionId)
    } else {
      monitor.stopPolling()
    }
  },
  { immediate: true }
)

// 填入命令行（仅粘贴，不带回车，供用户人工二次确认）
function handlePasteCommand(command) {
  if (!activeSessionId.value) {
    showToast('当前未连接任何 SSH 会话，请先连接主机', 'warn')
    return
  }
  sendInput(activeSessionId.value, command)
  const term = terminalRefs.get(activeSessionId.value)
  term?.focus()
  showToast('已填入命令行，请核对后按回车执行', 'info')
}

// 立即发送并回车执行
function handleRunCommand(command) {
  if (!activeSessionId.value) {
    showToast('当前未连接任何 SSH 会话，请先连接主机', 'warn')
    return
  }
  sendInput(activeSessionId.value, command + '\n')
  const term = terminalRefs.get(activeSessionId.value)
  term?.focus()
  showToast('指令已发送执行', 'success')
}

// 活跃连接中的主机 ID 集合（供左侧列表高亮显示在线指示绿灯）
const connectedHostIds = computed(() => {
  return new Set(
    sessions.value
      .filter((s) => s.status === 'connected')
      .map((s) => s.hostId)
  )
})

// 侧边栏拖拽调宽管理器（默认 280px，支持 220px ~ 480px 拖动自适应）
const sidebarWidth = ref(Number(localStorage.getItem('toolbox.ssh.sidebar_width')) || 280)
const isResizing = ref(false)

// 侧边栏向左折叠/展开管理器（本地持久化记忆）
const isSidebarCollapsed = ref(localStorage.getItem('toolbox.ssh.sidebar_collapsed') === 'true')

function toggleSidebarCollapse() {
  isSidebarCollapsed.value = !isSidebarCollapsed.value
  try {
    writeStorage('ssh-client', 'toolbox.ssh.sidebar_collapsed', String(isSidebarCollapsed.value))
  } catch {}
}

function startResizeSidebar(e) {
  e.preventDefault()
  isResizing.value = true
  const startX = e.clientX
  const startWidth = sidebarWidth.value

  function onMouseMove(moveEvent) {
    const delta = moveEvent.clientX - startX
    const newWidth = Math.max(220, Math.min(480, startWidth + delta))
    sidebarWidth.value = newWidth
  }

  function onMouseUp() {
    isResizing.value = false
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
    try {
      writeStorage('ssh-client', 'toolbox.ssh.sidebar_width', String(sidebarWidth.value))
    } catch {}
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
  try { saved = await saveHost(hostData) } catch { return } finally { savingHost = false }
  hostModalVisible.value = false
  showToast(`主机「${saved.name}」已保存`, 'success')
}

const deleteHostTarget = ref(null)

function handleDeleteHost(id) {
  const target = hosts.value.find((h) => h.id === id)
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
  } catch {
    // 错误在 composable 中已 toast
  }
}

async function handleConnect(host) {
  if (!host) return
  try {
    selectedHostId.value = host.id
    const realSessionId = await connectHost(host)
    if (realSessionId) {
      activeSessionId.value = realSessionId
    }
    nextTick(() => {
      const term = terminalRefs.get(activeSessionId.value)
      term?.focus()
      term?.fit()
    })
  } catch (e) {
    // 错误在 composable 中已 toast
  }
}

// 主机公钥指纹首次连接信任确认模态框
const hostKeyConfirmRequest = ref(null)

onMounted(() => {
  EventsOn('ssh:confirm_host_key', (data) => {
    hostKeyConfirmRequest.value = data
  })
})

onUnmounted(() => {
  EventsOff('ssh:confirm_host_key')
})

async function handleConfirmHostKey(trust) {
  const req = hostKeyConfirmRequest.value
  hostKeyConfirmRequest.value = null
  if (!req?.requestId) return
  try {
    await RunTool(
      'ssh-client',
      JSON.stringify({
        action: 'confirm_host_key',
        requestId: req.requestId,
        trust: Boolean(trust),
      })
    )
  } catch (err) {
    console.error('响应主机指纹确认失败:', err)
  }
}

function handleClearTerminal(sessionId) {
  const term = terminalRefs.get(sessionId)
  term?.clear()
}

// 标签页切换回调：激活对应终端并同步高亮左侧对应主机
function handleSelectTab(sessionId) {
  activeSessionId.value = sessionId
  const matchSession = sessions.value.find((s) => s.id === sessionId)
  if (matchSession?.hostId) {
    selectedHostId.value = matchSession.hostId
  }
  nextTick(() => {
    const term = terminalRefs.get(sessionId)
    term?.focus()
    term?.fit()
  })
}

// 当在侧边栏点击选择主机时：选中高亮该主机项
function handleSelectHost(hostId) {
  selectedHostId.value = hostId
}

// 深度监听当前激活会话变化（如新建连接、关闭标签页后自动切换等），双向保障左侧主机选中高亮状态同顶栏标签页保持 100% 同步
watch(
  () => activeSession.value?.hostId,
  (newHostId) => {
    if (newHostId) {
      selectedHostId.value = newHostId
    }
  },
  { immediate: true }
)
</script>

<template>
  <ToolLayout
    :tool="props.tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    title="SSH 终端与 SFTP"
    subtitle="远程 Linux 服务器管理利器：全功能交互式终端、多会话并发、SFTP 远程文件浏览、快速上传下载与就地文本编辑"
    doc-path="docs/SSH终端与SFTP工具使用说明.md"
  >
    <div class="ssh-client-layout">
      <!-- 1. 左侧主机侧边栏 (Termius/Xshell 树状紧凑列表) -->
      <SSHHostSidebar
        :class="{
          'is-collapsed': isSidebarCollapsed,
          'is-resizing': isResizing,
        }"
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

      <!-- 可拖拽分割条：仅展开状态下显示，支持按住左右拖拽调整宽度，双击快速恢复 280px 默认 -->
      <div
        v-if="!isSidebarCollapsed"
        class="sidebar-drag-handle"
        title="按住左右拖拽调整侧边栏宽度，双击恢复默认"
        @mousedown="startResizeSidebar"
        @dblclick="sidebarWidth = 280"
      ></div>

      <!-- 2. 右侧主工作区 -->
      <div class="ssh-main-area">
        <!-- 侧边栏折叠时常驻左侧边缘的微型触发条（鼠标悬浮或点击快速展开） -->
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
          <!-- 侧边栏折叠时在空会话占位中醒目提示并提供快捷展开按钮 -->
          <div v-if="isSidebarCollapsed" class="empty-sidebar-collapsed-banner">
            <span>主机列表当前已向左折叠收起</span>
            <button class="empty-unfold-btn" type="button" @click="toggleSidebarCollapse">
              <IconBase name="chevron" :size="11" />
              <span>展开主机列表</span>
            </button>
          </div>

          <div class="empty-placeholder-icon">
            <IconBase name="terminal" :size="32" />
          </div>
          <h3 class="empty-placeholder-title">尚未连接任何 SSH 会话</h3>
          <p class="empty-placeholder-desc">
            从左侧主机列表双击选择主机发起连接，或点击下方按钮添加并连接新的远程 Linux 服务器。
          </p>
          <button class="empty-connect-btn" type="button" @click="openAddHostModal">
            <IconBase name="plus" :size="14" />
            <span>添加远程主机</span>
          </button>
        </div>

        <!-- 活动会话工作区 (支持终端、SFTP、指令簿与实时监控多面板协同) -->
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

    <!-- 动态参数替换弹窗 -->
    <SSHSnippetParamModal
      :visible="paramModalVisible"
      :snippet="paramModalSnippet"
      @close="paramModalVisible = false"
      @paste="handlePasteCommand"
      @run="handleRunCommand"
    />

    <!-- 会话日志管理弹窗 -->
    <SSHSessionLogModal
      :visible="isLogModalOpen"
      :session="activeSession"
      :logger="sessionLogger"
      @close="isLogModalOpen = false"
    />

    <!-- 主机配置编辑模态框 -->
    <HostEditModal
      :visible="hostModalVisible"
      :host="editingHost"
      :existing-groups="groups"
      @close="hostModalVisible = false"
      @save="handleSaveHost"
    />

    <!-- SFTP 远程文件在线编辑模态框 -->
    <SFTPFileEditorModal
      :modal="sftp.editorModal"
      @close="sftp.editorModal.visible = false"
      @save="sftp.saveFileEditor"
    />

    <!-- 服务器硬件与系统规格详情模态框 -->
    <SSHSystemInfoModal
      :visible="monitor.isSysInfoModalOpen.value"
      :monitor-data="monitor.monitorData.value"
      @close="monitor.isSysInfoModalOpen.value = false"
    />

    <!-- 删除主机确认模态框 (UI 原生卡片风格，替代浏览器默认 window.confirm) -->
    <div
      v-if="deleteHostTarget"
      class="ssh-modal-backdrop"
      @click.self="deleteHostTarget = null"
    >
      <div class="ssh-mini-modal delete-confirm-modal" @click.stop>
        <div class="confirm-modal-header">
          <div class="confirm-modal-icon danger">
            <IconBase name="trash" :size="16" />
          </div>
          <h4 class="mini-modal-title">删除主机确认</h4>
        </div>
        <p class="confirm-modal-desc">
          确定要彻底删除主机
          <span class="delete-target-name">「{{ deleteHostTarget.name }}」</span>吗？<br />
          <span class="confirm-warning">此操作将移除该主机的全部保存配置，不可撤销。</span>
        </p>
        <div class="mini-modal-footer">
          <button
            class="ssh-btn cancel-btn"
            type="button"
            @click="deleteHostTarget = null"
          >
            取消
          </button>
          <button
            class="ssh-btn danger-btn"
            type="button"
            @click="confirmDeleteHost"
          >
            确认删除
          </button>
        </div>
      </div>
    </div>

    <!-- SSH 主机公钥指纹首次连接确认模态框 (UI 原生卡片风格，替代 Win32 默认弹窗) -->
    <SSHHostKeyModal
      :visible="!!hostKeyConfirmRequest"
      :request="hostKeyConfirmRequest"
      @confirm="handleConfirmHostKey"
      @close="handleConfirmHostKey(false)"
    />
  </ToolLayout>
</template>
