import companionPrompts from '../../../internal/ai/companion_prompt.json' with { type: 'json' }
import { ref } from 'vue'
import { GetAIConfig, SaveAIConfig, TestAIConnection, AskAI } from '@wailsjs/go/main/App'

// 全局响应式状态缓存
const aiConfig = ref({
  enabled: true,
  enableThinking: false,
  enableAutonomousPet: true,
  provider: 'dashscope',
  url: 'https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation',
  apiKey: 'sk-ws-H.YLHLRLI.YvG2.MEYCIQDU4158qcNOEco',
  model: 'qwen3.7-plus',
  systemPrompt: companionPrompts.default,
  temperature: 0.7,
})

const isLoadingConfig = ref(false)
const isSavingConfig = ref(false)
const isTesting = ref(false)
const isAsking = ref(false)
const lastTestResult = ref(null)

export function useAI() {
  async function loadConfig() {
    try {
      isLoadingConfig.value = true
      if (GetAIConfig) {
        const cfg = await GetAIConfig()
        if (cfg) {
          aiConfig.value = { ...aiConfig.value, ...cfg }
        }
      }
    } catch (err) {
      console.warn('加载 AI 配置失败，使用默认值:', err)
    } finally {
      isLoadingConfig.value = false
    }
    return aiConfig.value
  }

  async function saveConfig(customCfg = null) {
    try {
      isSavingConfig.value = true
      const target = customCfg ? { ...customCfg } : { ...aiConfig.value }
      if (SaveAIConfig) {
        await SaveAIConfig(target)
        aiConfig.value = target
      }
      return { success: true }
    } catch (err) {
      console.error('保存 AI 配置失败:', err)
      return { success: false, error: err?.message || String(err) }
    } finally {
      isSavingConfig.value = false
    }
  }

  async function testConnection(customCfg = null) {
    try {
      isTesting.value = true
      lastTestResult.value = null
      const target = customCfg ? { ...customCfg } : { ...aiConfig.value }
      if (!target.apiKey) {
        throw new Error('API Key 不能为空')
      }
      if (TestAIConnection) {
        const reply = await TestAIConnection(target)
        lastTestResult.value = { success: true, message: reply }
        return lastTestResult.value
      }
      throw new Error('Wails 接口未就绪')
    } catch (err) {
      const errMsg = err?.message || String(err)
      lastTestResult.value = { success: false, message: errMsg }
      return lastTestResult.value
    } finally {
      isTesting.value = false
    }
  }

  async function ask(prompt, imageBase64 = '', petContext = '') {
    if (!prompt && !imageBase64) {
      throw new Error('发送内容与图片不能同时为空')
    }
    try {
      isAsking.value = true
      if (window?.go?.main?.App?.AskPetAI) {
        return await window.go.main.App.AskPetAI(prompt, imageBase64, petContext)
      }
      if (AskAI) {
        const resp = await AskAI(prompt, imageBase64)
        return resp
      }
      throw new Error('Wails 接口未就绪')
    } finally {
      isAsking.value = false
    }
  }

  return {
    aiConfig,
    isLoadingConfig,
    isSavingConfig,
    isTesting,
    isAsking,
    lastTestResult,
    loadConfig,
    saveConfig,
    testConnection,
    ask,
  }
}

