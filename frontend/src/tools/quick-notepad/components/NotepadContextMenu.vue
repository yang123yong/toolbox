<script setup>
defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  x: {
    type: Number,
    default: 0,
  },
  y: {
    type: Number,
    default: 0,
  },
  node: {
    type: Object,
    default: null,
  },
})

const emit = defineEmits([
  'create-file',
  'create-folder',
  'open-folder',
  'toggle-pin',
  'rename',
  'move',
  'duplicate',
  'delete-soft',
  'delete-hard',
])
</script>

<template>
  <div
    v-if="visible"
    class="context-menu"
    :style="{ left: x + 'px', top: y + 'px' }"
    @click.stop
  >
    <div
      class="menu-item"
      @click="emit('create-file', node?.type === 'folder' ? node.id : node?.parentId || '')"
    >
      📄 新建文件
    </div>
    <div
      class="menu-item"
      @click="emit('create-folder', node?.type === 'folder' ? node.id : node?.parentId || '')"
    >
      📁 新建目录
    </div>
    <div class="menu-item" @click="emit('open-folder')">📂 打开文件位置</div>

    <template v-if="node">
      <div class="menu-divider"></div>
      <div class="menu-item" @click="emit('toggle-pin', node)">
        {{ node.pinned ? '❌ 取消置顶' : '⭐ 置顶笔记' }}
      </div>
      <div class="menu-item" @click="emit('rename', node.id)">✏️ 重命名</div>
      <div class="menu-item" @click="emit('move', node.id)">📁 移动到目录...</div>
      <div v-if="node.type === 'file'" class="menu-item" @click="emit('duplicate', node.id)">📋 创建副本</div>
      <div class="menu-divider"></div>
      <div class="menu-item danger-text" @click="emit('delete-soft', node.id)">🗑️ 移入回收站</div>
      <div class="menu-item danger-text" @click="emit('delete-hard', node.id)">🔥 彻底删除</div>
    </template>
  </div>
</template>
