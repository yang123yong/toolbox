<!-- HexConvertTool.vue: 16进制转换与格式化主工具界面外壳组件，协调子组件与功能Tab路由 -->
<script setup>
import { ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { loadHexPrefs, saveHexPrefs } from './utils/hexPrefs.js'
import { bytesToHex } from './utils/hexUtils.js'
import { useHexNumbers } from './composables/useHexNumbers.js'
import { useBase64Hex } from './composables/useBase64Hex.js'
import { useStringHex } from './composables/useStringHex.js'
import { useRadixChecksum } from './composables/useRadixChecksum.js'
import { useTextReverse } from './composables/useTextReverse.js'
import TabHexNumbers from './components/TabHexNumbers.vue'
import TabBase64Hex from './components/TabBase64Hex.vue'
import TabStringHex from './components/TabStringHex.vue'
import TabRadixChecksum from './components/TabRadixChecksum.vue'
import TabTextReverse from './components/TabTextReverse.vue'
import './styles/hex-convert.css'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run } = useToolRunner('hex-convert')
const { copy } = useClipboard()
const { showToast } = useToast()

// 拖拽文件：读取原始字节转为十六进制填入「16 进制与数值」面板
const MAX_DROP_FILE_SIZE = 512 * 1024
const isDragOver = ref(false)

function handleDragLeave(e) {
  if (e.relatedTarget && e.currentTarget.contains(e.relatedTarget)) return
  isDragOver.value = false
}

async function handleDropFile(e) {
  isDragOver.value = false
  const file = e.dataTransfer?.files?.[0]
  if (!file) return
  if (file.size > MAX_DROP_FILE_SIZE) {
    showToast(`文件超过 512 KB（${(file.size / 1024).toFixed(1)} KB），十六进制文本过长，暂不支持拖拽载入`, 'error')
    return
  }
  try {
    const buffer = await file.arrayBuffer()
    const bytes = Array.from(new Uint8Array(buffer))
    activeTab.value = 'bytes'
    bytesState.hexInput = bytes.length ? bytesToHex(bytes, ' ', true) : ''
    showToast(`已载入 ${file.name}（${bytes.length} 字节）`, 'success', 1500)
  } catch (err) {
    showToast(`读取文件失败: ${err?.message || err}`, 'error')
  }
}

function handleCopy(text, tip = '已复制') {
  if (!text) return
  copy(String(text), tip)
}

const VALID_TABS = new Set(['bytes', 'base64', 'string', 'radix', 'reverse'])
const savedPrefs = loadHexPrefs()
const activeTab = ref(VALID_TABS.has(savedPrefs.activeTab) ? savedPrefs.activeTab : 'bytes')
watch(activeTab, (tab) => {
  saveHexPrefs({ activeTab: tab })
})

// Tab 1: 16 进制与数值
const { bytesState, hexValidation, swapEndian, setHexExample, numberView } = useHexNumbers()

// Tab 2: Base64 ↔ Hex / 文本
const { base64State, updateFromBase64, updateFromHex, updateFromPlainText } = useBase64Hex()

// Tab 3: 字符串 ↔ 16 进制
const { strState, convertStrToHex, convertHexToStr } = useStringHex(run, runner)

// Tab 4: 多进制换算与校验和
const { radixState, updateFromBin, updateFromOct, updateFromDec, updateFromHexRadix, calculateChecksums } = useRadixChecksum()

// Tab 5: 文本与字节反转
const { reverseState, stats: reverseStats, doReverse, swapInputOutput, clearAll: clearReverse, setExample: setReverseExample } = useTextReverse()

// 初始化
convertStrToHex()
calculateChecksums()

function handleTabsWheel(e) {
  const container = e.currentTarget
  if (container && e.deltaY) {
    container.scrollLeft += e.deltaY
  }
}
</script>

<template>
  <ToolLayout :tool="tool" @back="emit('back')" @open-doc="emit('open-doc', $event)">
    <div
      class="hex-conv-wrapper"
      @dragover.prevent="isDragOver = true"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDropFile"
    >
      <div v-if="isDragOver" class="drop-file-overlay">
        <span>松开鼠标，将文件字节转换为 16 进制</span>
      </div>

      <!-- 顶部切换 Tab 导航 (支持横向滚轮滚动) -->
      <nav class="hex-tabs-nav" @wheel.passive="handleTabsWheel">
        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'bytes' }"
          @click="activeTab = 'bytes'"
        >
          <IconBase name="binary" :size="15" class="tab-icon" />
          <span>16 进制与数值 / 大小端</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'base64' }"
          @click="activeTab = 'base64'"
        >
          <IconBase name="package" :size="15" class="tab-icon" />
          <span>Base64 ↔ Hex / 文本</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'string' }"
          @click="activeTab = 'string'"
        >
          <IconBase name="text" :size="15" class="tab-icon" />
          <span>字符串 ↔ 16 进制</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'radix' }"
          @click="activeTab = 'radix'"
        >
          <IconBase name="grid" :size="15" class="tab-icon" />
          <span>多进制与校验和</span>
        </button>

        <button
          type="button"
          class="hex-tab-btn"
          :class="{ active: activeTab === 'reverse' }"
          @click="activeTab = 'reverse'"
        >
          <IconBase name="reverse" :size="15" class="tab-icon" />
          <span>文本反转</span>
        </button>
      </nav>

      <!-- TAB 1: 16 进制与大小端数值 -->
      <TabHexNumbers
        v-if="activeTab === 'bytes'"
        :bytes-state="bytesState"
        :hex-validation="hexValidation"
        :number-view="numberView"
        :swap-endian="swapEndian"
        :set-hex-example="setHexExample"
        :handle-copy="handleCopy"
      />

      <!-- TAB 2: Base64 ↔ Hex / 文本 -->
      <TabBase64Hex
        v-if="activeTab === 'base64'"
        :base64-state="base64State"
        :update-from-base64="updateFromBase64"
        :update-from-hex="updateFromHex"
        :update-from-plain-text="updateFromPlainText"
        :handle-copy="handleCopy"
      />

      <!-- TAB 3: 字符串 ↔ 16 进制 -->
      <TabStringHex
        v-if="activeTab === 'string'"
        :str-state="strState"
        :convert-str-to-hex="convertStrToHex"
        :convert-hex-to-str="convertHexToStr"
        :handle-copy="handleCopy"
      />

      <!-- TAB 4: 多进制换算与校验和 -->
      <TabRadixChecksum
        v-if="activeTab === 'radix'"
        :radix-state="radixState"
        :update-from-bin="updateFromBin"
        :update-from-oct="updateFromOct"
        :update-from-dec="updateFromDec"
        :update-from-hex-radix="updateFromHexRadix"
        :handle-copy="handleCopy"
      />

      <!-- TAB 5: 文本与字节反转 -->
      <TabTextReverse
        v-if="activeTab === 'reverse'"
        :reverse-state="reverseState"
        :stats="reverseStats"
        :do-reverse="doReverse"
        :swap-input-output="swapInputOutput"
        :clear-all="clearReverse"
        :set-example="setReverseExample"
        :handle-copy="handleCopy"
      />
    </div>
  </ToolLayout>
</template>
