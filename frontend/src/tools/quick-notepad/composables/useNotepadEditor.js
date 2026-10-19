// 快捷记事本编辑输入防抖、撤销重做历史栈与 Markdown 渲染 Composable
import { computed, ref, watch } from 'vue'

export function useNotepadEditor({ state, activeFile, getNodeDisplayName, triggerSave, flushSave, editorTextarea, lineNumbersEl }) {
  // 计算编辑器的行数
  const lineCount = computed(() => {
    if (!activeFile.value) return 1
    const text = activeFile.value.content || ''
    return text ? text.split('\n').length : 1
  })

  // 行号单文本块渲染
  const lineNumbersText = computed(() => {
    const count = lineCount.value
    let res = ''
    for (let i = 1; i <= count; i++) {
      res += i + '\n'
    }
    return res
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

    h.redo.push({ content: currentContent, cursor: currentCursor })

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

    h.undo.push({ content: currentContent, cursor: currentCursor })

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

    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && !e.shiftKey) {
      e.preventDefault()
      undo()
      return
    }

    if (
      ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y') ||
      ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && e.shiftKey)
    ) {
      e.preventDefault()
      redo()
      return
    }

    if (e.key === 'Tab') {
      e.preventDefault()
      handleTabIndent(e.shiftKey)
      return
    }
  }

  // Tab 缩进支持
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
        modified = lines
          .map((line) => (line.startsWith('  ') ? line.slice(2) : line.startsWith(' ') ? line.slice(1) : line))
          .join('\n')
      } else {
        modified = lines.map((line) => tabSpaces + line).join('\n')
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

  // 文本输入事件
  function onEditorInput(e) {
    if (!activeFile.value) return
    const nodeId = activeFile.value.id
    const h = getFileHistory(nodeId)

    if (h && h.undo.length === 0) {
      h.undo.push({ content: activeFile.value.content, cursor: 0 })
      historyVersion.value++
    }

    clearTimeout(snapshotTimer)
    const isBreak =
      e?.data === ' ' || e?.data === '\n' || e?.inputType === 'insertLineBreak' || e?.inputType === 'insertFromPaste'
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

  // 快捷插入代码 / 模版
  function insertSnippet(type) {
    if (!activeFile.value) return
    const nodeId = activeFile.value.id
    const h = getFileHistory(nodeId)

    const currentContent = activeFile.value.content || ''
    const textarea = editorTextarea.value
    const start = textarea ? textarea.selectionStart : currentContent.length
    const end = textarea ? textarea.selectionEnd : currentContent.length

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

  // 同步行号滚动
  function syncScroll() {
    if (editorTextarea.value && lineNumbersEl.value) {
      lineNumbersEl.value.scrollTop = editorTextarea.value.scrollTop
    }
  }

  // 导出单个文件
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

  // Markdown 实时渲染
  function renderMarkdownHtml(mdText) {
    if (!mdText) return '<div class="empty-markdown">无正文内容</div>'

    let html = mdText
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')

    // Task Checklist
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

  const parsedMarkdownHtml = computed(() => {
    if (state.viewMode === 'edit') return ''
    return renderMarkdownHtml(activeFile.value?.content || '')
  })

  // 预览点击勾选框交互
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

  return {
    lineCount,
    lineNumbersText,
    breadcrumbPath,
    canUndo,
    canRedo,
    undo,
    redo,
    onEditorKeyDown,
    onEditorInput,
    insertSnippet,
    syncScroll,
    exportFile,
    parsedMarkdownHtml,
    onPreviewClick,
  }
}
