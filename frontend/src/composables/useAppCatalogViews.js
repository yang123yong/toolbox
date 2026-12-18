// 应用工具列表视图：收藏/最近/分类过滤与列表标题文案
import { computed } from 'vue'

export function useAppCatalogViews({
  favorites,
  recent,
  isToolVisible,
  navGroups,
  catalog,
  byId,
  activeId,
  listMode,
  activeCategory,
  paletteQuery,
  search,
  resolveToolComponent,
}) {
  const activeTool = computed(() => (activeId.value ? byId.value[activeId.value] || null : null))
  const activeComponent = computed(() => resolveToolComponent(activeId.value))
  const searchResults = computed(() => search(paletteQuery.value))

  const favoriteTools = computed(() => favorites.value.map((id) => byId.value[id]).filter((tool) => tool && isToolVisible(tool.id)))
  const recentTools = computed(() => recent.value.map((id) => byId.value[id]).filter((tool) => tool && isToolVisible(tool.id)))

  const allCategories = computed(() => [...navGroups.value.general, ...navGroups.value.desktop])
  const currentCategory = computed(() => allCategories.value.find((item) => item.key === activeCategory.value) || null)

  const listTools = computed(() => {
    if (listMode.value === 'favorites') {
      return favoriteTools.value
    }
    if (listMode.value === 'recent') {
      return recentTools.value
    }
    if (listMode.value === 'category') {
      return currentCategory.value?.tools || []
    }
    return catalog.value
  })

  const listTitle = computed(() => {
    if (listMode.value === 'favorites') {
      return '收藏'
    }
    if (listMode.value === 'recent') {
      return '最近使用'
    }
    if (listMode.value === 'category') {
      return currentCategory.value?.name || '分类'
    }
    return '全部工具'
  })

  const listSubtitle = computed(() => {
    if (listMode.value === 'favorites') {
      return '在卡片右上角点击星标即可收藏常用工具'
    }
    if (listMode.value === 'recent') {
      return '按最近打开时间排序，最多保留 12 条'
    }
    if (listMode.value === 'category') {
      return currentCategory.value?.isDesktop ? '桌面端特有分类' : '通用分类'
    }
    return '点击卡片进入工具页'
  })

  const listEmptyText = computed(() => {
    if (listMode.value === 'favorites') {
      return '还没有收藏任何工具，点击卡片右上角的星标即可添加。'
    }
    if (listMode.value === 'recent') {
      return '暂无使用记录，打开任意工具后会自动记录。'
    }
    if (listMode.value === 'category') {
      return '该分类下暂无已注册的工具。'
    }
    return '暂无已注册的工具模块。'
  })

  return {
    activeTool,
    activeComponent,
    searchResults,
    favoriteTools,
    recentTools,
    allCategories,
    currentCategory,
    listTools,
    listTitle,
    listSubtitle,
    listEmptyText,
  }
}
