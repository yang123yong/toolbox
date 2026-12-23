<!-- HTTP 客户端主视图容器组件，负责项目流转、请求生命周期与界面编排 -->
<script setup>
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { useToast } from '@/composables/useToast.js'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useTabDiscardGuard } from '@/composables/useTabDiscardGuard.js'

// 样式与领域组合式逻辑
import './styles/http-client.css'
import { useApiTree } from './composables/useApiTree.js'
import { useCurlConverter } from './composables/useCurlConverter.js'
import { useEnvironment } from './composables/useEnvironment.js'
import { useProjectStore } from './composables/useProjectStore.js'
import { useRequestEditor } from './composables/useRequestEditor.js'
import { useRequestExecutor } from './composables/useRequestExecutor.js'

// 业务子组件
import ProjectHub from './components/hub/ProjectHub.vue'
import WorkspaceHeader from './components/workspace/WorkspaceHeader.vue'
import SidebarHistory from './components/sidebar/SidebarHistory.vue'
import SidebarTree from './components/sidebar/SidebarTree.vue'
import UrlBar from './components/editor/UrlBar.vue'
import RequestConfigPanel from './components/editor/RequestConfigPanel.vue'
import ResponseViewer from './components/response/ResponseViewer.vue'
import HttpClientModals from './components/modals/HttpClientModals.vue'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { copy } = useClipboard()
const { showToast } = useToast()
const { theme } = usePreferences()
const { state: runner, run, reset } = useToolRunner('http-client')
const isToolActive = useToolActive('http-client')

// 请求进行中禁止后台冷标签卸载，避免丢失响应并遗留后端请求
useTabDiscardGuard('http-client', () => Boolean(runner.running))

// 确认弹窗统一状态
const confirmModal = reactive({
  visible: false,
  title: '确认操作',
  message: '',
  confirmText: '确定',
  type: 'danger',
  onConfirm: null,
})

function showConfirm({ title = '确认操作', message, confirmText = '确定', type = 'danger', onConfirm }) {
  confirmModal.title = title
  confirmModal.message = message
  confirmModal.confirmText = confirmText
  confirmModal.type = type
  confirmModal.onConfirm = onConfirm
  confirmModal.visible = true
}

function handleConfirmOk() {
  const cb = confirmModal.onConfirm
  confirmModal.visible = false
  if (cb) cb()
}

// 1. 项目数据持久化与工作区状态
const projectStore = useProjectStore({ showToast, showConfirm })
const {
  currentView,
  projects,
  activeProjectId,
  projectSearchKey,
  activeProject,
  filteredProjects,
  saveToStorage,
  debouncedSaveToStorage,
  getProjectStats,
  getProjectActiveBaseUrl,
  getProjectActiveEnvName,
} = projectStore

// 2. 环境管理与变量插值
const envStore = useEnvironment({
  activeProject,
  saveToStorage,
  showToast,
})
const {
  showEnvModal,
  selectedModalEnvId,
  envModalTab,
  activeEnv,
  selectedModalEnv,
  addEnvironment,
  removeEnvironment,
  openEnvModal,
  removeEnvRow,
  applyVariables,
  ensureEnvTrailingRows,
} = envStore

// 3. 当前接口编辑器状态
const reqEditor = useRequestEditor({
  activeEnv,
  applyVariables,
})
const {
  currentReq,
  activeReqTab,
  formatErrorMsg,
  resolvedFullURL,
  isRelativeUrl,
  onParamInput,
  removeTableRow,
  addTableRow,
  ensureTrailingEmptyRows,
  cleanTrailingRows,
  prettifyJsonBody,
  buildEffectiveRequestData,
} = reqEditor

function handleBodyParamInput(type, idx) {
  const list = type === 'urlEncoded' ? currentReq.urlEncodedData : currentReq.formData
  onParamInput(list, idx)
}

function handleBodyParamRemove(type, idx) {
  const list = type === 'urlEncoded' ? currentReq.urlEncodedData : currentReq.formData
  removeTableRow(list, idx)
}

function handleBodyParamAdd(type) {
  const list = type === 'urlEncoded' ? currentReq.urlEncodedData : currentReq.formData
  addTableRow(list)
}

// 4. 接口树与目录管理
const treeStore = useApiTree({
  activeProject,
  currentReq,
  saveToStorage,
  showToast,
  showConfirm,
  ensureTrailingEmptyRows,
  cleanTrailingRows,
})
const {
  activeApiId,
  sidebarTab,
  treeSearchKey,
  filteredTree,
  projectFoldersList,
  showRenameModal,
  renameNewName,
  showNewFolderModal,
  newFolderName,
  showSaveAsModal,
  saveAsName,
  saveAsFolderId,
  toggleFolder,
  syncCurrentReqToNode,
  selectApiNode,
  addNewApi,
  addNewFolder,
  confirmAddNewFolder,
  openRenameModal,
  confirmRename,
  duplicateApi,
  deleteNode,
  handleSave,
  openSaveAsModal,
  confirmSaveAs,
  loadFirstApiNode,
  findNodeById,
} = treeStore

// 5. cURL 导入与导出
const curlStore = useCurlConverter({
  currentReq,
  buildEffectiveRequestData,
  ensureTrailingEmptyRows,
  showToast,
  copyText: (txt) => {
    copy(txt)
    showToast('已复制 cURL 命令行', 'success')
  },
})
const {
  showCurlModal,
  curlInputText,
  curlExportText,
  curlTab,
  openCurlModal,
  parseAndImportCurl,
} = curlStore

// 6. 请求发送执行与时序响应
const executorStore = useRequestExecutor({
  currentReq,
  activeProject,
  runner,
  run,
  reset,
  buildEffectiveRequestData,
  saveToStorage,
  showToast,
  copy,
  ensureTrailingEmptyRows,
})
const {
  responseResult,
  responseTab,
  responseBodyView,
  copySuccessMsg,
  currentProjectHistory,
  prettyFormattedBody,
  isImageResponse,
  sendRequest,
  cancelRequest,
  loadHistoryItem,
  clearHistory,
  copyText,
  downloadResponseBody,
  formatBytes,
  getStatusBadgeClass,
} = executorStore

// 新建项目弹窗状态
const showNewProjectModal = ref(false)
const newProjectName = ref('')
const newProjectDesc = ref('')

function openNewProjectModal() {
  newProjectName.value = ''
  newProjectDesc.value = ''
  showNewProjectModal.value = true
}

function handleCreateProject() {
  projectStore.createNewProject(newProjectName.value, newProjectDesc.value, syncCurrentReqToNode, loadFirstApiNode)
  showNewProjectModal.value = false
}

// 请求区与响应区上下分栏高度持久化（默认 240px）
const REQ_PANEL_HEIGHT_KEY = 'toolbox_http_req_panel_height'
const DEFAULT_REQ_PANEL_HEIGHT = 240
const mainWorkspaceRef = ref(null)
const reqPanelHeight = ref(loadInitialReqPanelHeight())
const isResizingVertical = ref(false)

/**
 * 读取持久化的请求配置区高度，异常或越界时回退默认值
 */
function loadInitialReqPanelHeight() {
  try {
    const saved = Number(localStorage.getItem(REQ_PANEL_HEIGHT_KEY))
    if (Number.isFinite(saved) && saved >= 150 && saved <= 900) {
      return saved
    }
  } catch {
    // 忽略本地存储读取异常
  }
  return DEFAULT_REQ_PANEL_HEIGHT
}

const reqPanelStyle = computed(() => ({
  height: `${reqPanelHeight.value}px`,
}))

/**
 * 拖拽调整请求配置区与响应区的上下高度比例
 */
function startVerticalResize(e) {
  if (e.button !== 0) return
  e.preventDefault()
  const startY = e.clientY
  const startHeight = reqPanelHeight.value
  const containerHeight = mainWorkspaceRef.value?.clientHeight || 700
  // 为顶部工具栏/URL栏和底部响应区预留最小可用高度，防止面板被拖出可视区域
  const maxHeight = Math.max(200, containerHeight - 240)

  isResizingVertical.value = true
  document.body.style.userSelect = 'none'
  document.body.style.cursor = 'row-resize'

  const onMouseMove = (moveEvt) => {
    const deltaY = moveEvt.clientY - startY
    const nextHeight = Math.min(maxHeight, Math.max(150, startHeight + deltaY))
    reqPanelHeight.value = Math.round(nextHeight)
  }

  const onMouseUp = () => {
    isResizingVertical.value = false
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', onMouseUp)
    try {
      localStorage.setItem(REQ_PANEL_HEIGHT_KEY, String(reqPanelHeight.value))
    } catch {
      // 忽略本地存储写入异常
    }
  }

  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', onMouseUp)
}

/**
 * 双击分隔条恢复请求区默认高度
 */
function resetVerticalResize() {
  reqPanelHeight.value = DEFAULT_REQ_PANEL_HEIGHT
  try {
    localStorage.setItem(REQ_PANEL_HEIGHT_KEY, String(DEFAULT_REQ_PANEL_HEIGHT))
  } catch {
    // 忽略本地存储写入异常
  }
}

// 全局快捷键与生命周期绑定
function handleGlobalKeydown(e) {
  if (!isToolActive.value) return
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    e.preventDefault()
    handleSave()
  } else if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    sendRequest()
  } else if (e.key === 'Escape' && runner.running) {
    e.preventDefault()
    cancelRequest()
  }
}

onMounted(() => {
  projectStore.loadFromStorage(findNodeById, selectApiNode, loadFirstApiNode)
  window.addEventListener('keydown', handleGlobalKeydown)
  window.addEventListener('beforeunload', syncCurrentReqToNode)
})

onUnmounted(() => {
  syncCurrentReqToNode()
  window.removeEventListener('keydown', handleGlobalKeydown)
  window.removeEventListener('beforeunload', syncCurrentReqToNode)
})

function handleBack() {
  if (currentView.value === 'workspace') {
    projectStore.returnToHub(syncCurrentReqToNode)
  } else {
    emit('back')
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    @back="handleBack"
    @open-doc="emit('open-doc', $event)"
  >
    <div :class="['apifox-container', `theme-${theme}`]">
      <!-- 视图 1：项目图签工作台 (Project Hub) -->
      <ProjectHub
        v-if="currentView === 'hub'"
        v-model:project-search-key="projectSearchKey"
        :filtered-projects="filteredProjects"
        :get-project-active-env-name="getProjectActiveEnvName"
        :get-project-active-base-url="getProjectActiveBaseUrl"
        :get-project-stats="getProjectStats"
        @open-new-project-modal="openNewProjectModal"
        @import-project-json="projectStore.importProjectJson($event, syncCurrentReqToNode, loadFirstApiNode)"
        @enter-project="projectStore.enterProject($event, syncCurrentReqToNode, loadFirstApiNode)"
        @export-project-json="projectStore.exportProjectJson($event)"
        @delete-project="projectStore.deleteProject($event)"
      />

      <!-- 视图 2：项目工作区 (Workspace) -->
      <section v-else class="project-workspace-view">
        <!-- 项目顶栏：返回中心与 Base URL 环境切换 -->
        <WorkspaceHeader
          :active-project="activeProject"
          :active-env="activeEnv"
          :clean-trailing-rows="cleanTrailingRows"
          @return-to-hub="projectStore.returnToHub(syncCurrentReqToNode)"
          @open-env-modal="openEnvModal"
          @change-env="activeProject.activeEnvId = $event; saveToStorage()"
        />

        <!-- 双栏工作区：左侧边栏 + 右侧主面板 -->
        <div class="workspace-body-flex">
          <aside class="apifox-sidebar">
            <div class="sidebar-nav-tabs">
              <button
                :class="['s-nav-btn', { active: sidebarTab === 'tree' }]"
                type="button"
                @click="sidebarTab = 'tree'"
              >
                接口目录
              </button>
              <button
                :class="['s-nav-btn', { active: sidebarTab === 'history' }]"
                type="button"
                @click="sidebarTab = 'history'"
              >
                历史 ({{ currentProjectHistory.length }})
              </button>
            </div>

            <!-- Tab 1: 树状目录结构 -->
            <SidebarTree
              v-if="sidebarTab === 'tree'"
              v-model:tree-search-key="treeSearchKey"
              :filtered-tree="filteredTree"
              :active-api-id="activeApiId"
              @add-new-api="addNewApi"
              @add-new-folder="addNewFolder"
              @toggle-folder="toggleFolder"
              @select-api-node="selectApiNode"
              @duplicate-api="duplicateApi"
              @open-rename-modal="openRenameModal"
              @delete-node="deleteNode"
            />

            <!-- Tab 2: 历史记录 -->
            <SidebarHistory
              v-else
              :current-project-history="currentProjectHistory"
              :get-status-badge-class="getStatusBadgeClass"
              @load-history-item="loadHistoryItem"
              @clear-history="clearHistory"
            />
          </aside>

          <!-- 右侧主工作区 -->
          <main ref="mainWorkspaceRef" class="apifox-main">
            <!-- URL 顶部操作与地址栏 -->
            <UrlBar
              :current-req="currentReq"
              :active-env="activeEnv"
              :resolved-full-u-r-l="resolvedFullURL"
              :is-relative-url="isRelativeUrl"
              :runner="runner"
              @handle-save="handleSave"
              @open-save-as-modal="openSaveAsModal"
              @open-curl-modal="openCurlModal"
              @send-request="sendRequest"
              @cancel-request="cancelRequest"
              @open-env-modal="showEnvModal = true"
            />

            <!-- 请求参数配置 Tabs -->
            <RequestConfigPanel
              v-model:active-req-tab="activeReqTab"
              :style="reqPanelStyle"
              :current-req="currentReq"
              :active-env="activeEnv"
              :active-project="activeProject"
              :format-error-msg="formatErrorMsg"
              :clean-trailing-rows="cleanTrailingRows"
              @on-param-input="onParamInput"
              @remove-table-row="removeTableRow"
              @add-table-row="addTableRow"
              @open-env-modal="({ envId, tab }) => { openEnvModal(envId); envModalTab = tab }"
              @prettify-json-body="prettifyJsonBody"
              @body-param-input="handleBodyParamInput"
              @body-param-remove="handleBodyParamRemove"
              @body-param-add="handleBodyParamAdd"
            />

            <!-- 上下分栏拖拽调节条 -->
            <div
              :class="['vertical-pane-resizer', { active: isResizingVertical }]"
              title="拖拽调整请求区 / 响应区高度（双击恢复默认）"
              @mousedown="startVerticalResize"
              @dblclick="resetVerticalResize"
            >
              <span class="resizer-grip" />
            </div>

            <!-- 下半部分：响应区域 -->
            <ResponseViewer
              v-model:response-tab="responseTab"
              v-model:response-body-view="responseBodyView"
              :response-result="responseResult"
              :runner="runner"
              :target-url="resolvedFullURL || currentReq.url"
              :copy-success-msg="copySuccessMsg"
              :pretty-formatted-body="prettyFormattedBody"
              :is-image-response="isImageResponse"
              :get-status-badge-class="getStatusBadgeClass"
              :format-bytes="formatBytes"
              @cancel-request="cancelRequest"
              @copy-text="copyText"
              @download-response-body="downloadResponseBody"
            />
          </main>
        </div>
      </section>

      <!-- 弹窗组件群集中挂载 -->
      <HttpClientModals
        :show-env-modal="showEnvModal"
        :active-project="activeProject"
        :selected-modal-env-id="selectedModalEnvId"
        :selected-modal-env="selectedModalEnv"
        :env-modal-tab="envModalTab"
        :clean-trailing-rows="cleanTrailingRows"
        :show-curl-modal="showCurlModal"
        :curl-tab="curlTab"
        :curl-input-text="curlInputText"
        :curl-export-text="curlExportText"
        :show-save-as-modal="showSaveAsModal"
        :save-as-name="saveAsName"
        :save-as-folder-id="saveAsFolderId"
        :project-folders-list="projectFoldersList"
        :show-rename-modal="showRenameModal"
        :rename-new-name="renameNewName"
        :show-new-folder-modal="showNewFolderModal"
        :new-folder-name="newFolderName"
        :show-new-project-modal="showNewProjectModal"
        :new-project-name="newProjectName"
        :new-project-desc="newProjectDesc"
        :confirm-modal="confirmModal"
        @close-env-modal="showEnvModal = false"
        @select-modal-env="selectedModalEnvId = $event; ensureEnvTrailingRows(selectedModalEnv)"
        @add-env="addEnvironment"
        @remove-env="removeEnvironment"
        @apply-env="activeProject.activeEnvId = $event; saveToStorage()"
        @update:env-modal-tab="envModalTab = $event"
        @env-param-input="onParamInput"
        @remove-env-row="removeEnvRow"
        @save-env="saveToStorage"
        @close-curl-modal="showCurlModal = false"
        @update:curl-tab="curlTab = $event"
        @update:curl-input-text="curlInputText = $event"
        @parse-and-import-curl="parseAndImportCurl"
        @copy-text="copyText"
        @close-save-as-modal="showSaveAsModal = false"
        @update:save-as-name="saveAsName = $event"
        @update:save-as-folder-id="saveAsFolderId = $event"
        @confirm-save-as="confirmSaveAs"
        @close-rename-modal="showRenameModal = false"
        @update:rename-new-name="renameNewName = $event"
        @confirm-rename="confirmRename"
        @close-new-folder-modal="showNewFolderModal = false"
        @update:new-folder-name="newFolderName = $event"
        @confirm-add-new-folder="confirmAddNewFolder"
        @close-new-project-modal="showNewProjectModal = false"
        @update:new-project-name="newProjectName = $event"
        @update:new-project-desc="newProjectDesc = $event"
        @confirm-new-project="handleCreateProject"
        @close-confirm-modal="confirmModal.visible = false"
        @confirm-ok="handleConfirmOk"
      />
    </div>
  </ToolLayout>
</template>
