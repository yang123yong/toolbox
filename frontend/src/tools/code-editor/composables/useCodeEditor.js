// useCodeEditor.js: 代码与文件编辑器多标签状态与后端交互核心逻辑
import { ref, computed } from 'vue'
import { callRunTool, detectLanguageByExt, normalizeEditorLineEndings } from '../utils/codeEditorHelpers.js'
import { useCodeEditorTabClose } from './useCodeEditorTabClose.js'
import { useCodeEditorFolder } from './useCodeEditorFolder.js'

export function useCodeEditor(runner) {
  // 统计行数（逐字符扫描，避免 split/match 为超大文件分配临时数组）
  function countTextLines(text) {
    let lines = 1
    for (let i = 0; i < text.length; i++) {
      if (text.charCodeAt(i) === 10) lines++
    }
    return lines
  }

  // 内容 / 编码 / 换行符任一项与原值不同即视为有未保存修改
  function recomputeDirty(tab) {
    tab.isDirty =
      tab.content.length !== tab.originalContent.length ||
      tab.content !== tab.originalContent ||
      (tab.encoding || 'UTF-8') !== (tab.originalEncoding || 'UTF-8') ||
      (tab.lineEnding || 'CRLF') !== (tab.originalLineEnding || 'CRLF')
  }

  // 标签页列表
  const tabs = ref([])
  // 当前激活的标签页 ID
  const activeTabId = ref('')

  // 是否正在拖拽悬停 (全屏遮罩提示)
  const isDragging = ref(false)

  // 是否已注册到 Windows 资源管理器右键菜单
  const isContextMenuRegistered = ref(false)

  // 未保存关闭确认弹窗状态
  const unsavedModal = ref({
    visible: false,
    tab: null,
    pendingAction: null, // 'close' | 'closeOther' | 'closeRight' | 'closeAll' | 'reload'
    remainingIds: [],
    keepTabId: '',
  })

  // 当前激活标签对象
  const activeTab = computed(() => {
    return tabs.value.find((t) => t.id === activeTabId.value) || null
  })

  // 辅助状态提示
  function setStatus(text, status = 'ok') {
    if (runner?.state) {
      runner.state.status = status
      runner.state.statusText = text
    }
  }

  // 文件夹打开与文件树浏览
  const folder = useCodeEditorFolder({ activeTab, setStatus })

  // 查找最小未使用的未命名序号 (未命名-1, 未命名-2...)，杜绝无节制数字累加
  function getNextUntitledName() {
    const existingNums = new Set()
    for (const t of tabs.value) {
      const m = t.name.match(/^未命名-(\d+)\.txt$/)
      if (m) existingNums.add(parseInt(m[1], 10))
    }
    let n = 1
    while (existingNums.has(n)) {
      n++
    }
    return `未命名-${n}.txt`
  }

  // 1. 新建空白标签页
  function newTab() {
    const name = getNextUntitledName()
    const newId = `tab_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
    const tab = {
      id: newId,
      filePath: '',
      name,
      ext: '.txt',
      content: '',
      originalContent: '',
      encoding: 'UTF-8',
      originalEncoding: 'UTF-8',
      lineEnding: 'CRLF',
      originalLineEnding: 'CRLF',
      size: 0,
      modTime: '',
      readOnly: false,
      isDirty: false,
      isNew: true,
      cursor: { line: 1, col: 1, selectedLength: 0 },
      totalLines: 1,
      totalChars: 0,
      language: 'plaintext',
      reloadVersion: 0,
    }
    tabs.value.push(tab)
    activeTabId.value = newId
    setStatus(`已新建 ${name}`)
    return tab
  }

  // 2. 打开系统文件对话框并加载
  async function openFileDialog() {
    try {
      setStatus('请在弹出的系统对话框中选择文件...', 'running')
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'select-file',
          filePath: activeTab.value?.filePath || '',
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      if (res?.filePath) {
        await openFile(res.filePath)
      } else {
        setStatus('已取消选择文件')
      }
    } catch (err) {
      setStatus(err.message || '打开文件失败', 'error')
    }
  }

  // 3. 按绝对路径打开文件
  async function openFile(filePath) {
    if (!filePath) return
    const cleanP = filePath.replace(/\\/g, '/').toLowerCase()
    const existing = tabs.value.find((t) => t.filePath && t.filePath.replace(/\\/g, '/').toLowerCase() === cleanP)
    if (existing) {
      activeTabId.value = existing.id
      setStatus(`已切换至 ${existing.name}`)
      return existing
    }

    try {
      setStatus(`正在读取 ${filePath}...`, 'running')
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'open-file',
          filePath,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      if (!res) throw new Error('后端未返回文件数据')

      // 并发打开同一文件（如双击文件树）时复用先完成的标签，避免重复标签页
      const duplicated = tabs.value.find(
        (t) => t.filePath && t.filePath.replace(/\\/g, '/').toLowerCase() === cleanP
      )
      if (duplicated) {
        activeTabId.value = duplicated.id
        setStatus(`已切换至 ${duplicated.name}`)
        return duplicated
      }

      const isBinary = Boolean(res.isBinary)
      const isReadOnly = Boolean(res.readOnly) || isBinary
      const newId = `tab_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
      const normalizedContent = normalizeEditorLineEndings(res.content || '')
      const encoding = res.encoding || 'UTF-8'
      const lineEnding = res.lineEnding || 'CRLF'
      const tab = {
        id: newId,
        filePath: res.path,
        name: res.name,
        ext: res.ext,
        content: normalizedContent,
        originalContent: normalizedContent,
        encoding,
        originalEncoding: encoding,
        lineEnding,
        originalLineEnding: lineEnding,
        size: res.size || 0,
        modTime: res.modTime || '',
        readOnly: isReadOnly,
        isBinary,
        isDirty: false,
        isNew: false,
        cursor: { line: 1, col: 1, selectedLength: 0 },
        totalLines: res.totalLines || 1,
        totalChars: normalizedContent.length,
        language: detectLanguageByExt(res.ext, res.name),
        reloadVersion: 0,
      }

      // 如果当前只有一个新开且未做任何修改的未命名标签，则直接替换它
      if (tabs.value.length === 1 && tabs.value[0].isNew && !tabs.value[0].isDirty && tabs.value[0].content === '') {
        tabs.value = [tab]
      } else {
        tabs.value.push(tab)
      }

      activeTabId.value = newId
      if (isBinary) {
        setStatus(`检测到二进制文件 ${res.name}，已自动开启只读保护`, 'error')
      } else if (isReadOnly) {
        setStatus(`已打开 ${res.name}（只读文件）`)
      } else {
        setStatus(`已成功打开 ${res.name}`)
      }
      return tab
    } catch (err) {
      setStatus(err.message || '打开文件失败', 'error')
      throw err
    }
  }

  // 批量打开文件 (拖拽支持)
  async function openFiles(filePaths) {
    if (!Array.isArray(filePaths) || filePaths.length === 0) return
    for (const p of filePaths) {
      try {
        await openFile(p)
      } catch (e) {
        console.error('打开文件失败:', p, e)
      }
    }
  }

  // 4. 保存当前文件
  let isSaving = false

  async function saveActiveFile() {
    if (isSaving) return false
    const tab = activeTab.value
    if (!tab) return false

    if (tab.readOnly) {
      setStatus('当前文件处于只读保护模式，请先切换为“编辑”或使用“另存为”', 'error')
      return false
    }

    // 如果是新建未保存过文件，触发另存为
    if (tab.isNew || !tab.filePath) {
      return await saveActiveFileAs()
    }

    isSaving = true
    // 快照保存时的内容与编码：保存期间用户继续输入不会被误判为已保存
    const contentToSave = tab.content
    const encodingToSave = tab.encoding
    const lineEndingToSave = tab.lineEnding
    try {
      setStatus(`正在保存 ${tab.name}...`, 'running')
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'save-file',
          filePath: tab.filePath,
          content: contentToSave,
          encoding: encodingToSave,
          lineEnding: lineEndingToSave,
          create: false,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      tab.originalContent = contentToSave
      tab.originalEncoding = encodingToSave
      tab.originalLineEnding = lineEndingToSave
      recomputeDirty(tab)
      tab.size = res?.size || contentToSave.length
      tab.modTime = res?.modTime || ''
      setStatus(`已保存 ${tab.name}`)
      return true
    } catch (err) {
      setStatus(err.message || '保存文件失败', 'error')
      return false
    } finally {
      isSaving = false
    }
  }

  // 5. 另存为
  async function saveActiveFileAs() {
    if (isSaving) return false
    const tab = activeTab.value
    if (!tab) return false

    isSaving = true
    const contentToSave = tab.content
    const encodingToSave = tab.encoding
    const lineEndingToSave = tab.lineEnding
    try {
      setStatus('请在弹出的系统对话框中选择保存位置...', 'running')
      // 已打开的文件默认定位到当前文件所在目录，新建文件交给系统默认目录
      const currentPath = tab.filePath || ''
      const sepIdx = Math.max(currentPath.lastIndexOf('\\'), currentPath.lastIndexOf('/'))
      const defaultDir = sepIdx > 0 ? currentPath.slice(0, sepIdx) : ''
      const selRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'select-save-path',
          defaultDir,
          defaultName: tab.name,
        })
      )
      const sel = typeof selRaw === 'string' ? JSON.parse(selRaw) : selRaw
      if (!sel?.filePath) {
        setStatus('已取消另存为')
        return false
      }

      const savePath = sel.filePath
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'save-file',
          filePath: savePath,
          content: contentToSave,
          encoding: encodingToSave,
          lineEnding: lineEndingToSave,
          create: true,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      const baseName = savePath.replace(/\\/g, '/').split('/').pop() || savePath
      const ext = baseName.includes('.') ? '.' + baseName.split('.').pop() : ''

      tab.filePath = savePath
      tab.name = baseName
      tab.ext = ext
      tab.isNew = false
      tab.readOnly = false
      tab.isBinary = false
      tab.originalContent = contentToSave
      tab.originalEncoding = encodingToSave
      tab.originalLineEnding = lineEndingToSave
      recomputeDirty(tab)
      tab.size = res?.size || contentToSave.length
      tab.modTime = res?.modTime || ''
      tab.language = detectLanguageByExt(ext, baseName)

      setStatus(`已成功保存至 ${baseName}`)
      return true
    } catch (err) {
      setStatus(err.message || '另存为失败', 'error')
      return false
    } finally {
      isSaving = false
    }
  }

  // 6. 从磁盘重新加载当前文件
  async function reloadActiveFile() {
    const tab = activeTab.value
    if (!tab || !tab.filePath) return

    if (tab.isDirty) {
      unsavedModal.value = {
        visible: true,
        tab,
        pendingAction: 'reload',
        remainingIds: [],
        keepTabId: tab.id,
      }
      return
    }

    try {
      setStatus(`正在重新加载 ${tab.name}...`, 'running')
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'open-file',
          filePath: tab.filePath,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      const isBinary = Boolean(res.isBinary)
      const normalizedContent = normalizeEditorLineEndings(res.content || '')
      const encoding = res.encoding || tab.encoding
      const lineEnding = res.lineEnding || tab.lineEnding
      tab.content = normalizedContent
      tab.originalContent = normalizedContent
      tab.encoding = encoding
      tab.originalEncoding = encoding
      tab.lineEnding = lineEnding
      tab.originalLineEnding = lineEnding
      tab.size = res.size || 0
      tab.modTime = res.modTime || ''
      tab.isBinary = isBinary
      tab.readOnly = Boolean(res.readOnly) || isBinary
      tab.isDirty = false
      tab.totalChars = normalizedContent.length
      tab.totalLines = res.totalLines || countTextLines(normalizedContent)
      tab.reloadVersion = (tab.reloadVersion || 0) + 1
      setStatus(isBinary ? `已重载 ${tab.name}（二进制只读保护）` : `已重载 ${tab.name}`)
    } catch (err) {
      setStatus(err.message || '重载文件失败', 'error')
    }
  }

  // 7. 关闭标签页与批量队列处理
  const {
    requestCloseTab,
    doCloseTab,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    handleUnsavedModalChoice,
    toggleActiveTabReadOnly,
  } = useCodeEditorTabClose({
    tabs,
    activeTabId,
    activeTab,
    unsavedModal,
    setStatus,
    newTab,
    saveActiveFile,
    reloadActiveFile,
  })

  // 11. 更新标签文本内容 (由 CodeMirror DocChange 触发)
  function updateTabContent(tabId, newContent, totalLines) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab) return
    tab.content = newContent
    // 先比长度再比内容，避免每次按键都对整份大文件做无谓的全量比较
    recomputeDirty(tab)
    tab.totalChars = newContent.length
    tab.totalLines = typeof totalLines === 'number' ? totalLines : countTextLines(newContent)
  }

  // 12. 切换当前标签的编码
  async function setTabEncoding(tabId, newEncoding) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab || tab.encoding === newEncoding) return
    tab.encoding = newEncoding
    recomputeDirty(tab)
    setStatus(`编码已切换为 ${newEncoding}（保存后将以此编码写入磁盘）`)
  }

  // 13. 切换当前标签的换行符
  function setTabLineEnding(tabId, newLineEnding) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab || tab.lineEnding === newLineEnding) return
    tab.lineEnding = newLineEnding
    recomputeDirty(tab)
    setStatus(`换行符已切换为 ${newLineEnding}（保存后将生效）`)
  }

  // 14. 切换语法语言
  function setTabLanguage(tabId, lang) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab) return
    tab.language = lang
  }

  // 15. 检查并切换 Windows 资源管理器右键菜单注册
  async function checkContextMenuStatus() {
    try {
      const resRaw = await callRunTool('code-editor', JSON.stringify({ action: 'check-context-menu' }))
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      isContextMenuRegistered.value = Boolean(res?.registered)
    } catch {
      isContextMenuRegistered.value = false
    }
  }

  async function toggleContextMenuRegistration() {
    try {
      const action = isContextMenuRegistered.value ? 'unregister-context-menu' : 'register-context-menu'
      const resRaw = await callRunTool('code-editor', JSON.stringify({ action }))
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      await checkContextMenuStatus()
      const msg = res?.message || '操作成功'
      setStatus(msg)
      return msg
    } catch (err) {
      setStatus(err.message || '右键菜单操作失败', 'error')
      throw err
    }
  }

  // 初始化：若无标签则新建一个
  if (tabs.value.length === 0) {
    newTab()
  }

  return {
    tabs,
    activeTabId,
    activeTab,
    isDragging,
    unsavedModal,
    isContextMenuRegistered,
    newTab,
    openFileDialog,
    openFile,
    openFiles,
    saveActiveFile,
    saveActiveFileAs,
    reloadActiveFile,
    requestCloseTab,
    doCloseTab,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    handleUnsavedModalChoice,
    updateTabContent,
    setTabEncoding,
    setTabLineEnding,
    setTabLanguage,
    toggleActiveTabReadOnly,
    detectLanguageByExt,
    checkContextMenuStatus,
    toggleContextMenuRegistration,
    ...folder,
  }
}
