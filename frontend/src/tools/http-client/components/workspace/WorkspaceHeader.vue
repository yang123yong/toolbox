<!-- HTTP 客户端工作区顶部项目导航与环境切换栏组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeProject: {
    type: Object,
    default: null,
  },
  activeEnv: {
    type: Object,
    default: null,
  },
  cleanTrailingRows: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits(['return-to-hub', 'open-env-modal', 'change-env'])
</script>

<template>
  <header class="workspace-header">
    <div class="ws-header-left">
      <button class="back-hub-btn" title="返回项目图签中心" @click="emit('return-to-hub')">
        <IconBase name="back" :size="14" />
        <span>项目列表</span>
      </button>
      <span class="ws-divider">/</span>
      <div class="ws-project-title">
        <span class="ws-icon-wrap">
          <IconBase name="folder" :size="15" />
        </span>
        <span class="ws-name">{{ activeProject ? activeProject.name : '项目' }}</span>
      </div>
    </div>

    <div class="ws-header-right">
      <div class="top-env-widget">
        <div
          class="env-status-badge"
          title="点击配置项目环境与全局参数 (Base URL / Headers / Params / 变量)"
          @click="emit('open-env-modal', activeProject?.activeEnvId)"
        >
          <span class="env-bulb">●</span>
          <span class="env-title">{{ activeEnv ? activeEnv.name : '无环境' }}</span>
          <span class="env-url-tag font-mono" :title="activeEnv?.baseUrl">
            {{ activeEnv?.baseUrl || '未设置 Base URL' }}
          </span>
          <span
            v-if="activeEnv && (cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length || cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length)"
            class="env-params-count-pill"
            title="当前环境已配置生效的全局 Header 与 Params"
          >
            {{ cleanTrailingRows(activeEnv.headers || []).filter(h => h.enabled).length + cleanTrailingRows(activeEnv.params || []).filter(p => p.enabled).length }} 个全局参数
          </span>
        </div>

        <select
          :value="activeProject?.activeEnvId"
          class="env-quick-dropdown"
          title="快速切换前置环境"
          @change="emit('change-env', $event.target.value)"
        >
          <option v-for="env in activeProject?.environments" :key="env.id" :value="env.id">
            {{ env.name }} ({{ env.baseUrl }})
          </option>
        </select>

        <button class="env-settings-btn" title="全局 Base URL 与环境全局参数设置" @click="emit('open-env-modal', activeProject?.activeEnvId)">
          <IconBase name="settings" :size="14" />
          <span>全局参数 / Base URL</span>
        </button>
      </div>
    </div>
  </header>
</template>
