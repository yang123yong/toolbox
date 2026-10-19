<!-- Redis 键元信息与核心操作工具条组件 (类型徽章、重命名、TTL 控制、删除、刷新与复制) -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeKeyDetail: {
    type: Object,
    required: true,
  },
  activeKeyName: {
    type: String,
    required: true,
  },
  isReloading: {
    type: Boolean,
    default: false,
  },
  stringEditValue: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'execute-rename',
  'update-ttl',
  'delete-key',
  'refresh-key',
  'copy-raw',
])

const editingKeyName = defineModel('editingKeyName', { type: String, default: '' })
const editTtlVal = defineModel('editTtlVal', { type: Number, default: -1 })
</script>

<template>
  <div class="key-meta-toolbar">
    <div :class="['ardm-type-badge', 'font-mono', activeKeyDetail.type]">
      {{ activeKeyDetail.type.toUpperCase() }}
    </div>

    <div class="key-name-input-group">
      <input
        v-model="editingKeyName"
        class="ardm-key-input font-mono"
        @keydown.enter="emit('execute-rename')"
      />
      <button class="btn-inline-apply" title="确认重命名该 Key" @click="emit('execute-rename')">
        <IconBase name="check" :size="14" />
      </button>
    </div>

    <div class="ttl-control-group">
      <span class="ttl-label font-mono">TTL</span>
      <input
        v-model.number="editTtlVal"
        type="number"
        class="ardm-ttl-input font-mono"
        @keydown.enter="emit('update-ttl', editTtlVal)"
      />
      <button
        class="btn-ttl-action clear"
        title="设为永久 (-1)"
        @click="editTtlVal = -1; emit('update-ttl', -1)"
      >
        <IconBase name="close" :size="10" />
      </button>
      <button
        class="btn-ttl-action confirm"
        title="更新 TTL"
        @click="emit('update-ttl', editTtlVal)"
      >
        <IconBase name="check" :size="10" />
      </button>
    </div>

    <div class="meta-right-buttons">
      <button
        class="btn-tool-square red"
        title="删除该 Key (Delete)"
        @click="emit('delete-key', activeKeyName)"
      >
        <IconBase name="trash" :size="16" />
      </button>
      <button
        class="btn-tool-square green"
        :class="{ 'is-loading': isReloading }"
        :disabled="isReloading"
        title="重新加载 (Reload)"
        @click="emit('refresh-key', activeKeyName)"
      >
        <IconBase
          name="refresh"
          :size="16"
          :class="{ 'spin-rotate': isReloading }"
        />
      </button>
      <button
        class="btn-tool-square blue"
        title="复制原始数据"
        @click="emit('copy-raw')"
      >
        <IconBase name="copy" :size="16" />
      </button>
    </div>
  </div>
</template>
