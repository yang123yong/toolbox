<script setup>
import { onMounted, reactive, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run } = useToolRunner('crypto-hash')
const { copy } = useClipboard()

const state = reactive({
  inputText: '123456',
  hmacKey: 'secret',
})

const result = ref(null)
const copyToast = ref('')

async function calcHashes() {
  runner.running = true
  runner.status = 'running'
  runner.statusText = '正在计算哈希及编解码...'

  try {
    const res = await run({
      action: 'calc',
      text: state.inputText,
      hmacKey: state.hmacKey,
    })
    if (res) {
      result.value = res
      runner.running = false
      runner.status = 'ok'
      runner.statusText = '哈希计算完成'
    }
  } catch (e) {
    runner.running = false
    runner.status = 'error'
    runner.statusText = `计算异常: ${e?.message || e}`
  }
}

function fillExample() {
  state.inputText = 'Hello Antigravity Toolbox! 123456'
  state.hmacKey = 'my_secret_key_123'
  calcHashes()
}

function clearAll() {
  state.inputText = ''
  state.hmacKey = ''
  calcHashes()
}

async function handleCopy(text, label = '内容') {
  if (!text) return
  const ok = await copy(String(text))
  if (ok) {
    copyToast.value = `已成功复制 ${label} 到剪贴板`
    setTimeout(() => {
      copyToast.value = ''
    }, 1800)
  }
}

watch([() => state.inputText, () => state.hmacKey], () => {
  calcHashes()
})

onMounted(() => {
  calcHashes()
})
</script>

<template>
  <ToolLayout
    :tool="tool"
    :status="runner.statusText"
    :status-level="runner.status"
    :elapsed="runner.elapsed"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
    @run="calcHashes"
  >
    <template #toolbar>
      <div class="crypto-toolbar">
        <div class="toolbar-left">
          <button class="btn-primary" type="button" :disabled="runner.running" @click="calcHashes">
            ⚡ 计算哈希与编解码
          </button>
          <button class="ghost small" type="button" @click="fillExample">填入示例</button>
          <button class="ghost small" type="button" @click="clearAll">清空</button>
        </div>
      </div>
    </template>

    <div class="crypto-container">
      <!-- Toast 提示 -->
      <transition name="toast-fade">
        <div v-if="copyToast" class="copy-toast-tip">
          ✓ {{ copyToast }}
        </div>
      </transition>

      <!-- 输入控制卡片 -->
      <div class="card-box">
        <div class="card-head">
          <div class="card-title">
            <span class="card-icon">📝</span>
            <span>输入明文文本 & HMAC 密钥</span>
          </div>
        </div>

        <div class="card-body">
          <div class="input-group">
            <label class="field-label">待计算明文 (Text)：</label>
            <textarea
              v-model="state.inputText"
              class="crypto-textarea"
              placeholder="请输入待计算哈希或编解码的明文文本..."
              rows="3"
            ></textarea>
          </div>

          <div class="input-row">
            <label class="field-label">HMAC Key (可选密钥)：</label>
            <input
              v-model="state.hmacKey"
              type="text"
              class="hmac-input"
              placeholder="用于 HMAC-SHA256 的密钥..."
            />
          </div>
        </div>
      </div>

      <!-- 哈希计算结果展示区 -->
      <template v-if="result">
        <!-- 1. MD5 系列 -->
        <div class="card-box">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">🔑</span>
              <span>MD5 哈希摘要</span>
            </div>
          </div>
          <div class="card-body">
            <div class="result-list">
              <div class="res-row">
                <span class="res-name">MD5 (32位小写)</span>
                <span class="res-val font-mono highlight">{{ result.md5 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.md5, 'MD5 32位小写')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">MD5 (32位大写)</span>
                <span class="res-val font-mono">{{ result.md5Upper }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.md5Upper, 'MD5 32位大写')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">MD5 (16位中间)</span>
                <span class="res-val font-mono">{{ result.md516 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.md516, 'MD5 16位')">复制</button>
              </div>
            </div>
          </div>
        </div>

        <!-- 2. SHA & HMAC 系列 -->
        <div class="card-box">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">🛡️</span>
              <span>SHA & HMAC 安全哈希算法</span>
            </div>
          </div>
          <div class="card-body">
            <div class="result-list">
              <div class="res-row">
                <span class="res-name">SHA-1</span>
                <span class="res-val font-mono">{{ result.sha1 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.sha1, 'SHA-1')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">SHA-256</span>
                <span class="res-val font-mono highlight">{{ result.sha256 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.sha256, 'SHA-256')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">SHA-512</span>
                <span class="res-val font-mono long-str">{{ result.sha512 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.sha512, 'SHA-512')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">HMAC-SHA256</span>
                <span class="res-val font-mono highlight">{{ result.hmacSha256 }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.hmacSha256, 'HMAC-SHA256')">复制</button>
              </div>
            </div>
          </div>
        </div>

        <!-- 3. Base64 / URL / Hex 编解码 -->
        <div class="card-box">
          <div class="card-head">
            <div class="card-title">
              <span class="card-icon">🔤</span>
              <span>Base64 / URL / Hex 编解码</span>
            </div>
          </div>
          <div class="card-body">
            <div class="result-list">
              <div class="res-row">
                <span class="res-name">Base64 编码</span>
                <span class="res-val font-mono highlight">{{ result.base64Encode }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.base64Encode, 'Base64 编码')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">Base64 解码</span>
                <span v-if="result.base64Decode" class="res-val font-mono">{{ result.base64Decode }}</span>
                <span v-else class="res-val text-dim">{{ result.base64Err || '未识别到有效 Base64 格式' }}</span>
                <button v-if="result.base64Decode" class="copy-btn" type="button" @click="handleCopy(result.base64Decode, 'Base64 解码文本')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">URL 编码</span>
                <span class="res-val font-mono">{{ result.urlEncode }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.urlEncode, 'URL 编码')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">URL 解码</span>
                <span class="res-val font-mono">{{ result.urlDecode }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.urlDecode, 'URL 解码')">复制</button>
              </div>

              <div class="res-row">
                <span class="res-name">Hex 十六进制</span>
                <span class="res-val font-mono">{{ result.hexEncode }}</span>
                <button class="copy-btn" type="button" @click="handleCopy(result.hexEncode, 'Hex 十六进制')">复制</button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>
  </ToolLayout>
</template>

<style scoped>
.crypto-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.btn-primary {
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
  color: #fff;
  border: none;
  padding: 6px 16px;
  border-radius: 6px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: 0 2px 6px rgba(24, 144, 255, 0.3);
  transition: all 0.2s ease;
}

.btn-primary:hover:not(:disabled) {
  background: linear-gradient(135deg, #40a9ff 0%, #1890ff 100%);
}

.crypto-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-top: 12px;
  position: relative;
}

.card-box {
  background: var(--bg-card, #16202c);
  border: 1px solid var(--border-color, #2a384b);
  border-radius: 8px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.card-head {
  padding: 12px 16px;
  background: var(--bg-header, #192333);
  border-bottom: 1px solid var(--border-color, #2a384b);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 600;
  color: #f1f5f9;
}

.card-icon { font-size: 16px; }

.card-body {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.input-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.input-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.field-label {
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
  font-weight: 500;
}

.crypto-textarea {
  background: var(--bg-input, #0f172a);
  border: 1px solid var(--border-color, #2d3e52);
  color: #f1f5f9;
  font-size: 13.5px;
  padding: 10px;
  border-radius: 6px;
  box-sizing: border-box;
  font-family: Consolas, Monaco, monospace;
  outline: none;
  resize: vertical;
  line-height: 1.5;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.crypto-textarea:focus, .hmac-input:focus {
  border-color: #38bdf8;
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.2);
}

.hmac-input {
  background: var(--bg-input, #0f172a);
  border: 1px solid var(--border-color, #2d3e52);
  color: #f1f5f9;
  font-size: 13px;
  padding: 6px 12px;
  border-radius: 6px;
  flex: 1;
  font-family: monospace, sans-serif;
  outline: none;
}

.result-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.res-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid var(--border-color, #243447);
  padding: 10px 14px;
  border-radius: 6px;
}

.res-name {
  font-size: 13px;
  color: var(--text-dim, #94a3b8);
  width: 140px;
  flex-shrink: 0;
  font-weight: 500;
}

.res-val {
  font-size: 13.5px;
  color: #f1f5f9;
  flex: 1;
  word-break: break-all;
}

.res-val.highlight {
  color: #38bdf8;
  font-weight: 600;
}

.res-val.long-str {
  font-size: 12px;
}

.res-val.text-dim {
  color: #64748b;
  font-style: italic;
}

.copy-btn {
  background: transparent;
  border: 1px solid var(--border-color, #334155);
  color: #38bdf8;
  padding: 3px 10px;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s ease;
  flex-shrink: 0;
}

.copy-btn:hover {
  background: rgba(56, 189, 248, 0.15);
  border-color: #38bdf8;
}

.font-mono {
  font-family: Consolas, Monaco, monospace;
}

.copy-toast-tip {
  position: absolute;
  top: 0;
  right: 12px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #ffffff;
  padding: 8px 18px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 6px 20px rgba(16, 185, 129, 0.4);
  z-index: 2500;
}

.toast-fade-enter-active, .toast-fade-leave-active {
  transition: all 0.3s ease;
}
.toast-fade-enter-from, .toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-12px);
}
</style>
