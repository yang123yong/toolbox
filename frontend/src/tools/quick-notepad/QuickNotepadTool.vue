<script setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { usePreferences } from '@/composables/usePreferences.js'

defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc', 'switch-tool'])

const { state: runner, run, silentRun } = useToolRunner('quick-notepad')
const { copied, copy } = useClipboard()
const { theme } = usePreferences()

const state = reactive({
  loading: false,
  error: '',
  activeId: '',
  openTabs: [], // 当前打开的 Tab ID 列表
  nodes: [], // 所有节点列表
  trash: [], // 回收站节点列表
  searchQuery: '',
  viewMode: 'edit', // 'edit' | 'split' | 'preview'

  // 拖拽节点 ID
  draggedNodeId: '',
  dragOverNodeId: '',

  // 重命名模态框
  renameModal: {
    visible: false,
    nodeId: '',
    name: '',
    error: '',
  },

  // 新建文件/目录模态框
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
    deleteType: 'soft', // 'soft' | 'hard'
    message: '',
  },

  // 回收站模态框
  trashModal: {
    visible: false,
  },

  // 历史快照模态框
  historyModal: {
    visible: false,
    nodeId: '',
    nodeName: '',
    loading: false,
    items: [],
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
const previewContainerEl = ref(null)
const fileImportInput = ref(null)

// 选中的文件节点
const activeFile = computed(() => {
  return state.nodes.find((n) => n.id === state.activeId && n.type === 'file') || null
})

// 当前已打开的 Tab 文件对象列表
const openTabFiles = computed(() => {
  return state.openTabs
    .map((id) => state.nodes.find((n) => n.id === id && n.type === 'file'))
    .filter(Boolean)
})

// 监听 activeId 变动，自动加入 openTabs
watch(
  () => state.activeId,
  (newId) => {
    if (newId && !state.openTabs.includes(newId)) {
      const file = state.nodes.find((n) => n.id === newId && n.type === 'file')
      if (file) {
        state.openTabs.push(newId)
      }
    }
  },
  { immediate: true }
)

// 获取节点的界面显示名称 (隐藏后缀名如 .txt / .md)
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

// 计算编辑器的行数
const lineCount = computed(() => {
  if (!activeFile.value) return 1
  const text = activeFile.value.content || ''
  return text ? text.split('\n').length : 1
})

// 行号单文本块渲染（彻底消灭数百上千个 span DOM 节点的 Diff 消耗）
const lineNumbersText = computed(() => {
  const count = lineCount.value
  let res = ''
  for (let i = 1; i <= count; i++) {
    res += i + '\n'
  }
  return res
})

// Markdown 懒解析（仅在分屏或预览模式下按需计算，编辑模式 0 消耗）
const parsedMarkdownHtml = computed(() => {
  if (state.viewMode === 'edit') return ''
  return renderMarkdownHtml(activeFile.value?.content || '')
})

// 面包屑路径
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
  if (res) {
    state.nodes = res.nodes || []
    state.trash = res.trash || []
    state.activeId = res.activeId || ''
    if (res.openTabs && Array.isArray(res.openTabs) && res.openTabs.length > 0) {
      state.openTabs = res.openTabs.filter((id) => state.nodes.some((n) => n.id === id && n.type === 'file'))
    }
  }
}

// 防抖自动保存（静默落盘，不触发布局重绘或状态机闪烁）
let saveTimer = null
function triggerSave() {
  clearTimeout(saveTimer)
  saveTimer = setTimeout(() => {
    flushSave()
  }, 1200)
}

function flushSave() {
  if (saveTimer) {
    clearTimeout(saveTimer)
    saveTimer = null
  }
  if (activeFile.value) {
    activeFile.value.updatedAt = new Date().toLocaleString('zh-CN', { hour12: false })
  }
  saveData()
}

onUnmounted(() => {
  flushSave()
})

async function saveData() {
  const res = await silentRun({
    action: 'save-all',
    activeId: state.activeId,
    openTabs: state.openTabs,
    nodes: state.nodes,
  })
  if (res && res.trash) {
    state.trash = res.trash
  }
}

// ==================== 撤销 / 重做 (Undo / Redo) 历史栈管理器 ====================
const historyMap = new Map() // nodeId -> { undo: [], redo: [] }
const historyVersion = ref(0)
let snapshotTimer = null

function getFileHistory(nodeId) {
  if (!nodeId) return null
  if (!historyMap.has(nodeId)) {
    historyMap.set(nodeId, { undo: [], redo: [] })
  }
  return historyMap.get(nodeId)
}

function ensureInitialSnapshot(file) {
  if (!file) return
  const h = getFileHistory(file.id)
  if (h && h.undo.length === 0) {
    h.undo.push({ content: file.content || '', cursor: 0 })
    historyVersion.value++
  }
}

watch(
  () => state.activeId,
  (newId) => {
    if (newId && activeFile.value) {
      ensureInitialSnapshot(activeFile.value)
    }
  },
  { immediate: true }
)

const canUndo = computed(() => {
  void historyVersion.value // 触发依赖追踪
  if (!activeFile.value) return false
  const h = getFileHistory(activeFile.value.id)
  return h ? h.undo.length > 0 : false
})

const canRedo = computed(() => {
  void historyVersion.value // 触发依赖追踪
  if (!activeFile.value) return false
  const h = getFileHistory(activeFile.value.id)
  return h ? h.redo.length > 0 : false
})

// 执行撤回 (Undo)
function undo() {
  if (!activeFile.value) return
  const nodeId = activeFile.value.id
  const h = getFileHistory(nodeId)
  if (!h || h.undo.length === 0) return

  clearTimeout(snapshotTimer)
  const currentContent = activeFile.value.content || ''
  const currentCursor = editorTextarea.value ? editorTextarea.value.selectionStart : currentContent.length

  // 将当前内容压入 redo 栈
  h.redo.push({ content: currentContent, cursor: currentCursor })

  // 弹出上一步状态
  const prev = h.undo.pop()
  activeFile.value.content = prev.content
  historyVersion.value++
  triggerSave()

  setTimeout(() => {
    if (editorTextarea.value) {
      editorTextarea.value.focus()
      const pos = Math.min(prev.cursor || 0, (activeFile.value.content || '').length)
      editorTextarea.value.selectionStart = pos
      editorTextarea.value.selectionEnd = pos
    }
  }, 0)
}

// 执行重做 (Redo)
function redo() {
  if (!activeFile.value) return
  const nodeId = activeFile.value.id
  const h = getFileHistory(nodeId)
  if (!h || h.redo.length === 0) return

  clearTimeout(snapshotTimer)
  const currentContent = activeFile.value.content || ''
  const currentCursor = editorTextarea.value ? editorTextarea.value.selectionStart : currentContent.length

  // 将当前内容压入 undo 栈
  h.undo.push({ content: currentContent, cursor: currentCursor })

  // 弹出重做状态
  const next = h.redo.pop()
  activeFile.value.content = next.content
  historyVersion.value++
  triggerSave()

  setTimeout(() => {
    if (editorTextarea.value) {
      editorTextarea.value.focus()
      const pos = Math.min(next.cursor || 0, (activeFile.value.content || '').length)
      editorTextarea.value.selectionStart = pos
      editorTextarea.value.selectionEnd = pos
    }
  }, 0)
}

// 监听编辑器按键 (Ctrl+Z, Ctrl+Y, Ctrl+Shift+Z, Tab)
function onEditorKeyDown(e) {
  if (!activeFile.value) return

  // 1. Ctrl+Z (或 Cmd+Z): 撤回
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && !e.shiftKey) {
    e.preventDefault()
    undo()
    return
  }

  // 2. Ctrl+Y 或 Ctrl+Shift+Z: 重做
  if (((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y') ||
      ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && e.shiftKey)) {
    e.preventDefault()
    redo()
    return
  }

  // 3. Tab 键缩进处理
  if (e.key === 'Tab') {
    e.preventDefault()
    handleTabIndent(e.shiftKey)
    return
  }
}

// Tab 缩进支持 (单行插入 2 空格，多行批量缩进/反向缩进)
function handleTabIndent(isShift) {
  if (!activeFile.value) return
  const textarea = editorTextarea.value
  if (!textarea) return

  const nodeId = activeFile.value.id
  const h = getFileHistory(nodeId)
  const currentContent = activeFile.value.content || ''
  const start = textarea.selectionStart
  const end = textarea.selectionEnd

  if (h && (h.undo.length === 0 || h.undo[h.undo.length - 1].content !== currentContent)) {
    h.undo.push({ content: currentContent, cursor: start })
  }

  const tabSpaces = '  '
  if (start === end) {
    if (!isShift) {
      const newContent = currentContent.slice(0, start) + tabSpaces + currentContent.slice(end)
      activeFile.value.content = newContent
      const newCursor = start + tabSpaces.length
      if (h) {
        h.undo.push({ content: newContent, cursor: newCursor })
        h.redo = []
        historyVersion.value++
      }
      triggerSave()
      setTimeout(() => {
        textarea.selectionStart = newCursor
        textarea.selectionEnd = newCursor
      }, 0)
    }
  } else {
    const before = currentContent.slice(0, start)
    const selected = currentContent.slice(start, end)
    const after = currentContent.slice(end)
    const lines = selected.split('\n')
    let modified = ''
    if (isShift) {
      modified = lines.map(line => line.startsWith('  ') ? line.slice(2) : line.startsWith(' ') ? line.slice(1) : line).join('\n')
    } else {
      modified = lines.map(line => tabSpaces + line).join('\n')
    }
    const newContent = before + modified + after
    activeFile.value.content = newContent
    const newEnd = start + modified.length
    if (h) {
      h.undo.push({ content: newContent, cursor: newEnd })
      h.redo = []
      historyVersion.value++
    }
    triggerSave()
    setTimeout(() => {
      textarea.selectionStart = start
      textarea.selectionEnd = newEnd
    }, 0)
  }
}

// 文本输入事件（支持智能防抖记录快照）
function onEditorInput(e) {
  if (!activeFile.value) return
  const nodeId = activeFile.value.id
  const h = getFileHistory(nodeId)

  if (h && h.undo.length === 0) {
    h.undo.push({ content: activeFile.value.content, cursor: 0 })
    historyVersion.value++
  }

  clearTimeout(snapshotTimer)
  const isBreak = e?.data === ' ' || e?.data === '\n' || e?.inputType === 'insertLineBreak' || e?.inputType === 'insertFromPaste'
  const delay = isBreak ? 100 : 500

  snapshotTimer = setTimeout(() => {
    if (!activeFile.value) return
    const current = activeFile.value.content || ''
    const cursor = editorTextarea.value ? editorTextarea.value.selectionStart : 0
    if (h && (h.undo.length === 0 || h.undo[h.undo.length - 1].content !== current)) {
      h.undo.push({ content: current, cursor })
      if (h.undo.length > 150) h.undo.shift()
      h.redo = []
      historyVersion.value++
    }
  }, delay)

  triggerSave()
}

// 在资源管理器中定位并打开存储文件/目录
async function openStorageFolder() {
  const nodeId = state.contextMenu.node ? state.contextMenu.node.id : activeFile.value ? activeFile.value.id : ''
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
    if (!state.openTabs.includes(node.id)) {
      state.openTabs.push(node.id)
    }
    triggerSave()
  }
}

// 关闭 Tab 标签
function closeTab(id, e) {
  if (e) e.stopPropagation()
  const idx = state.openTabs.indexOf(id)
  if (idx !== -1) {
    state.openTabs.splice(idx, 1)
    if (state.activeId === id) {
      if (state.openTabs.length > 0) {
        state.activeId = state.openTabs[Math.max(0, idx - 1)]
      } else {
        const firstFile = state.nodes.find((n) => n.type === 'file')
        state.activeId = firstFile ? firstFile.id : ''
      }
    }
    triggerSave()
  }
}

function parseTime(str) {
  if (!str) return 0
  const t = new Date(String(str).replace(/-/g, '/')).getTime()
  return isNaN(t) ? 0 : t
}

// 树节点分组与排序缓存（极大减少输入时的树遍历与排序开销）
const treeChildrenMap = computed(() => {
  const query = state.searchQuery.trim().toLowerCase()
  const map = new Map() // parentId -> [nodes]

  for (const n of state.nodes) {
    if (query) {
      const displayName = getNodeDisplayName(n).toLowerCase()
      const rawName = n.name.toLowerCase()
      const content = (n.content || '').toLowerCase()
      if (displayName.includes(query) || rawName.includes(query) || content.includes(query)) {
        if (!map.has('')) map.set('', [])
        map.get('').push(n)
      }
    } else {
      const p = n.parentId || ''
      if (!map.has(p)) map.set(p, [])
      map.get(p).push(n)
    }
  }

  for (const [, list] of map.entries()) {
    list.sort((a, b) => {
      const aIsNote = a.name.includes('随手笔记')
      const bIsNote = b.name.includes('随手笔记')
      if (aIsNote && !bIsNote) return -1
      if (!aIsNote && bIsNote) return 1

      if (a.pinned && !b.pinned) return -1
      if (!a.pinned && b.pinned) return 1

      const timeA = parseTime(a.createdAt)
      const timeB = parseTime(b.createdAt)
      if (timeA !== timeB) return timeB - timeA

      if (a.type !== b.type) return a.type === 'file' ? -1 : 1
      return getNodeDisplayName(a).localeCompare(getNodeDisplayName(b), 'zh-CN')
    })
  }

  return map
})

function getChildren(parentId) {
  return treeChildrenMap.value.get(parentId || '') || []
}

// 全文搜索匹配的摘要片段
function getMatchSnippet(node) {
  if (!state.searchQuery.trim() || !node.content) return ''
  const query = state.searchQuery.trim().toLowerCase()
  const lines = node.content.split('\n')
  for (const line of lines) {
    if (line.toLowerCase().includes(query)) {
      return line.trim()
    }
  }
  return ''
}

// 打开新建模态框
function openCreateModal(type = 'file', parentId = '') {
  state.createModal.type = type
  state.createModal.parentId = parentId
  state.createModal.name = type === 'folder' ? '新建目录' : '新建笔记'
  state.createModal.error = ''
  state.createModal.visible = true
}

// 确认新建节点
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
    content: type === 'file' && finalName.endsWith('.md') ? `# ${nameInput}\n\n- 开始记录思路...` : '',
    expanded: true,
    pinned: false,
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
      openTabs: state.openTabs,
      nodes: candidateNodes,
    })

    if (res && res.nodes) {
      state.nodes = res.nodes
      state.activeId = res.activeId || targetActive
      if (type === 'file' && !state.openTabs.includes(newId)) {
        state.openTabs.push(newId)
      }
      state.createModal.visible = false
      state.createModal.error = ''
    } else {
      state.createModal.error = '创建失败，磁盘写入未成功'
    }
  } catch (err) {
    state.createModal.error = `创建失败: ${err.message || err}`
  }
}

// 切换置顶状态
function togglePin(node) {
  node.pinned = !node.pinned
  triggerSave()
}

// 打开重命名弹窗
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
      openTabs: state.openTabs,
      nodes: state.nodes,
    })

    if (res && res.nodes) {
      state.nodes = res.nodes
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

// 打开删除模态框 (deleteType: 'soft' 移入回收站, 'hard' 彻底删除)
function openDeleteModal(nodeId, deleteType = 'soft') {
  const node = state.nodes.find((n) => n.id === nodeId)
  if (!node) return

  const isFolder = node.type === 'folder'
  const children = state.nodes.filter((n) => n.parentId === nodeId)
  const displayName = getNodeDisplayName(node)

  state.deleteModal.nodeId = nodeId
  state.deleteModal.deleteType = deleteType

  if (deleteType === 'hard') {
    if (isFolder && children.length > 0) {
      state.deleteModal.message = `⚠️ 确定要彻底删除目录「${displayName}」及其 ${children.length} 个子项吗？此操作将从磁盘永久销毁，不可恢复！`
    } else {
      state.deleteModal.message = `⚠️ 确定要彻底删除「${displayName}」吗？此操作将从磁盘物理永久销毁，不可恢复！`
    }
  } else {
    if (isFolder && children.length > 0) {
      state.deleteModal.message = `目录「${displayName}」包含 ${children.length} 个子项，确定将该目录移入回收站吗？`
    } else {
      state.deleteModal.message = `确定将「${displayName}」移入回收站吗？在回收站中随时可还原。`
    }
  }
  state.deleteModal.visible = true
}

// 执行删除 (支持软删除与彻底删除)
async function confirmDelete() {
  const nodeId = state.deleteModal.nodeId
  const deleteType = state.deleteModal.deleteType || 'soft'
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

  if (deleteType === 'hard') {
    // 彻底物理删除
    const res = await run({ action: 'hard-delete', id: nodeId }, `已彻底删除 ${getNodeDisplayName(node)}`)
    if (res && res.nodes) {
      state.nodes = res.nodes
      if (res.trash) state.trash = res.trash
    }
    state.openTabs = state.openTabs.filter((id) => !idsToDelete.has(id))
    if (idsToDelete.has(state.activeId)) {
      const remainingFile = state.nodes.find((n) => n.type === 'file')
      state.activeId = remainingFile ? remainingFile.id : ''
    }
  } else {
    // 软删除 (移入回收站)
    state.nodes = state.nodes.filter((n) => !idsToDelete.has(n.id))
    state.openTabs = state.openTabs.filter((id) => !idsToDelete.has(id))
    if (idsToDelete.has(state.activeId)) {
      const remainingFile = state.nodes.find((n) => n.type === 'file')
      state.activeId = remainingFile ? remainingFile.id : ''
    }
    triggerSave()
  }
}

// 查看历史版本弹窗
async function openHistoryModal(nodeId) {
  const node = state.nodes.find((n) => n.id === nodeId)
  if (!node) return

  state.historyModal.nodeId = nodeId
  state.historyModal.nodeName = getNodeDisplayName(node)
  state.historyModal.loading = true
  state.historyModal.items = []
  state.historyModal.visible = true

  const res = await run({ action: 'get-history', id: nodeId }, '获取历史版本')
  state.historyModal.loading = false
  if (Array.isArray(res)) {
    state.historyModal.items = res
  }
}

// 恢复历史版本
async function restoreHistoryVersion(timestamp) {
  if (!state.historyModal.nodeId) return
  const res = await run(
    { action: 'restore-history', id: state.historyModal.nodeId, timestamp: timestamp },
    '已恢复所选历史版本'
  )
  if (res && res.content !== undefined) {
    const node = state.nodes.find((n) => n.id === state.historyModal.nodeId)
    if (node) {
      node.content = res.content
      triggerSave()
    }
    state.historyModal.visible = false
  }
}

// 打开回收站弹窗
function openTrashModal() {
  state.trashModal.visible = true
}

// 还原回收站项目
async function restoreTrashItem(trashId) {
  const res = await run({ action: 'restore-trash', id: trashId }, '已还原项目')
  if (res && res.nodes) {
    state.nodes = res.nodes
    state.trash = res.trash || []
  }
}

// 清空回收站
async function emptyTrash() {
  await run({ action: 'empty-trash' }, '已清空回收站')
  state.trash = []
}

// 打包导出 Zip
async function exportZipPackage() {
  const res = await run({ action: 'export-zip' }, '已生成导出 Zip 压缩包')
  if (res && res.base64) {
    const byteCharacters = atob(res.base64)
    const byteNumbers = new Array(byteCharacters.length)
    for (let i = 0; i < byteCharacters.length; i++) {
      byteNumbers[i] = byteCharacters.charCodeAt(i)
    }
    const byteArray = new Uint8Array(byteNumbers)
    const blob = new Blob([byteArray], { type: 'application/zip' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = res.filename || 'quicknotepad_export.zip'
    a.click()
    URL.revokeObjectURL(url)
  }
}

// 触发导入文件选择
function triggerFileImport() {
  if (fileImportInput.value) {
    fileImportInput.value.click()
  }
}

// 处理导入文件
async function onFileImportSelected(e) {
  const files = e.target.files
  if (!files || files.length === 0) return
  for (let i = 0; i < files.length; i++) {
    const file = files[i]
    const reader = new FileReader()
    reader.onload = async (event) => {
      const content = event.target.result
      const res = await run({
        action: 'import-file',
        parentId: '',
        name: file.name,
        content: content,
      }, `已导入笔记 ${file.name}`)
      if (res && res.nodes) {
        state.nodes = res.nodes
        if (res.activeId) state.activeId = res.activeId
      }
    }
    reader.readAsText(file)
  }
  e.target.value = ''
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
  if (!state.openTabs.includes(newId)) {
    state.openTabs.push(newId)
  }
  triggerSave()
}

// 拖拽移动
function onDragStart(e, node) {
  state.draggedNodeId = node.id
  e.dataTransfer.setData('text/plain', node.id)
}

function onDragOver(e, targetNode) {
  e.preventDefault()
  if (targetNode && targetNode.type === 'folder' && targetNode.id !== state.draggedNodeId) {
    state.dragOverNodeId = targetNode.id
  }
}

function onDragLeave(e) {
  state.dragOverNodeId = ''
}

function onDrop(e, targetNode) {
  e.preventDefault()
  const draggedId = state.draggedNodeId || e.dataTransfer.getData('text/plain')
  state.draggedNodeId = ''
  state.dragOverNodeId = ''
  if (!draggedId) return

  const draggedNode = state.nodes.find((n) => n.id === draggedId)
  if (!draggedNode) return

  const targetParentId = targetNode ? targetNode.id : ''
  if (draggedNode.id !== targetParentId && draggedNode.parentId !== targetParentId) {
    draggedNode.parentId = targetParentId
    if (targetNode && targetNode.type === 'folder') {
      targetNode.expanded = true
    }
    triggerSave()
  }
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

// 快捷插入代码 / 模版 (支持光标位置插入与撤回历史追踪)
function insertSnippet(type) {
  if (!activeFile.value) return
  const nodeId = activeFile.value.id
  const h = getFileHistory(nodeId)

  const currentContent = activeFile.value.content || ''
  const textarea = editorTextarea.value
  const start = textarea ? textarea.selectionStart : currentContent.length
  const end = textarea ? textarea.selectionEnd : currentContent.length

  // 保存插入前的历史状态
  if (h && (h.undo.length === 0 || h.undo[h.undo.length - 1].content !== currentContent)) {
    h.undo.push({ content: currentContent, cursor: start })
  }

  let textToInsert = ''
  const now = new Date().toLocaleString('zh-CN', { hour12: false })

  switch (type) {
    case 'timestamp':
      textToInsert = `[${now}] `
      break
    case 'json':
      textToInsert = `{\n  "code": 200,\n  "msg": "success",\n  "data": {}\n}\n`
      break
    case 'curl':
      textToInsert = `curl -X POST "http://localhost:8080/api" \\\n  -H "Content-Type: application/json" \\\n  -d '{"key": "value"}'\n`
      break
    case 'cron':
      textToInsert = `# 格式: 分 时 日 月 周 命令\n*/5 * * * * echo "heartbeat"\n`
      break
    case 'code':
      textToInsert = `\`\`\`json\n// 输入代码或数据片段...\n\`\`\`\n`
      break
  }

  // 光标处插入
  const newContent = currentContent.slice(0, start) + textToInsert + currentContent.slice(end)
  activeFile.value.content = newContent
  const newCursor = start + textToInsert.length

  if (h) {
    h.undo.push({ content: newContent, cursor: newCursor })
    h.redo = []
    historyVersion.value++
  }

  triggerSave()

  setTimeout(() => {
    if (textarea) {
      textarea.focus()
      textarea.selectionStart = newCursor
      textarea.selectionEnd = newCursor
    }
  }, 0)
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
  const filename = `${getNodeDisplayName(activeFile.value)}.${ext}`
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

// 发送到其它 Toolbox 工具
function sendToTool(toolId) {
  if (!activeFile.value) return
  emit('switch-tool', { toolId: toolId, payload: activeFile.value.content })
}

const folderOptions = computed(() => {
  const moveId = state.moveModal.nodeId
  return state.nodes.filter((n) => n.type === 'folder' && n.id !== moveId && n.parentId !== moveId)
})

// Markdown 解析器（支持标题、粗体、斜体、代码块、待办勾选框、表格、引用等）
function renderMarkdownHtml(mdText) {
  if (!mdText) return '<div class="empty-markdown">无正文内容</div>'

  let html = mdText
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')

  // 渲染 Task Checklist: - [ ] 或 - [x]
  html = html.replace(/^- \[([ xX])\] (.*)$/gm, (match, p1, p2) => {
    const checked = p1.toLowerCase() === 'x'
    return `<div class="md-task-item"><input type="checkbox" ${checked ? 'checked' : ''} data-task="${p2.replace(/"/g, '&quot;')}"/> <span>${p2}</span></div>`
  })

  // 代码块
  html = html.replace(/```([\s\S]*?)```/g, '<pre class="md-code-block"><code>$1</code></pre>')

  // 标题
  html = html.replace(/^### (.*$)/gim, '<h3 class="md-h3">$1</h3>')
  html = html.replace(/^## (.*$)/gim, '<h2 class="md-h2">$1</h2>')
  html = html.replace(/^# (.*$)/gim, '<h1 class="md-h1">$1</h1>')

  // 粗体 & 斜体 & 行内代码
  html = html.replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
  html = html.replace(/\*(.*?)\*/g, '<em>$1</em>')
  html = html.replace(/`(.*?)`/g, '<code class="md-inline-code">$1</code>')

  // 引用
  html = html.replace(/^&gt;\s?(.*$)/gim, '<blockquote class="md-quote">$1</blockquote>')

  // 无序列表
  html = html.replace(/^\s*-\s+(.*$)/gim, '<li class="md-li">$1</li>')

  // 分割线
  html = html.replace(/^---$/gim, '<hr class="md-hr"/>')

  // 换行
  html = html.replace(/\n/g, '<br/>')

  return `<div class="markdown-preview-body">${html}</div>`
}

// 预览视图中点击勾选框交互回写到源码
function onPreviewClick(e) {
  if (e.target && e.target.type === 'checkbox' && activeFile.value) {
    const taskText = e.target.getAttribute('data-task')
    if (!taskText) return
    const isChecked = e.target.checked
    const lines = activeFile.value.content.split('\n')
    const newLines = lines.map((line) => {
      if (line.includes(taskText)) {
        if (isChecked) {
          return line.replace('- [ ]', '- [x]')
        } else {
          return line.replace('- [x]', '- [ ]').replace('- [X]', '- [ ]')
        }
      }
      return line
    })
    activeFile.value.content = newLines.join('\n')
    triggerSave()
  }
}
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
      <button class="ghost" type="button" @click="triggerFileImport">📥 导入文件</button>
      <button class="ghost" type="button" @click="exportZipPackage">📦 打包导出 Zip</button>

      <input ref="fileImportInput" type="file" multiple accept=".txt,.md,.json,.csv,.log,.go,.js,.html,.css" style="display: none" @change="onFileImportSelected" />

      <!-- 编辑/分屏/预览 模式切换 -->
      <div class="view-mode-toggle">
        <button class="mode-btn" :class="{ active: state.viewMode === 'edit' }" @click="state.viewMode = 'edit'">✏️ 编辑</button>
        <button class="mode-btn" :class="{ active: state.viewMode === 'split' }" @click="state.viewMode = 'split'">🌓 分屏</button>
        <button class="mode-btn" :class="{ active: state.viewMode === 'preview' }" @click="state.viewMode = 'preview'">👁️ 预览</button>
      </div>
    </template>

    <div :class="['notepad-tree-layout', { 'theme-light': theme === 'light' }]">
      <!-- 左侧目录树 -->
      <aside
        class="tree-sidebar"
        @contextmenu.prevent="onContextMenu($event, null)"
        @dragover="onDragOver($event, null)"
        @drop="onDrop($event, null)"
      >
        <div class="sidebar-header">
          <input
            v-model="state.searchQuery"
            class="search-input"
            placeholder="🔍 搜索文件名及正文内容..."
            spellcheck="false"
          />
        </div>

        <div class="tree-body">
          <ul class="tree-node-list">
            <template v-for="node in getChildren('')" :key="node.id">
              <!-- 文件夹节点 -->
              <li
                v-if="node.type === 'folder'"
                class="tree-item folder-item"
                :class="{ 'drag-over': state.dragOverNodeId === node.id }"
                draggable="true"
                @dragstart="onDragStart($event, node)"
                @dragover="onDragOver($event, node)"
                @dragleave="onDragLeave($event)"
                @drop="onDrop($event, node)"
              >
                <div
                  class="node-label"
                  @click="toggleFolder(node)"
                  @contextmenu="onContextMenu($event, node)"
                >
                  <span class="arrow">{{ node.expanded ? '▼' : '▶' }}</span>
                  <span class="icon">📁</span>
                  <span class="name">{{ getNodeDisplayName(node) }}</span>
                  <span v-if="node.pinned" class="pin-tag">⭐</span>
                </div>

                <ul v-if="node.expanded" class="tree-node-list sub-list">
                  <template v-for="sub in getChildren(node.id)" :key="sub.id">
                    <li
                      v-if="sub.type === 'folder'"
                      class="tree-item folder-item"
                      :class="{ 'drag-over': state.dragOverNodeId === sub.id }"
                      draggable="true"
                      @dragstart="onDragStart($event, sub)"
                      @dragover="onDragOver($event, sub)"
                      @dragleave="onDragLeave($event)"
                      @drop="onDrop($event, sub)"
                    >
                      <div
                        class="node-label"
                        @click="toggleFolder(sub)"
                        @contextmenu="onContextMenu($event, sub)"
                      >
                        <span class="arrow">{{ sub.expanded ? '▼' : '▶' }}</span>
                        <span class="icon">📁</span>
                        <span class="name">{{ getNodeDisplayName(sub) }}</span>
                        <span v-if="sub.pinned" class="pin-tag">⭐</span>
                      </div>
                      <ul v-if="sub.expanded" class="tree-node-list sub-list">
                        <li
                          v-for="childFile in getChildren(sub.id)"
                          :key="childFile.id"
                          class="tree-item file-item"
                          :class="{ active: childFile.id === state.activeId }"
                          draggable="true"
                          @dragstart="onDragStart($event, childFile)"
                          @click="selectFile(childFile)"
                          @contextmenu="onContextMenu($event, childFile)"
                        >
                          <span class="icon">📄</span>
                          <span class="name">{{ getNodeDisplayName(childFile) }}</span>
                          <span v-if="childFile.pinned" class="pin-tag">⭐</span>
                          <span v-if="getMatchSnippet(childFile)" class="search-snippet">{{ getMatchSnippet(childFile) }}</span>
                        </li>
                      </ul>
                    </li>

                    <li
                      v-else
                      class="tree-item file-item"
                      :class="{ active: sub.id === state.activeId }"
                      draggable="true"
                      @dragstart="onDragStart($event, sub)"
                      @click="selectFile(sub)"
                      @contextmenu="onContextMenu($event, sub)"
                    >
                      <span class="icon">📄</span>
                      <span class="name">{{ getNodeDisplayName(sub) }}</span>
                      <span v-if="sub.pinned" class="pin-tag">⭐</span>
                      <span v-if="getMatchSnippet(sub)" class="search-snippet">{{ getMatchSnippet(sub) }}</span>
                    </li>
                  </template>
                </ul>
              </li>

              <!-- 根文件节点 -->
              <li
                v-else
                class="tree-item file-item"
                :class="{ active: node.id === state.activeId }"
                draggable="true"
                @dragstart="onDragStart($event, node)"
                @click="selectFile(node)"
                @contextmenu="onContextMenu($event, node)"
              >
                <span class="icon">📄</span>
                <span class="name">{{ getNodeDisplayName(node) }}</span>
                <span v-if="node.pinned" class="pin-tag">⭐</span>
                <span v-if="getMatchSnippet(node)" class="search-snippet">{{ getMatchSnippet(node) }}</span>
              </li>
            </template>
          </ul>
        </div>

        <!-- 底部回收站入口 -->
        <div class="sidebar-footer">
          <button class="trash-btn" @click="openTrashModal">
            🗑️ 回收站 <span v-if="state.trash.length" class="trash-count">({{ state.trash.length }})</span>
          </button>
        </div>
      </aside>

      <!-- 右侧工作区 -->
      <main v-if="activeFile" class="editor-container">
        <!-- 标签页 Tabs 栏 -->
        <div class="tabs-bar">
          <div
            v-for="file in openTabFiles"
            :key="file.id"
            class="tab-item"
            :class="{ active: file.id === state.activeId }"
            @click="state.activeId = file.id"
          >
            <span class="tab-icon">📄</span>
            <span class="tab-name">{{ getNodeDisplayName(file) }}</span>
            <span class="tab-close" @click="closeTab(file.id, $event)">✕</span>
          </div>
        </div>

        <!-- 头部面包屑与操作 -->
        <header class="editor-header">
          <div class="breadcrumb">
            <span v-for="(p, i) in breadcrumbPath" :key="i" class="bc-item">
              <span v-if="i > 0" class="bc-sep">/</span>
              {{ p }}
            </span>
          </div>

          <!-- 快捷模版与协同快捷操作 -->
          <div class="header-actions">
            <div class="template-group">
              <button
                class="ghost micro-btn"
                type="button"
                :disabled="!canUndo"
                title="撤回 (Ctrl+Z)"
                @click="undo"
              >
                ↩ 撤回
              </button>
              <button
                class="ghost micro-btn"
                type="button"
                :disabled="!canRedo"
                title="重做 (Ctrl+Y / Ctrl+Shift+Z)"
                @click="redo"
              >
                ↪ 重做
              </button>
              <button class="ghost micro-btn" type="button" @click="insertSnippet('timestamp')">⏱️ 时间戳</button>
              <button class="ghost micro-btn" type="button" @click="insertSnippet('json')">📋 JSON</button>
              <button class="ghost micro-btn" type="button" @click="insertSnippet('curl')">🌐 Curl</button>
              <button class="ghost micro-btn" type="button" @click="insertSnippet('cron')">⏰ Cron</button>
              <button class="ghost micro-btn" type="button" @click="insertSnippet('code')">💻 代码块</button>
            </div>
            <button class="ghost micro-btn" type="button" @click="openHistoryModal(activeFile.id)">📜 历史</button>
          </div>
        </header>

        <!-- 编辑与分屏预览区 -->
        <div class="editor-workspace" :class="state.viewMode">
          <!-- 源码编辑区 -->
          <div v-show="state.viewMode === 'edit' || state.viewMode === 'split'" class="edit-pane">
            <pre ref="lineNumbersEl" class="line-numbers font-mono">{{ lineNumbersText }}</pre>
            <textarea
              ref="editorTextarea"
              v-model="activeFile.content"
              class="code-textarea"
              placeholder="在此记录代码、命令或 Markdown 笔记..."
              spellcheck="false"
              @input="onEditorInput"
              @keydown="onEditorKeyDown"
              @scroll="syncScroll"
              @blur="flushSave"
            ></textarea>
          </div>

          <!-- Markdown 实时预览区 (按需渲染) -->
          <div
            v-if="state.viewMode === 'preview' || state.viewMode === 'split'"
            ref="previewContainerEl"
            class="preview-pane"
            @click="onPreviewClick"
            v-html="parsedMarkdownHtml"
          ></div>
        </div>

        <!-- 底部状态栏 -->
        <footer class="editor-footer">
          <div class="stats">
            <span class="stat-text">字符数: {{ (activeFile.content || '').length }}</span>
            <span class="sep">|</span>
            <span class="stat-text">行数: {{ lineCount }}</span>
            <span class="sep">|</span>
            <span class="stat-text">更新于: {{ activeFile.updatedAt }}</span>
          </div>
          <div class="actions">
            <button class="ghost" type="button" @click="copyContent">{{ copied ? '已复制' : '复制全文' }}</button>
            <button class="ghost" type="button" @click="exportFile('txt')">导出 .txt</button>
            <button class="ghost" type="button" @click="exportFile('md')">导出 .md</button>
            <button class="ghost danger-btn" type="button" @click="openDeleteModal(activeFile.id, 'soft')">移入回收站</button>
          </div>
        </footer>
      </main>

      <main v-else class="editor-empty">
        <p class="empty-tip">请选择文件查看，或在左侧侧边栏右键新建笔记/目录</p>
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
        <div class="menu-item" @click="togglePin(state.contextMenu.node)">
          {{ state.contextMenu.node.pinned ? '❌ 取消置顶' : '⭐ 置顶笔记' }}
        </div>
        <div class="menu-item" @click="openRenameModal(state.contextMenu.node.id)">✏️ 重命名</div>
        <div class="menu-item" @click="openMoveModal(state.contextMenu.node.id)">📁 移动到目录...</div>
        <div v-if="state.contextMenu.node.type === 'file'" class="menu-item" @click="openHistoryModal(state.contextMenu.node.id)">📜 历史快照</div>
        <div v-if="state.contextMenu.node.type === 'file'" class="menu-item" @click="duplicateNode(state.contextMenu.node.id)">📋 创建副本</div>
        <div class="menu-divider"></div>
        <div class="menu-item danger-text" @click="openDeleteModal(state.contextMenu.node.id, 'soft')">🗑️ 移入回收站</div>
        <div class="menu-item danger-text" @click="openDeleteModal(state.contextMenu.node.id, 'hard')">🔥 彻底删除</div>
      </template>
    </div>

    <!-- 新建模态框 -->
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

    <!-- 删除/彻底删除确认弹窗 -->
    <div v-if="state.deleteModal.visible" class="modal-backdrop" @click.self="state.deleteModal.visible = false">
      <div class="modal-card danger-modal">
        <h3 class="danger-title">{{ state.deleteModal.deleteType === 'hard' ? '🔥 确认彻底删除' : '🗑️ 确认移入回收站' }}</h3>
        <p class="modal-desc">{{ state.deleteModal.message }}</p>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.deleteModal.visible = false">取消</button>
          <button class="danger-confirm-btn" type="button" @click="confirmDelete">
            {{ state.deleteModal.deleteType === 'hard' ? '彻底删除' : '确定移入' }}
          </button>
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

    <!-- 历史快照弹窗 -->
    <div v-if="state.historyModal.visible" class="modal-backdrop" @click.self="state.historyModal.visible = false">
      <div class="modal-card history-modal-card">
        <h3>📜 历史修改版本记录 - {{ state.historyModal.nodeName }}</h3>
        <div v-if="state.historyModal.loading" class="loading-text">正在读取历史版本...</div>
        <div v-else-if="state.historyModal.items.length === 0" class="empty-text">暂无历史版本记录</div>
        <div v-else class="history-list">
          <div v-for="item in state.historyModal.items" :key="item.timestamp" class="history-item">
            <div class="history-meta">
              <span class="history-time">⏱️ {{ item.timestamp }}</span>
              <button class="micro-btn" @click="restoreHistoryVersion(item.timestamp)">一键恢复此版本</button>
            </div>
            <pre class="history-preview">{{ item.content }}</pre>
          </div>
        </div>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.historyModal.visible = false">关闭</button>
        </div>
      </div>
    </div>

    <!-- 回收站弹窗 -->
    <div v-if="state.trashModal.visible" class="modal-backdrop" @click.self="state.trashModal.visible = false">
      <div class="modal-card trash-modal-card">
        <div class="trash-header">
          <h3>🗑️ 笔记回收站</h3>
          <button v-if="state.trash.length" class="micro-btn danger-btn" @click="emptyTrash">清空回收站</button>
        </div>
        <div v-if="state.trash.length === 0" class="empty-text">回收站空空如也</div>
        <div v-else class="trash-list">
          <div v-for="item in state.trash" :key="item.id" class="trash-item">
            <span class="trash-icon">{{ item.type === 'folder' ? '📁' : '📄' }}</span>
            <span class="trash-name">{{ item.name }}</span>
            <span class="trash-time">{{ item.createdAt }}</span>
            <button class="micro-btn" @click="restoreTrashItem(item.id)">还原</button>
          </div>
        </div>
        <div class="modal-actions">
          <button class="ghost" type="button" @click="state.trashModal.visible = false">关闭</button>
        </div>
      </div>
    </div>
  </ToolLayout>
</template>

<style scoped>
.notepad-tree-layout {
  display: flex;
  flex: 1;
  min-height: 0;
  height: 100%;
  background-color: var(--bg-panel, #223047);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 8px;
  overflow: hidden;
  position: relative;
}

.view-mode-toggle {
  display: flex;
  background: var(--bg-elevated, #2a3a53);
  padding: 2px;
  border-radius: 6px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.1));
}

.mode-btn {
  padding: 4px 10px;
  font-size: 12px;
  background: transparent;
  color: var(--text-dim, #93a3b8);
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.mode-btn.active {
  background: var(--accent, #5aa9ff);
  color: #0d1727;
  font-weight: 600;
}

/* 左侧目录树 */
.tree-sidebar {
  width: 260px;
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

.tree-item.drag-over {
  background-color: rgba(90, 169, 255, 0.2);
  border-radius: 6px;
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
  position: relative;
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

.pin-tag {
  font-size: 11px;
}

.search-snippet {
  font-size: 10px;
  color: #fbbf24;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 80px;
}

.sidebar-footer {
  padding: 8px 10px;
  border-top: 1px solid var(--border, rgba(255, 255, 255, 0.08));
}

.trash-btn {
  width: 100%;
  padding: 6px;
  font-size: 12px;
  background: transparent;
  color: var(--text-dim, #93a3b8);
  border: 1px dashed var(--border, rgba(255, 255, 255, 0.15));
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.trash-btn:hover {
  border-color: var(--accent, #5aa9ff);
  color: var(--text, #eaf0f7);
}

.trash-count {
  color: #f87171;
  font-weight: 600;
}

/* 右侧工作区 */
.editor-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  background-color: var(--bg-panel, #223047);
  overflow: hidden;
}

/* Tabs 栏 */
.tabs-bar {
  display: flex;
  background-color: var(--bg, #1b2636);
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  overflow-x: auto;
  user-select: none;
}

.tab-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  font-size: 12px;
  color: var(--text-dim, #93a3b8);
  border-right: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  cursor: pointer;
  background-color: var(--bg, #1b2636);
  transition: background 0.15s ease, color 0.15s ease;
  min-width: 120px;
  max-width: 180px;
}

.tab-item:hover {
  background-color: var(--bg-elevated, #2a3a53);
  color: var(--text, #eaf0f7);
}

.tab-item.active {
  background-color: var(--bg-panel, #223047);
  color: var(--accent, #5aa9ff);
  font-weight: 600;
  border-bottom: 2px solid var(--accent, #5aa9ff);
}

.tab-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tab-close {
  font-size: 11px;
  padding: 2px 4px;
  border-radius: 50%;
  color: var(--text-dim, #93a3b8);
}

.tab-close:hover {
  background: rgba(248, 113, 113, 0.3);
  color: #f87171;
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 14px;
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
  align-items: center;
  gap: 8px;
}

.template-group {
  display: flex;
  gap: 4px;
  background: var(--bg-elevated, #2a3a53);
  padding: 2px 4px;
  border-radius: 6px;
}

.micro-btn {
  padding: 3px 8px !important;
  font-size: 11px !important;
}

/* 编辑区 workspace */
.editor-workspace {
  flex: 1;
  display: flex;
  position: relative;
  background-color: var(--bg-panel, #223047);
  overflow: hidden;
}

.edit-pane {
  flex: 1;
  display: flex;
  height: 100%;
}

.preview-pane {
  flex: 1;
  height: 100%;
  padding: 16px 20px;
  overflow-y: auto;
  background-color: var(--bg, #1b2636);
  color: var(--text, #eaf0f7);
  font-family: system-ui, -apple-system, sans-serif;
  line-height: 1.6;
}

.editor-workspace.split .edit-pane {
  border-right: 1px solid var(--border, rgba(255, 255, 255, 0.15));
}

.line-numbers {
  min-width: 48px;
  background-color: var(--bg, #1b2636);
  border-right: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  color: var(--text-dim, #93a3b8);
  font-family: 'Consolas', 'Fira Code', monospace;
  font-size: 13px;
  line-height: 1.6;
  padding: 12px 8px;
  text-align: right;
  user-select: none;
  overflow: hidden;
  margin: 0;
  box-sizing: border-box;
  white-space: pre;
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
  width: 340px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.5);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.15));
}

.history-modal-card, .trash-modal-card {
  width: 520px;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
}

.trash-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
}

.history-list, .trash-list {
  flex: 1;
  overflow-y: auto;
  max-height: 360px;
  margin-bottom: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.history-item, .trash-item {
  background: var(--bg-panel, #223047);
  padding: 10px;
  border-radius: 6px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
}

.trash-item {
  display: flex;
  align-items: center;
  gap: 10px;
}

.trash-name {
  flex: 1;
  font-size: 13px;
}

.trash-time {
  font-size: 11px;
  color: var(--text-dim, #93a3b8);
}

.history-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.history-time {
  font-size: 12px;
  color: var(--accent, #5aa9ff);
}

.history-preview {
  margin: 0;
  padding: 8px;
  background: var(--bg, #1b2636);
  border-radius: 4px;
  font-size: 11px;
  max-height: 80px;
  overflow-y: auto;
  color: var(--text-dim, #93a3b8);
  white-space: pre-wrap;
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

/* Markdown preview styles */
:deep(.markdown-preview-body) {
  color: var(--text, #eaf0f7);
}

:deep(.md-h1) {
  font-size: 1.5rem;
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  padding-bottom: 6px;
  margin-top: 0;
}

:deep(.md-h2) {
  font-size: 1.25rem;
  border-bottom: 1px solid var(--border, rgba(255, 255, 255, 0.1));
  padding-bottom: 4px;
}

:deep(.md-h3) {
  font-size: 1.1rem;
}

:deep(.md-code-block) {
  background-color: #16202e;
  border: 1px solid rgba(255, 255, 255, 0.1);
  padding: 12px;
  border-radius: 6px;
  overflow-x: auto;
  font-family: 'Consolas', monospace;
  font-size: 12px;
}

:deep(.md-inline-code) {
  background-color: rgba(90, 169, 255, 0.15);
  color: #5aa9ff;
  padding: 2px 6px;
  border-radius: 4px;
  font-family: monospace;
}

:deep(.md-quote) {
  border-left: 4px solid #5aa9ff;
  margin: 8px 0;
  padding-left: 12px;
  color: #93a3b8;
}

:deep(.md-task-item) {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 4px 0;
}

:deep(.md-hr) {
  border: none;
  border-top: 1px solid var(--border, rgba(255, 255, 255, 0.15));
  margin: 16px 0;
}
</style>

<!-- 浅色主题专属适配 (Light Theme Customization) -->
<style>
/* 顶栏视图模式切换按钮与工具按钮 */
html[data-theme="light"] .view-mode-toggle {
  background: #f1f5f9;
  border: 1px solid #cbd5e1;
}

html[data-theme="light"] .view-mode-toggle .mode-btn {
  color: #475569;
}

html[data-theme="light"] .view-mode-toggle .mode-btn:hover {
  color: #0f172a;
}

html[data-theme="light"] .view-mode-toggle .mode-btn.active {
  background: #0284c7 !important;
  color: #ffffff !important;
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(2, 132, 199, 0.25);
}

/* 整个随手记主框架 */
html[data-theme="light"] .notepad-tree-layout,
.notepad-tree-layout.theme-light {
  background-color: #ffffff;
  border-color: #e2e8f0;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.04);
}

/* 左侧目录树 */
html[data-theme="light"] .notepad-tree-layout .tree-sidebar,
.notepad-tree-layout.theme-light .tree-sidebar {
  background-color: #f8fafc;
  border-right-color: #e2e8f0;
}

html[data-theme="light"] .notepad-tree-layout .sidebar-header,
.notepad-tree-layout.theme-light .sidebar-header {
  border-bottom-color: #e2e8f0;
  background-color: #f8fafc;
}

html[data-theme="light"] .notepad-tree-layout .search-input,
.notepad-tree-layout.theme-light .search-input {
  background-color: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

html[data-theme="light"] .notepad-tree-layout .search-input::placeholder,
.notepad-tree-layout.theme-light .search-input::placeholder {
  color: #94a3b8;
}

html[data-theme="light"] .notepad-tree-layout .search-input:focus,
.notepad-tree-layout.theme-light .search-input:focus {
  border-color: #0284c7;
  box-shadow: 0 0 0 2px rgba(2, 132, 199, 0.15);
}

/* 树节点项 */
html[data-theme="light"] .notepad-tree-layout .node-label,
html[data-theme="light"] .notepad-tree-layout .file-item,
.notepad-tree-layout.theme-light .node-label,
.notepad-tree-layout.theme-light .file-item {
  color: #1e293b;
  font-weight: 500;
}

html[data-theme="light"] .notepad-tree-layout .node-label:hover,
html[data-theme="light"] .notepad-tree-layout .file-item:hover,
.notepad-tree-layout.theme-light .node-label:hover,
.notepad-tree-layout.theme-light .file-item:hover {
  background-color: #e2e8f0;
  color: #0f172a;
}

html[data-theme="light"] .notepad-tree-layout .arrow,
.notepad-tree-layout.theme-light .arrow {
  color: #64748b;
}

/* 激活文件项：高雅清爽淡天蓝 + 左侧标识指示条 */
html[data-theme="light"] .notepad-tree-layout .file-item.active,
.notepad-tree-layout.theme-light .file-item.active {
  background-color: #e0f2fe !important;
  color: #0284c7 !important;
  font-weight: 600;
  border-left: 3px solid #0284c7;
  border-radius: 0 6px 6px 0;
}

html[data-theme="light"] .notepad-tree-layout .file-item.active .arrow,
html[data-theme="light"] .notepad-tree-layout .file-item.active .icon,
.notepad-tree-layout.theme-light .file-item.active .arrow,
.notepad-tree-layout.theme-light .file-item.active .icon {
  color: #0284c7 !important;
}

html[data-theme="light"] .notepad-tree-layout .tree-item.drag-over,
.notepad-tree-layout.theme-light .tree-item.drag-over {
  background-color: rgba(2, 132, 199, 0.15);
  border: 1px dashed #0284c7;
}

html[data-theme="light"] .notepad-tree-layout .search-snippet,
.notepad-tree-layout.theme-light .search-snippet {
  background: #fef3c7;
  color: #b45309;
  border-radius: 3px;
  padding: 1px 4px;
}

/* 底部回收站按钮入口 */
html[data-theme="light"] .notepad-tree-layout .sidebar-footer,
.notepad-tree-layout.theme-light .sidebar-footer {
  border-top-color: #e2e8f0;
  background-color: #f8fafc;
}

html[data-theme="light"] .notepad-tree-layout .trash-btn,
.notepad-tree-layout.theme-light .trash-btn {
  background: #ffffff;
  border: 1px dashed #cbd5e1;
  color: #475569;
}

html[data-theme="light"] .notepad-tree-layout .trash-btn:hover,
.notepad-tree-layout.theme-light .trash-btn:hover {
  border-color: #ef4444;
  color: #dc2626;
  background: #fef2f2;
}

/* 右侧工作区 */
html[data-theme="light"] .notepad-tree-layout .editor-container,
.notepad-tree-layout.theme-light .editor-container {
  background-color: #ffffff;
}

/* 顶部 Tab 标签栏 */
html[data-theme="light"] .notepad-tree-layout .tabs-bar,
.notepad-tree-layout.theme-light .tabs-bar {
  background-color: #f1f5f9;
  border-bottom-color: #e2e8f0;
}

html[data-theme="light"] .notepad-tree-layout .tab-item,
.notepad-tree-layout.theme-light .tab-item {
  background-color: #e2e8f0;
  color: #475569;
  border-right-color: #cbd5e1;
}

html[data-theme="light"] .notepad-tree-layout .tab-item:hover,
.notepad-tree-layout.theme-light .tab-item:hover {
  background-color: #f8fafc;
  color: #0f172a;
}

html[data-theme="light"] .notepad-tree-layout .tab-item.active,
.notepad-tree-layout.theme-light .tab-item.active {
  background-color: #ffffff;
  color: #0284c7;
  border-bottom: 2px solid #0284c7;
  font-weight: 600;
}

html[data-theme="light"] .notepad-tree-layout .tab-close,
.notepad-tree-layout.theme-light .tab-close {
  color: #94a3b8;
}

html[data-theme="light"] .notepad-tree-layout .tab-close:hover,
.notepad-tree-layout.theme-light .tab-close:hover {
  background: #fee2e2;
  color: #ef4444;
}

/* 面包屑与快捷模版栏 */
html[data-theme="light"] .notepad-tree-layout .editor-header,
.notepad-tree-layout.theme-light .editor-header {
  background-color: #f8fafc;
  border-bottom-color: #e2e8f0;
}

html[data-theme="light"] .notepad-tree-layout .breadcrumb,
.notepad-tree-layout.theme-light .breadcrumb {
  color: #0f172a;
}

html[data-theme="light"] .notepad-tree-layout .bc-sep,
.notepad-tree-layout.theme-light .bc-sep {
  color: #94a3b8;
}

html[data-theme="light"] .notepad-tree-layout .template-group,
.notepad-tree-layout.theme-light .template-group {
  background: #e2e8f0;
  border: 1px solid #cbd5e1;
}

html[data-theme="light"] .notepad-tree-layout .template-group .micro-btn,
html[data-theme="light"] .notepad-tree-layout .header-actions .micro-btn,
.notepad-tree-layout.theme-light .template-group .micro-btn,
.notepad-tree-layout.theme-light .header-actions .micro-btn {
  background: #ffffff;
  border: 1px solid #cbd5e1;
  color: #334155;
}

html[data-theme="light"] .notepad-tree-layout .template-group .micro-btn:hover,
html[data-theme="light"] .notepad-tree-layout .header-actions .micro-btn:hover,
.notepad-tree-layout.theme-light .template-group .micro-btn:hover,
.notepad-tree-layout.theme-light .header-actions .micro-btn:hover {
  background: #e0f2fe;
  color: #0284c7;
  border-color: #0284c7;
}

/* 编辑区与行号栏 */
html[data-theme="light"] .notepad-tree-layout .editor-workspace,
.notepad-tree-layout.theme-light .editor-workspace {
  background-color: #ffffff;
}

html[data-theme="light"] .notepad-tree-layout .line-numbers,
.notepad-tree-layout.theme-light .line-numbers {
  background-color: #f8fafc;
  border-right-color: #e2e8f0;
  color: #94a3b8;
}

html[data-theme="light"] .notepad-tree-layout .code-textarea,
.notepad-tree-layout.theme-light .code-textarea {
  background-color: #ffffff !important;
  color: #0f172a !important;
  caret-color: #0284c7;
}

html[data-theme="light"] .notepad-tree-layout .editor-workspace.split .edit-pane,
.notepad-tree-layout.theme-light .editor-workspace.split .edit-pane {
  border-right-color: #e2e8f0;
}

/* Markdown 预览区 */
html[data-theme="light"] .notepad-tree-layout .preview-pane,
.notepad-tree-layout.theme-light .preview-pane {
  background-color: #ffffff;
  color: #1e293b;
}

html[data-theme="light"] .notepad-tree-layout .preview-pane .markdown-preview-body,
.notepad-tree-layout.theme-light .preview-pane .markdown-preview-body {
  color: #1e293b;
}

html[data-theme="light"] .notepad-tree-layout .preview-pane .md-h1,
html[data-theme="light"] .notepad-tree-layout .preview-pane .md-h2,
html[data-theme="light"] .notepad-tree-layout .preview-pane .md-h3,
.notepad-tree-layout.theme-light .preview-pane .md-h1,
.notepad-tree-layout.theme-light .preview-pane .md-h2,
.notepad-tree-layout.theme-light .preview-pane .md-h3 {
  color: #0f172a;
  border-bottom-color: #e2e8f0;
}

html[data-theme="light"] .notepad-tree-layout .preview-pane .md-code-block,
.notepad-tree-layout.theme-light .preview-pane .md-code-block {
  background-color: #f8fafc;
  border-color: #e2e8f0;
  color: #0f172a;
}

html[data-theme="light"] .notepad-tree-layout .preview-pane .md-inline-code,
.notepad-tree-layout.theme-light .preview-pane .md-inline-code {
  background-color: #f1f5f9;
  border: 1px solid #e2e8f0;
  color: #0369a1;
}

html[data-theme="light"] .notepad-tree-layout .preview-pane .md-quote,
.notepad-tree-layout.theme-light .preview-pane .md-quote {
  border-left-color: #0284c7;
  background-color: #f8fafc;
  color: #475569;
}

html[data-theme="light"] .notepad-tree-layout .preview-pane .md-hr,
.notepad-tree-layout.theme-light .preview-pane .md-hr {
  border-top-color: #e2e8f0;
}

/* 底部状态栏与操作按钮 */
html[data-theme="light"] .notepad-tree-layout .editor-footer,
.notepad-tree-layout.theme-light .editor-footer {
  background-color: #f8fafc;
  border-top-color: #e2e8f0;
}

html[data-theme="light"] .notepad-tree-layout .stat-text,
.notepad-tree-layout.theme-light .stat-text {
  color: #64748b;
}

html[data-theme="light"] .notepad-tree-layout .editor-footer .actions button.ghost,
.notepad-tree-layout.theme-light .editor-footer .actions button.ghost {
  background: #ffffff;
  border-color: #cbd5e1;
  color: #334155;
}

html[data-theme="light"] .notepad-tree-layout .editor-footer .actions button.ghost:hover,
.notepad-tree-layout.theme-light .editor-footer .actions button.ghost:hover {
  background: #f1f5f9;
  color: #0f172a;
  border-color: #94a3b8;
}

html[data-theme="light"] .notepad-tree-layout .editor-footer .actions .danger-btn,
.notepad-tree-layout.theme-light .editor-footer .actions .danger-btn {
  border-color: #fca5a5 !important;
  color: #dc2626 !important;
  background: #fef2f2 !important;
}

html[data-theme="light"] .notepad-tree-layout .editor-footer .actions .danger-btn:hover,
.notepad-tree-layout.theme-light .editor-footer .actions .danger-btn:hover {
  background: #fee2e2 !important;
  border-color: #ef4444 !important;
}

/* 右键上下文菜单与弹窗 */
html[data-theme="light"] .context-menu {
  background-color: #ffffff;
  border-color: #cbd5e1;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.12);
}

html[data-theme="light"] .context-menu .menu-item {
  color: #334155;
}

html[data-theme="light"] .context-menu .menu-item:hover {
  background-color: #e0f2fe;
  color: #0284c7;
}

html[data-theme="light"] .context-menu .menu-divider {
  background-color: #e2e8f0;
}

html[data-theme="light"] .history-modal-card,
html[data-theme="light"] .trash-modal-card,
html[data-theme="light"] .modal-card {
  background-color: #ffffff;
  border-color: #cbd5e1;
  box-shadow: 0 20px 40px rgba(15, 23, 42, 0.15);
}

html[data-theme="light"] .modal-card h3 {
  color: #0f172a;
}

html[data-theme="light"] .modal-card .modal-input,
html[data-theme="light"] .modal-card .modal-select {
  background-color: #ffffff;
  border-color: #cbd5e1;
  color: #0f172a;
}

html[data-theme="light"] .history-item,
html[data-theme="light"] .trash-item {
  background: #f8fafc;
  border-color: #e2e8f0;
}

html[data-theme="light"] .history-preview {
  background: #ffffff;
  border: 1px solid #e2e8f0;
  color: #334155;
}

.template-group .micro-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
  pointer-events: none;
}

html[data-theme="light"] .template-group .micro-btn:disabled {
  background: #f1f5f9 !important;
  color: #94a3b8 !important;
  border-color: #e2e8f0 !important;
  opacity: 0.55;
}
</style>
