<!-- ToolSettingsModal.vue: 全局设置弹窗主容器，负责组装外观主题、工具展示管理与软件授权许可证子组件 -->
<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useCatalog } from '@/composables/useCatalog.js'
import { usePreferences } from '@/composables/usePreferences.js'
import { useLicense } from '@/composables/useLicense.js'
import { useToast } from '@/composables/useToast.js'

import SettingsAppearanceTab from './settings/SettingsAppearanceTab.vue'
import SettingsToolsTab from './settings/SettingsToolsTab.vue'
import SettingsStorageTab from './settings/SettingsStorageTab.vue'
import SettingsBackupTab from './settings/SettingsBackupTab.vue'
import SettingsLicenseTab from './settings/SettingsLicenseTab.vue'
import SettingsAITab from './settings/SettingsAITab.vue'
import SettingsDiagnosticsTab from './settings/SettingsDiagnosticsTab.vue'
import './settings/styles/settings-modal.css'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  defaultTab: {
    type: String,
    default: 'appearance', // 'appearance' | 'tools' | 'storage' | 'backup' | 'ai' | 'diagnostics' | 'license'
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
// 软件许可证授权状态
const { licenseStatus, loadLicenseStatus } = useLicense()
const { showToast } = useToast()

const currentTab = ref(props.defaultTab || 'appearance')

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

const aiTabRef = ref(null)

async function handleClose() {
  if (isCanClose.value) {
    if (currentTab.value === 'ai' && aiTabRef.value?.save) {
      try {
        await aiTabRef.value.save(true)
      } catch (e) {
        console.error('自动保存 AI 设置失败:', e)
      }
    }
    emit('close')
  } else {
    showToast('当前试用已结束，需导入有效许可证后方可使用', 'warn')
  }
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
              个性化配置外观主题模式、工具侧边栏展示、数据存储、运行诊断及软件离线商业授权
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
          <IconBase name="palette" :size="14" />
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
          :class="{ active: currentTab === 'storage', disabled: !isCanClose }"
          type="button"
          @click="switchTab('storage')"
        >
          <IconBase name="folder" :size="14" />
          <span class="tab-title">存储路径</span>
        </button>

        <button
          class="tab-item"
          :class="{ active: currentTab === 'backup', disabled: !isCanClose }"
          type="button"
          @click="switchTab('backup')"
        >
          <IconBase name="save" :size="14" />
          <span class="tab-title">数据备份与恢复</span>
        </button>

        <button
          class="tab-item"
          :class="{ active: currentTab === 'ai', disabled: !isCanClose }"
          type="button"
          @click="switchTab('ai')"
        >
          <IconBase name="sparkle" :size="14" />
          <span class="tab-title">AI 大模型</span>
        </button>

        <button
          class="tab-item"
          :class="{ active: currentTab === 'diagnostics', disabled: !isCanClose }"
          type="button"
          @click="switchTab('diagnostics')"
        >
          <IconBase name="activity" :size="14" />
          <span class="tab-title">诊断</span>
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
      <SettingsAppearanceTab
        v-show="currentTab === 'appearance'"
        :theme="theme"
        :compact-header="compactHeader"
        @set-theme="setTheme"
        @toggle-compact-header="toggleCompactHeader"
      />

      <!-- ================= TAB 2: 工具展示管理 ================= -->
      <SettingsToolsTab
        v-show="currentTab === 'tools'"
        :all-catalog="allCatalog"
        :categories="categories"
        :is-tool-visible="isToolVisible"
        @set-tool-visible="setToolVisible"
        @set-all-tools-visible="setAllToolsVisible"
        @reset-visible-tools="resetVisibleTools"
      />

      <!-- ================= TAB 3: 数据存储路径设置 ================= -->
      <SettingsStorageTab
        v-show="currentTab === 'storage'"
      />

      <!-- ================= TAB 4: 数据备份与恢复 ================= -->
      <SettingsBackupTab
        v-show="currentTab === 'backup'"
      />

      <!-- ================= TAB 4: AI 大模型 (通义千问) ================= -->
      <SettingsAITab
        ref="aiTabRef"
        v-show="currentTab === 'ai'"
      />

      <!-- ================= TAB 5: 运行诊断 ================= -->
      <SettingsDiagnosticsTab v-show="currentTab === 'diagnostics'" />

      <!-- ================= TAB 6: 软件授权许可证 ================= -->
      <SettingsLicenseTab
        v-show="currentTab === 'license'"
      />

      <!-- 底部操作栏 -->
      <footer class="modal-footer">
        <span class="save-hint">
          <template v-if="currentTab === 'tools'"><IconBase name="check" :size="12" /> 勾选后即刻自动保存生效</template>
          <template v-else-if="currentTab === 'appearance'"><IconBase name="check" :size="12" /> 主题模式即刻自动应用并记忆保存</template>
          <template v-else-if="currentTab === 'storage'"><IconBase name="folder" :size="12" /> 支持自定义数据路径与一键无损完整数据迁移</template>
          <template v-else-if="currentTab === 'backup'"><IconBase name="shield" :size="12" /> 支持 AES-256 强加密打包与一键增量合并/全量覆盖恢复</template>
          <template v-else-if="currentTab === 'ai'"><IconBase name="sparkle" :size="12" /> 开关切换与配置变更即刻自动保存生效</template>
          <template v-else-if="currentTab === 'diagnostics'"><IconBase name="activity" :size="12" /> 统一查看后端运行日志与前端错误记录</template>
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
    </div>
  </div>
</template>
