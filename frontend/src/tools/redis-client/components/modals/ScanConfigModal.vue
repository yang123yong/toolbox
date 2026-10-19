<!-- Redis SCAN 参数规则配置弹窗组件：匹配通配符 Pattern 与单批扫描步长 Count 设定 -->
<template>
  <div v-if="visible" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-dialog" style="max-width: 380px">
      <div class="dialog-header">
        <h3>SCAN 扫描参数设置</h3>
        <button class="btn-dialog-close" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <div class="dialog-field">
          <label>匹配通配符规则 (Match Pattern):</label>
          <input
            :value="scanPattern"
            placeholder="*"
            class="dlg-input font-mono"
            @input="$emit('update:scanPattern', $event.target.value)"
          />
          <span class="field-hint">默认为 *，可配置如 user:*、cache:?? 等模式</span>
        </div>
        <div class="dialog-field">
          <label>单批次迭代步长 (Batch Count):</label>
          <input
            :value="scanCount"
            type="number"
            class="dlg-input font-mono"
            @input="$emit('update:scanCount', Number($event.target.value))"
          />
          <span class="field-hint">每次 SCAN 游标请求探测的 Key 数量，默认 200</span>
        </div>
      </div>
      <div class="dialog-footer" style="justify-content: flex-end">
        <button class="btn-dlg-cancel" @click="$emit('close')">取消</button>
        <button class="btn-dlg-primary" @click="$emit('apply')">应用并重新扫描</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  scanPattern: { type: String, default: '*' },
  scanCount: { type: Number, default: 200 },
})

defineEmits(['close', 'apply', 'update:scanPattern', 'update:scanCount'])
</script>
