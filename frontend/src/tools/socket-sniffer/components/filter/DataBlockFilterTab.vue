<!-- 抓包数据块多槽位二进制/文本模式匹配规则面板组件 -->
<script setup>
import DataBlockSlotRow from './DataBlockSlotRow.vue'

defineProps({
  filterDraft: {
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
})

const emit = defineEmits([
  'slot-offset-change',
  'slot-hex-input',
  'slot-text-input',
])
</script>

<template>
  <div class="tab-panel iptool-datablock-panel">
    <div class="iptool-blue-banner">
      数据块匹配
    </div>

    <div class="iptool-mode-row">
      <label class="iptool-radio">
        <input
          v-model="filterDraft.dataBlockFilter.matchMode"
          type="radio"
          value="specific"
        />
        <span>特定位置的数据块匹配</span>
      </label>
      <label class="iptool-radio">
        <input
          v-model="filterDraft.dataBlockFilter.matchMode"
          type="radio"
          value="anywhere"
        />
        <span>任意位置的数据块匹配</span>
      </label>
    </div>

    <div class="iptool-db-header">
      <span class="db-hdr-offset">◆偏移</span>
      <span class="db-hdr-hex">◆二进制数据区</span>
      <span class="db-hdr-text">◆文本数据区</span>
      <span class="db-hdr-len">长度</span>
    </div>

    <div class="iptool-slots-wrapper">
      <!-- 槽位 0 -->
      <DataBlockSlotRow
        :item="filterDraft.dataBlockFilter.items[0]"
        :get-slot-line-count="getSlotLineCount"
        :get-slot-line-offset-str="getSlotLineOffsetStr"
        placeholder-hex="73 63 6c 77"
        placeholder-text="sclw"
        @slot-offset-change="emit('slot-offset-change', $event)"
        @slot-hex-input="(item, e) => emit('slot-hex-input', item, e)"
        @slot-text-input="(item, e) => emit('slot-text-input', item, e)"
      />

      <!-- 运算符 1: 或者 / 并且 -->
      <div class="iptool-connector-row">
        <div class="connector-box">
          <label class="iptool-radio small">
            <input
              v-model="filterDraft.dataBlockFilter.op1"
              type="radio"
              value="or"
            />
            <span>或者</span>
          </label>
          <label class="iptool-radio small">
            <input
              v-model="filterDraft.dataBlockFilter.op1"
              type="radio"
              value="and"
            />
            <span>并且</span>
          </label>
        </div>
      </div>

      <!-- 槽位 1 -->
      <DataBlockSlotRow
        :item="filterDraft.dataBlockFilter.items[1]"
        :get-slot-line-count="getSlotLineCount"
        :get-slot-line-offset-str="getSlotLineOffsetStr"
        @slot-offset-change="emit('slot-offset-change', $event)"
        @slot-hex-input="(item, e) => emit('slot-hex-input', item, e)"
        @slot-text-input="(item, e) => emit('slot-text-input', item, e)"
      />

      <!-- 运算符 2: 或者 / 并且 -->
      <div class="iptool-connector-row">
        <div class="connector-box">
          <label class="iptool-radio small">
            <input
              v-model="filterDraft.dataBlockFilter.op2"
              type="radio"
              value="or"
            />
            <span>或者</span>
          </label>
          <label class="iptool-radio small">
            <input
              v-model="filterDraft.dataBlockFilter.op2"
              type="radio"
              value="and"
            />
            <span>并且</span>
          </label>
        </div>
      </div>

      <!-- 槽位 2 -->
      <DataBlockSlotRow
        :item="filterDraft.dataBlockFilter.items[2]"
        :get-slot-line-count="getSlotLineCount"
        :get-slot-line-offset-str="getSlotLineOffsetStr"
        @slot-offset-change="emit('slot-offset-change', $event)"
        @slot-hex-input="(item, e) => emit('slot-hex-input', item, e)"
        @slot-text-input="(item, e) => emit('slot-text-input', item, e)"
      />
    </div>

    <!-- 底部说明标注 -->
    <div class="iptool-note-text">
      “偏移”：从IP包数据区起点计算的相对位置。“并且”高于“或者”的优先级。
    </div>
  </div>
</template>
