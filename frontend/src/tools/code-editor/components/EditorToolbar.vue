<!-- EditorToolbar.vue: 编辑器顶部操作工具栏 (打开/保存/另存为/重载/撤销/重做/查找替换/自动换行/Windows右键集成) -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  activeTab: { type: Object, default: () => null },
  isLineWrapping: { type: Boolean, default: true },
  isReadOnly: { type: Boolean, default: false },
  isContextMenuRegistered: { type: Boolean, default: false },
})

const emit = defineEmits([
  'open-file',
  'open-folder',
  'save-file',
  'save-as',
  'new-file',
  'reload-file',
  'undo',
  'redo',
  'search',
  'toggle-wrap',
  'toggle-readonly',
  'toggle-context-menu',
  'scroll-bottom',
  'scroll-top',
])
</script>

<template>
  <div class="editor-toolbar-strip">
    <!-- 左侧主操作按钮组 -->
    <div class="toolbar-group">
      <!-- 打开文件 -->
      <button
        class="toolbar-btn"
        type="button"
        title="打开文件 (Ctrl+O)"
        @click="emit('open-file')"
      >
        <IconBase name="folder" :size="13" />
        <span>打开</span>
      </button>

      <!-- 打开文件夹 -->
      <button
        class="toolbar-btn"
        type="button"
        title="打开文件夹并以文件树浏览"
        @click="emit('open-folder')"
      >
        <IconBase name="folder-open" :size="13" />
        <span>文件夹</span>
      </button>

      <!-- 保存 -->
      <button
        class="toolbar-btn primary-save"
        :class="{ 'has-unsaved': activeTab?.isDirty }"
        type="button"
        :title="activeTab?.isDirty ? '保存更改 (Ctrl+S)' : '文件已保存'"
        @click="emit('save-file')"
      >
        <IconBase name="check" :size="13" />
        <span>保存</span>
        <span v-if="activeTab?.isDirty" class="save-badge-dot"></span>
      </button>

      <!-- 另存为 -->
      <button
        class="toolbar-btn"
        type="button"
        title="另存为新文件"
        @click="emit('save-as')"
      >
        <IconBase name="copy" :size="12" />
        <span>另存为</span>
      </button>

      <!-- 新建空白 -->
      <button
        class="toolbar-btn"
        type="button"
        title="新建空白文档 (Ctrl+N)"
        @click="emit('new-file')"
      >
        <IconBase name="plus" :size="13" />
        <span>新建</span>
      </button>

      <!-- 重新加载 -->
      <button
        v-if="activeTab?.filePath"
        class="toolbar-btn"
        type="button"
        title="从磁盘重新读取文件内容"
        @click="emit('reload-file')"
      >
        <IconBase name="refresh" :size="12" />
        <span>重载</span>
      </button>
    </div>

    <div class="toolbar-divider"></div>

    <!-- 中间编辑快捷按钮组 -->
    <div class="toolbar-group">
      <!-- 撤销 -->
      <button
        class="toolbar-btn icon-only"
        type="button"
        title="撤销 (Ctrl+Z)"
        @click="emit('undo')"
      >
        <IconBase name="undo" :size="13" />
      </button>

      <!-- 重做 -->
      <button
        class="toolbar-btn icon-only"
        type="button"
        title="重做 (Ctrl+Y)"
        @click="emit('redo')"
      >
        <IconBase name="redo" :size="13" />
      </button>

      <!-- 查找与替换 -->
      <button
        class="toolbar-btn"
        type="button"
        title="查找与替换 (Ctrl+F)"
        @click="emit('search')"
      >
        <IconBase name="search" :size="13" />
        <span>查找替换</span>
      </button>
      <button
        class="toolbar-btn icon-only"
        type="button"
        title="滚动到文档底部"
        @click="emit('scroll-bottom')"
      >
        <IconBase name="arrow-down" :size="13" />
      </button>
      <button
        class="toolbar-btn icon-only"
        type="button"
        title="滚动到文档顶部"
        @click="emit('scroll-top')"
      >
        <IconBase name="arrow-up" :size="13" />
      </button>
    </div>

    <div class="toolbar-divider"></div>

    <!-- 右侧视图与系统集成开关组 -->
    <div class="toolbar-group">
      <!-- 自动换行 -->
      <button
        class="toolbar-btn toggle-btn"
        :class="{ 'is-active': isLineWrapping }"
        type="button"
        :title="isLineWrapping ? '自动换行：已开启' : '自动换行：已关闭'"
        @click="emit('toggle-wrap')"
      >
        <span>自动换行</span>
      </button>

      <!-- 只读保护模式 -->
      <button
        class="toolbar-btn toggle-btn"
        :class="{ 'is-active': isReadOnly }"
        type="button"
        :title="isReadOnly ? '当前处于只读保护模式，禁止误修改' : '当前处于可编辑模式'"
        @click="emit('toggle-readonly')"
      >
        <IconBase :name="isReadOnly ? 'lock' : 'unlock'" :size="12" />
        <span>{{ isReadOnly ? '只读' : '编辑' }}</span>
      </button>

      <!-- Windows 资源管理器右键打开集成 -->
      <button
        class="toolbar-btn toggle-btn context-menu-btn"
        :class="{ 'is-active': isContextMenuRegistered }"
        type="button"
        :title="isContextMenuRegistered ? '已添加到 Windows 资源管理器右键菜单 (点击可取消注册)' : '一键添加到 Windows 资源管理器右键菜单 (免管理员权限)'"
        @click="emit('toggle-context-menu')"
      >
        <IconBase :name="isContextMenuRegistered ? 'check' : 'external-link'" :size="12" />
        <span>{{ isContextMenuRegistered ? '已加入右键菜单' : '加入右键菜单' }}</span>
      </button>
    </div>
  </div>
</template>
