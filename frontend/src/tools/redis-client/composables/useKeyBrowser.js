// Redis 键浏览器 Composable：负责 SCAN 游标分页、按命名空间解析树结构、平铺过滤与键列表管理
import { computed, reactive, ref, watch } from 'vue'
import { loadRedisClientPrefs, saveRedisClientPrefs } from '../utils/redisClientPrefs.js'

// 键列表分批渲染的每批条数，避免一次渲染数万条 DOM 导致界面卡顿
export const VISIBLE_PAGE_SIZE = 300

// buildKeyTree 按冒号命名空间把平铺键列表构筑为多层级树结构（支持精确子项计数）
export function buildKeyTree(list) {
  const root = { name: '', path: '', children: {}, keys: [], totalCount: 0 }
  for (const item of list) {
    const parts = item.key.split(':')
    if (parts.length === 1) {
      root.keys.push(item)
      root.totalCount++
    } else {
      let curr = root
      curr.totalCount++
      for (let i = 0; i < parts.length - 1; i++) {
        const seg = parts[i]
        const currPath = parts.slice(0, i + 1).join(':')
        if (!curr.children[seg]) {
          curr.children[seg] = {
            name: seg,
            path: currPath,
            children: {},
            keys: [],
            totalCount: 0,
          }
        }
        curr = curr.children[seg]
        curr.totalCount++
      }
      curr.keys.push(item)
    }
  }
  return root
}

export function useKeyBrowser({
  runner,
  silentRun,
  showToast,
  isConnected,
}) {
  const initialPrefs = loadRedisClientPrefs()
  const keyFilter = ref('')
  const scanPattern = ref(initialPrefs.scanPattern)
  const scanCount = ref(initialPrefs.scanCount)
  const currentCursor = ref(0)
  const hasMoreKeys = ref(false)
  const isLoadingKeys = ref(false)
  const keyList = ref([]) // [{ key, type, ttl }]
  const isTreeView = ref(initialPrefs.isTreeView) // 复选框: true 树状模式, false 平铺模式
  const expandedNodes = reactive(new Set())
  const visibleLimit = ref(VISIBLE_PAGE_SIZE)
  let scanSeq = 0

  watch([scanPattern, scanCount, isTreeView], ([pattern, count, tree]) => {
    saveRedisClientPrefs({
      scanPattern: pattern,
      scanCount: count,
      isTreeView: tree,
    })
  })

  // 过滤后的 Key 集合
  const filteredKeyList = computed(() => {
    if (!keyFilter.value.trim()) return keyList.value
    const kw = keyFilter.value.trim().toLowerCase()
    return keyList.value.filter(k => k.key.toLowerCase().includes(kw))
  })

  // 分批渲染窗口：树形与平铺模式都只渲染前 visibleLimit 条，其余按需展开
  const visibleKeyList = computed(() => filteredKeyList.value.slice(0, visibleLimit.value))
  const hasMoreVisible = computed(() => filteredKeyList.value.length > visibleKeyList.value.length)

  function showMoreVisible() {
    visibleLimit.value += VISIBLE_PAGE_SIZE
  }

  function resetVisibleLimit() {
    visibleLimit.value = VISIBLE_PAGE_SIZE
  }

  watch(keyFilter, () => resetVisibleLimit())

  // 构筑命名空间树形结构 (基于可见窗口，避免超大列表一次性展开)
  const keyTree = computed(() => buildKeyTree(visibleKeyList.value))

  function toggleTreeNode(path) {
    if (expandedNodes.has(path)) expandedNodes.delete(path)
    else expandedNodes.add(path)
  }

  // 检索 Keys (基于 SCAN)
  async function refreshKeys(resetCursor = true) {
    if (!isConnected.value) return
    // 重置扫描允许打断进行中的旧扫描（如切换 DB/重连后），追加加载需等待当前扫描结束
    if (!resetCursor && isLoadingKeys.value) return
    const seq = ++scanSeq
    isLoadingKeys.value = true

    if (resetCursor) {
      currentCursor.value = 0
      keyList.value = []
      resetVisibleLimit()
    }

    try {
      const res = await silentRun({
        action: 'scan-keys',
        cursor: currentCursor.value,
        pattern: scanPattern.value || '*',
        count: scanCount.value || 200,
      })
      if (seq !== scanSeq || !isConnected.value) return

      if (res) {
        currentCursor.value = res.cursor || 0
        hasMoreKeys.value = res.cursor !== 0

        if (resetCursor) {
          keyList.value = res.keys || []
        } else {
          const existing = new Set(keyList.value.map(k => k.key))
          for (const item of (res.keys || [])) {
            if (!existing.has(item.key)) {
              keyList.value.push(item)
            }
          }
        }
      } else if (runner?.error) {
        showToast(`检索 Key 失败: ${runner.error}`, 'error')
      }
    } catch (err) {
      if (seq === scanSeq) showToast(`检索 Key 失败: ${err?.message || err}`, 'error')
    } finally {
      if (seq === scanSeq) isLoadingKeys.value = false
    }
  }

  // 加载更多 Key (Load More)
  async function loadMoreKeys() {
    if (!hasMoreKeys.value || isLoadingKeys.value) return
    await refreshKeys(false)
  }

  // 全部加载 (Load All)
  async function loadAllKeys() {
    if (isLoadingKeys.value || !isConnected.value) return
    const seq = ++scanSeq
    isLoadingKeys.value = true
    try {
      // 维护去重集合，避免循环内反复重建 Set 导致大 Key 量时的 O(n²) 开销
      const existing = new Set(keyList.value.map((k) => k.key))
      let loopCount = 0
      while (hasMoreKeys.value && loopCount < 50) {
        loopCount++
        const res = await silentRun({
          action: 'scan-keys',
          cursor: currentCursor.value,
          pattern: scanPattern.value || '*',
          count: 500,
        })
        if (seq !== scanSeq || !isConnected.value) return
        if (!res) break
        currentCursor.value = res.cursor || 0
        hasMoreKeys.value = res.cursor !== 0
        for (const item of (res.keys || [])) {
          if (!existing.has(item.key)) {
            existing.add(item.key)
            keyList.value.push(item)
          }
        }
        if (!hasMoreKeys.value) break
      }
      resetVisibleLimit()
      showToast(`已加载完成 (共 ${keyList.value.length} 个 Key)`, 'success')
    } catch (err) {
      if (seq === scanSeq) showToast(`加载全部 Key 失败: ${err?.message || err}`, 'error')
    } finally {
      if (seq === scanSeq) isLoadingKeys.value = false
    }
  }

  return {
    keyFilter,
    scanPattern,
    scanCount,
    currentCursor,
    hasMoreKeys,
    isLoadingKeys,
    keyList,
    isTreeView,
    expandedNodes,
    filteredKeyList,
    visibleKeyList,
    hasMoreVisible,
    keyTree,
    toggleTreeNode,
    refreshKeys,
    loadMoreKeys,
    loadAllKeys,
    showMoreVisible,
  }
}
