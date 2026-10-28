<!-- SSHClientTool.vue: SSH 远程终端与 SFTP 文件管理主入口页面 -->
<script setup>
import { nextTick, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

import { useSSHHosts } from './composables/useSSHHosts.js'
import { useSSHSessions } from './composables/useSSHSessions.js'
import { useSFTP } from './composables/useSFTP.js'

import SSHHostSidebar from './components/SSHHostSidebar.vue'
import SSHTabBar from './components/SSHTabBar.vue'
import SSHTerminalView from './components/SSHTerminalView.vue'
import SFTPDrawer from './components/SFTPDrawer.vue'
import HostEditModal from './components/HostEditModal.vue'
import SFTPFileEditorModal from './components/SFTPFileEditorModal.vue'

import './styles/ssh-client.css'

const { showToast } = useToast()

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

// 终端输出分发回调
function handleTerminalOutput(sessionId, text) {
  const term = terminalRefs.get(sessionId)
  if (term) {
    term.write(text)
  }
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

// 主机编辑模态框
const hostModalVisible = ref(false)
const editingHost = ref(null)

function openAddHostModal() {
  editingHost.value = null
  hostModalVisible.value = true
}

function openEditHostModal(host) {
  editingHost.value = host
  hostModalVisible.value = true
}

function handleSaveHost(hostData) {
  const saved = saveHost(hostData)
  showToast(`主机「${saved.name}」已保存`, 'success')
}

function handleDeleteHost(id) {
  const target = hosts.value.find((h) => h.id === id)
  if (!target) return
  if (confirm(`确定要删除主机「${target.name}」吗？`)) {
    deleteHost(id)
    showToast('主机已删除', 'info')
  }
}

async function handleConnect(host) {
  try {
    await connectHost(host)
    nextTick(() => {
      const term = terminalRefs.get(activeSessionId.value)
      term?.focus()
      term?.fit()
    })
  } catch (e) {
    // 错误在 composable 中已 toast
  }
}

function handleClearTerminal(sessionId) {
  const term = terminalRefs.get(sessionId)
  term?.clear()
}

function handleSelectTab(sessionId) {
  activeSessionId.value = sessionId
  nextTick(() => {
    const term = terminalRefs.get(sessionId)
    term?.focus()
    term?.fit()
  })
}
</script>

<template>
  <ToolLayout
    title="SSH 终端与 SFTP"
    subtitle="远程 Linux 服务器管理利器：全功能交互式终端、多会话并发、SFTP 远程文件浏览、快速上传下载与就地文本编辑"
    doc-path="docs/SSH终端与SFTP工具使用说明.md"
  >
    <div class="ssh-client-layout">
      <!-- 1. 左侧主机侧边栏 -->
      <SSHHostSidebar
        :hosts="filteredHosts"
        :groups="groups"
        :selected-group="selectedGroup"
        :search-query="searchQuery"
        :selected-host-id="selectedHostId"
        @update:selected-group="selectedGroup = $event"
        @update:search-query="searchQuery = $event"
        @connect="handleConnect"
        @edit="openEditHostModal"
        @delete="handleDeleteHost"
        @duplicate="duplicateHost"
        @add-new="openAddHostModal"
      />

      <!-- 2. 右侧主工作区 -->
      <div class="ssh-main-area">
        <!-- 顶部会话标签栏 -->
        <SSHTabBar
          v-if="sessions.length > 0"
          :sessions="sessions"
          :active-session-id="activeSessionId"
          :active-session="activeSession"
          @select-tab="handleSelectTab"
          @close-tab="closeTab"
          @toggle-sftp="toggleSftp"
          @reconnect="reconnectSession"
          @disconnect="disconnectSession"
          @clear-terminal="handleClearTerminal"
        />

        <!-- 无会话时的占位界面 -->
        <div v-if="sessions.length === 0" class="empty-session-placeholder">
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

        <!-- 活动会话工作区 (支持终端与 SFTP 分栏联动) -->
        <template v-else>
          <div
            v-for="s in sessions"
            :key="s.id"
            v-show="activeSessionId === s.id"
            class="ssh-workspace-split"
          >
            <!-- 终端视图 -->
            <div class="terminal-pane">
              <SSHTerminalView
                :ref="(el) => setTerminalRef(s.id, el)"
                :session-id="s.id"
                @input="sendInput(s.id, $event)"
                @resize="resizeTerminal(s.id, $event.cols, $event.rows)"
              />
            </div>

            <!-- SFTP 联动侧边栏/抽屉 -->
            <SFTPDrawer
              v-if="s.sftpOpen"
              :session-id="s.id"
              :sftp="sftp"
              @close="s.sftpOpen = false"
            />
          </div>
        </template>
      </div>
    </div>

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
  </ToolLayout>
</template>
