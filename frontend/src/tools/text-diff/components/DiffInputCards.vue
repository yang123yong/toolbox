<!-- 原始文本与修改后文本双栏输入卡片组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  state: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="diff-inputs-grid">
    <!-- 原始文本 (Original) -->
    <div class="card-box input-card">
      <div class="card-head">
        <div class="card-title">
          <span class="card-icon">
            <IconBase name="file" :size="15" />
          </span>
          <span>原始文本 (Original)</span>
        </div>
        <span class="len-badge">{{ state.original.length }} 字符</span>
      </div>
      <div class="card-body">
        <textarea
          v-model="state.original"
          class="styled-textarea font-mono"
          placeholder="粘贴待比对的原始文本..."
          rows="6"
          spellcheck="false"
        ></textarea>
      </div>
    </div>

    <!-- 修改文本 (Modified) -->
    <div class="card-box input-card">
      <div class="card-head">
        <div class="card-title">
          <span class="card-icon">
            <IconBase name="edit" :size="15" />
          </span>
          <span>修改文本 (Modified)</span>
        </div>
        <span class="len-badge">{{ state.modified.length }} 字符</span>
      </div>
      <div class="card-body">
        <textarea
          v-model="state.modified"
          class="styled-textarea font-mono"
          placeholder="粘贴修改后的对比文本..."
          rows="6"
          spellcheck="false"
        ></textarea>
      </div>
    </div>
  </div>
</template>
