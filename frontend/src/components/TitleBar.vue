<script setup>
import { inject, onMounted, onUnmounted, ref } from 'vue'
import AppLogo from '@/components/AppLogo.vue'
import IconBase from '@/components/IconBase.vue'
import TabBar from '@/components/TabBar.vue'
import { usePreferences } from '@/composables/usePreferences.js'
import { useLicense } from '@/composables/useLicense.js'
import {
  Quit,
  WindowIsMaximised,
  WindowMinimise,
  WindowToggleMaximise,
} from '@wailsjs/runtime/runtime'

const props = defineProps({
  title: {
    type: String,
    default: 'Toolbox 工具箱',
  },
  tabs: {
    type: Array,
    default: () => [],
  },
  activeTabId: {
    type: String,
    default: 'home',
  },
  sidebarCollapsed: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'select-tab',
  'close-tab',
  'close-all-tabs',
  'toggle-sidebar',
  'open-palette',
  'open-license',
])

const isStandalone = inject('isStandalone', ref(false))
const { theme, toggleTheme } = usePreferences()
const { licenseStatus } = useLicense()
const isMaximised = ref(false)

async function updateMaximisedState() {
  try {
    isMaximised.value = await WindowIsMaximised()
  } catch (e) {
    // 忽略未在 Wails 容器中运行时的异常
  }
}

async function handleMinimise() {
  try {
    await WindowMinimise()
  } catch (e) {}
}

async function handleToggleMaximise() {
  try {
    await WindowToggleMaximise()
    setTimeout(updateMaximisedState, 150)
  } catch (e) {}
}

async function handleClose() {
  try {
    await Quit()
  } catch (e) {}
}

onMounted(() => {
  updateMaximisedState()
  window.addEventListener('resize', updateMaximisedState)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateMaximisedState)
})
</script>

<template>
  <header class="window-titlebar" @dblclick="handleToggleMaximise">
    <!-- 左侧区域：Logo + 折叠侧边栏开关 + (主窗口嵌入 TabBar / 独立窗口显示标题) -->
    <div class="titlebar-left">
      <div
        class="brand-badge"
        title="Toolbox 工具箱"
        @click="!isStandalone && emit('select-tab', 'home')"
      >
        <AppLogo :size="18" :rounded="4" />
      </div>

      <!-- 侧边栏折叠/展开快捷按钮 (保留) -->
      <button
        v-if="!isStandalone"
        class="sidebar-toggle-btn"
        type="button"
        :title="sidebarCollapsed ? '展开左侧边栏 (Ctrl+B)' : '折叠左侧边栏 (Ctrl+B)'"
        tabindex="-1"
        @click.stop="emit('toggle-sidebar')"
      >
        <IconBase :name="sidebarCollapsed ? 'chevron' : 'back'" :size="13" />
      </button>

      <div v-if="!isStandalone" class="titlebar-divider"></div>

      <!-- 独立窗口模式显示标题 -->
      <span v-if="isStandalone" class="titlebar-standalone-title">{{ title }}</span>

      <!-- 主窗口模式：无缝嵌入多标签栏 -->
      <div v-else class="titlebar-tabs-zone">
        <TabBar
          :tabs="tabs"
          :active-id="activeTabId"
          class="titlebar-tabbar-embedded"
          @select="emit('select-tab', $event)"
          @close="emit('close-tab', $event)"
          @close-all="emit('close-all-tabs')"
        />
      </div>
    </div>

    <!-- 独立窗口模式保留纯拖拽区域；主窗口模式下TabBar直接延伸至搜索栏 -->
    <div v-if="isStandalone" class="titlebar-drag-spacer"></div>

    <!-- 右侧区域：极简搜索触发器 + 授权徽章 + (独立窗口主题按钮) + 窗口控制按钮组 -->
    <div class="titlebar-right">
      <!-- 极简搜索快捷触发器 (微型胶囊) -->
      <button
        v-if="!isStandalone"
        class="search-trigger-pill"
        type="button"
        title="搜索工具与快捷指令 (Ctrl + K)"
        @click.stop="emit('open-palette')"
      >
        <IconBase name="search" :size="13" class="search-trigger-icon" />
        <span class="search-trigger-label">搜索</span>
        <kbd class="search-trigger-kbd">Ctrl K</kbd>
      </button>

      <!-- 软件授权状态药丸 -->
      <button
        v-if="!isStandalone"
        class="license-badge-pill"
        :class="`license-${licenseStatus.state}`"
        type="button"
        title="点击查看软件授权许可证与机器码"
        @click.stop="emit('open-license')"
      >
        <IconBase :name="licenseStatus.state === 'licensed' ? 'shield' : 'key'" :size="12" />
        <span class="license-label">
          <template v-if="licenseStatus.state === 'licensed'">
            {{ licenseStatus.isPermanent ? '已授权 (永久)' : `已授权 (${licenseStatus.expireAt})` }}
          </template>
          <template v-else-if="licenseStatus.state === 'trial'">
            试用剩余 {{ licenseStatus.trialDaysLeft }} 天
          </template>
          <template v-else-if="licenseStatus.state === 'tampered'">
            授权异常
          </template>
          <template v-else>
            试用结束
          </template>
        </span>
      </button>

      <div class="window-controls">
        <button
          v-if="isStandalone"
          class="control-btn control-btn-theme"
          type="button"
          :title="theme === 'dark' ? '切换为浅色主题' : '切换为深色主题'"
          tabindex="-1"
          @click.stop="toggleTheme"
        >
          <IconBase :name="theme === 'dark' ? 'moon' : 'sun'" :size="13" />
        </button>

        <button
          class="control-btn control-btn-minimize"
          type="button"
          title="最小化"
          tabindex="-1"
          @click.stop="handleMinimise"
        >
          <svg width="10" height="1" viewBox="0 0 10 1">
            <rect width="10" height="1" fill="currentColor" />
          </svg>
        </button>

        <button
          class="control-btn control-btn-maximize"
          type="button"
          :title="isMaximised ? '向下还原' : '最大化'"
          tabindex="-1"
          @click.stop="handleToggleMaximise"
        >
          <svg v-if="isMaximised" width="10" height="10" viewBox="0 0 10 10">
            <path
              d="M2.5 0.5h7v7h-1.5M0.5 2.5h7v7h-7z"
              fill="none"
              stroke="currentColor"
              stroke-width="1"
            />
          </svg>
          <svg v-else width="10" height="10" viewBox="0 0 10 10">
            <rect
              x="0.5"
              y="0.5"
              width="9"
              height="9"
              fill="none"
              stroke="currentColor"
              stroke-width="1"
            />
          </svg>
        </button>

        <button
          class="control-btn control-btn-close"
          type="button"
          title="关闭"
          tabindex="-1"
          @click.stop="handleClose"
        >
          <svg width="10" height="10" viewBox="0 0 10 10">
            <path
              d="M1 1l8 8M9 1L1 9"
              stroke="currentColor"
              stroke-width="1.2"
              stroke-linecap="round"
            />
          </svg>
        </button>
      </div>
    </div>
  </header>
</template>

<style scoped>
.window-titlebar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 38px;
  background-color: var(--bg-panel);
  border-bottom: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 12px;
  flex-shrink: 0;
  width: 100%;
  --wails-draggable: drag;
  -webkit-app-region: drag;
  user-select: none;
  z-index: 9999;
  transition: background-color 0.2s ease, border-color 0.2s ease, color 0.2s ease;
  overflow: hidden;
}

/* 左侧区域：弹性宽度自适应，直通搜索栏 */
.titlebar-left {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-left: 10px;
  flex: 1 1 auto;
  min-width: 0;
  height: 100%;
  overflow: hidden;
  --wails-draggable: drag;
  -webkit-app-region: drag;
}

.brand-badge {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 3px;
  border-radius: 6px;
  transition: opacity 0.15s ease, background-color 0.15s ease;
  flex-shrink: 0;
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

.brand-badge:hover {
  background-color: var(--bg-elevated);
  opacity: 0.9;
}

.sidebar-toggle-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--code-bg);
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s ease;
  flex-shrink: 0;
  padding: 0;
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

.sidebar-toggle-btn:hover {
  color: var(--text);
  border-color: var(--accent);
  background: var(--bg-elevated);
}

.titlebar-divider {
  width: 1px;
  height: 14px;
  background-color: var(--border);
  flex-shrink: 0;
  opacity: 0.6;
  margin: 0 4px;
}

.titlebar-standalone-title {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text);
  margin-left: 6px;
  white-space: nowrap;
}

.titlebar-tabs-zone {
  display: flex;
  align-items: center;
  flex: 1 1 auto;
  min-width: 0;
  height: 100%;
  overflow: hidden;
}

/* 中间大面积窗口拖拽区域 */
.titlebar-drag-spacer {
  flex: 1 1 auto;
  height: 100%;
  min-width: 24px;
  --wails-draggable: drag;
  -webkit-app-region: drag;
}

/* 右侧极简快捷搜索触发器 (微型胶囊) */
.search-trigger-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 25px;
  padding: 0 8px;
  margin-right: 8px;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--text-dim);
  cursor: pointer;
  transition: all 0.15s cubic-bezier(0.4, 0, 0.2, 1);
  --wails-draggable: none;
  -webkit-app-region: no-drag;
  flex-shrink: 0;
  box-sizing: border-box;
}

.search-trigger-pill:hover {
  background-color: var(--bg-elevated);
  border-color: var(--accent);
  color: var(--text);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
}

.search-trigger-icon {
  color: var(--accent);
  flex-shrink: 0;
}

.search-trigger-label {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--text-dim);
}

.search-trigger-kbd {
  font-size: 9.5px;
  font-family: inherit;
  font-weight: 600;
  color: var(--text-dim);
  background: var(--bg-panel);
  border: 1px solid var(--border);
  border-radius: 3px;
  padding: 1px 4px;
  line-height: 1.2;
}

/* 右侧区域 */
.titlebar-right {
  display: flex;
  align-items: center;
  height: 100%;
  flex-shrink: 0;
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

/* 授权状态徽章胶囊 */
.license-badge-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 8px;
  margin-right: 8px;
  border-radius: 12px;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  user-select: none;
  border: 1px solid transparent;
}

.license-badge-pill.license-licensed {
  background: rgba(16, 185, 129, 0.12);
  color: #34d399;
  border-color: rgba(16, 185, 129, 0.25);
}

.license-badge-pill.license-licensed:hover {
  background: rgba(16, 185, 129, 0.22);
  border-color: #10b989;
}

.license-badge-pill.license-trial {
  background: rgba(245, 158, 11, 0.12);
  color: #fbbf24;
  border-color: rgba(245, 158, 11, 0.28);
}

.license-badge-pill.license-trial:hover {
  background: rgba(245, 158, 11, 0.22);
  border-color: #f59e0b;
}

.license-badge-pill.license-expired,
.license-badge-pill.license-tampered {
  background: rgba(239, 68, 68, 0.14);
  color: #f87171;
  border-color: rgba(239, 68, 68, 0.35);
}

/* 窗口控制按钮组 */
.window-controls {
  display: flex;
  align-items: stretch;
  height: 100%;
}

.control-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 100%;
  padding: 0;
  margin: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  color: var(--text);
  cursor: pointer;
  outline: none;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.control-btn:hover {
  background-color: rgba(125, 125, 125, 0.15);
}

.control-btn-close:hover {
  background-color: #e81123 !important;
  color: #ffffff !important;
}

.control-btn-close:active {
  background-color: #f1707a !important;
  color: #ffffff !important;
}
</style>
