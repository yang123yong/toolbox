<!-- 网卡物理设备、MAC 地址与 IP 绑定列表组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  netIfs: {
    type: Array,
    default: () => [],
  },
})
</script>

<template>
  <div class="tab-pane">
    <div class="net-cards-grid">
      <div v-for="netIf in netIfs" :key="netIf.name" class="net-card">
        <div class="net-card-head">
          <IconBase name="network" :size="15" class="net-icon" />
          <span class="net-name">{{ netIf.name }}</span>
        </div>

        <div class="net-details">
          <div class="net-row">
            <span class="net-label">MAC 地址：</span>
            <span class="net-val font-mono">{{ netIf.mac || '无 MAC / 虚拟设备' }}</span>
          </div>

          <div v-if="netIf.ipv4 && netIf.ipv4.length" class="net-row">
            <span class="net-label">IPv4 地址：</span>
            <div class="ip-tags">
              <span v-for="ip in netIf.ipv4" :key="ip" class="ip-tag ipv4">{{ ip }}</span>
            </div>
          </div>

          <div v-if="netIf.ipv6 && netIf.ipv6.length" class="net-row">
            <span class="net-label">IPv6 地址：</span>
            <div class="ip-tags">
              <span v-for="ip in netIf.ipv6" :key="ip" class="ip-tag ipv6">{{ ip }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
