<!-- 抓包视图中部分割与面板折叠控制条组件 -->
<script setup>
defineProps({
  currentPacket: {
    type: Object,
    default: null,
  },
  copySuccessMsg: {
    type: String,
    default: '',
  },
  showBinaryData: {
    type: Boolean,
    default: true,
  },
  showTextData: {
    type: Boolean,
    default: true,
  },
})

const emit = defineEmits([
  'prev-packet',
  'next-packet',
  'expand-all-tree',
  'collapse-all-tree',
  'copy-summary',
  'update:showBinaryData',
  'update:showTextData',
])
</script>

<template>
  <div class="iptool-middle">
    <div class="middle-nav">
      <button class="nav-btn" type="button" title="上一条报文" @click="emit('prev-packet')">&lt;</button>
      <button class="nav-btn" type="button" title="下一条报文" @click="emit('next-packet')">&gt;</button>
      <span class="middle-sep">|</span>
      <button class="nav-btn" type="button" title="全部展开" @click="emit('expand-all-tree')">+</button>
      <button class="nav-btn" type="button" title="全部折叠" @click="emit('collapse-all-tree')">-</button>
    </div>

    <div class="middle-summary" title="点击复制会话概要" @click="emit('copy-summary')">
      <span class="summary-text font-mono">
        {{ currentPacket ? currentPacket.summary : '未选择数据包' }}
      </span>
      <span v-if="copySuccessMsg" class="copy-tip">{{ copySuccessMsg }}</span>
    </div>

    <div class="middle-views">
      <label class="view-checkbox">
        <input
          :checked="showBinaryData"
          type="checkbox"
          @change="emit('update:showBinaryData', $event.target.checked)"
        />
        <span>二进制数据 (HEX)</span>
      </label>
      <label class="view-checkbox">
        <input
          :checked="showTextData"
          type="checkbox"
          @change="emit('update:showTextData', $event.target.checked)"
        />
        <span>文本数据 (ASCII)</span>
      </label>
    </div>
  </div>
</template>
