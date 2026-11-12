<!-- 快捷记事本弹窗聚合挂载组件 (新建/重命名/移动/删除/回收站) -->
<script setup>
import CreateModal from './CreateModal.vue'
import RenameModal from './RenameModal.vue'
import MoveModal from './MoveModal.vue'
import DeleteModal from './DeleteModal.vue'
import TrashModal from './TrashModal.vue'
import ConfirmModal from './ConfirmModal.vue'

defineProps({
  modals: {
    type: Object,
    required: true,
  },
  folderOptions: {
    type: Array,
    default: () => [],
  },
  getNodeDisplayName: {
    type: Function,
    required: true,
  },
  trash: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits([
  'confirm-create',
  'save-rename',
  'save-move',
  'confirm-delete',
  'empty-trash',
  'restore-item',
  'confirm-ok',
  'confirm-cancel',
])
</script>

<template>
  <div class="notepad-modals-container">
    <!-- 新建目录/笔记弹窗 -->
    <CreateModal
      :modal="modals.create"
      @close="modals.create.visible = false"
      @confirm="emit('confirm-create')"
    />

    <!-- 重命名弹窗 -->
    <RenameModal
      :modal="modals.rename"
      @close="modals.rename.visible = false"
      @confirm="emit('save-rename')"
    />

    <!-- 移动目录弹窗 -->
    <MoveModal
      :modal="modals.move"
      :folder-options="folderOptions"
      :get-node-display-name="getNodeDisplayName"
      @close="modals.move.visible = false"
      @confirm="emit('save-move')"
    />

    <!-- 删除确认弹窗 -->
    <DeleteModal
      :modal="modals.delete"
      @close="modals.delete.visible = false"
      @confirm="emit('confirm-delete')"
    />

    <!-- 回收站管理弹窗 -->
    <TrashModal
      :modal="modals.trash"
      :trash="trash"
      @close="modals.trash.visible = false"
      @empty-trash="emit('empty-trash')"
      @restore-item="emit('restore-item', $event)"
    />

    <!-- 通用操作确认弹窗 (替代原生 window.confirm) -->
    <ConfirmModal
      v-if="modals.confirm"
      :modal="modals.confirm"
      @close="emit('confirm-cancel')"
      @confirm="emit('confirm-ok')"
    />
  </div>
</template>
