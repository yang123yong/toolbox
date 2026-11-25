// 网络与 IP 工具集中状态管理与后端指令调度 Composable
import {computed, onBeforeUnmount, reactive, ref, watch} from 'vue'
import {useToolRunner} from '@/composables/useToolRunner.js'
import {useClipboard} from '@/composables/useClipboard.js'
import {parseIPConfig} from './useIpconfigParser.js'
import {loadNetIpPrefs, saveNetIpPrefs} from '../utils/netIpPrefs.js'

// 默认值：ipv4 / Long 为一组互为转换结果的值，IP 默认本机环回地址
export const DEFAULT_IPV4 = '192.168.1.3'
export const DEFAULT_LONG = '3232235779'
export const DEFAULT_IP = '127.0.0.1'

// 各执行动作在统一输出面板中的标题
export const OUTPUT_TITLES = {
    ipconfig: 'Windows IP 配置 (ipconfig)',
    'my-ip': '公网 IP 与归属地查询',
    ping: 'PING 连通性测试',
    flushdns: 'DNS 解析缓存清理',
    'local-ipv4': '本机 IPv4 地址列表',
    'local-ipv6': '本机 IPv6 地址列表',
    resolve: '域名 DNS 解析结果',
    whois: 'WHOIS 注册信息查询',
}

// formatLocalAddrBlocks 将后端返回的本机网卡地址列表整理为结构化展示块
export function formatLocalAddrBlocks(items) {
    if (!Array.isArray(items) || items.length === 0) {
        return []
    }
    return items.map((item) => {
        const fields = [
            {
                label: item.family === 'IPv6' ? 'IPv6 地址' : 'IPv4 地址',
                value: `${item.address}${item.prefixLen ? ` /${item.prefixLen}` : ''}`,
                copyValue: item.address,
                pingTarget: item.address,
            },
        ]
        if (item.mask) {
            fields.push({label: '子网掩码', value: item.mask, copyValue: item.mask})
        }
        if (item.scope) {
            fields.push({label: '地址范围', value: item.scope})
        }
        if (item.mac) {
            fields.push({label: '物理地址 (MAC)', value: item.mac, copyValue: item.mac})
        }
        fields.push({
            label: '网卡状态',
            value: item.status === 'up' ? '已启用 (UP)' : '已断开 (DOWN)',
        })
        return {
            name: `${item.interface}${item.index ? ` (#${item.index})` : ''}`,
            fields,
        }
    })
}

// emptyOutput 返回统一输出面板的初始状态
export function emptyOutput() {
    return {
        key: '',
        title: '',
        command: '',
        message: '',
        level: 'idle',
        text: '',
        blocks: [],
    }
}

export function useNetIpState() {
    const initialPrefs = loadNetIpPrefs()

    const state = reactive({
        loading: false,
        error: '',
        ipconfigMode: initialPrefs.ipconfigMode, // 'basic' | 'all'

        // IPv4 / Long 互转（结果就地展示，不进统一输出面板）
        ipv4: initialPrefs.ipv4,
        long: initialPrefs.long,
        convert: null,

        // 右侧各交互区块的输入
        pingHost: initialPrefs.pingHost,
        pingCount: initialPrefs.pingCount,
        domain: initialPrefs.domain,
        ip: '',
        whoisTarget: initialPrefs.whoisTarget,

        // 统一输出面板
        output: emptyOutput(),
    })

    // 自动持久化常用输入与模式偏好到 toolbox.db
    watch(
        () => ({
            ipconfigMode: state.ipconfigMode,
            ipv4: state.ipv4,
            long: state.long,
            pingHost: state.pingHost,
            pingCount: state.pingCount,
            domain: state.domain,
            whoisTarget: state.whoisTarget,
        }),
        (prefs) => {
            saveNetIpPrefs(prefs)
        }
    )

    // 统一走后端工具调度：工具 ID 与后端 tools.Info.ID 一致
    const {state: runner, run} = useToolRunner('net-ip')
    const {copied, copy} = useClipboard()
    const {copy: copySingle} = useClipboard()
    const copiedField = ref('')
    let copiedFieldTimer = null

    onBeforeUnmount(() => {
        if (copiedFieldTimer) {
            clearTimeout(copiedFieldTimer)
            copiedFieldTimer = null
        }
    })

    function copyFieldValue(key, text) {
        if (!text) return
        copySingle(text)
        copiedField.value = key
        if (copiedFieldTimer) {
            clearTimeout(copiedFieldTimer)
        }
        copiedFieldTimer = setTimeout(() => {
            copiedField.value = ''
            copiedFieldTimer = null
        }, 1500)
    }

    // 最近一次执行的动作，供 Ctrl + Enter 重跑
    let lastRun = () => refreshIPConfig(state.ipconfigMode)

    // call 执行一次后端调用，并发保护避免快速连续触发竞态覆盖
    async function call(payload, okText, apply) {
        if (state.loading) {
            return null
        }
        lastRun = () => call(payload, okText, apply)

        state.loading = true
        state.error = ''

        try {
            const result = await run(payload, okText)
            if (runner.error) {
                state.error = runner.error
                return null
            }

            if (apply && result) {
                apply(result)
            }
            return result
        } finally {
            state.loading = false
        }
    }

    function rerun() {
        if (!state.loading) {
            lastRun()
        }
    }

    // setOutput 用一次执行的结果整体刷新统一输出面板
    function setOutput(key, patch) {
        Object.assign(state.output, emptyOutput(), {
            key,
            title: OUTPUT_TITLES[key] || '',
        }, patch)
    }

    function clearOutput() {
        state.output = emptyOutput()
    }

    // —— 各区块动作 ——

    // ipconfig（基础 / all，只读查询）
    function refreshIPConfig(mode) {
        state.ipconfigMode = mode
        return call({action: 'ipconfig', mode}, mode === 'all' ? '已读取 ipconfig /all' : '已读取 ipconfig', (result) => {
            const text = result.output || ''
            setOutput('ipconfig', {
                command: result.command || (mode === 'all' ? 'ipconfig /all' : 'ipconfig'),
                message: result.message,
                level: result.ok ? 'ok' : 'error',
                text,
                blocks: parseIPConfig(text),
            })
        })
    }

    // 查询我的公网 IP
    function queryMyIP() {
        return call({action: 'my-ip'}, '已获取公网 IP', (result) => {
            setOutput('my-ip', {
                command: 'HTTP Public IP Query',
                message: result.location
                    ? `公网 IP: ${result.ip}（${result.location} / ${result.isp || '未知运营商'}）`
                    : `公网 IP: ${result.ip}`,
                level: 'ok',
                text: result.text || '',
            })
        })
    }

    // 两个方向的转换都回填对方输入框，便于连续核对
    function ipv4ToLong() {
        return call({action: 'ipv4-to-long', ipv4: state.ipv4}, 'IPv4 转 Long 完成', (result) => {
            state.convert = result
            state.long = String(result.long)
        })
    }

    function longToIPv4() {
        return call({action: 'long-to-ipv4', long: state.long}, 'Long 转 IPv4 完成', (result) => {
            state.convert = result
            state.ipv4 = result.ipv4
        })
    }

    function doPing() {
        const target = state.pingHost.trim() || DEFAULT_IP
        const count = Number(state.pingCount) || 4
        return call({action: 'ping', host: target, count}, 'Ping 测试完成', (result) => {
            setOutput('ping', {
                command: result.command || `ping -n ${count} ${target}`,
                message: result.summary || result.message,
                level: result.ok ? 'ok' : 'error',
                text: result.output || '',
            })
        })
    }

    function flushDNS() {
        return call({action: 'flushdns'}, '已刷新 DNS 解析缓存', (result) => {
            setOutput('flushdns', {
                command: result.command || 'ipconfig /flushdns',
                message: result.message || '已成功刷新并重置本机 DNS 解析缓存',
                level: result.ok ? 'ok' : 'error',
                text: result.output || '',
            })
        })
    }

    function refreshLocalIPv4() {
        return call({action: 'local-ipv4'}, '已获取本机 IPv4 列表', (result) => {
            setOutput('local-ipv4', {
                command: 'Local IPv4 Addresses',
                message: `共 ${result.count || 0} 个 IPv4 地址 · 采集时间 ${result.collectedAt || '刚刚'}`,
                level: 'ok',
                text: result.text || '',
                blocks: formatLocalAddrBlocks(result.items),
            })
        })
    }

    function refreshLocalIPv6() {
        return call({action: 'local-ipv6'}, '已获取本机 IPv6 列表', (result) => {
            setOutput('local-ipv6', {
                command: 'Local IPv6 Addresses',
                message: `共 ${result.count || 0} 个 IPv6 地址 · 采集时间 ${result.collectedAt || '刚刚'}`,
                level: 'ok',
                text: result.text || '',
                blocks: formatLocalAddrBlocks(result.items),
            })
        })
    }

    function resolveDomain() {
        const dom = state.domain.trim() || 'example.com'
        return call({action: 'resolve', domain: dom}, '域名解析完成', (result) => {
            state.ip = result.primary || ''
            setOutput('resolve', {
                command: `nslookup ${dom}`,
                message: result.primary
                    ? `主地址 ${result.primary} 已回填到下方「回填 IP」框`
                    : '解析完成，未提取到主地址',
                level: 'ok',
                text: result.text || '',
            })
        })
    }

    function lookupWhois() {
        const target = state.whoisTarget.trim() || 'example.com'
        return call({action: 'whois', target}, 'WHOIS 查询完成', (result) => {
            setOutput('whois', {
                command: (result.servers || []).map((hop) => hop.server).join(' → ') || `whois ${target}`,
                message: result.message || '已获取 WHOIS 注册与归属记录',
                level: result.ok ? 'ok' : 'error',
                text: result.output || '',
            })
        })
    }

    // —— 快捷预设填充并执行 ——
    function setPingPreset(host) {
        if (!host) return
        state.pingHost = host
        doPing()
    }

    function setDomainPreset(dom) {
        state.domain = dom
        resolveDomain()
    }

    function setWhoisPreset(target) {
        state.whoisTarget = target
        lookupWhois()
    }

    function setIpv4Preset(ip) {
        state.ipv4 = ip
        ipv4ToLong()
    }

    // —— 展示计算属性 ——
    const outputText = computed(() => state.output.text)
    const hasOutput = computed(() => !!state.output.text || state.output.blocks.length > 0)
    const outputLevelClass = computed(() => (state.output.level === 'error' ? 'tip-error' : 'tip-ok'))

    // 同步底部 ToolLayout 状态栏与命令失败级别（例如 Ping 100% 丢包 / 权限不足）
    const toolStatusLevel = computed(() => {
        if (runner.running || runner.error || runner.status === 'error') {
            return runner.status
        }
        if (state.output.level === 'error') {
            return 'error'
        }
        return runner.status
    })

    const toolStatusText = computed(() => {
        if (runner.running || runner.error || runner.status === 'error') {
            return runner.statusText
        }
        if (state.output.level === 'error') {
            return state.output.message || '命令执行失败'
        }
        return runner.statusText
    })

    const convertText = computed(() => {
        const item = state.convert
        if (!item) {
            return ''
        }
        return [
            `IPv4 地址：${item.ipv4}`,
            `Long 整数：${item.long}`,
            `十六进制：${item.hex}`,
            `二进制表示：${item.binary}`,
            `地址属性：${item.scope}${item.note ? '（' + item.note + '）' : ''}`,
        ].join('\n')
    })

    function copyOutput() {
        if (hasOutput.value) {
            copy(outputText.value)
        }
    }

    return {
        state,
        runner,
        copied,
        copiedField,
        outputText,
        hasOutput,
        outputLevelClass,
        toolStatusLevel,
        toolStatusText,
        convertText,
        rerun,
        clearOutput,
        copyFieldValue,
        refreshIPConfig,
        queryMyIP,
        ipv4ToLong,
        longToIPv4,
        doPing,
        flushDNS,
        refreshLocalIPv4,
        refreshLocalIPv6,
        resolveDomain,
        lookupWhois,
        setPingPreset,
        setDomainPreset,
        setWhoisPreset,
        setIpv4Preset,
        copyOutput,
    }
}
