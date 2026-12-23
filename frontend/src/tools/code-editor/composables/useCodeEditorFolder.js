// useCodeEditorFolder.js: 打开文件夹与文件树浏览（懒加载子目录、刷新、关闭）
import { computed, ref } from 'vue'
import { callRunTool } from '../utils/codeEditorHelpers.js'

function normalizePath(path) {
  return String(path || '').replace(/\\/g, '/').replace(/\/+$/, '').toLowerCase()
}

function makeNode(entry) {
  return {
    name: entry.name || '',
    path: entry.path || '',
    isDir: Boolean(entry.isDir),
    size: entry.size || 0,
    expanded: false,
    loaded: false,
    loading: false,
    error: '',
    children: [],
  }
}

function findNodeByPath(nodes, path) {
  const target = normalizePath(path)
  for (const node of nodes) {
    if (normalizePath(node.path) === target) return node
    if (node.children.length > 0) {
      const found = findNodeByPath(node.children, path)
      if (found) return found
    }
  }
  return null
}

// 收集当前已展开的目录路径，刷新后据此恢复展开状态
function collectExpandedPaths(nodes, result = new Set()) {
  for (const node of nodes) {
    if (node.isDir && node.expanded) {
      result.add(normalizePath(node.path))
      if (node.children.length > 0) {
        collectExpandedPaths(node.children, result)
      }
    }
  }
  return result
}

export function useCodeEditorFolder({ activeTab, setStatus }) {
  const folderRoot = ref('')
  const folderName = ref('')
  const folderTree = ref([])
  const folderLoading = ref(false)
  const folderTruncated = ref(false)

  const hasFolder = computed(() => Boolean(folderRoot.value))
  const activeFilePath = computed(() => activeTab.value?.filePath || '')

  // 按展开状态把树拍平成可见行，模板无需递归组件
  const visibleFolderNodes = computed(() => {
    const rows = []
    const walk = (nodes, depth) => {
      for (const node of nodes) {
        rows.push({ ...node, depth })
        if (node.isDir && node.expanded && node.children.length > 0) {
          walk(node.children, depth + 1)
        }
      }
    }
    walk(folderTree.value, 0)
    return rows
  })

  async function listDir(dirPath) {
    const resRaw = await callRunTool(
      'code-editor',
      JSON.stringify({
        action: 'list-directory',
        dirPath,
      })
    )
    const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
    if (!res || !Array.isArray(res.entries)) {
      throw new Error('后端未返回文件夹内容')
    }
    return res
  }

  async function loadRoot(dirPath, { preserveExpanded = false } = {}) {
    const expandedPaths = preserveExpanded ? collectExpandedPaths(folderTree.value) : null
    folderLoading.value = true
    try {
      setStatus(`正在读取文件夹 ${dirPath}...`, 'running')
      const res = await listDir(dirPath)
      const rootPath = res.path || dirPath
      folderRoot.value = rootPath
      folderName.value = res.name || rootPath
      folderTree.value = res.entries.map(makeNode)
      folderTruncated.value = Boolean(res.truncated)
      if (expandedPaths && expandedPaths.size > 0) {
        await restoreExpandedNodes(folderTree.value, expandedPaths)
      }
      if (folderTruncated.value) {
        setStatus(`已打开文件夹 ${folderName.value}（目录项过多，仅显示前 ${res.entries.length} 项）`, 'warn')
      } else {
        setStatus(`已打开文件夹 ${folderName.value}`)
      }
      return true
    } catch (err) {
      setStatus(err.message || '打开文件夹失败', 'error')
      return false
    } finally {
      folderLoading.value = false
    }
  }

  async function openFolder(dirPath) {
    if (!dirPath) return false
    return loadRoot(dirPath)
  }

  async function openFolderDialog() {
    try {
      setStatus('请在弹出的系统对话框中选择文件夹...', 'running')
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'select-folder',
          defaultDir: folderRoot.value || '',
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      if (!res?.dirPath) {
        setStatus('已取消选择文件夹')
        return false
      }
      return await openFolder(res.dirPath)
    } catch (err) {
      setStatus(err.message || '打开文件夹失败', 'error')
      return false
    }
  }

  async function toggleFolder(path) {
    const node = findNodeByPath(folderTree.value, path)
    if (!node || !node.isDir) return
    if (node.expanded) {
      node.expanded = false
      return
    }
    node.expanded = true
    if (node.loaded || node.loading) return
    node.loading = true
    node.error = ''
    try {
      const res = await listDir(node.path)
      node.children = res.entries.map(makeNode)
      node.loaded = true
      if (res.truncated) {
        node.error = `目录项过多，仅显示前 ${res.entries.length} 项`
        setStatus(`${node.name}：${node.error}`, 'warn')
      }
    } catch (err) {
      node.error = err.message || '读取文件夹失败'
      node.expanded = false
      setStatus(node.error, 'error')
    } finally {
      node.loading = false
    }
  }

  // 刷新后按原展开路径重新读取已展开目录，保持用户浏览到的层级不丢失
  async function restoreExpandedNodes(nodes, expandedPaths) {
    for (const node of nodes) {
      if (!node.isDir || !expandedPaths.has(normalizePath(node.path))) continue
      node.expanded = true
      node.loading = true
      node.error = ''
      try {
        const res = await listDir(node.path)
        node.children = res.entries.map(makeNode)
        node.loaded = true
        if (res.truncated) {
          node.error = `目录项过多，仅显示前 ${res.entries.length} 项`
        }
        await restoreExpandedNodes(node.children, expandedPaths)
      } catch (err) {
        node.expanded = false
        node.error = err.message || '读取文件夹失败'
        setStatus(`${node.name}：${node.error}`, 'warn')
      } finally {
        node.loading = false
      }
    }
  }

  async function refreshFolder() {
    if (!folderRoot.value) return false
    return loadRoot(folderRoot.value, { preserveExpanded: true })
  }

  function closeFolder() {
    if (!folderRoot.value) return
    folderRoot.value = ''
    folderName.value = ''
    folderTree.value = []
    folderTruncated.value = false
    setStatus('已关闭文件夹')
  }

  return {
    folderRoot,
    folderName,
    folderTree,
    folderLoading,
    folderTruncated,
    hasFolder,
    visibleFolderNodes,
    activeFilePath,
    openFolder,
    openFolderDialog,
    toggleFolder,
    refreshFolder,
    closeFolder,
  }
}
