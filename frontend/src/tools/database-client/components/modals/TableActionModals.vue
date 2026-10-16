<!-- 数据表与数据库操作确认弹窗集合：负责重命名表、复制表、清空表、删除表、删除记录、移除连接、新建库、删除库等安全确认弹窗 -->
<template>
  <div>
      <!-- 5. 重命名表弹窗 -->
      <div
        v-if="renameModal.visible"
        class="db-modal-mask"
        @click.self="renameModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>重命名表</h4>
            <button class="modal-close" @click="renameModal.visible = false">✕</button>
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
                @keydown.enter="submitRenameTable"
                autofocus
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="renameModal.visible = false">取消</button>
            <button class="tb-btn primary" :disabled="renameModal.loading" @click="submitRenameTable">
              {{ renameModal.loading ? '正在重命名...' : '确认修改' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 6. 复制表弹窗 -->
      <div
        v-if="copyModal.visible"
        class="db-modal-mask"
        @click.self="copyModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>复制数据表</h4>
            <button class="modal-close" @click="copyModal.visible = false">✕</button>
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
                @keydown.enter="submitCopyTable"
                autofocus
              />
            </div>
            <div class="form-row checkbox-row">
              <label class="checkbox-label">
                <input v-model="copyModal.withData" type="checkbox" />
                <span>同时复制表内所有数据 (包含行记录)</span>
              </label>
              <span class="sub-tip" v-if="!copyModal.withData">（仅复制表结构和索引定义）</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="copyModal.visible = false">取消</button>
            <button class="tb-btn primary" :disabled="copyModal.loading" @click="submitCopyTable">
              {{ copyModal.loading ? '正在复制...' : '开始复制' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 7. 清空表二次确认弹窗 (现代化高颜值警示弹窗) -->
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
            <button class="modal-close" @click="truncateModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box warning-box">
              <div class="alert-icon">
                <IconBase name="alert" :size="24" />
              </div>
              <div class="alert-content">
                <div class="alert-title">确定要清空表「{{ truncateModal.table }}」中的所有数据吗？</div>
                <div class="alert-desc">
                  此操作将立即永久抹除该表内的全部行记录，并重置自增主键计数；<b>表结构与索引定义将被保留</b>。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
              <IconBase name="alert" :size="13" />
              <span>注意：清空操作不可逆，请核对表名无误后再继续！</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="truncateModal.visible = false">取消</button>
            <button
              class="tb-btn warning-action-btn"
              :disabled="truncateModal.loading"
              @click="submitTruncateTable"
            >
              {{ truncateModal.loading ? '正在清空...' : '确认清空所有数据' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 8. 删除表二次确认弹窗 -->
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
            <button class="modal-close" @click="dropModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">
                <IconBase name="alert" :size="24" />
              </div>
              <div class="alert-content">
                <div class="alert-title">确定要彻底删除数据表「{{ dropModal.table }}」吗？</div>
                <div class="alert-desc">
                  该表的所有<b>数据记录、字段结构、索引定义及外键约束</b>将被彻底永久销毁！
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip critical" style="display: flex; align-items: center; gap: 6px;">
              <IconBase name="alert" :size="13" />
              <span>极高风险：删除表后无法恢复，已打开的关联标签页将同步关闭！</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="dropModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              :disabled="dropModal.loading"
              @click="submitDropTable"
            >
              {{ dropModal.loading ? '正在删除...' : '确认彻底删除表' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 9. 删除选中记录确认弹窗 (现代化专业样式) -->
      <div
        v-if="deleteRowModal.visible"
        class="db-modal-mask"
        @click.self="deleteRowModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header danger-header">
            <h4 style="display: inline-flex; align-items: center; gap: 6px;">
              <IconBase name="trash" :size="16" />
              <span>删除记录确认</span>
            </h4>
            <button class="modal-close" @click="deleteRowModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">
                <IconBase name="alert" :size="24" />
              </div>
              <div class="alert-content">
                <div class="alert-title">确定要删除选中的 {{ deleteRowModal.count }} 条记录吗？</div>
                <div class="alert-desc">
                  此操作将从数据表 <code>{{ deleteRowModal.tab?.table }}</code> 中物理删除选中的数据行，操作后不可恢复。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
              <IconBase name="alert" :size="13" />
              <span>注意：删除后对应记录将被永久清除，请确认无误后再执行。</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="deleteRowModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              :disabled="deleteRowModal.loading"
              @click="confirmDeleteRows"
            >
              {{ deleteRowModal.loading ? '正在删除...' : '确定删除' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 10. 移除连接二次确认弹窗 (现代化专业样式，替代系统原生 confirm) -->
      <div
        v-if="deleteConnModal.visible"
        class="db-modal-mask"
        @click.self="deleteConnModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header danger-header">
            <h4 style="display: inline-flex; align-items: center; gap: 6px;">
              <IconBase name="trash" :size="16" />
              <span>移除数据库连接确认</span>
            </h4>
            <button class="modal-close" @click="deleteConnModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box danger-box">
              <div class="alert-icon">
                <IconBase name="plug" :size="24" />
              </div>
              <div class="alert-content">
                <div class="alert-title">确定要移除连接「{{ deleteConnModal.conn?.name }}」吗？</div>
                <div class="alert-desc">
                  移除后将断开当前连接，并关闭与该连接关联的所有标签页；该连接配置将从本地书谱列表中清除。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
              <IconBase name="sparkle" :size="13" />
              <span>提示：此操作仅移除工具箱本地保存的连接配置，不会影响远程数据库本身及其实际数据。</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="deleteConnModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              @click="confirmDeleteConn"
            >
              确定移除
            </button>
          </div>
        </div>
      </div>

      <!-- 11. 放弃未保存修改确认弹窗 (现代化专业样式) -->
      <div
        v-if="discardChangesModal.visible"
        class="db-modal-mask"
        @click.self="discardChangesModal.visible = false"
      >
        <div class="db-modal-card alert-modal">
          <div class="modal-header warning-header">
            <h4 style="display: inline-flex; align-items: center; gap: 6px;">
              <IconBase name="alert" :size="16" />
              <span>放弃未保存变更确认</span>
            </h4>
            <button class="modal-close" @click="discardChangesModal.visible = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="alert-box warning-box">
              <div class="alert-icon">
                <IconBase name="edit" :size="24" />
              </div>
              <div class="alert-content">
                <div class="alert-title">确定要放弃所有未保存的修改吗？</div>
                <div class="alert-desc">
                  当前表有 <b>{{ discardChangesModal.count }}</b> 处待提交的单元格修改或草稿行，放弃后将重置回数据库原始数据。
                </div>
              </div>
            </div>
            <div class="danger-highlight-tip" style="display: flex; align-items: center; gap: 6px;">
              <IconBase name="alert" :size="13" />
              <span>注意：放弃后草稿数据将丢失，且无法撤销。</span>
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="discardChangesModal.visible = false">取消</button>
            <button
              class="tb-btn warning-action-btn"
              @click="confirmDiscardChanges"
            >
              确认放弃修改
            </button>
          </div>
        </div>
      </div>

      <!-- 12. 新建数据库弹窗 -->
      <div
        v-if="createDbModal.visible"
        class="db-modal-mask"
        @click.self="createDbModal.visible = false"
      >
        <div class="db-modal-card small">
          <div class="modal-header">
            <h4>新建数据库 (CREATE DATABASE)</h4>
            <button class="modal-close" @click="createDbModal.visible = false">✕</button>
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
                @keydown.enter="submitCreateDb"
                autofocus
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
            <button class="tb-btn" @click="createDbModal.visible = false">取消</button>
            <button class="tb-btn primary" :disabled="createDbModal.submitting" @click="submitCreateDb">
              {{ createDbModal.submitting ? '创建中...' : '确认创建' }}
            </button>
          </div>
        </div>
      </div>

      <!-- 13. 删除数据库二次确认弹窗 (安全拦截防护) -->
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
            <button class="modal-close" @click="dropDbModal.visible = false">✕</button>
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
                @keydown.enter="submitDropDatabase"
                autofocus
              />
            </div>
          </div>
          <div class="modal-footer">
            <button class="tb-btn" @click="dropDbModal.visible = false">取消</button>
            <button
              class="tb-btn danger"
              :disabled="dropDbModal.loading || dropDbModal.inputName.trim() !== dropDbModal.database"
              @click="submitDropDatabase"
            >
              {{ dropDbModal.loading ? '正在删除...' : '确定彻底删除' }}
            </button>
          </div>
        </div>
      </div>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  renameModal: { type: Object, required: true },
  copyModal: { type: Object, required: true },
  truncateModal: { type: Object, required: true },
  dropModal: { type: Object, required: true },
  deleteRowModal: { type: Object, required: true },
  deleteConnModal: { type: Object, required: true },
  discardChangesModal: { type: Object, required: true },
  createDbModal: { type: Object, required: true },
  dropDbModal: { type: Object, required: true },
  onCharsetChange: { type: Function, default: () => {} },
  submitRenameTable: { type: Function, default: () => {} },
  submitCopyTable: { type: Function, default: () => {} },
  submitTruncateTable: { type: Function, default: () => {} },
  submitDropTable: { type: Function, default: () => {} },
  confirmDeleteRows: { type: Function, default: () => {} },
  confirmDeleteConn: { type: Function, default: () => {} },
  confirmDiscardChanges: { type: Function, default: () => {} },
  submitCreateDb: { type: Function, default: () => {} },
  submitDropDatabase: { type: Function, default: () => {} },
})
</script>
