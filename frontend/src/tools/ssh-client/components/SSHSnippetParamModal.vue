<!-- SSHSnippetParamModal.vue: 动态指令参数填写、实时预览与确认注入弹窗 -->
<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  snippet: { type: Object, default: () => null },
})

const emit = defineEmits(['close', 'paste', 'run'])

const paramValues = ref({})
const firstInputRef = ref(null)

// 提取指令中的变量列表
const params = computed(() => {
  if (!props.snippet?.command) return []
  const regex = /\{\{\s*([^}]+?)\s*\}\}/g
  const list = []
  let m
  while ((m = regex.exec(props.snippet.command)) !== null) {
    const key = m[1].trim()
    if (key && !list.includes(key)) list.push(key)
  }
  return list
})

// 监听弹窗打开，初始化变量键值对
watch(
  () => props.snippet,
  (newSnippet) => {
    if (!newSnippet) return
    const values = {}
    params.value.forEach((p) => {
      values[p] = ''
    })
    paramValues.value = values

    nextTick(() => {
      firstInputRef.value?.focus()
    })
  },
  { immediate: true }
)

// 实时渲染替换后的完整指令
const resolvedCommand = computed(() => {
  if (!props.snippet?.command) return ''
  return props.snippet.command.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (_, varName) => {
    const key = varName.trim()
    const val = paramValues.value[key]
    return val !== undefined && val !== '' ? val : `{{${key}}}`
  })
})

// 默认点击行为：仅填入命令行（符合用户指定要求）
function handlePaste() {
  emit('paste', resolvedCommand.value)
  emit('close')
}

// 立即发送并回车执行
function handleRun() {
  emit('run', resolvedCommand.value)
  emit('close')
}
</script>

<template>
  <div v-if="visible && snippet" class="ssh-modal-backdrop" @click.self="emit('close')">
    <div class="ssh-modal-card" style="max-width: 500px">
      <!-- 弹窗头部 -->
      <div class="ssh-modal-header">
        <div class="header-title-wrap">
          <div class="modal-badge-icon">
            <IconBase name="code" :size="15" />
          </div>
          <span class="modal-title">填写指令参数</span>
        </div>
        <button class="modal-close-btn" type="button" title="关闭" @click="emit('close')">
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <!-- 弹窗主体内容 -->
      <div class="ssh-modal-body">
        <!-- 指令概要卡片 -->
        <div class="param-snippet-info">
          <div class="param-snippet-title">{{ snippet.title }}</div>
          <div v-if="snippet.description" class="param-snippet-desc">
            {{ snippet.description }}
          </div>
        </div>

        <!-- 变量输入表单 -->
        <div v-for="(p, idx) in params" :key="p" class="form-item">
          <label class="form-label required">{{ p }}</label>
          <input
            :ref="idx === 0 ? (el) => (firstInputRef = el) : null"
            v-model="paramValues[p]"
            type="text"
            class="ssh-input"
            style="font-family: monospace"
            :placeholder="`请输入 ${p} 的值...`"
            @keydown.enter="handlePaste"
          />
        </div>

        <!-- 实时指令预览框 -->
        <div class="form-item">
          <label class="form-label">实时预览指令 (将注入当前终端):</label>
          <div class="param-command-preview">
            {{ resolvedCommand }}
          </div>
        </div>
      </div>

      <!-- 弹窗底部操作按钮 -->
      <div class="ssh-modal-footer">
        <button class="ssh-btn cancel-btn" type="button" @click="emit('close')">取消</button>

        <div class="footer-right-btns">
          <!-- 默认主按钮：仅填入命令行 -->
          <button
            class="ssh-btn primary-btn"
            type="button"
            title="将指令填入终端命令行（不带回车，供人工核对）"
            @click="handlePaste"
          >
            <IconBase name="terminal" :size="13" />
            <span>填入命令行 (Enter)</span>
          </button>

          <!-- 立即执行 -->
          <button
            class="ssh-btn run-btn"
            type="button"
            title="向终端发送并立即执行"
            @click="handleRun"
          >
            <IconBase name="lightning" :size="13" />
            <span>立即执行</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
