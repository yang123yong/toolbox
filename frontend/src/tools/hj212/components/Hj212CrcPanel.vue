<!-- Hj212CrcPanel.vue: HJ212 报文与数据段独立 CRC16 计算与帧匹配校验面板 -->
<script setup>
defineProps({
  crcInput: {
    type: String,
    default: '',
  },
  crc: {
    type: Object,
    default: null,
  },
  loading: {
    type: Boolean,
    default: false,
  },
  copiedKey: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'update:crcInput',
  'crc',
  'fillSample',
  'fillTestVector',
  'clear',
  'copy',
])
</script>

<template>
  <div class="panel panel-crc">
    <div class="tool-toolbar">
      <button :disabled="loading" type="button" @click="emit('crc')">计算 CRC16</button>
      <button class="ghost" type="button" @click="emit('fillSample')">填入示例报文</button>
      <button class="ghost" type="button" @click="emit('fillTestVector')">填入校验向量</button>
      <button class="ghost" type="button" @click="emit('clear')">清空</button>
      <button
        v-if="crc"
        class="ghost"
        type="button"
        @click="emit('copy', crc.crcField, 'crcField')"
      >
        {{ copiedKey === 'crcField' ? '已复制 CRC' : `复制 CRC (${crc.crcField})` }}
      </button>
    </div>

    <label class="tool-field compact">
      <span>输入文本；若以 ## 开头则识别为完整通讯包，自动拆出数据段计算并核对报文自带 CRC</span>
      <textarea
        :value="crcInput"
        placeholder="123456789 或 ##0134QN=...&&6B80"
        spellcheck="false"
        @input="emit('update:crcInput', $event.target.value)"
      ></textarea>
    </label>

    <template v-if="crc">
      <p v-if="crc.isFrame" class="tip" :class="crc.frameOk ? 'tip-ok' : 'tip-error'">
        {{ crc.frameOk
          ? `报文自带 CRC ${crc.frameCrc} 与数据段计算结果一致`
          : `报文自带 CRC ${crc.frameCrc} 与数据段计算结果 ${crc.crcField} 不一致` }}
      </p>

      <div class="kv-grid">
        <div class="kv-item"><span class="kv-label">CRC16（十六进制）</span><span class="kv-value">{{ crc.crcField }}</span></div>
        <div class="kv-item"><span class="kv-label">CRC16（十进制）</span><span class="kv-value">{{ crc.crc }}</span></div>
        <div class="kv-item"><span class="kv-label">参与计算字节数</span><span class="kv-value">{{ crc.bytes }}</span></div>
        <div v-if="crc.isFrame" class="kv-item"><span class="kv-label">「长度字段+数据段」范围 CRC</span><span class="kv-value">{{ crc.fullCrc }}</span></div>
      </div>

      <template v-if="crc.isFrame">
        <div class="sub-title">参与计算的数据段</div>
        <pre class="mono-box">{{ crc.segment }}</pre>
      </template>
    </template>
  </div>
</template>
