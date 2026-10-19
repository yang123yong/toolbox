<!-- ModbusNavTabs.vue: 顶部分组功能导航栏（报文解析、指令组包、CRC计算） -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeTab: {
    type: String,
    default: 'parse',
  },
})

defineEmits(['update:activeTab'])
</script>

<template>
  <nav class="sub-nav">
    <button
      type="button"
      class="nav-tab"
      :class="{ active: activeTab === 'parse' }"
      @click="$emit('update:activeTab', 'parse')"
    >
      <IconBase name="terminal" :size="15" />
      <span>报文智能解析与诊断</span>
    </button>

    <button
      type="button"
      class="nav-tab"
      :class="{ active: activeTab === 'build' }"
      @click="$emit('update:activeTab', 'build')"
    >
      <IconBase name="edit" :size="15" />
      <span>指令组包生成器</span>
    </button>

    <button
      type="button"
      class="nav-tab"
      :class="{ active: activeTab === 'crc' }"
      @click="$emit('update:activeTab', 'crc')"
    >
      <IconBase name="shield" :size="15" />
      <span>独立 Modbus CRC-16</span>
    </button>
  </nav>
</template>
