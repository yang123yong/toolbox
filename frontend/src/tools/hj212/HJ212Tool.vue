<!-- HJ212Tool.vue: 环保 HJ212-2017 协议工具主入口组件，整合报文解析、组包、CRC计算与批量对照面板 -->
<script setup>
import { onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import Hj212ParsePanel from './components/Hj212ParsePanel.vue'
import Hj212BuildPanel from './components/Hj212BuildPanel.vue'
import Hj212CrcPanel from './components/Hj212CrcPanel.vue'
import Hj212ComparePanel from './components/Hj212ComparePanel.vue'
import { useHj212Parser } from './composables/useHj212Parser.js'
import { useHj212Builder } from './composables/useHj212Builder.js'
import { useHj212CRC } from './composables/useHj212CRC.js'
import { useHj212Compare } from './composables/useHj212Compare.js'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import './styles/hj212.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const TABS = [
  { key: 'parse', label: '报文解析' },
  { key: 'build', label: '报文组包' },
  { key: 'crc', label: 'CRC 计算' },
  { key: 'compare', label: '批量对照' },
]

const currentTab = ref('parse')
const loading = ref(false)
const error = ref('')
const copiedKey = ref('')

const { state: runner, run } = useToolRunner('hj212')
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

const OK_TEXT = {
  parse: '解析完成',
  build: '组包完成',
  crc: 'CRC 计算完成',
  compare: '批量对照完成',
}

async function callTool(action, params = {}) {
  loading.value = true
  error.value = ''
  copiedKey.value = ''

  const result = await run({ action, ...params }, OK_TEXT[action] || '完成')
  if (runner.error) {
    error.value = runner.error
  }
  loading.value = false
  return result
}

// 1. 报文解析逻辑
const {
  parseInput,
  parseEncoding,
  frame,
  formBlock,
  SAMPLE_FRAMES,
  ENCODINGS,
  fillParseSample,
  resetParse,
  lengthDesc,
  doParse,
} = useHj212Parser(callTool)

// 2. 报文组包逻辑
const {
  build,
  cpMode,
  cpParams,
  built,
  builtHexSpaced,
  builtHexCompact,
  syncParamsToCP,
  switchCPMode,
  addParamRow,
  removeParamRow,
  clearParamRows,
  addPresetDataTime,
  refreshQN,
  doBuild,
} = useHj212Builder(callTool)

// 每次进入组包标签页时自动按当前系统时间生成 QN
watch(currentTab, (tab) => {
  if (tab === 'build') {
    refreshQN()
  }
})

// 3. CRC 计算逻辑
const {
  crcInput,
  crc,
  fillSampleFrame,
  fillTestVector,
  doCRC,
} = useHj212CRC(callTool)

// 4. 批量对照逻辑
const {
  compareInput,
  compare,
  SAMPLE_BATCH,
  fillSampleBatch,
  clearCompare,
  doCompare,
} = useHj212Compare(callTool)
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
        v-for="tab in TABS"
        :key="tab.key"
        type="button"
        class="tab"
        :class="{ active: currentTab === tab.key }"
        @click="currentTab = tab.key"
      >
        {{ tab.label }}
      </button>
    </template>

    <div class="hj212-container">
      <p v-if="error" class="tip tip-error">{{ error }}</p>

      <!-- 1. 报文解析 -->
      <Hj212ParsePanel
        v-if="currentTab === 'parse'"
        v-model:parse-input="parseInput"
        v-model:parse-encoding="parseEncoding"
        :loading="loading"
        :frame="frame"
        :form-block="formBlock"
        :sample-frames="SAMPLE_FRAMES"
        :encodings="ENCODINGS"
        :copied-key="copiedKey"
        :length-desc="lengthDesc"
        @parse="doParse"
        @fill-sample="fillParseSample"
        @reset="resetParse"
        @copy="handleCopy"
      />

      <!-- 2. 报文组包 -->
      <Hj212BuildPanel
        v-if="currentTab === 'build'"
        :build="build"
        :cp-mode="cpMode"
        :cp-params="cpParams"
        :built="built"
        :loading="loading"
        :built-hex-spaced="builtHexSpaced"
        :built-hex-compact="builtHexCompact"
        :copied-key="copiedKey"
        @build="doBuild"
        @refresh-q-n="refreshQN"
        @switch-c-p-mode="switchCPMode"
        @add-param-row="addParamRow"
        @remove-param-row="removeParamRow"
        @clear-param-rows="clearParamRows"
        @add-preset-data-time="addPresetDataTime"
        @sync-params="syncParamsToCP"
        @copy="handleCopy"
      />

      <!-- 3. CRC 计算 -->
      <Hj212CrcPanel
        v-if="currentTab === 'crc'"
        v-model:crc-input="crcInput"
        :crc="crc"
        :loading="loading"
        @crc="doCRC"
        @fill-sample="fillSampleFrame"
        @fill-test-vector="fillTestVector"
      />

      <!-- 4. 批量对照 -->
      <Hj212ComparePanel
        v-if="currentTab === 'compare'"
        v-model:compare-input="compareInput"
        :compare="compare"
        :loading="loading"
        :sample-batch="SAMPLE_BATCH"
        @compare="doCompare"
        @fill-sample="fillSampleBatch"
        @clear="clearCompare"
      />
    </div>
  </ToolLayout>
</template>
