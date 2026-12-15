<!-- SettingsAppearanceTab.vue: 设置弹窗 - 外观主题与工作区紧凑模式选项卡视图切片 -->
<script setup>
import { ref } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { CreateDesktopShortcut } from '@wailsjs/go/main/App'
import { useToast } from '@/composables/useToast.js'
import { usePreferences } from '@/composables/usePreferences.js'

defineProps({
  theme: {
    type: String,
    default: 'dark',
  },
  compactHeader: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['set-theme', 'toggle-compact-header'])

const { showToast } = useToast()
const { closeAction, setCloseAction, restoreSession, toggleRestoreSession } = usePreferences()
const isCreating = ref(false)

async function handleManualCreateShortcut() {
  isCreating.value = true
  try {
    if (window?.go?.main?.App?.CreateDesktopShortcut) {
      await CreateDesktopShortcut()
      showToast('桌面快捷方式已成功创建！', 'success')
    } else {
      showToast('当前运行环境不支持快捷方式生成', 'info')
    }
  } catch (err) {
    showToast(`创建快捷方式失败: ${err?.message || err}`, 'error')
  } finally {
    isCreating.value = false
  }
}
</script>

<template>
  <div class="tab-content-panel custom-scroll">
    <!-- 界面颜色模式 -->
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
          @click="$emit('set-theme', 'dark')"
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
              <div class="theme-name-row">
                <IconBase name="moon" :size="15" class="theme-title-icon moon-icon" />
                <span class="theme-name">深色模式 (暗黑)</span>
              </div>
              <span class="theme-desc">低对比度护眼，沉浸式极客风格</span>
            </div>
            <span class="radio-indicator" :class="{ checked: theme === 'dark' }"></span>
          </div>
        </div>

        <!-- 浅色模式卡片 -->
        <div
          class="theme-card light-card"
          :class="{ selected: theme === 'light' }"
          @click="$emit('set-theme', 'light')"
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
              <div class="theme-name-row">
                <IconBase name="sun" :size="15" class="theme-title-icon sun-icon" />
                <span class="theme-name">浅色模式 (明亮)</span>
              </div>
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
            @change="$emit('toggle-compact-header')"
          />
          <span class="slider"></span>
        </label>
      </div>

      <div class="setting-row-item">
        <div class="setting-row-info">
          <span class="setting-row-title">启动时恢复上次打开的工具窗口</span>
          <span class="setting-row-desc">重新打开工具箱时，自动还原退出前已打开的工具标签页、当前激活工具及主窗口尺寸状态</span>
        </div>
        <label class="switch-control" :title="restoreSession ? '点击关闭启动会话恢复' : '点击开启启动会话恢复'">
          <input
            type="checkbox"
            :checked="restoreSession"
            @change="toggleRestoreSession()"
          />
          <span class="slider"></span>
        </label>
      </div>
    </div>

    <!-- 窗口关闭行为 -->
    <div class="section-card">
      <div class="section-title-wrap">
        <h4 class="section-title">窗口关闭行为</h4>
        <span class="section-subtitle">配置点击主窗口右上角关闭按钮 (✕) 时的默认响应动作</span>
      </div>

      <div class="close-action-options">
        <label
          class="close-action-card"
          :class="{ selected: closeAction === 'ask' }"
          @click="setCloseAction('ask')"
        >
          <div class="close-action-info">
            <span class="close-action-name">每次询问 (默认)</span>
            <span class="close-action-desc">弹出确认对话框，由您选择最小化或直接退出</span>
          </div>
          <span class="radio-indicator" :class="{ checked: closeAction === 'ask' }"></span>
        </label>

        <label
          class="close-action-card"
          :class="{ selected: closeAction === 'minimize' }"
          @click="setCloseAction('minimize')"
        >
          <div class="close-action-info">
            <span class="close-action-name">最小化到任务栏</span>
            <span class="close-action-desc">隐藏主窗口，保持后台服务 (MQTT、静态站点等) 继续运行</span>
          </div>
          <span class="radio-indicator" :class="{ checked: closeAction === 'minimize' }"></span>
        </label>

        <label
          class="close-action-card"
          :class="{ selected: closeAction === 'quit' }"
          @click="setCloseAction('quit')"
        >
          <div class="close-action-info">
            <span class="close-action-name">彻底退出程序</span>
            <span class="close-action-desc">直接关闭所有窗口并终止后台网络与调试服务</span>
          </div>
          <span class="radio-indicator" :class="{ checked: closeAction === 'quit' }"></span>
        </label>
      </div>
    </div>

    <!-- 系统集成与快捷方式 -->
    <div class="section-card">
      <div class="section-title-wrap">
        <h4 class="section-title">系统集成与快捷方式</h4>
        <span class="section-subtitle">随时为 Toolbox 工具箱在当前 Windows 桌面上创建或修复快捷方式</span>
      </div>

      <div class="setting-row-item">
        <div class="setting-row-info">
          <span class="setting-row-title">桌面快捷方式</span>
          <span class="setting-row-desc">在当前系统桌面上生成「Toolbox 工具箱.lnk」，方便随时双击启动</span>
        </div>
        <button
          class="btn-primary shortcut-create-btn"
          type="button"
          :disabled="isCreating"
          @click="handleManualCreateShortcut"
        >
          <IconBase v-if="!isCreating" name="plus" :size="12" />
          <span>{{ isCreating ? '正在生成...' : '创建桌面图标' }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.shortcut-create-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 14px;
  font-size: 12px;
  white-space: nowrap;
  flex-shrink: 0;
}

.shortcut-create-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
