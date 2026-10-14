<!-- 右键快捷菜单与抽屉浮层组件：挂载到 body 的表右键、数据行右键、数据库节点右键菜单以及 SQL 执行历史记录抽屉 -->
<template>
  <div>
      <!-- 4. 表右键快捷操作菜单浮层 (通过 Teleport 挂载到 body，彻底摆脱父级层叠与 overflow 裁切) -->
      <Teleport to="body">
        <div
          v-if="contextMenu.visible"
          class="db-context-menu"
          :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-table-icon">
              <svg class="table-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="3" y="4" width="18" height="16" rx="2"></rect>
                <line x1="3" y1="9" x2="21" y2="9"></line>
                <line x1="9" y1="9" x2="9" y2="20"></line>
              </svg>
            </span>
            <span class="menu-table-name" :title="contextMenu.table">{{ contextMenu.table }}</span>
          </div>
          <div class="menu-divider"></div>
          <button class="context-menu-item" title="复制表名到剪贴板" @click="copyTableNameFromMenu">
            <span class="menu-icon">📋</span>
            <span class="menu-text">复制表名</span>
          </button>
          <button
            v-if="contextMenu.conn?.type === 'mysql'"
            class="context-menu-item"
            title="可视化设计表字段、类型与索引"
            @click="openDesignTabFromMenu"
          >
            <span class="menu-icon">🛠️</span>
            <span class="menu-text">设计表结构</span>
          </button>
          <button class="context-menu-item" @click="openRenameModalFromMenu">
            <span class="menu-icon">✏️</span>
            <span class="menu-text">重命名表</span>
          </button>
          <button class="context-menu-item" @click="openCopyModalFromMenu">
            <span class="menu-icon">📑</span>
            <span class="menu-text">复制表</span>
          </button>
          <button class="context-menu-item" title="导出表结构与数据为 .sql 脚本文件" @click="openExportSqlModalFromMenu">
            <span class="menu-icon">💾</span>
            <span class="menu-text">导出为 .sql 文件...</span>
          </button>
          <div class="menu-divider"></div>
          <button class="context-menu-item warning" @click="openTruncateModalFromMenu">
            <span class="menu-icon">🧹</span>
            <span class="menu-text">清空表 (Truncate)</span>
          </button>
          <button class="context-menu-item danger" @click="openDropModalFromMenu">
            <span class="menu-icon">🗑️</span>
            <span class="menu-text">删除表 (Drop)</span>
          </button>
        </div>
      </Teleport>

      <!-- 4.1 数据行右键快捷操作菜单浮层 -->
      <Teleport to="body">
        <div
          v-if="rowContextMenu.visible"
          class="db-context-menu db-row-context-menu"
          :style="{ left: rowContextMenu.x + 'px', top: rowContextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-table-icon">📄</span>
            <span class="menu-table-name" :title="`第 ${rowContextMenu.rowIdx + 1} 行 (${rowContextMenu.tab?.table || ''})`">
              第 {{ rowContextMenu.rowIdx + 1 }} 行<template v-if="rowContextMenu.col"> · {{ rowContextMenu.col }}</template>
            </span>
          </div>
          <div class="menu-divider"></div>

          <!-- 查看/编辑详情与值操作 -->
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="大窗口查看/编辑多行文本或格式化 JSON"
            @click="openCellDetailFromMenu"
          >
            <span class="menu-icon">🔍</span>
            <span class="menu-text">查看/编辑详情 (JSON/文本)</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="将当前单元格设为 NULL"
            @click="setCellNullFromMenu"
          >
            <span class="menu-icon">∅</span>
            <span class="menu-text">设为 NULL</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="将当前单元格设为空文本字符串"
            @click="setCellEmptyStrFromMenu"
          >
            <span class="menu-icon">＂＂</span>
            <span class="menu-text">设为空文本 ("")</span>
          </button>
          <div v-if="rowContextMenu.col" class="menu-divider"></div>

          <!-- 复制单元格值 & 复制字段名 -->
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="复制当前单元格的具体数据值到剪贴板"
            @click="copyRowCellValue"
          >
            <span class="menu-icon">📋</span>
            <span class="menu-text">复制单元格值</span>
            <span class="menu-shortcut-hint">值</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            :title="`复制字段名「${rowContextMenu.col}」到剪贴板`"
            @click="copyRowColumnName"
          >
            <span class="menu-icon">🏷️</span>
            <span class="menu-text">复制字段名</span>
            <span class="menu-shortcut-hint">{{ rowContextMenu.col }}</span>
          </button>
          <div v-if="rowContextMenu.col" class="menu-divider"></div>

          <!-- 复制 INSERT 与 UPDATE 语句 -->
          <button
            class="context-menu-item"
            title="复制此行完整的 INSERT 语句 (保留主键与全字段)"
            @click="copySingleRowInsert(true)"
          >
            <span class="menu-icon">🔑</span>
            <span class="menu-text">复制 INSERT (含主键)</span>
          </button>
          <button
            class="context-menu-item"
            title="复制此行 INSERT 语句 (自动排除主键列，便于自增插入)"
            @click="copySingleRowInsert(false)"
          >
            <span class="menu-icon">⚡</span>
            <span class="menu-text">复制 INSERT (不含主键)</span>
          </button>
          <button
            class="context-menu-item"
            title="基于此行主键条件生成对应的 UPDATE 语句"
            @click="copyRowUpdate"
          >
            <span class="menu-icon">📝</span>
            <span class="menu-text">复制 UPDATE 语句</span>
          </button>

          <!-- 行级删除操作 -->
          <div class="menu-divider"></div>
          <button
            class="context-menu-item danger"
            title="打开删除二次确认弹窗，安全删除此行记录"
            @click="deleteRowFromContextMenu"
          >
            <span class="menu-icon">🗑️</span>
            <span class="menu-text">删除此行记录</span>
          </button>
        </div>
      </Teleport>

      <!-- 4.2 SQL 执行历史记录抽屉面板 (通过 Teleport 挂载到 body) -->
      <Teleport to="body">
        <div
          v-if="showSqlHistoryDrawer"
          class="sql-history-drawer-mask"
          @click.self="showSqlHistoryDrawer = false"
        >
          <div class="sql-history-drawer">
            <div class="drawer-header">
              <div class="header-left">
                <span class="drawer-title">📜 SQL 执行历史</span>
                <span class="drawer-subtitle">保留最近 {{ globalSqlHistory.length }} 条记录</span>
              </div>
              <div class="header-right">
                <button
                  class="drawer-clear-btn"
                  :disabled="!globalSqlHistory.length"
                  title="清空历史记录"
                  @click="clearSqlHistory"
                >
                  清空历史
                </button>
                <button class="drawer-close-btn" @click="showSqlHistoryDrawer = false">✕</button>
              </div>
            </div>

            <div class="drawer-search">
              <input
                :value="sqlHistoryKeyword" @input="$emit('update:sqlHistoryKeyword', $event.target.value)"
                type="text"
                class="history-search-input"
                placeholder="搜索历史 SQL / 数据库名 / 连接名..."
              />
            </div>

            <div class="drawer-list">
              <div v-if="!filteredSqlHistory.length" class="history-empty">
                暂无匹配的 SQL 执行历史
              </div>
              <div
                v-for="(h, hIdx) in filteredSqlHistory"
                :key="h.id || hIdx"
                class="history-item"
                :class="{ 'is-err': !h.success }"
              >
                <div class="item-meta">
                  <span class="status-indicator" :class="h.success ? 'ok' : 'err'">
                    {{ h.success ? '● 成功' : '● 失败' }}
                  </span>
                  <span class="meta-conn">{{ h.connName }}{{ h.database ? ` / ${h.database}` : '' }}</span>
                  <span class="meta-time">{{ h.time }}</span>
                  <span class="meta-ms">{{ h.executionMs }}ms</span>
                  <span v-if="h.isSelection" class="selection-tag">选中片段</span>
                </div>
                <pre class="item-sql"><code>{{ h.sql }}</code></pre>
                <div class="item-actions">
                  <button class="action-btn" title="将此 SQL 替换当前编辑器内容" @click="applySqlHistory(h.sql, 'replace'); showSqlHistoryDrawer = false">
                    ✏️ 填入编辑器
                  </button>
                  <button class="action-btn" title="将此 SQL 追加到当前编辑器末尾" @click="applySqlHistory(h.sql, 'append'); showSqlHistoryDrawer = false">
                    ➕ 追加
                  </button>
                  <button class="action-btn" title="复制 SQL 到剪贴板" @click="copy(h.sql); showToast('已复制 SQL 到剪贴板', 'success')">
                    📋 复制
                  </button>
                  <button class="action-btn del-btn ml-auto" title="删除此条记录" @click="removeSqlHistoryItem(hIdx)">
                    ✕
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Teleport>

      <Teleport to="body">
        <div
          v-if="dbContextMenu.visible"
          class="db-context-menu db-node-context-menu"
          :style="{ left: dbContextMenu.x + 'px', top: dbContextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-table-icon">🗄️</span>
            <span class="menu-table-name" :title="dbContextMenu.database">{{ dbContextMenu.database }}</span>
          </div>
          <div class="menu-divider"></div>
          <button class="context-menu-item" title="复制库名到剪贴板" @click="copyDatabaseNameFromMenu">
            <span class="menu-icon">📋</span>
            <span class="menu-text">复制库名</span>
          </button>
          <button class="context-menu-item" title="刷新数据库下的表列表" @click="refreshDatabaseFromMenu">
            <span class="menu-icon">🔄</span>
            <span class="menu-text">刷新数据库</span>
          </button>
          <button class="context-menu-item" title="在此库下新建 SQL 查询" @click="closeDbContextMenu(); openSqlConsoleTab(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">⚡</span>
            <span class="menu-text">新建 SQL 查询</span>
          </button>
          <button class="context-menu-item" title="运行本地 .sql 脚本文件" @click="closeDbContextMenu(); openExecSqlScriptModal(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">📁</span>
            <span class="menu-text">运行 SQL 脚本...</span>
          </button>
          <button class="context-menu-item" title="导出数据库 SQL 脚本（可自定义选表、结构或数据按需导出）" @click="closeDbContextMenu(); openExportDatabaseSqlModal(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">💾</span>
            <span class="menu-text">导出数据库 (SQL 转储)...</span>
          </button>
          <button
            v-if="dbContextMenu.conn?.type === 'mysql'"
            class="context-menu-item"
            title="在此库下设计新建数据表"
            @click="closeDbContextMenu(); openNewTableDesignTab(dbContextMenu.conn, dbContextMenu.database)"
          >
            <span class="menu-icon">➕</span>
            <span class="menu-text">新建数据表</span>
          </button>
          <div class="menu-divider"></div>
          <button class="context-menu-item danger" title="彻底删除此数据库 (不可恢复)" @click="openDropDbModalFromMenu">
            <span class="menu-icon">🗑️</span>
            <span class="menu-text">删除数据库 (Drop)</span>
          </button>
        </div>
      </Teleport>
  </div>
</template>

<script setup>
defineProps({
  contextMenu: { type: Object, required: true },
  rowContextMenu: { type: Object, required: true },
  dbContextMenu: { type: Object, required: true },
  showSqlHistoryDrawer: { type: Boolean, default: false },
  globalSqlHistory: { type: Array, default: () => [] },
  sqlHistoryKeyword: { type: String, default: '' },
  filteredSqlHistory: { type: Array, default: () => [] },

  // 表右键事件
  copyTableNameFromMenu: { type: Function, default: () => {} },
  openDesignTabFromMenu: { type: Function, default: () => {} },
  openRenameModalFromMenu: { type: Function, default: () => {} },
  openCopyModalFromMenu: { type: Function, default: () => {} },
  openExportSqlModalFromMenu: { type: Function, default: () => {} },
  openTruncateModalFromMenu: { type: Function, default: () => {} },
  openDropModalFromMenu: { type: Function, default: () => {} },

  // 行右键事件
  openCellDetailFromMenu: { type: Function, default: () => {} },
  setCellNullFromMenu: { type: Function, default: () => {} },
  setCellEmptyStrFromMenu: { type: Function, default: () => {} },
  copyRowCellValue: { type: Function, default: () => {} },
  copyRowColumnName: { type: Function, default: () => {} },
  copySingleRowInsert: { type: Function, default: () => {} },
  copyRowUpdate: { type: Function, default: () => {} },
  deleteRowFromContextMenu: { type: Function, default: () => {} },

  // SQL历史记录事件
  clearSqlHistory: { type: Function, default: () => {} },
  applySqlHistory: { type: Function, default: () => {} },
  removeSqlHistoryItem: { type: Function, default: () => {} },
  copy: { type: Function, default: () => {} },
  showToast: { type: Function, default: () => {} },

  // 库右键事件
  copyDatabaseNameFromMenu: { type: Function, default: () => {} },
  refreshDatabaseFromMenu: { type: Function, default: () => {} },
  closeDbContextMenu: { type: Function, default: () => {} },
  openSqlConsoleTab: { type: Function, default: () => {} },
  openExecSqlScriptModal: { type: Function, default: () => {} },
  openExportDatabaseSqlModal: { type: Function, default: () => {} },
  openNewTableDesignTab: { type: Function, default: () => {} },
  openDropDbModalFromMenu: { type: Function, default: () => {} },
})

defineEmits(['update:showSqlHistoryDrawer', 'update:sqlHistoryKeyword'])
</script>
