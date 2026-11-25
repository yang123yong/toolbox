<!-- PING 连通性测试卡片（结果重定向至左侧面板） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
    state: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['ping', 'set-preset'])
</script>

<template>
  <div class="netip-card">
    <div class="block-head">
      <div class="card-title-group">
        <IconBase name="activity" :size="15" class="card-title-icon" />
        <span class="netip-title">PING 网络连通性测试</span>
      </div>
      <span class="netip-hint">结果输出到左侧面板</span>
    </div>

    <div class="netip-row">
      <label class="netip-field">
        <span class="field-tag">目标</span>
        <input
          v-model="state.pingHost"
          placeholder="输入 IP 或域名 (如 127.0.0.1, 223.5.5.5, baidu.com)"
          spellcheck="false"
          @keyup.enter="emit('ping')"
        />
      </label>
      <select
        v-model.number="state.pingCount"
        class="netip-select"
        aria-label="Ping 发包次数"
        title="发包次数"
      >
        <option :value="1">1 次</option>
        <option :value="4">4 次</option>
        <option :value="8">8 次</option>
        <option :value="10">10 次</option>
      </select>
      <button :disabled="state.loading" type="button" @click="emit('ping')">
        <IconBase name="send" :size="13" />
        <span>Ping 测试</span>
      </button>
    </div>

    <div class="preset-row">
      <span class="preset-label">快捷测试:</span>
      <button class="preset-pill" type="button" @click="emit('set-preset', '127.0.0.1')">本机 127.0.0.1</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', '223.5.5.5')">阿里 223.5.5.5</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', '114.114.114.114')">114.114.114.114</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'baidu.com')">百度 baidu.com</button>
    </div>
  </div>
</template>
