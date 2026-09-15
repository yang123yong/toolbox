<script setup>
import {computed, onUnmounted, reactive, watch} from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import {useToolRunner} from '@/composables/useToolRunner.js'
import {ClipboardSetText} from '@wailsjs/runtime/runtime'

// 页面骨架（标题栏 / 操作栏 / 状态栏）与返回、收藏能力由 ToolLayout 统一提供，
// 本组件只保留四个业务面板与自身状态
defineProps({
    tool: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['back', 'open-doc'])

const TABS = [
    {key: 'parse', label: '报文解析'},
    {key: 'build', label: '报文组包'},
    {key: 'crc', label: 'CRC 计算'},
    {key: 'compare', label: '批量对照'},
]

// 示例报文由后端组包逻辑生成：数据段 134 字节 → 长度字段 0134（十进制口径），CRC 为 6B80
const SAMPLE_FRAME = '##0134QN=20260914093000123001;ST=32;CN=2011;PW=123456;MN=91330100TEST0001;Flag=5;CP=&&DataTime=20260914093000;a21001-Rtd=2.1,a21001-Flag=N&&6B80'

// 现场真实报文：数据段 182 字节 → 长度字段 0182（十进制口径），CRC F881
// 作为「ASCII ↔ 十六进制」双向互转的回归样例
const REAL_FRAME = '##0182QN=20260914115500000;ST=22;CN=2051;PW=123456;MN=1440-0028-lwhb-1523;Flag=5;CP=&&DataTime=20260914115500;a05002-Rtd=0.00;a19001-Rtd=21.1;a21005-Rtd=12.20;a21028-Rtd=0.0;BATTERY=22.1&&F881'

// 可选示例报文：编码为十六进制时自动换算为对应的十六进制字符串
const SAMPLE_FRAMES = [
    {key: 'sample', label: '填入示例', frame: SAMPLE_FRAME},
    {key: 'real', label: '填入现场报文', frame: REAL_FRAME},
]

// 报文编码：ASCII 原样解析并额外输出整帧十六进制；十六进制先解码为 ASCII 报文再解析
const ENCODINGS = [
    {key: 'ascii', label: 'ASCII 报文'},
    {key: 'hex', label: '十六进制字符串'},
]

// 批量对照示例：第 1 条合法，第 2 条 CRC 错误，第 3 条长度字段不符，第 4 条缺少包头
const SAMPLE_BATCH = [
    SAMPLE_FRAME,
    SAMPLE_FRAME.slice(0, -4) + '0000',
    '##0010' + SAMPLE_FRAME.slice(6),
    'QN=20260914093000123001;ST=32;CN=2011;MN=91330100TEST0001;Flag=5;CP=&&&&',
].join('\n')

const state = reactive({
    tab: 'parse',
    loading: false,
    error: '',
    copiedKey: '',

    parseInput: '',
    parseEncoding: 'ascii',
    frame: null,

    build: {
        qn: '20260914093000123001',
        st: '32',
        cn: '2011',
        pw: '123456',
        mn: '91330100TEST0001',
        flag: '5',
        cp: 'DataTime=20260914093000;a21001-Rtd=2.1,a21001-Flag=N',
        lengthMode: 'dec',
    },
    built: null,

    crcInput: '',
    crc: null,

    compareInput: '',
    compare: null,
})

// 统一走后端工具调度：工具 ID 与后端 tools.Info.ID 一致
const {state: runner, run} = useToolRunner('hj212')

const OK_TEXT = {
    parse: '解析完成',
    build: '组包完成',
    crc: 'CRC 计算完成',
    compare: '批量对照完成',
}

async function call(action, params = {}) {
    state.loading = true
    state.error = ''
    state.copiedKey = ''

    const result = await run({action, ...params}, OK_TEXT[action] || '完成')
    if (runner.error) {
        state.error = runner.error
    }

    state.loading = false
    return result
}

const doParse = async () => {
    state.frame = await call('parse', {raw: state.parseInput, encoding: state.parseEncoding})
}

const doBuild = async () => {
    state.built = await call('build', {...state.build})
}

const doCRC = async () => {
    state.crc = await call('crc', {text: state.crcInput})
}

const doCompare = async () => {
    state.compare = await call('compare', {raw: state.compareInput})
}

// 复制反馈按来源区分（同一时刻只提示最近一次复制）
let copyTimer = null

async function copyText(text, key = 'default') {
    if (!text) {
        return
    }
    try {
        await ClipboardSetText(text)
        state.copiedKey = key
        if (copyTimer) {
            clearTimeout(copyTimer)
        }
        copyTimer = setTimeout(() => {
            state.copiedKey = ''
        }, 1800)
    } catch (e) {
        state.error = '复制失败：' + String(e)
    }
}

onUnmounted(() => {
    if (copyTimer) {
        clearTimeout(copyTimer)
    }
})

// toHex 把 ASCII 报文换算为连续大写十六进制字符串（与后端输出格式一致）
function toHex(text) {
    return Array.from(new TextEncoder().encode(text), (b) => b.toString(16).padStart(2, '0')).join('').toUpperCase()
}

// fillParseSample 按当前编码填充示例报文，避免示例内容与所选编码不匹配
function fillParseSample(frame) {
    state.parseInput = state.parseEncoding === 'hex' ? toHex(frame) : frame
}

// 切换编码时若输入框内容恰为内置示例，则同步换算，便于直接对照两种编码的结果
watch(() => state.parseEncoding, (encoding) => {
    state.frame = null
    const matched = SAMPLE_FRAMES.find((item) => item.frame === state.parseInput || toHex(item.frame) === state.parseInput)
    if (matched) {
        state.parseInput = encoding === 'hex' ? toHex(matched.frame) : matched.frame
    }
})

// formBlock 给出「编码选择」对应的额外输出（由后端 formRole 指定优先呈现哪一种形态）：
// hex 展示整帧十六进制字符串；decoded 展示还原后的完整报文；raw 仅回显输入原文供核对
const FORM_BLOCKS = {
    hex: {title: '整帧十六进制字符串', field: 'hexFrame'},
    decoded: {title: '还原后的完整报文（由十六进制解码）', field: 'asciiFrame'},
    raw: {title: '输入原文（未能按所选编码处理，仅供核对）', field: 'asciiFrame'},
}

const formBlock = computed(() => {
    const frame = state.frame
    if (!frame) {
        return null
    }
    const block = FORM_BLOCKS[frame.formRole] || FORM_BLOCKS.hex
    const text = frame[block.field]
    if (!text) {
        return null
    }
    return {title: block.title, text, key: block.field}
})

function resetParse() {
    state.parseInput = ''
    state.frame = null
}

// pad4 把字节数写作 4 位十进制（本工具的标准长度字段口径）
function pad4(len) {
    return String(len).padStart(4, '0')
}

// lengthDesc 描述报文中长度字段的写法与数据段字节数的对应情况。
// 标准口径：长度字段为数据段字节数的十进制写法、固定 4 位左补 0；
// 十六进制为历史写法，仅作兼容识别提示。
function lengthDesc(frame) {
    if (frame.lengthMode === 'dec') {
        return `十进制口径（标准），${frame.declaredLen} 字节`
    }
    if (frame.lengthMode === 'hex') {
        return `历史十六进制写法，${frame.declaredLen} 字节（按标准应写作 ${pad4(frame.actualLen)}）`
    }
    const dec = frame.declaredDec ? `${frame.declaredDec} 字节` : '无法解读'
    const hex = frame.declaredHex ? `${frame.declaredHex} 字节` : '无法解读'
    return `未匹配（按十进制 ${dec} / 按历史十六进制 ${hex}）`
}
</script>

<template>
  <ToolLayout
      :elapsed="runner.elapsed"
      :status="runner.statusText"
      :status-level="runner.status"
      :tool="tool"
      @back="emit('back')"
      @open-doc="emit('open-doc', $event)"
  >
    <!-- C 段：四个业务面板的切换栏 -->
    <template #toolbar>
      <button v-for="tab in TABS" :key="tab.key" type="button" class="tab"
              :class="{active: state.tab === tab.key}" @click="state.tab = tab.key">
        {{ tab.label }}
      </button>
    </template>

    <p v-if="state.error" class="tip tip-error">{{ state.error }}</p>

    <!-- 报文解析 -->
    <div v-if="state.tab === 'parse'" class="panel">
      <div class="tool-toolbar">
        <label>
          <span>报文编码</span>
          <select v-model="state.parseEncoding">
            <option v-for="enc in ENCODINGS" :key="enc.key" :value="enc.key">{{ enc.label }}</option>
          </select>
        </label>
        <button :disabled="state.loading" type="button" @click="doParse">解析</button>
        <button v-for="item in SAMPLE_FRAMES" :key="item.key" class="ghost" type="button"
                @click="fillParseSample(item.frame)">
          {{ item.label }}
        </button>
        <button class="ghost" type="button" @click="resetParse">清空</button>
      </div>

      <label class="tool-field compact">
        <span v-if="state.parseEncoding === 'hex'">
          十六进制字符串（每字节 2 位，空格 / 冒号 / 连字符 / 换行等分隔符自动忽略）
        </span>
        <span v-else>报文（可直接粘贴完整通讯包，含包头 ## 与包尾 CRLF；长度字段为数据段字节数的十进制写法）</span>
        <textarea v-model="state.parseInput"
                  :placeholder="state.parseEncoding === 'hex'
                    ? '232330313334514E3D...（粘贴整帧十六进制字符串）'
                    : '##0134QN=...;ST=32;CN=2011;MN=...;Flag=5;CP=&&...&&6B80'"
                  spellcheck="false"></textarea>
      </label>

      <template v-if="state.frame">
        <p v-if="state.frame.valid" class="tip tip-ok">
          解析通过：拆解出 {{ state.frame.fields.length }} 个字段、{{ state.frame.cpItems.length }} 个数据区参数，CRC 与长度字段（按 4 位十进制口径）均一致
        </p>
        <p v-else class="tip tip-error">
          解析发现问题：{{ state.frame.errors.join('；') }}
        </p>

        <template v-if="formBlock">
          <div class="sub-title block-head">
            <span>{{ formBlock.title }}</span>
            <button class="ghost small" type="button" @click="copyText(formBlock.text, formBlock.key)">
              {{ state.copiedKey === formBlock.key ? '已复制' : '复制' }}
            </button>
          </div>
          <pre class="mono-box">{{ formBlock.text }}</pre>
        </template>

        <template v-if="state.frame.header">
          <div class="kv-grid">
            <div class="kv-item">
              <span class="kv-label">输入编码</span>
              <span class="kv-value">{{ state.frame.inputEncoding === 'hex' ? '十六进制字符串' : 'ASCII 报文' }}</span>
            </div>
            <div class="kv-item">
              <span class="kv-label">整帧字节数</span>
              <span class="kv-value">{{ state.frame.frameBytes }} 字节{{ state.frame.hasCrlf ? '（含包尾 CRLF）' : '（不含 CRLF）' }}</span>
            </div>
          <div class="kv-item"><span class="kv-label">包头</span><span class="kv-value">{{ state.frame.header || '—' }}</span></div>
          <div class="kv-item"><span class="kv-label">长度字段</span><span class="kv-value">{{ state.frame.lenField }}（{{ lengthDesc(state.frame) }}）</span></div>
          <div class="kv-item"><span class="kv-label">数据段实际长度</span><span class="kv-value">{{ state.frame.actualLen }} 字节</span></div>
          <div class="kv-item"><span class="kv-label">报文中 CRC</span><span class="kv-value">{{ state.frame.crcField }}</span></div>
          <div class="kv-item"><span class="kv-label">计算所得 CRC</span><span class="kv-value">{{ state.frame.crcExpect || '—' }}</span></div>
          <div class="kv-item">
            <span class="kv-label">CRC 校验</span>
            <span class="kv-value">
              <span class="badge" :class="state.frame.crcOk ? 'badge-ok' : 'badge-error'">
                {{ state.frame.crcOk ? '一致' : '不一致' }}
              </span>
            </span>
          </div>
        </div>

        <p v-if="state.frame.crcHint" class="tip tip-warn">{{ state.frame.crcHint }}</p>
        <p v-for="(warn, i) in state.frame.warnings" :key="'w' + i" class="tip tip-warn">{{ warn }}</p>

        <div class="sub-title">数据段字段拆解</div>
        <div class="table-wrap">
          <table class="data-table">
            <thead>
            <tr>
              <th style="width: 90px;">字段</th>
              <th style="width: 34%;">值</th>
              <th>说明</th>
            </tr>
            </thead>
            <tbody>
            <tr v-for="field in state.frame.fields" :key="field.key">
              <td class="mono">{{ field.key }}</td>
              <td class="mono">{{ field.value }}</td>
              <td>{{ field.note || '非标准字段' }}</td>
            </tr>
            </tbody>
          </table>
        </div>

        <template v-if="state.frame.cpItems.length">
          <div class="sub-title">CP 数据区参数</div>
          <div class="table-wrap">
            <table class="data-table">
              <thead>
              <tr>
                <th style="width: 40%;">参数</th>
                <th>值</th>
              </tr>
              </thead>
              <tbody>
              <tr v-for="(item, i) in state.frame.cpItems" :key="'cp' + i">
                <td class="mono">{{ item.key }}</td>
                <td class="mono">{{ item.value }}</td>
              </tr>
              </tbody>
            </table>
          </div>
        </template>

        <div class="sub-title">数据段原文</div>
        <pre class="mono-box">{{ state.frame.segment }}</pre>
        </template>
      </template>
    </div>

    <!-- 报文组包 -->
    <div v-if="state.tab === 'build'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="doBuild">生成报文</button>
        <button v-if="state.built" class="ghost" type="button" @click="copyText(state.built.frame, 'build')">复制报文</button>
        <span v-if="state.copiedKey === 'build'" class="tip-ok">已复制到剪贴板</span>
      </div>

      <div class="form-grid">
        <label>
          <span>QN 请求编号</span>
          <input v-model="state.build.qn" spellcheck="false"/>
        </label>
        <label>
          <span>ST 系统编码</span>
          <input v-model="state.build.st" spellcheck="false"/>
        </label>
        <label>
          <span>CN 命令编码</span>
          <input v-model="state.build.cn" spellcheck="false"/>
        </label>
        <label>
          <span>PW 访问密码（可空）</span>
          <input v-model="state.build.pw" spellcheck="false"/>
        </label>
        <label>
          <span>MN 设备唯一标识</span>
          <input v-model="state.build.mn" spellcheck="false"/>
        </label>
        <label>
          <span>Flag 标志位（可空）</span>
          <input v-model="state.build.flag" spellcheck="false"/>
        </label>
        <label>
          <span>长度字段写法</span>
          <select v-model="state.build.lengthMode">
            <option value="dec">十进制（默认，数据段字节数固定 4 位左补 0）</option>
            <option value="hex">十六进制（历史写法，仅兼容旧设备）</option>
          </select>
        </label>
        <label class="full">
          <span>CP 数据区（无需填写外层 &amp;&amp;，自动补齐）</span>
          <textarea v-model="state.build.cp" spellcheck="false"
                    placeholder="DataTime=20260914093000;a21001-Rtd=2.1,a21001-Flag=N"></textarea>
        </label>
      </div>

      <template v-if="state.built">
        <div class="kv-grid">
          <div class="kv-item"><span class="kv-label">数据段长度</span><span class="kv-value">{{ state.built.declaredLen }} 字节</span></div>
          <div class="kv-item">
            <span class="kv-label">长度字段</span>
            <span class="kv-value">{{ state.built.lenField }}（{{ state.built.lengthMode === 'hex' ? '历史十六进制写法' : '十进制写法' }}）</span>
          </div>
          <div class="kv-item"><span class="kv-label">CRC16</span><span class="kv-value">{{ state.built.crc }}</span></div>
        </div>
        <p v-for="(warn, i) in state.built.warnings" :key="'bw' + i" class="tip tip-warn">{{ warn }}</p>

        <div class="sub-title">生成的完整报文（含包尾 CRLF）</div>
        <pre class="mono-box">{{ state.built.frame }}</pre>

        <div class="sub-title">数据段</div>
        <pre class="mono-box">{{ state.built.segment }}</pre>
      </template>
    </div>

    <!-- CRC 计算 -->
    <div v-if="state.tab === 'crc'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="doCRC">计算 CRC16</button>
        <button class="ghost" type="button" @click="state.crcInput = SAMPLE_FRAME">填入示例报文</button>
        <button class="ghost" type="button" @click="state.crcInput = '123456789'">填入校验向量</button>
      </div>

      <label class="tool-field compact">
        <span>输入文本；若以 ## 开头则识别为完整通讯包，自动拆出数据段计算并核对报文自带 CRC</span>
        <textarea v-model="state.crcInput" placeholder="123456789 或 ##0134QN=...&&6B80" spellcheck="false"></textarea>
      </label>

      <template v-if="state.crc">
        <p v-if="state.crc.isFrame" class="tip" :class="state.crc.frameOk ? 'tip-ok' : 'tip-error'">
          {{ state.crc.frameOk
            ? `报文自带 CRC ${state.crc.frameCrc} 与数据段计算结果一致`
            : `报文自带 CRC ${state.crc.frameCrc} 与数据段计算结果 ${state.crc.crcField} 不一致` }}
        </p>

        <div class="kv-grid">
          <div class="kv-item"><span class="kv-label">CRC16（十六进制）</span><span class="kv-value">{{ state.crc.crcField }}</span></div>
          <div class="kv-item"><span class="kv-label">CRC16（十进制）</span><span class="kv-value">{{ state.crc.crc }}</span></div>
          <div class="kv-item"><span class="kv-label">参与计算字节数</span><span class="kv-value">{{ state.crc.bytes }}</span></div>
          <div v-if="state.crc.isFrame" class="kv-item"><span class="kv-label">「长度字段+数据段」范围 CRC</span><span class="kv-value">{{ state.crc.fullCrc }}</span></div>
        </div>

        <template v-if="state.crc.isFrame">
          <div class="sub-title">参与计算的数据段</div>
          <pre class="mono-box">{{ state.crc.segment }}</pre>
        </template>
      </template>
    </div>

    <!-- 批量对照 -->
    <div v-if="state.tab === 'compare'" class="panel">
      <div class="tool-toolbar">
        <button :disabled="state.loading" type="button" @click="doCompare">开始对照</button>
        <button class="ghost" type="button" @click="state.compareInput = SAMPLE_BATCH">填入示例</button>
        <button class="ghost" type="button" @click="state.compareInput = ''; state.compare = null">清空</button>
      </div>

      <label class="tool-field compact">
        <span>报文列表（每行一条完整通讯包，空行自动忽略）</span>
        <textarea v-model="state.compareInput" spellcheck="false"
                  placeholder="##0134QN=...;ST=32;CN=2011;MN=...;Flag=5;CP=&&...&&6B80"></textarea>
      </label>

      <template v-if="state.compare">
        <p class="tip" :class="state.compare.failed ? 'tip-warn' : 'tip-ok'">
          共 {{ state.compare.total }} 条：通过 {{ state.compare.passed }} 条，失败 {{ state.compare.failed }} 条
        </p>

        <div class="table-wrap">
          <table class="data-table">
            <thead>
            <tr>
              <th style="width: 48px;">行</th>
              <th style="width: 76px;">结果</th>
              <th>QN</th>
              <th>ST</th>
              <th>CN</th>
              <th>MN</th>
              <th>Flag</th>
              <th style="width: 150px;">长度字段（写法）/ 实际</th>
              <th style="width: 110px;">CRC / 计算值</th>
              <th style="width: 26%;">错误原因</th>
            </tr>
            </thead>
            <tbody>
            <tr v-for="item in state.compare.items" :key="item.line">
              <td>{{ item.line }}</td>
              <td>
                <span class="badge" :class="item.valid ? 'badge-ok' : 'badge-error'">
                  {{ item.valid ? '通过' : '失败' }}
                </span>
              </td>
              <td class="mono">{{ item.qn || '—' }}</td>
              <td class="mono">{{ item.st || '—' }}</td>
              <td class="mono">{{ item.cn || '—' }}</td>
              <td class="mono">{{ item.mn || '—' }}</td>
              <td class="mono">{{ item.flag || '—' }}</td>
              <td class="mono">
                {{ item.lenField || '—' }}
                <span v-if="item.lengthMode === 'dec'">（十进制）</span>
                <span v-else-if="item.lengthMode === 'hex'">（历史十六进制）</span>
                <span v-else>（未匹配）</span>
                / {{ item.actualLen }} 字节
              </td>
              <td class="mono">
                {{ item.crcField || '—' }}
                <template v-if="!item.crcOk && item.crcExpect"> / {{ item.crcExpect }}</template>
              </td>
              <td class="reason">
                {{ item.reason || '—' }}
                <span v-for="(warn, i) in item.warnings" :key="'cw' + i" class="warn-inline">{{ warn }}</span>
              </td>
            </tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>
  </ToolLayout>
</template>
