<script setup>
defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  activeProject: {
    type: Object,
    default: null,
  },
  selectedModalEnvId: {
    type: String,
    default: '',
  },
  selectedModalEnv: {
    type: Object,
    default: null,
  },
  envModalTab: {
    type: String,
    default: 'headers',
  },
  cleanTrailingRows: {
    type: Function,
    required: true,
  },
})

const emit = defineEmits([
  'close',
  'select-env',
  'add-env',
  'remove-env',
  'apply-env',
  'update:envModalTab',
  'param-input',
  'remove-env-row',
  'save',
])
</script>

<template>
  <div v-if="visible" class="modal-backdrop" @click="emit('close')">
    <div class="modal-dialog env-dialog-advanced" @click.stop>
      <div class="modal-header">
        <div class="modal-title-box">
          <h3>环境与全局参数设置 (Base URL / Headers / Params / 变量)</h3>
          <span class="modal-desc-sub">统一配置前置服务地址与全局参数，该环境下的所有接口在发送时将自动继承与合并</span>
        </div>
        <button class="modal-close-btn" @click="emit('close')">✕</button>
      </div>
      <div class="modal-body env-advanced-body">
        <!-- 左侧：环境列表 -->
        <aside class="env-modal-sidebar">
          <div class="env-side-header">
            <span>环境列表</span>
            <button class="env-add-mini-btn" title="新增环境" @click="emit('add-env')">+ 新增</button>
          </div>
          <div class="env-side-list">
            <div
              v-for="env in activeProject?.environments"
              :key="env.id"
              :class="['env-side-item', { active: selectedModalEnvId === env.id }]"
              @click="emit('select-env', env.id)"
            >
              <div class="env-side-item-left">
                <span :class="['env-dot', { active: activeProject.activeEnvId === env.id }]">●</span>
                <span class="env-item-name" :title="env.name">{{ env.name }}</span>
                <span v-if="activeProject.activeEnvId === env.id" class="env-active-tag">生效中</span>
              </div>
              <button
                v-if="activeProject.environments.length > 1"
                class="env-del-btn"
                title="删除环境"
                @click.stop="emit('remove-env', env.id)"
              >
                ✕
              </button>
            </div>
          </div>
        </aside>

        <!-- 右侧：环境详情配置 -->
        <main v-if="selectedModalEnv" class="env-modal-main">
          <!-- 基本设置行：名称、Base URL、设为生效 -->
          <div class="env-base-card">
            <div class="env-field-row">
              <div class="field-col" style="flex: 1.2">
                <label class="field-label">环境名称</label>
                <input
                  v-model="selectedModalEnv.name"
                  type="text"
                  class="env-text-input"
                  placeholder="如: 开发环境 / 测试环境"
                  @change="emit('save')"
                />
              </div>
              <div class="field-col" style="flex: 2.2">
                <label class="field-label">
                  前置请求地址 (Base URL)
                </label>
                <input
                  v-model="selectedModalEnv.baseUrl"
                  type="text"
                  class="env-text-input font-mono"
                  placeholder="https://api.example.com"
                  @change="emit('save')"
                />
              </div>
              <div class="field-col-act">
                <button
                  :class="['env-apply-btn', { active: activeProject.activeEnvId === selectedModalEnv.id }]"
                  @click="emit('apply-env', selectedModalEnv.id)"
                >
                  {{ activeProject.activeEnvId === selectedModalEnv.id ? '✓ 当前生效中' : '设为当前环境' }}
                </button>
              </div>
            </div>
          </div>

          <!-- 全局参数 Tab 切换 -->
          <div class="env-tabs-header">
            <button
              :class="['env-tab-btn', { active: envModalTab === 'headers' }]"
              @click="emit('update:envModalTab', 'headers')"
            >
              全局 Headers
              <span class="tab-badge">{{ cleanTrailingRows(selectedModalEnv.headers || []).length }}</span>
            </button>
            <button
              :class="['env-tab-btn', { active: envModalTab === 'params' }]"
              @click="emit('update:envModalTab', 'params')"
            >
              全局 Params (Query)
              <span class="tab-badge">{{ cleanTrailingRows(selectedModalEnv.params || []).length }}</span>
            </button>
            <button
              :class="['env-tab-btn', { active: envModalTab === 'variables' }]"
              @click="emit('update:envModalTab', 'variables')"
            >
              环境变量 (Variables)
              <span class="tab-badge">{{ cleanTrailingRows(selectedModalEnv.variables || []).length }}</span>
            </button>
          </div>

          <!-- Tab 1: 全局 Headers -->
          <div v-if="envModalTab === 'headers'" class="env-tab-content">
            <div class="env-content-tip">
              💡 此环境下的所有接口发送时，均会自动附带下列全局 Header（接口中定义的同名 Header 将覆盖全局设置）。
            </div>
            <div class="env-table-wrapper">
              <table class="env-params-table font-mono">
                <thead>
                  <tr>
                    <th style="width: 44px">启用</th>
                    <th style="width: 32%">参数名 (Header Name)</th>
                    <th style="width: 38%">参数值 (Header Value)</th>
                    <th>说明</th>
                    <th style="width: 44px"></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(item, idx) in selectedModalEnv.headers" :key="idx">
                    <td style="text-align: center">
                      <input v-model="item.enabled" type="checkbox" @change="emit('save')" />
                    </td>
                    <td>
                      <input
                        v-model="item.key"
                        type="text"
                        placeholder="如: Authorization / Token"
                        @input="emit('param-input', selectedModalEnv.headers, idx)"
                        @change="emit('save')"
                      />
                    </td>
                    <td>
                      <input
                        v-model="item.value"
                        type="text"
                        placeholder="如: Bearer {{token}}"
                        @input="emit('param-input', selectedModalEnv.headers, idx)"
                        @change="emit('save')"
                      />
                    </td>
                    <td>
                      <input
                        v-model="item.desc"
                        type="text"
                        placeholder="说明"
                        @change="emit('save')"
                      />
                    </td>
                    <td style="text-align: center">
                      <button class="row-del-btn" title="删除" @click="emit('remove-env-row', selectedModalEnv.headers, idx)">✕</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Tab 2: 全局 Params (Query) -->
          <div v-if="envModalTab === 'params'" class="env-tab-content">
            <div class="env-content-tip">
              💡 此环境下的所有接口发送时，均会自动将下列 Query 参数拼接到 URL 尾部（接口定义的同名参数优先）。
            </div>
            <div class="env-table-wrapper">
              <table class="env-params-table font-mono">
                <thead>
                  <tr>
                    <th style="width: 44px">启用</th>
                    <th style="width: 32%">参数名 (Key)</th>
                    <th style="width: 38%">参数值 (Value)</th>
                    <th>说明</th>
                    <th style="width: 44px"></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(item, idx) in selectedModalEnv.params" :key="idx">
                    <td style="text-align: center">
                      <input v-model="item.enabled" type="checkbox" @change="emit('save')" />
                    </td>
                    <td>
                      <input
                        v-model="item.key"
                        type="text"
                        placeholder="如: appId / tenantId"
                        @input="emit('param-input', selectedModalEnv.params, idx)"
                        @change="emit('save')"
                      />
                    </td>
                    <td>
                      <input
                        v-model="item.value"
                        type="text"
                        placeholder="参数值 (支持 {{变量}})"
                        @input="emit('param-input', selectedModalEnv.params, idx)"
                        @change="emit('save')"
                      />
                    </td>
                    <td>
                      <input
                        v-model="item.desc"
                        type="text"
                        placeholder="说明"
                        @change="emit('save')"
                      />
                    </td>
                    <td style="text-align: center">
                      <button class="row-del-btn" title="删除" @click="emit('remove-env-row', selectedModalEnv.params, idx)">✕</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Tab 3: 环境变量 (Variables) -->
          <div v-if="envModalTab === 'variables'" class="env-tab-content">
            <div class="env-content-tip">
              💡 可以在接口的 URL、Header、Query 参数或 Request Body 中使用 <code>&#123;&#123;变量名&#125;&#125;</code> 动态引用下列变量值。
            </div>
            <div class="env-table-wrapper">
              <table class="env-params-table font-mono">
                <thead>
                  <tr>
                    <th style="width: 44px">启用</th>
                    <th style="width: 32%">变量名 (无需加&#123;&#123;&#125;&#125;)</th>
                    <th style="width: 38%">变量值 (Value)</th>
                    <th>说明</th>
                    <th style="width: 44px"></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="(item, idx) in selectedModalEnv.variables" :key="idx">
                    <td style="text-align: center">
                      <input v-model="item.enabled" type="checkbox" @change="emit('save')" />
                    </td>
                    <td>
                      <input
                        v-model="item.key"
                        type="text"
                        placeholder="如: token / userId"
                        @input="emit('param-input', selectedModalEnv.variables, idx)"
                        @change="emit('save')"
                      />
                    </td>
                    <td>
                      <input
                        v-model="item.value"
                        type="text"
                        placeholder="变量值"
                        @input="emit('param-input', selectedModalEnv.variables, idx)"
                        @change="emit('save')"
                      />
                    </td>
                    <td>
                      <input
                        v-model="item.desc"
                        type="text"
                        placeholder="说明"
                        @change="emit('save')"
                      />
                    </td>
                    <td style="text-align: center">
                      <button class="row-del-btn" title="删除" @click="emit('remove-env-row', selectedModalEnv.variables, idx)">✕</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </main>
      </div>
      <div class="modal-footer">
        <span class="footer-tip">已自动保存环境与全局参数</span>
        <button class="primary-act-btn" @click="emit('close')">完成</button>
      </div>
    </div>
  </div>
</template>
