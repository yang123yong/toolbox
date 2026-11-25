<!-- 快捷记事本树节点右键上下文快捷操作菜单组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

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
  'close',
])
</script>

<template>
  <div
    v-if="visible"
    class="context-menu"
    :style="{ left: x + 'px', top: y + 'px' }"
    @click="emit('close')"
  >
    <div
      class="menu-item"
      @click="emit('create-file', node?.type === 'folder' ? node.id : node?.parentId || '')"
    >
      <IconBase name="file" :size="14" />
      <span>新建文件</span>
    </div>
    <div
      class="menu-item"
      @click="emit('create-folder', node?.type === 'folder' ? node.id : node?.parentId || '')"
    >
      <IconBase name="folder" :size="14" />
      <span>新建目录</span>
    </div>
    <div class="menu-item" @click="emit('open-folder', node?.id || '')">
      <IconBase name="folder-open" :size="14" />
      <span>打开文件位置</span>
    </div>

    <template v-if="node">
      <div class="menu-divider"></div>
      <div class="menu-item" @click="emit('toggle-pin', node)">
        <IconBase :name="node.pinned ? 'pin-off' : 'pin'" :size="14" />
        <span>{{ node.pinned ? '取消置顶' : '置顶笔记' }}</span>
      </div>
      <div class="menu-item" @click="emit('rename', node.id)">
        <IconBase name="edit" :size="14" />
        <span>重命名</span>
      </div>
      <div class="menu-item" @click="emit('move', node.id)">
        <IconBase name="folder" :size="14" />
        <span>移动到目录...</span>
      </div>
      <div v-if="node.type === 'file'" class="menu-item" @click="emit('duplicate', node.id)">
        <IconBase name="copy" :size="14" />
        <span>创建副本</span>
      </div>
      <div class="menu-divider"></div>
      <div class="menu-item danger-text" @click="emit('delete-soft', node.id)">
        <IconBase name="trash" :size="14" />
        <span>移入回收站</span>
      </div>
      <div class="menu-item danger-text" @click="emit('delete-hard', node.id)">
        <IconBase name="flame" :size="14" />
        <span>彻底删除</span>
      </div>
    </template>
  </div>
</template>
