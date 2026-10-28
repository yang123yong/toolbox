<!-- HostEditModal.vue: 新建或编辑 SSH 远程主机凭据模态框 -->
<script setup>
import { computed, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { RunTool } from '@wailsjs/go/main/App'

const props = defineProps({
  visible: { type: Boolean, default: false },
  host: { type: Object, default: () => null },
  existingGroups: { type: Array, default: () => [] },
})

const emit = defineEmits(['close', 'save'])

const form = ref({
  id: '',
  name: '',
  group: '',
  host: '',
  port: 22,
  username: 'root',
  authType: 'password', // 'password' | 'key'
  password: '',
  privateKey: '',
  passphrase: '',
})

const testing = ref(false)
const testResult = ref(null)

watch(
  () => props.host,
  (val) => {
    if (val) {
      form.value = {
        id: val.id || '',
        name: val.name || '',
        group: val.group || '默认分组',
        host: val.host || '',
        port: val.port || 22,
        username: val.username || 'root',
        authType: val.authType || 'password',
        password: val.password || '',
        privateKey: val.privateKey || '',
        passphrase: val.passphrase || '',
      }
    } else {
      form.value = {
        id: '',
        name: '',
        group: '默认分组',
        host: '',
        port: 22,
        username: 'root',
        authType: 'password',
        password: '',
        privateKey: '',
        passphrase: '',
      }
    }
    testResult.value = null
  },
  { immediate: true }
)

const isValid = computed(() => {
  return Boolean(form.value.host?.trim() && form.value.username?.trim())
})

async function handleTest() {
  if (!isValid.value) return
  testing.value = true
  testResult.value = null

  try {
    const res = await RunTool(
      'ssh-client',
      JSON.stringify({
        action: 'test_connection',
        host: form.value.host.trim(),
        port: Number(form.value.port) || 22,
        username: form.value.username.trim(),
        authType: form.value.authType,
        password: form.value.password,
        privateKey: form.value.privateKey,
        passphrase: form.value.passphrase,
      })
    )
    testResult.value = { success: true, message: res.message || '连接成功！' }
  } catch (err) {
    testResult.value = { success: false, message: err?.message || String(err) }
  } finally {
    testing.value = false
  }
}

function handleSave() {
  if (!isValid.value) return
  const payload = {
    ...form.value,
    host: form.value.host.trim(),
    username: form.value.username.trim(),
    port: Number(form.value.port) || 22,
    name: form.value.name.trim() || `${form.value.username}@${form.value.host}`,
    group: form.value.group.trim() || '未分组',
  }
  emit('save', payload)
  emit('close')
}
</script>

<template>
  <div v-if="visible" class="ssh-modal-backdrop" @click.self="emit('close')">
    <div class="ssh-modal-card" @click.stop>
      <div class="ssh-modal-header">
        <div class="header-title-wrap">
          <div class="modal-badge-icon">
            <IconBase name="terminal" :size="16" />
          </div>
          <span class="modal-title">{{ form.id ? '编辑远程主机' : '新建远程主机' }}</span>
        </div>
        <button class="modal-close-btn" type="button" @click="emit('close')">
          <IconBase name="close" :size="12" />
        </button>
      </div>

      <div class="ssh-modal-body">
        <!-- 基础连接配置 -->
        <div class="form-row">
          <div class="form-item flex-2">
            <label class="form-label">主机别名</label>
            <input
              v-model="form.name"
              type="text"
              class="ssh-input"
              placeholder="例如: 生产机01 / 测试服务器"
            />
          </div>
          <div class="form-item flex-1">
            <label class="form-label">分组名称</label>
            <input
              v-model="form.group"
              type="text"
              class="ssh-input"
              placeholder="默认分组"
              list="existing-groups-list"
            />
            <datalist id="existing-groups-list">
              <option v-for="g in existingGroups" :key="g" :value="g" />
            </datalist>
          </div>
        </div>

        <div class="form-row">
          <div class="form-item flex-2">
            <label class="form-label required">主机 IP / 域名</label>
            <input
              v-model="form.host"
              type="text"
              class="ssh-input"
              placeholder="192.168.1.100 或 example.com"
            />
          </div>
          <div class="form-item flex-1">
            <label class="form-label required">SSH 端口</label>
            <input
              v-model.number="form.port"
              type="number"
              class="ssh-input"
              placeholder="22"
            />
          </div>
        </div>

        <div class="form-row">
          <div class="form-item flex-2">
            <label class="form-label required">用户名</label>
            <input
              v-model="form.username"
              type="text"
              class="ssh-input"
              placeholder="root"
            />
          </div>
          <div class="form-item flex-1">
            <label class="form-label">认证模式</label>
            <select v-model="form.authType" class="ssh-select">
              <option value="password">密码认证</option>
              <option value="key">公私钥认证</option>
            </select>
          </div>
        </div>

        <!-- 密码模式 -->
        <div v-if="form.authType === 'password'" class="form-row">
          <div class="form-item flex-1">
            <label class="form-label">登录密码</label>
            <input
              v-model="form.password"
              type="password"
              class="ssh-input"
              placeholder="请输入远程主机密码"
              autocomplete="new-password"
            />
          </div>
        </div>

        <!-- 私钥模式 -->
        <template v-else>
          <div class="form-row">
            <div class="form-item flex-1">
              <label class="form-label">私钥内容 (PEM / OpenSSH 或本地私钥文件完整路径)</label>
              <textarea
                v-model="form.privateKey"
                class="ssh-textarea key-area"
                rows="4"
                placeholder="-----BEGIN RSA PRIVATE KEY-----&#10;...&#10;-----END RSA PRIVATE KEY-----&#10;或输入本地文件路径: C:\Users\admin\.ssh\id_rsa"
              ></textarea>
            </div>
          </div>
          <div class="form-row">
            <div class="form-item flex-1">
              <label class="form-label">私钥密码 (Passphrase，无密码留空)</label>
              <input
                v-model="form.passphrase"
                type="password"
                class="ssh-input"
                placeholder="可选加密口令"
              />
            </div>
          </div>
        </template>

        <!-- 测试连接反馈结果 -->
        <div
          v-if="testResult"
          class="test-result-banner"
          :class="testResult.success ? 'is-success' : 'is-error'"
        >
          <IconBase :name="testResult.success ? 'check' : 'alert'" :size="14" />
          <span class="banner-text">{{ testResult.message }}</span>
        </div>
      </div>

      <div class="ssh-modal-footer">
        <button
          class="ssh-btn test-btn"
          type="button"
          :disabled="testing || !isValid"
          @click="handleTest"
        >
          <IconBase v-if="testing" name="refresh" :size="13" class="spin-icon" />
          <span>{{ testing ? '正在连接...' : '测试连接' }}</span>
        </button>

        <div class="footer-right-btns">
          <button class="ssh-btn cancel-btn" type="button" @click="emit('close')">
            取消
          </button>
          <button
            class="ssh-btn primary-btn"
            type="button"
            :disabled="!isValid"
            @click="handleSave"
          >
            保存配置
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
