<!-- Redis 新建 Key 弹窗组件：支持 5 大基础数据结构定义、初始 TTL 设定与初值初始化 -->
<template>
  <div v-if="visible" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-dialog">
      <div class="dialog-header">
        <h3>新建 Key (至 DB {{ currentDB }})</h3>
        <button class="btn-dialog-close" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <div class="dialog-field">
          <label>键名 (Key Name):</label>
          <input
            v-model="newKeyForm.key"
            placeholder="例如: user:1001:profile 或 cache:goods:detail"
            class="dlg-input font-mono"
            @keydown.enter="handleCreateNewKey"
          />
        </div>
        <div class="dialog-row">
          <div class="dialog-field" style="flex: 1">
            <label>数据结构类型 (Type):</label>
            <select v-model="newKeyForm.type" class="dlg-select font-mono">
              <option value="string">String (字符串)</option>
              <option value="hash">Hash (哈希表)</option>
              <option value="list">List (双向列表)</option>
              <option value="set">Set (无序集合)</option>
              <option value="zset">ZSet (有序集合)</option>
            </select>
          </div>
          <div class="dialog-field" style="flex: 1">
            <label>过期时间 TTL (秒, -1 为永久):</label>
            <input
              v-model.number="newKeyForm.ttl"
              type="number"
              class="dlg-input font-mono"
            />
          </div>
        </div>
        <div v-if="newKeyForm.type === 'string'" class="dialog-field">
          <label>初始字符串值 (Initial Value):</label>
          <textarea
            v-model="newKeyForm.value"
            class="dlg-textarea font-mono"
            placeholder="输入初始字符串文本或 JSON 内容..."
          ></textarea>
        </div>
      </div>
      <div class="dialog-footer" style="justify-content: flex-end">
        <button class="btn-dlg-cancel" @click="$emit('close')">取消</button>
        <button class="btn-dlg-primary" @click="handleCreateNewKey">创建该 Key</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  currentDB: { type: Number, default: 0 },
  handleCreateNewKey: { type: Function, required: true },
})

defineEmits(['close'])

const newKeyForm = defineModel('newKeyForm', { type: Object, required: true })
</script>
