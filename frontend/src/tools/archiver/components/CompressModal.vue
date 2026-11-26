<!-- CompressModal.vue: 新建压缩配置弹窗 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  visible: { type: Boolean, default: false },
  sourcePaths: { type: Array, default: () => [] },
  archivePath: { type: String, default: '' },
  format: { type: String, default: 'zip' },
  compressionLevel: { type: String, default: 'default' },
  loading: { type: Boolean, default: false },
  error: { type: String, default: '' },
})

const emit = defineEmits([
  'close',
  'add-sources',
  'add-dir',
  'browse-save-path',
  'confirm-compress',
  'remove-source',
  'update:format',
  'update:compressionLevel',
  'update:archivePath',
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
              <IconBase name="archive" :size="16" />
            </div>
            <div>
              <h4 class="modal-title">新建压缩文件</h4>
              <span class="modal-subtitle">打包选中的文件和目录并选择压缩算法</span>
            </div>
          </div>
          <button class="modal-close-btn" type="button" @click="emit('close')">
            <IconBase name="close" :size="12" />
          </button>
        </div>

        <!-- 主体 -->
        <div class="arch-modal-body">
          <!-- 待压缩源文件列表 -->
          <div class="form-group">
            <div class="field-header-row">
              <label class="form-label">待压缩文件/文件夹 ({{ sourcePaths.length }})：</label>
              <div class="field-actions-group">
                <button class="text-action-btn" type="button" @click="emit('add-sources')">
                  <IconBase name="plus" :size="12" />
                  <span>添加文件...</span>
                </button>
                <button class="text-action-btn" type="button" @click="emit('add-dir')">
                  <IconBase name="folder-open" :size="12" />
                  <span>添加文件夹...</span>
                </button>
              </div>
            </div>

            <div class="source-list-box">
              <div v-if="sourcePaths.length === 0" class="source-empty-hint">
                暂未添加任何源文件，请点击上方「添加文件」按钮选择
              </div>
              <div
                v-for="(src, idx) in sourcePaths"
                :key="src"
                class="source-item-row"
              >
                <IconBase name="file" :size="13" class="src-file-icon" />
                <span class="src-path-text" :title="src">{{ src }}</span>
                <button
                  class="remove-src-btn"
                  type="button"
                  title="移除此项"
                  @click="emit('remove-source', idx)"
                >
                  <IconBase name="close" :size="11" />
                </button>
              </div>
            </div>
          </div>

          <!-- 压缩格式与压缩等级 -->
          <div class="form-row-grid">
            <div class="form-group">
              <label class="form-label">归档格式：</label>
              <select
                :value="format"
                class="form-select"
                @change="emit('update:format', $event.target.value)"
              >
                <option value="zip">ZIP (通用高兼容)</option>
                <option value="tar.gz">TAR.GZ (Linux/开发常用)</option>
                <option value="tar">TAR (仅归档不压缩)</option>
              </select>
            </div>

            <div class="form-group">
              <label class="form-label">压缩等级：</label>
              <select
                :value="compressionLevel"
                class="form-select"
                @change="emit('update:compressionLevel', $event.target.value)"
              >
                <option value="store">仅存储 (无压缩，极速)</option>
                <option value="fast">快速压缩 (节省时间)</option>
                <option value="default">标准压缩 (推荐平衡)</option>
                <option value="best">最大压缩 (极致压缩率)</option>
              </select>
            </div>
          </div>

          <!-- 输出压缩包路径 -->
          <div class="form-group">
            <label class="form-label">输出压缩包路径：</label>
            <div class="input-with-action">
              <input
                :value="archivePath"
                type="text"
                class="form-text-input"
                placeholder="例如：D:/Archive/backup.zip"
                @input="emit('update:archivePath', $event.target.value)"
              />
              <button
                class="arch-btn"
                type="button"
                title="选择保存位置与文件名"
                @click="emit('browse-save-path')"
              >
                <IconBase name="folder-open" :size="13" />
                <span>另存为...</span>
              </button>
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
            :disabled="!archivePath || sourcePaths.length === 0 || loading"
            @click="emit('confirm-compress')"
          >
            <IconBase v-if="!loading" name="archive" :size="13" />
            <span v-if="loading">正在打包压缩中...</span>
            <span v-else>立即开始压缩</span>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

