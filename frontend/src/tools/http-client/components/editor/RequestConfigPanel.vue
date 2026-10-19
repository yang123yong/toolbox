<!-- HTTP 请求参数配置面板组件 (Params/Body/Headers/Auth/Settings) -->
<script setup>
import TabAuth from './TabAuth.vue'
import TabBody from './TabBody.vue'
import TabHeaders from './TabHeaders.vue'
import TabParams from './TabParams.vue'
import TabSettings from './TabSettings.vue'

defineProps({
  currentReq: {
    type: Object,
    required: true,
  },
  activeReqTab: {
    type: String,
    required: true,
  },
  activeEnv: {
    type: Object,
    default: null,
  },
  activeProject: {
    type: Object,
    default: null,
  },
  formatErrorMsg: {
    type: String,
    default: '',
  },
  cleanTrailingRows: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'update:activeReqTab',
  'on-param-input',
  'remove-table-row',
  'add-table-row',
  'open-env-modal',
  'prettify-json-body',
  'body-param-input',
  'body-param-remove',
  'body-param-add',
])
</script>

<template>
  <div class="request-tabs-box">
    <div class="req-tabs-header">
      <button
        :class="['req-tab-btn', { active: activeReqTab === 'params' }]"
        type="button"
        @click="emit('update:activeReqTab', 'params')"
      >
        Params (Query)
        <span v-if="cleanTrailingRows(currentReq.queryParams).length > 0" class="tab-count-badge">
          {{ cleanTrailingRows(currentReq.queryParams).length }}
        </span>
      </button>

      <button
        :class="['req-tab-btn', { active: activeReqTab === 'body' }]"
        type="button"
        @click="emit('update:activeReqTab', 'body')"
      >
        Body
        <span v-if="currentReq.bodyType !== 'none'" class="tab-dot-badge">●</span>
      </button>

      <button
        :class="['req-tab-btn', { active: activeReqTab === 'headers' }]"
        type="button"
        @click="emit('update:activeReqTab', 'headers')"
      >
        Headers
        <span v-if="cleanTrailingRows(currentReq.headers).length > 0" class="tab-count-badge">
          {{ cleanTrailingRows(currentReq.headers).length }}
        </span>
      </button>

      <button
        :class="['req-tab-btn', { active: activeReqTab === 'auth' }]"
        type="button"
        @click="emit('update:activeReqTab', 'auth')"
      >
        Auth
        <span v-if="currentReq.authType !== 'none'" class="tab-dot-badge">●</span>
      </button>

      <button
        :class="['req-tab-btn', { active: activeReqTab === 'settings' }]"
        type="button"
        @click="emit('update:activeReqTab', 'settings')"
      >
        Settings
      </button>
    </div>

    <!-- 请求选项卡内容区 -->
    <div class="req-tab-body">
      <TabParams
        v-if="activeReqTab === 'params'"
        :query-params="currentReq.queryParams"
        :active-env="activeEnv"
        :clean-trailing-rows="cleanTrailingRows"
        @on-param-input="emit('on-param-input', currentReq.queryParams, $event)"
        @remove-table-row="emit('remove-table-row', currentReq.queryParams, $event)"
        @add-table-row="emit('add-table-row', currentReq.queryParams)"
        @open-env-modal="emit('open-env-modal', { envId: activeProject?.activeEnvId, tab: 'params' })"
      />

      <TabBody
        v-else-if="activeReqTab === 'body'"
        :current-req="currentReq"
        :format-error-msg="formatErrorMsg"
        @prettify-json-body="emit('prettify-json-body')"
        @on-param-input="(type, idx) => emit('body-param-input', type, idx)"
        @remove-table-row="(type, idx) => emit('body-param-remove', type, idx)"
        @add-table-row="(type) => emit('body-param-add', type)"
      />

      <TabHeaders
        v-else-if="activeReqTab === 'headers'"
        :headers="currentReq.headers"
        :active-env="activeEnv"
        :clean-trailing-rows="cleanTrailingRows"
        @on-param-input="emit('on-param-input', currentReq.headers, $event)"
        @remove-table-row="emit('remove-table-row', currentReq.headers, $event)"
        @add-table-row="emit('add-table-row', currentReq.headers)"
        @open-env-modal="emit('open-env-modal', { envId: activeProject?.activeEnvId, tab: 'headers' })"
      />

      <TabAuth
        v-else-if="activeReqTab === 'auth'"
        :current-req="currentReq"
      />

      <TabSettings
        v-else-if="activeReqTab === 'settings'"
        :current-req="currentReq"
      />
    </div>
  </div>
</template>
