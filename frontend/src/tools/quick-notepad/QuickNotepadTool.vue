<script setup>
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run } = useToolRunner('quick-notepad')
const { copied, copy } = useClipboard()

const state = reactive({
  loading: false,
  error: '',
  activeId: '',
  nodes: [], // 所有节点列表
  searchQuery: '',

  // 重命名模态框
  renameModal: {
    visible: false,
    nodeId: '',
    name: '',
    error: '',
  },

  // 新建文件/目录模态框 (先命名再真正创建)
  createModal: {
    visible: false,
    type: 'file',
    parentId: '',
    name: '',
    error: '',
  },

  // 移动文件夹模态框
  moveModal: {
    visible: false,
    nodeId: '',
    targetParentId: '',
  },

  // 删除确认模态框
  deleteModal: {
    visible: false,
    nodeId: '',
    message: '',
  },

  // 右键上下文菜单
  contextMenu: {
    visible: false,
    x: 0,
    y: 0,
    node: null,
  },
})

const editorTextarea = ref(null)
const lineNumbersEl = ref(null)

// 选中的文件节点
const activeFile = computed(() => {
  return state.nodes.find((n) => n.id === state.activeId && n.type === 'file') || null
})

// 计算当前编辑器的行数列表
// 获取节点的界面显示名称 (如果是文件，隐藏其后缀名如 .txt / .md 等)
function getNodeDisplayName(node) {
  if (!node) return ''
  if (typeof node === 'string') {
    return node.replace(/\.[^/.]+$/, '')
  }
  if (node.type === 'file') {
    return (node.name || '').replace(/\.[^/.]+$/, '')
  }
  return node.name || ''
}

const lineCount = computed(() => {
  if (!activeFile.value) return 1
  const text = activeFile.value.content || ''
  return text ? text.split('\n').length : 1
})

// 计算面包屑路径 (隐藏拓展名)
const breadcrumbPath = computed(() => {
  if (!activeFile.value) return []
  const path = [getNodeDisplayName(activeFile.value)]
  let cur = activeFile.value
  while (cur && cur.parentId) {
    const parent = state.nodes.find((n) => n.id === cur.parentId)
    if (parent) {
      path.unshift(getNodeDisplayName(parent))
      cur = parent
    } else {
      break
    }
  }
  return path
})

// 加载数据
onMounted(() => {
  loadData()
  window.addEventListener('click', closeContextMenu)
})

onUnmounted(() => {
  window.removeEventListener('click', closeContextMenu)
})

async function loadData() {
  state.loading = true
  const res = await run({ action: 'load' }, '已读取笔记本')
  state.loading = false
  if (res && res.nodes) {
    state.nodes = res.nodes
    state.activeId = res.activeId || ''
  }
}

// 防抖自动保存
let saveTimer = null
function triggerSave() {
  if (activeFile.value) {
    activeFile.value.updatedAt = new Date().toLocaleString('zh-CN', { hour12: false })
  }
  clearTimeout(saveTimer)
  saveTimer = setTimeout(() => {
    saveData()
  }, 400)
}

async function saveData() {
  await run({
    action: 'save-all',
    activeId: state.activeId,
    nodes: state.nodes,
  })
}

// 在资源管理器中定位并打开存储文件/目录
async function openStorageFolder() {
  const nodeId = state.contextMenu.node ? state.contextMenu.node.id : (activeFile.value ? activeFile.value.id : '')
  await run({ action: 'open-folder', id: nodeId }, '已打开本地存储文件夹')
}

// 编辑器滚动同步行号
function syncScroll() {
  if (editorTextarea.value && lineNumbersEl.value) {
    lineNumbersEl.value.scrollTop = editorTextarea.value.scrollTop
  }
}

// 展开/收起文件夹
function toggleFolder(node) {
  if (node.type === 'folder') {
    node.expanded = !node.expanded
    triggerSave()
  }
}

// 选择笔记文件
function selectFile(node) {
  if (node.type === 'file') {
    state.activeId = node.id
    triggerSave()
  }
}

function parseTime(str) {
  if (!str) return 0
  const t = new Date(String(str).replace(/-/g, '/')).getTime()
  return isNaN(t) ? 0 : t
}

// 递归获取子节点，按创建时间倒序排列（最新在前），置顶「随手笔记」
function getChildren(parentId) {
  const list = state.nodes.filter((n) => {
    if (state.searchQuery.trim()) {
      const displayName = getNodeDisplayName(n).toLowerCase()
      const rawName = n.name.toLowerCase()
      const query = state.searchQuery.trim().toLowerCase()
      return displayName.includes(query) || rawName.includes(query)
    }
    return n.parentId === parentId
  })

  return list.sort((a, b) => {
    const aIsNote = a.name.includes('随手笔记')
    const bIsNote = b.name.includes('随手笔记')
    if (aIsNote && !bIsNote) return -1
    if (!aIsNote && bIsNote) return 1

    const timeA = parseTime(a.createdAt || a.updatedAt)
    const timeB = parseTime(b.createdAt || b.updatedAt)
    if (timeA !== timeB) {
      return timeB - timeA // 倒序：创建时间最新的排在前面
    }

    if (a.type !== b.type) {
      return a.type === 'file' ? -1 : 1
    }
    return getNodeDisplayName(a).localeCompare(getNodeDisplayName(b), 'zh-CN')
  })
}

// 打开新建模态框（先命名，确认后再真正创建）
function openCreateModal(type = 'file', parentId = '') {
  state.createModal.type = type
  state.createModal.parentId = parentId
  state.createModal.name = type === 'folder' ? '新建目录' : '新建笔记'
  state.createModal.error = ''
  state.createModal.visible = true
}

// 确认新建节点并同步保存至磁盘
async function confirmCreate() {
  const nameInput = state.createModal.name.trim()
  if (!nameInput) {
    state.createModal.error = '名称不能为空'
    return
  }

  const type = state.createModal.type
  const parentId = state.createModal.parentId

  let finalName = nameInput
  if (type === 'file' && !/\.[^/.]+$/.test(finalName)) {
    finalName = finalName + '.txt'
  }

  const invalidPattern = /[\\/:*?"<>|]/
  if (invalidPattern.test(finalName)) {
    state.createModal.error = '名称包含非法字符: \\ / : * ? " < > |'
    return
  }

  // 重名校验
  const duplicate = state.nodes.find(
    (n) => n.parentId === parentId && n.name.toLowerCase() === finalName.toLowerCase()
  )
  if (duplicate) {
    state.createModal.error = `该位置已存在同名的${type === 'folder' ? '目录' : '文件'}`
    return
  }

  const newId = (type === 'folder' ? 'folder-' : 'file-') + Date.now()
  const now = new Date().toLocaleString('zh-CN', { hour12: false })
  const newNode = {
    id: newId,
    parentId: parentId,
    type: type,
    name: finalName,
    content: '',
    expanded: true,
    createdAt: now,
    updatedAt: now,
  }

  if (parentId) {
    const parent = state.nodes.find((n) => n.id === parentId)
    if (parent) parent.expanded = true
  }

  const candidateNodes = [...state.nodes, newNode]
  const targetActive = type === 'file' ? newId : state.activeId

  try {
    const res = await run({
      action: 'save-all',
      activeId: targetActive,
      nodes: candidateNodes,
    })

    if (res && res.nodes) {
      state.nodes = res.nodes
      state.activeId = res.activeId || targetActive
      state.createModal.visible = false
      state.createModal.error = ''
    } else {
      state.createModal.error = '创建失败，磁盘写入未成功'
    }
  } catch (err) {
    state.createModal.error = `创建失败: ${err.message || err}`
  }
}

// 重命名节点模态框
function openRenameModal(nodeId, defaultName = '') {
  const node = state.nodes.find((n) => n.id === nodeId)
  if (!node) return
  state.renameModal.nodeId = nodeId
  state.renameModal.name = defaultName || getNodeDisplayName(node)
  state.renameModal.error = ''
  state.renameModal.visible = true
}

async function saveRename() {
  const node = state.nodes.find((n) => n.id === state.renameModal.nodeId)
  if (!node) return

  const inputName = state.renameModal.name.trim()
  if (!inputName) {
    state.renameModal.error = '名称不能为空'
    return
  }

  let finalName = inputName
  if (node.type === 'file') {
    const extMatch = (node.name || '').match(/\.[^/.]+$/)
    const ext = extMatch ? extMatch[0] : '.txt'
    if (!/\.[^/.]+$/.test(finalName)) {
      finalName = finalName + ext
    }
  }

  const invalidPattern = /[\\/:*?"<>|]/
  if (invalidPattern.test(finalName)) {
    state.renameModal.error = '名称包含非法字符: \\ / : * ? " < > |'
    return
  }

  const duplicate = state.nodes.find(
    (n) => n.id !== node.id && n.parentId === node.parentId && n.name.toLowerCase() === finalName.toLowerCase()
  )
  if (duplicate) {
    state.renameModal.error = `该位置已存在同名的${node.type === 'folder' ? '目录' : '文件'}`
    return
  }

  const oldName = node.name
  node.name = finalName

  try {
    const res = await run({
      action: 'save-all',
      activeId: state.activeId,
      nodes: state.nodes,
    })

    if (res && res.nodes) {
      state.nodes = res.nodes
      state.activeId = res.activeId || state.activeId
      state.renameModal.visible = false
      state.renameModal.error = ''
    } else {
      node.name = oldName
      state.renameModal.error = '重命名保存失败'
    }
  } catch (err) {
    node.name = oldName
    state.renameModal.error = `重命名失败: ${err.message || err}`
  }
}

// 打开删除确认模态框
function openDeleteModal(nodeId) {
  const node = state.nodes.find((n) => n.id === nodeId)
  if (!node) return

  const isFolder = node.type === 'folder'
  const children = state.nodes.filter((n) => n.parentId === nodeId)
  const displayName = getNodeDisplayName(node)

  state.deleteModal.nodeId = nodeId
  if (isFolder && children.length > 0) {
    state.deleteModal.message = `目录「${displayName}」包含 ${children.length} 个子项，确定删除该目录及其所有内容吗？`
  } else {
    state.deleteModal.message = `确定删除「${displayName}」吗？删除后文件不可恢复。`
  }
  state.deleteModal.visible = true
}

// 执行真实删除
function confirmDelete() {
  const nodeId = state.deleteModal.nodeId
  state.deleteModal.visible = false
  if (!nodeId) return

  const node = state.nodes.find((n) => n.id === nodeId)
  if (!node) return

  const isFolder = node.type === 'folder'
  const idsToDelete = new Set([nodeId])

  function collectChildren(pId) {
    state.nodes.filter((n) => n.parentId === pId).forEach((child) => {
      idsToDelete.add(child.id)
      if (child.type === 'folder') collectChildren(child.id)
    })
  }
  if (isFolder) collectChildren(nodeId)

  state.nodes = state.nodes.filter((n) => !idsToDelete.has(n.id))
  if (idsToDelete.has(state.activeId)) {
    const remainingFile = state.nodes.find((n) => n.type === 'file')
    state.activeId = remainingFile ? remainingFile.id : ''
  }
  triggerSave()
}

// 复制副本
function duplicateNode(nodeId) {
  const node = state.nodes.find((n) => n.id === nodeId)
  if (!node || node.type !== 'file') return

  const newId = 'file-' + Date.now()
  const now = new Date().toLocaleString('zh-CN', { hour12: false })
  const baseName = getNodeDisplayName(node)
  const extMatch = (node.name || '').match(/\.[^/.]+$/)
  const ext = extMatch ? extMatch[0] : '.txt'
  const copyNode = {
    ...node,
    id: newId,
    name: `${baseName}_副本${ext}`,
    createdAt: now,
    updatedAt: now,
  }
  state.nodes.push(copyNode)
  state.activeId = newId
  triggerSave()
}

// 移动节点模态框
function openMoveModal(nodeId) {
  state.moveModal.nodeId = nodeId
  const node = state.nodes.find((n) => n.id === nodeId)
  state.moveModal.targetParentId = node ? node.parentId : ''
  state.moveModal.visible = true
}

function saveMove() {
  const node = state.nodes.find((n) => n.id === state.moveModal.nodeId)
  if (node) {
    node.parentId = state.moveModal.targetParentId
    triggerSave()
  }
  state.moveModal.visible = false
}

// 右键上下文菜单
function onContextMenu(e, node) {
  e.preventDefault()
  e.stopPropagation()
  state.contextMenu.x = e.clientX
  state.contextMenu.y = e.clientY
  state.contextMenu.node = node
  state.contextMenu.visible = true
}

function closeContextMenu() {
  state.contextMenu.visible = false
}

// 快捷操作
function insertTimestamp() {
  if (!activeFile.value) return
  const now = new Date().toLocaleString('zh-CN', { hour12: false })
  activeFile.value.content = (activeFile.value.content || '') + `\n[${now}] `
  triggerSave()
}

function trimContent() {
  if (!activeFile.value) return
  activeFile.value.content = (activeFile.value.content || '').trim()
  triggerSave()
}

function copyContent() {
  if (!activeFile.value) return
  copy(activeFile.value.content || '')
}

function exportFile(ext = 'txt') {
  if (!activeFile.value) return
  const content = activeFile.value.content || ''
  const filename = `${activeFile.value.name}.${ext}`
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

const folderOptions = computed(() => {
  const moveId = state.moveModal.nodeId
  return state.nodes.filter((n) => n.type === 'folder' && n.id !== moveId && n.parentId !== moveId)
})
</script>

<template>
  <ToolLayout
    :elapsed="runner.elapsed"
    :status="runner.statusText"
    :status-level="runner.status"
    :tool="tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <template #toolbar>
      <button type="button" @click="openCreateModal('folder', '')">+ 新建目录</button>
      <button class="ghost" type="button" @click="openCreateModal('file', '')">+ 新建文件</button>
      <button class="ghost" type="button" @click="insertTimestamp">⏱️ 插入时间戳</button>
      <button class="ghost" type="button" @click="copyContent">{{ copied ? '已复制' : '复制全文' }}</button>
    </template>

    <div class="notepad-tree-layout">
      <!-- 左侧目录树 -->
      <aside class="tree-sidebar" @contextmenu.prevent="onContextMenu($event, null)">
        <div class="sidebar-header">
          <input
            v-model="state.searchQuery"
            class="search-input"
            placeholder="🔍 搜索笔记与目录..."
            spellcheck="false"
          />
        </div>

        <div class="tree-body">
          <ul class="tree-node-list">
            <template v-for="node in getChildren('')" :key="node.id">
              <!-- 文件夹节点 -->
              <li v-if="node.type === 'folder'" class="tree-item folder-item">
                <div
                  class="node-label"
                  @click="toggleFolder(node)"
                  @contextmenu="onContextMenu($event, node)"
                >
                  <span class="arrow">{{ node.expanded ? '▼' : '▶' }}</span>
                  <span class="icon">📁</span>
                  <span class="name">{{ getNodeDisplayName(node) }}</span>
                </div>

                <ul v-if="node.expanded" class="tree-node-list sub-list">
                  <template v-for="sub in getChildren(node.id)" :key="sub.id">
                    <li v-if="sub.type === 'folder'" class="tree-item folder-item">
                      <div
                        class="node-label"
                        @click="toggleFolder(sub)"
                        @contextmenu="onContextMenu($event, sub)"
                      >
                        <span class="arrow">{{ sub.expanded ? '▼' : '▶' }}</span>
                        <span class="icon">📁</span>
                        <span class="name">{{ getNodeDisplayName(sub) }}</span>
                      </div>
                      <ul v-if="sub.expanded" class="tree-node-list sub-list">
                        <li
                          v-for="childFile in getChildren(sub.id)"
                          :key="childFile.id"
                          class="tree-item file-item"
                          :class="{ active: childFile.id === state.activeId }"
                          @click="selectFile(childFile)"
                          @contextmenu="onContextMenu($event, childFile)"
                        >
                          <span class="icon">📄</span>
                          <span class="name">{{ getNodeDisplayName(childFile) }}</span>
                        </li>
                      </ul>
                    </li>

                    <li
                      v-else
                      class="tree-item file-item"
                      :class="{ active: sub.id === state.activeId }"
                      @click="selectFile(sub)"
                      @contextmenu="onContextMenu($event, sub)"
                    >
                      <span class="icon">📄</span>
                      <span class="name">{{ getNodeDisplayName(sub) }}</span>
                    </li>
                  </template>
                </ul>
              </li>

              <!-- 根文件节点 -->
              <li
                v-else
                class="tree-item file-item"
                :class="{ active: node.id === state.activeId }"
                @click="selectFile(node)"
                @contextmenu="onContextMenu($event, node)"
              >
                <span class="icon">📄</span>
                <span class="name">{{ getNodeDisplayName(node) }}</span>
              </li>
            </template>
          </ul>
        </div>
      </aside>

      <!-- 右侧代码与笔记编辑器 -->
      <main v-if="activeFile" class="editor-container">
        <!-- 头部面包屑 -->
        <header class="editor-header">
          <div class="breadcrumb">
            <span v-for="(p, i) in breadcrumbPath" :key="i" class="bc-item">
              <span v-if="i > 0" class="bc-sep">/</span>
              {{ p }}
            </span>
          </div>

          <div class="header-actions">
            <button class="ghost" type="button" @click="openRenameModal(activeFile.id)">✏️ 重命名</button>
            <button class="ghost" type="button" @click="exportFile('txt')">导出 .txt</button>
            <button class="ghost" type="button" @click="exportFile('md')">导出 .md</button>
          </div>
        </header>

        <!-- 带行号编辑区 -->
        <div class="editor-workspace">
          <div ref="lineNumbersEl" class="line-numbers">
            <span v-for="n in lineCount" :key="n" class="line-num">{{ n }}</span>
          </div>
          <textarea
            ref="editorTextarea"
            v-model="activeFile.content"
            class="code-textarea"
            placeholder="在此记录代码、命令或临时笔记..."
            spellcheck="false"
            @input="triggerSave"
            @scroll="syncScroll"
          ></textarea>
        </div>

        <!-- 底部信息栏 -->
        <footer class="editor-footer">
          <div class="stats">
            <span class="stat-text">字符数: {{ (activeFile.content || '').length }}</span>
            <span class="sep">|</span>
            <span class="stat-text">总行数: {{ lineCount }}</span>
            <span class="sep">|</span>
            <span class="stat-text">修改时间: {{ activeFile.updatedAt }}</span>
          </div>
          <div class="actions">
            <button class="ghost" type="button" @click="trimContent">修剪空格</button>
            <button class="ghost danger-btn" type="button" @click="openDeleteModal(activeFile.id)">删除文件</button>
          </div>
        </footer>
      </main>

      <main v-else class="editor-empty">
        <p class="empty-tip">请在左侧目录选择或右键新建笔记文件</p>
        <button type="button" @click="openCreateModal('file', '')">+ 新建笔记</button>
      </main>
    </div>

    <!-- 右键上下文菜单 -->
    <div
      v-if="state.contextMenu.visible"
      class="context-menu"
      :style="{ left: state.contextMenu.x + 'px', top: state.contextMenu.y + 'px' }"
    >
      <div
        class="menu-item"
        @click="openCreateModal('file', state.contextMenu.node?.type === 'folder' ? state.contextMenu.node.id : state.contextMenu.node?.parentId || '')"
      >
        📄 新建文件
      </div>
      <div
        class="menu-item"
        @click="openCreateModal('folder', state.contextMenu.node?.type === 'folder' ? state.contextMenu.node.id : state.contextMenu.node?.parentId || '')"
      >
        📁 新建目录
      </div>
      <div class="menu-item" @click="openStorageFolder">📂 打开文件位置</div>
      <template v-if="state.contextMenu.node">
        <div class="menu-divider"></div>
        <div class="menu-item" @click="openRenameModal(state.contextMenu.node.id)">✏️ 重命名</div>
        <div class="menu-item" @click="openMoveModal(state.contextMenu.node.id)">📁 移动到目录...</div>
        <div v-if="state.contextMenu.node.type === 'file'" class="menu-item" @click="duplicateNode(state.contextMenu.node.id)">📋 创建副本</div>
        <div v-if="state.contextMenu.node.type === 'file'" class="menu-item" @click="exportFile('txt')">📥 导出</div>
        <div class="menu-divider"></div>
        <div class="menu-item danger-text" @click="openDeleteModal(state.contextMenu.node.id)">🗑️ 删除</div>
      </template>
    </div>

    <!-- 新建文件/目录 弹窗 (先命名后创建) -->
    <div v-if="state.createModal.visible" class="modal-backdrop" @click.self="state.createModal.visible = false">
      <div class="modal-card">
        <h3>{{ state.createModal.type === 'folder' ? '📁 新建目录' : '📄 新建笔记文件' }}</h3>
        <input
          v-model="state.createModal.name"
          class="modal-input"
          :placeholder="state.createModal.type === 'folder' ? '请输入目录名称' : '请输入笔记文件名称'"
          autofocus
          @keyup.enter="confirmCreate"
        />
        <p v-if="state.createModal.error" class="modal-error-text">{{ state.createModal.error }}</p>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.createModal.visible = false">取消</button>
          <button type="button" @click="confirmCreate">确定创建</button>
        </div>
      </div>
    </div>

    <!-- 删除确认弹窗 -->
    <div v-if="state.deleteModal.visible" class="modal-backdrop" @click.self="state.deleteModal.visible = false">
      <div class="modal-card danger-modal">
        <h3 class="danger-title">🗑️ 确认删除</h3>
        <p class="modal-desc">{{ state.deleteModal.message }}</p>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.deleteModal.visible = false">取消</button>
          <button class="danger-confirm-btn" type="button" @click="confirmDelete">确定删除</button>
        </div>
      </div>
    </div>

    <!-- 重命名弹窗 -->
    <div v-if="state.renameModal.visible" class="modal-backdrop" @click.self="state.renameModal.visible = false">
      <div class="modal-card">
        <h3>✏️ 重命名</h3>
        <input v-model="state.renameModal.name" class="modal-input" autofocus @keyup.enter="saveRename" />
        <p v-if="state.renameModal.error" class="modal-error-text">{{ state.renameModal.error }}</p>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.renameModal.visible = false">取消</button>
          <button type="button" @click="saveRename">确定</button>
        </div>
      </div>
    </div>

    <!-- 移动目录弹窗 -->
    <div v-if="state.moveModal.visible" class="modal-backdrop" @click.self="state.moveModal.visible = false">
      <div class="modal-card">
        <h3>移动到目录</h3>
        <select v-model="state.moveModal.targetParentId" class="modal-select">
          <option value="">(根目录)</option>
          <option v-for="f in folderOptions" :key="f.id" :value="f.id">📁 {{ getNodeDisplayName(f) }}</option>
        </select>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.moveModal.visible = false">取消</button>
          <button type="button" @click="saveMove">确定</button>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.notepad-tree-layout {
  display: flex;
  height: calc(100vh - 160px);
  min-height: 520px;
  background-color: var(--bg-panel, #223047);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 8px;
  overflow: hidden;
  position: relative;
}

/* 左侧目录树 */
.tree-sidebar {
  width: 250px;
  background-color: var(--bg-panel, #223047);
  border-right: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  display: flex;
  flex-direction: column;
  user-select: none;
}

.sidebar-header {
  padding: 10px;
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.08));
}

.search-input {
  width: 100%;
  padding: 6px 10px;
  font-size: 12px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  outline: none;
  background-color: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
}

.search-input:focus {
  border-color: var(--accent, #5aa9ff);
}

.tree-body {
  flex: 1;
  overflow-y: auto;
  padding: 6px;
}

.tree-node-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.sub-list {
  padding-left: 14px;
}

.tree-item {
  margin: 1px 0;
}

.node-label, .file-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  font-size: 13px;
  color: var(--text, #eaf0f7);
  cursor: pointer;
  border-radius: 6px;
  transition: background 0.15s ease, color 0.15s ease;
}

.node-label:hover, .file-item:hover {
  background-color: var(--bg-elevated, #2a3a53);
}

.file-item.active {
  background-color: var(--accent, #5aa9ff);
  color: #0d1727;
  font-weight: 600;
}

.arrow {
  font-size: 9px;
  color: var(--text-dim, #93a3b8);
  width: 12px;
}

.file-item.active .arrow {
  color: #0d1727;
}

.icon {
  font-size: 14px;
}

.name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 右侧工作区 */
.editor-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  background-color: var(--bg-panel, #223047);
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  background-color: var(--bg-panel, #223047);
}

.breadcrumb {
  font-size: 13px;
  font-weight: 600;
  color: var(--text, #eaf0f7);
  display: flex;
  align-items: center;
  gap: 4px;
}

.bc-sep {
  color: var(--text-dim, #93a3b8);
  margin: 0 4px;
}

.header-actions {
  display: flex;
  gap: 6px;
}

/* 编辑区 workspace */
.editor-workspace {
  flex: 1;
  display: flex;
  position: relative;
  background-color: var(--bg-panel, #223047);
  overflow: hidden;
}

.line-numbers {
  width: 48px;
  background-color: var(--bg, #1b2636);
  border-right: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  color: var(--text-dim, #93a3b8);
  font-family: 'Consolas', 'Fira Code', monospace;
  font-size: 13px;
  line-height: 1.6;
  padding: 12px 6px;
  text-align: right;
  user-select: none;
  overflow: hidden;
}

.line-num {
  display: block;
}

.code-textarea {
  flex: 1;
  height: 100%;
  padding: 12px;
  border: none;
  outline: none;
  resize: none;
  font-family: 'Consolas', 'Fira Code', monospace;
  font-size: 13px;
  line-height: 1.6;
  color: var(--text, #eaf0f7);
  background: transparent;
  white-space: pre;
  tab-size: 4;
}

.editor-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  border-top: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  background-color: var(--bg-panel, #223047);
  font-size: 12px;
}

.stats {
  display: flex;
  align-items: center;
  gap: 8px;
}

.stat-text {
  color: var(--text-dim, #93a3b8);
}

.sep {
  color: var(--border, rgba(255, 255, 255, 0.15));
}

.actions {
  display: flex;
  gap: 6px;
}

.danger-btn {
  border-color: rgba(239, 68, 68, 0.4) !important;
  color: #f87171 !important;
}

.editor-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  gap: 12px;
}

.empty-tip {
  color: var(--text-dim, #93a3b8);
}

/* Context menu */
.context-menu {
  position: fixed;
  z-index: 9999;
  background-color: var(--bg-elevated, #2a3a53);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.35);
  border-radius: 6px;
  padding: 4px 0;
  min-width: 160px;
}

.menu-item {
  padding: 8px 14px;
  font-size: 13px;
  color: var(--text, #eaf0f7);
  cursor: pointer;
  transition: background 0.15s ease;
}

.menu-item:hover {
  background-color: var(--bg-panel, #223047);
  color: var(--accent, #5aa9ff);
}

.menu-divider {
  height: 1px;
  background-color: var(--border, rgba(255, 255, 255, 0.08));
  margin: 4px 0;
}

.danger-text {
  color: #f87171;
}

/* Modals */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 9999;
  display: flex;
  justify-content: center;
  align-items: center;
}

.modal-card {
  background-color: var(--bg-elevated, #2a3a53);
  border-radius: 8px;
  padding: 20px;
  width: 320px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.5);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
}

.modal-card h3 {
  margin-top: 0;
  font-size: 15px;
  margin-bottom: 14px;
  color: var(--text, #eaf0f7);
}

.modal-input, .modal-select {
  width: 100%;
  padding: 8px 10px;
  font-size: 13px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  margin-bottom: 16px;
  outline: none;
  background-color: var(--bg-panel, #223047);
  color: var(--text, #eaf0f7);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.danger-title {
  color: #ff6b6b !important;
}

.modal-desc {
  margin: 12px 0 20px 0;
  font-size: 13px;
  color: var(--text-secondary, #a0aec0);
  line-height: 1.5;
}

.modal-error-text {
  color: #ff6b6b;
  font-size: 12px;
  margin: -8px 0 14px 0;
  line-height: 1.4;
}

.danger-confirm-btn {
  background-color: #e53e3e !important;
  color: #ffffff !important;
  border-color: #e53e3e !important;
  padding: 6px 14px;
  font-size: 13px;
  border-radius: 6px;
  cursor: pointer;
  font-weight: 500;
  transition: background-color 0.2s;
}

.danger-confirm-btn:hover {
  background-color: #c53030 !important;
  border-color: #c53030 !important;
}
</style>
