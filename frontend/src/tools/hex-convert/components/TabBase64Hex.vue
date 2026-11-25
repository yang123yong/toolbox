<!-- TabBase64Hex.vue: Base64 与 16 进制及纯文本三向互转视图面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  base64State: {
    type: Object,
    required: true,
  },
  updateFromBase64: {
    type: Function,
    required: true,
  },
  updateFromHex: {
    type: Function,
    required: true,
  },
  updateFromPlainText: {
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
  <div class="tab-content tab-base64-hex">
    <div class="two-col-layout">
      <!-- Base64 区域 -->
      <div class="panel-card">
        <div class="card-head">
          <div class="card-title">
            <IconBase name="package" :size="15" class="card-title-icon" />
            <span>Base64 字符串</span>
          </div>
          <div class="card-actions">
            <label class="checkbox-label">
              <input v-model="base64State.urlSafe" type="checkbox" />
              <span>URL-Safe (使用 - _)</span>
            </label>
            <button type="button" class="btn-copy-small" @click="handleCopy(base64State.base64Text, '已复制 Base64')">复制</button>
          </div>
        </div>
        <div class="card-body">
          <textarea
            v-model="base64State.base64Text"
            class="styled-textarea font-mono"
            rows="6"
            placeholder="在此输入或粘贴 Base64 字符串..."
            @input="updateFromBase64"
          ></textarea>
          <div v-if="base64State.base64Error" class="inline-notice error">
            {{ base64State.base64Error }}
          </div>
        </div>
      </div>

      <!-- 16 进制 Hex 区域 -->
      <div class="panel-card">
        <div class="card-head">
          <div class="card-title">
            <IconBase name="binary" :size="15" class="card-title-icon" />
            <span>16 进制 Hex 字节</span>
          </div>
          <div class="card-actions">
            <select v-model="base64State.hexFormat" class="styled-select-small">
              <option value="space">空格分隔 (AA BB)</option>
              <option value="compact">紧凑连续 (AABB)</option>
              <option value="prefix">0x 前缀 (0xAA, 0xBB)</option>
            </select>
            <label class="checkbox-label">
              <input v-model="base64State.uppercase" type="checkbox" />
              <span>大写</span>
            </label>
            <button type="button" class="btn-copy-small" @click="handleCopy(base64State.hexText, '已复制 Hex')">复制</button>
          </div>
        </div>
        <div class="card-body">
          <textarea
            v-model="base64State.hexText"
            class="styled-textarea font-mono"
            rows="6"
            placeholder="在此输入或查看 16 进制字节序列..."
            @input="updateFromHex"
          ></textarea>
          <div v-if="base64State.hexWarning" class="inline-notice warning">
            {{ base64State.hexWarning }}
          </div>
        </div>
      </div>
    </div>

    <!-- 还原文本预览卡片 -->
    <div class="panel-card" style="margin-top: 14px">
      <div class="card-head">
        <div class="card-title">
          <IconBase name="file" :size="15" class="card-title-icon" />
          <span>还原纯文本 (UTF-8)</span>
        </div>
        <div class="card-actions">
          <button type="button" class="btn-copy-small" @click="handleCopy(base64State.plainText, '已复制文本')">复制文本</button>
        </div>
      </div>
      <div class="card-body">
        <textarea
          v-model="base64State.plainText"
          class="styled-textarea font-mono"
          rows="3"
          placeholder="修改此处文本可实时生成 Base64 与 16 进制..."
          @input="updateFromPlainText"
        ></textarea>
      </div>
    </div>
  </div>
</template>
