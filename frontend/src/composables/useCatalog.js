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

// 独立浏览器预览模式下的兜底分类（当未连接 Wails 桌面后端时）
const FALLBACK_CATEGORIES = [
    {key: 'convert', name: '转换与格式化', icon: 'shuffle', order: 10},
    {key: 'crypto', name: '加密与安全', icon: 'lock', order: 20},
    {key: 'text', name: '笔记与文本', icon: 'text', order: 30},
    {key: 'network', name: '网络工具', icon: 'globe', order: 40},
    {key: 'dev', name: '开发辅助', icon: 'code', order: 50},
    {key: 'communication', name: '通信调试', icon: 'activity', order: 190, isDesktop: true},
    {key: 'protocol', name: '协议调试', icon: 'plug', order: 200, isDesktop: true},
    {key: 'system', name: '本地系统', icon: 'monitor', order: 210, isDesktop: true},
    {key: 'misc', name: '未分类', icon: 'box', order: 900},
]

// 独立浏览器预览模式下的兜底工具清单
const FALLBACK_TOOLS = [
    {id: 'ssh-client', name: 'SSH 远程终端', description: '远程主机连接、终端与 SFTP 文件管理', category: 'communication', icon: 'terminal'},
    {id: 'pet-care', name: '宠物小窝', description: '悠悠的心情、好感与日常照顾', category: 'system', icon: 'paw', keywords: ['宠物', '好感', '心情', '宠物小屋', '小屋'], docPath: 'docs/宠物小窝使用说明.md'},
    {id: 'json-formatter', name: 'JSON 格式化', description: 'JSON 缩进美化、压缩与语法校验', category: 'convert', icon: 'braces', docPath: 'docs/JSON格式化使用说明.md'},
    {id: 'hex-convert', name: 'Hex 进制转换', description: '16进制/大小端数值转换、Base64与Hex互转、字符串与Hex编解码及多进制换算', category: 'convert', icon: 'shuffle', docPath: 'docs/Hex进制转换使用说明.md'},
    {id: 'quick-notepad', name: '随手记', description: '轻量树形笔记与草稿本', category: 'text', icon: 'text'},
    {id: 'timestamp-conv', name: '时间戳转换', description: 'Unix 时间戳与北京时间双向转换', category: 'convert', icon: 'clock', docPath: 'docs/时间戳转换使用说明.md'},
    {id: 'net-ip', name: '网络 / IP 工具', description: 'IP 进制转换、Ping 测试与网卡诊断', category: 'network', icon: 'globe'},
    {id: 'lan-ip-scan', name: '局域网 IP 扫描', description: '内网活跃主机并发探测与端口扫描', category: 'network', icon: 'search'},
    {id: 'image-base64', name: '图片 / Base64 互转', description: '本地图片与 DataURL 双向编解码', category: 'convert', icon: 'image', docPath: 'docs/图片Base64互转使用说明.md'},
    {id: 'hj212', name: 'HJ212 报文工具', description: '环保协议报文打包、解析与校验', category: 'protocol', icon: 'file', docPath: 'docs/HJ212报文工具使用说明.md'},
    {id: 'tcp-debugger', name: 'TCP 调试工具', description: 'TCP Client / Server 连接与报文收发调试', category: 'communication', icon: 'plug'},
    {id: 'serial-debugger', name: '串口调试工具', description: 'COM 端口通信、十六进制与 ASCII 收发', category: 'communication', icon: 'plug'},
    {id: 'w200p-watch', name: 'W200P 报文监视', description: 'W200P 工业协议数据包抓包与监视', category: 'protocol', icon: 'monitor'},
    {id: 'socket-sniffer', name: '网络抓包工具', description: '网络通信报文捕获与嗅探分析', category: 'network', icon: 'shuffle'},
    {id: 'http-client', name: 'HTTP 接口调试', description: '轻量 REST API 接口测试与调试', category: 'communication', icon: 'globe'},
    {id: 'web-browser', name: '内嵌网页浏览器', description: '多标签页内嵌极简浏览器', category: 'network', icon: 'globe', docPath: 'docs/内嵌网页浏览器使用说明.md'},
    {id: 'sys-info', name: '系统信息', description: 'CPU、内存、磁盘与系统网络概况', category: 'system', icon: 'monitor'},
    {id: 'static-server', name: '静态文件服务器', description: '本地目录一键启动 HTTP 静态资源服务', category: 'network', icon: 'globe'},
    {id: 'hash-calc', name: 'Hash 计算器', description: '文本与文件哈希摘要计算', category: 'crypto', icon: 'lock', docPath: 'docs/Hash计算器使用说明.md'},
    {id: 'text-diff', name: '文本对比', description: '文本与代码差异对比工具', category: 'text', icon: 'text', docPath: 'docs/文本对比使用说明.md'},
    {id: 'mqtt-client', name: 'MQTT 客户端', description: '支持 MQTT Broker 连接调试、多主题订阅管理、消息收发高亮与数据流过滤', category: 'communication', icon: 'mqtt'},
    {id: 'mqtt-server', name: 'MQTT 服务端', description: '轻量级内嵌 MQTT Broker 调试服务器：支持 MQTT 3.1.1/5.0、TCP/WebSocket 双监听与全量抓包', category: 'communication', icon: 'server'},
    {id: 'redis-client', name: 'Redis 调试工具', description: '轻量 Redis 数据库客户端与键值监视器', category: 'communication', icon: 'database'},
    {id: 'database-client', name: '数据库客户端', description: '支持 MySQL, SQLite, PostgreSQL 数据查询与结构管理', category: 'communication', icon: 'database'},
    {id: 'websocket-debugger', name: 'WebSocket 调试', description: '全能 WebSocket 客户端与 Mock 服务端长连接调试', category: 'communication', icon: 'network', docPath: 'docs/WebSocket调试工具使用说明.md'},
]

async function load(force = false) {
    if (loaded && !force) {
        return
    }
    loading.value = true
    error.value = ''
    try {
        // 检查是否存在 Wails 运行时注入的 window.go
        if (typeof window === 'undefined' || !window?.go?.main?.App?.ListTools) {
            console.warn('[Toolbox] 当前运行在独立外部浏览器中（未检测到 window.go）。已自动载入前端预览目录。若需完整调试 Go 后端，请在项目根目录运行 wails dev 并在桌面窗口中按 F12 调试。')
            rawTools.value = FALLBACK_TOOLS
            categories.value = FALLBACK_CATEGORIES
            loaded = true
            return
        }

        const [toolList, categoryList] = await Promise.all([ListTools(), ListCategories()])
        rawTools.value = toolList || []
        categories.value = categoryList || []
        loaded = true
    } catch (e) {
        error.value = `工具目录加载失败：${e?.message || e}`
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
