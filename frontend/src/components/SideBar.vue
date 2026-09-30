<script setup>
import IconBase from '@/components/IconBase.vue'
import AppLogo from '@/components/AppLogo.vue'
import {usePreferences} from '@/composables/usePreferences.js'

const {theme, toggleTheme} = usePreferences()

// 左侧分类导航：快捷视图（全部 / 收藏 / 最近）+ 收藏列表 + 分类分组。
// 分类骨架完全来自后端 tools.Categories，前端不硬编码任何分类信息。
defineProps({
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
      <button
          class="brand-toggle"
          type="button"
          :title="collapsed ? '展开导航' : '收起导航'"
          @click="emit('toggle-collapse')"
      >
        <IconBase :name="collapsed ? 'chevron' : 'back'" :size="14"/>
      </button>
    </header>

    <nav class="nav">
      <!-- 快捷视图 -->
      <div class="nav-group">
        <button
            :class="['nav-item', {active: mode === 'list' && listMode === 'all'}]"
            type="button"
            @click="emit('select', {mode: 'all'})"
        >
          <IconBase name="grid" :size="15"/>
          <span class="nav-name">全部工具</span>
          <span class="count">{{ navGroups.total }}</span>
        </button>

        <button
            :class="['nav-item', {active: mode === 'list' && listMode === 'favorites'}]"
            type="button"
            @click="emit('select', {mode: 'favorites'})"
        >
          <IconBase name="star" :size="15"/>
          <span class="nav-name">收藏</span>
          <span class="count">{{ favorites.length }}</span>
        </button>

        <button
            :class="['nav-item', {active: mode === 'list' && listMode === 'recent'}]"
            type="button"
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
            @click="emit('select', {mode: 'category', key: cat.key})"
        >
          <IconBase :name="cat.icon" :size="15"/>
          <span class="nav-name">{{ cat.name }}</span>
          <span class="count">{{ cat.count }}</span>
        </button>
      </div>
    </nav>

    <footer class="sidebar-footer">
      <span v-if="!collapsed">v0.1.0</span>
      <div class="footer-actions">
        <button
          class="sidebar-icon-btn"
          type="button"
          title="设置展示工具与分类"
          @click="emit('open-settings')"
        >
          <IconBase name="settings" :size="13" />
          <span v-if="!collapsed" class="btn-text">设置</span>
        </button>
        <button
          class="sidebar-theme-btn"
          type="button"
          :title="theme === 'dark' ? '当前为深色模式，点击切换为浅色模式' : '当前为浅色模式，点击切换为深色模式'"
          @click="toggleTheme"
        >
          <span class="theme-icon">{{ theme === 'dark' ? '🌙' : '☀️' }}</span>
          <span v-if="!collapsed" class="theme-text">{{ theme === 'dark' ? '深色' : '浅色' }}</span>
        </button>
      </div>
    </footer>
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
</style>
