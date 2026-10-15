<!-- BrowserAddBookmarkModal.vue：添加网址收藏弹窗 -->
<script setup>
defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  newBookmark: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'close',
  'save',
])
</script>

<template>
  <div v-if="show" class="bookmark-modal-overlay" @click.self="emit('close')">
    <div class="bookmark-modal">
      <div class="modal-title">添加网址收藏</div>
      <div class="modal-form">
        <div class="form-item">
          <label>网站名称</label>
          <input v-model="newBookmark.name" type="text" placeholder="例如：必应搜索" />
        </div>
        <div class="form-item">
          <label>网址 (URL)</label>
          <input v-model="newBookmark.url" type="text" placeholder="https://..." />
        </div>
      </div>
      <div class="modal-actions">
        <button class="modal-cancel-btn" @click="emit('close')">取消</button>
        <button
          class="modal-confirm-btn"
          :disabled="!newBookmark.name || !newBookmark.url"
          @click="emit('save')"
        >
          保存
        </button>
      </div>
    </div>
  </div>
</template>
