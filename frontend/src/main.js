import {createApp} from 'vue'
import App from './App.vue'
import './style.css'
import './styles/tool-common.css'

async function bootstrap() {
    try {
        const params = typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null
        const tool = params ? (params.get('tool') || params.get('standalone') || '') : ''
        if (tool === 'pet' || (params && params.get('pet') === '1')) {
            document.documentElement.classList.add('pet-mode')
            document.body.classList.add('pet-mode')
            document.documentElement.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
            document.body.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
        } else if (window?.go?.main?.App?.GetStartupTool) {
            const startup = await window.go.main.App.GetStartupTool()
            if (startup === 'pet') {
                document.documentElement.classList.add('pet-mode')
                document.body.classList.add('pet-mode')
                document.documentElement.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
                document.body.style.backgroundColor = 'rgba(0, 0, 0, 0.001)'
            }
        }
    } catch (e) {}

    createApp(App).mount('#app')
}

bootstrap()

