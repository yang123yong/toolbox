<!-- JsonToolbar.vue: JSON 格式化工具统一顶部操作栏，支持视图模式切换、格式化、压缩、折叠与属性过滤精准跳转 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  viewMode: {
    type: String,
    default: 'code',
  },
  indent: {
    type: Number,
    default: 2,
  },
  searchQuery: {
    type: String,
    default: '',
  },
  searchMatches: {
    type: Array,
    default: () => [],
  },
  currentMatchIndex: {
    type: Number,
    default: 0,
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
  'next-match',
  'prev-match',
  'format',
  'compact',
  'sort-keys',
  'repair',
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
      <!-- 视图模式切换：代码视图 vs 树状视图 (仿 Redis 风格，强制 nowrap 不折行) -->
      <div class="view-mode-toggle" title="切换视图展示模式">
        <button
          :class="['btn-toggle-item', { active: viewMode === 'code' }]"
          type="button"
          @click="$emit('update:viewMode', 'code')"
        >
          <IconBase name="code" :size="13" />
          <span>代码视图</span>
        </button>
        <button
          :class="['btn-toggle-item', { active: viewMode === 'tree' }]"
          type="button"
          @click="$emit('update:viewMode', 'tree')"
        >
          <IconBase name="braces" :size="13" />
          <span>树状视图</span>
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
        title="按对象 Key 字典序递归排序（保留大整数精度）"
        :disabled="!hasInput"
        @click="$emit('sort-keys')"
      >
        <span>Key 排序</span>
      </button>

      <button
        class="tb-btn ghost"
        type="button"
        title="自动修复单引号、注释、未加引号 Key 及尾逗号等非标准 JSON"
        :disabled="!hasInput"
        @click="$emit('repair')"
      >
        <span>宽松修复</span>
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
        title="去除反斜杠转义，若内容为 JSON 则自动格式化展开"
        :disabled="!hasInput"
        @click="$emit('unescape')"
      >
        <span>去转义</span>
      </button>

      <!-- 树状视图专属控制：折叠全部、展开全部与精准属性搜索自动定位跳转器 -->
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

        <!-- 属性搜索与即时定位跳转控件 -->
        <div class="search-filter-wrap" title="输入属性或键名，自动展开层级并平滑跳转聚焦">
          <IconBase name="search" :size="12" class="search-ico" />
          <input
            :value="searchQuery"
            type="text"
            class="search-filter-input font-mono"
            placeholder="搜索属性并自动跳转..."
            @input="$emit('update:searchQuery', $event.target.value)"
            @keydown.enter.exact.prevent="$emit('next-match')"
            @keydown.shift.enter.prevent="$emit('prev-match')"
          />
          <div v-if="searchQuery.trim()" class="search-actions">
            <span :class="['match-counter', { 'no-match': searchMatches.length === 0 }]">
              {{ searchMatches.length > 0 ? `${currentMatchIndex + 1}/${searchMatches.length}` : '无匹配' }}
            </span>
            <button
              class="btn-search-nav"
              type="button"
              title="跳转至上一个匹配项 (Shift + Enter)"
              :disabled="searchMatches.length <= 1"
              @click="$emit('prev-match')"
            >
              ▲
            </button>
            <button
              class="btn-search-nav"
              type="button"
              title="跳转至下一个匹配项 (Enter)"
              :disabled="searchMatches.length <= 1"
              @click="$emit('next-match')"
            >
              ▼
            </button>
            <button
              class="btn-clear-search"
              type="button"
              title="清空搜索"
              @click="$emit('update:searchQuery', '')"
            >
              ×
            </button>
          </div>
        </div>
      </template>
    </div>

    <!-- 右侧辅助组：复制、示例、清空与语法状态指标 -->
    <div class="toolbar-right-group">
      <slot name="extra"/>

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
        <span
          v-if="stats.hasLargeInteger"
          class="stat-pill font-mono"
          title="检测到超 53 位大整数，格式化/压缩/Key排序由 Go 后端无损保真处理"
        >
          64位整数保真
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
@import '../styles/json-toolbar.css';
</style>
