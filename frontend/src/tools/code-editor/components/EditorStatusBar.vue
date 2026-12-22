<!-- EditorStatusBar.vue: 编辑器底部状态栏 (光标行列、选区字数、编码选择器、换行符选择器、语法高亮选择器) -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  activeTab: { type: Object, default: () => null },
  isReadOnly: { type: Boolean, default: false },
})

const emit = defineEmits([
  'change-encoding',
  'change-line-ending',
  'change-language',
])

// 编码选项列表（与后端 encoding.go 常量严格一致）
const encodings = ['UTF-8', 'UTF-8 BOM', 'GBK', 'GB18030', 'UTF-16 LE', 'UTF-16 BE']

// 换行符选项
const lineEndings = [
  { label: 'CRLF (Windows)', value: 'CRLF' },
  { label: 'LF (Unix/Linux)', value: 'LF' },
  { label: 'CR (Classic Mac)', value: 'CR' },
]

// 语法语言选项列表
const languages = [
  { label: '纯文本 (Plain Text)', value: 'plaintext' },
  { label: 'JavaScript / TypeScript', value: 'javascript' },
  { label: 'Python', value: 'python' },
  { label: 'Go', value: 'go' },
  { label: 'JSON', value: 'json' },
  { label: 'HTML / XML / Vue', value: 'html' },
  { label: 'CSS / SCSS / Less', value: 'css' },
  { label: 'Markdown', value: 'markdown' },
  { label: 'SQL', value: 'sql' },
  { label: 'YAML', value: 'yaml' },
  { label: 'Shell / Bash', value: 'shell' },
  { label: 'INI / Properties / .env', value: 'ini' },
  { label: 'TOML', value: 'toml' },
  { label: 'Dockerfile', value: 'dockerfile' },
  { label: 'Nginx 配置', value: 'nginx' },
  { label: '日志 (Log)', value: 'log' },
]

// 把历史/别名语言值映射到下拉框中的标准选项
const LANGUAGE_VALUE_ALIASES = {
  xml: 'html',
  svg: 'html',
  vue: 'html',
  js: 'javascript',
  ts: 'javascript',
  typescript: 'javascript',
  py: 'python',
  yml: 'yaml',
  sh: 'shell',
  bash: 'shell',
  zsh: 'shell',
  properties: 'ini',
  conf: 'ini',
  env: 'ini',
  dotenv: 'ini',
  docker: 'dockerfile',
  logs: 'log',
}

const languageValue = computed(() => {
  const raw = String(props.activeTab?.language || 'plaintext').toLowerCase()
  return LANGUAGE_VALUE_ALIASES[raw] || raw
})

// 格式化文件大小
const formattedSize = computed(() => {
  const bytes = props.activeTab?.size || 0
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
})
</script>

<template>
  <div class="editor-statusbar-container">
    <!-- 左侧：读写模式、光标行列、字符数、文件大小 -->
    <div class="statusbar-left">
      <!-- 读写保护指示 -->
      <span class="status-chip" :class="{ 'is-readonly': isReadOnly }">
        <IconBase :name="isReadOnly ? 'lock' : 'unlock'" :size="11" />
        <span>{{ isReadOnly ? '只读' : '可编辑' }}</span>
      </span>

      <!-- 光标行列指示 -->
      <span class="status-item mono">
        第 {{ activeTab?.cursor?.line || 1 }} 行，第 {{ activeTab?.cursor?.col || 1 }} 列
      </span>

      <!-- 选区字数统计 -->
      <span v-if="activeTab?.cursor?.selectedLength > 0" class="status-item selection-chip mono">
        已选 {{ activeTab.cursor.selectedLength }} 字符
      </span>

      <span class="statusbar-sep">|</span>

      <!-- 总行数与字符数 -->
      <span class="status-item mono">
        共 {{ activeTab?.totalLines || 1 }} 行，{{ activeTab?.totalChars || 0 }} 字符
      </span>

      <!-- 文件大小 -->
      <span v-if="activeTab?.size > 0" class="status-item mono">
        ({{ formattedSize }})
      </span>
    </div>

    <!-- 右侧：换行符选择、编码选择、语法高亮选择 -->
    <div class="statusbar-right">
      <!-- 换行符选择器 -->
      <div class="statusbar-select-wrap" title="切换换行符格式">
        <span class="select-label">换行:</span>
        <select
          :value="activeTab?.lineEnding || 'CRLF'"
          class="status-select"
          @change="emit('change-line-ending', $event.target.value)"
        >
          <option v-for="le in lineEndings" :key="le.value" :value="le.value">
            {{ le.label }}
          </option>
        </select>
      </div>

      <span class="statusbar-sep">|</span>

      <!-- 编码格式选择器 -->
      <div class="statusbar-select-wrap" title="切换文本编码 (支持 GBK / UTF-8 无损识别)">
        <span class="select-label">编码:</span>
        <select
          :value="activeTab?.encoding || 'UTF-8'"
          class="status-select"
          @change="emit('change-encoding', $event.target.value)"
        >
          <option v-for="enc in encodings" :key="enc" :value="enc">
            {{ enc }}
          </option>
        </select>
      </div>

      <span class="statusbar-sep">|</span>

      <!-- 语法高亮选择器 -->
      <div class="statusbar-select-wrap" title="切换语法高亮规则">
        <IconBase name="code" :size="11" class="lang-icon" />
        <select
          :value="languageValue"
          class="status-select"
          @change="emit('change-language', $event.target.value)"
        >
          <option v-for="lang in languages" :key="lang.value" :value="lang.value">
            {{ lang.label }}
          </option>
        </select>
      </div>
    </div>
  </div>
</template>

