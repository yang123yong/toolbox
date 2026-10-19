<!-- WHOIS 域名与 IP 注册信息查询卡片（结果重定向至左侧面板） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
    state: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['whois', 'set-preset'])
</script>

<template>
  <div class="netip-card">
    <div class="block-head">
      <div class="card-title-group">
        <IconBase name="file" :size="15" class="card-title-icon" />
        <span class="netip-title">WHOIS 域名 / IP 注册信息查询</span>
      </div>
      <span class="netip-hint">结果输出到左侧面板</span>
    </div>

    <div class="netip-row">
      <label class="netip-field">
        <span class="field-tag">目标</span>
        <input
          v-model="state.whoisTarget"
          placeholder="输入域名或 IP (如 example.com)"
          spellcheck="false"
          @keyup.enter="emit('whois')"
        />
      </label>
      <button :disabled="state.loading" type="button" @click="emit('whois')">
        <IconBase name="search" :size="13" />
        <span>WHOIS 查阅</span>
      </button>
    </div>

    <div class="preset-row">
      <span class="preset-label">快捷示例:</span>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'baidu.com')">baidu.com</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'qq.com')">qq.com</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'aliyun.com')">aliyun.com</button>
    </div>
  </div>
</template>
