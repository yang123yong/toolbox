<!-- SSHWorkspacePane.vue: 单个 SSH 活跃会话的工作区分栏 (终端、SFTP、常用指令簿与性能监控面板) -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import SSHTerminalView from './SSHTerminalView.vue'
import SFTPDrawer from './SFTPDrawer.vue'
import SSHSnippetDrawer from './SSHSnippetDrawer.vue'
import SSHServerMonitorDrawer from './SSHServerMonitorDrawer.vue'

defineProps({
  session: { type: Object, required: true },
  sftp: { type: Object, required: true },
  snippets: { type: Array, default: () => [] },
  snippetGroups: { type: Array, default: () => ['全部'] },
  isSnippetDrawerOpen: { type: Boolean, default: false },
  monitor: { type: Object, required: true },
})

const emit = defineEmits([
  'set-terminal-ref',
  'send-input',
  'resize-terminal',
  'close-sftp',
  'close-snippets',
  'paste-command',
  'run-command',
  'open-param-modal',
  'add-snippet',
  'edit-snippet',
  'delete-snippet',
  'reset-snippets',
  'export-snippets',
  'import-snippets',
  'close-monitor',
  'open-sysinfo',
])
</script>

<template>
  <div class="ssh-workspace-split">
    <!-- 1. 终端视图 -->
    <div class="terminal-pane">
      <SSHTerminalView
        :ref="(el) => emit('set-terminal-ref', el)"
        :session-id="session.id"
        @input="emit('send-input', $event)"
        @resize="emit('resize-terminal', $event)"
      />
    </div>

    <!-- 2. SFTP 联动侧边栏/抽屉 -->
    <SFTPDrawer
      v-if="session.sftpOpen"
      :session-id="session.id"
      :sftp="sftp"
      @close="emit('close-sftp')"
    />

    <!-- 3. SSH 常用指令簿抽屉 -->
    <SSHSnippetDrawer
      v-if="isSnippetDrawerOpen"
      :snippets="snippets"
      :groups="snippetGroups"
      @close="emit('close-snippets')"
      @paste-command="emit('paste-command', $event)"
      @run-command="emit('run-command', $event)"
      @open-param-modal="emit('open-param-modal', $event)"
      @add-snippet="emit('add-snippet', $event)"
      @edit-snippet="(id, patch) => emit('edit-snippet', id, patch)"
      @delete-snippet="emit('delete-snippet', $event)"
      @reset-snippets="emit('reset-snippets')"
      @export-snippets="emit('export-snippets')"
      @import-snippets="emit('import-snippets')"
    />

    <!-- 4. 右侧边栏常驻展开/折叠按钮 (点击拉起服务器性能监控；抽屉展开时自动隐藏避免遮挡进程列表及滚动条) -->
    <button
      v-if="!monitor.isDrawerOpen.value"
      class="ssh-monitor-dock-btn"
      type="button"
      title="展开系统监控面板"
      @click="monitor.toggleDrawer"
    >
      <IconBase name="activity" :size="13" />
      <span class="dock-text">监控</span>
    </button>

    <!-- 5. 服务器实时监控侧边面板 (FinalShell 风格) -->
    <SSHServerMonitorDrawer
      v-if="monitor.isDrawerOpen.value"
      :session-id="session.id"
      :session="session"
      :monitor="monitor"
      @close="emit('close-monitor')"
      @open-sysinfo="emit('open-sysinfo')"
    />
  </div>
</template>
