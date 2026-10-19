<script setup>
import { inject, onMounted, onUnmounted, ref } from 'vue'
import AppLogo from '@/components/AppLogo.vue'
import IconBase from '@/components/IconBase.vue'
import { usePreferences } from '@/composables/usePreferences.js'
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
})

const isStandalone = inject('isStandalone', ref(false))
const { theme, toggleTheme } = usePreferences()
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
    // 等待窗口切换完成后更新状态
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
    <!-- 左侧：图标与标题 -->
    <div class="titlebar-left">
      <AppLogo :size="18" :rounded="4" />
      <span class="titlebar-title">{{ title }}</span>
    </div>

    <!-- 中间：拖拽区域（双击最大化/还原） -->
    <div class="titlebar-drag-region"></div>

    <!-- 右侧：窗口控制按钮组 -->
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
        <!-- 还原图标 -->
        <svg v-if="isMaximised" width="10" height="10" viewBox="0 0 10 10">
          <path
            d="M2.5 0.5h7v7h-1.5M0.5 2.5h7v7h-7z"
            fill="none"
            stroke="currentColor"
            stroke-width="1"
          />
        </svg>
        <!-- 最大化图标 -->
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
  </header>
</template>

<style scoped>
.window-titlebar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 32px;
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
}

.titlebar-left {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-left: 12px;
  font-weight: 500;
  color: var(--text);
  pointer-events: none;
}

.titlebar-mark {
  display: grid;
  place-items: center;
  width: 18px;
  height: 18px;
  border-radius: 4px;
  background: linear-gradient(135deg, #5aa9ff, #7c5cff);
  color: #ffffff;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: -0.5px;
}

.titlebar-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--text);
  letter-spacing: 0.2px;
  white-space: nowrap;
}

.titlebar-drag-region {
  flex: 1;
  height: 100%;
}

.window-controls {
  display: flex;
  align-items: stretch;
  height: 100%;
  --wails-draggable: none;
  -webkit-app-region: no-drag;
}

.control-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 46px;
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
