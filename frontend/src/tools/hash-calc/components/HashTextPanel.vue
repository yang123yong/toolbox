<!-- 待计算文本输入与加盐配置面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  textState: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['clear'])
</script>

<template>
  <section class="card-box">
    <div class="card-head">
      <div class="card-title-group">
        <IconBase name="text" :size="14" class="card-title-icon" />
        <span class="head-title">待计算文本</span>
      </div>
      <div class="card-head-actions">
        <span class="char-count">
          {{ textState.input.length }} 字符 · {{ textState.result ? `${textState.result.length} 字节` : '0 字节' }}
        </span>
        <button
          class="ghost small"
          type="button"
          :disabled="!textState.input && !textState.salt"
          title="清空待计算文本与盐值"
          @click="emit('clear')"
        >
          清空
        </button>
      </div>
    </div>

    <textarea
      v-model="textState.input"
      class="styled-textarea"
      placeholder="在此输入需要计算摘要的文本..."
      rows="4"
      spellcheck="false"
    ></textarea>

    <!-- 加盐 / HMAC 配置栏 -->
    <div class="salt-bar">
      <span class="salt-label">{{ textState.saltPos === 'hmac' ? 'HMAC 密钥:' : '加盐 (Salt):' }}</span>
      <input
        v-model="textState.salt"
        type="text"
        class="styled-input salt-input"
        :placeholder="textState.saltPos === 'hmac' ? '输入 HMAC 签名密钥 (Secret Key)...' : '可选盐值字符串'"
        spellcheck="false"
      />
      <select v-model="textState.saltPos" class="styled-select">
        <option value="none">不加盐</option>
        <option value="prefix">前缀 (Salt + Text)</option>
        <option value="suffix">后缀 (Text + Salt)</option>
        <option value="hmac">HMAC 密钥签名</option>
      </select>
    </div>

    <div v-if="textState.error" class="error-banner">
      <IconBase name="alert-circle" :size="14" />
      <span>{{ textState.error }}</span>
    </div>
  </section>
</template>
