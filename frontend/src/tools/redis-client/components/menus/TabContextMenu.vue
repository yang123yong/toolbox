<!-- Redis 客户端标签页 (Tab) 右键快捷菜单组件：提供现代化右键菜单快速批量关闭标签 -->
<template>
  <Teleport to="body">
    <div
      v-if="tabContextMenu?.visible"
      class="redis-context-menu"
      :style="{ left: tabContextMenu.x + 'px', top: tabContextMenu.y + 'px' }"
      @click.stop
      @pointerdown.stop
      @contextmenu.stop.prevent
    >
      <div class="menu-header">
        <span class="menu-header-badge">标签页</span>
        <span class="menu-tab-name font-mono" :title="tabContextMenu.tab?.title">
          {{ tabContextMenu.tab?.title }}
        </span>
      </div>
      <div class="menu-divider"></div>

      <button
        class="context-menu-item"
        title="关闭当前标签页"
        @click="closeCurrentTab"
      >
        <span class="menu-icon">
          <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </span>
        <span class="menu-text">关闭标签页</span>
      </button>

      <button
        class="context-menu-item"
        title="仅保留当前标签页，关闭其他所有标签"
        @click="closeOtherTabs"
      >
        <span class="menu-icon">
          <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <rect x="2" y="4" width="20" height="16" rx="2"></rect>
            <path d="M10 4v16"></path>
          </svg>
        </span>
        <span class="menu-text">关闭其他标签页</span>
      </button>

      <button
        class="context-menu-item"
        title="关闭当前标签右侧的所有标签页"
        @click="closeTabsToRight"
      >
        <span class="menu-icon">
          <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <polyline points="13 17 18 12 13 7"></polyline>
            <polyline points="6 17 11 12 6 7"></polyline>
          </svg>
        </span>
        <span class="menu-text">关闭右侧标签页</span>
      </button>

      <div class="menu-divider"></div>

      <button
        class="context-menu-item danger"
        title="关闭当前工作区全部打开的标签页"
        @click="closeAllTabs"
      >
        <span class="menu-icon">
          <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <circle cx="12" cy="12" r="10"></circle>
            <line x1="15" y1="9" x2="9" y2="15"></line>
            <line x1="9" y1="9" x2="15" y2="15"></line>
          </svg>
        </span>
        <span class="menu-text">关闭全部标签页</span>
      </button>
    </div>
  </Teleport>
</template>

<script setup>
defineProps({
  tabContextMenu: { type: Object, required: true },
  closeCurrentTab: { type: Function, required: true },
  closeOtherTabs: { type: Function, required: true },
  closeTabsToRight: { type: Function, required: true },
  closeAllTabs: { type: Function, required: true },
})
</script>

<style scoped>
@keyframes contextMenuPop {
  0% {
    opacity: 0;
    transform: scale(0.96) translateY(-3px);
  }
  100% {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}

.redis-context-menu {
  position: fixed;
  z-index: 999999;
  min-width: 180px;
  background: rgba(255, 255, 255, 0.96);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border: 1px solid rgba(203, 213, 225, 0.7);
  border-radius: 8px;
  box-shadow: 0 16px 36px -4px rgba(15, 23, 42, 0.16), 0 4px 12px -2px rgba(15, 23, 42, 0.08);
  padding: 5px;
  font-size: 12.5px;
  user-select: none;
  pointer-events: auto;
  animation: contextMenuPop 0.12s cubic-bezier(0.16, 1, 0.3, 1);
  transform-origin: top left;
}

.menu-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px 5px 8px;
  font-size: 11.5px;
  font-weight: 600;
  color: #64748b;
  background: rgba(148, 163, 184, 0.08);
  border-radius: 5px;
  margin-bottom: 3px;
}

.menu-header-badge {
  display: inline-block;
  padding: 1px 5px;
  font-size: 10px;
  font-weight: 600;
  color: #409eff;
  background: rgba(64, 158, 255, 0.1);
  border-radius: 3px;
  flex-shrink: 0;
}

.menu-tab-name {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}

.menu-divider {
  height: 1px;
  background: #e2e8f0;
  margin: 3px 0;
}

.context-menu-item {
  display: flex;
  align-items: center;
  width: 100%;
  padding: 6px 8px;
  border: none;
  background: transparent;
  color: #334155;
  border-radius: 5px;
  cursor: pointer;
  font-size: 12px;
  text-align: left;
  gap: 7px;
  transition: all 0.12s ease;
  box-sizing: border-box;
}

.context-menu-item:hover {
  background: #f1f5f9;
  color: #0f172a;
}

.context-menu-item.danger {
  color: #ef4444;
}

.context-menu-item.danger:hover {
  background: rgba(239, 68, 68, 0.1);
  color: #dc2626;
}

.menu-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.menu-svg {
  width: 13px;
  height: 13px;
}

.menu-text {
  flex: 1;
}
</style>

<style>
/* 暗黑主题模式下右键菜单适配 */
html[data-theme="dark"] .redis-context-menu {
  background: rgba(30, 41, 59, 0.96) !important;
  border-color: rgba(255, 255, 255, 0.12) !important;
  box-shadow: 0 16px 36px -4px rgba(0, 0, 0, 0.5), 0 4px 12px -2px rgba(0, 0, 0, 0.3) !important;
}

html[data-theme="dark"] .redis-context-menu .menu-header {
  color: #94a3b8 !important;
  background: rgba(255, 255, 255, 0.05) !important;
}

html[data-theme="dark"] .redis-context-menu .menu-divider {
  background: rgba(255, 255, 255, 0.08) !important;
}

html[data-theme="dark"] .redis-context-menu .context-menu-item {
  color: #e2e8f0 !important;
}

html[data-theme="dark"] .redis-context-menu .context-menu-item:hover {
  background: rgba(255, 255, 255, 0.08) !important;
  color: #ffffff !important;
}

html[data-theme="dark"] .redis-context-menu .context-menu-item.danger {
  color: #f87171 !important;
}

html[data-theme="dark"] .redis-context-menu .context-menu-item.danger:hover {
  background: rgba(239, 68, 68, 0.18) !important;
  color: #fca5a5 !important;
}
</style>
