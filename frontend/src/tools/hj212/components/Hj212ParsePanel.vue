<!-- Hj212ParsePanel.vue: HJ212 报文解析面板组件，负责报文拆解与参数校验展示 -->
<script setup>
defineProps({
  parseInput: {
    type: String,
    default: '',
  },
  parseEncoding: {
    type: String,
    default: 'ascii',
  },
  loading: {
    type: Boolean,
    default: false,
  },
  frame: {
    type: Object,
    default: null,
  },
  formBlock: {
    type: Object,
    default: null,
  },
  sampleFrames: {
    type: Array,
    required: true,
  },
  encodings: {
    type: Array,
    required: true,
  },
  copiedKey: {
    type: String,
    default: '',
  },
  lengthDesc: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:parseInput',
  'update:parseEncoding',
  'parse',
  'fillSample',
  'reset',
  'copy',
  'sendToBuild',
  'sendToCrc',
])
</script>

<template>
  <div class="panel panel-parse">
    <div class="tool-toolbar">
      <label>
        <span>报文编码</span>
        <select
          :value="parseEncoding"
          @change="emit('update:parseEncoding', $event.target.value)"
        >
          <option v-for="enc in encodings" :key="enc.key" :value="enc.key">
            {{ enc.label }}
          </option>
        </select>
      </label>
      <button :disabled="loading" type="button" @click="emit('parse')">解析</button>
      <button
        v-for="item in sampleFrames"
        :key="item.key"
        class="ghost"
        type="button"
        @click="emit('fillSample', item.frame)"
      >
        {{ item.label }}
      </button>
      <button class="ghost" type="button" @click="emit('reset')">清空</button>
      <template v-if="frame && (frame.fields?.length || frame.asciiFrame || parseInput)">
        <button
          v-if="frame.fields?.length"
          class="ghost"
          type="button"
          title="将拆解字段与 CP 参数回填到报文组包面板"
          @click="emit('sendToBuild', frame)"
        >
          回填至组包
        </button>
        <button
          v-if="frame.asciiFrame || parseInput"
          class="ghost"
          type="button"
          title="送入 CRC 计算页签复核校验码"
          @click="emit('sendToCrc', frame.asciiFrame || parseInput)"
        >
          送入 CRC 校验
        </button>
      </template>
    </div>

    <label class="tool-field compact">
      <span v-if="parseEncoding === 'hex'">
        十六进制字符串（每字节 2 位，空格 / 冒号 / 连字符 / 换行等分隔符自动忽略）
      </span>
      <span v-else>报文（可直接粘贴完整通讯包，含包头 ## 与包尾 CRLF；长度字段为数据段字节数的十进制写法）</span>
      <textarea
        :value="parseInput"
        :placeholder="parseEncoding === 'hex'
          ? '232330313334514E3D...（粘贴整帧十六进制字符串）'
          : '##0134QN=...;ST=32;CN=2011;MN=...;Flag=5;CP=&&...&&6B80'"
        spellcheck="false"
        @input="emit('update:parseInput', $event.target.value)"
      ></textarea>
    </label>

    <template v-if="frame">
      <p v-if="frame.valid" class="tip tip-ok">
        解析通过：拆解出 {{ frame.fields.length }} 个字段、{{ frame.cpItems.length }} 个数据区参数，CRC 与长度字段（按 4 位十进制口径）均一致
      </p>
      <p v-else class="tip tip-error">
        解析发现问题：{{ frame.errors.join('；') }}
      </p>

      <template v-if="formBlock">
        <div class="sub-title block-head">
          <span>{{ formBlock.title }}</span>
          <button class="ghost small" type="button" @click="emit('copy', formBlock.text, formBlock.key)">
            {{ copiedKey === formBlock.key ? '已复制' : '复制' }}
          </button>
        </div>
        <pre class="mono-box">{{ formBlock.text }}</pre>
      </template>

      <template v-if="frame.header">
        <div class="kv-grid">
          <div class="kv-item">
            <span class="kv-label">输入编码</span>
            <span class="kv-value">{{ frame.inputEncoding === 'hex' ? '十六进制字符串' : 'ASCII 报文' }}</span>
          </div>
          <div class="kv-item">
            <span class="kv-label">整帧字节数</span>
            <span class="kv-value">{{ frame.frameBytes }} 字节{{ frame.hasCrlf ? '（含包尾 CRLF）' : '（不含 CRLF）' }}</span>
          </div>
          <div class="kv-item"><span class="kv-label">包头</span><span class="kv-value">{{ frame.header || '—' }}</span></div>
          <div class="kv-item"><span class="kv-label">长度字段</span><span class="kv-value">{{ frame.lenField }}（{{ lengthDesc(frame) }}）</span></div>
          <div class="kv-item"><span class="kv-label">数据段实际长度</span><span class="kv-value">{{ frame.actualLen }} 字节</span></div>
          <div class="kv-item"><span class="kv-label">报文中 CRC</span><span class="kv-value">{{ frame.crcField }}</span></div>
          <div class="kv-item"><span class="kv-label">计算所得 CRC</span><span class="kv-value">{{ frame.crcExpect || '—' }}</span></div>
          <div class="kv-item">
            <span class="kv-label">CRC 校验</span>
            <span class="kv-value">
              <span class="badge" :class="frame.crcOk ? 'badge-ok' : 'badge-error'">
                {{ frame.crcOk ? '一致' : '不一致' }}
              </span>
            </span>
          </div>
        </div>

        <p v-if="frame.crcHint" class="tip tip-warn">{{ frame.crcHint }}</p>
        <p v-for="(warn, i) in frame.warnings" :key="'w' + i" class="tip tip-warn">{{ warn }}</p>

        <div class="sub-title">数据段字段拆解</div>
        <div class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width: 90px;">字段</th>
                <th style="width: 34%;">值</th>
                <th>说明</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="field in frame.fields" :key="field.key">
                <td class="mono">{{ field.key }}</td>
                <td class="mono">{{ field.value }}</td>
                <td>{{ field.note || '非标准字段' }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <template v-if="frame.cpItems.length">
          <div class="sub-title">CP 数据区参数</div>
          <div class="table-wrap">
            <table class="data-table">
              <thead>
                <tr>
                  <th style="width: 40%;">参数</th>
                  <th>值</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(item, i) in frame.cpItems" :key="'cp' + i">
                  <td class="mono">{{ item.key }}</td>
                  <td class="mono">{{ item.value }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <div class="sub-title">数据段原文</div>
        <pre class="mono-box">{{ frame.segment }}</pre>
      </template>
    </template>
  </div>
</template>
