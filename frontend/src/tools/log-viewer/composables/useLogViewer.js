// useLogViewer.js: 大文件日志查看器状态与动作（流式读取、向上翻页、搜索定位、实时跟踪、编码切换）
import { computed, nextTick, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useToolActive } from '@/composables/useToolActive.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { isPageHidden } from '@/utils/pageVisibility.js'
import { normalizeEncodingChoice, trimFollowLines } from '../utils/logBuffer.js'

const TOOL_ID = 'log-viewer'
const TAIL_LINES = 500
const MAX_LINES = 10000
const SEARCH_PAGE_SIZE = 300
const MAX_SEARCH_TOTAL = 1200
const FOLLOW_INTERVAL_MS = 1000
const RECENT_KEY = 'toolbox.logViewer.recent'
const RECENT_LIMIT = 5

export function useLogViewer() {
  const runner = useToolRunner(TOOL_ID)
  const isActive = useToolActive(TOOL_ID)
  const { showToast } = useToast()
  const { copy } = useClipboard()

  // 文件与视图状态
  const pathInput = ref('')
  const meta = ref(null)
  const encodingChoice = ref('auto')
  const lines = shallowRef([])
  const loading = ref(false)
  const loadingOlder = ref(false)
  const errorMsg = ref('')
  const follow = ref(false)
  const followBusy = ref(false)
  const hasMoreBefore = ref(false)
  const limitReached = ref(false)
  const selectedNo = ref(0)
  const recentPaths = ref([])
  const viewerRef = ref(null)

  // 搜索状态
  const keyword = ref('')
  const useRegex = ref(false)
  const caseSensitive = ref(false)
  const searching = ref(false)
  const searchDone = ref(false)
  const searchResults = shallowRef([])
  const searchHasMore = ref(false)
  const searchScanned = ref(0)
  const searchTotalBytes = ref(0)
  const showSearchPanel = ref(false)
  const searchLimitReached = ref(false)
  const lastMatchNo = ref(0)

  let unmounted = false
  let openSeq = 0
  let searchSeq = 0
  let searchCursor = { offset: 0, lineNo: 1 }
  let searchKeywordSnapshot = ''
  let followTimer = null
  let followOffset = 0
  let followNextLine = 1

  // 后续读取请求使用的编码：手动指定优先，否则沿用打开时识别出的编码
  const activeEncodingKey = computed(() => {
    if (encodingChoice.value !== 'auto') return encodingChoice.value
    return meta.value?.encodingKey || ''
  })

  async function callBackend(payload) {
    const res = await runner.silentRun(payload, { throwOnError: true })
    if (!res) throw new Error('后端未返回结果，请检查应用状态')
    return res
  }

  // ---------- 最近打开 ----------
  function loadRecent() {
    try {
      const raw = globalThis.localStorage?.getItem(RECENT_KEY)
      const list = raw ? JSON.parse(raw) : []
      recentPaths.value = Array.isArray(list)
        ? list.filter((item) => typeof item === 'string' && item.trim()).slice(0, RECENT_LIMIT)
        : []
    } catch (_) {
      recentPaths.value = []
    }
  }

  function rememberRecent(path) {
    const next = [path, ...recentPaths.value.filter((item) => item !== path)].slice(0, RECENT_LIMIT)
    recentPaths.value = next
    try {
      globalThis.localStorage?.setItem(RECENT_KEY, JSON.stringify(next))
    } catch (_) {
      // 忽略本地存储不可用
    }
  }

  // ---------- 打开与加载 ----------
  function resetViewState() {
    lines.value = []
    hasMoreBefore.value = false
    limitReached.value = false
    selectedNo.value = 0
    lastMatchNo.value = 0
    searchDone.value = false
    searchResults.value = []
    searchHasMore.value = false
    searchScanned.value = 0
    searchLimitReached.value = false
    showSearchPanel.value = false
    searchKeywordSnapshot = ''
  }

  function stopFollowTimer() {
    if (followTimer) {
      clearInterval(followTimer)
      followTimer = null
    }
  }

  function startFollowTimer() {
    stopFollowTimer()
    if (unmounted || !follow.value || !meta.value) return
    followTimer = setInterval(() => {
      pollFollow()
    }, FOLLOW_INTERVAL_MS)
  }

  function syncFollowTimer() {
    if (unmounted || !follow.value || !meta.value || !isActive.value) {
      stopFollowTimer()
      return
    }
    if (!followTimer) startFollowTimer()
  }

  function applyTail(res) {
    lines.value = res.lines || []
    hasMoreBefore.value = !!res.hasMore
    limitReached.value = false
    selectedNo.value = 0
    followOffset = Number(res.toOffset) || 0
    const last = lines.value[lines.value.length - 1]
    followNextLine = last ? last.no + 1 : (Number(res.totalLines) || 0) + 1
    if (meta.value) {
      meta.value = {
        ...meta.value,
        size: res.size,
        modifiedAt: res.modifiedAt,
        totalLines: res.totalLines,
        encoding: res.encoding || meta.value.encoding,
        encodingKey: res.encodingKey || meta.value.encodingKey,
      }
    }
  }

  async function loadTail() {
    if (!meta.value) return false
    const seq = openSeq
    loading.value = true
    errorMsg.value = ''
    try {
      const res = await callBackend({
        action: 'tail',
        path: meta.value.path,
        lines: TAIL_LINES,
        encoding: activeEncodingKey.value,
      })
      if (unmounted || seq !== openSeq) return false
      applyTail(res)
      nextTick(() => viewerRef.value?.scrollToBottom?.())
      return true
    } catch (err) {
      if (unmounted || seq !== openSeq) return false
      errorMsg.value = err?.message || String(err)
      return false
    } finally {
      if (!unmounted && seq === openSeq) loading.value = false
    }
  }

  async function openFile(rawPath) {
    const target = String(rawPath ?? pathInput.value ?? '').trim()
    if (!target) {
      showToast('请输入或选择日志文件路径', 'warn')
      return
    }
    stopFollowTimer()
    follow.value = false
    const seq = ++openSeq
    searchSeq += 1
    loading.value = true
    loadingOlder.value = false
    errorMsg.value = ''
    resetViewState()
    try {
      const info = await callBackend({
        action: 'open',
        path: target,
        encoding: encodingChoice.value === 'auto' ? '' : encodingChoice.value,
      })
      if (unmounted || seq !== openSeq) return
      meta.value = info
      pathInput.value = info.path
      rememberRecent(info.path)
      await loadTail()
    } catch (err) {
      if (unmounted || seq !== openSeq) return
      meta.value = null
      errorMsg.value = err?.message || String(err)
    } finally {
      if (!unmounted && seq === openSeq) loading.value = false
    }
  }

  async function selectFile() {
    if (loading.value) return
    try {
      const res = await callBackend({
        action: 'select-file',
        path: meta.value?.path || pathInput.value,
      })
      if (unmounted) return
      if (res.path) await openFile(res.path)
    } catch (err) {
      if (!unmounted) showToast(`选择文件失败：${err?.message || err}`, 'error')
    }
  }

  async function refresh() {
    if (!meta.value || loading.value) return
    await loadTail()
    if (follow.value) {
      syncFollowTimer()
      pollFollow()
    }
  }

  async function setEncoding(key) {
    const next = normalizeEncodingChoice(key)
    if (next === encodingChoice.value) return
    encodingChoice.value = next
    if (meta.value) await openFile(meta.value.path)
  }

  // ---------- 向上翻页 ----------
  async function loadOlder() {
    if (!meta.value || loading.value || loadingOlder.value || !hasMoreBefore.value || limitReached.value) return
    const first = lines.value[0]
    if (!first) return
    if (lines.value.length >= MAX_LINES) {
      limitReached.value = true
      return
    }
    const seq = openSeq
    loadingOlder.value = true
    try {
      const res = await callBackend({
        action: 'before',
        path: meta.value.path,
        endOffset: first.off,
        endLine: first.no,
        lines: TAIL_LINES,
        encoding: activeEncodingKey.value,
      })
      if (unmounted || seq !== openSeq) return
      const older = res.lines || []
      if (older.length === 0) {
        hasMoreBefore.value = false
        return
      }
      const prevScroll = viewerRef.value?.captureScroll?.() ?? null
      lines.value = [...older, ...lines.value]
      hasMoreBefore.value = !!res.hasMore
      if (lines.value.length >= MAX_LINES) limitReached.value = true
      nextTick(() => viewerRef.value?.restoreScroll?.(prevScroll))
    } catch (err) {
      if (!unmounted && seq === openSeq) showToast(`加载更早日志失败：${err?.message || err}`, 'error')
    } finally {
      if (!unmounted && seq === openSeq) loadingOlder.value = false
    }
  }

  // ---------- 实时跟踪 ----------
  async function toggleFollow() {
    if (!meta.value || loading.value) return
    if (follow.value) {
      follow.value = false
      stopFollowTimer()
      return
    }
    follow.value = true
    const ok = await loadTail()
    if (!ok) {
      follow.value = false
      stopFollowTimer()
      return
    }
    if (!unmounted && follow.value) {
      syncFollowTimer()
      pollFollow()
    }
  }

  async function pollFollow() {
    if (unmounted || !follow.value || !meta.value || !isActive.value || isPageHidden() || followBusy.value) return
    const seq = openSeq
    followBusy.value = true
    try {
      const res = await callBackend({
        action: 'since',
        path: meta.value.path,
        offset: followOffset,
        lineNo: followNextLine,
        encoding: activeEncodingKey.value,
      })
      if (unmounted || seq !== openSeq || !follow.value) return
      if (res.reset) {
        // 文件被截断或轮转：重新从末尾加载
        await loadTail()
        return
      }
      if (meta.value && (res.size !== meta.value.size || res.modifiedAt !== meta.value.modifiedAt)) {
        meta.value = { ...meta.value, size: res.size, modifiedAt: res.modifiedAt }
      }
      followOffset = Number(res.nextOffset) || followOffset
      const fresh = res.lines || []
      if (fresh.length > 0) {
        const wasAtBottom = viewerRef.value?.isAtBottom?.() ?? true
        const merged = trimFollowLines([...lines.value, ...fresh], MAX_LINES)
        if (merged.dropped > 0) hasMoreBefore.value = true
        lines.value = merged.lines
        followNextLine = Number(res.nextLine) || followNextLine + fresh.length
        if (meta.value) {
          meta.value = { ...meta.value, totalLines: Math.max(Number(meta.value.totalLines) || 0, followNextLine - 1) }
        }
        if (wasAtBottom) nextTick(() => viewerRef.value?.scrollToBottom?.())
      } else if (Number(res.nextLine) > 0) {
        followNextLine = Number(res.nextLine)
      }
    } catch (err) {
      if (unmounted || seq !== openSeq) return
      follow.value = false
      stopFollowTimer()
      showToast(`实时跟踪已停止：${err?.message || err}`, 'error')
    } finally {
      followBusy.value = false
    }
  }

  // ---------- 搜索与定位 ----------
  function resetSearchState() {
    searchResults.value = []
    searchHasMore.value = false
    searchScanned.value = 0
    searchLimitReached.value = false
    searchCursor = { offset: 0, lineNo: 1 }
  }

  function applySearchResult(res) {
    const matches = res.matches || []
    const merged = [...searchResults.value, ...matches]
    if (merged.length >= MAX_SEARCH_TOTAL) {
      searchResults.value = merged.slice(0, MAX_SEARCH_TOTAL)
      searchLimitReached.value = true
      searchHasMore.value = false
    } else {
      searchResults.value = merged
      searchHasMore.value = !!res.hasMore
    }
    searchCursor = { offset: Number(res.nextOffset) || 0, lineNo: Number(res.nextLine) || 1 }
    searchScanned.value = searchCursor.offset
    searchTotalBytes.value = Number(res.size) || 0
  }

  async function startSearch() {
    if (!meta.value || searching.value) return
    const kw = keyword.value.trim()
    if (!kw) {
      showToast('请输入搜索关键字', 'warn')
      return
    }
    const seq = ++searchSeq
    searching.value = true
    searchDone.value = false
    searchKeywordSnapshot = kw
    showSearchPanel.value = true
    resetSearchState()
    try {
      const res = await callBackend({
        action: 'search',
        path: meta.value.path,
        keyword: kw,
        regex: useRegex.value,
        caseSensitive: caseSensitive.value,
        maxResults: SEARCH_PAGE_SIZE,
        offset: 0,
        lineNo: 1,
        encoding: activeEncodingKey.value,
      })
      if (unmounted || seq !== searchSeq) return
      applySearchResult(res)
      searchDone.value = true
      if ((res.matches || []).length === 0) showToast('未找到匹配内容', 'info', 1500)
    } catch (err) {
      if (unmounted || seq !== searchSeq) return
      searchDone.value = false
      showSearchPanel.value = false
      showToast(`搜索失败：${err?.message || err}`, 'error')
    } finally {
      if (!unmounted && seq === searchSeq) searching.value = false
    }
  }

  async function searchMore() {
    if (!meta.value || searching.value || !searchHasMore.value || searchLimitReached.value) return
    const seq = searchSeq
    searching.value = true
    try {
      const res = await callBackend({
        action: 'search',
        path: meta.value.path,
        keyword: searchKeywordSnapshot || keyword.value.trim(),
        regex: useRegex.value,
        caseSensitive: caseSensitive.value,
        maxResults: SEARCH_PAGE_SIZE,
        offset: searchCursor.offset,
        lineNo: searchCursor.lineNo,
        encoding: activeEncodingKey.value,
      })
      if (unmounted || seq !== searchSeq) return
      applySearchResult(res)
    } catch (err) {
      if (!unmounted && seq === searchSeq) showToast(`搜索失败：${err?.message || err}`, 'error')
    } finally {
      if (!unmounted && seq === searchSeq) searching.value = false
    }
  }

  function clearSearch() {
    searchSeq += 1
    searchDone.value = false
    resetSearchState()
    showSearchPanel.value = false
    lastMatchNo.value = 0
  }

  function closeSearchPanel() {
    showSearchPanel.value = false
  }

  async function jumpToResult(item) {
    if (!meta.value || !item || loading.value) return
    stopFollowTimer()
    follow.value = false
    const seq = openSeq
    loading.value = true
    try {
      const res = await callBackend({
        action: 'around',
        path: meta.value.path,
        offset: item.off,
        lineNo: item.no,
        before: 200,
        after: 200,
        encoding: activeEncodingKey.value,
      })
      if (unmounted || seq !== openSeq) return
      lines.value = res.lines || []
      hasMoreBefore.value = !!res.hasMore
      limitReached.value = false
      selectedNo.value = item.no
      lastMatchNo.value = item.no
      if (meta.value) {
        meta.value = {
          ...meta.value,
          size: res.size,
          modifiedAt: res.modifiedAt,
          totalLines: Number(res.totalLines) || meta.value.totalLines,
        }
      }
      nextTick(() => viewerRef.value?.scrollToLine?.(item.no))
    } catch (err) {
      if (!unmounted && seq === openSeq) showToast(`定位日志行失败：${err?.message || err}`, 'error')
    } finally {
      if (!unmounted && seq === openSeq) loading.value = false
    }
  }

  async function backToTail() {
    if (!meta.value || loading.value) return
    await loadTail()
    if (follow.value) syncFollowTimer()
  }

  // ---------- 行选择与复制 ----------
  function selectLine(no) {
    selectedNo.value = no
  }

  async function copyLine(line) {
    if (!line) return
    await copy(line.text, `已复制第 ${line.no} 行`)
  }

  watch(isActive, (active) => {
    if (!active) {
      stopFollowTimer()
      return
    }
    syncFollowTimer()
    if (follow.value && meta.value) pollFollow()
  })

  onMounted(() => {
    loadRecent()
  })

  onUnmounted(() => {
    unmounted = true
    stopFollowTimer()
    openSeq += 1
    searchSeq += 1
  })

  return {
    runner,
    pathInput,
    meta,
    encodingChoice,
    activeEncodingKey,
    lines,
    loading,
    loadingOlder,
    errorMsg,
    follow,
    hasMoreBefore,
    limitReached,
    selectedNo,
    recentPaths,
    viewerRef,
    keyword,
    useRegex,
    caseSensitive,
    searching,
    searchDone,
    searchResults,
    searchHasMore,
    searchScanned,
    searchTotalBytes,
    showSearchPanel,
    searchLimitReached,
    lastMatchNo,
    selectFile,
    openFile,
    refresh,
    loadOlder,
    toggleFollow,
    setEncoding,
    startSearch,
    searchMore,
    clearSearch,
    closeSearchPanel,
    jumpToResult,
    backToTail,
    selectLine,
    copyLine,
  }
}
