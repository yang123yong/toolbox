<!-- SSHTabBar.vue: 顶部会话标签页与控制栏 -->
<script setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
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

const tabsWrapRef = ref(null)
const canScrollLeft = ref(false)
const canScrollRight = ref(false)
let resizeObserver = null

// 计算标签基础名称（主机备注名、自定义名或 IP）
function getTabBaseTitle(session) {
  if (!session) return ''
  return session.title || session.hostConfig?.name || `${session.username || 'root'}@${session.host}` || '终端会话'
}

// 当同一主机存在多个并发连接会话时，动态计算会话序号 (#1, #2, #3...)，清晰辨识各会话
function getTabSeqNumber(session) {
  if (!session || !props.sessions || props.sessions.length <= 1) return null
  const sameHostSessions = props.sessions.filter(
    s => (s.hostId && s.hostId === session.hostId) || (s.host && s.host === session.host) || s.title === session.title
  )
  if (sameHostSessions.length <= 1) return null
  const index = sameHostSessions.findIndex(s => s.id === session.id)
  return index >= 0 ? index + 1 : null
}

// 计算标签完整悬浮气泡提示文本（包含序号、完整主机地址与连接状态）
function getTabTooltip(session) {
  if (!session) return ''
  const base = getTabBaseTitle(session)
  const seq = getTabSeqNumber(session)
  const seqText = seq ? ` #${seq}` : ''
  const hostInfo = session.host ? `${session.username || 'root'}@${session.host}:${session.port || 22}` : ''
  const statusMap = {
    connected: '已连接',
    connecting: '正在连接…',
    disconnected: '已断开'
  }
  const statusText = statusMap[session.status] || session.status || ''
  return `${base}${seqText}${hostInfo ? ` (${hostInfo})` : ''} - ${statusText}`
}

function updateScrollState() {
  const wrap = tabsWrapRef.value
  if (!wrap) return
  canScrollLeft.value = wrap.scrollLeft > 2
  canScrollRight.value = wrap.scrollLeft + wrap.clientWidth < wrap.scrollWidth - 2
}

function scrollTabs(direction) {
  const wrap = tabsWrapRef.value
  if (!wrap) return
  const offset = direction === 'left' ? -150 : 150
  wrap.scrollBy({ left: offset, behavior: 'smooth' })
  setTimeout(updateScrollState, 200)
}

function handleTabsWheel(e) {
  const wrap = tabsWrapRef.value
  if (!wrap) return
  const delta = e.deltaY || e.deltaX
  wrap.scrollLeft += delta
  updateScrollState()
}

// 自动滚动让当前激活的标签页完整展现在视口内，包含平滑左右偏移与边距缓冲
function scrollToActiveTab() {
  nextTick(() => {
    const wrap = tabsWrapRef.value
    if (!wrap) return
    const activeEl = wrap.querySelector('.ssh-tab-item.is-active')
    if (!activeEl) {
      updateScrollState()
      return
    }

    const wrapRect = wrap.getBoundingClientRect()
    const tabRect = activeEl.getBoundingClientRect()

    if (tabRect.left < wrapRect.left) {
      // 标签偏左超出，向左回滚
      const targetScroll = wrap.scrollLeft - (wrapRect.left - tabRect.left) - 16
      wrap.scrollTo({ left: Math.max(0, targetScroll), behavior: 'smooth' })
    } else if (tabRect.right > wrapRect.right) {
      // 标签偏右超出，向右滚动展示完全部内容（含关闭按钮）
      const targetScroll = wrap.scrollLeft + (tabRect.right - wrapRect.right) + 20
      wrap.scrollTo({ left: targetScroll, behavior: 'smooth' })
    }
    setTimeout(updateScrollState, 250)
  })
}

watch(
  () => [props.activeSessionId, props.sessions.length],
  () => {
    scrollToActiveTab()
  },
  { immediate: true, flush: 'post' }
)

onMounted(() => {
  if (tabsWrapRef.value) {
    updateScrollState()
    if (window.ResizeObserver) {
      resizeObserver = new ResizeObserver(() => {
        updateScrollState()
      })
      resizeObserver.observe(tabsWrapRef.value)
    }
  }
})

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
})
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

    <!-- 左侧会话标签页列表 (支持鼠标滚轮横向滚动与激活自动定位) -->
    <div
      ref="tabsWrapRef"
      class="tabs-scroll-wrap"
      @wheel.prevent="handleTabsWheel"
      @scroll="updateScrollState"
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
        :title="getTabTooltip(s)"
        @click="emit('select-tab', s.id)"
      >
        <span class="status-indicator" :class="s.status"></span>
        <span class="tab-title">{{ getTabBaseTitle(s) }}</span>
        <span v-if="getTabSeqNumber(s)" class="tab-seq-badge">#{{ getTabSeqNumber(s) }}</span>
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

    <!-- 标签滚动导航指示 (仅在标签超出视口时呈现，支持左右快速微调) -->
    <div v-if="canScrollLeft || canScrollRight" class="tabs-nav-arrows">
      <button
        class="tab-scroll-btn"
        :disabled="!canScrollLeft"
        type="button"
        title="向左滚动查看更多标签"
        @click="scrollTabs('left')"
      >
        <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="15 18 9 12 15 6"></polyline>
        </svg>
      </button>
      <button
        class="tab-scroll-btn"
        :disabled="!canScrollRight"
        type="button"
        title="向右滚动查看更多标签"
        @click="scrollTabs('right')"
      >
        <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="9 18 15 12 9 6"></polyline>
        </svg>
      </button>
    </div>

    <!-- 右侧操作工具按钮 -->
    <div v-if="activeSession" class="tabbar-actions">
      <!-- 辅助侧面板切换组 (分段式胶囊底槽设计，紧凑优雅) -->
      <div class="action-btn-group panel-group">
        <!-- SFTP 联动开关按钮 -->
        <button
          class="tb-action-btn sftp-toggle-btn"
          :class="{ 'is-active': activeSession.sftpOpen }"
          type="button"
          :title="activeSession.sftpOpen ? '关闭 SFTP 远程文件面板' : '打开 SFTP 远程文件管理器'"
          @click="emit('toggle-sftp', activeSession.id)"
        >
          <IconBase name="folder-open" :size="13" />
          <span class="action-btn-label">SFTP</span>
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
          <span class="action-btn-label">指令</span>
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
          <span class="action-btn-label">监控</span>
        </button>

        <!-- 会话日志录制与导出 -->
        <button
          class="tb-action-btn log-btn"
          :class="{ 'is-recording': isRecording }"
          type="button"
          :title="isRecording ? `当前正在录制 (${recordingDuration})，点击管理` : '打开会话日志管理器 (录制/回放/导出)'"
          @click="emit('open-log-modal')"
        >
          <span v-if="isRecording" class="rec-dot"></span>
          <IconBase v-else name="file" :size="13" />
          <span class="action-btn-label" :class="{ 'keep-label': isRecording }">{{ isRecording ? recordingDuration || '录制中' : '日志' }}</span>
        </button>
      </div>

      <span class="tb-divider"></span>

      <!-- 终端连接与控制组 (清屏 / 重连 / 断开) -->
      <div class="action-btn-group terminal-group">
        <!-- 清屏 -->
        <button
          class="tb-action-btn clear-btn"
          type="button"
          title="清空当前终端屏幕 (Ctrl+L)"
          @click="emit('clear-terminal', activeSession.id)"
        >
          <IconBase name="trash" :size="13" />
          <span class="action-btn-label">清屏</span>
        </button>

        <!-- 重连 -->
        <button
          v-if="activeSession.status === 'disconnected'"
          class="tb-action-btn primary reconnect-btn"
          type="button"
          title="重新连接当前主机"
          @click="emit('reconnect', activeSession.id)"
        >
          <IconBase name="refresh" :size="13" />
          <span class="action-btn-label">重连</span>
        </button>

        <!-- 断开 -->
        <button
          v-else
          class="tb-action-btn danger disconnect-btn"
          type="button"
          title="断开当前 SSH 连接"
          @click="emit('disconnect', activeSession.id)"
        >
          <IconBase name="square" :size="11" />
          <span class="action-btn-label">断开</span>
        </button>
      </div>
    </div>
  </div>
</template>
