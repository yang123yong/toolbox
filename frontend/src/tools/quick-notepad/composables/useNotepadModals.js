// 快捷记事本模态弹窗与右键菜单调度业务 Composable
import { reactive, computed, onMounted, onUnmounted } from 'vue'

export function useNotepadModals({
  state,
  activeFile,
  getNodeDisplayName,
  runner,
  triggerSave,
  flushSave = async () => true,
}) {
  const { run } = runner
  const safeFlushSave = async () => (typeof flushSave === 'function' ? await flushSave() : true)

  const modals = reactive({
    // 重命名模态框
    rename: {
      visible: false,
      nodeId: '',
      name: '',
      error: '',
    },

    // 新建文件/目录模态框
    create: {
      visible: false,
      type: 'file',
      parentId: '',
      name: '',
      error: '',
    },

    // 移动文件夹模态框
    move: {
      visible: false,
      nodeId: '',
      targetParentId: '',
    },

    // 删除确认模态框
    delete: {
      visible: false,
      nodeId: '',
      deleteType: 'soft', // 'soft' | 'hard'
      message: '',
    },

    // 回收站模态框
    trash: {
      visible: false,
    },

    // 通用二次确认模态框 (替代 window.confirm)
    confirm: {
      visible: false,
      title: '确认提示',
      message: '',
      icon: 'alert',
      confirmText: '确定',
      cancelText: '取消',
      isDanger: false,
      onConfirm: null,
      onCancel: null,
    },

    // 右键上下文菜单
    contextMenu: {
      visible: false,
      x: 0,
      y: 0,
      node: null,
    },
  })

  // 移动目录可选项
  const folderOptions = computed(() => {
    const moveId = modals.move.nodeId
    return state.nodes.filter((n) => n.type === 'folder' && n.id !== moveId && n.parentId !== moveId)
  })

  // ===================== 新建节点 =====================
  async function openCreateModal(type = 'file', parentId = '') {
    closeContextMenu()
    if (!await safeFlushSave()) return
    modals.create.draftId = ''
    modals.create.type = type
    modals.create.parentId = parentId
    modals.create.name = type === 'folder' ? '新建目录' : '新建笔记'
    modals.create.error = ''
    modals.create.visible = true
  }

  async function confirmCreate() {
    if (modals.create.draftId) {
      if (await safeFlushSave()) { modals.create.visible = false; modals.create.draftId = '' }
      else modals.create.error = '保存失败，内容已保留在当前窗口，请重试或导出'
      return
    }
    const nameInput = modals.create.name.trim()
    if (!nameInput) {
      modals.create.error = '名称不能为空'
      return
    }

    const type = modals.create.type
    const parentId = modals.create.parentId

    let finalName = nameInput
    if (type === 'file' && !/\.[^/.]+$/.test(finalName)) {
      finalName = finalName + '.txt'
    }

    const invalidPattern = /[\\/:*?"<>|]/
    if (invalidPattern.test(finalName)) {
      modals.create.error = '名称包含非法字符: \\ / : * ? " < > |'
      return
    }

    // 重名校验
    const duplicate = state.nodes.find(
      (n) => n.parentId === parentId && n.name.toLowerCase() === finalName.toLowerCase()
    )
    if (duplicate) {
      modals.create.error = `该位置已存在同名的${type === 'folder' ? '目录' : '文件'}`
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

    state.nodes.push(newNode)
    if (type === 'file') state.activeId = newId
    modals.create.draftId = newId
    triggerSave()
    if (await safeFlushSave()) {
      modals.create.visible = false
      modals.create.draftId = ''
      modals.create.error = ''
    } else modals.create.error = '保存失败，内容已保留在当前窗口，请重试或导出'
  }

  // ===================== 重命名 =====================
  function openRenameModal(nodeId, defaultName = '') {
    closeContextMenu()
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!node) return
    modals.rename.nodeId = nodeId
    modals.rename.name = defaultName || getNodeDisplayName(node)
    modals.rename.error = ''
    modals.rename.visible = true
  }

  async function saveRename() {
    const node = state.nodes.find((n) => n.id === modals.rename.nodeId)
    if (!node) return

    const inputName = modals.rename.name.trim()
    if (!inputName) {
      modals.rename.error = '名称不能为空'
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
      modals.rename.error = '名称包含非法字符: \\ / : * ? " < > |'
      return
    }

    const duplicate = state.nodes.find(
      (n) => n.id !== node.id && n.parentId === node.parentId && n.name.toLowerCase() === finalName.toLowerCase()
    )
    if (duplicate) {
      modals.rename.error = `该位置已存在同名的${node.type === 'folder' ? '目录' : '文件'}`
      return
    }

    node.name = finalName
    triggerSave()
    if (await safeFlushSave()) {
      modals.rename.visible = false
      modals.rename.error = ''
    } else modals.rename.error = '保存失败，重命名已保留为待保存更改，请重试'
  }

  // ===================== 移动目录 =====================
  function openMoveModal(nodeId) {
    closeContextMenu()
    modals.move.nodeId = nodeId
    const node = state.nodes.find((n) => n.id === nodeId)
    modals.move.targetParentId = node ? node.parentId : ''
    modals.move.visible = true
  }

  function saveMove() {
    const node = state.nodes.find((n) => n.id === modals.move.nodeId)
    if (node) {
      node.parentId = modals.move.targetParentId
      triggerSave()
    }
    modals.move.visible = false
  }

  // ===================== 删除确认 =====================
  async function openDeleteModal(nodeId, deleteType = 'soft') {
    closeContextMenu()
    if (!await safeFlushSave()) return
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!node) return

    const isFolder = node.type === 'folder'
    const children = state.nodes.filter((n) => n.parentId === nodeId)
    const displayName = getNodeDisplayName(node)

    modals.delete.nodeId = nodeId
    modals.delete.deleteType = deleteType

    if (deleteType === 'hard') {
      if (!await safeFlushSave()) return
      if (isFolder && children.length > 0) {
        modals.delete.message = `确定要彻底删除目录「${displayName}」及其 ${children.length} 个子项吗？此操作将从磁盘永久销毁，不可恢复！`
      } else {
        modals.delete.message = `确定要彻底删除「${displayName}」吗？此操作将从磁盘物理永久销毁，不可恢复！`
      }
    } else {
      if (isFolder && children.length > 0) {
        modals.delete.message = `目录「${displayName}」包含 ${children.length} 个子项，确定将该目录移入回收站吗？`
      } else {
        modals.delete.message = `确定将「${displayName}」移入回收站吗？在回收站中随时可还原。`
      }
    }
    modals.delete.visible = true
  }

  async function confirmDelete() {
    const nodeId = modals.delete.nodeId
    const deleteType = modals.delete.deleteType || 'soft'
    modals.delete.visible = false
    if (!nodeId) return

    const node = state.nodes.find((n) => n.id === nodeId)
    if (!node) return

    const isFolder = node.type === 'folder'
    const idsToDelete = new Set([nodeId])

    function collectChildren(pId) {
      state.nodes
        .filter((n) => n.parentId === pId)
        .forEach((child) => {
          idsToDelete.add(child.id)
          if (child.type === 'folder') collectChildren(child.id)
        })
    }
    if (isFolder) collectChildren(nodeId)

    if (deleteType === 'hard') {
      if (!await safeFlushSave()) return
      const res = await run({ action: 'hard-delete', id: nodeId, revision: state.revision }, `已彻底删除 ${getNodeDisplayName(node)}`)
      if (res && res.nodes) {
        state.nodes = res.nodes
        state.revision = res.revision || state.revision
        if (res.trash) state.trash = res.trash
      }
      state.openTabs = state.openTabs.filter((id) => !idsToDelete.has(id))
      if (idsToDelete.has(state.activeId)) {
        const remainingFile = state.nodes.find((n) => n.type === 'file')
        state.activeId = remainingFile ? remainingFile.id : ''
      }
    } else {
      state.nodes = state.nodes.filter((n) => !idsToDelete.has(n.id))
      state.openTabs = state.openTabs.filter((id) => !idsToDelete.has(id))
      if (idsToDelete.has(state.activeId)) {
        const remainingFile = state.nodes.find((n) => n.type === 'file')
        state.activeId = remainingFile ? remainingFile.id : ''
      }
      triggerSave()
    }
  }

  // ===================== 回收站弹窗 =====================
  function openTrashModal() {
    closeContextMenu()
    modals.trash.visible = true
  }

  // ===================== 通用二次确认弹窗 =====================
  function openConfirmModal(options = {}) {
    closeContextMenu()
    modals.confirm.title = options.title || '操作确认'
    modals.confirm.message = options.message || ''
    modals.confirm.icon = options.icon || (options.isDanger ? 'alert' : 'info')
    modals.confirm.confirmText = options.confirmText || '确定'
    modals.confirm.cancelText = options.cancelText || '取消'
    modals.confirm.isDanger = !!options.isDanger
    modals.confirm.onConfirm = options.onConfirm || null
    modals.confirm.onCancel = options.onCancel || null
    modals.confirm.visible = true
  }

  function handleConfirmOk() {
    const cb = modals.confirm.onConfirm
    modals.confirm.visible = false
    if (typeof cb === 'function') cb()
  }

  function handleConfirmCancel() {
    const cb = modals.confirm.onCancel
    modals.confirm.visible = false
    if (typeof cb === 'function') cb()
  }

  // ===================== 上下文菜单 =====================
  function onContextMenu(e, node) {
    e.preventDefault()
    e.stopPropagation()
    modals.contextMenu.x = e.clientX
    modals.contextMenu.y = e.clientY
    modals.contextMenu.node = node
    modals.contextMenu.visible = true
  }

  function closeContextMenu() {
    modals.contextMenu.visible = false
  }

  onMounted(() => {
    window.addEventListener('click', closeContextMenu)
  })

  onUnmounted(() => {
    window.removeEventListener('click', closeContextMenu)
  })

  return {
    modals,
    folderOptions,
    openCreateModal,
    confirmCreate,
    openRenameModal,
    saveRename,
    openMoveModal,
    saveMove,
    openDeleteModal,
    confirmDelete,
    openTrashModal,
    openConfirmModal,
    handleConfirmOk,
    handleConfirmCancel,
    onContextMenu,
    closeContextMenu,
  }
}
