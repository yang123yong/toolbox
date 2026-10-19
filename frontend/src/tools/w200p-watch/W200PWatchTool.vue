<!-- W200PWatchTool.vue: 欧孚 W200P 腕表协议主入口组件，装配解析面板与构建下发面板 -->
<script setup>
import { onUnmounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import WatchParserPanel from './components/WatchParserPanel.vue'
import WatchBuilderPanel from './components/WatchBuilderPanel.vue'
import { useWatchParser } from './composables/useWatchParser.js'
import { useWatchBuilder } from './composables/useWatchBuilder.js'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import './styles/w200p-watch.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const TABS = [
  { key: 'parse', label: '报文解析' },
  { key: 'build', label: '报文构建/下发' },
]

const currentTab = ref('parse')
const loading = ref(false)
const error = ref('')
const copiedKey = ref('')

const { state: runner, run } = useToolRunner('w200p-watch')
const { copy } = useClipboard()

let copyTimer = null
async function handleCopy(text, key = 'default') {
  if (!text) return
  const ok = await copy(text, '已复制到剪贴板')
  if (ok) {
    copiedKey.value = key
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copiedKey.value = ''
    }, 1800)
  }
}

onUnmounted(() => {
  if (copyTimer) clearTimeout(copyTimer)
})

async function callTool(action, params = {}) {
  loading.value = true
  error.value = ''
  copiedKey.value = ''

  const result = await run({ action, ...params }, action === 'parse' ? '解析完成' : '构建完成')
  if (runner.error) {
    error.value = runner.error
  }
  loading.value = false
  return result
}

// 1. 报文解析逻辑
const {
  parseInput,
  parsedPackets,
  samples,
  doParse,
  fillSample,
  resetParse,
} = useWatchParser(callTool)

// 2. 报文构建逻辑
const {
  build,
  builtResult,
  msgOptions,
  doBuild,
} = useWatchBuilder(callTool)
</script>

<template>
  <ToolLayout
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    :tool="tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <button
        v-for="t in TABS"
        :key="t.key"
        type="button"
        class="tab"
        :class="{ active: currentTab === t.key }"
        @click="currentTab = t.key"
      >
        {{ t.label }}
      </button>
    </template>

    <div class="w200p-container">
      <p v-if="error" class="tip tip-error">{{ error }}</p>

      <!-- 1. 报文解析面板 -->
      <WatchParserPanel
        v-if="currentTab === 'parse'"
        v-model:parse-input="parseInput"
        :loading="loading"
        :parsed-packets="parsedPackets"
        :samples="samples"
        :copied-key="copiedKey"
        @parse="doParse"
        @reset="resetParse"
        @fill-sample="fillSample"
        @copy="handleCopy"
      />

      <!-- 2. 报文构建面板 -->
      <WatchBuilderPanel
        v-if="currentTab === 'build'"
        :loading="loading"
        :build="build"
        :msg-options="msgOptions"
        :built-result="builtResult"
        :copied-key="copiedKey"
        @build="doBuild"
        @copy="handleCopy"
      />
    </div>
  </ToolLayout>
</template>
