// 网络与 IP 工具集中状态管理与后端指令调度 Composable
import {computed, reactive} from 'vue'
import {useToolRunner} from '@/composables/useToolRunner.js'
import {useClipboard} from '@/composables/useClipboard.js'
import {parseIPConfig} from './useIpconfigParser.js'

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
    const state = reactive({
        loading: false,
        error: '',
        ipconfigMode: 'basic', // 'basic' | 'all'

        // IPv4 / Long 互转（结果就地展示，不进统一输出面板）
        ipv4: DEFAULT_IPV4,
        long: DEFAULT_LONG,
        convert: null,

        // 右侧各交互区块的输入
        pingHost: '',
        domain: '',
        ip: DEFAULT_IP,
        whoisTarget: '',

        // 统一输出面板
        output: emptyOutput(),
    })

    // 统一走后端工具调度：工具 ID 与后端 tools.Info.ID 一致
    const {state: runner, run} = useToolRunner('net-ip')
    const {copied, copy} = useClipboard()

    // 最近一次执行的动作，供 Ctrl + Enter 重跑
    let lastRun = () => refreshIPConfig('basic')

    // call 执行一次后端调用，成功时把结果交给 apply 落到界面上
    async function call(payload, okText, apply) {
        lastRun = () => call(payload, okText, apply)

        state.loading = true
        state.error = ''

        const result = await run(payload, okText)
        if (runner.error) {
            state.error = runner.error
            state.loading = false
            return null
        }

        state.loading = false
        if (apply && result) {
            apply(result)
        }
        return result
    }

    function rerun() {
        lastRun()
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
        const target = state.pingHost.trim() || '127.0.0.1'
        return call({action: 'ping', host: target}, 'Ping 测试完成', (result) => {
            setOutput('ping', {
                command: result.command || `ping ${target}`,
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
            })
        })
    }

    function resolveDomain() {
        const dom = state.domain.trim() || 'example.com'
        return call({action: 'resolve', domain: dom}, '域名解析完成', (result) => {
            if (result.primary) {
                state.ip = result.primary
            }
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
        outputText,
        hasOutput,
        outputLevelClass,
        convertText,
        rerun,
        clearOutput,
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
