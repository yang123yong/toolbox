<!-- SerialPortConfig.vue: 串口硬件参数配置卡片，包含端口选择、波特率、开关大按钮及高级参数抽屉。 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  serialState: {
    type: Object,
    required: true,
  },
  baudRateOptions: {
    type: Array,
    required: true,
  },
  actionLoading: {
    type: Boolean,
    default: false,
  },
  isRefreshingPorts: {
    type: Boolean,
    default: false,
  },
})

const showMoreSettings = defineModel('showMoreSettings', { type: Boolean, default: false })

const emit = defineEmits([
  'refresh-ports',
  'toggle-connection',
  'toggle-dtr',
  'toggle-rts',
])
</script>

<template>
  <div class="port-config-box">
    <!-- 端口号选择 -->
    <div class="config-row">
      <label class="row-label">端口号</label>
      <div class="port-combo">
        <select
          v-model="serialState.port"
          class="field-select"
          :disabled="serialState.connected || actionLoading"
        >
          <option v-if="serialState.ports.length === 0" value="">(无可用串口)</option>
          <option v-for="p in serialState.ports" :key="p" :value="p">
            {{ p }} 通信端口
          </option>
        </select>
        <button
          type="button"
          class="refresh-icon-btn"
          title="刷新扫描串口"
          :disabled="serialState.connected || actionLoading"
          @click="emit('refresh-ports')"
        >
          <IconBase
            name="shuffle"
            :size="13"
            :class="{ 'spin-rotate': isRefreshingPorts }"
          />
        </button>
      </div>
    </div>

    <!-- 波特率选择 -->
    <div class="config-row">
      <label class="row-label">波特率</label>
      <select
        v-model="serialState.baudRate"
        class="field-select"
        :disabled="serialState.connected || actionLoading"
      >
        <option v-for="b in baudRateOptions" :key="b" :value="b">
          {{ b }}
        </option>
      </select>
    </div>

    <!-- 打开 / 关闭串口 醒目大按钮 (带发光 LED 指示灯) -->
    <div class="config-row main-switch-row">
      <button
        type="button"
        class="sscom-toggle-btn"
        :class="{ 'port-opened': serialState.connected }"
        :disabled="actionLoading || (!serialState.connected && !serialState.port)"
        @click="emit('toggle-connection')"
      >
        <span class="sscom-led" :class="{ 'led-on': serialState.connected }"></span>
        <span class="btn-caption">{{ serialState.connected ? '关闭串口' : '打开串口' }}</span>
      </button>

      <!-- 更多串口设置切换 -->
      <button
        type="button"
        class="more-settings-btn"
        :class="{ active: showMoreSettings }"
        @click="showMoreSettings = !showMoreSettings"
      >
        更多设置
      </button>
    </div>

    <!-- 硬件控制引脚 RTS / DTR -->
    <div class="config-row rts-dtr-row">
      <label class="mini-check-label">
        <input
          v-model="serialState.rts"
          type="checkbox"
          @change="emit('toggle-rts')"
        />
        <span>RTS</span>
      </label>
      <label class="mini-check-label">
        <input
          v-model="serialState.dtr"
          type="checkbox"
          @change="emit('toggle-dtr')"
        />
        <span>DTR</span>
      </label>
      <span class="param-summary">
        {{ serialState.dataBits }},{{ serialState.parity.toUpperCase().charAt(0) }},{{ serialState.stopBits }}
      </span>
    </div>

    <!-- 更多串口设置弹出/折叠框 -->
    <div v-show="showMoreSettings" class="more-settings-drawer">
      <div class="drawer-row">
        <label>数据位</label>
        <select v-model="serialState.dataBits" :disabled="serialState.connected">
          <option :value="8">8</option>
          <option :value="7">7</option>
          <option :value="6">6</option>
          <option :value="5">5</option>
        </select>
      </div>
      <div class="drawer-row">
        <label>校验位</label>
        <select v-model="serialState.parity" :disabled="serialState.connected">
          <option value="none">None (无校验)</option>
          <option value="even">Even (偶校验)</option>
          <option value="odd">Odd (奇校验)</option>
          <option value="mark">Mark (标记)</option>
          <option value="space">Space (空格)</option>
        </select>
      </div>
      <div class="drawer-row">
        <label>停止位</label>
        <select v-model="serialState.stopBits" :disabled="serialState.connected">
          <option :value="1">1</option>
          <option :value="1.5">1.5</option>
          <option :value="2">2</option>
        </select>
      </div>
    </div>
  </div>
</template>
