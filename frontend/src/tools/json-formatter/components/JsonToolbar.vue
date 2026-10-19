<!-- JsonToolbar.vue: JSON 格式化工具顶部统一操作栏，提供缩进控制、格式化、压缩、转义与校验状态指标 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  indent: {
    type: Number,
    default: 2,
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
  'update:indent',
  'format',
  'compact',
  'escape',
  'unescape',
  'sample',
  'clear',
])
</script>

<template>
  <div class="json-toolbar-container">
    <!-- 左侧快捷动作组 -->
    <div class="toolbar-left-group">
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

      <div class="toolbar-divider"></div>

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

      <button
        class="tb-btn ghost"
        type="button"
        title="填入丰富示例数据体验功能"
        @click="$emit('sample')"
      >
        <IconBase name="sparkle" :size="13" />
        <span>填入示例</span>
      </button>

      <button
        class="tb-btn ghost danger"
        type="button"
        title="清空当前输入与预览结果"
        :disabled="!hasInput"
        @click="$emit('clear')"
      >
        <IconBase name="trash" :size="13" />
        <span>清空</span>
      </button>
    </div>

    <!-- 右侧状态指标胶囊 -->
    <div class="toolbar-right-group">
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

.toolbar-inline-select {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--text-secondary, #475569);
  margin-right: 4px;
}

.custom-select {
  padding: 4px 8px;
  border-radius: 4px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: var(--bg-primary, #ffffff);
  color: var(--text-primary, #0f172a);
  font-size: 12px;
  cursor: pointer;
  outline: none;
}

.toolbar-divider {
  width: 1px;
  height: 18px;
  background: var(--border-color, rgba(0, 0, 0, 0.1));
  margin: 0 2px;
}

.status-indicator-box {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: 12px;
  font-size: 11.5px;
  font-weight: 500;
  line-height: 1;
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
  padding: 3px 8px;
  border-radius: 4px;
}

/* 暗黑模式自适应 */
:global(html[data-theme="dark"] .custom-select) {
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
