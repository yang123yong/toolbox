<!-- 网卡物理设备、MAC 地址与 IP 绑定列表组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  netIfs: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['copy-value'])
</script>

<template>
  <div class="tab-pane">
    <div v-if="!netIfs || netIfs.length === 0" class="loading-state">
      <span>未检测到含 IP 地址的网络接口</span>
    </div>
    <div v-else class="net-cards-grid">
      <div v-for="netIf in netIfs" :key="netIf.name" class="net-card">
        <div class="net-card-head">
          <div class="net-head-left">
            <IconBase name="network" :size="15" class="net-icon" />
            <span class="net-name">{{ netIf.name }}</span>
          </div>
          <span class="net-status-pill" :class="netIf.isUp ? 'is-up' : 'is-down'">
            {{ netIf.isUp ? 'UP' : 'DOWN' }}
          </span>
        </div>

        <div class="net-details">
          <div class="net-row">
            <span class="net-label">MAC 地址（点击复制）：</span>
            <span
              class="net-val font-mono"
              :class="{ 'copyable-val': Boolean(netIf.mac) }"
              :title="netIf.mac ? '点击复制 MAC 地址' : ''"
              @click="netIf.mac && emit('copy-value', netIf.mac, 'MAC')"
            >
              {{ netIf.mac || '无 MAC / 虚拟设备' }}
            </span>
          </div>

          <div v-if="netIf.ipv4 && netIf.ipv4.length" class="net-row">
            <span class="net-label">IPv4 地址（点击复制）：</span>
            <div class="ip-tags">
              <button
                v-for="ip in netIf.ipv4"
                :key="ip"
                type="button"
                class="ip-tag ipv4 copyable-tag"
                title="点击复制 IPv4"
                @click="emit('copy-value', ip, 'IPv4')"
              >
                {{ ip }}
              </button>
            </div>
          </div>

          <div v-if="netIf.ipv6 && netIf.ipv6.length" class="net-row">
            <span class="net-label">IPv6 地址（点击复制）：</span>
            <div class="ip-tags">
              <button
                v-for="ip in netIf.ipv6"
                :key="ip"
                type="button"
                class="ip-tag ipv6 copyable-tag"
                title="点击复制 IPv6"
                @click="emit('copy-value', ip, 'IPv6')"
              >
                {{ ip }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
