// 工具目录（元数据 + 分类）的统一数据源。
//
// 单一真相在后端：工具元数据来自 tools.Registry.List，分类骨架来自 tools.Categories，
// 前端只做「装饰 + 检索 + 分组」，不再重复声明任何工具信息。
// 模块级单例保证整个应用只请求一次后端目录。
import {computed, ref} from 'vue'
import {ListCategories, ListTools} from '@wailsjs/go/main/App'

// 未注册分类的兜底元数据，与后端 tools.CatMisc 对应
const MISC_META = {key: 'misc', name: '未分类', icon: 'box', order: 900, isDesktop: false}

const rawTools = ref([])
const categories = ref([])
const loading = ref(false)
const error = ref('')

// loaded 用模块级布尔而非 ref：它只控制"是否还需要请求"，不参与渲染
let loaded = false

import {usePreferences} from '@/composables/usePreferences.js'

function metaOf(key) {
    return categories.value.find((item) => item.key === key) || MISC_META
}

// allCatalog：把全部后端元数据补齐成前端渲染所需的完整形态（包含被用户隐藏的工具）
const allCatalog = computed(() => rawTools.value.map((tool) => {
    const meta = metaOf(tool.category)
    return {
        ...tool,
        categoryKey: meta.key,
        categoryName: meta.name,
        categoryIcon: meta.icon,
        icon: tool.icon || meta.icon,
        runtime: tool.runtime || 'frontend',
        stage: tool.stage || 'stable',
    }
}))

const {isToolVisible} = usePreferences()

// catalog：仅保留未被用户隐藏的可见工具
const catalog = computed(() => {
    return allCatalog.value.filter((tool) => isToolVisible(tool.id))
})

const byId = computed(() => {
    const map = {}
    allCatalog.value.forEach((tool) => {
        map[tool.id] = tool
    })
    return map
})

// navGroups：导航骨架。移除没有工具的空分类
const navGroups = computed(() => {
    const decorate = (meta) => {
        const list = catalog.value.filter((tool) => tool.categoryKey === meta.key)
        return {...meta, tools: list, count: list.length}
    }
    const items = categories.value.map(decorate)

    // 工具填写了未注册分类时，统一归入「未分类」并合并计数
    const known = new Set(categories.value.map((item) => item.key))
    const orphans = catalog.value.filter((tool) => !known.has(tool.categoryKey))
    const merged = items.map((item) => (item.key === MISC_META.key
        ? {...item, tools: [...item.tools, ...orphans], count: item.count + orphans.length}
        : item))

    // 仅保留包含工具的分类
    const active = merged.filter((item) => item.count > 0)

    return {
        general: active.filter((item) => !item.isDesktop),
        desktop: active.filter((item) => item.isDesktop),
        total: catalog.value.length,
    }
})

// search：名称 > 关键词 > 标签 > 分类 > 描述 的加权命中排序
function search(query) {
    const text = (query || '').trim().toLowerCase()
    if (!text) {
        return []
    }

    const terms = text.split(/\s+/).filter(Boolean)
    const hits = []

    catalog.value.forEach((tool) => {
        const name = (tool.name || '').toLowerCase()
        const description = (tool.description || '').toLowerCase()
        const categoryName = (tool.categoryName || '').toLowerCase()
        const keywords = (tool.keywords || []).map((item) => String(item).toLowerCase())
        const tags = (tool.tags || []).map((item) => String(item).toLowerCase())

        let score = 0
        let matched = true

        terms.forEach((term) => {
            let termScore = 0
            if (name.includes(term)) {
                termScore += 100
            }
            if (keywords.some((item) => item.includes(term))) {
                termScore += 45
            }
            if (tags.some((item) => item.includes(term))) {
                termScore += 25
            }
            if (categoryName.includes(term)) {
                termScore += 15
            }
            if (description.includes(term)) {
                termScore += 10
            }
            if (termScore === 0) {
                matched = false
            }
            score += termScore
        })

        if (matched) {
            hits.push({tool, score})
        }
    })

    return hits
        .sort((a, b) => b.score - a.score || a.tool.name.localeCompare(b.tool.name))
        .map((hit) => hit.tool)
}

async function load(force = false) {
    if (loaded && !force) {
        return
    }
    loading.value = true
    error.value = ''
    try {
        const [toolList, categoryList] = await Promise.all([ListTools(), ListCategories()])
        rawTools.value = toolList || []
        categories.value = categoryList || []
        loaded = true
    } catch (e) {
        error.value = `工具目录加载失败：${e}`
    } finally {
        loading.value = false
    }
}

export function useCatalog() {
    return {
        allCatalog,
        catalog,
        categories,
        navGroups,
        byId,
        loading,
        error,
        load,
        reload: () => load(true),
        search,
    }
}
