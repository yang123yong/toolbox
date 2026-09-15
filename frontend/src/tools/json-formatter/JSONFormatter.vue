<script setup>
import {computed, reactive} from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import {useToolRunner} from '@/composables/useToolRunner.js'

// 工具页只负责业务参数与展示，页面骨架、状态栏、复制/清空统一由 ToolLayout 提供
defineProps({
    tool: {
        type: Object,
        required: true,
    },
})

const emit = defineEmits(['back', 'open-doc'])

const SAMPLE = '{"name":"toolbox","stack":["go","wails","vite"],"version":1,"nested":{"enable":true}}'

const state = reactive({
    input: '',
    indent: 2,
})

// 通过统一的 RunTool 调度后端工具模块：ID 与后端 tools.Info.ID 一致
const {state: runner, run} = useToolRunner('json-formatter')

const output = computed(() => runner.result?.output ?? '')

async function exec(mode) {
    const result = await run({
        input: state.input,
        indent: Number(state.indent),
        mode,
    })

    if (result) {
        runner.statusText = `${mode === 'compact' ? '压缩' : '格式化'}成功，输出 ${result.bytes ?? 0} 字节`
    }
}

function fillSample() {
    state.input = SAMPLE
}

// 清空输入与输出（原工具行为保持一致）
function clearAll() {
    state.input = ''
    runner.result = null
    runner.status = 'idle'
    runner.statusText = '就绪'
    runner.error = ''
}
</script>

<template>
  <ToolLayout
      :elapsed="runner.elapsed"
      :output-text="output"
      output-label="输出"
      :status="runner.statusText"
      :status-level="runner.status"
      :tool="tool"
      @back="emit('back')"
      @clear="clearAll"
      @open-doc="emit('open-doc', $event)"
      @run="exec('format')"
  >
    <template #toolbar>
      <label class="inline-field">
        缩进
        <select v-model.number="state.indent">
          <option :value="2">2 空格</option>
          <option :value="4">4 空格</option>
        </select>
      </label>
      <button :disabled="runner.running" type="button" @click="exec('format')">格式化</button>
      <button :disabled="runner.running" type="button" @click="exec('compact')">压缩</button>
      <button class="ghost" type="button" @click="fillSample">填入示例</button>
    </template>

    <template #input>
      <label class="tool-field">
        <span>输入（粘贴待处理的 JSON 文本）</span>
        <textarea v-model="state.input" placeholder="在此粘贴 JSON 文本..." spellcheck="false"></textarea>
      </label>
    </template>

    <template #output>
      <textarea
          :value="output"
          placeholder="处理结果将显示在这里"
          readonly
          spellcheck="false"
      ></textarea>
    </template>
  </ToolLayout>
</template>
