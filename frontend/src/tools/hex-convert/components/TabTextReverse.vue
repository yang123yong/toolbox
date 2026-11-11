<!-- TabTextReverse.vue: 文本倒序与 16 进制字节序翻转选项卡组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  reverseState: {
    type: Object,
    required: true,
  },
  stats: {
    type: Object,
    required: true,
  },
  doReverse: {
    type: Function,
    required: true,
  },
  swapInputOutput: {
    type: Function,
    required: true,
  },
  clearAll: {
    type: Function,
    required: true,
  },
  setExample: {
    type: Function,
    required: true,
  },
  handleCopy: {
    type: Function,
    required: true,
  },
})
</script>

<template>
  <div class="tab-content tab-text-reverse">
    <div class="panel-card">
      <!-- 顶部控制与模式选择 -->
      <div class="card-head">
        <div class="card-title">
          <IconBase name="reverse" :size="15" class="card-title-icon" />
          <span>文本与字节反转</span>
        </div>

        <div class="card-actions">
          <!-- 反转模式选择 -->
          <div class="filter-group">
            <span class="f-label">反转模式:</span>
            <select v-model="reverseState.mode" class="styled-select-small">
              <option value="chars">整体字符倒序 (ABC ➔ CBA)</option>
              <option value="hex-bytes">Hex 字节翻转 (大小端重排)</option>
              <option value="lines">按行倒序 (首行 ➔ 末行)</option>
              <option value="words">逐词倒序 (Word by Word)</option>
              <option value="line-chars">逐行内字符倒序</option>
            </select>
          </div>

          <!-- 快速载入示例 -->
          <div class="filter-group">
            <span class="f-label">载入示例:</span>
            <div class="reverse-options-right">
              <button type="button" class="btn-example-chip" @click="setExample('text')">文本</button>
              <button type="button" class="btn-example-chip" @click="setExample('hex')">Hex字节</button>
              <button type="button" class="btn-example-chip" @click="setExample('lines')">多行</button>
            </div>
          </div>
        </div>
      </div>

      <!-- Hex 模式专用独立参数子工具栏 (空间充裕，绝不挤压主标题栏) -->
      <div v-if="reverseState.mode === 'hex-bytes'" class="hex-sub-toolbar">
        <div class="hex-sub-left">
          <div class="hex-sub-badge">
            <IconBase name="binary" :size="13" />
            <span>Hex 字节翻转参数</span>
          </div>

          <!-- Hex 模式专用步长配置 -->
          <div class="filter-group">
            <span class="f-label">字节序步长:</span>
            <select v-model="reverseState.hexStep" class="styled-select-small">
              <option value="1">1 字节 (8位 Byte / 2字符)</option>
              <option value="2">2 字节 (16位 Word / 4字符)</option>
              <option value="4">4 字节 (32位 DWord / 8字符)</option>
            </select>
          </div>

          <!-- Hex 模式专用分隔符配置 -->
          <div class="filter-group">
            <span class="f-label">输出格式:</span>
            <select v-model="reverseState.hexSeparator" class="styled-select-small">
              <option value="space">空格分隔 (AA BB CC)</option>
              <option value="none">紧凑无空格 (AABBCC)</option>
              <option value="prefix-0x">0x 前缀 (0xAA 0xBB)</option>
              <option value="comma">逗号分隔 (AA, BB)</option>
            </select>
          </div>
        </div>

        <div class="hex-sub-right">
          <span>💡 适用于网络协议封包、Modbus 与硬件大小端 (Endianness) 字节序重排</span>
        </div>
      </div>

      <!-- 双栏编辑与实时反转视窗 -->
      <div class="card-body">
        <div class="two-col-layout">
          <!-- 左侧：待反转输入框 -->
          <div class="field-block">
            <div class="field-header">
              <div class="field-title">
                <IconBase name="text" :size="14" />
                <span>待反转输入内容</span>
                <span class="f-badge">字符: {{ stats.chars }} | 行数: {{ stats.lines }}</span>
              </div>
              <div class="field-actions">
                <button type="button" class="btn-copy-small" title="清空全部输入" @click="clearAll">
                  清空
                </button>
                <button type="button" class="btn-copy-small" @click="handleCopy(reverseState.inputText, '输入内容已复制')">
                  复制
                </button>
              </div>
            </div>
            <textarea
              v-model="reverseState.inputText"
              class="styled-textarea font-mono"
              rows="11"
              placeholder="在此输入需要反转的纯文本、代码、多行日志或十六进制字节序列..."
            ></textarea>
          </div>

          <!-- 右侧：反转结果输出框 -->
          <div class="field-block">
            <div class="field-header">
              <div class="field-title">
                <IconBase name="reverse" :size="14" />
                <span>反转结果 (实时生成)</span>
                <span class="f-badge">长度: {{ reverseState.outputText.length }}</span>
              </div>
              <div class="field-actions">
                <button
                  type="button"
                  class="btn-swap-main"
                  title="将反转结果送入左侧输入框继续反转处理"
                  @click="swapInputOutput"
                >
                  <IconBase name="swap" :size="12" />
                  <span>交换输入/输出</span>
                </button>
                <button
                  type="button"
                  class="btn-copy-small"
                  style="color: var(--accent); border-color: var(--accent);"
                  @click="handleCopy(reverseState.outputText, '反转结果已复制到剪贴板')"
                >
                  复制结果
                </button>
              </div>
            </div>
            <textarea
              :value="reverseState.outputText"
              class="styled-textarea font-mono"
              rows="11"
              readonly
              placeholder="反转结果将实时在此显示..."
            ></textarea>
          </div>
        </div>
      </div>

      <!-- 底栏辅助开关 -->
      <footer class="reverse-options-bar">
        <div class="reverse-options-left">
          <label class="reverse-check-item">
            <input v-model="reverseState.swapCase" type="checkbox" />
            <span>大小写互换 (Swap Case，如: aB ➔ Ab)</span>
          </label>

          <label class="reverse-check-item">
            <input v-model="reverseState.trimLines" type="checkbox" />
            <span>自动去除每行首尾空白 (Trim)</span>
          </label>
        </div>

        <div class="reverse-options-right">
          <span style="font-size: 11.5px; color: var(--text-dim);">
            💡 支持任意 UTF-8、中英文、Emoji 标量以及十六进制大小端字节重排
          </span>
        </div>
      </footer>
    </div>
  </div>
</template>

