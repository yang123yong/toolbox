<!-- Hj212BuildPanel.vue: HJ212 报文组包面板组件，支持参数化 CP 构建与整帧十六进制输出 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  build: {
    type: Object,
    required: true,
  },
  cpMode: {
    type: String,
    required: true,
  },
  cpParams: {
    type: Array,
    required: true,
  },
  built: {
    type: Object,
    default: null,
  },
  loading: {
    type: Boolean,
    default: false,
  },
  builtHexSpaced: {
    type: String,
    default: '',
  },
  builtHexCompact: {
    type: String,
    default: '',
  },
  copiedKey: {
    type: String,
    default: '',
  },
})

const emit = defineEmits([
  'build',
  'refreshQN',
  'switchCPMode',
  'addParamRow',
  'removeParamRow',
  'clearParamRows',
  'addPresetDataTime',
  'syncParams',
  'copy',
])
</script>

<template>
  <div class="panel panel-build">
    <div class="tool-toolbar">
      <button :disabled="loading" type="button" @click="emit('build')">生成报文</button>
      <button v-if="built" class="ghost" type="button" @click="emit('copy', built.frame, 'build')">
        复制报文 (ASCII)
      </button>
      <button v-if="built" class="ghost" type="button" @click="emit('copy', builtHexSpaced, 'buildHex')">
        复制整帧 HEX
      </button>
      <span v-if="copiedKey === 'build'" class="tip-ok">已复制 ASCII 报文</span>
      <span v-if="copiedKey === 'buildHex'" class="tip-ok">已复制整帧十六进制</span>
    </div>

    <!-- 报文基础参数区域 -->
    <div class="form-grid">
      <label>
        <span style="display: flex; justify-content: space-between; align-items: center;">
          <span>QN 请求编号</span>
          <button
            class="ghost small"
            type="button"
            style="padding: 1px 6px; height: 20px; font-size: 11px;"
            title="重新按当前时间生成"
            @click="emit('refreshQN')"
          >
            刷新时间
          </button>
        </span>
        <input v-model="build.qn" spellcheck="false" />
      </label>
      <label>
        <span>ST 系统编码</span>
        <input v-model="build.st" spellcheck="false" />
      </label>
      <label>
        <span>CN 命令编码</span>
        <input v-model="build.cn" spellcheck="false" />
      </label>
      <label>
        <span>PW 访问密码（可空）</span>
        <input v-model="build.pw" spellcheck="false" />
      </label>
      <label>
        <span>MN 设备唯一标识</span>
        <input v-model="build.mn" spellcheck="false" />
      </label>
      <label>
        <span>Flag 标志位（可空）</span>
        <input v-model="build.flag" spellcheck="false" />
      </label>
      <label>
        <span>长度字段写法</span>
        <select v-model="build.lengthMode">
          <option value="dec">十进制（默认，数据段字节数固定 4 位左补 0）</option>
          <option value="hex">十六进制（历史写法，仅兼容旧设备）</option>
        </select>
      </label>
    </div>

    <!-- CP 数据区（单独独立区域，支持 Key-Value 参数列表与 Raw 文本模式） -->
    <div class="cp-section-panel">
      <div class="cp-section-header">
        <div class="cp-title-wrap">
          <span class="cp-section-title">CP 数据区（无需填写外层 &amp;&amp;，自动补齐）</span>
          <div class="cp-mode-switch">
            <button
              type="button"
              class="cp-mode-btn"
              :class="{ active: cpMode === 'params' }"
              @click="emit('switchCPMode', 'params')"
            >
              参数列表 (Key-Value)
            </button>
            <button
              type="button"
              class="cp-mode-btn"
              :class="{ active: cpMode === 'raw' }"
              @click="emit('switchCPMode', 'raw')"
            >
              文本模式 (Raw)
            </button>
          </div>
        </div>

        <!-- 参数列表模式下的快捷动作栏 -->
        <div v-if="cpMode === 'params'" class="cp-quick-actions">
          <button class="ghost small" type="button" @click="emit('addParamRow')">+ 添加参数</button>
          <button class="ghost small" type="button" @click="emit('addPresetDataTime')">填入当前时间</button>
          <button class="ghost small" type="button" @click="emit('clearParamRows')">清空</button>
        </div>
      </div>

      <!-- 模式 1：参数列表 (Key-Value) -->
      <div v-if="cpMode === 'params'" class="cp-params-box">
        <div class="table-wrap cp-table-wrap">
          <table class="data-table cp-params-table">
            <thead>
              <tr>
                <th style="width: 44px; text-align: center;">启用</th>
                <th style="width: 38%;">键 (Key)</th>
                <th>值 (Value)</th>
                <th style="width: 110px;">项后分隔符</th>
                <th style="width: 50px; text-align: center;">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(row, idx) in cpParams"
                :key="idx"
                :class="{ 'row-disabled': !row.enabled }"
              >
                <td style="text-align: center;">
                  <input
                    type="checkbox"
                    v-model="row.enabled"
                    class="cp-checkbox"
                    title="启用/禁用该参数"
                    @change="emit('syncParams')"
                  />
                </td>
                <td>
                  <input
                    type="text"
                    v-model="row.key"
                    class="cp-input"
                    placeholder="参数键名，如 DataTime, a21001-Rtd"
                    spellcheck="false"
                    @input="emit('syncParams')"
                  />
                </td>
                <td>
                  <input
                    type="text"
                    v-model="row.value"
                    class="cp-input"
                    placeholder="参数值，如 20260914093000, 2.1"
                    spellcheck="false"
                    @input="emit('syncParams')"
                  />
                </td>
                <td>
                  <select v-model="row.sep" class="cp-select" @change="emit('syncParams')">
                    <option value=";">; (分号)</option>
                    <option value=",">, (逗号)</option>
                  </select>
                </td>
                <td style="text-align: center;">
                  <button
                    type="button"
                    class="cp-del-btn"
                    title="删除此行"
                    @click="emit('removeParamRow', idx)"
                  >
                    <IconBase name="close" :size="12" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 实时预览条 -->
        <div class="cp-preview-bar">
          <span class="preview-label">CP 实时生成预览：</span>
          <code class="preview-content">{{ build.cp ? `CP=&&${build.cp}&&` : '（参数区为空）' }}</code>
        </div>
      </div>

      <!-- 模式 2：原文本模式 (Raw) -->
      <div v-else class="cp-raw-box">
        <textarea
          v-model="build.cp"
          spellcheck="false"
          placeholder="DataTime=20260914093000;a21001-Rtd=2.1,a21001-Flag=N"
        ></textarea>
      </div>
    </div>

    <template v-if="built">
      <div class="kv-grid">
        <div class="kv-item"><span class="kv-label">数据段长度</span><span class="kv-value">{{ built.declaredLen }} 字节</span></div>
        <div class="kv-item">
          <span class="kv-label">长度字段</span>
          <span class="kv-value">{{ built.lenField }}（{{ built.lengthMode === 'hex' ? '历史十六进制写法' : '十进制写法' }}）</span>
        </div>
        <div class="kv-item"><span class="kv-label">CRC16</span><span class="kv-value">{{ built.crc }}</span></div>
      </div>
      <p v-for="(warn, i) in built.warnings" :key="'bw' + i" class="tip tip-warn">{{ warn }}</p>

      <div class="sub-title block-head">
        <span>生成的完整报文（ASCII 字符，含包尾 CRLF）</span>
        <button class="ghost small" type="button" @click="emit('copy', built.frame, 'buildFrame')">
          {{ copiedKey === 'buildFrame' ? '已复制' : '复制 ASCII 报文' }}
        </button>
      </div>
      <pre class="mono-box">{{ built.frame }}</pre>

      <div class="sub-title block-head">
        <span>整帧十六进制字符串（含包尾 0D 0A）</span>
        <div class="block-actions">
          <button class="ghost small" type="button" @click="emit('copy', builtHexSpaced, 'hexSpaced')">
            {{ copiedKey === 'hexSpaced' ? '已复制' : '复制十六进制 (空格分隔)' }}
          </button>
          <button class="ghost small" type="button" @click="emit('copy', builtHexCompact, 'hexCompact')">
            {{ copiedKey === 'hexCompact' ? '已复制' : '复制十六进制 (连续)' }}
          </button>
        </div>
      </div>
      <pre class="mono-box hex-wrap">{{ builtHexSpaced }}</pre>

      <div class="sub-title">数据段</div>
      <pre class="mono-box">{{ built.segment }}</pre>
    </template>
  </div>
</template>
