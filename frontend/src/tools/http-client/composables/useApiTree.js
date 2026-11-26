import { computed, ref, watch } from 'vue'
import { loadHttpClientPrefs, saveHttpClientPrefs } from '../utils/httpClientPrefs.js'

export function useApiTree({
  activeProject,
  currentReq,
  saveToStorage,
  showToast,
  showConfirm,
  ensureTrailingEmptyRows,
  cleanTrailingRows,
}) {
  const activeApiId = ref('')
  const sidebarTab = ref(loadHttpClientPrefs().sidebarTab) // 'tree' | 'history'
  const treeSearchKey = ref('')

  watch(sidebarTab, (tab) => {
    saveHttpClientPrefs({ sidebarTab: tab })
  })

  // 节点重命名模态框
  const showRenameModal = ref(false)
  const renameTargetNode = ref(null)
  const renameNewName = ref('')

  // 新建分组模态框
  const showNewFolderModal = ref(false)
  const newFolderTargetParentId = ref('')
  const newFolderName = ref('')

  // 另存为模态框
  const showSaveAsModal = ref(false)
  const saveAsName = ref('')
  const saveAsFolderId = ref('')

  const filteredTree = computed(() => {
    if (!activeProject.value) return []
    const key = treeSearchKey.value.trim().toLowerCase()
    if (!key) return activeProject.value.tree

    function filterNodes(nodes) {
      const result = []
      for (const node of nodes) {
        if (node.type === 'folder') {
          const sub = filterNodes(node.children || [])
          if (sub.length > 0 || node.name.toLowerCase().includes(key)) {
            result.push({ ...node, expanded: true, children: sub })
          }
        } else if (node.type === 'api') {
          if (
            node.name.toLowerCase().includes(key) ||
            node.url.toLowerCase().includes(key) ||
            node.method.toLowerCase().includes(key)
          ) {
            result.push(node)
          }
        }
      }
      return result
    }
    return filterNodes(activeProject.value.tree)
  })

  // 扁平化文件夹列表（用于“另存为”下拉选择目标目录）
  const projectFoldersList = computed(() => {
    if (!activeProject.value) return []
    const list = [{ id: '', name: '根目录 (Root)' }]
    function traverse(nodes, depth = 0) {
      for (const node of nodes) {
        if (node.type === 'folder') {
          const prefix = depth > 0 ? '　'.repeat(depth) + '└ ' : ''
          list.push({ id: node.id, name: prefix + node.name })
          if (node.children) traverse(node.children, depth + 1)
        }
      }
    }
    traverse(activeProject.value.tree)
    return list
  })

  function toggleFolder(folder) {
    folder.expanded = !folder.expanded
  }

  function syncCurrentReqToNode() {
    if (!activeProject.value || !currentReq.id) return
    const target = findNodeById(activeProject.value.tree, currentReq.id)
    if (target) {
      target.name = currentReq.name
      target.method = currentReq.method
      target.url = currentReq.url
      target.queryParams = cleanTrailingRows(currentReq.queryParams)
      target.headers = cleanTrailingRows(currentReq.headers)
      target.bodyType = currentReq.bodyType
      target.rawBody = currentReq.rawBody
      target.formData = cleanTrailingRows(currentReq.formData)
      target.urlEncodedData = cleanTrailingRows(currentReq.urlEncodedData)
      target.authType = currentReq.authType
      target.bearerToken = currentReq.bearerToken
      target.basicUsername = currentReq.basicUsername
      target.basicPassword = currentReq.basicPassword
      target.apiKeyName = currentReq.apiKeyName
      target.apiKeyValue = currentReq.apiKeyValue
      target.apiKeyLocation = currentReq.apiKeyLocation
      target.timeoutMs = currentReq.timeoutMs
      target.followRedirects = currentReq.followRedirects
      target.insecureSkipVerify = currentReq.insecureSkipVerify
      saveToStorage(activeApiId.value)
    }
  }

  function selectApiNode(node) {
    if (currentReq.id && currentReq.id !== node.id) {
      syncCurrentReqToNode()
    }

    activeApiId.value = node.id
    currentReq.id = node.id
    currentReq.name = node.name || '未命名接口'
    currentReq.method = node.method || 'GET'
    currentReq.url = node.url || ''
    currentReq.queryParams = JSON.parse(JSON.stringify(node.queryParams || [{ key: '', value: '', enabled: true }]))
    currentReq.headers = JSON.parse(JSON.stringify(node.headers || [{ key: '', value: '', enabled: true }]))
    currentReq.bodyType = node.bodyType || 'none'
    currentReq.rawBody = node.rawBody || ''
    currentReq.formData = JSON.parse(JSON.stringify(node.formData || [{ key: '', value: '', enabled: true }]))
    currentReq.urlEncodedData = JSON.parse(JSON.stringify(node.urlEncodedData || [{ key: '', value: '', enabled: true }]))
    currentReq.authType = node.authType || 'none'
    currentReq.bearerToken = node.bearerToken || ''
    currentReq.basicUsername = node.basicUsername || ''
    currentReq.basicPassword = node.basicPassword || ''
    currentReq.apiKeyName = node.apiKeyName || ''
    currentReq.apiKeyValue = node.apiKeyValue || ''
    currentReq.apiKeyLocation = node.apiKeyLocation || 'header'
    currentReq.timeoutMs = node.timeoutMs || 30000
    currentReq.followRedirects = node.followRedirects ?? true
    currentReq.insecureSkipVerify = node.insecureSkipVerify ?? false

    ensureTrailingEmptyRows()
    saveToStorage(activeApiId.value)
  }

  function addNewApi(targetFolderId = '') {
    if (!activeProject.value) return
    const newApi = {
      id: 'api_' + Date.now(),
      type: 'api',
      name: '新建接口',
      method: 'GET',
      url: '/api',
      queryParams: [{ key: '', value: '', enabled: true, desc: '' }],
      headers: [{ key: '', value: '', enabled: true, desc: '' }],
      bodyType: 'none',
      rawBody: '',
      formData: [{ key: '', value: '', enabled: true, desc: '' }],
      urlEncodedData: [{ key: '', value: '', enabled: true, desc: '' }],
      authType: 'none',
      timeoutMs: 30000,
      followRedirects: true,
      insecureSkipVerify: false,
    }

    if (targetFolderId) {
      const f = findNodeById(activeProject.value.tree, targetFolderId)
      if (f) {
        if (!f.children) f.children = []
        f.children.push(newApi)
        f.expanded = true
      }
    } else {
      activeProject.value.tree.push(newApi)
    }

    saveToStorage(activeApiId.value)
    selectApiNode(newApi)
  }

  function addNewFolder(targetFolderId = '') {
    if (!activeProject.value) return
    newFolderTargetParentId.value = targetFolderId
    newFolderName.value = '新建分组'
    showNewFolderModal.value = true
  }

  function confirmAddNewFolder() {
    const name = newFolderName.value.trim()
    if (!name) {
      showToast('分组名称不能为空', 'warning')
      return
    }

    const newFolder = {
      id: 'folder_' + Date.now(),
      type: 'folder',
      name: name,
      expanded: true,
      children: [],
    }

    if (newFolderTargetParentId.value) {
      const parentF = findNodeById(activeProject.value.tree, newFolderTargetParentId.value)
      if (parentF) {
        if (!parentF.children) parentF.children = []
        parentF.children.push(newFolder)
        parentF.expanded = true
      }
    } else {
      activeProject.value.tree.push(newFolder)
    }

    saveToStorage(activeApiId.value)
    showNewFolderModal.value = false
    showToast('分组已创建', 'success')
  }

  function openRenameModal(node) {
    renameTargetNode.value = node
    renameNewName.value = node.name
    showRenameModal.value = true
  }

  function confirmRename() {
    if (!renameTargetNode.value) return
    const val = renameNewName.value.trim()
    if (val) {
      renameTargetNode.value.name = val
      if (renameTargetNode.value.id === currentReq.id) {
        currentReq.name = val
      }
      saveToStorage(activeApiId.value)
    }
    showRenameModal.value = false
  }

  function duplicateApi(node) {
    if (!activeProject.value) return
    const cloned = JSON.parse(JSON.stringify(node))
    cloned.id = 'api_' + Date.now()
    cloned.name = cloned.name + ' (副本)'

    function insertClone(nodes) {
      for (let i = 0; i < nodes.length; i++) {
        if (nodes[i].id === node.id) {
          nodes.splice(i + 1, 0, cloned)
          return true
        }
        if (nodes[i].children && insertClone(nodes[i].children)) {
          return true
        }
      }
      return false
    }

    insertClone(activeProject.value.tree)
    saveToStorage(activeApiId.value)
    selectApiNode(cloned)
  }

  function deleteNode(node) {
    showConfirm({
      title: node.type === 'folder' ? '删除分组确认' : '删除接口确认',
      message: `确定要删除「${node.name}」吗？${node.type === 'folder' ? '目录内的所有接口将一同被删除。' : ''}`,
      confirmText: '确定删除',
      type: 'danger',
      onConfirm: () => {
        function remove(nodes) {
          for (let i = 0; i < nodes.length; i++) {
            if (nodes[i].id === node.id) {
              nodes.splice(i, 1)
              return true
            }
            if (nodes[i].children && remove(nodes[i].children)) {
              return true
            }
          }
          return false
        }

        remove(activeProject.value.tree)
        saveToStorage(activeApiId.value)

        if (activeApiId.value === node.id) {
          loadFirstApiNode()
        }
        showToast('已删除', 'info')
      },
    })
  }

  function findNodeById(nodes, id) {
    for (const n of nodes) {
      if (n.id === id) return n
      if (n.children) {
        const found = findNodeById(n.children, id)
        if (found) return found
      }
    }
    return null
  }

  function handleSave() {
    if (!activeProject.value) return
    if (currentReq.id && findNodeById(activeProject.value.tree, currentReq.id)) {
      syncCurrentReqToNode()
      showToast('已保存修改', 'success')
    } else {
      openSaveAsModal()
    }
  }

  function openSaveAsModal() {
    saveAsName.value = currentReq.name || '新接口'
    saveAsFolderId.value = ''
    showSaveAsModal.value = true
  }

  function confirmSaveAs() {
    if (!activeProject.value) return
    const newApi = {
      id: 'api_' + Date.now(),
      type: 'api',
      name: saveAsName.value.trim() || '新接口',
      method: currentReq.method,
      url: currentReq.url,
      queryParams: cleanTrailingRows(currentReq.queryParams),
      headers: cleanTrailingRows(currentReq.headers),
      bodyType: currentReq.bodyType,
      rawBody: currentReq.rawBody,
      formData: cleanTrailingRows(currentReq.formData),
      urlEncodedData: cleanTrailingRows(currentReq.urlEncodedData),
      authType: currentReq.authType,
      bearerToken: currentReq.bearerToken,
      basicUsername: currentReq.basicUsername,
      basicPassword: currentReq.basicPassword,
      apiKeyName: currentReq.apiKeyName,
      apiKeyValue: currentReq.apiKeyValue,
      apiKeyLocation: currentReq.apiKeyLocation,
      timeoutMs: currentReq.timeoutMs,
      followRedirects: currentReq.followRedirects,
      insecureSkipVerify: currentReq.insecureSkipVerify,
    }

    if (saveAsFolderId.value) {
      const f = findNodeById(activeProject.value.tree, saveAsFolderId.value)
      if (f) {
        if (!f.children) f.children = []
        f.children.push(newApi)
        f.expanded = true
      }
    } else {
      activeProject.value.tree.push(newApi)
    }

    showSaveAsModal.value = false
    saveToStorage(activeApiId.value)
    selectApiNode(newApi)
    showToast('已另存为新接口', 'success')
  }

  function loadFirstApiNode() {
    if (!activeProject.value) return
    let firstApi = null
    function find(nodes) {
      for (const n of nodes) {
        if (n.type === 'api' && !firstApi) {
          firstApi = n
          return
        }
        if (n.children) find(n.children)
      }
    }
    find(activeProject.value.tree)
    if (firstApi) {
      selectApiNode(firstApi)
    }
  }

  return {
    activeApiId,
    sidebarTab,
    treeSearchKey,
    filteredTree,
    projectFoldersList,
    showRenameModal,
    renameTargetNode,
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
    findNodeById,
    handleSave,
    openSaveAsModal,
    confirmSaveAs,
    loadFirstApiNode,
  }
}
