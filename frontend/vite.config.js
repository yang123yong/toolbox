import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import {fileURLToPath, URL} from 'node:url'

// https://vitejs.dev/config/
export default defineConfig({
    plugins: [vue()],
    resolve: {
        // @      -> frontend/src        （业务代码）
        // @wailsjs -> frontend/wailsjs   （Wails 自动生成的 Go 绑定）
        alias: {
            '@': fileURLToPath(new URL('./src', import.meta.url)),
            '@wailsjs': fileURLToPath(new URL('./wailsjs', import.meta.url)),
        },
    },
})
