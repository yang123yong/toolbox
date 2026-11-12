<!-- Redis 新建/编辑连接配置弹窗组件：支持 URI 快速解析、主机端口密码 TLS 配置与即时测试连接 -->
<template>
  <div v-if="visible" class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-dialog">
      <div class="dialog-header">
        <h3>{{ isEditing ? '编辑 Redis 连接' : '新建 Redis 连接' }}</h3>
        <button class="btn-dialog-close" type="button" @click="$emit('close')">
          <IconBase name="close" :size="13" />
        </button>
      </div>
      <div class="dialog-body">
        <div class="dialog-field uri-field">
          <label>快速 URI 解析 (Quick URI Parse):</label>
          <div class="uri-row">
            <input
              :value="rawUriInput"
              placeholder="例如: redis://:password@127.0.0.1:6379/0"
              class="dlg-input font-mono"
              @input="$emit('update:rawUriInput', $event.target.value)"
              @keydown.enter="parseAndApplyUri"
            />
            <button class="btn-dlg-secondary" @click="parseAndApplyUri">解析导入</button>
          </div>
        </div>
        <div class="dialog-field">
          <label>连接备注名称:</label>
          <input
            v-model="connForm.name"
            placeholder="例如: 本地开发实例 / 生产缓存集群"
            class="dlg-input"
          />
        </div>
        <div class="dialog-row">
          <div class="dialog-field" style="flex: 2">
            <label>主机地址 (Host):</label>
            <input
              v-model="connForm.host"
              placeholder="127.0.0.1"
              class="dlg-input font-mono"
            />
          </div>
          <div class="dialog-field" style="flex: 1">
            <label>端口 (Port):</label>
            <input
              v-model.number="connForm.port"
              type="number"
              class="dlg-input font-mono"
            />
          </div>
        </div>
        <div class="dialog-row">
          <div class="dialog-field" style="flex: 1">
            <label>用户名 (ACL Username):</label>
            <input
              v-model="connForm.username"
              placeholder="default"
              class="dlg-input font-mono"
            />
          </div>
          <div class="dialog-field" style="flex: 1">
            <label>密码 (Password):</label>
            <input
              v-model="connForm.password"
              type="password"
              placeholder="无密码可留空"
              class="dlg-input font-mono"
            />
          </div>
        </div>
        <div class="dialog-row">
          <div class="dialog-field" style="flex: 1">
            <label>默认数据库 (Default DB):</label>
            <input
              v-model.number="connForm.db"
              type="number"
              min="0"
              max="15"
              class="dlg-input font-mono"
            />
          </div>
          <div class="dialog-field" style="flex: 1; justify-content: center">
            <label class="chk-label">
              <input v-model="connForm.useTls" type="checkbox" />
              <span>启用 TLS / SSL 加密</span>
            </label>
            <label v-if="connForm.useTls" class="checkbox-label"><input v-model="connForm.skipTlsVerify" type="checkbox" /> 跳过证书验证（仅调试）</label>
          </div>
        </div>
      </div>
      <div class="dialog-footer">
        <button :disabled="isTesting" class="btn-dlg-secondary" @click="testConnection">
          <span v-if="isTesting" class="inline-spinner"></span>
          <span>{{ isTesting ? '正在测试连接…' : '测试连接 (Test)' }}</span>
        </button>
        <div class="dialog-footer-right">
          <button class="btn-dlg-cancel" @click="$emit('close')">取消</button>
          <button class="btn-dlg-primary" @click="saveConnection">保存配置</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  isEditing: { type: Boolean, default: false },
  rawUriInput: { type: String, default: '' },
  isTesting: { type: Boolean, default: false },
  parseAndApplyUri: { type: Function, required: true },
  testConnection: { type: Function, required: true },
  saveConnection: { type: Function, required: true },
})

defineEmits(['close', 'update:rawUriInput'])

const connForm = defineModel('connForm', { type: Object, required: true })
</script>
