<!-- SSHTabBar.vue: 顶部会话标签页与控制栏 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  sessions: { type: Array, default: () => [] },
  activeSessionId: { type: String, default: '' },
  activeSession: { type: Object, default: () => null },
  isSidebarCollapsed: { type: Boolean, default: false },
  isSnippetOpen: { type: Boolean, default: false },
  isMonitorOpen: { type: Boolean, default: false },
  isRecording: { type: Boolean, default: false },
  recordingDuration: { type: String, default: '' },
})

const emit = defineEmits([
  'select-tab',
  'close-tab',
  'toggle-sftp',
  'toggle-snippets',
  'toggle-monitor',
  'open-log-modal',
  'reconnect',
  'disconnect',
  'clear-terminal',
  'toggle-sidebar',
])
</script>

<template>
  <div class="ssh-tabbar">
    <!-- 侧边栏折叠/展开开关按钮 -->
    <button
      class="tb-sidebar-toggle-btn"
      :class="{ 'is-collapsed': isSidebarCollapsed }"
      type="button"
      :title="isSidebarCollapsed ? '展开主机列表' : '向左折叠主机列表'"
      @click="emit('toggle-sidebar')"
    >
      <svg
        class="tb-sidebar-icon"
        width="13"
        height="13"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.8"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <rect x="3" y="3" width="18" height="18" rx="3" />
        <line x1="9" y1="3" x2="9" y2="21" />
      </svg>
      <span v-if="isSidebarCollapsed" class="tb-sidebar-text">主机</span>
    </button>

    <!-- 左侧会话标签页列表 (支持鼠标滚轮横向滚动) -->
    <div
      class="tabs-scroll-wrap"
      @wheel.prevent="$event.currentTarget.scrollLeft += ($event.deltaY || $event.deltaX)"
    >
      <div
        v-for="s in sessions"
        :key="s.id"
        class="ssh-tab-item"
        :class="{
          'is-active': activeSessionId === s.id,
          'is-disconnected': s.status === 'disconnected',
          'is-connecting': s.status === 'connecting',
        }"
        @click="emit('select-tab', s.id)"
      >
        <span class="status-indicator" :class="s.status"></span>
        <span class="tab-title" :title="s.title">{{ s.title }}</span>
        <button
          class="tab-close-btn"
          type="button"
          title="关闭会话"
          @click.stop="emit('close-tab', s.id)"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>
    </div>

    <!-- 右侧操作工具按钮 -->
    <div v-if="activeSession" class="tabbar-actions">
      <!-- SFTP 联动开关按钮 -->
      <button
        class="tb-action-btn sftp-toggle-btn"
        :class="{ 'is-active': activeSession.sftpOpen }"
        type="button"
        :title="activeSession.sftpOpen ? '关闭 SFTP 远程文件面板' : '打开 SFTP 远程文件管理器'"
        @click="emit('toggle-sftp', activeSession.id)"
      >
        <IconBase name="folder-open" :size="13" />
        <span>SFTP 文件</span>
      </button>

      <!-- 常用指令簿开关 -->
      <button
        class="tb-action-btn snippet-toggle-btn"
        :class="{ 'is-active': isSnippetOpen }"
        type="button"
        :title="isSnippetOpen ? '收起常用指令簿' : '打开常用指令簿'"
        @click="emit('toggle-snippets')"
      >
        <IconBase name="code" :size="13" />
        <span>常用指令</span>
      </button>

      <!-- 系统状态监控开关 -->
      <button
        class="tb-action-btn monitor-toggle-btn"
        :class="{ 'is-active': isMonitorOpen }"
        type="button"
        :title="isMonitorOpen ? '收起服务器实时监控面板' : '打开服务器实时监控面板 (CPU/内存/网络/进程)'"
        @click="emit('toggle-monitor')"
      >
        <IconBase name="activity" :size="13" />
        <span>系统监控</span>
      </button>

      <!-- 会话日志录制与导出 -->
      <button
        class="tb-action-btn log-btn"
        :class="{ 'is-recording': isRecording }"
        type="button"
        :title="isRecording ? `当前正在录制 (${recordingDuration})，点击管理` : '打开会话日志管理器'"
        @click="emit('open-log-modal')"
      >
        <span v-if="isRecording" class="rec-dot"></span>
        <IconBase v-else name="file" :size="13" />
        <span>{{ isRecording ? `录制中 ${recordingDuration}` : '会话日志' }}</span>
      </button>

      <span class="tb-divider"></span>

      <!-- 清屏 -->
      <button
        class="tb-action-btn"
        type="button"
        title="清空当前终端屏幕"
        @click="emit('clear-terminal', activeSession.id)"
      >
        <IconBase name="trash" :size="13" />
        <span>清屏</span>
      </button>

      <!-- 重连 -->
      <button
        v-if="activeSession.status === 'disconnected'"
        class="tb-action-btn primary"
        type="button"
        title="重新连接当前主机"
        @click="emit('reconnect', activeSession.id)"
      >
        <IconBase name="refresh" :size="13" />
        <span>重新连接</span>
      </button>

      <!-- 断开 -->
      <button
        v-else
        class="tb-action-btn danger"
        type="button"
        title="断开当前 SSH 连接"
        @click="emit('disconnect', activeSession.id)"
      >
        <IconBase name="square" :size="12" />
        <span>断开</span>
      </button>
    </div>
  </div>
</template>
