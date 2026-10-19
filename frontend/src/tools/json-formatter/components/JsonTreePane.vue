<!-- JsonTreePane.vue: 右侧 JSON 交互树状视图与格式化代码预览面板组件，仿 Redis 客户端设计 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import JsonTreeNode from './JsonTreeNode.vue'
import { useToast } from '@/composables/useToast.js'
import '../styles/tree-pane.css'

const props = defineProps({
  parsedData: {
    type: [Object, Array, String, Number, Boolean, null],
    default: null,
  },
  isValid: {
    type: Boolean,
    default: false,
  },
  parseError: {
    type: String,
    default: '',
  },
  viewMode: {
    type: String,
    default: 'tree',
  },
  formattedText: {
    type: String,
    default: '',
  },
  collapsedPaths: {
    type: Object,
    default: () => new Set(),
  },
  searchQuery: {
    type: String,
    default: '',
  },
  hasInput: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:viewMode',
  'update:searchQuery',
  'toggle-path',
  'expand-all',
  'collapse-all',
  'copy',
  'sample',
])

const { showToast } = useToast()

function copyFormatted() {
  if (!props.formattedText) return
  navigator.clipboard.writeText(props.formattedText)
  showToast('已复制完整格式化 JSON 到剪贴板', 'success', 1600)
}
</script>

<template>
  <div class="json-pane json-tree-pane">
    <!-- 面板标题与视图切换工具栏 -->
    <div class="pane-header">
      <div class="pane-title-wrap">
        <IconBase name="braces" :size="15" class="pane-icon" />
        <span class="pane-title">JSON 可视化视图</span>

        <!-- 模式切换：树状 (Tree) / 代码 (Code) -->
        <div class="view-mode-tabs">
          <button
            :class="['mode-tab-btn', { active: viewMode === 'tree' }]"
            type="button"
            title="交互式树状结构层级展开视图"
            @click="$emit('update:viewMode', 'tree')"
          >
            <IconBase name="network" :size="12" />
            <span>树状视图</span>
          </button>
          <button
            :class="['mode-tab-btn', { active: viewMode === 'code' }]"
            type="button"
            title="美化后的只读代码视图"
            @click="$emit('update:viewMode', 'code')"
          >
            <IconBase name="code" :size="12" />
            <span>代码视图</span>
          </button>
        </div>
      </div>

      <!-- 右侧控制区 -->
      <div class="pane-actions">
        <!-- 树视图独占操作：搜索过滤与全部展开/折叠 -->
        <template v-if="viewMode === 'tree' && isValid">
          <div class="tree-search-box">
            <IconBase name="search" :size="12" class="search-icon" />
            <input
              :value="searchQuery"
              type="text"
              class="tree-search-input"
              placeholder="过滤属性或值..."
              @input="$emit('update:searchQuery', $event.target.value)"
            />
            <button
              v-if="searchQuery"
              class="search-clear-btn"
              type="button"
              title="清空搜索"
              @click="$emit('update:searchQuery', '')"
            >
              <IconBase name="close" :size="10" />
            </button>
          </div>

          <button
            class="pane-action-btn"
            type="button"
            title="展开所有层级节点"
            @click="$emit('expand-all')"
          >
            <span>全部展开</span>
          </button>
          <button
            class="pane-action-btn"
            type="button"
            title="折叠所有层级节点"
            @click="$emit('collapse-all')"
          >
            <span>全部折叠</span>
          </button>
        </template>

        <!-- 复制格式化完整结果 -->
        <button
          class="pane-action-btn primary"
          type="button"
          title="复制右侧格式化好的 JSON 文本"
          :disabled="!isValid"
          @click="copyFormatted"
        >
          <IconBase name="copy" :size="12" />
          <span>复制 JSON</span>
        </button>
      </div>
    </div>

    <!-- 面板主体内容区域 -->
    <div class="pane-body">
      <!-- 1. 未输入任何内容的引导空状态 -->
      <div v-if="!hasInput" class="empty-state-card">
        <div class="empty-icon-ring">
          <IconBase name="braces" :size="36" />
        </div>
        <h4 class="empty-title">等待输入待处理的 JSON 文本</h4>
        <p class="empty-desc">
          在左侧编辑器中粘贴或输入 JSON 代码，此处将实时生成可折叠交互的键值树形结构，支持路径提取与智能检索。
        </p>
        <button class="empty-sample-btn" type="button" @click="$emit('sample')">
          <IconBase name="sparkle" :size="13" />
          <span>填入体验示例数据</span>
        </button>
      </div>

      <!-- 2. JSON 语法解析失败引导卡片 -->
      <div v-else-if="!isValid" class="syntax-error-card">
        <div class="error-badge-icon">
          <IconBase name="alert" :size="24" />
        </div>
        <h4 class="error-card-title">JSON 语法错误，无法解析为树状结构</h4>
        <div class="error-card-message font-mono">
          {{ parseError || 'Unexpected token in JSON' }}
        </div>
        <div class="error-troubleshoot-tips">
          <div class="tip-heading">常见排查建议：</div>
          <ul>
            <li>检查属性名是否被双引号 <code>"key"</code> 正确包裹（JSON 不允许单引号或裸属性名）；</li>
            <li>检查对象或数组末尾是否存在多余的尾随逗号 <code>,</code>；</li>
            <li>检查大括号 <code>{}</code> 与中括号 <code>[]</code> 是否成对闭合；</li>
            <li>若包含反斜杠转义，可点击上方「去转义」尝试预处理。</li>
          </ul>
        </div>
      </div>

      <!-- 3. 有效 JSON：树状交互视图 (仿 Redis 设计) -->
      <div
        v-else-if="viewMode === 'tree'"
        class="tree-scroll-wrapper"
      >
        <div class="tree-root-container">
          <JsonTreeNode
            :value="parsedData"
            :collapsed-paths="collapsedPaths"
            path="$"
            :search-query="searchQuery"
            @toggle-path="$emit('toggle-path', $event)"
            @copy="(val, msg) => $emit('copy', val, msg)"
          />
        </div>
      </div>

      <!-- 4. 有效 JSON：代码纯文本视图 -->
      <div
        v-else-if="viewMode === 'code'"
        class="code-view-wrapper"
      >
        <textarea
          :value="formattedText"
          readonly
          class="formatted-code-textarea font-mono"
          spellcheck="false"
        ></textarea>
      </div>
    </div>
  </div>
</template>
