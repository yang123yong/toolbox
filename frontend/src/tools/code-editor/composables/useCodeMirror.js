// useCodeMirror.js: CodeMirror 6 编辑器视图实例管理与多语言/主题/动作调度
import { ref, markRaw } from 'vue'
import { EditorView, basicSetup } from 'codemirror'
import { EditorState, Compartment } from '@codemirror/state'
import { keymap } from '@codemirror/view'
import { StreamLanguage } from '@codemirror/language'
import { indentWithTab, undo, redo } from '@codemirror/commands'
import { search, SearchQuery, setSearchQuery, findNext, findPrevious, replaceNext, replaceAll } from '@codemirror/search'
import { oneDark } from '@codemirror/theme-one-dark'
import { loadCodeEditorPrefs, saveCodeEditorPrefs } from '../utils/codeEditorPrefs.js'
import { normalizeEditorLineEndings } from '../utils/codeEditorHelpers.js'

// 语言包按需动态加载：打开编辑器时只加载基础能力，切换到对应语言时再拉取语法包
const LANGUAGE_MODULES = {
  javascript: { load: () => import('@codemirror/lang-javascript'), create: (mod) => mod.javascript() },
  python: { load: () => import('@codemirror/lang-python'), create: (mod) => mod.python() },
  json: { load: () => import('@codemirror/lang-json'), create: (mod) => mod.json() },
  html: { load: () => import('@codemirror/lang-html'), create: (mod) => mod.html() },
  css: { load: () => import('@codemirror/lang-css'), create: (mod) => mod.css() },
  markdown: { load: () => import('@codemirror/lang-markdown'), create: (mod) => mod.markdown() },
  sql: { load: () => import('@codemirror/lang-sql'), create: (mod) => mod.sql() },
  go: { load: () => import('@codemirror/lang-go'), create: (mod) => mod.go() },
  yaml: { load: () => import('@codemirror/lang-yaml'), create: (mod) => mod.yaml() },
  shell: {
    load: () => import('@codemirror/legacy-modes/mode/shell'),
    create: (mod) => StreamLanguage.define(mod.shell),
  },
  ini: {
    load: () => import('@codemirror/legacy-modes/mode/properties'),
    create: (mod) => StreamLanguage.define(mod.properties),
  },
  toml: {
    load: () => import('@codemirror/legacy-modes/mode/toml'),
    create: (mod) => StreamLanguage.define(mod.toml),
  },
  dockerfile: {
    load: () => import('@codemirror/legacy-modes/mode/dockerfile'),
    create: (mod) => StreamLanguage.define(mod.dockerFile),
  },
  nginx: {
    load: () => import('@codemirror/legacy-modes/mode/nginx'),
    create: (mod) => StreamLanguage.define(mod.nginx),
  },
  log: {
    load: () => import('../utils/codeEditorLogLanguage.js'),
    create: (mod) => mod.logLanguageSupport(),
  },
}

const LANGUAGE_ALIASES = {
  javascript: 'javascript',
  typescript: 'javascript',
  js: 'javascript',
  ts: 'javascript',
  python: 'python',
  py: 'python',
  json: 'json',
  html: 'html',
  vue: 'html',
  xml: 'html',
  svg: 'html',
  css: 'css',
  scss: 'css',
  less: 'css',
  markdown: 'markdown',
  md: 'markdown',
  sql: 'sql',
  go: 'go',
  golang: 'go',
  yaml: 'yaml',
  yml: 'yaml',
  shell: 'shell',
  bash: 'shell',
  sh: 'shell',
  zsh: 'shell',
  ini: 'ini',
  properties: 'ini',
  conf: 'ini',
  env: 'ini',
  dotenv: 'ini',
  toml: 'toml',
  dockerfile: 'dockerfile',
  docker: 'dockerfile',
  nginx: 'nginx',
  log: 'log',
  logs: 'log',
}

const loadedLanguageExtensions = new Map()
const loadingLanguagePromises = new Map()

function resolveLanguageKey(lang) {
  return LANGUAGE_ALIASES[String(lang || '').toLowerCase()] || ''
}

function escapeRegExp(text) {
  return String(text).replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

const NON_ASCII_WORD_RE = /[\u00df\u0587\u0590-\u05f4\u0600-\u06ff\u3040-\u309f\u30a0-\u30ff\u3400-\u4db5\u4e00-\u9fcc\uac00-\ud7af]/

function isWordCharAt(text, index) {
  if (index < 0 || index >= text.length) return false
  const ch = text[index]
  if (/\w/.test(ch)) return true
  if (ch.charCodeAt(0) < 0x80) return false
  return ch.toUpperCase() !== ch.toLowerCase() || NON_ASCII_WORD_RE.test(ch)
}

function loadLanguageExtension(lang) {
  const key = resolveLanguageKey(lang)
  if (!key) return Promise.resolve([])
  if (loadedLanguageExtensions.has(key)) return Promise.resolve(loadedLanguageExtensions.get(key))
  let promise = loadingLanguagePromises.get(key)
  if (!promise) {
    const mod = LANGUAGE_MODULES[key]
    promise = mod.load()
      .then((loaded) => {
        const extension = mod.create(loaded)
        loadedLanguageExtensions.set(key, extension)
        loadingLanguagePromises.delete(key)
        return extension
      })
      .catch(() => {
        // 加载失败时回退为纯文本，并允许后续再次尝试加载
        loadingLanguagePromises.delete(key)
        return []
      })
    loadingLanguagePromises.set(key, promise)
  }
  return promise
}

export function useCodeMirror(options = {}) {
  let view = null
  let languageToken = 0
  let lastQuery = null
  const isLineWrapping = ref(loadCodeEditorPrefs().isLineWrapping)
  const isReadOnly = ref(false)
  const currentLanguage = ref('plaintext')
  const currentTheme = ref('dark')

  // CodeMirror 动态配置隔间 (Compartments)
  const themeCompartment = new Compartment()
  const languageCompartment = new Compartment()
  const wrapCompartment = new Compartment()
  const readOnlyCompartment = new Compartment()

  // 异步应用语言语法扩展：仅当编辑器实例与目标语言仍为最新时生效，避免快速切换竞态
  function applyLanguage(lang) {
    const token = ++languageToken
    currentLanguage.value = lang || 'plaintext'
    if (!view) return
    loadLanguageExtension(lang).then((extension) => {
      if (!view || token !== languageToken) return
      view.dispatch({ effects: languageCompartment.reconfigure(extension) })
    })
  }

  // 基础浅色高亮主题定制
  const lightEditorTheme = EditorView.theme({
    '&': {
      backgroundColor: 'var(--bg-primary, #ffffff)',
      color: 'var(--text, #1e293b)',
      height: '100%',
      fontSize: '13px',
      fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace",
    },
    '.cm-content': {
      caretColor: 'var(--primary, #2563eb)',
      lineHeight: '1.6',
      padding: '4px 0',
    },
    '.cm-gutters': {
      backgroundColor: 'var(--bg-secondary, #f8fafc)',
      color: 'var(--text-muted, #94a3b8)',
      borderRight: '1px solid var(--border-color, #e2e8f0)',
      paddingRight: '4px',
    },
    '.cm-activeLine': {
      backgroundColor: 'rgba(37, 99, 235, 0.05)',
    },
    '.cm-activeLineGutter': {
      backgroundColor: 'rgba(37, 99, 235, 0.1)',
      color: 'var(--text, #1e293b)',
    },
    '.cm-selectionBackground, ::selection': {
      backgroundColor: 'rgba(37, 99, 235, 0.2) !important',
    },
    '.cm-cursor': {
      borderLeftColor: 'var(--primary, #2563eb)',
    },
    '.cm-searchMatch': {
      backgroundColor: 'rgba(245, 158, 11, 0.35)',
      borderRadius: '2px',
    },
    '.cm-searchMatch.cm-searchMatch-selected': {
      backgroundColor: '#f59e0b',
      color: '#ffffff',
    },
  }, { dark: false })

  const darkEditorTheme = [
    oneDark,
    EditorView.theme({
      '&': {
        height: '100%',
        fontSize: '13px',
        fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace",
      },
      '.cm-content': {
        lineHeight: '1.6',
        padding: '4px 0',
      },
      '.cm-gutters': {
        backgroundColor: '#0d1117',
        color: '#6e7681',
        borderRight: '1px solid #30363d',
      },
      '.cm-activeLine': {
        backgroundColor: 'rgba(56, 139, 253, 0.1)',
      },
      '.cm-activeLineGutter': {
        backgroundColor: 'rgba(56, 139, 253, 0.15)',
        color: '#e6edf3',
      },
      '.cm-searchMatch': {
        backgroundColor: 'rgba(245, 158, 11, 0.35)',
        borderRadius: '2px',
      },
      '.cm-searchMatch.cm-searchMatch-selected': {
        backgroundColor: '#f59e0b',
        color: '#ffffff',
      },
    }, { dark: true })
  ]

  // 文档/选区变更监听（每个 EditorState 都复用同一实例）
  const updateListener = EditorView.updateListener.of((update) => {
    // 1. 文档修改同步回调（setDoc 通过 view.setState 重建状态，不会触发此监听）
    if (update.docChanged && options.onDocChange) {
      options.onDocChange(update.state.doc.toString(), update.state.doc.lines)
    }
    // 2. 光标与选区变化同步回调
    if ((update.selectionSet || update.docChanged) && options.onCursorChange) {
      const sel = update.state.selection.main
      const line = update.state.doc.lineAt(sel.head)
      const col = sel.head - line.from + 1
      const selectedLength = Math.abs(sel.to - sel.from)
      options.onCursorChange({
        line: line.number,
        col,
        selectedLength,
      })
    }
  })

  // 构造编辑器扩展列表（init 与 setDoc 重建状态时共用，保证主题/换行/只读隔间一致）
  function buildExtensions() {
    return [
      basicSetup,
      search(), // 启用底层查找逻辑，但不调用自带的丑陋表单
      keymap.of([
        indentWithTab,
        { key: 'Mod-s', run: () => { options.onSave && options.onSave(); return true } },
        { key: 'Mod-o', run: () => { options.onOpen && options.onOpen(); return true } },
        { key: 'Mod-n', run: () => { options.onNew && options.onNew(); return true } },
        { key: 'Mod-f', run: () => { options.onSearch && options.onSearch(); return true } },
      ]),
      themeCompartment.of(currentTheme.value === 'dark' ? darkEditorTheme : lightEditorTheme),
      languageCompartment.of([]),
      wrapCompartment.of(isLineWrapping.value ? EditorView.lineWrapping : []),
      readOnlyCompartment.of(EditorState.readOnly.of(isReadOnly.value)),
      updateListener,
    ]
  }

  // 初始化 CodeMirror
  function init(containerEl, initialDoc = '', config = {}) {
    if (!containerEl) return
    destroy()

    const initialLang = config.language || 'plaintext'
    const initialReadOnly = Boolean(config.readOnly)
    const initialTheme = config.isDark ? 'dark' : 'light'

    currentLanguage.value = initialLang
    isReadOnly.value = initialReadOnly
    currentTheme.value = initialTheme

    const startState = EditorState.create({
      doc: normalizeEditorLineEndings(initialDoc),
      extensions: buildExtensions(),
    })

    view = markRaw(new EditorView({
      state: startState,
      parent: containerEl,
    }))
    applyLanguage(initialLang)
  }

  // 销毁实例
  function destroy() {
    languageToken++
    if (view) {
      view.destroy()
      view = null
    }
  }

  // 记录当前滚动位置（可见首行行号或是否位于底部），供重建状态后恢复
  function captureScrollState() {
    if (!view) return null
    const scroller = view.scrollDOM
    if (!scroller) return null
    const { scrollTop, scrollLeft } = scroller
    const atBottom = scrollTop + scroller.clientHeight >= scroller.scrollHeight - 4
    let line = 1
    if (!atBottom) {
      const block = view.lineBlockAtHeight(scrollTop)
      line = view.state.doc.lineAt(block.from).number
    }
    return { line, atBottom, scrollLeft }
  }

  // 记录光标与选区位置，供切换标签后恢复
  function captureCursorState() {
    if (!view) return null
    const sel = view.state.selection.main
    return { anchor: sel.anchor, head: sel.head }
  }

  // 恢复滚动位置：位于底部时保持贴底（重载追加日志后仍显示最新内容），否则定位到原首行
  function restoreScrollState(scrollState) {
    if (!view) return
    const state = scrollState || { line: 1, atBottom: false }
    if (view.scrollDOM && state.scrollLeft) {
      view.scrollDOM.scrollLeft = state.scrollLeft
    }
    if (state.atBottom) {
      view.dispatch({
        effects: EditorView.scrollIntoView(view.state.doc.length, { y: 'end', yMargin: 0 }),
      })
      return
    }
    const lineNo = Math.max(1, Math.min(state.line || 1, view.state.doc.lines))
    const pos = view.state.doc.line(lineNo).from
    view.dispatch({
      effects: EditorView.scrollIntoView(pos, { y: 'start', yMargin: 0 }),
    })
  }

  // 切换文档内容：重建 EditorState 以隔离各标签的撤销历史与查找状态，
  // 避免切换标签/重载后 Ctrl+Z 把上一个文档的编辑撤回到当前文档。
  // options.scrollState 传入指定标签的滚动位置；options.preserveScroll 保留当前滚动位置
  function setDoc(newDoc = '', lang = null, options = {}) {
    if (!view) return
    const normalizedDoc = newDoc.indexOf('\r') === -1 ? newDoc : normalizeEditorLineEndings(newDoc)
    const targetLang = lang || currentLanguage.value
    const scrollState =
      options.scrollState !== undefined
        ? options.scrollState
        : options.preserveScroll
          ? captureScrollState()
          : null

    view.setState(EditorState.create({
      doc: normalizedDoc,
      extensions: buildExtensions(),
    }))

    // 恢复该标签上次的光标/选区位置；不触发自动滚动，滚动由 restoreScrollState 统一处理
    if (options.cursor && options.cursor.anchor != null && options.cursor.head != null) {
      const max = view.state.doc.length
      view.dispatch({
        selection: {
          anchor: Math.max(0, Math.min(options.cursor.anchor, max)),
          head: Math.max(0, Math.min(options.cursor.head, max)),
        },
        scrollIntoView: false,
      })
    }

    // 新状态的语言隔间为空，需重新应用当前语言
    applyLanguage(targetLang)
    // 查找面板打开时重新应用查询高亮
    if (lastQuery) {
      view.dispatch({ effects: setSearchQuery.of(lastQuery) })
    }
    // 重建状态不会自动校正滚动位置，需按行号或底部重新定位，避免大文件重载后跳到中间
    restoreScrollState(scrollState)
  }

  // 动态修改语言语法高亮
  function setLanguage(lang) {
    if (!view || currentLanguage.value === lang) return
    applyLanguage(lang)
  }

  // 动态切换暗黑/浅色主题
  function setTheme(isDark) {
    const next = isDark ? 'dark' : 'light'
    if (!view || currentTheme.value === next) return
    currentTheme.value = next
    view.dispatch({
      effects: themeCompartment.reconfigure(next === 'dark' ? darkEditorTheme : lightEditorTheme),
    })
  }

  // 切换自动换行
  function toggleLineWrap() {
    isLineWrapping.value = !isLineWrapping.value
    saveCodeEditorPrefs({ isLineWrapping: isLineWrapping.value })
    if (!view) return
    view.dispatch({
      effects: wrapCompartment.reconfigure(isLineWrapping.value ? EditorView.lineWrapping : []),
    })
  }

  // 同步只读状态
  function setReadOnly(nextReadOnly) {
    isReadOnly.value = Boolean(nextReadOnly)
    if (!view) return
    view.dispatch({
      effects: readOnlyCompartment.reconfigure(EditorState.readOnly.of(isReadOnly.value)),
    })
  }

  // 切换只读模式
  function toggleReadOnly() {
    setReadOnly(!isReadOnly.value)
  }

  // 执行撤销 (Undo)
  function triggerUndo() {
    if (view) undo(view)
  }

  // 执行重做 (Redo)
  function triggerRedo() {
    if (view) redo(view)
  }

  // 聚焦编辑器
  function focus() {
    if (view) view.focus()
  }

  // 快速滚动到文档底部/顶部（不移动光标与选区）
  function scrollToBottom() {
    if (!view) return
    view.dispatch({
      effects: EditorView.scrollIntoView(view.state.doc.length, { y: 'end', yMargin: 0 }),
    })
  }

  function scrollToTop() {
    if (!view) return
    view.dispatch({
      effects: EditorView.scrollIntoView(0, { y: 'start', yMargin: 0 }),
    })
  }

  // ---------------- 查找与替换定制接口 ----------------
  function updateSearch(queryOpts) {
    if (!view) return { current: 0, total: 0 }
    if (!queryOpts?.text) {
      lastQuery = null
      view.dispatch({ effects: setSearchQuery.of(new SearchQuery({ search: '' })) })
      return { current: 0, total: 0 }
    }

    try {
      const query = new SearchQuery({
        search: queryOpts.text,
        replace: queryOpts.replaceText || '',
        caseSensitive: Boolean(queryOpts.caseSensitive),
        regexp: Boolean(queryOpts.regexp),
        wholeWord: Boolean(queryOpts.wholeWord),
      })
      lastQuery = query
      view.dispatch({ effects: setSearchQuery.of(query) })
      return calculateSearchStats(query)
    } catch {
      return { current: 0, total: 0 }
    }
  }

  function calculateSearchStats(query) {
    if (!view || !query || !query.search || !query.valid) return { current: 0, total: 0 }
    let total = 0
    let current = 0
    const selFrom = view.state.selection.main.from

    try {
      // 直接在整份文本字符串上扫描匹配：9 万行日志约 10-25ms，
      // 远快于 SearchQuery.getCursor 逐段切片统计（约 1s，点击查找会明显卡顿）。
      // flags 与 CodeMirror SearchQuery/RegExpCursor 的 baseFlags（gm + u）保持一致：
      // 含 \p{...} 等 Unicode 属性的正则在缺少 u 标志时会构造失败，导致统计误报为 0
      const text = view.state.doc.toString()
      const flags = 'gmu' + (query.caseSensitive ? '' : 'i')
      const source = query.regexp ? query.search : escapeRegExp(query.unquoted)
      const re = new RegExp(source, flags)
      let match = re.exec(text)
      while (match) {
        const from = match.index
        const to = from + match[0].length
        if (!query.wholeWord || (!isWordCharAt(text, from - 1) && !isWordCharAt(text, to))) {
          total++
          if (from <= selFrom && selFrom <= to) {
            current = total
          }
        }
        // 零长度匹配（如 ^、a*）需手动推进，避免死循环
        if (match[0].length === 0) re.lastIndex++
        match = re.exec(text)
      }
    } catch {
      return { current: 0, total: 0 }
    }

    return { current: current || (total > 0 ? 1 : 0), total }
  }

  function findNextMatch() {
    if (view) {
      findNext(view)
      if (lastQuery) return calculateSearchStats(lastQuery)
    }
    return { current: 0, total: 0 }
  }

  function findPrevMatch() {
    if (view) {
      findPrevious(view)
      if (lastQuery) return calculateSearchStats(lastQuery)
    }
    return { current: 0, total: 0 }
  }

  function replaceCurrentMatch() {
    if (view) {
      replaceNext(view)
      if (lastQuery) return calculateSearchStats(lastQuery)
    }
    return { current: 0, total: 0 }
  }

  function replaceAllMatches() {
    if (view) {
      replaceAll(view)
      if (lastQuery) return calculateSearchStats(lastQuery)
    }
    return { current: 0, total: 0 }
  }

  function clearSearch() {
    lastQuery = null
    if (view) {
      view.dispatch({ effects: setSearchQuery.of(new SearchQuery({ search: '' })) })
    }
  }

  // 切换标签/重载后按当前查询重新统计匹配数（供查找面板刷新显示）
  function refreshSearchStats() {
    if (!view || !lastQuery) return { current: 0, total: 0 }
    return calculateSearchStats(lastQuery)
  }

  return {
    isLineWrapping,
    isReadOnly,
    currentLanguage,
    currentTheme,
    init,
    destroy,
    setDoc,
    captureScrollState,
    captureCursorState,
    setLanguage,
    setTheme,
    toggleLineWrap,
    setReadOnly,
    toggleReadOnly,
    triggerUndo,
    triggerRedo,
    focus,
    scrollToBottom,
    scrollToTop,
    updateSearch,
    findNextMatch,
    findPrevMatch,
    replaceCurrentMatch,
    replaceAllMatches,
    clearSearch,
    refreshSearchStats,
  }
}
