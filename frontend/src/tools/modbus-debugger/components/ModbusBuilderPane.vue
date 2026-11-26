<!-- ModbusBuilderPane.vue: Modbus 标准请求指令组包表单与生成帧展示 -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'
import { formatCompactHex, getModbusPlcAlias } from '../utils/modbusDebuggerPrefs.js'

const props = defineProps({
  protocol: {
    type: String,
    default: 'rtu',
  },
  slaveId: {
    type: Number,
    default: 1,
  },
  funcCode: {
    type: Number,
    default: 3,
  },
  startAddr: {
    type: Number,
    default: 0,
  },
  count: {
    type: Number,
    default: 2,
  },
  writeValues: {
    type: String,
    default: '',
  },
  transId: {
    type: Number,
    default: 1,
  },
  buildResult: {
    type: Object,
    default: null,
  },
  buildError: {
    type: String,
    default: '',
  },
  building: {
    type: Boolean,
    default: false,
  },
})

defineEmits([
  'update:protocol',
  'update:slaveId',
  'update:funcCode',
  'update:startAddr',
  'update:count',
  'update:writeValues',
  'update:transId',
  'send-to-parse',
  'send-to-crc',
])

const { showToast } = useToast()

const plcAlias = computed(() => getModbusPlcAlias(props.funcCode, props.startAddr))

const maxCount = computed(() => {
  if (props.funcCode === 1 || props.funcCode === 2) return 2000
  if (props.funcCode === 15) return 1968
  if (props.funcCode === 16) return 123
  return 125
})

const writeValueLabel = computed(() => {
  switch (props.funcCode) {
    case 5:
      return '控制状态 (1/ON/FF00 或 0/OFF/0000)'
    case 6:
      return '写入数值 (0~65535 / -32768~32767 / 0x0017)'
    case 15:
      return '线圈位序列 (如 1,0,1,1 或 hex:0D；留空按数量补 0)'
    case 16:
      return '连续寄存器值 (Hex，如 0102 0304；留空按数量补 0)'
    default:
      return '写入值'
  }
})

const writeValuePlaceholder = computed(() => {
  switch (props.funcCode) {
    case 5:
      return '例如 1 / ON / FF00 / 0 / OFF'
    case 6:
      return '例如 23 或 0x0017'
    case 15:
      return '例如 1, 0, 1, 1 或 hex:0D'
    default:
      return '例如 0102 0304'
  }
})

function handleNumericInput(emitFn, raw, fallback) {
  if (raw === '' || raw === null || raw === undefined) {
    emitFn(fallback)
    return
  }
  const n = Number(raw)
  if (Number.isFinite(n)) emitFn(Math.trunc(n))
}

function copyCode(str, compact = false) {
  const text = compact ? formatCompactHex(str) : str
  navigator.clipboard
    .writeText(text)
    .then(() => {
      showToast(compact ? '已复制紧凑 Hex 到剪贴板' : '已复制指令帧到剪贴板')
    })
    .catch(() => {
      showToast('复制失败', 'error')
    })
}
</script>

<template>
  <div class="tab-pane">
    <section class="card-box build-form-card">
      <div class="form-grid">
        <!-- 协议 -->
        <div class="form-item">
          <label class="form-label">协议类型</label>
          <div class="segment-wrap">
            <button
              type="button"
              class="seg-btn"
              :class="{ active: protocol === 'rtu' }"
              @click="$emit('update:protocol', 'rtu')"
            >
              Modbus RTU
            </button>
            <button
              type="button"
              class="seg-btn"
              :class="{ active: protocol === 'tcp' }"
              @click="$emit('update:protocol', 'tcp')"
            >
              Modbus TCP
            </button>
          </div>
        </div>

        <!-- 从机地址 -->
        <div class="form-item">
          <label class="form-label">
            {{ protocol === 'tcp' ? '单元标识 (Unit ID: 0~255)' : '从机地址 (Slave ID: 0~247，0=广播)' }}
          </label>
          <input
            :value="slaveId"
            type="number"
            min="0"
            :max="protocol === 'tcp' ? 255 : 247"
            class="form-input"
            @input="handleNumericInput((v) => $emit('update:slaveId', v), $event.target.value, 1)"
          />
        </div>

        <!-- TCP 事务标识 -->
        <div v-if="protocol === 'tcp'" class="form-item">
          <label class="form-label">TCP 事务标识 (Trans ID: 0~65535)</label>
          <input
            :value="transId"
            type="number"
            min="0"
            max="65535"
            class="form-input"
            @input="handleNumericInput((v) => $emit('update:transId', v), $event.target.value, 0)"
          />
        </div>

        <!-- 功能码 -->
        <div class="form-item">
          <label class="form-label">功能码 (Function Code)</label>
          <select
            :value="funcCode"
            class="form-select"
            @change="$emit('update:funcCode', Number($event.target.value) || 3)"
          >
            <option :value="1">01 (0x01) 读线圈状态 (Read Coils)</option>
            <option :value="2">02 (0x02) 读离散输入 (Read Discrete Inputs)</option>
            <option :value="3">03 (0x03) 读保持寄存器 (Read Holding Registers)</option>
            <option :value="4">04 (0x04) 读输入寄存器 (Read Input Registers)</option>
            <option :value="5">05 (0x05) 写单个线圈 (Write Single Coil)</option>
            <option :value="6">06 (0x06) 写单个保持寄存器 (Write Single Register)</option>
            <option :value="15">15 (0x0F) 写多个线圈 (Write Multiple Coils)</option>
            <option :value="16">16 (0x10) 写多个保持寄存器 (Write Multiple Registers)</option>
          </select>
        </div>

        <!-- 起始地址 -->
        <div class="form-item">
          <label class="form-label">起始地址 (Start Address: 0~65535)</label>
          <div class="input-with-hint">
            <input
              :value="startAddr"
              type="number"
              min="0"
              max="65535"
              class="form-input"
              @input="handleNumericInput((v) => $emit('update:startAddr', v), $event.target.value, 0)"
            />
            <span v-if="plcAlias" class="hint">PLC: {{ plcAlias }}</span>
          </div>
        </div>

        <!-- 数量 (读类或写多类) -->
        <div v-if="[1, 2, 3, 4, 15, 16].includes(funcCode)" class="form-item">
          <label class="form-label">数量 (Count: 1~{{ maxCount }})</label>
          <input
            :value="count"
            type="number"
            min="1"
            :max="maxCount"
            class="form-input"
            @input="handleNumericInput((v) => $emit('update:count', v), $event.target.value, 1)"
          />
        </div>

        <!-- 写入值 (写单或写多) -->
        <div v-if="[5, 6, 15, 16].includes(funcCode)" class="form-item col-span-2">
          <label class="form-label">{{ writeValueLabel }}</label>
          <input
            :value="writeValues"
            type="text"
            class="form-input"
            :placeholder="writeValuePlaceholder"
            @input="$emit('update:writeValues', $event.target.value)"
          />
        </div>
      </div>
    </section>

    <!-- 参数校验错误提示 -->
    <div v-if="buildError" class="alert-box error">
      <IconBase name="alert-circle" :size="18" />
      <span>{{ buildError }}</span>
    </div>

    <!-- 生成结果展示 -->
    <section v-if="buildResult" class="card-box generated-card">
      <div class="gen-header">
        <h4>已生成标准十六进制指令帧</h4>
        <span class="len-badge">总长度: {{ buildResult.length }} 字节{{ building ? ' · 计算中…' : '' }}</span>
      </div>

      <div class="code-banner">
        <span class="code-text">{{ buildResult.hexStr }}</span>
        <div class="gen-actions">
          <button
            type="button"
            class="btn-copy-code"
            @click="copyCode(buildResult.hexStr, false)"
          >
            复制指令
          </button>
          <button
            type="button"
            class="btn-copy-small"
            @click="copyCode(buildResult.hexStr, true)"
          >
            无空格 Hex
          </button>
          <button
            type="button"
            class="btn-copy-small accent-outline"
            @click="$emit('send-to-parse')"
          >
            发送到解析
          </button>
          <button
            v-if="buildResult.protocol === 'rtu'"
            type="button"
            class="btn-copy-small"
            @click="$emit('send-to-crc')"
          >
            提取到 CRC
          </button>
        </div>
      </div>

      <div v-if="buildResult.crc" class="crc-footer-tip">
        <span>尾部自动附带 Modbus CRC-16（低字节在前）：<code>{{ buildResult.crc }}</code></span>
      </div>
    </section>
  </div>
</template>
