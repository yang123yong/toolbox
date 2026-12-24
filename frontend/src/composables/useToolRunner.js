import { useToolFeedback, errorMessage, recordToolError, updateConnection } from './toolFeedback.js'

export const FRONTEND_PAYLOAD_LIMIT = 256 * 1024
const polls = new Set(['status', 'get-status', 'get_status', 'poll', 'logs', 'get-ports', 'packet-detail', 'export-packets', 'load-capture', 'release-capture', 'since'])

export function useToolRunner(toolInput) {
    const toolId = typeof toolInput === 'object' && toolInput !== null ? toolInput.id : toolInput
    const state = useToolFeedback(toolId)
    let generation = 0
    let connectionRequest = 0
    const pending = new Set()

    function reset() {
        generation++
        connectionRequest++
        pending.clear()
        Object.assign(state, {running: false, status: 'idle', statusText: '就绪', elapsed: 0, result: null, error: ''})
    }

    async function execute(payload, request) {
        if (!globalThis.window?.go?.main?.App?.RunTool) {
            throw new Error('当前预览未连接桌面后端，请在工具箱应用中操作')
        }
        const result = await window.go.main.App.RunTool(toolId, JSON.stringify(payload))
        if (result?.ok === false || result?.success === false || (result?.error && Object.keys(result).every(key => ['error', 'message'].includes(key)))) throw new Error(result.error || result.message || '操作失败')
        if (request === connectionRequest) updateConnection(toolId, payload, result)
        return result
    }

    async function run(payload = {}, okText = '') {
        const current = ++generation
        const request = ++connectionRequest
        pending.add(current)
        Object.assign(state, {running: true, status: 'running', statusText: '处理中…', error: '', result: null})
        const startedAt = performance.now()
        try {
            const result = await execute(payload, request)
            if (current === generation) {
                Object.assign(state, {result, elapsed: Math.round(performance.now() - startedAt), status: 'ok', statusText: okText || '操作完成'})
            }
            return result
        } catch (error) {
            const message = errorMessage(error)
            recordToolError(toolId, payload.action || 'run', error)
            if (current === generation) Object.assign(state, {result: null, elapsed: Math.round(performance.now() - startedAt), status: 'error', statusText: message, error: message})
            return null
        } finally {
            pending.delete(current)
            state.running = pending.size > 0
        }
    }

    async function silentRun(payload = {}, { throwOnError = false } = {}) {
        const request = ++connectionRequest
        try {
            const result = await execute(payload, request)
            if (request === connectionRequest && !polls.has(payload.action)) Object.assign(state, {status: 'ok', statusText: '操作完成', error: ''})
            return result
        } catch (error) {
            const message = errorMessage(error)
            recordToolError(toolId, payload.action || 'background', error)
            if (request !== connectionRequest) { if (throwOnError) throw new Error(message); return null }
            if (!polls.has(payload.action)) Object.assign(state, {status: 'error', statusText: message, error: message})
            else if (state.connection === 'connected') {
                state.connection = 'unknown'
                state.connectionText = '状态获取失败，请检查连接'
            }
            if (throwOnError) throw new Error(message)
            return null
        }
    }

    return {state, run, reset, silentRun}
}
