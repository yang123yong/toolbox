import { ref } from 'vue'
import { OpenToolInNewWindow } from '@wailsjs/go/main/App'
import { useToast } from './useToast.js'

// 全局单例状态：跨所有组件共享启动反馈
const isLaunching = ref(false)
const launchingId = ref('')
const launchingTool = ref('')
const launchProgress = ref(0)
let launchTimer = null
let progressTimer = null

export function useStandaloneLauncher() {
    const { showToast } = useToast()

    // 判断具体某个目标是否正在启动中 (避免所有按钮一并转圈)
    function isTargetLaunching(targetId) {
        return isLaunching.value && launchingId.value === targetId
    }

    async function launchTool(targetId, targetName = '') {
        if (!targetId || isLaunching.value) return false

        isLaunching.value = true
        launchingId.value = targetId
        launchingTool.value = targetName || targetId
        launchProgress.value = 10

        // 1. 立即弹出全局反馈 Toast，毫秒级响应
        showToast(`正在启动「${launchingTool.value}」独立窗口...`, 'info', 2600)

        // 2. 驱动平滑过渡进度条 (0% -> 95% -> 100%)
        if (progressTimer) clearInterval(progressTimer)
        const startTime = Date.now()
        const duration = 1400

        progressTimer = setInterval(() => {
            const elapsed = Date.now() - startTime
            const pct = Math.min(Math.round(10 + (elapsed / duration) * 85), 95)
            launchProgress.value = pct
            if (elapsed >= duration) {
                clearInterval(progressTimer)
                progressTimer = null
            }
        }, 30)

        try {
            await OpenToolInNewWindow(targetId)
            // 成功拉起进程后完成进度
            launchProgress.value = 100
            return true
        } catch (err) {
            console.error('启动独立窗口失败:', err)
            showToast(`启动独立窗口失败: ${err?.message || err}`, 'error', 3000)
            isLaunching.value = false
            launchingId.value = ''
            launchProgress.value = 0
            if (progressTimer) clearInterval(progressTimer)
            return false
        } finally {
            if (launchTimer) clearTimeout(launchTimer)
            launchTimer = setTimeout(() => {
                isLaunching.value = false
                launchingId.value = ''
                launchingTool.value = ''
                launchProgress.value = 0
                if (progressTimer) {
                    clearInterval(progressTimer)
                    progressTimer = null
                }
            }, 1800)
        }
    }

    return {
        isLaunching,
        launchingId,
        launchingTool,
        launchProgress,
        launchTool,
        isTargetLaunching,
    }
}
