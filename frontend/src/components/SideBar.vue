<script setup>
import { onUnmounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import AppLogo from '@/components/AppLogo.vue'

// 左侧分类导航：快捷视图（全部 / 收藏 / 最近）+ 收藏列表 + 分类分组。
// 分类骨架完全来自后端 tools.Categories，前端不硬编码任何分类信息。
const props = defineProps({
    navGroups: {
        type: Object,
        default: () => ({general: [], desktop: [], total: 0}),
    },
    favorites: {
        type: Array,
        default: () => [],
    },
    recent: {
        type: Array,
        default: () => [],
    },
    collapsed: {
        type: Boolean,
        default: false,
    },
    mode: {
        type: String,
        default: 'home',       // home | list
    },
    listMode: {
        type: String,
        default: 'all',        // all | favorites | recent | category
    },
    activeCategory: {
        type: String,
        default: '',
    },
    activeId: {
        type: String,
        default: '',
    },
})

const emit = defineEmits(['select', 'toggle-collapse', 'open-settings', 'go-home', 'open-doc'])

// 折叠模式下的悬浮菜单名气泡
const tooltip = ref({
  visible: false,
  text: '',
  count: null,
  top: 0,
  left: 0,
})

function showTooltip(e, text, count) {
  if (!props.collapsed) return
  const rect = e.currentTarget.getBoundingClientRect()
  tooltip.value = {
    visible: true,
    text,
    count: count !== undefined && count !== null ? count : null,
    top: rect.top + rect.height / 2,
    left: rect.right + 10,
  }
}

function hideTooltip() {
  tooltip.value.visible = false
}

watch(
  () => props.collapsed,
  (val) => {
    if (!val) hideTooltip()
  }
)

onUnmounted(() => {
  hideTooltip()
})
</script>

<template>
  <aside :class="['sidebar', {collapsed}]">
    <header class="brand">
      <div class="brand-clickable" title="返回主页概览" @click="emit('go-home')">
        <AppLogo :size="34" :rounded="9" />
        <span v-if="!collapsed" class="brand-text">
          <strong>Toolbox</strong>
        </span>
      </div>
    </header>

    <nav class="nav">
      <!-- 快捷视图 -->
      <div class="nav-group">
        <button
            :class="['nav-item', {active: mode === 'list' && listMode === 'all'}]"
            type="button"
            :title="collapsed ? `全部工具 (${navGroups.total})` : ''"
            @mouseenter="showTooltip($event, '全部工具', navGroups.total)"
            @mouseleave="hideTooltip"
            @click="emit('select', {mode: 'all'})"
        >
          <IconBase name="grid" :size="15"/>
          <span class="nav-name">全部工具</span>
          <span class="count">{{ navGroups.total }}</span>
        </button>

        <button
            :class="['nav-item', {active: mode === 'list' && listMode === 'favorites'}]"
            type="button"
            :title="collapsed ? `收藏 (${favorites.length})` : ''"
            @mouseenter="showTooltip($event, '收藏', favorites.length)"
            @mouseleave="hideTooltip"
            @click="emit('select', {mode: 'favorites'})"
        >
          <IconBase name="star" :size="15"/>
          <span class="nav-name">收藏</span>
          <span class="count">{{ favorites.length }}</span>
        </button>

        <button
            :class="['nav-item', {active: mode === 'list' && listMode === 'recent'}]"
            type="button"
            :title="collapsed ? `最近使用 (${recent.length})` : ''"
            @mouseenter="showTooltip($event, '最近使用', recent.length)"
            @mouseleave="hideTooltip"
            @click="emit('select', {mode: 'recent'})"
        >
          <IconBase name="history" :size="15"/>
          <span class="nav-name">最近使用</span>
          <span class="count">{{ recent.length }}</span>
        </button>
      </div>

      <!-- 已收藏的工具 -->
      <div v-if="favorites.length" class="nav-group">
        <p class="nav-group-title">已收藏</p>
        <button
            v-for="tool in favorites"
            :key="'fav-' + tool.id"
            :class="['nav-item', 'sub', {active: tool.id === activeId}]"
            type="button"
            :title="collapsed ? tool.name : ''"
            @mouseenter="showTooltip($event, tool.name)"
            @mouseleave="hideTooltip"
            @click="emit('select', {mode: 'tool', key: tool.id})"
        >
          <IconBase :name="tool.icon" :size="14"/>
          <span class="nav-name">{{ tool.name }}</span>
        </button>
      </div>

      <!-- 通用分类 -->
      <div v-if="navGroups.general.length" class="nav-group">
        <p class="nav-group-title">通用工具</p>
        <button
            v-for="cat in navGroups.general"
            :key="cat.key"
            :class="['nav-item', {active: mode === 'list' && listMode === 'category' && activeCategory === cat.key}]"
            type="button"
            :title="collapsed ? `${cat.name} (${cat.count})` : ''"
            @mouseenter="showTooltip($event, cat.name, cat.count)"
            @mouseleave="hideTooltip"
            @click="emit('select', {mode: 'category', key: cat.key})"
        >
          <IconBase :name="cat.icon" :size="15"/>
          <span class="nav-name">{{ cat.name }}</span>
          <span class="count">{{ cat.count }}</span>
        </button>
      </div>

      <!-- 桌面端特有分类 -->
      <div v-if="navGroups.desktop.length" class="nav-group">
        <p class="nav-group-title">桌面端特有</p>
        <button
            v-for="cat in navGroups.desktop"
            :key="cat.key"
            :class="['nav-item', {active: mode === 'list' && listMode === 'category' && activeCategory === cat.key}]"
            type="button"
            :title="collapsed ? `${cat.name} (${cat.count})` : ''"
            @mouseenter="showTooltip($event, cat.name, cat.count)"
            @mouseleave="hideTooltip"
            @click="emit('select', {mode: 'category', key: cat.key})"
        >
          <IconBase :name="cat.icon" :size="15"/>
          <span class="nav-name">{{ cat.name }}</span>
          <span class="count">{{ cat.count }}</span>
        </button>
      </div>
    </nav>

    <footer class="sidebar-footer">
      <span v-if="!collapsed" class="footer-version">v0.1.0</span>
      <div class="footer-actions">
        <button
          class="sidebar-icon-btn"
          type="button"
          :title="collapsed ? '系统设置' : '系统设置（外观主题 / 工具展示 / 软件授权）'"
          @mouseenter="showTooltip($event, '系统设置')"
          @mouseleave="hideTooltip"
          @click="emit('open-settings')"
        >
          <IconBase name="settings" :size="13" />
          <span v-if="!collapsed" class="btn-text">设置</span>
        </button>
      </div>
    </footer>

    <!-- 折叠状态下悬浮菜单名气泡 (Teleport 至 body，不受侧边栏 overflow 限制) -->
    <Teleport to="body">
      <Transition name="sidebar-tip-fade">
        <div
          v-if="tooltip.visible && collapsed"
          class="sidebar-floating-tooltip"
          :style="{ top: `${tooltip.top}px`, left: `${tooltip.left}px` }"
        >
          <span class="tooltip-text">{{ tooltip.text }}</span>
          <span v-if="tooltip.count !== null" class="tooltip-count">{{ tooltip.count }}</span>
        </div>
      </Transition>
    </Teleport>
  </aside>
</template>

<style scoped>
.sidebar-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  border-top: 1px solid var(--border);
  color: var(--text-dim);
  font-size: 11.5px;
}

.sidebar.collapsed .sidebar-footer {
  justify-content: center;
  padding: 10px 6px;
}

.sidebar.collapsed .sidebar-footer > span {
  display: none;
}

.footer-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.sidebar.collapsed .footer-actions {
  flex-direction: column;
  gap: 8px;
}

.sidebar-icon-btn,
.sidebar-theme-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--code-bg);
  color: var(--text-dim);
  font-size: 11.5px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.sidebar-icon-btn:hover,
.sidebar-theme-btn:hover {
  border-color: var(--accent);
  color: var(--text);
  background: var(--bg-elevated);
}

.theme-icon {
  font-size: 12px;
}

.brand-clickable {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  flex: 1;
  min-width: 0;
  transition: opacity 0.15s ease;
}

.brand-clickable:hover {
  opacity: 0.85;
}

.brand-toggle {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: inherit;
  opacity: 0.65;
  cursor: pointer;
}

.brand-toggle:hover {
  background: var(--code-bg);
  opacity: 1;
}

.sidebar.collapsed .nav-name,
.sidebar.collapsed .count,
.sidebar.collapsed .nav-group-title {
  display: none;
}

.sidebar.collapsed .nav-item {
  justify-content: center;
}

.nav-item.sub {
  padding-left: 26px;
}

/* 折叠模式下的悬浮菜单名气泡 */
.sidebar-floating-tooltip {
  position: fixed;
  transform: translateY(-50%);
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background-color: var(--bg-elevated);
  color: var(--text);
  border: 1px solid var(--border);
  box-shadow: 0 4px 18px rgba(0, 0, 0, 0.22);
  padding: 5px 10px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  pointer-events: none;
  z-index: 999999;
  line-height: 1.2;
}

.sidebar-floating-tooltip .tooltip-count {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text-dim);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.sidebar-tip-fade-enter-active,
.sidebar-tip-fade-leave-active {
  transition: opacity 0.12s ease, transform 0.12s ease;
}

.sidebar-tip-fade-enter-from,
.sidebar-tip-fade-leave-to {
  opacity: 0;
  transform: translateY(-50%) translateX(-4px);
}
</style>
