<!-- LanContextMenu.vue: 局域网 IP 右键上下文菜单浮层组件，提供系统网络命令与端口扫描一键调起 -->
<script setup>
defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  x: {
    type: Number,
    default: 0,
  },
  y: {
    type: Number,
    default: 0,
  },
  item: {
    type: Object,
    default: null,
  },
})

defineEmits([
  'exec-cmd',
  'copy-ip',
  'inspect-host',
  'close',
])
</script>

<template>
  <div
    v-if="visible && item"
    class="ip-context-menu"
    :style="{ top: y + 'px', left: x + 'px' }"
    @click.stop
  >
    <div class="menu-header">
      IP: {{ item.ip }}
    </div>
    <div class="menu-divider"></div>

    <div class="menu-item" @click="$emit('exec-cmd', 'portscan')">
      <span>端口扫描(S)</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'share')">
      <span>访问共享目录</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'browser')">
      <span>浏览网页(V)</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'ping')">
      <span>调用Ping命令</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'tracert')">
      <span>调用Tracert(R)</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'telnet')">
      <span>调用Telnet(T)</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'netstat')">
      <span>调用netstat(N)</span>
    </div>
    <div class="menu-item" @click="$emit('exec-cmd', 'arp')">
      <span>调用ARP(A)</span>
    </div>

    <div class="menu-divider"></div>
    <div class="menu-item" @click="$emit('copy-ip', item.ip); $emit('close')">
      <span>复制 IP 地址</span>
    </div>
    <div class="menu-item" @click="$emit('inspect-host', item); $emit('close')">
      <span>查看主机详情</span>
    </div>
  </div>
</template>
