<!-- IPv4 地址与 32 位十进制 Long 整数双向互转卡片 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
    state: {
        type: Object,
        required: true,
    },
    convertText: {
        type: String,
        default: '',
    },
})

const emit = defineEmits([
    'convert-to-long',
    'convert-to-ipv4',
    'set-preset',
])
</script>

<template>
  <div class="netip-card">
    <div class="block-head">
      <div class="card-title-group">
        <IconBase name="shuffle" :size="15" class="card-title-icon" />
        <span class="netip-title">IPv4 地址与 Long 整数互转</span>
      </div>
    </div>

    <div class="netip-row">
      <label class="netip-field">
        <span class="field-tag">IPv4</span>
        <input
          v-model="state.ipv4"
          placeholder="192.168.1.1"
          spellcheck="false"
          @keyup.enter="emit('convert-to-long')"
        />
      </label>
      <button :disabled="state.loading" type="button" @click="emit('convert-to-long')">
        <IconBase name="arrow-down" :size="12" />
        <span>转为 Long</span>
      </button>
    </div>

    <div class="netip-row">
      <label class="netip-field">
        <span class="field-tag">Long</span>
        <input
          v-model="state.long"
          placeholder="3232235777"
          spellcheck="false"
          @keyup.enter="emit('convert-to-ipv4')"
        />
      </label>
      <button :disabled="state.loading" type="button" @click="emit('convert-to-ipv4')">
        <IconBase name="arrow-up" :size="12" />
        <span>转为 IPv4</span>
      </button>
    </div>

    <div class="preset-row">
      <span class="preset-label">常用示例:</span>
      <button class="preset-pill" type="button" @click="emit('set-preset', '127.0.0.1')">127.0.0.1</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', '192.168.1.1')">192.168.1.1</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', '10.0.0.1')">10.0.0.1</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', '114.114.114.114')">114.114.114.114</button>
    </div>

    <pre v-if="convertText" class="mono-box netip-out font-mono">{{ convertText }}</pre>
  </div>
</template>
