<!-- LanGridMatrix.vue: 局域网 254 主机矩阵网格视图组件，支持状态变动高亮动画、浮动提示与右键菜单触发 -->
<script setup>
defineProps({
  items: {
    type: Array,
    required: true,
  },
  isItemVisible: {
    type: Function,
    required: true,
  },
})

defineEmits(['inspect-host', 'right-click-host'])
</script>

<template>
  <div class="grid-matrix-wrapper">
    <div class="grid-matrix">
      <div
        v-for="item in items"
        :key="item.host"
        v-show="isItemVisible(item)"
        :class="['grid-item', item.status, { changed: item.changed }]"
        :title="`${item.ip}\n状态: ${item.status === 'online' ? '上线' : item.status === 'offline' ? '下线' : '未监测'}\n延迟: ${item.rttMs >= 0 ? item.rttMs + ' ms' : '-'}\nMAC: ${item.mac || '-'}`"
        @click="$emit('inspect-host', item)"
        @contextmenu.prevent="$emit('right-click-host', $event, item)"
      >
        <span class="host-num">{{ item.host }}</span>
      </div>
    </div>
  </div>
</template>
