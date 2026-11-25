import { writeStorage } from '../../../utils/storage.js'
// useBrowserBookmarks.js 提供内嵌浏览器的书签持久化、增删改查及默认书签重置
import { getCurrentInstance, onMounted, onUnmounted, reactive } from 'vue'

export const DEFAULT_BOOKMARKS = [
  { name: '必应搜索', url: 'https://cn.bing.com/', icon: '🔍' },
  { name: '百度一下', url: 'https://www.baidu.com/', icon: '🐾' },
  { name: 'GitHub', url: 'https://github.com/', icon: '🐙' },
]

export const STORAGE_KEY_BOOKMARKS = 'toolbox_webbrowser_bookmarks_v2'

export function useBrowserBookmarks() {
  function loadBookmarks() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY_BOOKMARKS)
      if (raw) {
        const parsed = JSON.parse(raw)
        if (Array.isArray(parsed) && parsed.length > 0) {
          const filtered = parsed.filter(b => !b.url?.includes('tophub.today') && !b.url?.includes('biquge') && !b.name?.includes('笔趣阁'))
          if (filtered.length > 0) return filtered
        }
      }
    } catch (e) {
      console.error('加载书签失败:', e)
    }
    return DEFAULT_BOOKMARKS
  }

  const bookmarkState = reactive({
    bookmarks: loadBookmarks(),
    showBookmarks: false,
    showAddBookmarkModal: false,
    newBookmark: { name: '', url: '', icon: '🔖' },
  })

  function openAddBookmarkModal(currentUrl) {
    bookmarkState.newBookmark = {
      name: '',
      url: currentUrl,
      icon: '🔖',
    }
    bookmarkState.showAddBookmarkModal = true
  }

  function saveNewBookmark() {
    if (!bookmarkState.newBookmark.name || !bookmarkState.newBookmark.url) return
    let url = bookmarkState.newBookmark.url.trim()
    if (!/^https?:\/\//i.test(url)) url = 'https://' + url

    bookmarkState.bookmarks.push({
      name: bookmarkState.newBookmark.name.trim(),
      url,
      icon: bookmarkState.newBookmark.icon || '🔖',
      category: '我的收藏',
    })
    try {
      writeStorage('web-browser', STORAGE_KEY_BOOKMARKS, JSON.stringify(bookmarkState.bookmarks))
    } catch (e) {}
    bookmarkState.showAddBookmarkModal = false
  }

  function removeBookmark(index) {
    bookmarkState.bookmarks.splice(index, 1)
    try {
      writeStorage('web-browser', STORAGE_KEY_BOOKMARKS, JSON.stringify(bookmarkState.bookmarks))
    } catch (e) {}
  }

  function resetBookmarks() {
    bookmarkState.bookmarks = [...DEFAULT_BOOKMARKS]
    try {
      writeStorage('web-browser', STORAGE_KEY_BOOKMARKS, JSON.stringify(bookmarkState.bookmarks))
    } catch (e) {}
  }

  if (getCurrentInstance() && typeof window !== 'undefined') {
    const reloadBookmarks = () => {
      bookmarkState.bookmarks = loadBookmarks()
    }
    onMounted(() => window.addEventListener('toolbox:data-restored', reloadBookmarks))
    onUnmounted(() => window.removeEventListener('toolbox:data-restored', reloadBookmarks))
  }

  return {
    bookmarkState,
    openAddBookmarkModal,
    saveNewBookmark,
    removeBookmark,
    resetBookmarks,
  }
}
