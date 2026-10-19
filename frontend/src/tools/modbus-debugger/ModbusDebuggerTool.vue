<!-- ModbusDebuggerTool.vue: Modbus 报文助手主入口组件，整合解析、组包与 CRC 校验子面板 -->
<script setup>
import { onMounted, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import ModbusNavTabs from './components/ModbusNavTabs.vue'
import ModbusParserPane from './components/ModbusParserPane.vue'
import ModbusBuilderPane from './components/ModbusBuilderPane.vue'
import ModbusCRCPane from './components/ModbusCRCPane.vue'
import { useModbusParser } from './composables/useModbusParser.js'
import { useModbusBuilder } from './composables/useModbusBuilder.js'
import { useModbusCRC } from './composables/useModbusCRC.js'
import './styles/modbus-debugger.css'

defineProps({
  tool: {
    type: Object,
    default: () => ({}),
  },
})

defineEmits(['back', 'open-doc'])

const activeTab = ref('parse') // 'parse' | 'build' | 'crc'

// 1. 报文智能解析与诊断
const {
  parseProtocol,
  rawHexInput,
  parsing,
  parseResult,
  parseError,
  doParse,
  loadSample,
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
  buildResult,
  building,
  doBuild,
} = useModbusBuilder()

// 3. 独立 CRC-16 校验
const {
  crcInput,
  crcResult,
  doCalcCRC,
} = useModbusCRC()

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
        @clear="clearInput"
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
        :build-result="buildResult"
        :building="building"
      />

      <!-- TAB 3: 独立 CRC-16 计算 -->
      <ModbusCRCPane
        v-show="activeTab === 'crc'"
        v-model:crc-input="crcInput"
        :crc-result="crcResult"
      />
    </div>
  </ToolLayout>
</template>
