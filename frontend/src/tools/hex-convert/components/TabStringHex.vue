<!-- TabStringHex.vue: 字符串与 16 进制双向转码配置与双栏编辑视图组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  strState: {
    type: Object,
    required: true,
  },
  convertStrToHex: {
    type: Function,
    required: true,
  },
  convertHexToStr: {
    type: Function,
    required: true,
  },
  handleCopy: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="tab-content tab-string-hex">
    <div class="panel-card">
      <div class="card-head">
        <div class="card-title">
          <IconBase name="settings" :size="15" class="card-title-icon" />
          <span>编码与格式配置</span>
        </div>
        <div class="card-actions">
          <div class="filter-group">
            <span class="f-label">文本编码:</span>
            <select v-model="strState.encoding" class="styled-select-small">
              <option value="utf-8">UTF-8 (推荐通用)</option>
              <option value="gbk">GBK / GB2312 (中文协议)</option>
              <option value="ascii">ASCII (纯英文)</option>
            </select>
          </div>

          <div class="filter-group">
            <span class="f-label">Hex 表现形式:</span>
            <select v-model="strState.hexFormat" class="styled-select-small">
              <option value="space">空格分隔 (AA BB CC)</option>
              <option value="compact">无空格连续 (AABBCC)</option>
              <option value="c-array">C 语言数组 const uint8_t[]</option>
              <option value="go-slice">Go 语言切片 []byte{...}</option>
              <option value="escape">转义序列 (\xAA\xBB)</option>
            </select>
          </div>
        </div>
      </div>

      <div class="card-body">
        <div class="two-col-layout">
          <div class="field-block">
            <div class="field-header">
              <div class="field-title">
                <IconBase name="text" :size="14" />
                <span>纯文本字符串 (输入实时转 Hex)</span>
              </div>
              <button type="button" class="btn-copy-small" @click="handleCopy(strState.text)">复制</button>
            </div>
            <textarea
              v-model="strState.text"
              class="styled-textarea font-mono"
              rows="9"
              placeholder="在此输入文本字符串..."
              @input="convertStrToHex"
            ></textarea>
            <div v-if="strState.encodingError" class="inline-notice warning">
              {{ strState.encodingError }}
            </div>
          </div>

          <div class="field-block">
            <div class="field-header">
              <div class="field-title">
                <IconBase name="binary" :size="14" />
                <span>16 进制表示 (字节数: {{ strState.byteCount }})</span>
              </div>
              <button type="button" class="btn-copy-small" @click="handleCopy(strState.hexOutput)">复制 Hex</button>
            </div>
            <textarea
              v-model="strState.hexOutput"
              class="styled-textarea font-mono"
              rows="9"
              placeholder="在此输入 16 进制字符串（支持双向还原文本）..."
              @input="convertHexToStr"
            ></textarea>
            <div v-if="strState.hexWarning" class="inline-notice warning">
              {{ strState.hexWarning }}
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
