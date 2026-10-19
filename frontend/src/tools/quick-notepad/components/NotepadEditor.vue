<!-- 快捷记事本文本/Markdown 编辑视口与分屏预览容器组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeFile: {
    type: Object,
    default: null,
  },
  viewMode: {
    type: String,
    default: 'edit',
  },
  breadcrumbPath: {
    type: Array,
    default: () => [],
  },
  lineCount: {
    type: Number,
    default: 1,
  },
  lineNumbersText: {
    type: String,
    default: '1\n',
  },
  canUndo: {
    type: Boolean,
    default: false,
  },
  canRedo: {
    type: Boolean,
    default: false,
  },
  copied: {
    type: Boolean,
    default: false,
  },
  parsedMarkdownHtml: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'undo',
  'redo',
  'insert-snippet',
  'editor-input',
  'editor-keydown',
  'sync-scroll',
  'flush-save',
  'preview-click',
  'copy-content',
  'export-file',
  'open-delete-modal',
])

const editorTextarea = defineModel('editorTextarea')
const lineNumbersEl = defineModel('lineNumbersEl')
const previewContainerEl = defineModel('previewContainerEl')
</script>

<template>
  <main v-if="activeFile" class="editor-container">
    <slot name="tabs" />

    <!-- 头部面包屑与操作 -->
    <header class="editor-header">
      <div class="breadcrumb">
        <span v-for="(p, i) in breadcrumbPath" :key="i" class="bc-item">
          <span v-if="i > 0" class="bc-sep">/</span>
          {{ p }}
        </span>
      </div>

      <!-- 快捷模版与协同操作 -->
      <div class="header-actions">
        <div class="template-group">
          <button
            class="ghost micro-btn"
            type="button"
            :disabled="!canUndo"
            title="撤回 (Ctrl+Z)"
            @click="emit('undo')"
          >
            <IconBase name="undo" :size="12" />
            <span>撤回</span>
          </button>
          <button
            class="ghost micro-btn"
            type="button"
            :disabled="!canRedo"
            title="重做 (Ctrl+Y / Ctrl+Shift+Z)"
            @click="emit('redo')"
          >
            <IconBase name="redo" :size="12" />
            <span>重做</span>
          </button>
          <button class="ghost micro-btn" type="button" @click="emit('insert-snippet', 'timestamp')">
            <IconBase name="clock" :size="12" />
            <span>时间戳</span>
          </button>
          <button class="ghost micro-btn" type="button" @click="emit('insert-snippet', 'json')">
            <IconBase name="braces" :size="12" />
            <span>JSON</span>
          </button>
          <button class="ghost micro-btn" type="button" @click="emit('insert-snippet', 'curl')">
            <IconBase name="terminal" :size="12" />
            <span>Curl</span>
          </button>
          <button class="ghost micro-btn" type="button" @click="emit('insert-snippet', 'cron')">
            <IconBase name="clock" :size="12" />
            <span>Cron</span>
          </button>
          <button class="ghost micro-btn" type="button" @click="emit('insert-snippet', 'code')">
            <IconBase name="code" :size="12" />
            <span>代码块</span>
          </button>
        </div>
      </div>
    </header>

    <!-- 编辑与分屏预览区 -->
    <div class="editor-workspace" :class="viewMode">
      <!-- 源码编辑区 -->
      <div v-show="viewMode === 'edit' || viewMode === 'split'" class="edit-pane">
        <pre :ref="(el) => (lineNumbersEl = el)" class="line-numbers font-mono">{{ lineNumbersText }}</pre>
        <textarea
          :ref="(el) => (editorTextarea = el)"
          v-model="activeFile.content"
          class="code-textarea"
          placeholder="在此记录代码、命令或 Markdown 笔记..."
          spellcheck="false"
          @input="emit('editor-input', $event)"
          @keydown="emit('editor-keydown', $event)"
          @scroll="emit('sync-scroll')"
          @blur="emit('flush-save')"
        ></textarea>
      </div>

      <!-- Markdown 实时预览区 -->
      <div
        v-if="viewMode === 'preview' || viewMode === 'split'"
        :ref="(el) => (previewContainerEl = el)"
        class="preview-pane"
        @click="emit('preview-click', $event)"
        v-html="parsedMarkdownHtml"
      ></div>
    </div>

    <!-- 底部状态栏 -->
    <footer class="editor-footer">
      <div class="stats">
        <span class="stat-text">字符数: {{ (activeFile.content || '').length }}</span>
        <span class="sep">|</span>
        <span class="stat-text">行数: {{ lineCount }}</span>
        <span class="sep">|</span>
        <span class="stat-text">更新于: {{ activeFile.updatedAt }}</span>
      </div>
      <div class="actions">
        <button class="ghost" type="button" @click="emit('copy-content')">
          <IconBase :name="copied ? 'check' : 'copy'" :size="13" />
          <span>{{ copied ? '已复制' : '复制全文' }}</span>
        </button>
        <button class="ghost" type="button" @click="emit('export-file', 'txt')">
          <IconBase name="download" :size="13" />
          <span>导出 .txt</span>
        </button>
        <button class="ghost" type="button" @click="emit('export-file', 'md')">
          <IconBase name="download" :size="13" />
          <span>导出 .md</span>
        </button>
        <button class="ghost danger-btn" type="button" @click="emit('open-delete-modal', activeFile.id, 'soft')">
          <IconBase name="trash" :size="13" />
          <span>移入回收站</span>
        </button>
      </div>
    </footer>
  </main>

  <main v-else class="editor-empty">
    <p class="empty-tip">请选择文件查看，或在左侧侧边栏右键新建笔记/目录</p>
  </main>
</template>
