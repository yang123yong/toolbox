<script setup>
defineProps({
  openTabFiles: {
    type: Array,
    required: true,
  },
  activeId: {
    type: String,
    required: true,
  },
  getNodeDisplayName: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['select-tab', 'close-tab'])
</script>

<template>
  <div class="tabs-bar">
    <div
      v-for="file in openTabFiles"
      :key="file.id"
      class="tab-item"
      :class="{ active: file.id === activeId }"
      @click="emit('select-tab', file.id)"
      @auxclick.prevent.stop="emit('close-tab', file.id, $event)"
    >
      <span class="tab-icon">📄</span>
      <span class="tab-name">{{ getNodeDisplayName(file) }}</span>
      <span class="tab-close" @click.stop="emit('close-tab', file.id, $event)">✕</span>
    </div>
  </div>
</template>
