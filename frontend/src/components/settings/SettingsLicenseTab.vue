<!-- SettingsLicenseTab.vue: 设置弹窗 - 软件商业授权许可证、机器码复制、凭证信息与激活选项卡视图切片 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useLicense } from '@/composables/useLicense.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import LicenseRevokeModal from './LicenseRevokeModal.vue'

const { licenseStatus, licenseLoading, applyLicense, revokeLicense } = useLicense()
const { copied, copy } = useClipboard()
const { showToast } = useToast()

const licenseInputTab = ref('upload') // 'upload' | 'paste'
const pasteContent = ref('')
const selectedFileName = ref('')
const selectedFileContent = ref('')
const isDragging = ref(false)
const actionError = ref('')
const actionSuccess = ref('')
const fileInput = ref(null)
const showRevokeConfirm = ref(false)

function handleCopyMachineId() {
  if (!licenseStatus.value.machineId) return
  copy(licenseStatus.value.machineId)
  showToast('机器码已成功复制到剪贴板', 'success')
}

function triggerFileSelect() {
  fileInput.value?.click()
}

function handleFileSelect(e) {
  const file = e.target.files?.[0]
  if (!file) return
  readFile(file)
  e.target.value = ''
}

function handleDrop(e) {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) {
    readFile(file)
  }
}

function readFile(file) {
  selectedFileName.value = file.name
  actionError.value = ''
  const reader = new FileReader()
  reader.onload = (evt) => {
    selectedFileContent.value = evt.target?.result || ''
  }
  reader.onerror = () => {
    actionError.value = '读取授权文件失败'
  }
  reader.readAsText(file)
}

async function handleApplySelectedFile() {
  if (!selectedFileContent.value.trim()) {
    actionError.value = '请先选择或拖拽 .lic 许可证文件'
    return
  }
  await doApply(selectedFileContent.value)
}

async function handleApplyPasted() {
  if (!pasteContent.value.trim()) {
    actionError.value = '请先粘贴许可证文本内容'
    return
  }
  await doApply(pasteContent.value)
}

async function doApply(rawContent) {
  actionError.value = ''
  actionSuccess.value = ''
  const res = await applyLicense(rawContent)
  if (res.success) {
    actionSuccess.value = '软件授权已成功激活！'
    showToast('软件授权激活成功！', 'success')
    selectedFileName.value = ''
    selectedFileContent.value = ''
    pasteContent.value = ''
  } else {
    actionError.value = res.error || '授权激活失败，文件内容无效或与本机机器码不匹配'
    showToast('授权激活失败，请检查文件', 'error')
  }
}

function handleRevoke() {
  showRevokeConfirm.value = true
}

async function executeRevoke() {
  showRevokeConfirm.value = false
  actionError.value = ''
  actionSuccess.value = ''
  await revokeLicense()
  showToast('已清除当前许可证', 'info')
}
</script>

<template>
  <div class="tab-content-panel custom-scroll">
    <div class="license-panel-body">
      <!-- 机器码展示区域 -->
      <div class="section-card machine-id-card">
        <div class="section-title-wrap row-between">
          <div>
            <h4 class="section-title">本机唯一机器码 (Machine ID)</h4>
            <span class="section-subtitle">硬件特征绑定，用于向管理员申请专用离线授权凭证</span>
          </div>
        </div>

        <div class="machine-id-box">
          <code class="machine-code">{{ licenseStatus.machineId || '读取中...' }}</code>
          <button
            class="copy-btn"
            type="button"
            :class="{ 'copied': copied }"
            title="复制机器码"
            @click="handleCopyMachineId"
          >
            <IconBase :name="copied ? 'check' : 'copy'" :size="14" />
            <span>{{ copied ? '已复制' : '复制机器码' }}</span>
          </button>
        </div>
      </div>

      <!-- 已生效授权卡片（激活状态） -->
      <div v-if="licenseStatus.state === 'licensed'" class="section-card licensed-card">
        <div class="section-title-wrap row-between">
          <div>
            <h4 class="section-title">当前商业授权凭证</h4>
            <span class="section-subtitle">离线非对称密码学签名认证有效</span>
          </div>
          <button class="text-danger-btn" type="button" @click="handleRevoke">
            <IconBase name="trash" :size="13" />
            <span>移除授权</span>
          </button>
        </div>

        <div class="license-meta-grid">
          <div class="meta-item">
            <span class="meta-label">被授权主体</span>
            <span class="meta-value highlight">{{ licenseStatus.customer || '商业授权用户' }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-label">有效截止日期</span>
            <span class="meta-value highlight">
              {{ licenseStatus.isPermanent ? '永久授权 (Permanent)' : licenseStatus.expireAt }}
            </span>
          </div>
          <div class="meta-item">
            <span class="meta-label">授权证书编号</span>
            <span class="meta-value monospace">{{ licenseStatus.licenseId || 'LIC-AUTH-ACTIVE' }}</span>
          </div>
          <div class="meta-item">
            <span class="meta-label">授权版本等级</span>
            <span class="meta-value">{{ licenseStatus.tier || 'Enterprise / Pro' }}</span>
          </div>
        </div>
      </div>

      <!-- 激活操作区域 -->
      <div class="section-card activate-card">
        <div class="section-title-wrap row-between">
          <div>
            <h4 class="section-title">
              {{ licenseStatus.state === 'licensed' ? '更新或更换授权' : '激活商业授权' }}
            </h4>
            <span class="section-subtitle">导入管理员签发的 .lic 签名文件或粘贴授权 JSON 内容</span>
          </div>
          <div class="import-tabs">
            <button
              class="subtab-btn"
              :class="{ active: licenseInputTab === 'upload' }"
              type="button"
              @click="licenseInputTab = 'upload'"
            >
              导入 .lic 文件
            </button>
            <button
              class="subtab-btn"
              :class="{ active: licenseInputTab === 'paste' }"
              type="button"
              @click="licenseInputTab = 'paste'"
            >
              粘贴代码内容
            </button>
          </div>
        </div>

        <!-- 文件上传 -->
        <div v-if="licenseInputTab === 'upload'" class="upload-zone-wrapper">
          <input
            ref="fileInput"
            type="file"
            accept=".lic,text/plain"
            style="display: none"
            @change="handleFileSelect"
          />
          <div
            class="drop-zone"
            :class="{ 'dragging': isDragging, 'has-file': Boolean(selectedFileName) }"
            @dragover.prevent="isDragging = true"
            @dragleave.prevent="isDragging = false"
            @drop.prevent="handleDrop"
            @click="triggerFileSelect"
          >
            <IconBase name="file" :size="26" class="drop-icon" />
            <div v-if="selectedFileName" class="selected-file-info">
              <span class="file-name">{{ selectedFileName }}</span>
              <span class="file-tip">点击可重新选择其他文件</span>
            </div>
            <div v-else class="drop-prompt">
              <strong>点击选择或将 .lic 许可证文件拖放到此处</strong>
              <span>支持离线数字签名的 .lic 凭证格式</span>
            </div>
          </div>

          <div v-if="selectedFileName" class="action-footer">
            <button
              class="primary-action-btn"
              type="button"
              :disabled="licenseLoading"
              @click="handleApplySelectedFile"
            >
              <IconBase name="shield" :size="14" />
              <span>{{ licenseLoading ? '正在验证签名...' : '立即验证并激活' }}</span>
            </button>
          </div>
        </div>

        <!-- 文本粘贴 -->
        <div v-else class="paste-zone-wrapper">
          <textarea
            v-model="pasteContent"
            class="license-textarea"
            placeholder="在此粘贴 .lic 授权文件的完整 JSON 文本内容..."
            rows="4"
            spellcheck="false"
          ></textarea>
          <div class="action-footer">
            <button
              class="primary-action-btn"
              type="button"
              :disabled="licenseLoading || !pasteContent.trim()"
              @click="handleApplyPasted"
            >
              <IconBase name="shield" :size="14" />
              <span>{{ licenseLoading ? '正在验证签名...' : '立即验证并激活' }}</span>
            </button>
          </div>
        </div>

        <!-- 操作结果反馈 -->
        <div v-if="actionSuccess" class="action-feedback feedback-success">
          <IconBase name="check" :size="14" />
          <span>{{ actionSuccess }}</span>
        </div>
        <div v-if="actionError" class="action-feedback feedback-error">
          <IconBase name="close" :size="14" />
          <span>{{ actionError }}</span>
        </div>
      </div>
    </div>

    <!-- 移除授权二次确认弹窗 -->
    <LicenseRevokeModal
      :open="showRevokeConfirm"
      @confirm="executeRevoke"
      @cancel="showRevokeConfirm = false"
    />
  </div>
</template>
