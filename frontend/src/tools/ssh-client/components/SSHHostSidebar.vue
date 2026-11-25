<!-- SSHHostSidebar.vue: Termius / Xshell 风格专业树状分组主机管理侧边栏 -->
<script setup>
import { writeStorage } from '../../../utils/storage.js'

import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  hosts: { type: Array, default: () => [] },
  groups: { type: Array, default: () => [] },
  selectedGroup: { type: String, default: 'all' },
  searchQuery: { type: String, default: '' },
  activeHostId: { type: String, default: '' },
  selectedHostId: { type: String, default: '' },
  connectedHostIds: { type: [Set, Array], default: () => new Set() },
  isCollapsed: { type: Boolean, default: false },
})

const emit = defineEmits([
  'update:selectedGroup',
  'update:searchQuery',
  'select-host',
  'connect',
  'edit',
  'delete',
  'duplicate',
  'add-new',
  'toggle-collapse',
])

const { showToast } = useToast()

// 折叠分组状态管理器（本地持久化记忆）
const COLLAPSED_STORAGE_KEY = 'toolbox.ssh.collapsed_groups_v1'
function loadCollapsed() {
  try {
    const raw = localStorage.getItem(COLLAPSED_STORAGE_KEY)
    if (raw) return new Set(JSON.parse(raw))
  } catch {}
  return new Set()
}

const collapsedGroups = ref(loadCollapsed())

function saveCollapsed() {
  try {
    writeStorage('ssh-client', COLLAPSED_STORAGE_KEY, JSON.stringify(Array.from(collapsedGroups.value)))
  } catch {}
}

function toggleGroup(groupName) {
  if (collapsedGroups.value.has(groupName)) {
    collapsedGroups.value.delete(groupName)
  } else {
    collapsedGroups.value.add(groupName)
  }
  saveCollapsed()
}

// 全部展开 / 全部折叠
const allCollapsed = computed(() => {
  if (props.groups.length === 0) return false
  return props.groups.every((g) => collapsedGroups.value.has(g))
})

function toggleAllGroups() {
  if (allCollapsed.value) {
    collapsedGroups.value.clear()
  } else {
    props.groups.forEach((g) => collapsedGroups.value.add(g))
  }
  saveCollapsed()
}

// 检查主机当前是否正处于已连接状态
function isHostConnected(hostId) {
  if (!props.connectedHostIds) return false
  if (props.connectedHostIds instanceof Set) {
    return props.connectedHostIds.has(hostId)
  }
  return Array.isArray(props.connectedHostIds) && props.connectedHostIds.includes(hostId)
}

// 树状分组结构模型
const treeGroups = computed(() => {
  const isSearching = Boolean(props.searchQuery && props.searchQuery.trim())
  const map = new Map()

  // 预置全部可用分组
  const groupOrder = props.groups.length > 0 ? [...props.groups] : ['默认分组']
  groupOrder.forEach((g) => map.set(g, []))

  // 将主机归入各分组
  props.hosts.forEach((h) => {
    const g = h.group?.trim() || '未分组'
    if (!map.has(g)) {
      map.set(g, [])
    }
    map.get(g).push(h)
  })

  const result = []
  for (const [name, hostList] of map.entries()) {
    // 若开启了顶部分组胶囊过滤且非全部
    if (props.selectedGroup !== 'all' && props.selectedGroup !== name) {
      continue
    }
    // 搜索时若该组内无匹配项则隐藏
    if (isSearching && hostList.length === 0) {
      continue
    }

    result.push({
      name,
      count: hostList.length,
      hosts: hostList,
      // 搜索状态下强制自动展开，平时依据用户折叠记录
      isCollapsed: isSearching ? false : collapsedGroups.value.has(name),
    })
  }

  return result
})

// ==================== 右键上下文菜单管理器 ====================
const contextMenu = ref({
  visible: false,
  x: 0,
  y: 0,
  host: null,
})

function onContextMenu(e, host) {
  e.preventDefault()
  e.stopPropagation()

  emit('select-host', host.id)

  const menuWidth = 186
  const menuHeight = 230
  const x = Math.min(e.clientX, window.innerWidth - menuWidth - 10)
  const y = Math.min(e.clientY, window.innerHeight - menuHeight - 10)

  contextMenu.value = {
    visible: true,
    x: Math.max(10, x),
    y: Math.max(10, y),
    host,
  }
}

let clickTimer = null

function handleHostClick(host) {
  if (clickTimer) {
    clearTimeout(clickTimer)
    clickTimer = null
  }
  clickTimer = setTimeout(() => {
    emit('select-host', host.id)
    emit('connect', host)
    clickTimer = null
  }, 220)
}

function handleHostDblClick(host) {
  if (clickTimer) {
    clearTimeout(clickTimer)
    clickTimer = null
  }
  emit('select-host', host.id)
  emit('connect', host)
}

function closeContextMenu() {
  contextMenu.value.visible = false
}

async function handleContextAction(action) {
  const host = contextMenu.value.host
  closeContextMenu()
  if (!host) return

  switch (action) {
    case 'connect':
      emit('connect', host)
      break
    case 'edit':
      emit('edit', host)
      break
    case 'copy-cmd': {
      const portArg = host.port && host.port !== 22 ? ` -p ${host.port}` : ''
      const cmd = `ssh ${host.username || 'root'}@${host.host}${portArg}`
      try {
        await navigator.clipboard.writeText(cmd)
        showToast('已复制 SSH 连接命令', 'success', 1500)
      } catch {
        showToast('复制命令失败', 'error')
      }
      break
    }
    case 'copy-ip': {
      const ip = `${host.host}:${host.port || 22}`
      try {
        await navigator.clipboard.writeText(ip)
        showToast('已复制 IP 端口', 'success', 1500)
      } catch {
        showToast('复制失败', 'error')
      }
      break
    }
    case 'duplicate':
      emit('duplicate', host.id)
      break
    case 'delete':
      emit('delete', host.id)
      break
  }
}

function handleDataRestored() {
  collapsedGroups.value = loadCollapsed()
}

onMounted(() => {
  window.addEventListener('click', closeContextMenu)
  window.addEventListener('contextmenu', closeContextMenu)
  window.addEventListener('toolbox:data-restored', handleDataRestored)
})

onBeforeUnmount(() => {
  window.removeEventListener('click', closeContextMenu)
  window.removeEventListener('contextmenu', closeContextMenu)
  window.removeEventListener('toolbox:data-restored', handleDataRestored)
})
</script>

<template>
  <aside class="ssh-host-sidebar">
    <!-- 1. 顶栏：搜索、新建与全部折叠/展开 -->
    <div class="sidebar-top">
      <div class="search-input-wrap">
        <IconBase name="search" :size="13" class="search-icon" />
        <input
          :value="searchQuery"
          type="text"
          class="sidebar-search-input"
          placeholder="搜索主机 / IP / 用户名..."
          @input="emit('update:searchQuery', $event.target.value)"
        />
        <button
          v-if="searchQuery"
          class="clear-search-btn"
          type="button"
          title="清空搜索"
          @click="emit('update:searchQuery', '')"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>

      <div class="sidebar-actions-row">
        <button class="add-host-btn" type="button" title="新建 SSH 主机配置" @click="emit('add-new')">
          <IconBase name="plus" :size="12" />
          <span>新建主机</span>
        </button>

        <button
          class="sidebar-tool-btn"
          type="button"
          :title="allCollapsed ? '展开所有分组' : '折叠所有分组'"
          @click="toggleAllGroups"
        >
          <IconBase :name="allCollapsed ? 'folder-open' : 'folder'" :size="13" />
        </button>

        <button
          class="sidebar-tool-btn collapse-btn"
          type="button"
          title="向左折叠主机列表 (收起)"
          @click="emit('toggle-collapse')"
        >
          <IconBase name="chevron" :size="12" class="collapse-chevron-icon" />
        </button>
      </div>
    </div>

    <!-- 2. 分组过滤胶囊标签栏 (仅分组 > 1 时呈现，支持鼠标滚轮横向滚动) -->
    <div
      v-if="groups.length > 1"
      class="sidebar-groups-bar"
      @wheel.prevent="$event.currentTarget.scrollLeft += ($event.deltaY || $event.deltaX)"
    >
      <button
        class="group-pill"
        :class="{ 'is-active': selectedGroup === 'all' }"
        type="button"
        @click="emit('update:selectedGroup', 'all')"
      >
        全部 ({{ hosts.length }})
      </button>
      <button
        v-for="g in groups"
        :key="g"
        class="group-pill"
        :class="{ 'is-active': selectedGroup === g }"
        type="button"
        @click="emit('update:selectedGroup', g)"
      >
        {{ g }}
      </button>
    </div>

    <!-- 3. 主机树状分组列表视口 -->
    <div class="host-tree-scroll">
      <!-- 搜索空状态 -->
      <div v-if="hosts.length === 0" class="empty-hosts-state">
        <div class="empty-icon-wrap">
          <IconBase name="server" :size="24" />
        </div>
        <p class="empty-tip">{{ searchQuery ? '未找到匹配的主机' : '暂无远程服务器配置' }}</p>
        <button class="empty-add-btn" type="button" @click="emit('add-new')">
          + 点击添加新服务器
        </button>
      </div>

      <!-- 分组树循环 -->
      <template v-else>
        <div
          v-for="group in treeGroups"
          :key="group.name"
          class="tree-group-wrap"
        >
          <!-- 分组标题行 -->
          <div class="tree-group-header" @click="toggleGroup(group.name)">
            <div class="group-header-left">
              <IconBase
                name="chevron"
                :size="10"
                class="group-arrow-icon"
                :class="{ 'expanded': !group.isCollapsed }"
              />
              <IconBase
                :name="group.isCollapsed ? 'folder' : 'folder-open'"
                :size="13"
                class="group-folder-icon"
              />
              <span class="group-title-text" :title="group.name">{{ group.name }}</span>
              <span class="group-badge-count">{{ group.count }}</span>
            </div>

            <div class="group-header-actions" @click.stop>
              <button
                class="group-add-btn"
                title="在此分组下添加主机"
                type="button"
                @click="emit('add-new', group.name)"
              >
                <IconBase name="plus" :size="10" />
              </button>
            </div>
          </div>

          <!-- 分组内主机节点列表 -->
          <div v-show="!group.isCollapsed" class="tree-group-body">
            <div
              v-for="h in group.hosts"
              :key="h.id"
              class="tree-host-item"
              :class="{
                'is-active': activeHostId ? activeHostId === h.id : selectedHostId === h.id,
                'is-selected': selectedHostId === h.id && (!activeHostId || activeHostId !== h.id),
                'is-connected': isHostConnected(h.id),
              }"
              title="点击或双击立即新开终端会话"
              @click="handleHostClick(h)"
              @dblclick="handleHostDblClick(h)"
              @contextmenu="onContextMenu($event, h)"
            >
              <!-- 连接状态指示小圆点 (在线绿灯微发光 / 离线淡灰) -->
              <span
                class="host-status-dot"
                :class="{ 'connected': isHostConnected(h.id) }"
                :title="isHostConnected(h.id) ? '已建立 SSH 活跃会话' : '离线/未连接'"
              ></span>

              <!-- 服务器终端图标 -->
              <IconBase name="server" :size="13" class="host-server-icon" />

              <!-- 主机别名 -->
              <span class="host-display-name" :title="h.name">{{ h.name }}</span>

              <!-- 目标 IP 与端口 (浅色等宽代码体，不遮挡别名) -->
              <span class="host-target-addr" :title="`${h.username}@${h.host}:${h.port}`">
                {{ h.host }}:{{ h.port }}
              </span>

              <!-- 悬浮快捷操作 -->
              <div class="host-hover-actions">
                <button
                  class="tree-icon-btn connect-btn"
                  title="立即新开连接会话"
                  type="button"
                  @click.stop="handleHostDblClick(h)"
                >
                  <IconBase name="play" :size="9" />
                </button>
                <button
                  class="tree-icon-btn"
                  title="更多选项 (右键菜单)"
                  type="button"
                  @click.stop="onContextMenu($event, h)"
                >
                  <IconBase name="settings" :size="11" />
                </button>
              </div>
            </div>

            <!-- 分组空提示 -->
            <div v-if="group.hosts.length === 0" class="group-empty-hint">
              <span>(该分组下暂无主机)</span>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- 4. 自定义右键快捷上下文菜单 (挂载至 body 避免溢出裁剪) -->
    <Teleport to="body">
      <div
        v-if="contextMenu.visible"
        class="ssh-context-menu"
        :style="{ top: `${contextMenu.y}px`, left: `${contextMenu.x}px` }"
        @click.stop
      >
        <div class="context-menu-header">
          <IconBase name="server" :size="12" />
          <span class="menu-host-title">{{ contextMenu.host?.name }}</span>
        </div>

        <div class="context-menu-divider"></div>

        <button class="context-menu-item" type="button" @click="handleContextAction('connect')">
          <IconBase name="play" :size="11" class="menu-icon connect" />
          <span>新开终端会话</span>
        </button>

        <button class="context-menu-item" type="button" @click="handleContextAction('edit')">
          <IconBase name="settings" :size="11" class="menu-icon" />
          <span>编辑主机属性</span>
        </button>

        <div class="context-menu-divider"></div>

        <button class="context-menu-item" type="button" @click="handleContextAction('copy-cmd')">
          <IconBase name="terminal" :size="11" class="menu-icon" />
          <span>复制 SSH 终端命令</span>
        </button>

        <button class="context-menu-item" type="button" @click="handleContextAction('copy-ip')">
          <IconBase name="copy" :size="11" class="menu-icon" />
          <span>复制 IP : 端口</span>
        </button>

        <button class="context-menu-item" type="button" @click="handleContextAction('duplicate')">
          <IconBase name="plus" :size="11" class="menu-icon" />
          <span>克隆配置副本</span>
        </button>

        <div class="context-menu-divider"></div>

        <button class="context-menu-item danger" type="button" @click="handleContextAction('delete')">
          <IconBase name="trash" :size="11" class="menu-icon" />
          <span>删除此服务器</span>
        </button>
      </div>
    </Teleport>
  </aside>
</template>
