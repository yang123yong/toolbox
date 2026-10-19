<!-- SettingsAppearanceTab.vue: 设置弹窗 - 外观主题与工作区紧凑模式选项卡视图切片 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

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
    </div>
  </div>
</template>
