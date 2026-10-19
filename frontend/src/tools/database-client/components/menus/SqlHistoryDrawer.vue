<!-- SQL 执行历史记录抽屉组件：提供历史 SQL 模糊检索、执行耗时状态、一键回填编辑器、追加、复制与单条删除 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  globalSqlHistory: {
    type: Array,
    required: true,
  },
  sqlHistoryKeyword: {
    type: String,
    default: '',
  },
  filteredSqlHistory: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits([
  'update:show',
  'update:sqlHistoryKeyword',
  'clear-history',
  'apply-sql',
  'copy-sql',
  'remove-item',
])
</script>

<template>
  <Teleport to="body">
    <div
      v-if="show"
      class="sql-history-drawer-mask"
      @click.self="emit('update:show', false)"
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
              type="button"
              @click="emit('clear-history')"
            >
              <IconBase name="trash" :size="13" />
              <span>清空历史</span>
            </button>
            <button
              class="drawer-close-btn"
              type="button"
              title="关闭抽屉"
              @click="emit('update:show', false)"
            >
              <IconBase name="close" :size="14" />
            </button>
          </div>
        </div>

        <div class="drawer-search">
          <input
            :value="sqlHistoryKeyword"
            type="text"
            class="history-search-input"
            placeholder="搜索历史 SQL / 数据库名 / 连接名..."
            @input="emit('update:sqlHistoryKeyword', $event.target.value)"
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
              <button
                class="action-btn"
                title="将此 SQL 替换当前编辑器内容"
                type="button"
                @click="emit('apply-sql', h.sql, 'replace')"
              >
                <IconBase name="edit" :size="12" />
                <span>填入编辑器</span>
              </button>
              <button
                class="action-btn"
                title="将此 SQL 追加到当前编辑器末尾"
                type="button"
                @click="emit('apply-sql', h.sql, 'append')"
              >
                <IconBase name="plus" :size="12" />
                <span>追加</span>
              </button>
              <button
                class="action-btn"
                title="复制 SQL 到剪贴板"
                type="button"
                @click="emit('copy-sql', h.sql)"
              >
                <IconBase name="copy" :size="12" />
                <span>复制</span>
              </button>
              <button
                class="action-btn del-btn ml-auto"
                title="删除此条记录"
                type="button"
                @click="emit('remove-item', hIdx)"
              >
                <IconBase name="close" :size="11" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
