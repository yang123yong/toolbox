import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import {fileURLToPath, URL} from 'node:url'

// https://vitejs.dev/config/
export default defineConfig(({ mode }) => ({
    plugins: [vue()],
    server: {
        // The frontend and Go share the pet action manifest in internal/ai.
        fs: { allow: [fileURLToPath(new URL('..', import.meta.url))] },
    },
    resolve: {
        alias: {
            '@': fileURLToPath(new URL('./src', import.meta.url)),
            '@wailsjs': fileURLToPath(new URL('./wailsjs', import.meta.url)),
        },
    },
    esbuild: {
        drop: mode === 'production' ? ['console', 'debugger'] : [],
        legalComments: 'none',
    },
    build: {
        emptyOutDir: true,
        target: 'es2021',
        minify: 'esbuild',
        cssMinify: true,
        reportCompressedSize: false,
        chunkSizeWarningLimit: 1000,
        rollupOptions: {
            output: {
                manualChunks(id) {
                    if (id.includes('@xterm')) {
                        return 'xterm-vendor'
                    }
                    if (id.includes('node_modules/vue')) {
                        return 'vue-vendor'
                    }
                },
            },
        },
    },
}))
