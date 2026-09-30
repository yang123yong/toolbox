// 剪贴板写入：优先浏览器 Clipboard API，失败时回落到 Wails 运行时实现，并触发统一全局悬浮 Toast 提示。
import { ref } from 'vue'
import { ClipboardSetText } from '@wailsjs/runtime/runtime'
import { useToast } from '@/composables/useToast.js'

const { showToast } = useToast()

export function useClipboard({ resetDelay = 1600 } = {}) {
    const copied = ref(false)
    let timer = null

    async function copy(text, tip = '已成功复制到剪贴板') {
        if (!text) {
            showToast('复制内容为空', 'warn')
            return false
        }

        let success = false
        try {
            if (navigator.clipboard && navigator.clipboard.writeText) {
                await navigator.clipboard.writeText(String(text))
                success = true
            } else {
                await ClipboardSetText(String(text))
                success = true
            }
        } catch (e) {
            try {
                await ClipboardSetText(String(text))
                success = true
            } catch (err) {
                success = false
            }
        }

        if (success) {
            copied.value = true
            if (timer) {
                clearTimeout(timer)
            }
            timer = setTimeout(() => {
                copied.value = false
            }, resetDelay)

            if (tip) {
                showToast(tip, 'success')
            }
            return true
        }

        showToast('复制失败，请检查系统剪贴板权限', 'error')
        return false
    }

    return { copied, copy }
}
