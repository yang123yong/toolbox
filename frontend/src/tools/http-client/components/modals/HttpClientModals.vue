<!-- HTTP 客户端弹窗群聚合与集中挂载组件 -->
<script setup>
import ConfirmModal from './ConfirmModal.vue'
import CurlModal from './CurlModal.vue'
import EnvironmentModal from './EnvironmentModal.vue'
import NewFolderModal from './NewFolderModal.vue'
import NewProjectModal from './NewProjectModal.vue'
import NodeRenameModal from './NodeRenameModal.vue'
import SaveAsModal from './SaveAsModal.vue'

defineProps({
  showEnvModal: {
    type: Boolean,
    default: false,
  },
  activeProject: {
    type: Object,
    default: null,
  },
  selectedModalEnvId: {
    type: String,
    default: '',
  },
  selectedModalEnv: {
    type: Object,
    default: null,
  },
  envModalTab: {
    type: String,
    default: 'headers',
  },
  cleanTrailingRows: {
    type: Function,
    required: true,
  },
  showCurlModal: {
    type: Boolean,
    default: false,
  },
  curlTab: {
    type: String,
    default: 'import',
  },
  curlInputText: {
    type: String,
    default: '',
  },
  curlExportText: {
    type: String,
    default: '',
  },
  showSaveAsModal: {
    type: Boolean,
    default: false,
  },
  saveAsName: {
    type: String,
    default: '',
  },
  saveAsFolderId: {
    type: String,
    default: '',
  },
  projectFoldersList: {
    type: Array,
    default: () => [],
  },
  showRenameModal: {
    type: Boolean,
    default: false,
  },
  renameNewName: {
    type: String,
    default: '',
  },
  showNewFolderModal: {
    type: Boolean,
    default: false,
  },
  newFolderName: {
    type: String,
    default: '',
  },
  showNewProjectModal: {
    type: Boolean,
    default: false,
  },
  newProjectName: {
    type: String,
    default: '',
  },
  newProjectDesc: {
    type: String,
    default: '',
  },
  confirmModal: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'close-env-modal',
  'select-modal-env',
  'add-env',
  'remove-env',
  'apply-env',
  'update:envModalTab',
  'env-param-input',
  'remove-env-row',
  'save-env',
  'close-curl-modal',
  'update:curlTab',
  'update:curlInputText',
  'parse-and-import-curl',
  'copy-text',
  'close-save-as-modal',
  'update:saveAsName',
  'update:saveAsFolderId',
  'confirm-save-as',
  'close-rename-modal',
  'update:renameNewName',
  'confirm-rename',
  'close-new-folder-modal',
  'update:newFolderName',
  'confirm-add-new-folder',
  'close-new-project-modal',
  'update:newProjectName',
  'update:newProjectDesc',
  'confirm-new-project',
  'close-confirm-modal',
  'confirm-ok',
])
</script>

<template>
  <div class="http-client-modals">
    <!-- 环境与全局参数设置弹窗 -->
    <EnvironmentModal
      :visible="showEnvModal"
      :active-project="activeProject"
      :selected-modal-env-id="selectedModalEnvId"
      :selected-modal-env="selectedModalEnv"
      :env-modal-tab="envModalTab"
      :clean-trailing-rows="cleanTrailingRows"
      @close="emit('close-env-modal')"
      @select-env="emit('select-modal-env', $event)"
      @add-env="emit('add-env')"
      @remove-env="emit('remove-env', $event)"
      @apply-env="emit('apply-env', $event)"
      @update:env-modal-tab="emit('update:envModalTab', $event)"
      @param-input="emit('env-param-input', $event)"
      @remove-env-row="emit('remove-env-row', $event)"
      @save="emit('save-env')"
    />

    <!-- cURL 导入/导出弹窗 -->
    <CurlModal
      :visible="showCurlModal"
      :curl-tab="curlTab"
      :curl-input-text="curlInputText"
      :curl-export-text="curlExportText"
      @close="emit('close-curl-modal')"
      @update:curl-tab="emit('update:curlTab', $event)"
      @update:curl-input-text="emit('update:curlInputText', $event)"
      @parse-and-import-curl="emit('parse-and-import-curl')"
      @copy-text="emit('copy-text', $event)"
    />

    <!-- 接口另存为弹窗 -->
    <SaveAsModal
      :visible="showSaveAsModal"
      :save-as-name="saveAsName"
      :save-as-folder-id="saveAsFolderId"
      :project-folders-list="projectFoldersList"
      @close="emit('close-save-as-modal')"
      @update:save-as-name="emit('update:saveAsName', $event)"
      @update:save-as-folder-id="emit('update:saveAsFolderId', $event)"
      @confirm="emit('confirm-save-as')"
    />

    <!-- 节点重命名弹窗 -->
    <NodeRenameModal
      :visible="showRenameModal"
      :rename-new-name="renameNewName"
      @close="emit('close-rename-modal')"
      @update:rename-new-name="emit('update:renameNewName', $event)"
      @confirm="emit('confirm-rename')"
    />

    <!-- 新建目录弹窗 -->
    <NewFolderModal
      :visible="showNewFolderModal"
      :new-folder-name="newFolderName"
      @close="emit('close-new-folder-modal')"
      @update:new-folder-name="emit('update:newFolderName', $event)"
      @confirm="emit('confirm-add-new-folder')"
    />

    <!-- 新建项目弹窗 -->
    <NewProjectModal
      :visible="showNewProjectModal"
      :new-project-name="newProjectName"
      :new-project-desc="newProjectDesc"
      @close="emit('close-new-project-modal')"
      @update:new-project-name="emit('update:newProjectName', $event)"
      @update:new-project-desc="emit('update:newProjectDesc', $event)"
      @confirm="emit('confirm-new-project')"
    />

    <!-- 确认操作弹窗 -->
    <ConfirmModal
      :visible="confirmModal.visible"
      :title="confirmModal.title"
      :message="confirmModal.message"
      :confirm-text="confirmModal.confirmText"
      :type="confirmModal.type"
      @close="emit('close-confirm-modal')"
      @confirm="emit('confirm-ok')"
    />
  </div>
</template>
