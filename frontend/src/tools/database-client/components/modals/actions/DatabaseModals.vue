<!-- 数据库操作弹窗集合：负责新建数据库 (CREATE DATABASE) 与删除数据库 (DROP DATABASE 安全二次校验) -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  createDbModal: {
    type: Object,
    required: true,
  },
  dropDbModal: {
    type: Object,
    required: true,
  },
  onCharsetChange: {
    type: Function,
    default: () => {},
  },
})

const emit = defineEmits([
  'submit-create-db',
  'submit-drop-database',
])
</script>

<template>
  <div class="database-modals-wrap">
    <!-- 1. 新建数据库弹窗 -->
    <div
      v-if="createDbModal.visible"
      class="db-modal-mask"
      @click.self="createDbModal.visible = false"
    >
      <div class="db-modal-card small">
        <div class="modal-header">
          <h4>新建数据库 (CREATE DATABASE)</h4>
          <button class="modal-close" type="button" @click="createDbModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <label>目标连接</label>
            <input type="text" class="db-input" :value="createDbModal.conn?.name" disabled />
          </div>
          <div class="form-row">
            <label>数据库名称 *</label>
            <input
              v-model="createDbModal.name"
              type="text"
              class="db-input"
              placeholder="例如: shop_db"
              autofocus
              @keydown.enter="emit('submit-create-db')"
            />
          </div>
          <div class="form-row">
            <label>字符集 (Charset)</label>
            <select v-model="createDbModal.charset" class="db-select" @change="onCharsetChange">
              <option value="utf8mb4">utf8mb4 (推荐，支持 Emoji 与完整 Unicode)</option>
              <option value="utf8">utf8 (UTF-8 别名)</option>
              <option value="gbk">gbk (中文 GBK)</option>
              <option value="latin1">latin1 (ISO-8859-1)</option>
            </select>
          </div>
          <div class="form-row">
            <label>排序规则 (Collation)</label>
            <select v-model="createDbModal.collation" class="db-select">
              <template v-if="createDbModal.charset === 'utf8mb4'">
                <option value="utf8mb4_general_ci">utf8mb4_general_ci</option>
                <option value="utf8mb4_unicode_ci">utf8mb4_unicode_ci</option>
                <option value="utf8mb4_bin">utf8mb4_bin (区分大小写)</option>
              </template>
              <template v-else-if="createDbModal.charset === 'utf8'">
                <option value="utf8_general_ci">utf8_general_ci</option>
                <option value="utf8_unicode_ci">utf8_unicode_ci</option>
              </template>
              <template v-else-if="createDbModal.charset === 'gbk'">
                <option value="gbk_chinese_ci">gbk_chinese_ci</option>
                <option value="gbk_bin">gbk_bin</option>
              </template>
              <template v-else>
                <option value="latin1_swedish_ci">latin1_swedish_ci</option>
              </template>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="createDbModal.visible = false">取消</button>
          <button
            class="tb-btn primary"
            type="button"
            :disabled="createDbModal.submitting"
            @click="emit('submit-create-db')"
          >
            {{ createDbModal.submitting ? '创建中...' : '确认创建' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 2. 删除数据库二次确认弹窗 (安全拦截防护) -->
    <div
      v-if="dropDbModal.visible"
      class="db-modal-mask"
      @click.self="dropDbModal.visible = false"
    >
      <div class="db-modal-card alert-modal">
        <div class="modal-header danger-header">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="trash" :size="16" />
            <span>删除数据库确认 (DROP DATABASE)</span>
          </h4>
          <button class="modal-close" type="button" @click="dropDbModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="alert-box danger-box">
            <div class="alert-icon">
              <IconBase name="alert" :size="24" />
            </div>
            <div class="alert-content">
              <div class="alert-title">确定要彻底删除数据库「{{ dropDbModal.database }}」吗？</div>
              <div class="alert-desc">
                此操作将彻底销毁该数据库下的所有数据表、视图及全部业务数据，操作不可撤销！
              </div>
            </div>
          </div>
          <div class="form-row" style="margin-top: 12px;">
            <label>请输入数据库名称「<b>{{ dropDbModal.database }}</b>」以确认删除：</label>
            <input
              v-model="dropDbModal.inputName"
              type="text"
              class="db-input"
              :placeholder="dropDbModal.database"
              autofocus
              @keydown.enter="emit('submit-drop-database')"
            />
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="dropDbModal.visible = false">取消</button>
          <button
            class="tb-btn danger"
            type="button"
            :disabled="dropDbModal.loading || dropDbModal.inputName.trim() !== dropDbModal.database"
            @click="emit('submit-drop-database')"
          >
            {{ dropDbModal.loading ? '正在删除...' : '确定彻底删除' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
