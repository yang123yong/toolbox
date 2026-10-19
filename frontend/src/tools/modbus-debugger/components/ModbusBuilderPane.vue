<!-- ModbusBuilderPane.vue: Modbus 标准请求指令组包表单与生成帧展示 -->
<script setup>
import { useToast } from '@/composables/useToast.js'

defineProps({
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
  buildResult: {
    type: Object,
    default: null,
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
])

const { showToast } = useToast()

function copyCode(str) {
  navigator.clipboard
    .writeText(str)
    .then(() => {
      showToast('已复制指令帧到剪贴板')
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
          <label class="form-label">从机 / 单元地址 (Slave ID)</label>
          <input
            :value="slaveId"
            type="number"
            min="1"
            max="247"
            class="form-input"
            @input="$emit('update:slaveId', Number($event.target.value) || 1)"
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
            <option :value="16">16 (0x10) 写多个保持寄存器 (Write Multiple Registers)</option>
          </select>
        </div>

        <!-- 起始地址 -->
        <div class="form-item">
          <label class="form-label">起始地址 (Start Address)</label>
          <div class="input-with-hint">
            <input
              :value="startAddr"
              type="number"
              min="0"
              max="65535"
              class="form-input"
              @input="$emit('update:startAddr', Number($event.target.value) || 0)"
            />
            <span v-if="funcCode === 3" class="hint">PLC 寄存器: 4{{ (startAddr + 1).toString().padStart(4, '0') }}</span>
          </div>
        </div>

        <!-- 数量 (读类或写多类) -->
        <div v-if="[1, 2, 3, 4, 16].includes(funcCode)" class="form-item">
          <label class="form-label">数量 (Count / Quantity)</label>
          <input
            :value="count"
            type="number"
            min="1"
            max="125"
            class="form-input"
            @input="$emit('update:count', Number($event.target.value) || 1)"
          />
        </div>

        <!-- 写入值 (写单或写多) -->
        <div v-if="[5, 6, 16].includes(funcCode)" class="form-item col-span-2">
          <label class="form-label">
            {{ funcCode === 5 ? '控制状态 (1=ON / 0=OFF)' : funcCode === 6 ? '写入数值 (十进制或 0x16进制)' : '写入连续数据值 (十六进制，如 0102 0304)' }}
          </label>
          <input
            :value="writeValues"
            type="text"
            class="form-input"
            placeholder="例如 0102 0304"
            @input="$emit('update:writeValues', $event.target.value)"
          />
        </div>
      </div>
    </section>

    <!-- 生成结果展示 -->
    <section v-if="buildResult" class="card-box generated-card">
      <div class="gen-header">
        <h4>已生成标准十六进制指令帧</h4>
        <span class="len-badge">总长度: {{ buildResult.length }} 字节</span>
      </div>

      <div class="code-banner">
        <span class="code-text">{{ buildResult.hexStr }}</span>
        <button
          type="button"
          class="btn-copy-code"
          @click="copyCode(buildResult.hexStr)"
        >
          一键复制指令
        </button>
      </div>

      <div v-if="buildResult.crc" class="crc-footer-tip">
        <span>尾部自动附带 Modbus CRC-16：<code>{{ buildResult.crc }}</code></span>
      </div>
    </section>
  </div>
</template>
