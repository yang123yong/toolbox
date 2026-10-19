<!-- 抓包网络协议层级树状解析面板组件 (Ethernet/IP/TCP/UDP) -->
<script setup>
defineProps({
  currentPacket: {
    type: Object,
    default: null,
  },
  expandedNodes: {
    type: Object, // Set
    required: true,
  },
  selectedNodeKey: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'toggle-tree-node',
  'node-click',
])

function cleanLabel(label) {
  if (!label) return ''
  return label.replace(/^\[[-+]\]\s*/, '')
}
</script>

<template>
  <div class="protocol-tree-panel">
    <div class="panel-header">
      <span class="header-title">协议结构分析</span>
      <span class="header-tip">点击协议层联动高亮 HEX 字节</span>
    </div>

    <div class="tree-content">
      <div v-if="!currentPacket" class="tree-empty">
        请从上方列表中点选一条数据包查看协议结构
      </div>
      <div v-else class="tree-root">
        <template v-for="(node, nIdx) in currentPacket.tree" :key="nIdx">
          <div class="tree-item">
            <div
              :class="['tree-node-header', { selected: selectedNodeKey === node.label }]"
              @click="emit('toggle-tree-node', node.label); emit('node-click', node)"
            >
              <span class="tree-expander">
                {{ expandedNodes.has(node.label) ? '[-]' : '[+]' }}
              </span>
              <span class="tree-node-label">{{ cleanLabel(node.label) }}</span>
            </div>

            <!-- 二级子节点 -->
            <div v-if="expandedNodes.has(node.label) && node.children" class="tree-children">
              <template v-for="(child, cIdx) in node.children" :key="cIdx">
                <div class="tree-child-item">
                  <div
                    :class="['tree-node-header child-header', { selected: selectedNodeKey === child.label }]"
                    @click="emit('toggle-tree-node', child.label); emit('node-click', child)"
                  >
                    <span v-if="child.children" class="tree-expander">
                      {{ expandedNodes.has(child.label) ? '[-]' : '[+]' }}
                    </span>
                    <span v-else class="tree-dot">·</span>
                    <span class="tree-child-label">{{ cleanLabel(child.label) }}</span>
                  </div>

                  <!-- 三级子节点 -->
                  <div v-if="expandedNodes.has(child.label) && child.children" class="tree-subchildren">
                    <div
                      v-for="(sub, sIdx) in child.children"
                      :key="sIdx"
                      :class="['tree-subchild-header', { selected: selectedNodeKey === sub.label }]"
                      @click="emit('node-click', sub)"
                    >
                      <span class="tree-dot">·</span>
                      <span class="tree-subchild-label">{{ cleanLabel(sub.label) }}</span>
                    </div>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
