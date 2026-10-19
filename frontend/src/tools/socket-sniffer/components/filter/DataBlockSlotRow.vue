<!-- 抓包数据块匹配单个偏移槽位行组件 -->
<script setup>
defineProps({
  item: {
    type: Object,
    required: true,
  },
  getSlotLineCount: {
    type: Function,
    required: true,
  },
  getSlotLineOffsetStr: {
    type: Function,
    required: true,
  },
  placeholderHex: {
    type: String,
    default: '',
  },
  placeholderText: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['slot-offset-change', 'slot-hex-input', 'slot-text-input'])
</script>

<template>
  <div class="iptool-slot-row">
    <input
      v-model="item.offsetHex"
      class="iptool-offset-input font-mono"
      type="text"
      placeholder="0x0000"
      @change="emit('slot-offset-change', item)"
    />
    <div class="iptool-dark-box">
      <div class="dark-line-col">
        <div
          v-for="lineIdx in getSlotLineCount(item)"
          :key="lineIdx"
          class="dark-line-num font-mono"
        >
          {{ getSlotLineOffsetStr(item, lineIdx - 1) }}
        </div>
      </div>
      <textarea
        v-model="item.hexData"
        class="dark-hex-textarea font-mono"
        :rows="getSlotLineCount(item)"
        :placeholder="placeholderHex"
        wrap="off"
        spellcheck="false"
        @input="emit('slot-hex-input', item, $event)"
      />
      <textarea
        v-model="item.textData"
        class="dark-text-textarea font-mono"
        :rows="getSlotLineCount(item)"
        :placeholder="placeholderText"
        wrap="off"
        spellcheck="false"
        @input="emit('slot-text-input', item, $event)"
      />
      <div
        v-if="getSlotLineCount(item) === 1"
        class="dark-scrollbar-mock"
      >
        <span class="scroll-arrow">▲</span>
        <div class="scroll-track"></div>
        <span class="scroll-arrow">▼</span>
      </div>
    </div>
    <input
      v-model.number="item.length"
      class="iptool-len-input font-mono"
      type="number"
      min="0"
      readonly
    />
  </div>
</template>
