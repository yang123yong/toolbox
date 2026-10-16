<!-- ToolSettingsModal.vue: 全局设置弹窗，包含主题外观、工作区紧凑模式、工具展示管理与授权许可证 -->
<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useCatalog } from '@/composables/useCatalog.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { useLicense } from '@/composables/useLicense.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  defaultTab: {
    type: String,
    default: 'appearance', // 'appearance' | 'tools' | 'license'
  },
  forceBlock: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['close'])

// 工具与分类
const { allCatalog, categories } = useCatalog()
// 主题与显示偏好
const { theme, setTheme, isToolVisible, setToolVisible, setAllToolsVisible, resetVisibleTools, compactHeader, toggleCompactHeader } = usePreferences()
// 软件许可证授权
const { licenseStatus, licenseLoading, applyLicense, revokeLicense, loadLicenseStatus } = useLicense()
// 剪贴板与提示
const { copied, copy } = useClipboard()
const { showToast } = useToast()

const currentTab = ref(props.defaultTab || 'appearance')
const searchQuery = ref('')

// 许可证操作相关状态
const licenseInputTab = ref('upload') // 'upload' | 'paste'
const pasteContent = ref('')
const selectedFileName = ref('')
const selectedFileContent = ref('')
const isDragging = ref(false)
const actionError = ref('')
const actionSuccess = ref('')
const fileInput = ref(null)

const isCanClose = computed(() => {
  return !props.forceBlock && licenseStatus.value.canUse
})

watch(() => props.open, (isOpen) => {
  if (isOpen) {
    loadLicenseStatus()
    if (props.forceBlock || !licenseStatus.value.canUse) {
      currentTab.value = 'license'
    } else if (props.defaultTab) {
      currentTab.value = props.defaultTab
    }
    actionError.value = ''
    actionSuccess.value = ''
    pasteContent.value = ''
    selectedFileName.value = ''
    selectedFileContent.value = ''
  }
})

watch(() => props.defaultTab, (val) => {
  if (val && !props.forceBlock && licenseStatus.value.canUse) {
    currentTab.value = val
  }
})

function switchTab(tab) {
  if (!isCanClose.value && tab !== 'license') {
    showToast('当前试用已结束，需先导入有效许可证', 'warn')
    return
  }
  currentTab.value = tab
}

function handleClose() {
  if (isCanClose.value) {
    emit('close')
  } else {
    showToast('当前试用已结束，需导入有效许可证后方可使用', 'warn')
  }
}

// ==================== 工具展示管理逻辑 ====================
const categorizedTools = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const cats = categories.value.map(cat => {
    let list = allCatalog.value.filter(tool => tool.categoryKey === cat.key)
    if (q) {
      list = list.filter(tool => 
        (tool.name || '').toLowerCase().includes(q) ||
        (tool.description || '').toLowerCase().includes(q) ||
        (tool.keywords || []).some(k => String(k).toLowerCase().includes(q))
      )
    }
    const visibleCount = list.filter(t => isToolVisible(t.id)).length
    return {
      ...cat,
      tools: list,
      totalCount: list.length,
      visibleCount,
      allVisible: list.length > 0 && visibleCount === list.length,
      noneVisible: list.length > 0 && visibleCount === 0,
    }
  }).filter(c => c.tools.length > 0)

  const knownKeys = new Set(categories.value.map(c => c.key))
  let orphans = allCatalog.value.filter(tool => !knownKeys.has(tool.categoryKey))
  if (q) {
    orphans = orphans.filter(tool => 
      (tool.name || '').toLowerCase().includes(q) ||
      (tool.description || '').toLowerCase().includes(q) ||
      (tool.keywords || []).some(k => String(k).toLowerCase().includes(q))
    )
  }
  if (orphans.length > 0) {
    const visibleCount = orphans.filter(t => isToolVisible(t.id)).length
    cats.push({
      key: 'misc',
      name: '未分类',
      icon: 'box',
      tools: orphans,
      totalCount: orphans.length,
      visibleCount,
      allVisible: visibleCount === orphans.length,
      noneVisible: visibleCount === 0,
    })
  }

  return cats
})

const totalToolsCount = computed(() => allCatalog.value.length)
const totalVisibleCount = computed(() => allCatalog.value.filter(t => isToolVisible(t.id)).length)

function toggleCategory(cat) {
  const shouldEnable = !cat.allVisible
  cat.tools.forEach(tool => {
    setToolVisible(tool.id, shouldEnable)
  })
}

function enableAll() {
  setAllToolsVisible(allCatalog.value.map(t => t.id), true)
}

function restoreDefault() {
  resetVisibleTools()
}

// ==================== 软件授权逻辑 ====================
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

const showRevokeConfirm = ref(false)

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

function handleKeydown(e) {
  if (props.open && e.key === 'Escape' && isCanClose.value) {
    handleClose()
  }
}

onMounted(() => window.addEventListener('keydown', handleKeydown))
onUnmounted(() => window.removeEventListener('keydown', handleKeydown))
</script>

<template>
  <div v-if="open" class="settings-modal-backdrop" @click.self="isCanClose && handleClose()">
    <div class="settings-modal-card" :class="{ 'card-blocked': !isCanClose }">
      <!-- 弹窗顶栏 -->
      <header class="modal-header">
        <div class="modal-title-wrap">
          <div class="modal-icon-badge">
            <IconBase name="settings" :size="18" />
          </div>
          <div>
            <h3 class="modal-title">系统偏好设置</h3>
            <p class="modal-desc">
              个性化配置外观主题模式、工具侧边栏展示及软件离线商业授权
            </p>
          </div>
        </div>

        <button
          v-if="isCanClose"
          class="modal-close-btn"
          type="button"
          title="关闭设置 (Esc)"
          aria-label="关闭"
          @click="handleClose"
        >
          <span class="close-cross"></span>
        </button>
      </header>

      <!-- 选项卡切换导航 -->
      <div class="settings-nav-tabs">
        <button
          class="tab-item"
          :class="{ active: currentTab === 'appearance', disabled: !isCanClose }"
          type="button"
          @click="switchTab('appearance')"
        >
          <span class="tab-icon">🎨</span>
          <span class="tab-title">外观主题</span>
        </button>

        <button
          class="tab-item"
          :class="{ active: currentTab === 'tools', disabled: !isCanClose }"
          type="button"
          @click="switchTab('tools')"
        >
          <IconBase name="grid" :size="14" />
          <span class="tab-title">工具展示管理</span>
        </button>

        <button
          class="tab-item"
          :class="{ active: currentTab === 'license' }"
          type="button"
          @click="switchTab('license')"
        >
          <IconBase :name="licenseStatus.state === 'licensed' ? 'shield' : 'key'" :size="14" />
          <span class="tab-title">软件授权许可证</span>
          <span class="tab-pill" :class="`pill-${licenseStatus.state}`">
            <template v-if="licenseStatus.state === 'licensed'">已激活</template>
            <template v-else-if="licenseStatus.state === 'trial'">试用剩 {{ licenseStatus.trialDaysLeft }} 天</template>
            <template v-else>未授权</template>
          </span>
        </button>
      </div>

      <!-- 试用期阻断/到期警示横幅 -->
      <div v-if="!licenseStatus.canUse" class="license-alert-banner alert-danger">
        <IconBase name="lock" :size="16" />
        <div class="alert-info">
          <strong>工具箱功能已锁定</strong>
          <span>{{ licenseStatus.message || '试用期已结束，请导入由管理员签发的 .lic 商业授权文件以解除限制。' }}</span>
        </div>
      </div>

      <!-- ================= TAB 1: 外观主题 ================= -->
      <div v-show="currentTab === 'appearance'" class="tab-content-panel custom-scroll">
        <div class="section-card">
          <div class="section-title-wrap">
            <h4 class="section-title">界面颜色模式</h4>
            <span class="section-subtitle">切换深色或浅色界面风格，即刻全局生效并自动保存</span>
          </div>

          <div class="theme-picker-grid">
            <!-- 深色模式卡片 -->
            <div
              class="theme-card dark-card"
              :class="{ selected: theme === 'dark' }"
              @click="setTheme('dark')"
            >
              <div class="theme-preview dark-preview">
                <div class="preview-sidebar"></div>
                <div class="preview-body">
                  <div class="preview-bar"></div>
                  <div class="preview-cards">
                    <div class="p-card"></div>
                    <div class="p-card"></div>
                  </div>
                </div>
              </div>
              <div class="theme-card-footer">
                <div class="theme-card-text">
                  <span class="theme-name">深色模式 (暗黑)</span>
                  <span class="theme-desc">低对比度护眼，沉浸式极客风格</span>
                </div>
                <span class="radio-indicator" :class="{ checked: theme === 'dark' }"></span>
              </div>
            </div>

            <!-- 浅色模式卡片 -->
            <div
              class="theme-card light-card"
              :class="{ selected: theme === 'light' }"
              @click="setTheme('light')"
            >
              <div class="theme-preview light-preview">
                <div class="preview-sidebar"></div>
                <div class="preview-body">
                  <div class="preview-bar"></div>
                  <div class="preview-cards">
                    <div class="p-card"></div>
                    <div class="p-card"></div>
                  </div>
                </div>
              </div>
              <div class="theme-card-footer">
                <div class="theme-card-text">
                  <span class="theme-name">浅色模式 (明亮)</span>
                  <span class="theme-desc">清晰高明度，适合明亮日间办公环境</span>
                </div>
                <span class="radio-indicator" :class="{ checked: theme === 'light' }"></span>
              </div>
            </div>
          </div>
        </div>

        <!-- 工作区说明与布局偏好 -->
        <div class="section-card">
          <div class="section-title-wrap">
            <h4 class="section-title">工作区说明与布局</h4>
            <span class="section-subtitle">自定义工具顶部说明卡片的展示形式，释放垂直工作区空间</span>
          </div>

          <div class="setting-row-item">
            <div class="setting-row-info">
              <span class="setting-row-title">工具头部紧凑模式 (收起详细说明)</span>
              <span class="setting-row-desc">默认将所有工具顶部的说明卡片收缩为极简单行，最大化扩充核心操作区与日志流视界</span>
            </div>
            <label class="switch-control" :title="compactHeader ? '点击切换为标准展开' : '点击切换为紧凑折叠'">
              <input
                type="checkbox"
                :checked="compactHeader"
                @change="toggleCompactHeader"
              />
              <span class="slider"></span>
            </label>
          </div>
        </div>
      </div>

      <!-- ================= TAB 2: 工具展示管理 ================= -->
      <div v-show="currentTab === 'tools'" class="tab-content-panel tab-tools-panel">
        <!-- 搜索与快捷操作 -->
        <div class="modal-toolbar">
          <div class="search-box">
            <IconBase name="search" :size="14" class="search-icon" />
            <input
              v-model="searchQuery"
              type="text"
              class="search-input"
              placeholder="在设置中快速搜索工具..."
              spellcheck="false"
            />
            <button v-if="searchQuery" class="clear-btn" type="button" title="清空搜索" @click="searchQuery = ''">
              <span class="clear-cross"></span>
            </button>
          </div>

          <div class="toolbar-stats">
            <span class="stat-badge">
              已显示 <strong>{{ totalVisibleCount }}</strong> / {{ totalToolsCount }} 个工具
            </span>
            <div class="toolbar-actions">
              <button class="btn-subtle" type="button" @click="enableAll">
                全部显示
              </button>
              <button class="btn-subtle" type="button" title="恢复默认展示工具" @click="restoreDefault">
                恢复默认
              </button>
            </div>
          </div>
        </div>

        <!-- 分类工具列表容器 -->
        <div class="tools-list-body custom-scroll">
          <div v-if="categorizedTools.length === 0" class="empty-state">
            <p>没有找到匹配的工具</p>
          </div>

          <section
            v-for="cat in categorizedTools"
            :key="cat.key"
            class="category-group"
          >
            <div class="category-header">
              <div class="cat-left">
                <span class="cat-icon-wrap">
                  <IconBase :name="cat.icon" :size="15" />
                </span>
                <strong class="cat-name">{{ cat.name }}</strong>
                <span class="cat-badge" :class="{ 'zero-badge': cat.visibleCount === 0 }">
                  {{ cat.visibleCount }} / {{ cat.totalCount }}
                </span>
                <span v-if="cat.visibleCount === 0" class="cat-hidden-hint">
                  (该分类在侧边栏已隐藏)
                </span>
              </div>

              <button
                class="btn-cat-toggle"
                type="button"
                :title="cat.allVisible ? '该分类全部隐藏' : '该分类全部显示'"
                @click="toggleCategory(cat)"
              >
                {{ cat.allVisible ? '全部隐藏' : '全部显示' }}
              </button>
            </div>

            <div class="tools-grid">
              <div
                v-for="tool in cat.tools"
                :key="tool.id"
                class="tool-item-card"
                :class="{ 'tool-hidden': !isToolVisible(tool.id) }"
                @click="setToolVisible(tool.id, !isToolVisible(tool.id))"
              >
                <div class="tool-item-left">
                  <div class="tool-icon-wrap">
                    <IconBase :name="tool.icon" :size="18" />
                  </div>
                  <div class="tool-info">
                    <div class="tool-title-row">
                      <span class="tool-name">{{ tool.name }}</span>
                      <span v-if="tool.stage === 'beta'" class="badge-beta">Beta</span>
                    </div>
                    <p class="tool-desc" :title="tool.description">
                      {{ tool.description || '无详细描述' }}
                    </p>
                  </div>
                </div>

                <div class="tool-item-right" @click.stop>
                  <label class="switch-control" :title="isToolVisible(tool.id) ? '点击隐藏' : '点击显示'">
                    <input
                      type="checkbox"
                      :checked="isToolVisible(tool.id)"
                      @change="setToolVisible(tool.id, $event.target.checked)"
                    />
                    <span class="slider"></span>
                  </label>
                </div>
              </div>
            </div>
          </section>
        </div>
      </div>

      <!-- ================= TAB 3: 软件授权许可证 ================= -->
      <div v-show="currentTab === 'license'" class="tab-content-panel custom-scroll">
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
                @click="handleCopyMachineId"
                title="复制机器码"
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
      </div>

      <!-- 底部操作栏 -->
      <footer class="modal-footer">
        <span class="save-hint">
          <template v-if="currentTab === 'tools'">✓ 勾选后即刻自动保存生效</template>
          <template v-else-if="currentTab === 'appearance'">✓ 主题模式即刻自动应用并记忆保存</template>
          <template v-else>采用 Ed25519 硬件绑定离线安全验签技术</template>
        </span>
        <button
          v-if="isCanClose"
          class="btn-primary"
          type="button"
          @click="handleClose"
        >
          完成
        </button>
      </footer>

      <!-- 移除授权二次确认弹窗 -->
      <div v-if="showRevokeConfirm" class="settings-confirm-mask" @click.self="showRevokeConfirm = false">
        <div class="settings-confirm-card">
          <div class="confirm-card-header">
            <span class="confirm-icon">⚠️</span>
            <h4>清除商业授权凭证确认</h4>
          </div>
          <div class="confirm-card-body">
            <p>确定要清除当前安装的许可证吗？</p>
            <p class="confirm-tip">清除后软件将恢复为初始试用或未授权状态，高级功能将受到限制。</p>
          </div>
          <div class="confirm-card-footer">
            <button class="btn-cancel" type="button" @click="showRevokeConfirm = false">取消</button>
            <button class="btn-danger-confirm" type="button" @click="executeRevoke">确定清除</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(4px);
  animation: fadeIn 0.18s ease-out;
  overflow: hidden;
}

@keyframes fadeIn {
  from { opacity: 0; transform: scale(0.98); }
  to { opacity: 1; transform: scale(1); }
}

.settings-modal-card {
  position: relative;
  width: 90%;
  max-width: 760px;
  height: 84vh;
  max-height: 720px;
  background-color: var(--bg-card, #1c1c24);
  border: 1px solid var(--border, #33333d);
  border-radius: 12px;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.45);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  overflow-x: hidden;
  color: var(--text, #e2e8f0);
  box-sizing: border-box;
}

.settings-modal-card.card-blocked {
  border-color: #ef4444;
  box-shadow: 0 0 0 1px #ef4444, 0 20px 50px rgba(239, 68, 68, 0.25);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  border-bottom: 1px solid var(--border, #33333d);
  background-color: var(--bg-surface, #15151c);
  flex-shrink: 0;
  box-sizing: border-box;
}

.modal-title-wrap {
  display: flex;
  align-items: center;
  gap: 12px;
}

.modal-icon-badge {
  width: 36px;
  height: 36px;
  border-radius: 9px;
  background: rgba(59, 130, 246, 0.12);
  color: #3b82f6;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.modal-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text, #f8fafc);
}

.modal-desc {
  margin: 2px 0 0;
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

.modal-close-btn {
  background: transparent;
  border: none;
  width: 30px;
  height: 30px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: var(--text-dim, #94a3b8);
  transition: all 0.15s;
  flex-shrink: 0;
}

.modal-close-btn:hover {
  background-color: var(--bg-hover, rgba(255, 255, 255, 0.08));
  color: var(--text, #fff);
}

.close-cross {
  position: relative;
  width: 14px;
  height: 14px;
}

.close-cross::before,
.close-cross::after {
  content: '';
  position: absolute;
  top: 6px;
  left: 0;
  width: 14px;
  height: 2px;
  background-color: currentColor;
  border-radius: 2px;
}

.close-cross::before { transform: rotate(45deg); }
.close-cross::after { transform: rotate(-45deg); }

/* 选项卡导航 */
.settings-nav-tabs {
  display: flex;
  padding: 0 24px;
  gap: 6px;
  background-color: var(--bg-surface, #15151c);
  border-bottom: 1px solid var(--border, #2d2d38);
  flex-shrink: 0;
  box-sizing: border-box;
  overflow-x: auto;
}

.tab-item {
  background: transparent;
  border: none;
  border-bottom: 2px solid transparent;
  padding: 10px 14px;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-dim, #94a3b8);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  transition: all 0.15s;
  margin-bottom: -1px;
  white-space: nowrap;
}

.tab-item:hover:not(.disabled) {
  color: var(--text, #f8fafc);
}

.tab-item.active {
  color: #3b82f6;
  border-bottom-color: #3b82f6;
  font-weight: 600;
}

.tab-item.disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.tab-pill {
  font-size: 11px;
  padding: 2px 7px;
  border-radius: 999px;
  font-weight: normal;
}

.pill-licensed {
  background: rgba(16, 185, 129, 0.15);
  color: #34d399;
}

.pill-trial {
  background: rgba(245, 158, 11, 0.15);
  color: #fbbf24;
}

.pill-expired,
.pill-tampered {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
}

.license-alert-banner {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 24px;
  background: rgba(239, 68, 68, 0.12);
  border-bottom: 1px solid rgba(239, 68, 68, 0.25);
  color: #fca5a5;
  font-size: 12.5px;
  flex-shrink: 0;
  box-sizing: border-box;
}

.alert-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.alert-info strong {
  color: #f87171;
}

/* 统一面板容器 */
.tab-content-panel {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  padding: 20px 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  box-sizing: border-box;
  width: 100%;
}

.tab-tools-panel {
  padding: 0;
  gap: 0;
  overflow-y: hidden;
  overflow-x: hidden;
}

/* 卡片容器 */
.section-card {
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 9px;
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  box-sizing: border-box;
  width: 100%;
}

.section-title-wrap {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.section-title-wrap.row-between {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
}

.section-title {
  margin: 0;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--text, #f8fafc);
}

.section-subtitle {
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

/* 主题选择器 Grid */
.theme-picker-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  width: 100%;
  box-sizing: border-box;
}

.theme-card {
  background: var(--bg-card, #1c1c24);
  border: 2px solid var(--border, #333340);
  border-radius: 10px;
  padding: 12px;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: all 0.18s ease;
  box-sizing: border-box;
  min-width: 0;
}

.theme-card:hover {
  border-color: #4b5563;
  transform: translateY(-2px);
}

.theme-card.selected {
  border-color: #3b82f6;
  box-shadow: 0 4px 14px rgba(59, 130, 246, 0.2);
}

.theme-preview {
  height: 90px;
  border-radius: 6px;
  display: flex;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.08);
  box-sizing: border-box;
}

.dark-preview {
  background: #111116;
}

.dark-preview .preview-sidebar {
  width: 25%;
  background: #181820;
  border-right: 1px solid #282833;
}

.dark-preview .preview-body {
  flex: 1;
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.dark-preview .preview-bar {
  height: 8px;
  background: #252530;
  border-radius: 3px;
  width: 60%;
}

.dark-preview .preview-cards {
  display: flex;
  gap: 6px;
  flex: 1;
}

.dark-preview .p-card {
  flex: 1;
  background: #1c1c24;
  border-radius: 4px;
}

.light-preview {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.light-preview .preview-sidebar {
  width: 25%;
  background: #f1f5f9;
  border-right: 1px solid #e2e8f0;
}

.light-preview .preview-body {
  flex: 1;
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.light-preview .preview-bar {
  height: 8px;
  background: #cbd5e1;
  border-radius: 3px;
  width: 60%;
}

.light-preview .preview-cards {
  display: flex;
  gap: 6px;
  flex: 1;
}

.light-preview .p-card {
  flex: 1;
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 4px;
}

.theme-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.theme-card-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.theme-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text, #f8fafc);
}

.theme-desc {
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
}

.radio-indicator {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  border: 2px solid var(--border, #4b5563);
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
  flex-shrink: 0;
}

.radio-indicator.checked {
  border-color: #3b82f6;
  background: #3b82f6;
}

.radio-indicator.checked::after {
  content: '';
  width: 6px;
  height: 6px;
  background: #fff;
  border-radius: 50%;
}

/* ================= 工具展示管理样式（彻底消除横向滚动条） ================= */
.modal-toolbar {
  padding: 12px 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  border-bottom: 1px solid var(--border, #2d2d38);
  background-color: var(--bg-card, #1c1c24);
  flex-shrink: 0;
  box-sizing: border-box;
  width: 100%;
}

.search-box {
  position: relative;
  flex: 1;
  max-width: 320px;
  display: flex;
  align-items: center;
  min-width: 0;
}

.search-icon {
  position: absolute;
  left: 10px;
  color: var(--text-dim, #94a3b8);
}

.search-input {
  width: 100%;
  padding: 7px 30px 7px 32px;
  font-size: 12.5px;
  background-color: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 6px;
  color: var(--text, #e2e8f0);
  outline: none;
  box-sizing: border-box;
}

.search-input:focus {
  border-color: #3b82f6;
}

.clear-btn {
  position: absolute;
  right: 8px;
  background: transparent;
  border: none;
  cursor: pointer;
  color: var(--text-dim, #94a3b8);
}

.clear-cross {
  position: relative;
  display: inline-block;
  width: 10px;
  height: 10px;
}

.clear-cross::before,
.clear-cross::after {
  content: '';
  position: absolute;
  top: 4px;
  left: 0;
  width: 10px;
  height: 2px;
  background-color: currentColor;
}

.clear-cross::before { transform: rotate(45deg); }
.clear-cross::after { transform: rotate(-45deg); }

.toolbar-stats {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.stat-badge {
  font-size: 12px;
  color: var(--text-dim, #94a3b8);
  white-space: nowrap;
}

.stat-badge strong {
  color: #3b82f6;
}

.toolbar-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.btn-subtle {
  background-color: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  color: var(--text, #e2e8f0);
  font-size: 11.5px;
  padding: 5px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
  white-space: nowrap;
}

.btn-subtle:hover {
  background-color: var(--bg-hover, rgba(255, 255, 255, 0.08));
  border-color: #4b5563;
}

.tools-list-body {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden !important;
  padding: 16px 24px;
  display: flex;
  flex-direction: column;
  gap: 20px;
  box-sizing: border-box;
  width: 100%;
}

.category-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
  box-sizing: border-box;
}

.category-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--border, #2d2d38);
  width: 100%;
  box-sizing: border-box;
}

.cat-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cat-icon-wrap {
  color: #3b82f6;
  display: flex;
}

.cat-name {
  font-size: 13px;
  color: var(--text, #f8fafc);
}

.cat-badge {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--bg-hover, rgba(255, 255, 255, 0.08));
  color: var(--text-dim, #94a3b8);
}

.cat-badge.zero-badge {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
}

.cat-hidden-hint {
  font-size: 11px;
  color: #f87171;
}

.btn-cat-toggle {
  background: transparent;
  border: none;
  font-size: 11.5px;
  color: #3b82f6;
  cursor: pointer;
  white-space: nowrap;
}

.btn-cat-toggle:hover {
  text-decoration: underline;
}

/* 核心网格布局：强制自适应并不允许单项把列撑爆 */
.tools-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
  box-sizing: border-box;
}

@media (max-width: 660px) {
  .tools-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

.tool-item-card {
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #282833);
  border-radius: 8px;
  padding: 10px 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  cursor: pointer;
  transition: all 0.15s;
  min-width: 0;
  width: 100%;
  box-sizing: border-box;
  overflow: hidden;
}

.tool-item-card:hover {
  border-color: #4b5563;
}

.tool-item-card.tool-hidden {
  opacity: 0.55;
  background: transparent;
}

.tool-item-left {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
  min-width: 0;
  overflow: hidden;
}

.tool-icon-wrap {
  width: 32px;
  height: 32px;
  border-radius: 7px;
  background: var(--bg-card, #1c1c24);
  border: 1px solid var(--border, #2d2d38);
  display: flex;
  align-items: center;
  justify-content: center;
  color: #3b82f6;
  flex-shrink: 0;
}

.tool-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex: 1;
  min-width: 0;
  overflow: hidden;
}

.tool-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  overflow: hidden;
}

.tool-name {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text, #f8fafc);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
}

.badge-beta {
  font-size: 9.5px;
  padding: 0 4px;
  border-radius: 4px;
  background: rgba(245, 158, 11, 0.15);
  color: #fbbf24;
  flex-shrink: 0;
}

.tool-desc {
  margin: 0;
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  min-width: 0;
  max-width: 100%;
}

.tool-item-right {
  display: flex;
  align-items: center;
  flex-shrink: 0;
}

.setting-row-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  background-color: var(--bg-card, #1e293b);
  border: 1px solid var(--border, rgba(255, 255, 255, 0.08));
  border-radius: 8px;
  margin-top: 10px;
}

.setting-row-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.setting-row-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text, #f8fafc);
}

.setting-row-desc {
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

/* 开关控件 Switch */
.switch-control {
  position: relative;
  display: inline-block;
  width: 34px;
  height: 18px;
  cursor: pointer;
  flex-shrink: 0;
}

.switch-control input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  inset: 0;
  background-color: var(--border, #3a3a48);
  border-radius: 18px;
  transition: 0.2s;
}

.slider::before {
  position: absolute;
  content: '';
  height: 14px;
  width: 14px;
  left: 2px;
  bottom: 2px;
  background-color: #fff;
  border-radius: 50%;
  transition: 0.2s;
}

input:checked + .slider {
  background-color: #3b82f6;
}

input:checked + .slider::before {
  transform: translateX(16px);
}

/* ================= 软件授权样式 ================= */
.license-panel-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  width: 100%;
  box-sizing: border-box;
}

.machine-id-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: var(--bg-card, #0f0f14);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 7px;
  padding: 8px 12px;
  box-sizing: border-box;
  width: 100%;
}

.machine-code {
  font-family: 'JetBrains Mono', Consolas, Menlo, monospace;
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.8px;
  color: #38bdf8;
  word-break: break-all;
}

.copy-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: var(--bg-hover, rgba(255, 255, 255, 0.08));
  border: 1px solid var(--border, #3a3a48);
  color: var(--text, #e2e8f0);
  font-size: 11.5px;
  padding: 5px 12px;
  border-radius: 6px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s;
  flex-shrink: 0;
}

.copy-btn:hover {
  background: #3b82f6;
  color: #fff;
  border-color: #3b82f6;
}

.copy-btn.copied {
  background: #10b989;
  border-color: #10b989;
  color: #fff;
}

.text-danger-btn {
  background: transparent;
  border: none;
  color: #f87171;
  font-size: 11.5px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  padding: 3px 6px;
  border-radius: 4px;
  white-space: nowrap;
}

.text-danger-btn:hover {
  background: rgba(239, 68, 68, 0.15);
}

.license-meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
  box-sizing: border-box;
}

.meta-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
  background: var(--bg-card, #0f0f14);
  border: 1px solid var(--border, #282833);
  padding: 8px 10px;
  border-radius: 6px;
  min-width: 0;
  box-sizing: border-box;
}

.meta-label {
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
}

.meta-value {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text, #e2e8f0);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.meta-value.highlight {
  color: #34d399;
  font-weight: 600;
}

.meta-value.monospace {
  font-family: monospace;
  font-size: 11.5px;
}

.import-tabs {
  display: flex;
  background: var(--bg-card, #0f0f14);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
  flex-shrink: 0;
}

.subtab-btn {
  background: transparent;
  border: none;
  color: var(--text-dim, #94a3b8);
  font-size: 11px;
  padding: 3px 8px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s;
  white-space: nowrap;
}

.subtab-btn.active {
  background: var(--bg-surface, #242430);
  color: var(--text, #f8fafc);
  font-weight: 500;
}

.drop-zone {
  border: 2px dashed var(--border, #3a3a48);
  border-radius: 8px;
  padding: 20px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: pointer;
  transition: all 0.18s;
  background: var(--bg-card, #0f0f14);
  text-align: center;
  box-sizing: border-box;
  width: 100%;
}

.drop-zone:hover,
.drop-zone.dragging {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.05);
}

.drop-zone.has-file {
  border-color: #10b989;
  background: rgba(16, 185, 129, 0.05);
}

.drop-icon {
  color: var(--text-dim, #64748b);
}

.drop-zone.has-file .drop-icon {
  color: #10b989;
}

.drop-prompt {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.drop-prompt strong {
  font-size: 12.5px;
  color: var(--text, #e2e8f0);
}

.drop-prompt span {
  font-size: 11px;
  color: var(--text-dim, #64748b);
}

.selected-file-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.selected-file-info .file-name {
  font-weight: 600;
  color: #34d399;
  font-size: 13px;
}

.selected-file-info .file-tip {
  font-size: 11px;
  color: var(--text-dim, #64748b);
}

.license-textarea {
  width: 100%;
  background: var(--bg-card, #0f0f14);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 7px;
  padding: 8px 10px;
  color: var(--text, #e2e8f0);
  font-family: monospace;
  font-size: 11.5px;
  resize: vertical;
  outline: none;
  box-sizing: border-box;
}

.license-textarea:focus {
  border-color: #3b82f6;
}

.action-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 10px;
}

.primary-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: #3b82f6;
  color: #fff;
  border: none;
  font-size: 12px;
  font-weight: 500;
  padding: 7px 14px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
}

.primary-action-btn:hover:not(:disabled) {
  background: #2563eb;
}

.primary-action-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.action-feedback {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 11.5px;
  margin-top: 8px;
}

.feedback-success {
  background: rgba(16, 185, 129, 0.15);
  border: 1px solid rgba(16, 185, 129, 0.3);
  color: #34d399;
}

.feedback-error {
  background: rgba(239, 68, 68, 0.15);
  border: 1px solid rgba(239, 68, 68, 0.3);
  color: #f87171;
}

/* 底部操作 */
.modal-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  border-top: 1px solid var(--border, #33333d);
  background-color: var(--bg-surface, #15151c);
  flex-shrink: 0;
  box-sizing: border-box;
  width: 100%;
}

.save-hint {
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

.btn-primary {
  background-color: #3b82f6;
  color: #ffffff;
  border: none;
  padding: 6px 16px;
  font-size: 12.5px;
  font-weight: 500;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
}

.btn-primary:hover {
  background-color: #2563eb;
}

.empty-state {
  text-align: center;
  padding: 30px;
  color: var(--text-dim, #94a3b8);
  font-size: 13px;
}

.custom-scroll::-webkit-scrollbar {
  width: 6px;
  height: 0px !important;
}
.custom-scroll::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.12);
  border-radius: 3px;
}

/* 许可证二次确认弹窗样式 */
.settings-confirm-mask {
  position: absolute;
  inset: 0;
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(2px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  border-radius: 16px;
}
.settings-confirm-card {
  width: 90%;
  max-width: 400px;
  background: var(--bg-card, #ffffff);
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.25);
  border: 1px solid var(--border-color, #e2e8f0);
}
.confirm-card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.confirm-card-header .confirm-icon {
  font-size: 18px;
}
.confirm-card-header h4 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: #dc2626;
}
.confirm-card-body p {
  margin: 0 0 6px 0;
  font-size: 13.5px;
  color: var(--text-color, #334155);
}
.confirm-card-body .confirm-tip {
  font-size: 12px;
  color: #94a3b8;
  margin: 0;
}
.confirm-card-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 18px;
}
.confirm-card-footer .btn-cancel {
  padding: 6px 14px;
  border-radius: 6px;
  border: 1px solid var(--border-color, #cbd5e1);
  background: transparent;
  color: var(--text-color, #475569);
  cursor: pointer;
  font-size: 13px;
}
.confirm-card-footer .btn-danger-confirm {
  padding: 6px 14px;
  border-radius: 6px;
  border: none;
  background: #dc2626;
  color: #ffffff;
  cursor: pointer;
  font-size: 13px;
  font-weight: 500;
}
</style>
