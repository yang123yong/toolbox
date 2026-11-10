<!-- SettingsAITab.vue: 设置弹窗 - AI 大模型 (通义千问多模态) 全局配置选项卡 -->
<script setup>
import { ref, onMounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useAI } from '@/composables/useAI.js'
import { useToast } from '@/composables/useToast.js'

const {
  aiConfig,
  isLoadingConfig,
  isSavingConfig,
  isTesting,
  lastTestResult,
  loadConfig,
  saveConfig,
  testConnection,
} = useAI()

const { showToast } = useToast()

const form = ref({
  enabled: true,
  enableThinking: false,
  enableAutonomousPet: true,
  provider: 'dashscope',
  url: 'https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation',
  apiKey: 'sk-ws-H.YLHLRLI.YvG2.MEYCIQDU4158qcNOEco',
  model: 'qwen3.7-plus',
  systemPrompt: '你是 Toolbox 工具箱的桌面智能助手「悠悠」，一位元气可爱、技术过硬的科技少女。你熟悉 Go、Vue、网络协议、数据库、串口与系统运维，能够用亲切自然、简洁明了的中文解答主人的技术疑问。适当带有可爱的语气词（如~、呀、✨），遇到错误时会提醒主人注意。',
  temperature: 0.7,
})

const showApiKey = ref(false)

const PROVIDER_PRESETS = [
  {
    id: 'dashscope',
    name: '通义千问 (DashScope)',
    url: 'https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation',
    defaultModel: 'qwen3.7-plus',
    models: ['qwen3.7-plus', 'qwen-vl-max', 'qwen-vl-plus', 'qwen-plus'],
  },
  {
    id: 'deepseek',
    name: 'DeepSeek (深度求索)',
    url: 'https://api.deepseek.com',
    defaultModel: 'deepseek-flash',
    models: ['deepseek-flash', 'deepseek-v4-pro', 'deepseek-chat', 'deepseek-reasoner'],
  },
  {
    id: 'openai',
    name: 'OpenAI / 兼容接口',
    url: 'https://api.openai.com/v1',
    defaultModel: 'gpt-4o-mini',
    models: ['gpt-4o-mini', 'gpt-4o', 'chatgpt-4o-latest'],
  },
  {
    id: 'ollama',
    name: '本地 Ollama',
    url: 'http://localhost:11434/v1',
    defaultModel: 'qwen2.5:7b',
    models: ['qwen2.5:7b', 'llama3.2-vision', 'deepseek-r1:7b'],
  },
]

function switchProvider(preset) {
  form.value.provider = preset.id
  form.value.url = preset.url
  form.value.model = preset.defaultModel
  if (preset.id === 'deepseek' && form.value.model === 'deepseek-reasoner') {
    form.value.enableThinking = true
  }
}

function selectModel(m) {
  form.value.model = m
  if (m === 'deepseek-reasoner') {
    form.value.enableThinking = true
  }
}

function resetDefaultPrompt() {
  form.value.systemPrompt = '你是 Toolbox 工具箱的桌面智能助手「悠悠」，一位元气可爱、技术过硬的科技少女。你熟悉 Go、Vue、网络协议、数据库、串口与系统运维，能够用亲切自然、简洁明了的中文解答主人的技术疑问。适当带有可爱的语气词（如~、呀、✨），遇到错误时会提醒主人注意。'
}

function resetAllDefaults() {
  form.value = {
    enabled: true,
    enableThinking: false,
    enableAutonomousPet: true,
    provider: 'dashscope',
    url: 'https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation',
    apiKey: 'sk-ws-H.YLHLRLI.YvG2.MEYCIQDU4158qcNOEco',
    model: 'qwen3.7-plus',
    systemPrompt: '你是 Toolbox 工具箱的桌面智能助手「悠悠」，一位元气可爱、技术过硬的科技少女。你熟悉 Go、Vue、网络协议、数据库、串口与系统运维，能够用亲切自然、简洁明了的中文解答主人的技术疑问。适当带有可爱的语气词（如~、呀、✨），遇到错误时会提醒主人注意。',
    temperature: 0.7,
  }
}

async function handleTest() {
  if (!form.value.apiKey && form.value.provider !== 'ollama') {
    showToast('请先输入 API 密钥', 'warn')
    return
  }
  const res = await testConnection(form.value)
  if (res.success) {
    showToast('连通性测试通过！', 'success')
  } else {
    showToast('连接测试失败，请查看下方详情', 'error')
  }
}

async function handleToggleEnabled() {
  const nextVal = form.value.enabled
  const res = await saveConfig(form.value)
  if (res.success) {
    showToast(nextVal ? '已开启 AI 智能体 ✨' : '已关闭 AI 智能体，配置已保存', 'success')
  } else {
    form.value.enabled = !nextVal
    showToast(`保存状态失败: ${res.error}`, 'error')
  }
}

async function handleToggleThinking() {
  const nextVal = form.value.enableThinking
  const res = await saveConfig(form.value)
  if (res.success) {
    showToast(nextVal ? '已开启深度思考模式 💭' : '已关闭深度思考模式', 'info')
  } else {
    form.value.enableThinking = !nextVal
    showToast(`保存状态失败: ${res.error}`, 'error')
  }
}

async function handleToggleAutonomousPet() {
  const nextVal = form.value.enableAutonomousPet
  const res = await saveConfig(form.value)
  if (res.success) {
    showToast(nextVal ? '已开启桌宠 AI 自主感知与灵动行为 ✨' : '已关闭桌宠 AI 自主行为', 'info')
  } else {
    form.value.enableAutonomousPet = !nextVal
    showToast(`保存状态失败: ${res.error}`, 'error')
  }
}

async function handleSave(silent = false) {
  const res = await saveConfig(form.value)
  if (res.success) {
    if (!silent) {
      showToast('AI 大模型配置已成功保存！', 'success')
    }
  } else {
    showToast(`保存失败: ${res.error}`, 'error')
  }
  return res
}

defineExpose({
  handleSave,
  save: handleSave,
})

onMounted(async () => {
  const loaded = await loadConfig()
  if (loaded) {
    form.value = {
      ...form.value,
      ...loaded,
      enabled: loaded.enabled !== false,
      enableThinking: !!loaded.enableThinking,
      enableAutonomousPet: loaded.enableAutonomousPet !== false,
    }
  }
})
</script>

<template>
  <div class="tab-content-panel custom-scroll ai-tab-container">
    <!-- 顶部状态卡片 -->
    <div class="ai-header-card" :class="{ 'card-disabled': !form.enabled }">
      <div class="ai-header-left">
        <div class="ai-header-badge" :class="{ 'badge-disabled': !form.enabled }">
          <IconBase name="sparkle" :size="20" />
        </div>
        <div>
          <div class="ai-title-row">
            <h4 class="ai-header-title">AI 智能体</h4>
            <span class="ai-status-pill" :class="form.enabled ? 'pill-active' : 'pill-inactive'">
              {{ form.enabled ? '已开启' : '已停用' }}
            </span>
          </div>
          <p class="ai-header-subtitle">
            {{ form.enabled ? '赋予桌面萌宠悠悠与工具箱视觉问答、技术解析与智能代码诊断能力' : '当前已全局关闭 AI 问答与视觉分析，桌宠 AI 悬浮入口已隐藏' }}
          </p>
        </div>
      </div>
      <label class="ai-switch-control" :title="form.enabled ? '点击停用 AI 功能 (即刻保存生效)' : '点击开启 AI 功能 (即刻保存生效)'">
        <input
          v-model="form.enabled"
          type="checkbox"
          @change="handleToggleEnabled"
        />
        <span class="ai-switch-slider"></span>
      </label>
    </div>

    <!-- 表单卡片 -->
    <div class="section-card">
      <div class="section-title-wrap">
        <h4 class="section-title">服务接入渠道</h4>
        <span class="section-subtitle">选择大模型提供商预设，可一键切换阿里通义千问、DeepSeek 官方或通用兼容端点</span>
      </div>

      <div class="ai-provider-selector">
        <button
          v-for="p in PROVIDER_PRESETS"
          :key="p.id"
          type="button"
          class="provider-chip"
          :class="{ active: form.provider === p.id }"
          @click="switchProvider(p)"
        >
          <IconBase :name="p.id === 'dashscope' ? 'sparkle' : p.id === 'deepseek' ? 'cpu' : p.id === 'ollama' ? 'server' : 'globe'" :size="13" />
          <span>{{ p.name }}</span>
        </button>
      </div>

      <div class="ai-form-grid" style="margin-top: 14px;">
        <!-- API URL -->
        <div class="ai-form-item">
          <div class="ai-form-label-row">
            <span class="ai-form-label">API 服务端点 (Endpoint URL)</span>
            <span class="ai-form-hint">支持 DashScope、DeepSeek 官方或兼容 /chat/completions</span>
          </div>
          <input
            v-model="form.url"
            type="text"
            class="ai-text-input"
            placeholder="https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
          />
        </div>

        <!-- API Key -->
        <div class="ai-form-item">
          <div class="ai-form-label-row">
            <span class="ai-form-label">API 密钥 (API Key)</span>
            <span class="ai-form-hint">已自动保存至本地加密存储，仅在发起模型请求时由后端加载</span>
          </div>
          <div class="ai-input-wrap">
            <input
              v-model="form.apiKey"
              :type="showApiKey ? 'text' : 'password'"
              class="ai-text-input"
              placeholder="sk-..."
            />
            <button
              type="button"
              class="ai-input-btn"
              :title="showApiKey ? '隐藏密钥' : '显示密钥'"
              @click="showApiKey = !showApiKey"
            >
              <IconBase :name="showApiKey ? 'eye' : 'eye-off'" :size="14" />
            </button>
          </div>
        </div>

        <!-- Model Name -->
        <div class="ai-form-item">
          <div class="ai-form-label-row">
            <span class="ai-form-label">模型代号 (Model)</span>
            <span class="ai-form-hint">支持通义千问视觉大模型 (如 qwen3.7-plus) 及任意兼容模型</span>
          </div>
          <input
            v-model="form.model"
            type="text"
            class="ai-text-input"
            placeholder="qwen3.7-plus"
          />
          <div class="ai-model-chips">
            <span
              v-for="tag in (PROVIDER_PRESETS.find(p => p.id === form.provider)?.models || ['qwen3.7-plus', 'qwen-vl-max'])"
              :key="tag"
              class="model-tag"
              @click="selectModel(tag)"
            >
              {{ tag }}
            </span>
          </div>
        </div>

        <!-- System Prompt -->
        <div class="ai-form-item">
          <div class="ai-form-label-row">
            <span class="ai-form-label">智能体人设与系统提示词 (System Prompt)</span>
            <button
              type="button"
              class="text-btn"
              style="font-size: 11px; color: #009688; cursor: pointer; background: none; border: none;"
              @click="resetDefaultPrompt"
            >
              恢复默认人设
            </button>
          </div>
          <textarea
            v-model="form.systemPrompt"
            class="ai-text-input ai-textarea"
            rows="3"
            placeholder="设定悠悠的性格、语气和专业领域知识..."
          ></textarea>
        </div>

        <!-- Temperature -->
        <div class="ai-form-item">
          <div class="ai-form-label-row">
            <span class="ai-form-label">随机性 / 探索度 (Temperature)</span>
            <span class="ai-form-hint">数值越低越严谨精准，数值越高越活泼发散</span>
          </div>
          <div class="ai-range-row">
            <input
              v-model.number="form.temperature"
              type="range"
              min="0"
              max="1.5"
              step="0.05"
              class="ai-range-slider"
            />
            <span class="ai-range-val">{{ form.temperature.toFixed(2) }}</span>
          </div>
        </div>

        <!-- 深度思考模式 (Thinking / Reasoning Mode) -->
        <div class="ai-form-item">
          <div class="ai-setting-row">
            <div class="ai-setting-info">
              <div class="ai-setting-title-wrap">
                <span class="ai-form-label">深度思考模式 (Thinking / Reasoning Mode)</span>
                <span v-if="form.enableThinking" class="ai-thinking-badge">已启用思维链</span>
              </div>
              <span class="ai-form-hint">
                开启后大模型将在回答前展开逻辑推理过程（支持 DeepSeek-R1 / Qwen-Max / OpenAI o系列思维链，常规模型亦将展现深度推导）
              </span>
            </div>
            <label class="ai-switch-control" :title="form.enableThinking ? '点击关闭深度思考模式 (即刻生效)' : '点击开启深度思考模式 (即刻生效)'">
              <input
                v-model="form.enableThinking"
                type="checkbox"
                @change="handleToggleThinking"
              />
              <span class="ai-switch-slider"></span>
            </label>
          </div>
        </div>

        <!-- AI 灵动桌宠自主行为 (Autonomous Pet Behavior) -->
        <div class="ai-form-item">
          <div class="ai-setting-row">
            <div class="ai-setting-info">
              <div class="ai-setting-title-wrap">
                <span class="ai-form-label">AI 灵动桌宠自主感知 (Autonomous Behavior)</span>
                <span v-if="form.enableAutonomousPet" class="ai-thinking-badge" style="background: rgba(16, 185, 129, 0.15); color: #10b981; border-color: rgba(16, 185, 129, 0.3);">已开启自省</span>
              </div>
              <span class="ai-form-hint">
                开启后桌宠「悠悠」将感知当前作息与工作情境，低频自发进行趣味自言自语与情景动作（3~6 分钟一次心跳，轻量低消耗）
              </span>
            </div>
            <label class="ai-switch-control" :title="form.enableAutonomousPet ? '点击关闭桌宠自主行为 (即刻生效)' : '点击开启桌宠自主行为 (即刻生效)'">
              <input
                v-model="form.enableAutonomousPet"
                type="checkbox"
                @change="handleToggleAutonomousPet"
              />
              <span class="ai-switch-slider"></span>
            </label>
          </div>
        </div>
      </div>

      <!-- 连通性测试结果面板 -->
      <div v-if="lastTestResult" class="ai-test-feedback" :class="lastTestResult.success ? 'success' : 'error'">
        <IconBase :name="lastTestResult.success ? 'check' : 'alert-circle'" :size="16" />
        <div>
          <strong>{{ lastTestResult.success ? '连接测试通过' : '测试遇到异常' }}</strong>
          <div>{{ lastTestResult.message }}</div>
        </div>
      </div>

      <!-- 底部操作按钮 -->
      <div class="ai-footer-bar">
        <button
          type="button"
          class="ai-btn ai-btn-secondary"
          @click="resetAllDefaults"
        >
          恢复初始参数
        </button>

        <div class="ai-actions-right">
          <button
            type="button"
            class="ai-btn ai-btn-secondary"
            :disabled="isTesting"
            @click="handleTest"
          >
            <IconBase v-if="!isTesting" name="activity" :size="13" />
            <span v-if="isTesting">连通性测试中...</span>
            <span v-else>测试连通性</span>
          </button>

          <button
            type="button"
            class="ai-btn ai-btn-primary"
            :disabled="isSavingConfig"
            @click="handleSave"
          >
            <IconBase name="save" :size="13" />
            <span>{{ isSavingConfig ? '正在保存...' : '保存配置' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

