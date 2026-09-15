// 剪贴板写入：优先浏览器 Clipboard API，失败时回落到 Wails 运行时实现。
import {ref} from 'vue'
import {ClipboardSetText} from '@wailsjs/runtime/runtime'

export function useClipboard({resetDelay = 1600} = {}) {
    const copied = ref(false)
    let timer = null

    async function copy(text) {
        if (!text) {
            return false
        }

        try {
            if (navigator.clipboard && navigator.clipboard.writeText) {
                await navigator.clipboard.writeText(text)
            } else {
                await ClipboardSetText(text)
            }
        } catch (e) {
            try {
                await ClipboardSetText(text)
            } catch (err) {
                return false
            }
        }

        copied.value = true
        if (timer) {
            clearTimeout(timer)
        }
        timer = setTimeout(() => {
            copied.value = false
        }, resetDelay)

        return true
    }

    return {copied, copy}
}
