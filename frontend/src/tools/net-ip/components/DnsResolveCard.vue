<!-- 域名 DNS 解析与地址回填卡片（结果重定向至左侧面板） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
    state: {
        type: Object,
        required: true,
    },
    copiedField: {
        type: String,
        default: '',
    },
})

const emit = defineEmits(['resolve', 'set-preset', 'ping-ip', 'copy-ip'])
</script>

<template>
  <div class="netip-card">
    <div class="block-head">
      <div class="card-title-group">
        <IconBase name="network" :size="15" class="card-title-icon" />
        <span class="netip-title">通过域名获取 IP (DNS 解析)</span>
      </div>
      <span class="netip-hint">结果输出到左侧面板</span>
    </div>

    <div class="netip-row">
      <label class="netip-field">
        <span class="field-tag">域名</span>
        <input
          v-model="state.domain"
          placeholder="输入待解析域名 (如 www.example.com)"
          spellcheck="false"
          @keyup.enter="emit('resolve')"
        />
      </label>
      <button :disabled="state.loading" type="button" @click="emit('resolve')">
        <IconBase name="search" :size="13" />
        <span>域名解析</span>
      </button>
    </div>

    <div class="preset-row">
      <span class="preset-label">快捷示例:</span>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'baidu.com')">baidu.com</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'qq.com')">qq.com</button>
      <button class="preset-pill" type="button" @click="emit('set-preset', 'github.com')">github.com</button>
    </div>

    <div class="netip-row netip-subrow">
      <label class="netip-field">
        <span class="field-tag">回填 IP</span>
        <input v-model="state.ip" placeholder="解析成功后自动回填主 IP" spellcheck="false" readonly/>
      </label>
      <button
        v-if="state.ip"
        class="ghost small"
        type="button"
        @click="emit('copy-ip', state.ip)"
      >
        <IconBase :name="copiedField === 'resolved-ip' ? 'check' : 'copy'" :size="12" />
        <span>{{ copiedField === 'resolved-ip' ? '已复制' : '复制 IP' }}</span>
      </button>
      <button
        v-if="state.ip"
        class="ghost small"
        :disabled="state.loading"
        type="button"
        @click="emit('ping-ip', state.ip)"
      >
        <IconBase name="activity" :size="12" />
        <span>Ping 此 IP</span>
      </button>
    </div>
  </div>
</template>
