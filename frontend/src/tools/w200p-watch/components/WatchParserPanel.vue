<!-- WatchParserPanel.vue: 腕表报文解析工作区（预设示例栏、十六进制/Base64输入框与多帧拆解卡片） -->
<script setup>
defineProps({
  loading: {
    type: Boolean,
    default: false,
  },
  parseError: {
    type: String,
    default: '',
  },
  parseInput: {
    type: String,
    default: '',
  },
  parsedPackets: {
    type: Array,
    default: null,
  },
  samples: {
    type: Array,
    default: () => [],
  },
  copiedKey: {
    type: String,
    default: '',
  },
})

defineEmits(['update:parseInput', 'parse', 'format-hex', 'reset', 'fill-sample', 'copy'])
</script>

<template>
  <div class="panel">
    <div class="tool-toolbar">
      <button :disabled="loading" type="button" @click="$emit('parse')">
        {{ loading ? '解析中…' : '解析报文' }}
      </button>
      <button v-if="parseInput" class="ghost" type="button" @click="$emit('format-hex')">格式化空格</button>
      <button class="ghost" type="button" @click="$emit('reset')">清空</button>
      <span v-if="parsedPackets && parsedPackets.length" class="frame-count-tip">
        共识别 {{ parsedPackets.length }} 帧
      </span>
    </div>

    <div class="sample-bar">
      <span class="sample-label">填入预设示例：</span>
      <button
        v-for="(sample, idx) in samples"
        :key="idx"
        type="button"
        class="ghost sample-btn"
        @click="$emit('fill-sample', sample.hex)"
      >
        {{ sample.label }}
      </button>
    </div>

    <label class="tool-field compact">
      <span>Hex 或 Base64 原始报文（支持多帧连续粘贴，以 BD 或 FF 开头，小端序）</span>
      <textarea
        :value="parseInput"
        placeholder="例如：bdf9010300006400009404000028f2cd5f03"
        spellcheck="false"
        rows="3"
        @input="$emit('update:parseInput', $event.target.value)"
      ></textarea>
      <span class="input-meta-tip">字符数: {{ parseInput.length }}</span>
    </label>

    <p v-if="parseError" class="tip tip-error">{{ parseError }}</p>

    <!-- 解析结果呈现 -->
    <template v-if="parsedPackets && parsedPackets.length">
      <div v-for="(pkt, idx) in parsedPackets" :key="idx" class="pkt-card">
        <div class="pkt-header">
          <span class="pkt-title">
            帧 #{{ idx + 1 }} : {{ pkt.msgName || '异常/截断帧' }}<template v-if="pkt.msgId"> (MSGID = 0x{{ pkt.msgId }})</template>
          </span>
          <span v-if="pkt.checksumHex" class="badge" :class="pkt.checkValid ? 'badge-ok' : 'badge-error'">
            {{ pkt.checkValid ? '校验和正确' : '校验和错误' }}
          </span>
          <span v-if="pkt.direction" class="badge dir-badge">{{ pkt.direction }}</span>
          <div class="pkt-header-actions">
            <button
              v-if="pkt.parsedJson"
              class="ghost small"
              type="button"
              @click="$emit('copy', JSON.stringify(pkt.parsedJson, null, 2), 'json_' + idx)"
            >
              {{ copiedKey === 'json_' + idx ? '已复制' : '复制 JSON' }}
            </button>
          </div>
        </div>

        <p v-if="pkt.errorMsg" class="tip tip-error">{{ pkt.errorMsg }}</p>

        <template v-else>
          <div class="kv-grid">
            <div class="kv-item">
              <span class="kv-label">包头 Header</span>
              <span class="kv-value mono">{{ pkt.header }}</span>
            </div>
            <div class="kv-item">
              <span class="kv-label">MsgID</span>
              <span class="kv-value mono">0x{{ pkt.msgId }}</span>
            </div>
            <div class="kv-item">
              <span class="kv-label">校验码 Checksum</span>
              <span class="kv-value mono">
                0x{{ pkt.checksumHex }} (计算值: 0x{{ pkt.calculatedCheck }})
              </span>
            </div>
            <div class="kv-item">
              <span class="kv-label">Payload 长度</span>
              <span class="kv-value mono">{{ pkt.payloadHex.length / 2 }} 字节</span>
            </div>
          </div>

          <!-- 字段列表 -->
          <div class="sub-title">有效负载 (Payload) 拆解表</div>
          <div v-if="pkt.parsedFields && pkt.parsedFields.length" class="table-wrap">
            <table class="data-table">
              <thead>
                <tr>
                  <th style="width: 140px">字段名</th>
                  <th style="width: 160px">标识名称</th>
                  <th>解析后数值</th>
                  <th style="width: 140px">Raw Hex</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="f in pkt.parsedFields" :key="f.key">
                  <td class="mono">{{ f.key }}</td>
                  <td>{{ f.label }}</td>
                  <td class="mono val-cell">{{ f.value }}</td>
                  <td class="mono hex-cell">{{ f.rawBytes }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="tip">该类型报文暂无细粒度字段拆解，可通过下方原始 Payload Hex 查看。</p>

          <!-- Hex 原始文本与复制 -->
          <div class="sub-title block-head">
            <span>原始 Hex 报文</span>
            <button
              class="ghost small"
              type="button"
              @click="$emit('copy', pkt.rawHexFormatted || pkt.rawHex, 'rawHex_' + idx)"
            >
              {{ copiedKey === 'rawHex_' + idx ? '已复制' : '复制 Hex' }}
            </button>
          </div>
          <pre class="mono-box">{{ pkt.rawHexFormatted || pkt.rawHex }}</pre>
        </template>
      </div>
    </template>
  </div>
</template>
