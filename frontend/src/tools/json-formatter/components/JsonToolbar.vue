<!-- JsonToolbar.vue: JSON 格式化工具统一顶部操作栏，支持视图模式切换、格式化、压缩、转义、节点折叠与属性过滤 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  viewMode: {
    type: String,
    default: 'tree',
  },
  indent: {
    type: Number,
    default: 2,
  },
  searchQuery: {
    type: String,
    default: '',
  },
  isValid: {
    type: Boolean,
    default: false,
  },
  parseError: {
    type: String,
    default: '',
  },
  stats: {
    type: Object,
    required: true,
  },
  hasInput: {
    type: Boolean,
    default: false,
  },
})

defineEmits([
  'update:viewMode',
  'update:indent',
  'update:searchQuery',
  'format',
  'compact',
  'escape',
  'unescape',
  'expand-all',
  'collapse-all',
  'copy',
  'sample',
  'clear',
])
</script>

<template>
  <div class="json-toolbar-container">
    <!-- 左侧操作组：视图切换与主要编辑动作 -->
    <div class="toolbar-left-group">
      <!-- 视图模式切换：树状视图 vs 代码视图 (仿 Redis 风格，强制 nowrap 不折行) -->
      <div class="view-mode-toggle" title="切换视图展示模式">
        <button
          :class="['btn-toggle-item', { active: viewMode === 'tree' }]"
          type="button"
          @click="$emit('update:viewMode', 'tree')"
        >
          <IconBase name="braces" :size="13" />
          <span>树状视图</span>
        </button>
        <button
          :class="['btn-toggle-item', { active: viewMode === 'code' }]"
          type="button"
          @click="$emit('update:viewMode', 'code')"
        >
          <IconBase name="code" :size="13" />
          <span>代码视图</span>
        </button>
      </div>

      <div class="toolbar-divider"></div>

      <!-- 缩进控制 -->
      <label class="toolbar-inline-select" title="设置格式化时的缩进空格数">
        <span class="select-label">缩进:</span>
        <select
          :value="indent"
          class="custom-select"
          @change="$emit('update:indent', Number($event.target.value))"
        >
          <option :value="2">2 空格</option>
          <option :value="4">4 空格</option>
        </select>
      </label>

      <button
        class="tb-btn primary"
        type="button"
        title="格式化并排版 JSON (快捷键: Ctrl/Cmd + Enter)"
        :disabled="!hasInput"
        @click="$emit('format')"
      >
        <IconBase name="code" :size="13" />
        <span>格式化</span>
      </button>

      <button
        class="tb-btn"
        type="button"
        title="压缩去除所有多余换行与空格"
        :disabled="!hasInput"
        @click="$emit('compact')"
      >
        <IconBase name="lightning" :size="13" />
        <span>压缩紧凑</span>
      </button>

      <button
        class="tb-btn ghost"
        type="button"
        title="将 JSON 字符串双引号与换行转义"
        :disabled="!hasInput"
        @click="$emit('escape')"
      >
        <span>转义</span>
      </button>

      <button
        class="tb-btn ghost"
        type="button"
        title="去除多余的反斜杠转义"
        :disabled="!hasInput"
        @click="$emit('unescape')"
      >
        <span>去转义</span>
      </button>

      <!-- 树状视图专属控制：折叠全部、展开全部与快速属性过滤搜索 -->
      <template v-if="viewMode === 'tree' && hasInput && isValid">
        <div class="toolbar-divider"></div>

        <button
          class="tb-btn ghost"
          type="button"
          title="展开所有层级复合节点"
          @click="$emit('expand-all')"
        >
          <IconBase name="chevron-down" :size="13" />
          <span>全部展开</span>
        </button>

        <button
          class="tb-btn ghost"
          type="button"
          title="折叠所有层级复合节点"
          @click="$emit('collapse-all')"
        >
          <IconBase name="chevron-up" :size="13" />
          <span>全部折叠</span>
        </button>

        <div class="search-filter-wrap">
          <IconBase name="search" :size="12" class="search-ico" />
          <input
            :value="searchQuery"
            type="text"
            class="search-filter-input font-mono"
            placeholder="过滤属性/键名..."
            @input="$emit('update:searchQuery', $event.target.value)"
          />
          <button
            v-if="searchQuery"
            class="btn-clear-search"
            type="button"
            title="清空搜索"
            @click="$emit('update:searchQuery', '')"
          >
            ×
          </button>
        </div>
      </template>
    </div>

    <!-- 右侧辅助组：复制、示例、清空与语法状态指标 -->
    <div class="toolbar-right-group">
      <button
        class="tb-btn"
        type="button"
        title="复制当前完整的 JSON 内容到剪贴板"
        :disabled="!hasInput"
        @click="$emit('copy')"
      >
        <IconBase name="copy" :size="13" />
        <span>复制 JSON</span>
      </button>

      <button
        class="tb-btn ghost"
        type="button"
        title="填入丰富示例数据体验功能"
        @click="$emit('sample')"
      >
        <IconBase name="sparkle" :size="13" />
        <span>示例</span>
      </button>

      <button
        class="tb-btn ghost danger"
        type="button"
        title="清空当前输入与状态"
        :disabled="!hasInput"
        @click="$emit('clear')"
      >
        <IconBase name="trash" :size="13" />
        <span>清空</span>
      </button>

      <!-- 语法合法性指标与节点数据统计 -->
      <div v-if="hasInput" class="status-indicator-box">
        <span
          :class="['status-pill', isValid ? 'status-valid' : 'status-invalid']"
          :title="isValid ? 'JSON 语法校验通过' : parseError"
        >
          <IconBase :name="isValid ? 'check' : 'alert'" :size="12" />
          <span>{{ isValid ? 'JSON 合法' : '语法错误' }}</span>
        </span>

        <span v-if="isValid" class="stat-pill font-mono">
          {{ stats.type }} | {{ stats.nodes }} 节点 | {{ stats.bytes }} B
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.json-toolbar-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  gap: 12px;
  flex-wrap: wrap;
}

.toolbar-left-group,
.toolbar-right-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

/* 仿 Redis 键详情样式的单选分段控制器，杜绝按钮内部垂直断行 */
.view-mode-toggle {
  display: inline-flex;
  align-items: center;
  background: var(--bg-hover, #f0f2f5);
  padding: 2px;
  border-radius: 6px;
  border: 1px solid var(--border-color, #cbd5e1);
  height: 28px;
  box-sizing: border-box;
  flex-shrink: 0;
}

.btn-toggle-item {
  background: none;
  border: none;
  height: 22px;
  padding: 0 10px;
  font-size: 12px;
  color: var(--text-secondary, #64748b);
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s ease;
  white-space: nowrap;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  line-height: 1;
}

.btn-toggle-item:hover {
  color: var(--text-primary, #0f172a);
}

.btn-toggle-item.active {
  background: var(--bg-primary, #ffffff);
  color: var(--brand-primary, #3b82f6);
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.toolbar-inline-select {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text-secondary, #475569);
  white-space: nowrap;
}

.custom-select {
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #0f172a);
  font-size: 12px;
  cursor: pointer;
  outline: none;
  height: 28px;
  box-sizing: border-box;
}

.toolbar-divider {
  width: 1px;
  height: 18px;
  background: var(--border-color, rgba(0, 0, 0, 0.1));
  margin: 0 2px;
  flex-shrink: 0;
}

/* 属性搜索过滤输入框 */
.search-filter-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.search-ico {
  position: absolute;
  left: 8px;
  color: var(--text-dim, #94a3b8);
  pointer-events: none;
}

.search-filter-input {
  height: 28px;
  padding: 0 24px 0 26px;
  border: 1px solid var(--border-color, #cbd5e1);
  border-radius: 4px;
  font-size: 12px;
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #0f172a);
  outline: none;
  width: 140px;
  transition: all 0.15s ease;
  box-sizing: border-box;
}

.search-filter-input:focus {
  width: 180px;
  border-color: #3b82f6;
  box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.15);
}

.btn-clear-search {
  position: absolute;
  right: 6px;
  background: none;
  border: none;
  color: var(--text-dim, #94a3b8);
  font-size: 14px;
  cursor: pointer;
  line-height: 1;
  padding: 0 2px;
}

.btn-clear-search:hover {
  color: var(--text-primary, #0f172a);
}

.status-indicator-box {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 11.5px;
  font-weight: 500;
  line-height: 1;
  white-space: nowrap;
}

.status-pill.status-valid {
  background: rgba(16, 185, 129, 0.12);
  color: #059669;
  border: 1px solid rgba(16, 185, 129, 0.25);
}

.status-pill.status-invalid {
  background: rgba(239, 68, 68, 0.12);
  color: #dc2626;
  border: 1px solid rgba(239, 68, 68, 0.25);
}

.stat-pill {
  font-size: 11.5px;
  color: var(--text-dim, #64748b);
  background: var(--bg-hover, rgba(0, 0, 0, 0.04));
  border: 1px solid var(--border-color, rgba(0, 0, 0, 0.08));
  padding: 4px 8px;
  border-radius: 4px;
  white-space: nowrap;
}

/* 暗黑模式自适应 */
:global(html[data-theme="dark"] .view-mode-toggle) {
  background: #1e293b;
  border-color: rgba(255, 255, 255, 0.12);
}

:global(html[data-theme="dark"] .btn-toggle-item) {
  color: #94a3b8;
}

:global(html[data-theme="dark"] .btn-toggle-item:hover) {
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .btn-toggle-item.active) {
  background: #0f172a;
  color: #38bdf8;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
}

:global(html[data-theme="dark"] .custom-select),
:global(html[data-theme="dark"] .search-filter-input) {
  border-color: rgba(255, 255, 255, 0.15);
  background: #1e293b;
  color: #f1f5f9;
}

:global(html[data-theme="dark"] .toolbar-divider) {
  background: rgba(255, 255, 255, 0.12);
}

:global(html[data-theme="dark"] .status-pill.status-valid) {
  background: rgba(16, 185, 129, 0.18);
  color: #34d399;
  border-color: rgba(16, 185, 129, 0.3);
}

:global(html[data-theme="dark"] .status-pill.status-invalid) {
  background: rgba(239, 68, 68, 0.18);
  color: #f87171;
  border-color: rgba(239, 68, 68, 0.3);
}

:global(html[data-theme="dark"] .stat-pill) {
  background: rgba(255, 255, 255, 0.06);
  border-color: rgba(255, 255, 255, 0.1);
  color: #94a3b8;
}
</style>
