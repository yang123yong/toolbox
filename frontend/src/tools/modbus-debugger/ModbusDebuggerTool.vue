<!-- ModbusDebuggerTool.vue: Modbus 报文助手主入口组件，整合解析、组包与 CRC 校验子面板 -->
<script setup>
import { onMounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToast } from '@/composables/useToast.js'
import ModbusNavTabs from './components/ModbusNavTabs.vue'
import ModbusParserPane from './components/ModbusParserPane.vue'
import ModbusBuilderPane from './components/ModbusBuilderPane.vue'
import ModbusCRCPane from './components/ModbusCRCPane.vue'
import { useModbusParser } from './composables/useModbusParser.js'
import { useModbusBuilder } from './composables/useModbusBuilder.js'
import { useModbusCRC } from './composables/useModbusCRC.js'
import {
  loadModbusDebuggerPrefs,
  saveModbusDebuggerPrefs,
  stripRtuCrcHex,
} from './utils/modbusDebuggerPrefs.js'
import './styles/modbus-debugger.css'

defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const { showToast } = useToast()
const activeTab = ref(loadModbusDebuggerPrefs().activeTab) // 'parse' | 'build' | 'crc'

watch(activeTab, (tab) => {
  saveModbusDebuggerPrefs({ activeTab: tab })
})

// 1. 报文智能解析与诊断
const {
  parseProtocol,
  rawHexInput,
  parsing,
  parseResult,
  parseError,
  doParse,
  loadSample,
  loadFrame,
  formatInputHex,
  clearInput,
} = useModbusParser()

// 2. 指令组包生成
const {
  buildProtocol,
  buildSlaveId,
  buildFuncCode,
  buildStartAddr,
  buildCount,
  buildWriteValues,
  buildTransId,
  buildResult,
  buildError,
  building,
  doBuild,
} = useModbusBuilder()

// 3. 独立 CRC-16 校验
const {
  crcInput,
  crcResult,
  crcError,
  doCalcCRC,
  loadCrcInput,
  formatCrcHex,
  clearCrcInput,
} = useModbusCRC()

function sendBuildToParser() {
  if (!buildResult.value?.hexStr) return
  loadFrame(buildResult.value.hexStr, buildResult.value.protocol || 'rtu')
  activeTab.value = 'parse'
  showToast('已将组包指令带入报文解析')
}

function sendBuildToCrc() {
  if (!buildResult.value?.hexStr) return
  loadCrcInput(stripRtuCrcHex(buildResult.value.hexStr))
  activeTab.value = 'crc'
  showToast('已提取无 CRC 指令体到 CRC 计算器')
}

function sendParseToCrc() {
  if (!parseResult.value?.rawHex) return
  loadCrcInput(stripRtuCrcHex(parseResult.value.rawHex))
  activeTab.value = 'crc'
  showToast('已提取待校验字节到 CRC 计算器')
}

function sendCrcToParser() {
  if (!crcResult.value?.combinedHex) return
  loadFrame(crcResult.value.combinedHex, 'rtu')
  activeTab.value = 'parse'
  showToast('已将完整 RTU 报文带入解析面板')
}

onMounted(() => {
  doParse()
  doBuild()
  doCalcCRC()
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    @back="$emit('back')"
    @open-doc="$emit('open-doc', $event)"
  >
    <div class="modbus-container">
      <!-- 顶部分组导航 -->
      <ModbusNavTabs v-model:active-tab="activeTab" />

      <!-- TAB 1: 报文解析 -->
      <ModbusParserPane
        v-show="activeTab === 'parse'"
        v-model:protocol="parseProtocol"
        v-model:raw-hex="rawHexInput"
        :parsing="parsing"
        :parse-result="parseResult"
        :parse-error="parseError"
        @load-sample="loadSample"
        @format-hex="formatInputHex"
        @clear="clearInput"
        @send-to-crc="sendParseToCrc"
      />

      <!-- TAB 2: 指令组包生成器 -->
      <ModbusBuilderPane
        v-show="activeTab === 'build'"
        v-model:protocol="buildProtocol"
        v-model:slave-id="buildSlaveId"
        v-model:func-code="buildFuncCode"
        v-model:start-addr="buildStartAddr"
        v-model:count="buildCount"
        v-model:write-values="buildWriteValues"
        v-model:trans-id="buildTransId"
        :build-result="buildResult"
        :build-error="buildError"
        :building="building"
        @send-to-parse="sendBuildToParser"
        @send-to-crc="sendBuildToCrc"
      />

      <!-- TAB 3: 独立 CRC-16 计算 -->
      <ModbusCRCPane
        v-show="activeTab === 'crc'"
        v-model:crc-input="crcInput"
        :crc-result="crcResult"
        :crc-error="crcError"
        @format-hex="formatCrcHex"
        @clear="clearCrcInput"
        @send-to-parse="sendCrcToParser"
      />
    </div>
  </ToolLayout>
</template>
