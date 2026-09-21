<script setup>
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  tabs: {
    type: Array,
    default: () => [],
  },
  activeId: {
    type: String,
    default: 'home',
  },
})

const emit = defineEmits(['select', 'close', 'close-others', 'close-all'])
</script>

<template>
  <nav class="tab-bar" aria-label="工具标签栏">
    <div class="tab-scroll-container">
      <!-- 固定主页标签 -->
      <button
        type="button"
        class="tab-item tab-home"
        :class="{ active: activeId === 'home' }"
        title="返回工具箱主页"
        @click="$emit('select', 'home')"
      >
        <IconBase name="grid" :size="14" />
        <span class="tab-title">主页</span>
      </button>

      <!-- 动态工具标签 -->
      <div
        v-for="tab in tabs"
        :key="tab.id"
        class="tab-item"
        :class="{ active: activeId === tab.id }"
        :title="tab.name"
        @click="$emit('select', tab.id)"
        @click.middle.stop="$emit('close', tab.id)"
      >
        <span class="tab-icon">
          <IconBase :name="tab.icon || 'box'" :size="14" />
        </span>
        <span class="tab-title">{{ tab.name }}</span>
        <button
          type="button"
          class="tab-close-btn"
          title="关闭标签 (Ctrl+W)"
          @click.stop="$emit('close', tab.id)"
        >
          <svg
            width="10"
            height="10"
            viewBox="0 0 10 10"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
            style="display: block; pointer-events: none;"
          >
            <path
              d="M2 2L8 8M8 2L2 8"
              stroke="currentColor"
              stroke-width="1.6"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
    </div>

    <!-- 右侧工具辅助操作区 -->
    <div v-if="tabs.length > 0" class="tab-actions">
      <span class="tab-count-badge" :title="`当前打开了 ${tabs.length} 个工具标签`">
        {{ tabs.length }}
      </span>
      <button
        v-if="tabs.length > 1"
        type="button"
        class="tab-action-btn"
        title="关闭全部工具标签"
        @click="$emit('close-all')"
      >
        全部关闭
      </button>
    </div>
  </nav>
</template>

<style scoped>
.tab-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 38px;
  background-color: var(--bg-panel);
  border-bottom: 1px solid var(--border);
  user-select: none;
  flex-shrink: 0;
  padding: 0 12px 0 8px;
  gap: 8px;
  overflow: hidden;
}

.tab-scroll-container {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 100%;
  overflow-x: auto;
  scrollbar-width: none; /* Firefox */
}

.tab-scroll-container::-webkit-scrollbar {
  display: none; /* Chrome / Safari */
}

.tab-item {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  font-size: 12.5px;
  color: var(--text);
  font-weight: 500;
  background: transparent;
  border: 1px solid transparent;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
  max-width: 180px;
}

.tab-item:hover {
  background-color: var(--bg-elevated);
  color: var(--accent);
}

.tab-item.active {
  background-color: var(--bg);
  color: var(--text);
  border-color: var(--border);
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.12);
  font-weight: 600;
}

.tab-item.active .tab-icon {
  color: var(--accent);
}

.tab-home {
  padding: 0 10px 0 8px !important;
  font-weight: 500;
}

.tab-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--text-dim);
  flex-shrink: 0;
}

.tab-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tab-close-btn {
  all: unset;
  box-sizing: border-box !important;
  display: inline-flex !important;
  align-items: center !important;
  justify-content: center !important;
  width: 18px !important;
  height: 18px !important;
  min-width: 18px !important;
  min-height: 18px !important;
  padding: 0 !important;
  margin: 0 0 0 5px !important;
  border: none !important;
  border-radius: 4px !important;
  background: var(--code-bg) !important;
  color: var(--text-dim) !important;
  cursor: pointer !important;
  flex-shrink: 0 !important;
  transition: all 0.15s ease !important;
}

.tab-item:hover .tab-close-btn {
  color: var(--text) !important;
  background: var(--border-strong) !important;
}

.tab-item.active .tab-close-btn {
  color: var(--text) !important;
  background: var(--code-bg) !important;
}

.tab-close-btn:hover {
  background-color: #ef4444 !important;
  color: #ffffff !important;
}

.tab-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.tab-count-badge {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 10px;
  background-color: var(--code-bg);
  border: 1px solid var(--border);
  color: var(--text);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.tab-action-btn {
  font-size: 11.5px;
  color: var(--text);
  font-weight: 500;
  background: var(--code-bg);
  border: 1px solid var(--border);
  cursor: pointer;
  padding: 3px 8px;
  border-radius: 4px;
  transition: all 0.15s ease;
}

.tab-action-btn:hover {
  color: #ff6b6b;
  border-color: rgba(239, 68, 68, 0.4);
  background-color: rgba(239, 68, 68, 0.1);
}
</style>
