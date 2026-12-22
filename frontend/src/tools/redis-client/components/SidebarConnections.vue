<!-- Redis 客户端左侧边栏组件：多连接列表、DB 切换、键浏览器 (树状与平铺) 与常用运维入口 -->
<template>
  <aside class="ardm-sidebar">
    <!-- 顶部操作条 (New Connection + 慢日志 + 客户端监控) -->
    <div class="sidebar-top-bar">
      <button
        class="btn-new-conn"
        @click="openCreateConnModal"
      >
        <span class="icon-circle-minus">
          <svg class="top-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <line x1="12" y1="5" x2="12" y2="19"></line>
            <line x1="5" y1="12" x2="19" y2="12"></line>
          </svg>
        </span>
        <span>新建连接</span>
      </button>
      <button
        class="btn-icon-square"
        :title="isConnected ? '慢查询日志 (Slowlog)' : '慢查询日志 (连接实例后可用)'"
        :disabled="!isConnected"
        @click="openSlowlogModal"
      >
        <svg class="square-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="3"></circle>
          <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
        </svg>
      </button>
      <button
        class="btn-icon-square"
        :title="isConnected ? '活跃客户端监控 (Client List)' : '活跃客户端监控 (连接实例后可用)'"
        :disabled="!isConnected"
        @click="openClientListModal"
      >
        <svg class="square-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="12" cy="12" r="10"></circle>
          <polyline points="12 6 12 12 16 14"></polyline>
        </svg>
      </button>
    </div>

    <!-- 连接搜索过滤框 -->
    <div class="conn-search-bar">
      <input
        :value="connectionFilter"
        placeholder="搜索连接配置..."
        class="input-search-conn font-mono"
        @input="$emit('update:connectionFilter', $event.target.value)"
      />
      <span class="search-glass-ico">
        <svg class="search-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="11" cy="11" r="8"></circle>
          <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
        </svg>
      </span>
    </div>

    <!-- 多个连接并存的滚动树列表 -->
    <div class="connections-tree-scroll">
      <div
        v-for="c in filteredConnections"
        :key="c.id"
        :class="['connection-node-box', { 
          'is-expanded': expandedConns.has(c.id) && activeConnId === c.id && isConnected,
          'is-active': activeConnId === c.id
        }]"
      >
        <!-- 连接节点条目头 -->
        <div
          :class="['connection-item-header', { 
            active: activeConnId === c.id && isConnected,
            connecting: connectingConnId === c.id,
            failed: failedConnId === c.id && !isConnected,
          }]"
          @click="toggleConnectionNode(c)"
        >
          <span class="conn-tree-arrow">
            <span v-if="connectingConnId === c.id" class="inline-spinner"></span>
            <span v-else>{{ (expandedConns.has(c.id) && activeConnId === c.id && isConnected) ? '▾' : '▸' }}</span>
          </span>
          <span :class="['conn-status-dot', { 
            online: activeConnId === c.id && isConnected,
            connecting: connectingConnId === c.id,
            failed: failedConnId === c.id && !isConnected,
          }]"></span>
          <span class="conn-title-text font-mono" :title="c.name || `${c.host}@${c.port}`">
            {{ c.name || `${c.host}@${c.port}` }}
          </span>
          <span v-if="connectingConnId === c.id" class="badge-conn-state connecting">连接中…</span>
          <span v-else-if="failedConnId === c.id && !isConnected" class="badge-conn-state failed" title="最近连接失败，点击重试">失败</span>

          <!-- 连接项右侧快捷操作图标 -->
          <div class="conn-actions-wrap" @click.stop>
            <span class="act-link green" title="服务器信息 (Home)" @click="switchAndOpenInfo(c)">
              <svg class="act-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"></path>
                <polyline points="9 22 9 12 15 12 15 22"></polyline>
              </svg>
            </span>
            <span class="act-link" title="控制台 (CLI)" @click="switchAndOpenCli(c)">
              <svg class="act-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="4 17 10 11 4 5"></polyline>
                <line x1="12" y1="19" x2="20" y2="19"></line>
              </svg>
            </span>
            <span :class="['act-link', { spinning: connectingConnId === c.id }]" title="重新连接 / 刷新" @click="switchAndRefresh(c)">
              <svg class="act-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M23 4v6h-6"></path>
                <path d="M1 20v-6h6"></path>
                <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"></path>
              </svg>
            </span>
            <span class="act-link" title="清空数据库 (Flush DB)" @click="connectProfile(c); $emit('open-flush-modal')">
              <svg class="act-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <polygon points="12 2 2 7 12 12 22 7 12 2"></polygon>
                <polyline points="2 17 12 22 22 17"></polyline>
                <polyline points="2 12 12 17 22 12"></polyline>
              </svg>
            </span>
            <span class="act-link" title="编辑配置" @click="editConn(c)">
              <svg class="act-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"></path>
                <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"></path>
              </svg>
            </span>
            <span class="act-link danger" title="删除连接" @click="deleteConnectionProfile(c.id)">
              <svg class="act-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </span>
          </div>
        </div>

        <!-- 当前展开且处于激活连接的 DB 与 Key 浏览面板 -->
        <div
          v-if="expandedConns.has(c.id) && activeConnId === c.id && isConnected"
          class="active-conn-expanded-panel"
        >
          <!-- DB 切换与 New Key 行 -->
          <div class="db-control-bar">
            <select
              :value="currentDB"
              class="db-select font-mono"
              @change="selectDatabase(Number($event.target.value))"
            >
              <option v-for="d in 16" :key="d-1" :value="d-1">
                DB{{ d-1 }} ({{ dbList[d-1]?.keys || 0 }})
              </option>
            </select>
            <button class="btn-new-key" @click="$emit('open-new-key-modal')">
              + New Key
            </button>
          </div>

          <!-- 搜索输入框行 (Enter To Search) -->
          <div class="sidebar-search-row">
            <input
              :value="keyFilter"
              placeholder="回车快速检索..."
              class="input-search-key font-mono"
              @input="$emit('update:keyFilter', $event.target.value)"
              @keydown.enter="refreshKeys(true)"
            />
            <div class="search-addons">
              <span v-if="keyFilter" class="addon-ico clear-ico" title="清空搜索" @click="$emit('update:keyFilter', '')">
                <svg class="addon-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <line x1="18" y1="6" x2="6" y2="18"></line>
                  <line x1="6" y1="6" x2="18" y2="18"></line>
                </svg>
              </span>
              <span class="addon-ico" title="SCAN 设置" @click="$emit('open-scan-config-modal')">
                <svg class="addon-svg-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <circle cx="12" cy="12" r="3"></circle>
                  <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
                </svg>
              </span>
              <label class="tree-checkbox-wrap" title="切换树状模式/平铺模式">
                <input
                  :checked="isTreeView"
                  type="checkbox"
                  class="tree-chk"
                  @change="$emit('update:isTreeView', $event.target.checked)"
                />
              </label>
            </div>
          </div>

          <!-- Key 列表视图区 -->
          <div class="keys-list-viewport">
            <!-- 无数据状态 -->
            <div v-if="filteredKeyList.length === 0" class="no-data-placeholder">
              <span class="no-data-text">暂无 Key 数据</span>
            </div>

            <!-- 树形模式 (递归多层级渲染，100% 对齐 ARDM 原版) -->
            <div v-else-if="isTreeView" class="keys-tree-view">
              <KeyTreeNode
                v-for="folderNode in keyTree.children"
                :key="folderNode.path"
                :node="folderNode"
                :depth="0"
                :expanded-nodes="expandedNodes"
                :active-key-name="activeKeyName"
                @toggle-node="toggleTreeNode"
                @select-key="selectKey"
              />
              <!-- 根级别 keys (无冒号独立 Key) -->
              <div
                v-for="k in keyTree.keys"
                :key="k.key"
                :class="['tree-root-key-leaf-row', { active: activeKeyName === k.key }]"
                @click="selectKey(k.key)"
              >
                <span class="tree-key-text font-mono" :title="k.key">{{ k.key }}</span>
              </div>
            </div>

            <!-- 平铺模式 -->
            <div v-else class="keys-flat-view">
              <div
                v-for="k in visibleKeyList"
                :key="k.key"
                :class="['key-list-item', { active: activeKeyName === k.key }]"
                @click="selectKey(k.key)"
              >
                <span :class="['type-pill', k.type]">{{ k.type.toUpperCase() }}</span>
                <span class="key-name font-mono" :title="k.key">{{ k.key }}</span>
              </div>
            </div>

            <!-- 分批渲染：剩余 Key 按需显示，避免一次性渲染数万条 DOM -->
            <div v-if="hasMoreVisible" class="keys-visible-more">
              <button type="button" class="btn-show-more-keys" @click="showMoreVisible">
                显示更多（已显示 {{ visibleKeyList.length }} / {{ filteredKeyList.length }}）
              </button>
            </div>
          </div>

          <!-- 左侧底部操作栏 (load more / load all) -->
          <div class="sidebar-bottom-bar">
            <button
              class="btn-load-more"
              :disabled="!hasMoreKeys || isLoadingKeys"
              @click="loadMoreKeys"
            >
              <span class="btn-spin-ico">
                <svg class="bottom-spin-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="23 4 23 10 17 10"></polyline>
                  <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                </svg>
              </span>
              <span>加载更多</span>
            </button>
            <button
              class="btn-load-all"
              :disabled="isLoadingKeys"
              @click="loadAllKeys"
            >
              全部加载
            </button>
          </div>
        </div>
      </div>
    </div>
  </aside>
</template>

<script setup>
import KeyTreeNode from '../KeyTreeNode.vue'

defineProps({
  filteredConnections: { type: Array, required: true },
  expandedConns: { type: Object, required: true },
  activeConnId: { type: String, default: '' },
  isConnected: { type: Boolean, default: false },
  connectingConnId: { type: String, default: '' },
  failedConnId: { type: String, default: '' },
  connectionFilter: { type: String, default: '' },
  currentDB: { type: Number, default: 0 },
  dbList: { type: Array, default: () => [] },
  keyFilter: { type: String, default: '' },
  isTreeView: { type: Boolean, default: true },
  filteredKeyList: { type: Array, default: () => [] },
  visibleKeyList: { type: Array, default: () => [] },
  hasMoreVisible: { type: Boolean, default: false },
  showMoreVisible: { type: Function, default: () => {} },
  keyTree: { type: Object, required: true },
  expandedNodes: { type: Object, required: true },
  activeKeyName: { type: String, default: '' },
  hasMoreKeys: { type: Boolean, default: false },
  isLoadingKeys: { type: Boolean, default: false },

  // 回调动作函数
  openCreateConnModal: { type: Function, required: true },
  openSlowlogModal: { type: Function, required: true },
  openClientListModal: { type: Function, required: true },
  toggleConnectionNode: { type: Function, required: true },
  switchAndOpenInfo: { type: Function, required: true },
  switchAndOpenCli: { type: Function, required: true },
  switchAndRefresh: { type: Function, required: true },
  connectProfile: { type: Function, required: true },
  editConn: { type: Function, required: true },
  deleteConnectionProfile: { type: Function, required: true },
  selectDatabase: { type: Function, required: true },
  refreshKeys: { type: Function, required: true },
  toggleTreeNode: { type: Function, required: true },
  selectKey: { type: Function, required: true },
  loadMoreKeys: { type: Function, required: true },
  loadAllKeys: { type: Function, required: true },
})

defineEmits([
  'update:connectionFilter',
  'update:keyFilter',
  'update:isTreeView',
  'open-flush-modal',
  'open-new-key-modal',
  'open-scan-config-modal',
])
</script>
