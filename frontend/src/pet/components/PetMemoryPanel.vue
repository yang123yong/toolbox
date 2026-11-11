<script setup>
import { ref, watch } from 'vue'

const props = defineProps({ memory: Object, busy: Boolean })
const emit = defineEmits(['save', 'forget', 'close'])
const nickname = ref('')
const preferences = ref('')
const confirmForget = ref(false)
watch(() => props.memory, (memory) => {
  nickname.value = memory?.profile?.nickname || ''
  preferences.value = memory?.profile?.preferences || ''
}, { immediate: true })
</script>

<template>
  <section class="pet-memory-panel custom-scroll" aria-label="相处小档案">
    <p class="memory-title">相处小档案</p>
    <label>悠悠怎么称呼你
      <input v-model="nickname" maxlength="40" placeholder="例如：小鱼" />
    </label>
    <label>喜好与相处方式
      <textarea v-model="preferences" maxlength="800" rows="3" placeholder="例如：喜欢猫咪和轻松聊天；不想被催促休息" />
    </label>
    <p class="memory-hint">保存后，聊天和自主互动都会参考。最近对话会在本机保留，图片不存入记忆。</p>
    <details v-if="memory?.summary">
      <summary>过往对话摘记</summary>
      <pre>{{ memory.summary }}</pre>
    </details>
    <div class="memory-actions">
      <button :disabled="busy" @click="emit('save', { nickname, preferences })">保存档案</button>
      <button :disabled="busy" @click="emit('close')">返回聊天</button>
      <button class="forget-btn" :disabled="busy" @click="confirmForget ? emit('forget') : (confirmForget = true)">{{ confirmForget ? '确认忘记全部？' : '忘记全部记忆' }}</button>
    </div>
  </section>
</template>

<style scoped>
.pet-memory-panel { flex: 1; min-height: 0; overflow: auto; padding: 12px; color: #334155; background: #f8fafc; font-size: 12px; }
.memory-title { margin: 0 0 10px; font-weight: 600; }
label { display: grid; gap: 5px; margin-bottom: 10px; }
input, textarea { width: 100%; box-sizing: border-box; border: 1px solid #94a3b8; border-radius: 6px; padding: 6px; background: white; color: #334155; font: inherit; resize: vertical; }
.memory-hint { font-size: 11px; line-height: 1.6; }
pre { white-space: pre-wrap; overflow-wrap: anywhere; font: inherit; }
.memory-actions { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 12px; }
.memory-actions button { padding: 5px 8px; flex-shrink: 0; white-space: nowrap; border-radius: 6px; background: #e2e8f0; color: #334155; border: 1px solid #cbd5e1; font-size: 11px; }
.memory-actions .forget-btn { color: #b91c1c; }
html[data-theme="dark"] .pet-memory-panel { background: #0f172a; color: #cbd5e1; }
html[data-theme="dark"] input, html[data-theme="dark"] textarea, html[data-theme="dark"] .memory-actions button { background: #1e293b; color: #e2e8f0; border-color: #475569; }
html[data-theme="dark"] .memory-actions .forget-btn { color: #fca5a5; }
</style>
