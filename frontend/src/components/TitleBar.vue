<script setup>
import { computed, inject, ref } from 'vue'
import AppLogo from '@/components/AppLogo.vue'
import IconBase from '@/components/IconBase.vue'
import TabBar from '@/components/TabBar.vue'
import ExitConfirmModal from '@/components/ExitConfirmModal.vue'
import { usePreferences } from '@/composables/usePreferences.js'
import { useLicense } from '@/composables/useLicense.js'
import { useWindowControls } from '@/composables/useWindowControls.js'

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
  'close-others-tabs',
  'close-right-tabs',
  'close-all-tabs',
  'toggle-sidebar',
  'open-palette',
  'open-license',
])

const isStandalone = inject('isStandalone', ref(false))
const { theme, toggleTheme, closeAction, setCloseAction, isToolVisible } = usePreferences()
const { licenseStatus } = useLicense()

// 桌宠快捷入口与宠物小屋/小窝工具的可见性联动绑定
const isPetCareVisible = computed(() => {
  return typeof isToolVisible === 'function' ? isToolVisible('pet-care') : true
})

const {
  isMaximised,
  showExitModal,
  handleMinimise,
  handleToggleMaximise,
  handleClose,
  handleLaunchPet,
  confirmQuit,
  confirmMinimise,
  cancelQuit,
  handleRememberPreference,
} = useWindowControls({ isStandalone, closeAction, setCloseAction })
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

      <!-- 侧边栏折叠/展开快捷按钮 -->
      <button
        v-if="!isStandalone"
        class="sidebar-toggle-btn"
        :class="{ 'is-collapsed': sidebarCollapsed }"
        type="button"
        :title="sidebarCollapsed ? '展开左侧边栏 (Ctrl+B)' : '折叠左侧边栏 (Ctrl+B)'"
        tabindex="-1"
        @click.stop="emit('toggle-sidebar')"
      >
        <svg
          class="sidebar-toggle-icon"
          width="15"
          height="15"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <rect x="3" y="3" width="18" height="18" rx="3" />
          <path d="M9 3v18" />
          <path v-if="sidebarCollapsed" d="M14 9l3 3-3 3" />
          <path v-else d="M16 9l-3 3 3 3" />
        </svg>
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
          @close-others="emit('close-others-tabs', $event)"
          @close-right="emit('close-right-tabs', $event)"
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

      <!-- 桌面宠物快捷开启胶囊 (与宠物小屋/小窝工具显示与隐藏绑定) -->
      <button
        v-if="!isStandalone && isPetCareVisible"
        class="pet-launch-pill"
        type="button"
        title="开启 悠悠 桌面元气助手娘"
        @click.stop="handleLaunchPet"
      >
        <IconBase name="pet" :size="13" class="pet-launch-icon" />
        <span class="pet-launch-label">桌宠</span>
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

    <!-- 退出工具箱确认弹窗组件 -->
    <ExitConfirmModal
      :open="showExitModal"
      @close="cancelQuit"
      @confirm-quit="confirmQuit"
      @confirm-minimize="confirmMinimise"
      @remember-preference="handleRememberPreference"
    />
  </header>
</template>

<style scoped src="./titleBar.css"></style>
