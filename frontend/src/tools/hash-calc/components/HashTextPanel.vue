<!-- 待计算文本输入与加盐配置面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  textState: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <section class="card-box">
    <div class="card-head">
      <div class="card-title-group">
        <IconBase name="text" :size="14" class="card-title-icon" />
        <span class="head-title">待计算文本</span>
      </div>
      <span class="char-count">{{ textState.input.length }} 字符</span>
    </div>

    <textarea
      v-model="textState.input"
      class="styled-textarea"
      placeholder="在此输入需要计算摘要的文本..."
      rows="4"
      spellcheck="false"
    ></textarea>

    <!-- 加盐配置栏 -->
    <div class="salt-bar">
      <span class="salt-label">加盐 (Salt):</span>
      <input
        v-model="textState.salt"
        type="text"
        class="styled-input salt-input"
        placeholder="可选盐值/密钥字符串"
        spellcheck="false"
      />
      <select v-model="textState.saltPos" class="styled-select">
        <option value="none">不加盐</option>
        <option value="prefix">前缀 (Salt + Text)</option>
        <option value="suffix">后缀 (Text + Salt)</option>
      </select>
    </div>
  </section>
</template>
