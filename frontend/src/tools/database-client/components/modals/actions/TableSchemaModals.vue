<!-- 数据表变更模态弹窗集合：负责重命名表、复制表、清空表(Truncate)与删除表(Drop)确认 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  renameModal: {
    type: Object,
    required: true,
  },
  copyModal: {
    type: Object,
    required: true,
  },
  truncateModal: {
    type: Object,
    required: true,
  },
  dropModal: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits([
  'submit-rename',
  'submit-copy',
  'submit-truncate',
  'submit-drop',
])
</script>

<template>
  <div class="table-schema-modals-wrap">
    <!-- 1. 重命名表弹窗 -->
    <div
      v-if="renameModal.visible"
      class="db-modal-mask"
      @click.self="renameModal.visible = false"
    >
      <div class="db-modal-card small">
        <div class="modal-header">
          <h4>重命名表</h4>
          <button class="modal-close" type="button" @click="renameModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <label>原表名</label>
            <input type="text" class="db-input" :value="renameModal.oldTable" disabled />
          </div>
          <div class="form-row">
            <label>新表名</label>
            <input
              v-model="renameModal.newTable"
              type="text"
              class="db-input"
              placeholder="输入新的表名"
              autofocus
              @keydown.enter="emit('submit-rename')"
            />
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="renameModal.visible = false">取消</button>
          <button
            class="tb-btn primary"
            type="button"
            :disabled="renameModal.loading"
            @click="emit('submit-rename')"
          >
            {{ renameModal.loading ? '正在重命名...' : '确认修改' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 2. 复制表弹窗 -->
    <div
      v-if="copyModal.visible"
      class="db-modal-mask"
      @click.self="copyModal.visible = false"
    >
      <div class="db-modal-card small">
        <div class="modal-header">
          <h4>复制数据表</h4>
          <button class="modal-close" type="button" @click="copyModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <label>源表名</label>
            <input type="text" class="db-input" :value="copyModal.sourceTable" disabled />
          </div>
          <div class="form-row">
            <label>目标新表名</label>
            <input
              v-model="copyModal.targetTable"
              type="text"
              class="db-input"
              placeholder="输入目标表名"
              autofocus
              @keydown.enter="emit('submit-copy')"
            />
          </div>
          <div class="form-row checkbox-row">
            <label class="checkbox-label">
              <input v-model="copyModal.withData" type="checkbox" />
              <span>同时复制表内所有数据 (包含行记录)</span>
            </label>
            <span v-if="!copyModal.withData" class="sub-tip">（仅复制表结构和索引定义）</span>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="copyModal.visible = false">取消</button>
          <button
            class="tb-btn primary"
            type="button"
            :disabled="copyModal.loading"
            @click="emit('submit-copy')"
          >
            {{ copyModal.loading ? '正在复制...' : '开始复制' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 3. 清空表二次确认弹窗 -->
    <div
      v-if="truncateModal.visible"
      class="db-modal-mask"
      @click.self="truncateModal.visible = false"
    >
      <div class="db-modal-card alert-modal">
        <div class="modal-header warning-header">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="trash" :size="16" />
            <span>清空表数据确认</span>
          </h4>
          <button class="modal-close" type="button" @click="truncateModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="alert-box warning-box">
            <div class="alert-title">警告：即将执行 TRUNCATE TABLE 彻底清空数据！</div>
            <div class="alert-desc">
              该操作将立即物理抹除数据表 <code>{{ truncateModal.table }}</code> 中的全部数据行，并重置自增主键 (AUTO_INCREMENT)。<strong>此操作不可撤销，不可回滚！</strong>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="truncateModal.visible = false">取消</button>
          <button
            class="tb-btn danger"
            type="button"
            :disabled="truncateModal.loading"
            @click="emit('submit-truncate')"
          >
            {{ truncateModal.loading ? '正在清空...' : '确认清空全部数据' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 4. 删除表二次确认弹窗 -->
    <div
      v-if="dropModal.visible"
      class="db-modal-mask"
      @click.self="dropModal.visible = false"
    >
      <div class="db-modal-card alert-modal">
        <div class="modal-header danger-header">
          <h4 style="display: inline-flex; align-items: center; gap: 6px;">
            <IconBase name="trash" :size="16" />
            <span>删除数据表确认</span>
          </h4>
          <button class="modal-close" type="button" @click="dropModal.visible = false">
            <IconBase name="close" :size="13" />
          </button>
        </div>
        <div class="modal-body">
          <div class="alert-box danger-box">
            <div class="alert-title">极高危操作：即将执行 DROP TABLE 删除整张表！</div>
            <div class="alert-desc">
              数据表 <code>{{ dropModal.table }}</code> 及其包含的结构定义、全部行记录和索引都将被彻底销毁。<strong>该操作无法恢复，请谨慎确认！</strong>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="tb-btn" type="button" @click="dropModal.visible = false">取消</button>
          <button
            class="tb-btn danger"
            type="button"
            :disabled="dropModal.loading"
            @click="emit('submit-drop')"
          >
            {{ dropModal.loading ? '正在删除...' : '彻底删除数据表' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
