<script setup>
import { onMounted, onUnmounted, reactive, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { useToast } from '@/composables/useToast.js'
import { useToolRunner } from '@/composables/useToolRunner.js'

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
import SidebarHistory from './components/sidebar/SidebarHistory.vue'
import SidebarTree from './components/sidebar/SidebarTree.vue'

import TabAuth from './components/editor/TabAuth.vue'
import TabBody from './components/editor/TabBody.vue'
import TabHeaders from './components/editor/TabHeaders.vue'
import TabParams from './components/editor/TabParams.vue'
import TabSettings from './components/editor/TabSettings.vue'
import UrlBar from './components/editor/UrlBar.vue'

import ResponseBar from './components/response/ResponseBar.vue'
import ResponseBody from './components/response/ResponseBody.vue'
import ResponseCookies from './components/response/ResponseCookies.vue'
import ResponseHeaders from './components/response/ResponseHeaders.vue'
import ResponseTiming from './components/response/ResponseTiming.vue'

// 模态弹窗
import ConfirmModal from './components/modals/ConfirmModal.vue'
import CurlModal from './components/modals/CurlModal.vue'
import EnvironmentModal from './components/modals/EnvironmentModal.vue'
import NewFolderModal from './components/modals/NewFolderModal.vue'
import NewProjectModal from './components/modals/NewProjectModal.vue'
import NodeRenameModal from './components/modals/NodeRenameModal.vue'
import SaveAsModal from './components/modals/SaveAsModal.vue'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

defineEmits(['back', 'open-doc'])

const { copy } = useClipboard()
const { showToast } = useToast()
const { theme } = usePreferences()
const { state: runner, run } = useToolRunner('http-client')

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

// 全局快捷键与生命周期绑定
function handleGlobalKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    e.preventDefault()
    handleSave()
  } else if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    sendRequest()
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
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.running ? '请求发送中...' : '就绪'"
    :status-level="runner.running ? 'running' : 'idle'"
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
        <header class="workspace-header">
          <div class="ws-header-left">
            <button class="back-hub-btn" title="返回项目图签中心" @click="projectStore.returnToHub(syncCurrentReqToNode)">
              <svg class="btn-svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="19" y1="12" x2="5" y2="12"></line>
                <polyline points="12 19 5 12 12 5"></polyline>
              </svg>
              <span>项目列表</span>
            </button>
            <span class="ws-divider">/</span>
            <div class="ws-project-title">
              <svg class="ws-icon-svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path>
              </svg>
              <span class="ws-name">{{ activeProject ? activeProject.name : '项目' }}</span>
            </div>
          </div>

          <div class="ws-header-right">
            <div class="top-env-widget">
              <div
                class="env-status-badge"
                title="点击配置项目环境与全局参数 (Base URL / Headers / Params / 变量)"
                @click="openEnvModal(activeProject?.activeEnvId)"
              >
                <span class="env-bulb">●</span>
                <span class="env-title">{{ activeEnv ? activeEnv.name : '无环境' }}</span>
                <span class="env-url-tag font-mono" :title="activeEnv?.baseUrl">
                  {{ activeEnv?.baseUrl || '未设置 Base URL' }}
                </span>
                <span
                  v-if="activeEnv && (cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length || cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length)"
                  class="env-params-count-pill"
                  title="当前环境已配置生效的全局 Header 与 Params"
                >
                  {{ cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length + cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length }} 个全局参数
                </span>
              </div>

              <select
                :value="activeProject?.activeEnvId"
                class="env-quick-dropdown"
                title="快速切换前置环境"
                @change="activeProject.activeEnvId = $event.target.value; saveToStorage()"
              >
                <option v-for="env in activeProject?.environments" :key="env.id" :value="env.id">
                  {{ env.name }} ({{ env.baseUrl }})
                </option>
              </select>

              <button class="env-settings-btn" title="全局 Base URL 与环境全局参数设置" @click="openEnvModal(activeProject?.activeEnvId)">
                <svg class="btn-svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="12" cy="12" r="3"></circle>
                  <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
                </svg>
                <span>全局参数 / Base URL</span>
              </button>
            </div>
          </div>
        </header>

        <!-- 双栏工作区：左侧边栏 + 右侧主面板 -->
        <div class="workspace-body-flex">
          <aside class="apifox-sidebar">
            <div class="sidebar-nav-tabs">
              <button
                :class="['s-nav-btn', { active: sidebarTab === 'tree' }]"
                @click="sidebarTab = 'tree'"
              >
                接口目录
              </button>
              <button
                :class="['s-nav-btn', { active: sidebarTab === 'history' }]"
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
          <main class="apifox-main">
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
              @open-env-modal="showEnvModal = true"
            />

            <!-- 请求参数配置 Tabs -->
            <div class="request-tabs-box">
              <div class="req-tabs-header">
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'params' }]"
                  @click="activeReqTab = 'params'"
                >
                  Params (Query)
                  <span v-if="cleanTrailingRows(currentReq.queryParams).length > 0" class="tab-count-badge">
                    {{ cleanTrailingRows(currentReq.queryParams).length }}
                  </span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'body' }]"
                  @click="activeReqTab = 'body'"
                >
                  Body
                  <span v-if="currentReq.bodyType !== 'none'" class="tab-dot-badge">●</span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'headers' }]"
                  @click="activeReqTab = 'headers'"
                >
                  Headers
                  <span v-if="cleanTrailingRows(currentReq.headers).length > 0" class="tab-count-badge">
                    {{ cleanTrailingRows(currentReq.headers).length }}
                  </span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'auth' }]"
                  @click="activeReqTab = 'auth'"
                >
                  Auth
                  <span v-if="currentReq.authType !== 'none'" class="tab-dot-badge">●</span>
                </button>
                <button
                  :class="['req-tab-btn', { active: activeReqTab === 'settings' }]"
                  @click="activeReqTab = 'settings'"
                >
                  Settings
                </button>
              </div>

              <!-- 请求选项卡内容区 -->
              <div class="req-tab-body">
                <TabParams
                  v-if="activeReqTab === 'params'"
                  :query-params="currentReq.queryParams"
                  :active-env="activeEnv"
                  :clean-trailing-rows="cleanTrailingRows"
                  @on-param-input="onParamInput(currentReq.queryParams, $event)"
                  @remove-table-row="removeTableRow(currentReq.queryParams, $event)"
                  @add-table-row="addTableRow(currentReq.queryParams)"
                  @open-env-modal="openEnvModal(activeProject?.activeEnvId); envModalTab = 'params'"
                />
                <TabBody
                  v-else-if="activeReqTab === 'body'"
                  :current-req="currentReq"
                  :format-error-msg="formatErrorMsg"
                  @prettify-json-body="prettifyJsonBody"
                  @on-param-input="handleBodyParamInput"
                  @remove-table-row="handleBodyParamRemove"
                  @add-table-row="handleBodyParamAdd"
                />
                <TabHeaders
                  v-else-if="activeReqTab === 'headers'"
                  :headers="currentReq.headers"
                  :active-env="activeEnv"
                  :clean-trailing-rows="cleanTrailingRows"
                  @on-param-input="onParamInput(currentReq.headers, $event)"
                  @remove-table-row="removeTableRow(currentReq.headers, $event)"
                  @add-table-row="addTableRow(currentReq.headers)"
                  @open-env-modal="openEnvModal(activeProject?.activeEnvId); envModalTab = 'headers'"
                />
                <TabAuth
                  v-else-if="activeReqTab === 'auth'"
                  :current-req="currentReq"
                />
                <TabSettings
                  v-else-if="activeReqTab === 'settings'"
                  :current-req="currentReq"
                />
              </div>
            </div>

            <!-- 下半部分：响应区域 -->
            <section class="response-container">
              <ResponseBar
                :response-result="responseResult"
                :copy-success-msg="copySuccessMsg"
                :get-status-badge-class="getStatusBadgeClass"
                :format-bytes="formatBytes"
                @copy-text="copyText"
                @download-response-body="downloadResponseBody"
              />

              <!-- 响应选项卡 (Body / Headers / Cookies / Timeline) -->
              <div v-if="responseResult" class="response-tabs-header">
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'body' }]"
                  @click="responseTab = 'body'"
                >
                  Body
                </button>
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'headers' }]"
                  @click="responseTab = 'headers'"
                >
                  Headers ({{ Object.keys(responseResult.headers || {}).length }})
                </button>
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'cookies' }]"
                  @click="responseTab = 'cookies'"
                >
                  Cookies ({{ responseResult.cookies?.length || 0 }})
                </button>
                <button
                  :class="['resp-tab-btn', { active: responseTab === 'timeline' }]"
                  @click="responseTab = 'timeline'"
                >
                  耗时时序 (Timeline)
                </button>
              </div>

              <!-- 响应内容展示 -->
              <div class="response-body-wrapper">
                <div v-if="!responseResult" class="response-empty-placeholder">
                  <div class="empty-icon-wrap">
                    <svg class="empty-icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                      <line x1="22" y1="2" x2="11" y2="13"></line>
                      <polygon points="22 2 15 22 11 13 2 9 22 2"></polygon>
                    </svg>
                  </div>
                  <p>在上方输入 URL 并点击「发送」开始调试接口</p>
                  <span class="shortcut-tip">快捷键: 回车 Enter 或 Ctrl + Enter 快速发送</span>
                </div>

                <div v-else-if="!responseResult.success" class="response-error-card">
                  <div class="err-icon-wrap">
                    <svg class="err-icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path>
                      <line x1="12" y1="9" x2="12" y2="13"></line>
                      <line x1="12" y1="17" x2="12.01" y2="17"></line>
                    </svg>
                  </div>
                  <div class="err-text">
                    <h4>请求失败</h4>
                    <p>{{ responseResult.errorMessage }}</p>
                  </div>
                </div>

                <!-- 1. Body 视图 -->
                <ResponseBody
                  v-else-if="responseTab === 'body'"
                  v-model:response-body-view="responseBodyView"
                  :response-result="responseResult"
                  :is-image-response="isImageResponse"
                  :pretty-formatted-body="prettyFormattedBody"
                />

                <!-- 2. Headers 视图 -->
                <ResponseHeaders
                  v-else-if="responseTab === 'headers'"
                  :headers="responseResult.headers || {}"
                />

                <!-- 3. Cookies 视图 -->
                <ResponseCookies
                  v-else-if="responseTab === 'cookies'"
                  :cookies="responseResult.cookies"
                />

                <!-- 4. Timeline 视图 -->
                <ResponseTiming
                  v-else-if="responseTab === 'timeline'"
                  :timing="responseResult.timing"
                />
              </div>
            </section>
          </main>
        </div>
      </section>

      <!-- 弹窗组件群 -->
      <EnvironmentModal
        :visible="showEnvModal"
        :active-project="activeProject"
        :selected-modal-env-id="selectedModalEnvId"
        :selected-modal-env="selectedModalEnv"
        :env-modal-tab="envModalTab"
        :clean-trailing-rows="cleanTrailingRows"
        @close="showEnvModal = false"
        @select-env="selectedModalEnvId = $event; envStore.ensureEnvTrailingRows(selectedModalEnv)"
        @add-env="addEnvironment"
        @remove-env="removeEnvironment"
        @apply-env="activeProject.activeEnvId = $event; saveToStorage()"
        @update:env-modal-tab="envModalTab = $event"
        @param-input="onParamInput"
        @remove-env-row="removeEnvRow"
        @save="saveToStorage"
      />

      <CurlModal
        :visible="showCurlModal"
        :curl-tab="curlTab"
        :curl-input-text="curlInputText"
        :curl-export-text="curlExportText"
        @close="showCurlModal = false"
        @update:curl-tab="curlTab = $event"
        @update:curl-input-text="curlInputText = $event"
        @parse-and-import-curl="parseAndImportCurl"
        @copy-text="copyText"
      />

      <SaveAsModal
        :visible="showSaveAsModal"
        :save-as-name="saveAsName"
        :save-as-folder-id="saveAsFolderId"
        :project-folders-list="projectFoldersList"
        @close="showSaveAsModal = false"
        @update:save-as-name="saveAsName = $event"
        @update:save-as-folder-id="saveAsFolderId = $event"
        @confirm="confirmSaveAs"
      />

      <NodeRenameModal
        :visible="showRenameModal"
        :rename-new-name="renameNewName"
        @close="showRenameModal = false"
        @update:rename-new-name="renameNewName = $event"
        @confirm="confirmRename"
      />

      <NewFolderModal
        :visible="showNewFolderModal"
        :new-folder-name="newFolderName"
        @close="showNewFolderModal = false"
        @update:new-folder-name="newFolderName = $event"
        @confirm="confirmAddNewFolder"
      />

      <NewProjectModal
        :visible="showNewProjectModal"
        :new-project-name="newProjectName"
        :new-project-desc="newProjectDesc"
        @close="showNewProjectModal = false"
        @update:new-project-name="newProjectName = $event"
        @update:new-project-desc="newProjectDesc = $event"
        @confirm="handleCreateProject"
      />

      <ConfirmModal
        :visible="confirmModal.visible"
        :title="confirmModal.title"
        :message="confirmModal.message"
        :confirm-text="confirmModal.confirmText"
        :type="confirmModal.type"
        @close="confirmModal.visible = false"
        @confirm="handleConfirmOk"
      />
    </div>
  </ToolLayout>
</template>
