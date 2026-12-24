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

    // 当前分类不再区分「通用 / 桌面特有」（isDesktop 恒为 false），
    // desktop 字段保留为空数组以兼容既有组件（SideBar / WelcomeView / useAppCatalogViews）。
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
// 独立浏览器预览模式下的兜底分类（当未连接 Wails 桌面后端时）
const FALLBACK_CATEGORIES = [
    {key: 'convert', name: '转换与编码', icon: 'shuffle', order: 10},
    {key: 'crypto', name: '安全与校验', icon: 'lock', order: 20},
    {key: 'text', name: '文本与文件', icon: 'text', order: 30},
    {key: 'network', name: '网络工具', icon: 'globe', order: 40},
    {key: 'communication', name: '通信调试', icon: 'activity', order: 50},
    {key: 'protocol', name: '协议解析', icon: 'plug', order: 60},
    {key: 'dev', name: '服务与数据', icon: 'code', order: 70},
    {key: 'system', name: '系统与桌面', icon: 'monitor', order: 80},
    {key: 'misc', name: '未分类', icon: 'box', order: 900},
]

// 独立浏览器预览模式下的兜底工具清单
const FALLBACK_TOOLS = [
    {id: 'hex-convert', name: 'Hex 进制转换', description: '16进制/大小端数值转换、Base64与Hex互转、字符串与Hex编解码及多进制换算', category: 'convert', icon: 'shuffle', docPath: 'docs/Hex进制转换使用说明.md'},
    {id: 'json-formatter', name: 'JSON 格式化', description: '格式化或压缩 JSON 文本，并统计输出字节数', category: 'convert', icon: 'braces', docPath: 'docs/JSON格式化使用说明.md'},
    {id: 'timestamp-conv', name: '时间戳转换', description: 'Unix 时间戳与日期时间互转，支持多时区', category: 'convert', icon: 'clock', docPath: 'docs/时间戳转换使用说明.md'},
    {id: 'image-base64', name: '图片 Base64 编码', description: '图片与 Base64 字符串双向转换', category: 'convert', icon: 'image', docPath: 'docs/图片Base64互转使用说明.md'},
    {id: 'qrcode', name: '二维码工具', description: '二维码生成与解析：文本/链接生成二维码图片，拖拽或粘贴图片识别', category: 'convert', icon: 'qrcode', docPath: 'docs/二维码工具使用说明.md'},
    {id: 'hash-calc', name: 'Hash 计算器', description: '文本与文件哈希摘要计算', category: 'crypto', icon: 'lock', docPath: 'docs/Hash计算器使用说明.md'},
    {id: 'license-issuer', name: '授权签发工具', description: '离线许可证签发与密钥生成', category: 'crypto', icon: 'shield', docPath: 'docs/授权签发工具使用说明.md'},
    {id: 'quick-notepad', name: '随手记 / 笔记本', description: '开发者树状随手记，支持 Markdown 预览与全文搜索', category: 'text', icon: 'edit', docPath: 'docs/随手记笔记本使用说明.md'},
    {id: 'code-editor', name: '代码与文件编辑器', description: '多标签代码与文本编辑器，支持打开文件夹文件树、日志/配置语法高亮与编码转换', category: 'text', icon: 'code', docPath: 'docs/代码编辑器使用说明.md'},
    {id: 'log-viewer', name: '大文件日志查看器', description: 'GB 级日志流式查看，支持搜索、实时跟踪与 UTF-8/GBK 编码识别', category: 'text', icon: 'file', docPath: 'docs/大文件日志查看器使用说明.md'},
    {id: 'text-diff', name: '文本对比', description: '文本与代码差异对比工具', category: 'text', icon: 'text', docPath: 'docs/文本对比使用说明.md'},
    {id: 'archiver', name: '压缩与解压', description: 'ZIP/TAR/GZ/BZ2 归档浏览、解压与打包', category: 'text', icon: 'archive', docPath: 'docs/压缩与解压使用说明.md'},
    {id: 'static-server', name: '静态文件服务器', description: '本地目录一键启动 HTTP 静态资源服务', category: 'network', icon: 'globe', docPath: 'docs/本地静态服务使用说明.md'},
    {id: 'web-browser', name: '内嵌网页浏览器', description: '多标签页内嵌极简浏览器', category: 'network', icon: 'globe', docPath: 'docs/内嵌网页浏览器使用说明.md'},
    {id: 'net-ip', name: '网络 / IP', description: '本机网络诊断、公网 IP 与 IP 换算', category: 'network', icon: 'globe', docPath: 'docs/网络IP计算使用说明.md'},
    {id: 'lan-ip-scan', name: '局域网 IP 扫描', description: '内网活跃主机并发探测', category: 'network', icon: 'globe', docPath: 'docs/局域网设备扫描使用说明.md'},
    {id: 'socket-sniffer', name: '网络抓包工具', description: '网络通信报文捕获与嗅探分析', category: 'network', icon: 'shuffle', docPath: 'docs/Socket抓包分析使用说明.md'},
    {id: 'ping-trace', name: 'Ping 与路由追踪', description: '连续 Ping 延迟监测与路由逐跳诊断', category: 'network', icon: 'activity', docPath: 'docs/Ping与路由追踪使用说明.md'},
    {id: 'port-inspector', name: '端口占用排查', description: '查询本机端口占用与关联进程，支持结束进程', category: 'network', icon: 'cpu', docPath: 'docs/端口占用排查使用说明.md'},
    {id: 'serial-debugger', name: '串口调试工具', description: 'COM 端口通信、十六进制与 ASCII 收发', category: 'communication', icon: 'plug', docPath: 'docs/串口调试工具使用说明.md'},
    {id: 'tcp-debugger', name: 'TCP 调试工具', description: 'TCP Client / Server 连接与报文收发调试', category: 'communication', icon: 'network', docPath: 'docs/TCP调试工具使用说明.md'},
    {id: 'websocket-debugger', name: 'WebSocket 调试', description: 'WebSocket 客户端与 Mock 服务端长连接调试', category: 'communication', icon: 'network', docPath: 'docs/WebSocket调试工具使用说明.md'},
    {id: 'http-client', name: 'HTTP 调试', description: 'HTTP 接口请求调试，支持多环境与 cURL 导入导出', category: 'communication', icon: 'globe', docPath: 'docs/HTTP接口调试使用说明.md'},
    {id: 'mqtt-client', name: 'MQTT 客户端', description: 'MQTT Broker 连接调试、多主题订阅与消息收发', category: 'communication', icon: 'mqtt', docPath: 'docs/MQTT调试工具使用说明.md'},
    {id: 'mqtt-server', name: 'MQTT 服务端', description: '内嵌 MQTT Broker 调试服务器，支持 TCP/WebSocket', category: 'communication', icon: 'server', docPath: 'docs/MQTT服务端使用说明.md'},
    {id: 'hj212', name: 'HJ212 报文工具', description: '环保协议报文打包、解析与校验', category: 'protocol', icon: 'plug', docPath: 'docs/HJ212报文工具使用说明.md'},
    {id: 'modbus-debugger', name: 'Modbus 报文助手', description: 'Modbus RTU/TCP 报文解析与 CRC16 校验', category: 'protocol', icon: 'cpu', docPath: 'docs/Modbus报文工具使用说明.md'},
    {id: 'w200p-watch', name: '欧孚 W200P 腕表协议', description: 'W200P 腕表协议解析与报文构建', category: 'protocol', icon: 'plug', docPath: 'docs/欧孚W200P手表调试使用说明.md'},
    {id: 'ssh-client', name: 'SSH 终端与 SFTP', description: '远程主机连接、终端与 SFTP 文件管理', category: 'dev', icon: 'terminal', docPath: 'docs/SSH终端与SFTP工具使用说明.md'},
    {id: 'redis-client', name: 'Redis 调试工具', description: 'Redis 连接调试、键浏览与可视化编辑', category: 'dev', icon: 'database', docPath: 'docs/Redis调试工具使用说明.md'},
    {id: 'database-client', name: '数据库管理工具', description: 'MySQL / SQLite 连接、表数据浏览与 SQL 控制台', category: 'dev', icon: 'database', docPath: 'docs/数据库客户端使用说明.md'},
    {id: 'sys-info', name: '系统信息', description: 'CPU、内存、磁盘与系统网络概况', category: 'system', icon: 'monitor', docPath: 'docs/系统信息使用说明.md'},
    {id: 'screenshot', name: '屏幕截图', description: '框选/长截屏、离线 OCR 与图像标注', category: 'system', icon: 'crop', docPath: 'docs/截图工具使用说明.md'},
    {id: 'pet-care', name: '宠物小窝', description: '悠悠的心情、好感与日常照顾', category: 'system', icon: 'paw', docPath: 'docs/宠物小窝使用说明.md', keywords: ['宠物', '好感', '心情', '宠物小屋', '小屋']},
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
