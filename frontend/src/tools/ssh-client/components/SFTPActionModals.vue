<!-- SFTPActionModals.vue: SFTP 新建文件夹、重命名与删除确认弹窗集合 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  showNewFolderModal: { type: Boolean, default: false },
  newFolderName: { type: String, default: '' },
  showRenameModal: { type: Boolean, default: false },
  renameTarget: { type: Object, default: () => null },
  newRenameName: { type: String, default: '' },
  deleteConfirmTarget: { type: Object, default: () => null },
})

const emit = defineEmits([
  'update:showNewFolderModal',
  'update:newFolderName',
  'confirm-create-folder',
  'update:showRenameModal',
  'update:newRenameName',
  'confirm-rename',
  'update:deleteConfirmTarget',
  'confirm-delete',
])
</script>

<template>
  <div>
    <!-- 1. 新建文件夹弹窗 -->
    <div
      v-if="showNewFolderModal"
      class="ssh-modal-backdrop"
      @click.self="emit('update:showNewFolderModal', false)"
    >
      <div class="ssh-mini-modal" @click.stop>
        <h4 class="mini-modal-title">新建文件夹</h4>
        <input
          :value="newFolderName"
          type="text"
          class="ssh-input mini-input"
          placeholder="请输入文件夹名称"
          autofocus
          @input="emit('update:newFolderName', $event.target.value)"
          @keydown.enter="emit('confirm-create-folder')"
        />
        <div class="mini-modal-footer">
          <button
            class="ssh-btn cancel-btn"
            type="button"
            @click="emit('update:showNewFolderModal', false)"
          >
            取消
          </button>
          <button
            class="ssh-btn primary-btn"
            type="button"
            @click="emit('confirm-create-folder')"
          >
            确认创建
          </button>
        </div>
      </div>
    </div>

    <!-- 2. 重命名弹窗 -->
    <div
      v-if="showRenameModal"
      class="ssh-modal-backdrop"
      @click.self="emit('update:showRenameModal', false)"
    >
      <div class="ssh-mini-modal" @click.stop>
        <h4 class="mini-modal-title">重命名</h4>
        <input
          :value="newRenameName"
          type="text"
          class="ssh-input mini-input"
          placeholder="请输入新名称"
          autofocus
          @input="emit('update:newRenameName', $event.target.value)"
          @keydown.enter="emit('confirm-rename')"
        />
        <div class="mini-modal-footer">
          <button
            class="ssh-btn cancel-btn"
            type="button"
            @click="emit('update:showRenameModal', false)"
          >
            取消
          </button>
          <button
            class="ssh-btn primary-btn"
            type="button"
            @click="emit('confirm-rename')"
          >
            确认修改
          </button>
        </div>
      </div>
    </div>

    <!-- 3. 删除确认弹窗 (UI 原生卡片风格，替代浏览器默认 window.confirm) -->
    <div
      v-if="deleteConfirmTarget"
      class="ssh-modal-backdrop"
      @click.self="emit('update:deleteConfirmTarget', null)"
    >
      <div class="ssh-mini-modal delete-confirm-modal" @click.stop>
        <div class="confirm-modal-header">
          <div class="confirm-modal-icon danger">
            <IconBase name="trash" :size="16" />
          </div>
          <h4 class="mini-modal-title">删除确认</h4>
        </div>
        <p class="confirm-modal-desc">
          确定要彻底删除{{ deleteConfirmTarget.isDir ? '文件夹' : '文件' }}
          <span class="delete-target-name">「{{ deleteConfirmTarget.name }}」</span>
          {{ deleteConfirmTarget.isDir ? '及其内部所有文件' : '' }}吗？<br />
          <span class="confirm-warning">此操作不可撤销，请谨慎操作。</span>
        </p>
        <div class="mini-modal-footer">
          <button
            class="ssh-btn cancel-btn"
            type="button"
            @click="emit('update:deleteConfirmTarget', null)"
          >
            取消
          </button>
          <button
            class="ssh-btn danger-btn"
            type="button"
            @click="emit('confirm-delete')"
          >
            确认删除
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
