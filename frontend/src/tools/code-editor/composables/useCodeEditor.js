// useCodeEditor.js: 代码与文件编辑器多标签状态与后端交互核心逻辑
import { ref, computed } from 'vue'

async function callRunTool(toolId, payloadStr) {
  if (globalThis.window?.go?.main?.App?.RunTool) {
    return await globalThis.window.go.main.App.RunTool(toolId, payloadStr)
  }
  try {
    const { RunTool } = await import('@wailsjs/go/main/App')
    return await RunTool(toolId, payloadStr)
  } catch (e) {
    throw new Error('未连接到桌面主程序: ' + e.message)
  }
}

export function useCodeEditor(runner) {
  // 标签页列表
  const tabs = ref([])
  // 当前激活的标签页 ID
  const activeTabId = ref('')
  // 新建未命名文件计数器
  let untitledCounter = 1

  // 是否正在拖拽悬停 (全屏遮罩提示)
  const isDragging = ref(false)

  // 未保存关闭确认弹窗状态
  const unsavedModal = ref({
    visible: false,
    tab: null,
    pendingAction: null, // 'close' | 'closeOther' | 'closeAll' | 'reload'
  })

  // 当前激活标签对象
  const activeTab = computed(() => {
    return tabs.value.find((t) => t.id === activeTabId.value) || null
  })

  // 根据文件后缀猜测语言
  function detectLanguageByExt(ext) {
    const e = (ext || '').toLowerCase().replace(/^\./, '')
    switch (e) {
      case 'js':
      case 'jsx':
      case 'mjs':
      case 'cjs':
      case 'ts':
      case 'tsx':
        return 'javascript'
      case 'py':
      case 'pyw':
        return 'python'
      case 'json':
        return 'json'
      case 'html':
      case 'htm':
      case 'vue':
        return 'html'
      case 'css':
      case 'scss':
      case 'less':
        return 'css'
      case 'md':
      case 'markdown':
        return 'markdown'
      case 'sql':
        return 'sql'
      case 'go':
        return 'go'
      case 'xml':
      case 'svg':
        return 'xml'
      case 'yaml':
      case 'yml':
        return 'yaml'
      case 'sh':
      case 'bash':
      case 'zsh':
        return 'shell'
      case 'ini':
      case 'conf':
      case 'env':
        return 'ini'
      default:
        return 'plaintext'
    }
  }

  // 1. 新建空白标签页
  function newTab() {
    const name = `未命名-${untitledCounter++}.txt`
    const newId = `tab_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
    const tab = {
      id: newId,
      filePath: '',
      name,
      ext: '.txt',
      content: '',
      originalContent: '',
      encoding: 'UTF-8',
      lineEnding: 'CRLF',
      size: 0,
      modTime: '',
      readOnly: false,
      isDirty: false,
      isNew: true,
      cursor: { line: 1, col: 1, selectedLength: 0 },
      totalLines: 1,
      totalChars: 0,
      language: 'plaintext',
    }
    tabs.value.push(tab)
    activeTabId.value = newId
    return tab
  }

  // 2. 打开系统文件对话框并加载
  async function openFileDialog() {
    try {
      runner.start('打开文件...')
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
      }
      runner.success('文件已就绪')
    } catch (err) {
      runner.fail(err.message || '打开文件失败')
    }
  }

  // 3. 按绝对路径打开文件
  async function openFile(filePath) {
    if (!filePath) return
    // 检查是否已经在打开标签中
    const existing = tabs.value.find((t) => t.filePath && t.filePath.toLowerCase() === filePath.toLowerCase())
    if (existing) {
      activeTabId.value = existing.id
      return existing
    }

    try {
      runner.start(`正在读取 ${filePath}...`)
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'open-file',
          filePath,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      if (!res) throw new Error('后端未返回文件数据')

      const newId = `tab_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`
      const tab = {
        id: newId,
        filePath: res.path,
        name: res.name,
        ext: res.ext,
        content: res.content || '',
        originalContent: res.content || '',
        encoding: res.encoding || 'UTF-8',
        lineEnding: res.lineEnding || 'CRLF',
        size: res.size || 0,
        modTime: res.modTime || '',
        readOnly: Boolean(res.readOnly),
        isDirty: false,
        isNew: false,
        cursor: { line: 1, col: 1, selectedLength: 0 },
        totalLines: res.totalLines || 1,
        totalChars: (res.content || '').length,
        language: detectLanguageByExt(res.ext),
      }

      // 如果当前只有一个新开且未做任何修改的未命名标签，则直接替换它
      if (tabs.value.length === 1 && tabs.value[0].isNew && !tabs.value[0].isDirty && tabs.value[0].content === '') {
        tabs.value = [tab]
      } else {
        tabs.value.push(tab)
      }

      activeTabId.value = newId
      runner.success(`已打开 ${res.name}`)
      return tab
    } catch (err) {
      runner.fail(err.message || '打开文件失败')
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
  async function saveActiveFile() {
    const tab = activeTab.value
    if (!tab) return

    // 如果是新建未保存过文件，触发另存为
    if (tab.isNew || !tab.filePath) {
      return await saveActiveFileAs()
    }

    try {
      runner.start(`正在保存 ${tab.name}...`)
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'save-file',
          filePath: tab.filePath,
          content: tab.content,
          encoding: tab.encoding,
          lineEnding: tab.lineEnding,
          create: false,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      tab.originalContent = tab.content
      tab.isDirty = false
      tab.size = res?.size || tab.content.length
      tab.modTime = res?.modTime || ''
      runner.success(`已保存 ${tab.name}`)
      return true
    } catch (err) {
      runner.fail(err.message || '保存文件失败')
      return false
    }
  }

  // 5. 另存为
  async function saveActiveFileAs() {
    const tab = activeTab.value
    if (!tab) return false

    try {
      runner.start('请选择保存路径...')
      const selRaw = await RunTool(
        'code-editor',
        JSON.stringify({
          action: 'select-save-path',
          defaultDir: tab.filePath ? '' : '',
          defaultName: tab.name,
        })
      )
      const sel = typeof selRaw === 'string' ? JSON.parse(selRaw) : selRaw
      if (!sel?.filePath) {
        runner.idle('已取消另存为')
        return false
      }

      const savePath = sel.filePath
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'save-file',
          filePath: savePath,
          content: tab.content,
          encoding: tab.encoding,
          lineEnding: tab.lineEnding,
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
      tab.originalContent = tab.content
      tab.isDirty = false
      tab.size = res?.size || tab.content.length
      tab.modTime = res?.modTime || ''
      tab.language = detectLanguageByExt(ext)

      runner.success(`已成功保存至 ${baseName}`)
      return true
    } catch (err) {
      runner.fail(err.message || '另存为失败')
      return false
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
      }
      return
    }

    try {
      runner.start(`正在重新加载 ${tab.name}...`)
      const resRaw = await callRunTool(
        'code-editor',
        JSON.stringify({
          action: 'open-file',
          filePath: tab.filePath,
        })
      )
      const res = typeof resRaw === 'string' ? JSON.parse(resRaw) : resRaw
      tab.content = res.content || ''
      tab.originalContent = res.content || ''
      tab.encoding = res.encoding || tab.encoding
      tab.lineEnding = res.lineEnding || tab.lineEnding
      tab.size = res.size || 0
      tab.modTime = res.modTime || ''
      tab.isDirty = false
      runner.success(`已重载 ${tab.name}`)
    } catch (err) {
      runner.fail(err.message || '重载文件失败')
    }
  }

  // 7. 关闭标签页逻辑
  function requestCloseTab(tabId) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab) return

    if (tab.isDirty) {
      unsavedModal.value = {
        visible: true,
        tab,
        pendingAction: 'close',
      }
      return
    }

    doCloseTab(tabId)
  }

  function doCloseTab(tabId) {
    const idx = tabs.value.findIndex((t) => t.id === tabId)
    if (idx === -1) return

    tabs.value.splice(idx, 1)

    // 如果关闭的是当前激活页
    if (activeTabId.value === tabId) {
      if (tabs.value.length > 0) {
        const nextIdx = Math.min(idx, tabs.value.length - 1)
        activeTabId.value = tabs.value[nextIdx].id
      } else {
        // 如果全部关掉了，默认打开一个新的空白页
        newTab()
      }
    }
  }

  // 8. 关闭其他标签页
  function closeOtherTabs(tabId) {
    const dirtyOther = tabs.value.find((t) => t.id !== tabId && t.isDirty)
    if (dirtyOther) {
      unsavedModal.value = {
        visible: true,
        tab: dirtyOther,
        pendingAction: 'closeOther',
      }
      return
    }
    tabs.value = tabs.value.filter((t) => t.id === tabId)
    activeTabId.value = tabId
  }

  // 9. 关闭右侧所有标签页
  function closeTabsToRight(tabId) {
    const idx = tabs.value.findIndex((t) => t.id === tabId)
    if (idx === -1) return
    const rightTabs = tabs.value.slice(idx + 1)
    const dirtyRight = rightTabs.find((t) => t.isDirty)
    if (dirtyRight) {
      unsavedModal.value = {
        visible: true,
        tab: dirtyRight,
        pendingAction: 'closeRight',
      }
      return
    }
    tabs.value = tabs.value.slice(0, idx + 1)
    if (!tabs.value.some((t) => t.id === activeTabId.value)) {
      activeTabId.value = tabId
    }
  }

  // 10. 关闭所有标签页
  function closeAllTabs() {
    const dirtyTab = tabs.value.find((t) => t.isDirty)
    if (dirtyTab) {
      unsavedModal.value = {
        visible: true,
        tab: dirtyTab,
        pendingAction: 'closeAll',
      }
      return
    }
    tabs.value = []
    newTab()
  }

  // 处理未保存关闭弹窗选择
  async function handleUnsavedModalChoice(choice) {
    const { tab, pendingAction } = unsavedModal.value
    unsavedModal.value.visible = false
    if (!tab) return

    if (choice === 'cancel') {
      return
    }

    if (choice === 'save') {
      activeTabId.value = tab.id
      const ok = await saveActiveFile()
      if (!ok) return // 保存失败则不继续关闭
    }

    // choice === 'discard' 或保存成功后执行原动作
    if (pendingAction === 'close') {
      doCloseTab(tab.id)
    } else if (pendingAction === 'reload') {
      tab.isDirty = false
      await reloadActiveFile()
    } else if (pendingAction === 'closeOther') {
      tabs.value = tabs.value.filter((t) => t.id === tab.id || (t.isDirty && t.id !== tab.id))
      doCloseTab(tab.id)
    } else if (pendingAction === 'closeAll') {
      doCloseTab(tab.id)
      if (tabs.value.length > 0) {
        closeAllTabs()
      }
    }
  }

  // 11. 更新标签文本内容 (由 CodeMirror DocChange 触发)
  function updateTabContent(tabId, newContent) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab) return
    tab.content = newContent
    tab.isDirty = newContent !== tab.originalContent
    tab.totalChars = newContent.length
    tab.totalLines = (newContent.match(/\n/g) || []).length + 1
  }

  // 12. 切换当前标签的编码
  async function setTabEncoding(tabId, newEncoding) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab || tab.encoding === newEncoding) return
    tab.encoding = newEncoding
    // 标记未保存
    tab.isDirty = true
    runner.info(`编码已切换为 ${newEncoding}（保存后将以此编码写入）`)
  }

  // 13. 切换当前标签的换行符
  function setTabLineEnding(tabId, newLineEnding) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab || tab.lineEnding === newLineEnding) return
    tab.lineEnding = newLineEnding
    tab.isDirty = true
    runner.info(`换行符已切换为 ${newLineEnding}（保存后将生效）`)
  }

  // 14. 切换语法语言
  function setTabLanguage(tabId, lang) {
    const tab = tabs.value.find((t) => t.id === tabId)
    if (!tab) return
    tab.language = lang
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
    detectLanguageByExt,
  }
}
