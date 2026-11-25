// 快捷记事本核心树结构、标签页状态流转与本地持久化组合式函数
import { computed, reactive, watch, onUnmounted, onMounted } from 'vue'
import { useToolFeedback, errorMessage } from '../../../composables/toolFeedback.js'
import { loadQuickNotepadPrefs, saveQuickNotepadPrefs } from '../utils/quickNotepadPrefs.js'

// Preserve an unsaved draft while switching tools in this application window.
let retainedDraft = null
export function useNotepadState(runner) {
  const draftOwner = Symbol('notebook-draft')
  let firstLoad = true
  const { run, silentRun } = runner
  const feedback = useToolFeedback('quick-notepad')
  const prefs = loadQuickNotepadPrefs()
  let loaded = false
  let changeVersion = 0
  let savedVersion = 0
  let saving = null

  const state = reactive({
    revision: '',
    loading: false,
    error: '',
    activeId: '',
    openTabs: [], // 当前打开的 Tab ID 列表
    nodes: [], // 所有节点列表
    trash: [], // 回收站节点列表
    searchQuery: '',
    viewMode: prefs.viewMode, // 'edit' | 'split' | 'preview'

    // 拖拽节点 ID
    draggedNodeId: '',
    dragOverNodeId: '',
  })

  watch(
    () => state.viewMode,
    (val) => saveQuickNotepadPrefs({ viewMode: val })
  )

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

  function parseTime(str) {
    if (!str) return 0
    const t = new Date(String(str).replace(/-/g, '/')).getTime()
    return isNaN(t) ? 0 : t
  }

  // 树节点分组与排序缓存
  const treeChildrenMap = computed(() => {
    const query = state.searchQuery.trim().toLowerCase()
    const map = new Map() // parentId -> [nodes]

    for (const n of state.nodes) {
      if (query) {
        const displayName = getNodeDisplayName(n).toLowerCase()
        const rawName = (n.name || '').toLowerCase()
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

  function hasUnsavedChanges() {
    return loaded && changeVersion !== savedVersion
  }

  // 加载数据
  async function loadData() {
    if (firstLoad && retainedDraft) {
      firstLoad = false
      Object.assign(state, JSON.parse(JSON.stringify(retainedDraft.data)))
      retainedDraft.owner = draftOwner
      loaded = true
      changeVersion = 1
      savedVersion = 0
      feedback.saveState = 'dirty'
      feedback.saveError = ''
      return
    }
    firstLoad = false
    state.loading = true
    const res = await run({ action: 'load' }, '已读取笔记本')
    state.loading = false
    if (res) {
      loaded = true
      state.revision = res.revision || ''
      changeVersion = savedVersion = 0
      retainedDraft = null
      feedback.saveState = 'saved'
      feedback.saveError = ''
      state.nodes = res.nodes || []
      state.trash = res.trash || []
      state.activeId = res.activeId || ''
      state.openTabs = (Array.isArray(res.openTabs) ? res.openTabs : []).filter((id) =>
        state.nodes.some((n) => n.id === id && n.type === 'file')
      )
    }
  }

  // 防抖自动保存
  let saveTimer = null
  function triggerSave() {
    if (!loaded) return
    changeVersion++
    feedback.saveState = 'dirty'
    clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      flushSave()
    }, 1200)
  }

  function flushSave(force = false) {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
    }
    if (!force && (!loaded || changeVersion === savedVersion)) return Promise.resolve(true)
    if (activeFile.value) {
      activeFile.value.updatedAt = new Date().toLocaleString('zh-CN', { hour12: false })
    }
    return saveData(force)
  }

  async function saveData(force = false) {
    if (saving) { await saving; return feedback.saveState === 'error' ? false : flushSave(force) }
    if (!force && (!loaded || changeVersion === savedVersion)) return true
    saving = (async () => {
      const version = changeVersion
      feedback.saveState = 'saving'
      feedback.saveError = ''
      try {
        const payload = {
          action: 'save-all',
          revision: state.revision,
          activeId: state.activeId,
          openTabs: [...state.openTabs],
          nodes: JSON.parse(JSON.stringify(state.nodes)),
        }
        if (force) payload.force = true
        const res = await silentRun(payload, {throwOnError: true})
        if (!res) throw new Error('保存失败，桌面后端未返回结果')
        state.revision = res.revision
        if (retainedDraft?.data) {
          retainedDraft.data.revision = res.revision
        }
        savedVersion = version
        if (version === changeVersion) {
          state.nodes = res.nodes || []
          state.activeId = res.activeId || ''
          state.openTabs = res.openTabs || []
          retainedDraft = null
        } else {
          const ids = res.idMap || {}
          state.nodes.forEach(n => { n.id = ids[n.id] || n.id; n.parentId = ids[n.parentId] || n.parentId })
          state.activeId = ids[state.activeId] || state.activeId
          state.openTabs = state.openTabs.map(id => ids[id] || id)
        }
        state.trash = res.trash || []
        feedback.saveState = version === changeVersion ? 'saved' : 'dirty'
        return true
      } catch (error) {
        feedback.saveState = 'error'
        feedback.saveError = errorMessage(error)
        return false
      }
    })()
    try { return await saving } finally { saving = null }
  }

  onUnmounted(() => {
    if (loaded && changeVersion !== savedVersion) {
      retainedDraft = {
        owner: draftOwner,
        data: JSON.parse(
          JSON.stringify({
            revision: state.revision,
            nodes: state.nodes,
            activeId: state.activeId,
            openTabs: state.openTabs,
            trash: state.trash,
            viewMode: state.viewMode,
          })
        ),
      }
    }
    clearTimeout(saveTimer)
    flushSave()
    window.removeEventListener('beforeunload', beforeUnload)
    window.removeEventListener('toolbox:data-restored', restored)
  })
  function beforeUnload(event) {
    if (loaded && changeVersion !== savedVersion) { event.preventDefault(); event.returnValue = '' }
  }
  const restored = () => loadData()
  onMounted(() => {
    window.addEventListener('beforeunload', beforeUnload)
    window.addEventListener('toolbox:data-restored', restored)
  })

  // 展开/收起文件夹
  function toggleFolder(node) {
    if (node.type === 'folder') {
      node.expanded = !node.expanded
      triggerSave()
    }
  }

  // 一键展开/折叠全部目录
  function setAllFoldersExpanded(expanded) {
    let changed = false
    for (const node of state.nodes) {
      if (node.type === 'folder' && Boolean(node.expanded) !== Boolean(expanded)) {
        node.expanded = Boolean(expanded)
        changed = true
      }
    }
    if (changed) triggerSave()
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
          state.activeId = ''
        }
      }
      triggerSave()
    }
  }

  // 关闭其他标签页
  function closeOtherTabs(id) {
    const targetId = id || state.activeId
    if (!targetId) return
    state.openTabs = state.openTabs.filter((tabId) => tabId === targetId)
    state.activeId = targetId
    triggerSave()
  }

  // 关闭右侧所有标签页
  function closeTabsToRight(id) {
    const targetId = id || state.activeId
    const idx = state.openTabs.indexOf(targetId)
    if (idx === -1) return
    state.openTabs = state.openTabs.slice(0, idx + 1)
    if (!state.openTabs.includes(state.activeId)) {
      state.activeId = targetId
    }
    triggerSave()
  }

  // 关闭全部标签页
  function closeAllTabs() {
    state.openTabs = []
    state.activeId = ''
    triggerSave()
  }

  // 切换置顶状态
  function togglePin(node) {
    if (!node) return
    node.pinned = !node.pinned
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
    if (!state.openTabs.includes(newId)) {
      state.openTabs.push(newId)
    }
    triggerSave()
  }

  // 拖拽节点支持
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

  function onDragLeave() {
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

  // 打开外部文件位置
  async function openStorageFolder(nodeId) {
    const targetId = nodeId || (activeFile.value ? activeFile.value.id : '')
    await run({ action: 'open-folder', id: targetId }, '已打开本地存储文件夹')
  }

  // 回收站操作
  async function restoreTrashItem(trashId) {
    if (!await flushSave()) return
    const res = await run({ action: 'restore-trash', id: trashId }, '已还原项目')
    if (res && res.nodes) {
      state.revision = res.revision || state.revision
      state.nodes = res.nodes
      state.trash = res.trash || []
    }
  }

  async function emptyTrash() {
    const res = await run({ action: 'empty-trash' }, '已清空回收站')
    if (res) state.trash = []
  }

  // 打包导出 Zip
  async function exportZipPackage() {
    if (!await flushSave()) return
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

  // 导入文件
  async function importFile(file) {
    if (!await flushSave()) return
    return new Promise((resolve) => {
      const reader = new FileReader()
      reader.onload = async (event) => {
        const content = event.target.result
        const res = await run(
          {
            action: 'import-file',
            parentId: '',
            name: file.name,
            content: content,
          },
          `已导入笔记 ${file.name}`
        )
        if (res && res.nodes) {
          state.revision = res.revision || state.revision
          state.nodes = res.nodes
          if (res.activeId) state.activeId = res.activeId
        }
        resolve(res)
      }
      reader.onerror = () => { feedback.saveError = '读取导入文件失败，请重试'; feedback.saveState = 'error'; resolve(null) }
      reader.readAsText(file)
    })
  }

  return {
    state,
    feedback,
    activeFile,
    hasUnsavedChanges,
    openTabFiles,
    treeChildrenMap,
    getChildren,
    getNodeDisplayName,
    getMatchSnippet,
    loadData,
    saveData,
    triggerSave,
    flushSave,
    toggleFolder,
    setAllFoldersExpanded,
    selectFile,
    closeTab,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    togglePin,
    duplicateNode,
    onDragStart,
    onDragOver,
    onDragLeave,
    onDrop,
    openStorageFolder,
    restoreTrashItem,
    emptyTrash,
    exportZipPackage,
    importFile,
  }
}
