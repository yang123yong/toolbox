// 工具执行的统一封装：调用后端 RunTool，并维护「执行中 / 成功 / 失败 + 耗时」状态。
//
// 所有工具页共用同一份状态机，状态栏文案与错误信息因此保持一致。
import {reactive} from 'vue'
import {RunTool} from '@wailsjs/go/main/App'

// 前端执行体量阈值：超过该字节数时，即使 Runtime=frontend 也应下沉后端（方案 4.3）
export const FRONTEND_PAYLOAD_LIMIT = 256 * 1024

export function useToolRunner(toolId) {
    const state = reactive({
        running: false,
        status: 'idle',      // idle | running | ok | error
        statusText: '就绪',
        elapsed: 0,
        result: null,
        error: '',
    })

    function reset() {
        state.running = false
        state.status = 'idle'
        state.statusText = '就绪'
        state.elapsed = 0
        state.result = null
        state.error = ''
    }

    // run 执行一次工具调用：payload 为业务参数对象，okText 为成功时的状态文案
    async function run(payload = {}, okText = '') {
        state.running = true
        state.status = 'running'
        state.statusText = '执行中…'
        state.error = ''
        state.result = null

        const startedAt = performance.now()
        try {
            if (!window?.go?.main?.App?.RunTool) {
                throw new Error('当前为外部浏览器预览模式，未连接 Wails 桌面后端')
            }
            const result = await RunTool(toolId, JSON.stringify(payload))
            state.result = result
            state.elapsed = Math.round(performance.now() - startedAt)
            state.status = 'ok'
            state.statusText = okText || `完成 · 耗时 ${state.elapsed} ms`
        } catch (e) {
            state.elapsed = Math.round(performance.now() - startedAt)
            state.error = String(e?.message || e)
            state.status = 'error'
            state.statusText = state.error
        } finally {
            state.running = false
        }

        return state.result
    }

    // silentRun 静默调用：供定时轮询等后台任务调用，不污染 running/status/statusText
    async function silentRun(payload = {}) {
        try {
            if (!window?.go?.main?.App?.RunTool) {
                return null
            }
            return await RunTool(toolId, JSON.stringify(payload))
        } catch (e) {
            return null
        }
    }

    return {state, run, reset, silentRun}
}
