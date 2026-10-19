// 快捷记事本模态弹窗与右键菜单调度业务 Composable
import { reactive, computed, onMounted, onUnmounted } from 'vue'

export function useNotepadModals({ state, activeFile, getNodeDisplayName, runner, triggerSave }) {
  const { run } = runner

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
  function openCreateModal(type = 'file', parentId = '') {
    modals.create.type = type
    modals.create.parentId = parentId
    modals.create.name = type === 'folder' ? '新建目录' : '新建笔记'
    modals.create.error = ''
    modals.create.visible = true
  }

  async function confirmCreate() {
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
        modals.create.visible = false
        modals.create.error = ''
      } else {
        modals.create.error = '创建失败，磁盘写入未成功'
      }
    } catch (err) {
      modals.create.error = `创建失败: ${err.message || err}`
    }
  }

  // ===================== 重命名 =====================
  function openRenameModal(nodeId, defaultName = '') {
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
        modals.rename.visible = false
        modals.rename.error = ''
      } else {
        node.name = oldName
        modals.rename.error = '重命名保存失败'
      }
    } catch (err) {
      node.name = oldName
      modals.rename.error = `重命名失败: ${err.message || err}`
    }
  }

  // ===================== 移动目录 =====================
  function openMoveModal(nodeId) {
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
  function openDeleteModal(nodeId, deleteType = 'soft') {
    const node = state.nodes.find((n) => n.id === nodeId)
    if (!node) return

    const isFolder = node.type === 'folder'
    const children = state.nodes.filter((n) => n.parentId === nodeId)
    const displayName = getNodeDisplayName(node)

    modals.delete.nodeId = nodeId
    modals.delete.deleteType = deleteType

    if (deleteType === 'hard') {
      if (isFolder && children.length > 0) {
        modals.delete.message = `⚠️ 确定要彻底删除目录「${displayName}」及其 ${children.length} 个子项吗？此操作将从磁盘永久销毁，不可恢复！`
      } else {
        modals.delete.message = `⚠️ 确定要彻底删除「${displayName}」吗？此操作将从磁盘物理永久销毁，不可恢复！`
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
    modals.trash.visible = true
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
    onContextMenu,
    closeContextMenu,
  }
}
