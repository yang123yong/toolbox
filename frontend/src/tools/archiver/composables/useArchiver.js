// useArchiver.js: 压缩与解压归档管理器核心逻辑 Composable
import { ref, computed } from 'vue'
import { useToast } from '../../../composables/useToast.js'
import { setPendingOpenFile } from '../../code-editor/composables/codeEditorBridge.js'
import {
  loadArchiverPrefs,
  mergeSourcePaths,
  recordRecentArchive,
  replaceArchiveExt,
  saveArchiverPrefs,
} from '../utils/archiverPrefs.js'

export function useArchiver({ runTool }) {
  const { showToast } = useToast()
  const initialPrefs = loadArchiverPrefs()

  // 当前打开的归档状态
  const archivePath = ref('')
  const inspectData = ref(null) // { format, totalFiles, totalDirs, uncompressedSize, compressedSize, ratio, entries }
  const currentDir = ref('') // 内部当前路径，空字符串表示根目录
  const searchKeyword = ref('')
  const selectedPaths = ref(new Set())
  const loading = ref(false)
  const statusMessage = ref('请打开一个压缩包或创建新压缩')
  const isContextMenuRegistered = ref(false)

  // 弹窗状态
  const extractModal = ref({
    visible: false,
    targetDir: '',
    overwrite: initialPrefs.overwrite,
    selectedOnly: false,
    loading: false,
    error: '',
  })

  const compressModal = ref({
    visible: false,
    sourcePaths: [],
    archivePath: '',
    format: initialPrefs.format,
    compressionLevel: initialPrefs.compressionLevel,
    loading: false,
    error: '',
  })

  const previewModal = ref({
    visible: false,
    entry: null,
    preview: null,
    loading: false,
    error: '',
  })

  const isSearching = computed(() => searchKeyword.value.trim().length > 0)

  // 面包屑导航层级
  const breadcrumbs = computed(() => {
    if (!currentDir.value) {
      return [{ name: '根目录 (/)', path: '' }]
    }
    const parts = currentDir.value.split('/')
    const crumbs = [{ name: '根目录 (/)', path: '' }]
    let acc = ''
    for (const part of parts) {
      if (!part) continue
      acc = acc ? `${acc}/${part}` : part
      crumbs.push({ name: part, path: acc })
    }
    return crumbs
  })

  // 当前目录下的直接子文件与子文件夹列表（有搜索关键字时切换为全归档跨目录平铺检索）
  const currentEntries = computed(() => {
    if (!inspectData.value || !inspectData.value.entries) {
      return []
    }
    const targetParent = currentDir.value
    const kw = searchKeyword.value.trim().toLowerCase()

    if (kw) {
      return inspectData.value.entries.filter((e) => {
        if (targetParent && !e.path.toLowerCase().startsWith(`${targetParent.toLowerCase()}/`) && e.parentDir !== targetParent) {
          return e.name.toLowerCase().includes(kw) || e.path.toLowerCase().includes(kw)
        }
        return e.name.toLowerCase().includes(kw) || e.path.toLowerCase().includes(kw)
      })
    }

    return inspectData.value.entries.filter((e) => e.parentDir === targetParent)
  })

  // 是否全部选中当前目录
  const isAllSelected = computed(() => {
    if (currentEntries.value.length === 0) return false
    return currentEntries.value.every((e) => selectedPaths.value.has(e.path))
  })

  // 目录与导航控制
  function enterDir(dirPath) {
    currentDir.value = dirPath
    searchKeyword.value = ''
    selectedPaths.value.clear()
  }

  function navigateUp() {
    if (!currentDir.value) return
    const idx = currentDir.value.lastIndexOf('/')
    if (idx === -1) {
      currentDir.value = ''
    } else {
      currentDir.value = currentDir.value.slice(0, idx)
    }
    selectedPaths.value.clear()
  }

  function navigateTo(path) {
    currentDir.value = path
    selectedPaths.value.clear()
  }

  // 选中控制
  function toggleSelect(path) {
    const s = new Set(selectedPaths.value)
    if (s.has(path)) {
      s.delete(path)
    } else {
      s.add(path)
    }
    selectedPaths.value = s
  }

  function toggleSelectAll() {
    const s = new Set(selectedPaths.value)
    if (isAllSelected.value) {
      for (const e of currentEntries.value) {
        s.delete(e.path)
      }
    } else {
      for (const e of currentEntries.value) {
        s.add(e.path)
      }
    }
    selectedPaths.value = s
  }

  function clearSelection() {
    selectedPaths.value = new Set()
  }

  // ---------------- 后端 API 调度 ----------------

  // 检查并检视压缩包
  async function openArchive(filePath) {
    if (!filePath) return
    loading.value = true
    statusMessage.value = `正在解析压缩包: ${filePath}...`
    try {
      const res = await runTool({
        action: 'inspect',
        archivePath: filePath,
      })
      archivePath.value = filePath
      inspectData.value = res
      currentDir.value = ''
      searchKeyword.value = ''
      selectedPaths.value.clear()
      recordRecentArchive(filePath)
      statusMessage.value = `成功打开 ${res.format} 压缩包，共包含 ${res.totalFiles} 个文件、${res.totalDirs} 个目录`
    } catch (err) {
      const msg = `打开压缩包失败: ${err.message || err}`
      statusMessage.value = msg
      showToast(msg, 'error')
      throw err
    } finally {
      loading.value = false
    }
  }

  // 弹出选择压缩包对话框
  async function selectAndOpenArchive() {
    try {
      const res = await runTool({
        action: 'select-archive-file',
      })
      if (res && res.filePath) {
        await openArchive(res.filePath)
      }
    } catch (err) {
      statusMessage.value = `选择压缩包失败: ${err.message || err}`
    }
  }

  // 重新加载当前压缩包
  async function reloadCurrentArchive() {
    if (archivePath.value) {
      await openArchive(archivePath.value)
    }
  }

  // 打开解压配置弹窗
  async function promptExtract({ selectedOnly = false } = {}) {
    if (!archivePath.value) return

    // 默认解压到压缩包同名目录下
    let defaultTarget = ''
    const lastSlash = Math.max(archivePath.value.lastIndexOf('/'), archivePath.value.lastIndexOf('\\'))
    if (lastSlash !== -1) {
      const parent = archivePath.value.slice(0, lastSlash)
      const base = archivePath.value.slice(lastSlash + 1)
      const dotIdx = base.indexOf('.')
      const name = dotIdx !== -1 ? base.slice(0, dotIdx) : base
      defaultTarget = `${parent}/${name}`
    }

    extractModal.value = {
      visible: true,
      targetDir: defaultTarget,
      overwrite: loadArchiverPrefs().overwrite,
      selectedOnly,
      loading: false,
      error: '',
    }
  }

  function setExtractOverwrite(val) {
    extractModal.value.overwrite = Boolean(val)
    saveArchiverPrefs({ overwrite: extractModal.value.overwrite })
  }

  // 执行解压
  async function executeExtract() {
    if (!extractModal.value.targetDir) return
    extractModal.value.loading = true
    extractModal.value.error = ''
    statusMessage.value = '正在解压文件...'

    try {
      const selected = extractModal.value.selectedOnly
        ? Array.from(selectedPaths.value)
        : []

      const res = await runTool({
        action: 'extract',
        archivePath: archivePath.value,
        targetDir: extractModal.value.targetDir,
        selectedFiles: selected,
        overwrite: extractModal.value.overwrite,
      })

      const msg = `解压成功！共提取 ${res.extractedCount} 个文件 (跳过 ${res.skippedCount} 个已存在项)，耗时 ${res.durationMs}ms`
      statusMessage.value = msg
      extractModal.value.visible = false
      showToast(msg, 'success')
    } catch (err) {
      const msg = `解压失败: ${err.message || err}`
      extractModal.value.error = msg
      statusMessage.value = msg
      showToast(msg, 'error')
    } finally {
      extractModal.value.loading = false
    }
  }

  // 弹出选择解压目录
  async function selectExtractTargetDir() {
    try {
      const res = await runTool({
        action: 'select-dest-dir',
        defaultDir: extractModal.value.targetDir,
      })
      if (res && res.dirPath) {
        extractModal.value.targetDir = res.dirPath
      }
    } catch (err) {
      statusMessage.value = `选择目录失败: ${err.message || err}`
    }
  }

  // 打开新建压缩弹窗
  function promptCompress(initialSources = []) {
    const prefs = loadArchiverPrefs()
    const sources = mergeSourcePaths([], initialSources)
    let suggestedArchive = ''
    if (sources.length > 0) {
      const first = sources[0]
      const lastSlash = Math.max(first.lastIndexOf('/'), first.lastIndexOf('\\'))
      const baseName = lastSlash !== -1 ? first.slice(lastSlash + 1) : first
      const dir = lastSlash !== -1 ? first.slice(0, lastSlash) : ''
      const cleanName = baseName.replace(/\.[^/.]+$/, '') || baseName
      const ext = prefs.format === 'tar.gz' ? 'tar.gz' : prefs.format === 'tar' ? 'tar' : 'zip'
      suggestedArchive = dir ? `${dir}/${cleanName}.${ext}` : `${cleanName}.${ext}`
    }
    compressModal.value = {
      visible: true,
      sourcePaths: sources,
      archivePath: suggestedArchive,
      format: prefs.format,
      compressionLevel: prefs.compressionLevel,
      loading: false,
      error: '',
    }
  }

  function suggestCompressArchiveIfEmpty(addedPaths) {
    if (compressModal.value.archivePath || !addedPaths?.length) return
    const first = addedPaths[0]
    const lastSlash = Math.max(first.lastIndexOf('/'), first.lastIndexOf('\\'))
    const dir = lastSlash !== -1 ? first.slice(0, lastSlash) : ''
    const ext = compressModal.value.format === 'tar.gz' ? 'tar.gz' : compressModal.value.format === 'tar' ? 'tar' : 'zip'
    compressModal.value.archivePath = dir ? `${dir}/archive.${ext}` : `archive.${ext}`
  }

  // 选择并追加待压缩文件
  async function selectCompressSources() {
    try {
      const res = await runTool({
        action: 'select-compress-sources',
      })
      if (res && res.paths && res.paths.length > 0) {
        compressModal.value.sourcePaths = mergeSourcePaths(compressModal.value.sourcePaths, res.paths)
        compressModal.value.error = ''
        suggestCompressArchiveIfEmpty(res.paths)
      }
    } catch (err) {
      const msg = `选择待压缩文件失败: ${err.message || err}`
      compressModal.value.error = msg
      statusMessage.value = msg
    }
  }

  // 选择并追加待压缩文件夹
  async function selectCompressFolder() {
    try {
      const res = await runTool({
        action: 'select-compress-dir',
      })
      if (res && res.dirPath) {
        compressModal.value.sourcePaths = mergeSourcePaths(compressModal.value.sourcePaths, [res.dirPath])
        compressModal.value.error = ''
        suggestCompressArchiveIfEmpty([res.dirPath])
      }
    } catch (err) {
      const msg = `选择待压缩文件夹失败: ${err.message || err}`
      compressModal.value.error = msg
      statusMessage.value = msg
    }
  }

  function setCompressFormat(fmt) {
    compressModal.value.format = fmt
    compressModal.value.error = ''
    saveArchiverPrefs({ format: fmt })
    if (compressModal.value.archivePath) {
      compressModal.value.archivePath = replaceArchiveExt(compressModal.value.archivePath, fmt)
    }
  }

  function setCompressionLevel(level) {
    compressModal.value.compressionLevel = level
    saveArchiverPrefs({ compressionLevel: level })
  }

  // 弹出另存为新压缩包
  async function selectSaveArchive() {
    try {
      const res = await runTool({
        action: 'select-save-archive',
        defaultName: `archive.${compressModal.value.format}`,
        format: compressModal.value.format,
      })
      if (res && res.filePath) {
        compressModal.value.archivePath = res.filePath
        compressModal.value.error = ''
      }
    } catch (err) {
      const msg = `选择保存路径失败: ${err.message || err}`
      compressModal.value.error = msg
      statusMessage.value = msg
    }
  }

  // 执行压缩创建
  async function executeCompress() {
    if (!compressModal.value.archivePath || compressModal.value.sourcePaths.length === 0) return
    compressModal.value.loading = true
    compressModal.value.error = ''
    statusMessage.value = '正在打包并压缩文件...'

    try {
      const res = await runTool({
        action: 'compress',
        archivePath: compressModal.value.archivePath,
        sourcePaths: compressModal.value.sourcePaths,
        format: compressModal.value.format,
        compressionLevel: compressModal.value.compressionLevel,
      })

      const msg = `压缩打包成功！共打包 ${res.totalFiles} 个文件，压缩比 ${res.ratio}，耗时 ${res.durationMs}ms`
      statusMessage.value = msg
      compressModal.value.visible = false
      showToast(msg, 'success')

      // 自动打开新生成的压缩包
      await openArchive(res.archivePath)
    } catch (err) {
      const msg = `压缩创建失败: ${err.message || err}`
      compressModal.value.error = msg
      statusMessage.value = msg
      showToast(msg, 'error')
    } finally {
      compressModal.value.loading = false
    }
  }

  let previewSeq = 0

  function closePreview() {
    previewSeq++
    previewModal.value.visible = false
    previewModal.value.loading = false
  }

  // 在线即时预览压缩包内文件
  async function openPreview(entry) {
    if (!entry || entry.isDir) return
    const seq = ++previewSeq
    previewModal.value = {
      visible: true,
      entry,
      preview: null,
      loading: true,
      error: '',
    }

    try {
      const res = await runTool({
        action: 'read-preview',
        archivePath: archivePath.value,
        previewPath: entry.path,
      })
      if (seq !== previewSeq) return
      previewModal.value.preview = res
    } catch (err) {
      if (seq !== previewSeq) return
      previewModal.value.error = err.message || '预览读取失败'
    } finally {
      if (seq === previewSeq) {
        previewModal.value.loading = false
      }
    }
  }

  // 提取单个文件并直接使用代码与文件编辑器打开
  async function openInEditor(entry) {
    if (!entry || entry.isDir) return
    statusMessage.value = `正在解压并准备打开 ${entry.name}...`
    try {
      const res = await runTool({
        action: 'extract-temp',
        archivePath: archivePath.value,
        internalPath: entry.path,
      })
      if (res && res.filePath) {
        statusMessage.value = `已提取 ${entry.name}，正在通过代码与文件编辑器打开...`
        setPendingOpenFile(res.filePath)
        window.dispatchEvent(
          new CustomEvent('toolbox:open-tool', {
            detail: { id: 'code-editor', filePath: res.filePath },
          })
        )
        window.dispatchEvent(
          new CustomEvent('toolbox:code-editor-open-file', {
            detail: { filePath: res.filePath },
          })
        )
      } else {
        statusMessage.value = `提取文件失败：未返回解压路径`
      }
    } catch (err) {
      statusMessage.value = `提取打开失败: ${err.message || err}`
    }
  }

  // 检查并切换 Windows 资源管理器右键菜单注册
  async function checkContextMenuStatus() {
    try {
      const res = await runTool({ action: 'check-context-menu' })
      isContextMenuRegistered.value = Boolean(res?.registered)
    } catch {
      isContextMenuRegistered.value = false
    }
  }

  async function toggleContextMenuRegistration() {
    try {
      const action = isContextMenuRegistered.value ? 'unregister-context-menu' : 'register-context-menu'
      const res = await runTool({ action })
      await checkContextMenuStatus()
      const msg = res?.message || '操作成功'
      statusMessage.value = msg
      return msg
    } catch (err) {
      statusMessage.value = `右键菜单操作失败: ${err.message || err}`
      throw err
    }
  }

  return {
    // 状态
    archivePath,
    inspectData,
    currentDir,
    searchKeyword,
    selectedPaths,
    loading,
    statusMessage,
    isContextMenuRegistered,
    breadcrumbs,
    currentEntries,
    isAllSelected,
    isSearching,

    // 弹窗状态
    extractModal,
    compressModal,
    previewModal,

    // 导航与选择操作
    enterDir,
    navigateUp,
    navigateTo,
    toggleSelect,
    toggleSelectAll,
    clearSelection,

    // 核心异步动作
    openArchive,
    selectAndOpenArchive,
    reloadCurrentArchive,
    promptExtract,
    setExtractOverwrite,
    executeExtract,
    selectExtractTargetDir,
    promptCompress,
    selectCompressSources,
    selectCompressFolder,
    setCompressFormat,
    setCompressionLevel,
    selectSaveArchive,
    executeCompress,
    openPreview,
    closePreview,
    openInEditor,
    checkContextMenuStatus,
    toggleContextMenuRegistration,
  }
}

// 辅助方法：人性化文件大小格式化
export function formatBytes(bytes) {
  if (bytes === 0 || bytes === undefined || bytes === null) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${(bytes / Math.pow(k, i)).toFixed(i === 0 ? 0 : 1)} ${sizes[i]}`
}

