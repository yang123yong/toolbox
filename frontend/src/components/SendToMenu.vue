<!-- SendToMenu.vue: 通用「发送到…」下拉菜单，用于把当前结果投递到其他工具 -->
<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import IconBase from '@/components/IconBase.vue'

const props = defineProps({
  items: {
    type: Array,
    default: () => [],
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  label: {
    type: String,
    default: '发送到',
  },
  title: {
    type: String,
    default: '将当前内容发送到其他工具',
  },
})

const emit = defineEmits(['select'])

const open = ref(false)
const triggerRef = ref(null)
const menuPos = ref({ left: 0, top: 0 })

const MENU_WIDTH = 156
const MENU_GAP = 6

function toggle() {
  if (props.disabled || props.items.length === 0) return
  if (!open.value && triggerRef.value) {
    const rect = triggerRef.value.getBoundingClientRect()
    const left = Math.min(
      Math.max(8, rect.right - MENU_WIDTH),
      Math.max(8, window.innerWidth - MENU_WIDTH - 8)
    )
    const top = Math.min(rect.bottom + MENU_GAP, Math.max(8, window.innerHeight - 120))
    menuPos.value = { left, top }
  }
  open.value = !open.value
}

function close() {
  open.value = false
}

function choose(id) {
  close()
  emit('select', id)
}

function onDocumentClick(e) {
  if (!open.value) return
  if (triggerRef.value && triggerRef.value.contains(e.target)) return
  close()
}

function onKeydown(e) {
  if (e.key === 'Escape') close()
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick)
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  document.removeEventListener('click', onDocumentClick)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="send-to-menu">
    <button
      ref="triggerRef"
      class="send-to-btn"
      type="button"
      :disabled="disabled"
      :title="title"
      @click.stop="toggle"
    >
      <IconBase name="send" :size="13" />
      <span>{{ label }}</span>
      <svg
        class="send-to-caret"
        width="9"
        height="9"
        viewBox="0 0 10 10"
        fill="none"
        aria-hidden="true"
      >
        <path d="M2 4l3 3 3-3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        class="send-to-dropdown"
        :style="{ left: `${menuPos.left}px`, top: `${menuPos.top}px` }"
        role="menu"
        @click.stop
      >
        <button
          v-for="item in items"
          :key="item.id"
          class="send-to-item"
          type="button"
          role="menuitem"
          @click="choose(item.id)"
        >
          <IconBase :name="item.icon || 'box'" :size="13" />
          <span>{{ item.name }}</span>
        </button>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.send-to-menu {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
}

.send-to-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--code-bg);
  color: var(--text-dim);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.15s ease;
}

.send-to-btn:hover:not(:disabled) {
  color: var(--text);
  border-color: var(--accent);
  background: var(--bg-elevated);
}

.send-to-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.send-to-caret {
  opacity: 0.7;
}

.send-to-dropdown {
  position: fixed;
  z-index: 1000000;
  min-width: 148px;
  padding: 5px;
  border-radius: 9px;
  border: 1px solid var(--border-strong, var(--border));
  background: var(--bg-panel);
  color: var(--text);
  box-shadow: var(--shadow, 0 12px 32px rgba(0, 0, 0, 0.35));
  animation: send-to-in 0.12s ease-out;
}

@keyframes send-to-in {
  from {
    opacity: 0;
    transform: translateY(-4px) scale(0.98);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.send-to-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text);
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  transition: background 0.12s ease;
}

.send-to-item:hover {
  background: var(--bg-elevated);
}
</style>
