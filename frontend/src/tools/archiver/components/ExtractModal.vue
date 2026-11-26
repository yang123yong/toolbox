<!-- ExtractModal.vue: 解压配置确认弹窗 (带 Zip-Slip 安全提示与目录选择) -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  targetDir: { type: String, default: '' },
  overwrite: { type: Boolean, default: true },
  selectedOnly: { type: Boolean, default: false },
  selectedCount: { type: Number, default: 0 },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits([
  'close',
  'browse-target',
  'confirm-extract',
  'update:targetDir',
  'update:overwrite',
])
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="arch-modal-backdrop" @click.self="emit('close')">
      <div class="arch-modal-card" @click.stop>
        <!-- 头部 -->
        <div class="arch-modal-header">
          <div class="header-titles">
            <div class="header-badge">
              <IconBase name="download" :size="16" />
            </div>
            <div>
              <h4 class="modal-title">
                {{ selectedOnly ? `解压已选中的 ${selectedCount} 个文件` : '解压全部文件' }}
              </h4>
              <span class="modal-subtitle">请选择解压文件的释放目的地文件夹</span>
            </div>
          </div>
          <button class="modal-close-btn" type="button" @click="emit('close')">
            <IconBase name="close" :size="12" />
          </button>
        </div>

        <!-- 主体 -->
        <div class="arch-modal-body">
          <!-- 目标路径选择 -->
          <div class="form-group">
            <label class="form-label">解压目标目录：</label>
            <div class="input-with-action">
              <input
                :value="targetDir"
                type="text"
                class="form-text-input"
                placeholder="例如：D:/Downloads/ExtractedFolder"
                @input="emit('update:targetDir', $event.target.value)"
              />
              <button
                class="arch-btn"
                type="button"
                title="浏览选择目标文件夹"
                @click="emit('browse-target')"
              >
                <IconBase name="folder-open" :size="13" />
                <span>浏览...</span>
              </button>
            </div>
          </div>

          <!-- 覆盖选项 -->
          <div class="form-group">
            <label class="form-checkbox-label">
              <input
                :checked="overwrite"
                type="checkbox"
                class="arch-checkbox"
                @change="emit('update:overwrite', $event.target.checked)"
              />
              <span>如果目标目录存在同名文件，自动覆盖</span>
            </label>
          </div>

          <!-- 安全防护标识 -->
          <div class="security-shield-card">
            <IconBase name="lock" :size="14" class="shield-icon" />
            <div class="shield-texts">
              <span class="shield-title">安全沙箱防御生效中</span>
              <span class="shield-desc">
                已启用 Zip-Slip 路径逃逸检测，任何试图解压至目标目录外的非法文件将被主动拦截阻断。
              </span>
            </div>
          </div>

          <!-- 错误提示 -->
          <div v-if="error" class="arch-modal-error">
            <IconBase name="alert-circle" :size="15" />
            <span>{{ error }}</span>
          </div>
        </div>

        <!-- 底部 -->
        <div class="arch-modal-footer">
          <button
            class="arch-btn"
            type="button"
            :disabled="loading"
            @click="emit('close')"
          >
            取消
          </button>
          <button
            class="arch-btn primary"
            type="button"
            :disabled="!targetDir || loading"
            @click="emit('confirm-extract')"
          >
            <IconBase v-if="!loading" name="download" :size="13" />
            <span v-if="loading">正在解压中...</span>
            <span v-else>立即解压</span>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

