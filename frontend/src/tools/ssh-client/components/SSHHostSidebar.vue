<!-- SSHHostSidebar.vue: 左侧主机管理器面板 -->
<script setup>
import { computed } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  hosts: { type: Array, default: () => [] },
  groups: { type: Array, default: () => [] },
  selectedGroup: { type: String, default: 'all' },
  searchQuery: { type: String, default: '' },
  selectedHostId: { type: String, default: '' },
})

const emit = defineEmits([
  'update:selectedGroup',
  'update:searchQuery',
  'connect',
  'edit',
  'delete',
  'duplicate',
  'add-new',
])

function formatTime(ts) {
  if (!ts) return '未连接'
  const d = new Date(ts)
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const min = String(d.getMinutes()).padStart(2, '0')
  return `${m}-${day} ${h}:${min}`
}
</script>

<template>
  <aside class="ssh-host-sidebar">
    <!-- 顶栏搜索与新建 -->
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
          @click="emit('update:searchQuery', '')"
        >
          <IconBase name="close" :size="10" />
        </button>
      </div>

      <button class="add-host-btn" type="button" title="新建主机连接" @click="emit('add-new')">
        <IconBase name="plus" :size="13" />
        <span>新建主机</span>
      </button>
    </div>

    <!-- 分组过滤标签条 -->
    <div v-if="groups.length > 1" class="sidebar-groups-bar">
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

    <!-- 主机卡片列表 -->
    <div class="host-list-scroll">
      <div v-if="hosts.length === 0" class="empty-hosts-state">
        <div class="empty-icon-wrap">
          <IconBase name="server" :size="24" />
        </div>
        <p class="empty-tip">暂无匹配的主机</p>
        <button class="empty-add-btn" type="button" @click="emit('add-new')">
          + 点击添加新服务器
        </button>
      </div>

      <div
        v-for="h in hosts"
        :key="h.id"
        class="host-card"
        :class="{ 'is-active': selectedHostId === h.id }"
        @dblclick="emit('connect', h)"
      >
        <div class="card-icon-col">
          <div class="host-os-icon">
            <IconBase name="server" :size="14" />
          </div>
        </div>

        <div class="card-info-col" @click="emit('connect', h)">
          <div class="card-title-row">
            <span class="host-name" :title="h.name">{{ h.name }}</span>
            <span v-if="h.group" class="group-tag">{{ h.group }}</span>
          </div>
          <div class="card-addr-row">
            <span class="host-addr">{{ h.username }}@{{ h.host }}:{{ h.port }}</span>
          </div>
          <div class="card-meta-row">
            <span class="auth-pill">{{ h.authType === 'key' ? '私钥' : '密码' }}</span>
            <span class="last-time">上次连接: {{ formatTime(h.lastConnectedAt) }}</span>
          </div>
        </div>

        <div class="card-actions-col">
          <button
            class="action-icon-btn connect-btn"
            title="一键连接终端"
            type="button"
            @click.stop="emit('connect', h)"
          >
            <IconBase name="play" :size="11" />
          </button>
          <button
            class="action-icon-btn"
            title="编辑主机配置"
            type="button"
            @click.stop="emit('edit', h)"
          >
            <IconBase name="settings" :size="12" />
          </button>
          <button
            class="action-icon-btn del-btn"
            title="删除此主机"
            type="button"
            @click.stop="emit('delete', h.id)"
          >
            <IconBase name="trash" :size="12" />
          </button>
        </div>
      </div>
    </div>
  </aside>
</template>
