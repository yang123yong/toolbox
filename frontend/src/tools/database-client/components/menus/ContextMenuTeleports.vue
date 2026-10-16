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
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </span>
            <span class="menu-text">复制表名</span>
          </button>
          <button
            v-if="contextMenu.conn?.type === 'mysql'"
            class="context-menu-item"
            title="可视化设计表字段、类型与索引"
            @click="openDesignTabFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"></path>
              </svg>
            </span>
            <span class="menu-text">设计表结构</span>
          </button>
          <button class="context-menu-item" @click="openRenameModalFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
                <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path>
              </svg>
            </span>
            <span class="menu-text">重命名表</span>
          </button>
          <button class="context-menu-item" @click="openCopyModalFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="8" y="8" width="12" height="12" rx="2"></rect>
                <path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"></path>
              </svg>
            </span>
            <span class="menu-text">复制表</span>
          </button>
          <button class="context-menu-item" title="导出表结构与数据为 .sql 脚本文件" @click="openExportSqlModalFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
                <polyline points="7 10 12 15 17 10"></polyline>
                <line x1="12" y1="15" x2="12" y2="3"></line>
              </svg>
            </span>
            <span class="menu-text">导出为 .sql 文件...</span>
          </button>
          <div class="menu-divider"></div>
          <button class="context-menu-item warning" @click="openTruncateModalFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <polyline points="3 6 5 6 21 6"></polyline>
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                <line x1="10" y1="11" x2="10" y2="17"></line>
                <line x1="14" y1="11" x2="14" y2="17"></line>
              </svg>
            </span>
            <span class="menu-text">清空表 (Truncate)</span>
          </button>
          <button class="context-menu-item danger" @click="openDropModalFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M3 6h18"></path>
                <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"></path>
                <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"></path>
              </svg>
            </span>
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
            <span class="menu-header-badge">数据行</span>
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
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <circle cx="11" cy="11" r="8"></circle>
                <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
              </svg>
            </span>
            <span class="menu-text">查看/编辑详情 (JSON/文本)</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="将当前单元格设为 NULL"
            @click="setCellNullFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <circle cx="12" cy="12" r="9"></circle>
                <line x1="5.5" y1="5.5" x2="18.5" y2="18.5"></line>
              </svg>
            </span>
            <span class="menu-text">设为 NULL</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            title="将当前单元格设为空文本字符串"
            @click="setCellEmptyStrFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M4 7V4h16v3"></path>
                <path d="M9 20h6"></path>
                <path d="M12 4v16"></path>
              </svg>
            </span>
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
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </span>
            <span class="menu-text">复制单元格值</span>
            <span class="menu-shortcut-hint">值</span>
          </button>
          <button
            v-if="rowContextMenu.col"
            class="context-menu-item"
            :title="`复制字段名「${rowContextMenu.col}」到剪贴板`"
            @click="copyRowColumnName"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"></path>
                <line x1="7" y1="7" x2="7.01" y2="7"></line>
              </svg>
            </span>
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
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4"></path>
              </svg>
            </span>
            <span class="menu-text">复制 INSERT (含主键)</span>
          </button>
          <button
            class="context-menu-item"
            title="复制此行 INSERT 语句 (自动排除主键列，便于自增插入)"
            @click="copySingleRowInsert(false)"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"></polygon>
              </svg>
            </span>
            <span class="menu-text">复制 INSERT (不含主键)</span>
          </button>
          <button
            class="context-menu-item"
            title="基于此行主键条件生成对应的 UPDATE 语句"
            @click="copyRowUpdate"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path>
                <polyline points="14 2 14 8 20 8"></polyline>
                <line x1="16" y1="13" x2="8" y2="13"></line>
                <line x1="16" y1="17" x2="8" y2="17"></line>
              </svg>
            </span>
            <span class="menu-text">复制 UPDATE 语句</span>
          </button>

          <!-- 行级删除操作 -->
          <div class="menu-divider"></div>
          <button
            class="context-menu-item danger"
            title="打开删除二次确认弹窗，安全删除此行记录"
            @click="deleteRowFromContextMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M3 6h18"></path>
                <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"></path>
                <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"></path>
              </svg>
            </span>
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
                <span class="drawer-title" style="display: inline-flex; align-items: center; gap: 6px;">
                  <IconBase name="history" :size="16" />
                  <span>SQL 执行历史</span>
                </span>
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
                    <IconBase name="edit" :size="12" />
                    <span>填入编辑器</span>
                  </button>
                  <button class="action-btn" title="将此 SQL 追加到当前编辑器末尾" @click="applySqlHistory(h.sql, 'append'); showSqlHistoryDrawer = false">
                    <IconBase name="plus" :size="12" />
                    <span>追加</span>
                  </button>
                  <button class="action-btn" title="复制 SQL 到剪贴板" @click="copy(h.sql); showToast('已复制 SQL 到剪贴板', 'success')">
                    <IconBase name="copy" :size="12" />
                    <span>复制</span>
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
            <span class="menu-table-icon">
              <svg class="db-svg-icon mini" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
              </svg>
            </span>
            <span class="menu-table-name" :title="dbContextMenu.database">{{ dbContextMenu.database }}</span>
          </div>
          <div class="menu-divider"></div>
          <button class="context-menu-item" title="复制库名到剪贴板" @click="copyDatabaseNameFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            </span>
            <span class="menu-text">复制库名</span>
          </button>
          <button class="context-menu-item" title="刷新数据库下的表列表" @click="refreshDatabaseFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M23 4v6h-6"></path>
                <path d="M1 20v-6h6"></path>
                <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
              </svg>
            </span>
            <span class="menu-text">刷新数据库</span>
          </button>
          <button class="context-menu-item" title="在此库下新建 SQL 查询" @click="closeDbContextMenu(); openSqlConsoleTab(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"></polygon>
              </svg>
            </span>
            <span class="menu-text">新建 SQL 查询</span>
          </button>
          <button class="context-menu-item" title="运行本地 .sql 脚本文件" @click="closeDbContextMenu(); openExecSqlScriptModal(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"></path>
              </svg>
            </span>
            <span class="menu-text">运行 SQL 脚本...</span>
          </button>
          <button class="context-menu-item" title="导出数据库 SQL 脚本（可自定义选表、结构或数据按需导出）" @click="closeDbContextMenu(); openExportDatabaseSqlModal(dbContextMenu.conn, dbContextMenu.database)">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
                <polyline points="7 10 12 15 17 10"></polyline>
                <line x1="12" y1="15" x2="12" y2="3"></line>
              </svg>
            </span>
            <span class="menu-text">导出数据库 (SQL 转储)...</span>
          </button>
          <button
            v-if="dbContextMenu.conn?.type === 'mysql'"
            class="context-menu-item"
            title="在此库下设计新建数据表"
            @click="closeDbContextMenu(); openNewTableDesignTab(dbContextMenu.conn, dbContextMenu.database)"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <line x1="12" y1="5" x2="12" y2="19"></line>
                <line x1="5" y1="12" x2="19" y2="12"></line>
              </svg>
            </span>
            <span class="menu-text">新建数据表</span>
          </button>
          <div class="menu-divider"></div>
          <button class="context-menu-item danger" title="彻底删除此数据库 (不可恢复)" @click="openDropDbModalFromMenu">
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M3 6h18"></path>
                <path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"></path>
                <path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"></path>
              </svg>
            </span>
            <span class="menu-text">删除数据库 (Drop)</span>
          </button>
        </div>
      </Teleport>

      <!-- 4.4 标签页 (Tab) 右键快捷操作菜单浮层 -->
      <Teleport to="body">
        <div
          v-if="tabContextMenu?.visible"
          class="db-context-menu tab-context-menu"
          :style="{ left: tabContextMenu.x + 'px', top: tabContextMenu.y + 'px' }"
          @click.stop
          @pointerdown.stop
          @contextmenu.stop.prevent
        >
          <div class="menu-header">
            <span class="menu-header-badge">标签页</span>
            <span class="menu-table-name" :title="tabContextMenu.tab?.title">
              {{ tabContextMenu.tab?.title }}
            </span>
          </div>
          <div class="menu-divider"></div>
          <button
            class="context-menu-item"
            title="关闭当前标签页"
            @click="closeCurrentTabFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </span>
            <span class="menu-text">关闭标签页</span>
            <span class="menu-shortcut-hint">Ctrl+W</span>
          </button>
          <button
            class="context-menu-item"
            title="仅保留当前标签页，关闭其他所有标签"
            @click="closeOtherTabsFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <rect x="2" y="4" width="20" height="16" rx="2"></rect>
                <path d="M10 4v16"></path>
              </svg>
            </span>
            <span class="menu-text">关闭其他标签页</span>
          </button>
          <button
            class="context-menu-item"
            title="关闭当前标签右侧的所有标签页"
            @click="closeTabsToRightFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <polyline points="13 17 18 12 13 7"></polyline>
                <polyline points="6 17 11 12 6 7"></polyline>
              </svg>
            </span>
            <span class="menu-text">关闭右侧标签页</span>
          </button>
          <div class="menu-divider"></div>
          <button
            class="context-menu-item danger"
            title="关闭当前工作区全部打开的标签页"
            @click="closeAllTabsFromMenu"
          >
            <span class="menu-icon">
              <svg class="menu-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <circle cx="12" cy="12" r="10"></circle>
                <line x1="15" y1="9" x2="9" y2="15"></line>
                <line x1="9" y1="9" x2="15" y2="15"></line>
              </svg>
            </span>
            <span class="menu-text">关闭全部标签页</span>
          </button>
        </div>
      </Teleport>
  </div>
</template>

<script setup>
import IconBase from '@/components/IconBase.vue'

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

  // 标签页右键菜单
  tabContextMenu: { type: Object, default: () => ({ visible: false, x: 0, y: 0, tab: null }) },
  closeCurrentTabFromMenu: { type: Function, default: () => {} },
  closeOtherTabsFromMenu: { type: Function, default: () => {} },
  closeTabsToRightFromMenu: { type: Function, default: () => {} },
  closeAllTabsFromMenu: { type: Function, default: () => {} },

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
