<!-- 抓包封包十六进制与 ASCII 原始转储视口组件 -->
<script setup>
defineProps({
  currentPacket: {
    type: Object,
    default: null,
  },
  hexDumpRows: {
    type: Array,
    required: true,
  },
  highlightRange: {
    type: Object,
    required: true,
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

const emit = defineEmits(['byte-click'])
</script>

<template>
  <div class="hexdump-section">
    <div class="panel-header">
      <span class="header-title">报文十六进制与文本数据</span>
      <span v-if="highlightRange.start >= 0" class="header-highlight-info font-mono">
        高亮: 偏移 {{ highlightRange.start }} ~ {{ highlightRange.end - 1 }} (共 {{ highlightRange.end - highlightRange.start }} 字节)
      </span>
    </div>

    <div class="hexdump-content">
      <div v-if="!currentPacket" class="hexdump-empty">
        无数据展示
      </div>
      <div v-else class="hexdump-table font-mono">
        <div v-for="row in hexDumpRows" :key="row.offsetStr" class="dump-row">
          <!-- 地址偏移 0000, 0010... -->
          <span class="dump-offset">{{ row.offsetStr }}</span>

          <!-- 十六进制字节列 -->
          <div v-if="showBinaryData" class="dump-hex-col">
            <template v-for="(item, idx) in row.hexItems" :key="'h_' + item.byteIdx">
              <span
                :class="['hex-byte', { highlighted: item.isHighlighted, empty: !item.exists }]"
                :title="item.exists ? `偏移: ${item.byteIdx} (0x${item.byteIdx.toString(16).toUpperCase()}), HEX: 0x${item.hex}` : ''"
                @click="item.exists && emit('byte-click', item.byteIdx)"
              >
                {{ item.hex }}
              </span>
              <span v-if="idx === 7" class="hex-gap"></span>
            </template>
          </div>

          <!-- ASCII 文本列 -->
          <div v-if="showTextData" class="dump-ascii-col">
            <span class="ascii-fence">|</span>
            <span
              v-for="item in row.asciiItems"
              :key="'a_' + item.byteIdx"
              :class="['ascii-char', { highlighted: item.isHighlighted, empty: !item.exists }]"
              :title="item.exists ? `偏移: ${item.byteIdx}, 字符: '${item.char}'` : ''"
              @click="item.exists && emit('byte-click', item.byteIdx)"
            >
              {{ item.char }}
            </span>
            <span class="ascii-fence">|</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
