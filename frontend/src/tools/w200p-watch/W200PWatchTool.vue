<!-- W200PWatchTool.vue: 欧孚 W200P 腕表协议主入口组件，装配解析面板与构建下发面板 -->
<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import WatchParserPanel from './components/WatchParserPanel.vue'
import WatchBuilderPanel from './components/WatchBuilderPanel.vue'
import { useWatchParser } from './composables/useWatchParser.js'
import { useWatchBuilder } from './composables/useWatchBuilder.js'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import {
  loadW200pWatchPrefs,
  saveW200pWatchPrefs,
} from './utils/w200pWatchPrefs.js'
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

const currentTab = ref(loadW200pWatchPrefs().currentTab)
const copiedKey = ref('')

const { state: runner, silentRun } = useToolRunner('w200p-watch')
const { copy } = useClipboard()
const { showToast } = useToast()

watch(currentTab, (tab) => {
  saveW200pWatchPrefs({ currentTab: tab })
})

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
  copiedKey.value = ''
  return silentRun({ action, ...params }, { throwOnError: true })
}

// 1. 报文解析逻辑
const {
  parseInput,
  parsedPackets,
  parseLoading,
  parseError,
  samples,
  doParse,
  fillSample,
  formatInputHex,
  resetParse,
} = useWatchParser(callTool)

// 2. 报文构建逻辑
const {
  build,
  builtResult,
  buildLoading,
  buildError,
  msgOptions,
  doBuild,
  toggleWarnFlag,
  hasWarnFlag,
} = useWatchBuilder(callTool)

function sendBuiltToParser(hex) {
  if (!hex) return
  fillSample(hex)
  currentTab.value = 'parse'
  showToast('已将构建报文带入解析面板', 'success')
}

onMounted(() => {
  if (parseInput.value.trim()) {
    doParse()
  }
  doBuild()
})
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
      <!-- 1. 报文解析面板 -->
      <WatchParserPanel
        v-show="currentTab === 'parse'"
        v-model:parse-input="parseInput"
        :loading="parseLoading"
        :parse-error="parseError"
        :parsed-packets="parsedPackets"
        :samples="samples"
        :copied-key="copiedKey"
        @parse="doParse"
        @format-hex="formatInputHex"
        @reset="resetParse"
        @fill-sample="fillSample"
        @copy="handleCopy"
      />

      <!-- 2. 报文构建面板 -->
      <WatchBuilderPanel
        v-show="currentTab === 'build'"
        :loading="buildLoading"
        :build-error="buildError"
        :build="build"
        :msg-options="msgOptions"
        :built-result="builtResult"
        :copied-key="copiedKey"
        :has-warn-flag="hasWarnFlag"
        :toggle-warn-flag="toggleWarnFlag"
        @build="doBuild"
        @copy="handleCopy"
        @send-to-parse="sendBuiltToParser"
      />
    </div>
  </ToolLayout>
</template>
