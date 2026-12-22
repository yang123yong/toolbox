<!-- SettingsBackupTab.vue: 设置弹窗 - 全局数据备份与恢复、AES-256 强加密导出与跨设备迁移选项卡 -->
<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { BACKUP_MODULES, useDataBackup } from '@/composables/useDataBackup.js'
import { useToast } from '@/composables/useToast.js'

const {
  isExporting,
  isImporting,
  getAssetSummary,
  getAssetSummaryAsync,
  exportBackup,
  inspectBackupFile,
  decryptBackupData,
  applyRestoreData,
  restorePreviousPoint,
} = useDataBackup()

const { showToast } = useToast()

// 通用自绘确认弹窗状态（替代原生 window.confirm）
const confirmState = reactive({
  open: false,
  title: '确认操作',
  message: '',
  confirmText: '确定',
  danger: false,
})
let confirmResolver = null

function askConfirm({ title = '确认操作', message = '', confirmText = '确定', danger = false } = {}) {
  return new Promise((resolve) => {
    confirmResolver = resolve
    Object.assign(confirmState, { open: true, title, message, confirmText, danger })
  })
}

function resolveConfirm(result) {
  confirmState.open = false
  const resolve = confirmResolver
  confirmResolver = null
  if (resolve) resolve(result)
}

// 1. 资产概览统计
const summary = ref({
  sshHosts: 0,
  sshSnippets: 0,
  dbConnections: 0,
  redisConnections: 0,
  httpProjects: 0,
  browserBookmarks: 0,
  favoritesCount: 0,
})

async function refreshSummary() {
  summary.value = getAssetSummary()
  if (typeof getAssetSummaryAsync === 'function') {
    summary.value = await getAssetSummaryAsync()
  }
}

onMounted(() => {
  refreshSummary()
})

// 2. 导出配置状态
const selectedExportModules = ref(BACKUP_MODULES.map((m) => m.id))
const enableEncryption = ref(true)
const includeCredentials = ref(false)
const exportPassword = ref('')
const exportPasswordConfirm = ref('')
const showExportPassword = ref(false)
const exportError = ref('')

function toggleAllExportModules() {
  if (selectedExportModules.value.length === BACKUP_MODULES.length) {
    selectedExportModules.value = []
  } else {
    selectedExportModules.value = BACKUP_MODULES.map((m) => m.id)
  }
}

async function handleStartExport() {
  exportError.value = ''
  if (selectedExportModules.value.length === 0) {
    exportError.value = '请至少勾选一个需要导出的模块'
    return
  }

  if (enableEncryption.value) {
    if (!exportPassword.value.trim()) {
      exportError.value = '已启用加密保护，请输入备份加密密码'
      return
    }
    if (exportPassword.value.length < 6) {
      exportError.value = '加密密码长度不得少于 6 位'
      return
    }
    if (exportPassword.value !== exportPasswordConfirm.value) {
      exportError.value = '两次输入的密码不一致，请仔细核对'
      return
    }
  }

  try {
    const result = await exportBackup({
      selectedModules: selectedExportModules.value,
      password: exportPassword.value,
      enableEncryption: enableEncryption.value,
      includeCredentials: includeCredentials.value,
    })
    showToast(`备份已导出: ${result.filename}`, 'success')
    // 导出成功后清空密码
    exportPassword.value = ''
    exportPasswordConfirm.value = ''
  } catch (err) {
    exportError.value = `导出备份失败: ${err?.message || err}`
    showToast(exportError.value, 'error')
  }
}

// 3. 导入恢复状态
const fileInputRef = ref(null)
const isDragging = ref(false)
const importFile = ref(null)
const inspectedInfo = ref(null)
const importPassword = ref('')
const showImportPassword = ref(false)
const restoreMode = ref('merge') // 'merge' | 'overwrite'
const importError = ref('')
const isDecrypting = ref(false)
const decryptedPayload = ref(null)

function triggerFileInput() {
  fileInputRef.value?.click()
}

function handleFileChange(e) {
  const file = e.target.files?.[0]
  if (file) {
    processSelectedFile(file)
  }
  e.target.value = ''
}

function handleDrop(e) {
  isDragging.value = false
  const file = e.dataTransfer?.files?.[0]
  if (file) {
    processSelectedFile(file)
  }
}

function processSelectedFile(file) {
  importFile.value = file
  inspectedInfo.value = null
  decryptedPayload.value = null
  importPassword.value = ''
  importError.value = ''
  if (file.size > 80 * 1024 * 1024) { importError.value = '备份文件超过 80 MiB'; importFile.value = null; return }

  const reader = new FileReader()
  reader.onload = (evt) => {
    const content = evt.target?.result
    if (!content) {
      importError.value = '文件内容为空'
      return
    }
    const info = inspectBackupFile(content)
    if (!info.isValid) {
      importError.value = info.error || '无法识别该备份文件'
      return
    }
    inspectedInfo.value = info
    // 若是非加密明文，直接提取 payload
    if (!info.isEncrypted) {
      decryptedPayload.value = info.rawParsed?.data || {}
    }
  }
  reader.onerror = () => {
    importError.value = '读取文件失败，请检查文件权限'
  }
  reader.readAsText(file)
}

// 格式化时间
function formatExportedTime(iso) {
  if (!iso) return '未知时间'
  try {
    return new Date(iso).toLocaleString('zh-CN', { hour12: false })
  } catch (e) {
    return iso
  }
}

// 验证并解密
async function handleVerifyPassword() {
  if (!inspectedInfo.value || !inspectedInfo.value.isEncrypted) return
  if (!importPassword.value.trim()) {
    importError.value = '请输入备份解密密码'
    return
  }

  isDecrypting.value = true
  importError.value = ''
  try {
    const data = await decryptBackupData(inspectedInfo.value.rawParsed, importPassword.value.trim())
    decryptedPayload.value = data
    showToast('密码验证成功，备份数据已解密就绪', 'success')
  } catch (err) {
    importError.value = err.message || '解密失败，密码不正确'
  } finally {
    isDecrypting.value = false
  }
}

// 执行恢复写入
async function handleExecuteRestore() {
  importError.value = ''
  if (!decryptedPayload.value) {
    if (inspectedInfo.value?.isEncrypted) {
      await handleVerifyPassword()
      if (!decryptedPayload.value) return
    } else {
      importError.value = '未就绪的恢复数据'
      return
    }
  }

  if (restoreMode.value === 'overwrite') {
    const confirmed = await askConfirm({
      title: '全量覆盖确认',
      message: '【警告】您选择了「全量覆盖」模式，这将清除当前本地对应模块的所有配置并完全替换为备份内容！确定要继续吗？',
      confirmText: '继续覆盖',
      danger: true,
    })
    if (!confirmed) return
  }

  try {
    await applyRestoreData(decryptedPayload.value, {
      mode: restoreMode.value,
      selectedModules: inspectedInfo.value?.modules || [],
    })

    showToast(
      restoreMode.value === 'merge' ? '已成功增量合并备份数据！' : '已成功全量恢复备份数据！',
      'success'
    )

    refreshSummary()

    // 清理导入面板状态
    importFile.value = null
    inspectedInfo.value = null
    decryptedPayload.value = null
    importPassword.value = ''
  } catch (err) {
    importError.value = `恢复失败: ${err?.message || err}`
    showToast(importError.value, 'error')
  }
}
async function handleRestorePoint() {
  const confirmed = await askConfirm({
    title: '恢复上次恢复点',
    message: '恢复上次导入前的数据？对应模块将被替换。',
    confirmText: '恢复',
    danger: true,
  })
  if (!confirmed) return
  try { await restorePreviousPoint(); refreshSummary(); showToast('已恢复导入前的数据', 'success') }
  catch (error) { importError.value = error.message; showToast(error.message, 'error') }
}
</script>

<template>
  <div class="tab-content-panel custom-scroll">
    <div class="backup-tab-container">
      <div class="section-card">
        <p>可迁移连接、设置、笔记及宠物成长记忆。AI 密钥、授权和 SSH 主机信任记录不包含在备份中。宠物存档恢复时整体替换。</p>
        <label><input v-model="includeCredentials" type="checkbox" :disabled="!enableEncryption" /> 导出时包含连接密码和 SSH 私钥（必须启用加密）</label>
        <p v-if="!includeCredentials">连接配置默认导出时移除密码和私钥；HTTP 请求与历史仍可能含令牌，建议保持加密。</p>
        <button class="ghost" type="button" :disabled="isImporting" @click="handleRestorePoint">恢复上次恢复点</button>
      </div>
      <!-- 1. 当前本地资产概览统计卡片 -->
      <div class="section-card">
        <div class="section-title-wrap">
          <h4 class="section-title">本地已存储资产概况</h4>
          <span class="section-subtitle">实时盘点当前客户端保存的连接信息、凭证及历史记录</span>
        </div>

        <div class="backup-stat-grid">
          <div class="backup-stat-card" title="SSH 远程主机连接数量">
            <div class="backup-stat-icon-wrap">
              <IconBase name="terminal" :size="16" />
            </div>
            <div class="backup-stat-info">
              <span class="backup-stat-num">{{ summary.sshHosts }}</span>
              <span class="backup-stat-label">SSH 远程主机</span>
            </div>
          </div>

          <div class="backup-stat-card" title="SSH 常用快捷指令数量">
            <div class="backup-stat-icon-wrap">
              <IconBase name="sparkle" :size="16" />
            </div>
            <div class="backup-stat-info">
              <span class="backup-stat-num">{{ summary.sshSnippets }}</span>
              <span class="backup-stat-label">常用指令簿</span>
            </div>
          </div>

          <div class="backup-stat-card" title="数据库客户端已保存数据源">
            <div class="backup-stat-icon-wrap">
              <IconBase name="database" :size="16" />
            </div>
            <div class="backup-stat-info">
              <span class="backup-stat-num">{{ summary.dbConnections }}</span>
              <span class="backup-stat-label">数据库连接</span>
            </div>
          </div>

          <div class="backup-stat-card" title="Redis 缓存服务已保存节点">
            <div class="backup-stat-icon-wrap">
              <IconBase name="server" :size="16" />
            </div>
            <div class="backup-stat-info">
              <span class="backup-stat-num">{{ summary.redisConnections }}</span>
              <span class="backup-stat-label">Redis 实例</span>
            </div>
          </div>

          <div class="backup-stat-card" title="HTTP 接口测试项目">
            <div class="backup-stat-icon-wrap">
              <IconBase name="send" :size="16" />
            </div>
            <div class="backup-stat-info">
              <span class="backup-stat-num">{{ summary.httpProjects }}</span>
              <span class="backup-stat-label">HTTP 项目</span>
            </div>
          </div>

          <div class="backup-stat-card" title="浏览器已收藏书签">
            <div class="backup-stat-icon-wrap">
              <IconBase name="globe" :size="16" />
            </div>
            <div class="backup-stat-info">
              <span class="backup-stat-num">{{ summary.browserBookmarks }}</span>
              <span class="backup-stat-label">浏览器书签</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 2. 导出与导入双栏区域 -->
      <div class="backup-dual-panel">
        <!-- 导出卡片 -->
        <div class="backup-panel-card">
          <div class="panel-card-header">
            <div class="panel-icon-badge">
              <IconBase name="download" :size="16" />
            </div>
            <div>
              <h5 class="panel-title">一键导出备份</h5>
              <span class="panel-desc">打包并加密下载为 .toolbox-backup 文件</span>
            </div>
          </div>

          <!-- 模块勾选 -->
          <div class="module-selector-box">
            <div class="selector-toolbar">
              <span>选择导出模块 ({{ selectedExportModules.length }}/{{ BACKUP_MODULES.length }})</span>
              <button class="quick-select-btn" type="button" @click="toggleAllExportModules">
                {{ selectedExportModules.length === BACKUP_MODULES.length ? '全部取消' : '全选' }}
              </button>
            </div>

            <div class="module-checkbox-list custom-scroll">
              <label
                v-for="mod in BACKUP_MODULES"
                :key="mod.id"
                class="module-check-item"
                :class="{ 'is-checked': selectedExportModules.includes(mod.id) }"
              >
                <input
                  v-model="selectedExportModules"
                  type="checkbox"
                  :value="mod.id"
                />
                <IconBase :name="mod.icon" :size="13" />
                <span>{{ mod.name }}</span>
              </label>
            </div>
          </div>

          <!-- 加密选项 -->
          <div class="encrypt-panel">
            <label class="encrypt-toggle-row">
              <div class="encrypt-label-wrap">
                <IconBase name="shield" :size="14" class="shield-icon" />
                <span>启用 AES-256 加密保护 (推荐)</span>
              </div>
              <input v-model="enableEncryption" type="checkbox" />
            </label>

            <div v-if="enableEncryption" class="encrypt-input-group">
              <div class="password-input-wrap">
                <input
                  v-model="exportPassword"
                  :type="showExportPassword ? 'text' : 'password'"
                  placeholder="输入加密密码 (至少 6 位)"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="pwd-toggle-btn"
                  title="切换明密文"
                  @click="showExportPassword = !showExportPassword"
                >
                  <IconBase :name="showExportPassword ? 'eye' : 'lock'" :size="12" />
                </button>
              </div>

              <div class="password-input-wrap">
                <input
                  v-model="exportPasswordConfirm"
                  :type="showExportPassword ? 'text' : 'password'"
                  placeholder="再次确认加密密码"
                  autocomplete="new-password"
                />
              </div>

              <span class="encrypt-tip-text">
                基于 Web Crypto 标准 AES-GCM-256 位与 PBKDF2 10万次哈希推导，彻底保护服务器凭证安全。
              </span>
            </div>
            <div v-else class="encrypt-tip-text" style="color: #f59e0b; margin-top: 6px;">
              ⚠️ 未加密导出时，文件将以明文 JSON 格式存放密码与凭据，请妥善保管。
            </div>
          </div>

          <!-- 导出错误提示 -->
          <div v-if="exportError" class="backup-error-banner">
            <IconBase name="alert" :size="13" />
            <span>{{ exportError }}</span>
          </div>

          <!-- 导出按钮 -->
          <button
            class="panel-action-btn"
            type="button"
            :disabled="isExporting"
            @click="handleStartExport"
          >
            <IconBase name="download" :size="14" />
            <span>{{ isExporting ? '正在生成加密备份...' : '立即导出备份文件' }}</span>
          </button>
        </div>

        <!-- 导入恢复卡片 -->
        <div class="backup-panel-card">
          <div class="panel-card-header">
            <div class="panel-icon-badge import-badge">
              <IconBase name="upload" :size="16" />
            </div>
            <div>
              <h5 class="panel-title">备份恢复与设备迁移</h5>
              <span class="panel-desc">导入备份文件，快速恢复全套工作区配置</span>
            </div>
          </div>

          <!-- 隐藏文件上传 input -->
          <input
            ref="fileInputRef"
            type="file"
            accept=".toolbox-backup,.json"
            style="display: none"
            @change="handleFileChange"
          />

          <!-- 拖拽或选择区域 -->
          <div
            class="import-dropzone"
            :class="{ 'is-dragging': isDragging }"
            @click="triggerFileInput"
            @dragover.prevent="isDragging = true"
            @dragleave.prevent="isDragging = false"
            @drop.prevent="handleDrop"
          >
            <IconBase name="upload" :size="24" class="dropzone-icon" />
            <span class="dropzone-main-text">
              {{ importFile ? importFile.name : '点击选择或拖拽备份文件至此处' }}
            </span>
            <span class="dropzone-sub-text">支持 .toolbox-backup 及 .json 格式文件</span>
          </div>

          <!-- 文件解析信息展示 -->
          <div v-if="inspectedInfo" class="file-inspect-card">
            <div class="inspect-header">
              <span class="inspect-filename">{{ importFile?.name }}</span>
              <span
                class="security-badge"
                :class="inspectedInfo.isEncrypted ? 'is-encrypted' : 'is-plain'"
              >
                {{ inspectedInfo.isEncrypted ? 'AES-256 加密' : '明文备份' }}
              </span>
            </div>

            <div class="inspect-meta-row">
              <span>时间: {{ formatExportedTime(inspectedInfo.exportedAt) }}</span>
              <span>版本: v{{ inspectedInfo.version }}</span>
            </div>

            <!-- 加密文件需要输入密码 -->
            <div v-if="inspectedInfo.isEncrypted && !decryptedPayload" class="encrypt-input-group" style="margin-bottom: 8px;">
              <div class="password-input-wrap">
                <input
                  v-model="importPassword"
                  :type="showImportPassword ? 'text' : 'password'"
                  placeholder="输入此备份文件的解密密码..."
                  @keydown.enter="handleVerifyPassword"
                />
                <button
                  type="button"
                  class="pwd-toggle-btn"
                  title="切换明密文"
                  @click="showImportPassword = !showImportPassword"
                >
                  <IconBase :name="showImportPassword ? 'eye' : 'lock'" :size="12" />
                </button>
              </div>
              <button
                class="panel-action-btn"
                type="button"
                style="padding: 6px 10px; font-size: 11.5px; margin-top: 6px;"
                :disabled="isDecrypting"
                @click="handleVerifyPassword"
              >
                <span>{{ isDecrypting ? '正在解密验签...' : '验证密码并解析' }}</span>
              </button>
            </div>

            <!-- 解析后摘要 -->
            <div v-if="decryptedPayload" class="inspect-summary-box">
              <div style="font-weight: 600; margin-bottom: 3px; color: #10b981;">✓ 备份内容已成功解析：</div>
              <div>包含模块: {{ inspectedInfo.modules?.join('、') }}</div>
            </div>
          </div>

          <!-- 恢复模式单选 -->
          <div v-if="decryptedPayload || (inspectedInfo && !inspectedInfo.isEncrypted)" class="restore-mode-box">
            <label
              class="restore-mode-option"
              :class="{ 'is-selected': restoreMode === 'merge' }"
            >
              <input v-model="restoreMode" type="radio" value="merge" />
              <div class="mode-text-wrap">
                <span class="mode-title">智能增量合并 (推荐)</span>
                <span class="mode-desc">保留已有连接并追加新项；笔记放入导入目录，宠物存档整体替换</span>
              </div>
            </label>

            <label
              class="restore-mode-option"
              :class="{ 'is-selected': restoreMode === 'overwrite' }"
            >
              <input v-model="restoreMode" type="radio" value="overwrite" />
              <div class="mode-text-wrap">
                <span class="mode-title">全量替换覆盖</span>
                <span class="mode-desc warning-text">对应模块以备份为准；未包含凭据的备份将清除原连接密码</span>
              </div>
            </label>
          </div>

          <!-- 导入错误提示 -->
          <div v-if="importError" class="backup-error-banner">
            <IconBase name="alert" :size="13" />
            <span>{{ importError }}</span>
          </div>

          <!-- 恢复确认按钮 -->
          <button
            class="panel-action-btn btn-restore"
            type="button"
            :disabled="!inspectedInfo || isImporting || isDecrypting"
            @click="handleExecuteRestore"
          >
            <IconBase name="upload" :size="14" />
            <span>{{ isImporting ? '正在恢复写入数据...' : '确认导入并恢复' }}</span>
          </button>
        </div>
      </div>
    </div>

    <ConfirmDialog
      :open="confirmState.open"
      :title="confirmState.title"
      :message="confirmState.message"
      :confirm-text="confirmState.confirmText"
      :danger="confirmState.danger"
      @confirm="resolveConfirm(true)"
      @cancel="resolveConfirm(false)"
    />
  </div>
</template>

