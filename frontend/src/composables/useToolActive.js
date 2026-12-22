// useToolActive.js: 判断当前工具标签是否处于激活状态
// 主窗口工具标签用 v-show 保活，后台工具注册的全局事件监听需先检查该状态，避免串扰其它工具
import { computed, inject, ref } from 'vue'

export function useToolActive(toolId) {
  const activeTabId = inject('activeTabId', ref(''))
  return computed(() => !activeTabId.value || activeTabId.value === toolId)
}
