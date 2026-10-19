<!-- 网络与 IP 顶部快捷指令工具栏组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
    state: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits([
    'refresh-ipconfig',
    'refresh-local-ipv4',
    'refresh-local-ipv6',
    'flush-dns',
    'query-my-ip',
])
</script>

<template>
  <div class="netip-toolbar-actions">
    <!-- 分组 1：本机网络适配器 -->
    <button
      :class="['net-act-btn', { active: state.output.key === 'ipconfig' && state.ipconfigMode === 'basic' }]"
      :disabled="state.loading"
      type="button"
      @click="emit('refresh-ipconfig', 'basic')"
    >
      <IconBase
        name="refresh"
        :size="13"
        :class="{ 'spin-rotate': state.loading && state.output.key === 'ipconfig' && state.ipconfigMode === 'basic' }"
      />
      <span>刷新 (ipconfig)</span>
    </button>
    <button
      :class="['net-act-btn ghost', { active: state.output.key === 'ipconfig' && state.ipconfigMode === 'all' }]"
      :disabled="state.loading"
      type="button"
      @click="emit('refresh-ipconfig', 'all')"
    >
      <IconBase name="terminal" :size="13" />
      <span>ipconfig /all</span>
    </button>

    <span class="toolbar-sep"></span>

    <!-- 分组 2：本机 IP 列表 -->
    <button
      :class="['net-act-btn ghost', { active: state.output.key === 'local-ipv4' }]"
      :disabled="state.loading"
      type="button"
      @click="emit('refresh-local-ipv4')"
    >
      <IconBase name="network" :size="13" />
      <span>本机 IPv4 列表</span>
    </button>
    <button
      :class="['net-act-btn ghost', { active: state.output.key === 'local-ipv6' }]"
      :disabled="state.loading"
      type="button"
      @click="emit('refresh-local-ipv6')"
    >
      <IconBase name="binary" :size="13" />
      <span>本机 IPv6 列表</span>
    </button>

    <span class="toolbar-sep"></span>

    <!-- 分组 3：DNS 缓存与公网 IP -->
    <button
      :class="['net-act-btn ghost', { active: state.output.key === 'flushdns' }]"
      :disabled="state.loading"
      type="button"
      title="清空本机 DNS 解析缓存（系统会自动重建，需管理员权限）"
      @click="emit('flush-dns')"
    >
      <IconBase name="undo" :size="13" />
      <span>刷新 DNS 缓存</span>
    </button>
    <button
      :class="['net-act-btn ghost', { active: state.output.key === 'my-ip' }]"
      :disabled="state.loading"
      type="button"
      @click="emit('query-my-ip')"
    >
      <IconBase name="globe" :size="13" />
      <span>查询我的公网 IP</span>
    </button>
  </div>
</template>
