// 用户偏好（收藏 / 最近使用 / 导航折叠）的本地持久化。
//
// 采用模块级单例：TopBar、SideBar、ToolLayout 等多个组件调用 usePreferences()
// 拿到的是同一份响应式数据，任一处修改会立刻同步到其它组件。
// 存储不可用时保留内存态，并通过公共反馈提示保存失败。
import {ref, watch} from 'vue'
import {writeStorage} from '../utils/storage.js'

const KEY_FAVORITES = 'toolbox.preferences.favorites'
const KEY_RECENT = 'toolbox.preferences.recent'
const KEY_COLLAPSED = 'toolbox.nav.collapsed'
const KEY_THEME = 'toolbox.preferences.theme'
export const DEFAULT_VISIBLE_TOOLS = ['code-editor', 'redis-client', 'database-client', 'tcp-debugger', 'ssh-client', 'hj212', 'pet-care']
const KEY_VISIBLE_TOOLS = 'toolbox.preferences.visible_tools_v4'
const KEY_KNOWN_TOOLS = 'toolbox.preferences.known_tools_v1'
const KEY_COMPACT_HEADER = 'toolbox.preferences.compact_header'
const KEY_CLOSE_ACTION = 'toolbox.preferences.close_action'
const KEY_RESTORE_SESSION = 'toolbox.preferences.restore_session'

// 最近使用最多保留的条数
const RECENT_LIMIT = 12

function getInitialTheme() {
    try {
        const saved = window.localStorage.getItem(KEY_THEME)
        if (saved === 'light' || saved === 'dark') {
            return saved
        }
    } catch (e) {}
    return 'dark'
}

function applyTheme(t) {
    if (typeof document !== 'undefined') {
        document.documentElement.setAttribute('data-theme', t)
        document.documentElement.classList.remove('theme-dark', 'theme-light')
        document.documentElement.classList.add(`theme-${t}`)
    }
}

function readList(key) {
    try {
        const raw = window.localStorage.getItem(key)
        if (!raw) {
            return []
        }
        const parsed = JSON.parse(raw)
        return Array.isArray(parsed) ? parsed.filter((item) => typeof item === 'string') : []
    } catch (e) {
        return []
    }
}

function readVisibleTools() {
    try {
        const raw = window.localStorage.getItem(KEY_VISIBLE_TOOLS)
        if (raw === null) {
            return [...DEFAULT_VISIBLE_TOOLS]
        }
        const parsed = JSON.parse(raw)
        return Array.isArray(parsed) ? parsed.filter((item) => typeof item === 'string') : [...DEFAULT_VISIBLE_TOOLS]
    } catch (e) {
        return [...DEFAULT_VISIBLE_TOOLS]
    }
}

function writeList(key, list) {
    try {
        writeStorage('settings', key, JSON.stringify(list))
    } catch (e) {
        // 忽略：隐私模式或存储额度不足时降级为仅内存
    }
}

function getInitialCompactHeader() {
    try {
        const saved = window.localStorage.getItem(KEY_COMPACT_HEADER)
        if (saved !== null) {
            return saved === '1'
        }
    } catch (e) {}
    return true
}

function getInitialCloseAction() {
    try {
        const saved = window.localStorage.getItem(KEY_CLOSE_ACTION)
        if (saved === 'minimize' || saved === 'quit' || saved === 'ask') {
            return saved
        }
    } catch (e) {}
    return 'ask'
}

// 默认开启“启动时恢复上次打开的工具窗口”，除非用户显式设为 '0' 关闭。
function getInitialRestoreSession() {
    try {
        const saved = window.localStorage.getItem(KEY_RESTORE_SESSION)
        if (saved !== null) {
            return saved !== '0'
        }
    } catch (e) {}
    return true
}

const favorites = ref(readList(KEY_FAVORITES))
const recent = ref(readList(KEY_RECENT))
const visibleTools = ref(readVisibleTools())
function readFlag(key) { try { return window.localStorage.getItem(key) === '1' } catch { return false } }
const collapsed = ref(readFlag(KEY_COLLAPSED))
const theme = ref(getInitialTheme())
const compactHeader = ref(getInitialCompactHeader())
const closeAction = ref(getInitialCloseAction())
const restoreSession = ref(getInitialRestoreSession())

// 模块初始化时立刻挂载主题属性
applyTheme(theme.value)

watch(favorites, (value) => writeList(KEY_FAVORITES, value), {deep: true})
watch(recent, (value) => writeList(KEY_RECENT, value), {deep: true})
watch(visibleTools, (value) => writeList(KEY_VISIBLE_TOOLS, value), {deep: true})
watch(collapsed, (value) => {
    try {
        writeStorage('settings', KEY_COLLAPSED, value ? '1' : '0')
    } catch (e) {
        // 同上，忽略
    }
})
watch(theme, (value) => {
    try {
        writeStorage('settings', KEY_THEME, value)
    } catch (e) {}
    applyTheme(value)
}, {immediate: true})
watch(compactHeader, (value) => {
    try {
        writeStorage('settings', KEY_COMPACT_HEADER, value ? '1' : '0')
    } catch (e) {}
})
watch(closeAction, (value) => {
    try {
        writeStorage('settings', KEY_CLOSE_ACTION, value)
    } catch (e) {}
})
watch(restoreSession, (value) => {
    try {
        writeStorage('settings', KEY_RESTORE_SESSION, value ? '1' : '0')
    } catch (e) {}
})

if (typeof window !== 'undefined') {
    window.addEventListener('storage', event => {
        if (event.key === null || [KEY_THEME, KEY_COMPACT_HEADER, KEY_COLLAPSED, KEY_FAVORITES, KEY_RECENT, KEY_VISIBLE_TOOLS, KEY_CLOSE_ACTION, KEY_RESTORE_SESSION].includes(event.key)) reloadPreferences()
    })
}

// 热重载本地偏好数据（SQLite 初始化或备份恢复后触发）
export function reloadPreferences() {
    favorites.value = readList(KEY_FAVORITES)
    recent.value = readList(KEY_RECENT)
    visibleTools.value = readVisibleTools()
    collapsed.value = readFlag(KEY_COLLAPSED)
    theme.value = getInitialTheme()
    compactHeader.value = getInitialCompactHeader()
    closeAction.value = getInitialCloseAction()
    restoreSession.value = getInitialRestoreSession()
    applyTheme(theme.value)
}

export function usePreferences() {
    function isFavorite(id) {
        return favorites.value.includes(id)
    }

    // 收藏 / 取消收藏；新增的收藏放在最前
    function toggleFavorite(id) {
        if (!id) {
            return
        }
        const index = favorites.value.indexOf(id)
        if (index >= 0) {
            favorites.value.splice(index, 1)
            return
        }
        favorites.value.unshift(id)
    }

    // 记录最近使用：去重后置顶，超出上限截断
    function pushRecent(id) {
        if (!id) {
            return
        }
        const next = recent.value.filter((item) => item !== id)
        next.unshift(id)
        recent.value = next.slice(0, RECENT_LIMIT)
    }

    function clearRecent() {
        recent.value = []
    }

    // 清理已下线的工具 ID，并把新上线的工具自动并入可见列表，避免被旧 localStorage 拦截
    function prune(validIds) {
        if (!validIds || validIds.length === 0) return
        const valid = new Set(validIds)
        favorites.value = favorites.value.filter((id) => valid.has(id))
        recent.value = recent.value.filter((id) => valid.has(id))

        // 自动识别新工具：若存在于 validIds 但不在 visibleTools 中，自动追加进来
        const currentVisible = new Set(visibleTools.value)
        const known = readList(KEY_KNOWN_TOOLS)
        const knownIds = new Set(known)
        validIds.forEach((id) => {
            // Existing installations have no known list yet. Preserve their
            // explicit selection on first migration; only later additions show.
            if (known.length && !knownIds.has(id) && !currentVisible.has(id)) {
                visibleTools.value.push(id)
            }
        })
        // 清理已从后端移除的无效 ID
        visibleTools.value = visibleTools.value.filter((id) => valid.has(id))
        writeList(KEY_KNOWN_TOOLS, validIds)
    }

    function toggleCollapsed() {
        collapsed.value = !collapsed.value
    }

    function toggleTheme() {
        theme.value = theme.value === 'dark' ? 'light' : 'dark'
    }

    function setTheme(val) {
        if (val === 'light' || val === 'dark') {
            theme.value = val
        }
    }

    function isToolVisible(id) {
        return visibleTools.value.includes(id)
    }

    function setToolVisible(id, visible) {
        if (!id) return
        const index = visibleTools.value.indexOf(id)
        if (visible && index === -1) {
            visibleTools.value.push(id)
        } else if (!visible && index >= 0) {
            visibleTools.value.splice(index, 1)
        }
    }

    function setAllToolsVisible(allIds, visible) {
        if (visible) {
            visibleTools.value = Array.from(new Set(allIds || []))
        } else {
            visibleTools.value = []
        }
    }

    function resetVisibleTools() {
        visibleTools.value = [...DEFAULT_VISIBLE_TOOLS]
    }

    function reload() {
        reloadPreferences()
    }

    return {
        theme,
        toggleTheme,
        setTheme,
        favorites,
        recent,
        visibleTools,
        DEFAULT_VISIBLE_TOOLS,
        isToolVisible,
        setToolVisible,
        setAllToolsVisible,
        resetVisibleTools,
        collapsed,
        limit: RECENT_LIMIT,
        isFavorite,
        toggleFavorite,
        pushRecent,
        clearRecent,
        prune,
        compactHeader,
        setCompactHeader: (val) => { compactHeader.value = !!val },
        toggleCompactHeader: () => { compactHeader.value = !compactHeader.value },
        closeAction,
        setCloseAction: (val) => { closeAction.value = val },
        restoreSession,
        setRestoreSession: (val) => { restoreSession.value = !!val },
        toggleRestoreSession: () => { restoreSession.value = !restoreSession.value },
        toggleCollapsed,
    }
}
