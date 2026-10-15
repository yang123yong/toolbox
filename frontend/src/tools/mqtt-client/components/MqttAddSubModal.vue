<!-- MQTT 新增订阅弹窗组件：支持通配符主题输入、QoS 等级选择与 8 种高辨识度专属主题标识色彩挑选 -->
<script setup>
defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  newSub: {
    type: Object,
    required: true,
  },
  colorPalette: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits([
  'close',
  'subscribe',
])
</script>

<template>
  <div v-if="show" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-card">
      <div class="modal-header">
        <h3>新增主题订阅</h3>
        <button class="modal-close-btn" type="button" @click="emit('close')">✕</button>
      </div>

      <div class="modal-body">
        <div class="form-item">
          <label class="form-label">订阅主题 (Topic Filter):</label>
          <input
            v-model="newSub.topic"
            placeholder="如 sensor/+/temperature 或 home/#"
            class="field-input font-mono"
            autofocus
            @keydown.enter="emit('subscribe')"
          />
          <div class="form-hint">支持通配符: <code>+</code> (单层通配), <code>#</code> (多层通配)</div>
        </div>

        <div class="form-item">
          <label class="form-label">服务质量 (QoS):</label>
          <div class="qos-selector-row">
            <label class="qos-radio-label" :class="{ active: newSub.qos === 0 }">
              <input v-model.number="newSub.qos" type="radio" :value="0" />
              <span>QoS 0 (最多一次)</span>
            </label>
            <label class="qos-radio-label" :class="{ active: newSub.qos === 1 }">
              <input v-model.number="newSub.qos" type="radio" :value="1" />
              <span>QoS 1 (至少一次)</span>
            </label>
            <label class="qos-radio-label" :class="{ active: newSub.qos === 2 }">
              <input v-model.number="newSub.qos" type="radio" :value="2" />
              <span>QoS 2 (恰好一次)</span>
            </label>
          </div>
        </div>

        <div class="form-item">
          <label class="form-label">主题标识色彩:</label>
          <div class="color-palette-row">
            <button
              v-for="c in colorPalette"
              :key="c"
              class="color-pick-circle"
              :style="{ backgroundColor: c }"
              :class="{ selected: newSub.color === c }"
              :title="`标识颜色: ${c}`"
              type="button"
              @click="newSub.color = c"
            >
              <svg
                v-if="newSub.color === c"
                class="color-check-icon"
                viewBox="0 0 24 24"
                width="14"
                height="14"
                fill="none"
                stroke="#ffffff"
                stroke-width="3.2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <polyline points="20 6 9 17 4 12" />
              </svg>
            </button>
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button class="btn-secondary" type="button" @click="emit('close')">取消</button>
        <button class="btn-primary" type="button" @click="emit('subscribe')">确认订阅</button>
      </div>
    </div>
  </div>
</template>
