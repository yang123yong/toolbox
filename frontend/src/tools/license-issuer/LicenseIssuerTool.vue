<script setup>
import { computed, reactive, ref, onMounted } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { useToolRunner } from '@/composables/useToolRunner.js'
import { useClipboard } from '@/composables/useClipboard.js'
import { useToast } from '@/composables/useToast.js'
import { useLicense } from '@/composables/useLicense.js'

const props = defineProps({
  tool: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['back', 'open-doc'])

const { state: runner, run, silentRun } = useToolRunner('license-issuer')
const { copied, copy } = useClipboard()
const { showToast } = useToast()
const { loadLicenseStatus } = useLicense()

// 表单状态
const form = reactive({
  customer: '某某企业客户',
  machineId: '*',
  isPermanent: true,
  days: 365,
  tier: 'enterprise',
  maxVersion: '*',
  showAdvanced: false,
  keyMode: 'builtin', // 'builtin' | 'custom'
  builtinPublicKey: 'bRvVZb/9v8QhG2Yac8sm+Vu8VoqDSiwKvvi1iXYwf7M=',
  builtinPrivateKey: '8nULY6vtmxxgRtBIVS7mPZzTbc+xf1JRLyp8Zmfj+uVtG9Vlv/2/xCEbZhpzyyb5W7xWioNKLAq++LWJdjB/sw==',
  customPrivateKey: '',
})

// 生成结果
const issueResult = ref(null)
const keygenResult = ref(null)
const localMachineId = ref('')

// 计算预计到期日期
const computedExpireDate = computed(() => {
  if (form.isPermanent) return '永久有效 (Permanent)'
  const d = new Date()
  d.setDate(d.getDate() + Number(form.days || 365))
  return d.toISOString().split('T')[0]
})

// 许可证代码高亮渲染
const highlightedJson = computed(() => {
  if (!issueResult.value?.rawJson) return ''
  const json = issueResult.value.rawJson
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  return json.replace(/("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)/g, (match) => {
    let cls = 'json-number'
    if (/^"/.test(match)) {
      if (/:$/.test(match)) {
        cls = 'json-key'
      } else {
        cls = 'json-string'
      }
    } else if (/true|false/.test(match)) {
      cls = 'json-boolean'
    } else if (/null/.test(match)) {
      cls = 'json-null'
    }
    return `<span class="${cls}">${match}</span>`
  })
})

// 挂载时获取内置公私钥与本机机器码
onMounted(async () => {
  try {
    const res = await silentRun({ action: 'get-builtin-key' })
    if (res) {
      if (res.machineId) localMachineId.value = res.machineId
      if (res.publicKey) form.builtinPublicKey = res.publicKey
      if (res.privateKey) form.builtinPrivateKey = res.privateKey
    }
  } catch (e) {
    try {
      const res = await silentRun({ action: 'get-current-machine' })
      if (res?.machineId) localMachineId.value = res.machineId
    } catch (_) {}
  }
})

function fillLocalMachineId() {
  if (localMachineId.value) {
    form.machineId = localMachineId.value
    showToast('已填入本机机器码', 'info')
  } else {
    showToast('未能读取到本机机器码', 'warn')
  }
}

function fillWildcard() {
  form.machineId = '*'
  showToast('已设为通用授权 (*)', 'info')
}

function setDaysPreset(days) {
  form.isPermanent = false
  form.days = days
}

// 签发许可证
async function handleIssue() {
  const signingKey = form.keyMode === 'builtin'
    ? '' // 留空则后端自动使用内置配对官方主私钥
    : form.customPrivateKey.trim()

  const payload = {
    action: 'issue',
    customer: form.customer.trim() || '商业授权用户',
    machineId: form.machineId.trim() || '*',
    isPermanent: form.isPermanent,
    days: Number(form.days) || 365,
    tier: form.tier,
    maxVersion: form.maxVersion.trim() || '*',
    privateKey: signingKey,
  }

  const res = await run(payload)
  if (res) {
    issueResult.value = res
    showToast('许可证签发成功！', 'success')
  }
}

// 生成密钥对
async function handleGenerateKeyPair() {
  const res = await silentRun({ action: 'keygen' })
  if (res) {
    keygenResult.value = res
    form.customPrivateKey = res.privateKey
    form.keyMode = 'custom'
    showToast('全新 Ed25519 密钥对已生成', 'success')
  }
}

// 复制授权代码
function handleCopyLic() {
  if (!issueResult.value?.rawJson) return
  copy(issueResult.value.rawJson)
  showToast('授权文件代码已复制到剪贴板', 'success')
}

// 下载保存 .lic 文件
async function handleDownloadLic() {
  if (!issueResult.value?.rawJson) return

  const defaultName = `${(form.customer || 'license').replace(/[\s\\/:*?"<>|]+/g, '_')}.lic`

  try {
    // 优先尝试调用后端原生系统保存文件对话框
    const res = await silentRun({
      action: 'save-file',
      licContent: issueResult.value.rawJson,
      fileName: defaultName,
    })

    if (res?.cancelled) {
      return
    }

    if (res?.path) {
      showToast(`已成功保存至: ${res.fileName}`, 'success')
      return
    }
  } catch (e) {
    // 降级为浏览器 Blob 下载
  }

  // 浏览器原生下载兜底
  try {
    const blob = new Blob([issueResult.value.rawJson], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = defaultName
    a.click()
    URL.revokeObjectURL(url)
    showToast(`已下载 ${defaultName}`, 'success')
  } catch (err) {
    showToast('下载文件失败，请尝试复制授权代码', 'error')
  }
}

// 一键应用并激活当前本机
async function handleApplyToSelf() {
  if (!issueResult.value?.rawJson) return
  try {
    await silentRun({
      action: 'apply-to-self',
      licContent: issueResult.value.rawJson,
    })
    await loadLicenseStatus()
    showToast('已成功将生成的许可证应用并激活当前本机！', 'success')
  } catch (e) {
    showToast(`激活失败: ${e?.message || e}`, 'error')
  }
}
</script>

<template>
  <ToolLayout
    :tool="tool"
    @back="emit('back')"
    @open-doc="emit('open-doc', $event)"
  >
    <div class="issuer-workspace">
      <!-- 左栏：签发参数配置表单 -->
      <section class="panel-section form-panel">
        <div class="section-header">
          <div class="header-icon"><IconBase name="shield" :size="16" /></div>
          <div class="header-text">
            <h3>签发参数配置</h3>
            <span class="subtext">设定被授权客户、绑定设备及有效期限</span>
          </div>
        </div>

        <form class="issuer-form" @submit.prevent="handleIssue">
          <!-- 授权主体名称 -->
          <div class="form-group">
            <label class="form-label" for="customer-name">
              <span>被授权客户 / 机构名称</span>
              <span class="required-star">*</span>
            </label>
            <input
              id="customer-name"
              v-model="form.customer"
              type="text"
              class="form-input"
              placeholder="例如：华为技术有限公司、某某研发团队"
              required
            />
          </div>

          <!-- 绑定机器码 -->
          <div class="form-group">
            <div class="label-with-actions">
              <label class="form-label" for="machine-id">
                <span>绑定机器码 (Machine ID)</span>
                <span class="required-star">*</span>
              </label>
              <div class="quick-links">
                <button
                  type="button"
                  class="link-btn"
                  title="填入当前电脑的机器码进行测试"
                  @click="fillLocalMachineId"
                >
                  填入本机机器码
                </button>
                <button
                  type="button"
                  class="link-btn"
                  title="允许该许可证在任意电脑上通用激活"
                  @click="fillWildcard"
                >
                  通用授权 (*)
                </button>
              </div>
            </div>
            <input
              id="machine-id"
              v-model="form.machineId"
              type="text"
              class="form-input monospace"
              placeholder="例如：TBX-C9F8-4787-7F83-80A8 或填 *"
              required
            />
            <span class="input-hint">
              填入客户电脑上的机器码（从软件顶栏或设置中复制）；若填写 <code>*</code> 则不限机器，任何设备均可激活。
            </span>
          </div>

          <!-- 授权有效期限 -->
          <div class="form-group">
            <label class="form-label">授权有效期限</label>
            <div class="radio-tab-group">
              <label class="radio-tab" :class="{ active: form.isPermanent }">
                <input v-model="form.isPermanent" type="radio" :value="true" />
                <span>永久有效 (Permanent)</span>
              </label>
              <label class="radio-tab" :class="{ active: !form.isPermanent }">
                <input v-model="form.isPermanent" type="radio" :value="false" />
                <span>指定有限天数</span>
              </label>
            </div>

            <div v-if="!form.isPermanent" class="days-input-wrapper">
              <div class="days-input-row">
                <input
                  v-model.number="form.days"
                  type="number"
                  min="1"
                  max="3650"
                  class="form-input days-input"
                  placeholder="有效天数"
                />
                <span class="unit-text">天</span>
                <div class="expire-preview">
                  预计到期至：<strong>{{ computedExpireDate }}</strong>
                </div>
              </div>

              <!-- 快捷预设按钮 -->
              <div class="preset-buttons">
                <button type="button" class="preset-btn" @click="setDaysPreset(30)">+30天 (月度)</button>
                <button type="button" class="preset-btn" @click="setDaysPreset(90)">+90天 (季度)</button>
                <button type="button" class="preset-btn" @click="setDaysPreset(180)">+180天 (半年)</button>
                <button type="button" class="preset-btn" @click="setDaysPreset(365)">+1年 (年度)</button>
                <button type="button" class="preset-btn" @click="setDaysPreset(1095)">+3年</button>
              </div>
            </div>
          </div>

          <!-- 授权等级与版本 -->
          <div class="form-row-2">
            <div class="form-group">
              <label class="form-label" for="license-tier">授权版本等级</label>
              <select id="license-tier" v-model="form.tier" class="form-select">
                <option value="enterprise">Enterprise 企业尊享版</option>
                <option value="standard">Standard 商业标准版</option>
                <option value="pro">Professional 专业版</option>
                <option value="trial">Trial 特别试用扩展版</option>
              </select>
            </div>

            <div class="form-group">
              <label class="form-label" for="max-version">软件版本限制</label>
              <input
                id="max-version"
                v-model="form.maxVersion"
                type="text"
                class="form-input"
                placeholder="* 表示不限制软件版本"
              />
            </div>
          </div>

          <!-- 根密钥配置与状态 -->
          <div class="advanced-section">
            <button
              type="button"
              class="advanced-toggle-btn"
              @click="form.showAdvanced = !form.showAdvanced"
            >
              <div class="toggle-left">
                <IconBase :name="form.showAdvanced ? 'chevron-down' : 'chevron'" :size="14" />
                <span>根密钥配置与匹配状态</span>
              </div>
              <span class="key-status-pill" :class="{ 'matched': form.keyMode === 'builtin' }">
                {{ form.keyMode === 'builtin' ? '● 官方主私钥 (已匹配)' : '● 自定义私钥' }}
              </span>
            </button>

            <div v-show="form.showAdvanced" class="advanced-content">
              <!-- 密钥模式选择 -->
              <div class="key-mode-selector">
                <button
                  type="button"
                  class="mode-pill-btn"
                  :class="{ active: form.keyMode === 'builtin' }"
                  @click="form.keyMode = 'builtin'"
                >
                  <IconBase name="shield" :size="13" />
                  <span>官方内置主私钥 (自动配对客户端)</span>
                </button>
                <button
                  type="button"
                  class="mode-pill-btn"
                  :class="{ active: form.keyMode === 'custom' }"
                  @click="form.keyMode = 'custom'"
                >
                  <IconBase name="key" :size="13" />
                  <span>自定义私钥 / 轮换密钥</span>
                </button>
              </div>

              <!-- 官方内置主私钥卡片 -->
              <div v-if="form.keyMode === 'builtin'" class="builtin-key-card">
                <div class="key-match-banner">
                  <span class="banner-dot"></span>
                  <div class="banner-text">
                    <strong>已自动启用与当前客户端程序内置公钥匹配的主私钥</strong>
                    <p>由此私钥签发的许可证可直接在当前程序以及所有官方分发客户端中无缝离线验证、一键激活生效。</p>
                  </div>
                </div>

                <div class="key-item">
                  <div class="key-item-header">
                    <span class="ki-label">客户端内置验签公钥：</span>
                    <button type="button" class="copy-mini-btn" @click="copy(form.builtinPublicKey); showToast('公钥已复制', 'info')">复制</button>
                  </div>
                  <code class="ki-val monospace">{{ form.builtinPublicKey }}</code>
                </div>

                <div class="key-item">
                  <div class="key-item-header">
                    <span class="ki-label">官方签发主私钥 (自动使用)：</span>
                    <button type="button" class="copy-mini-btn" @click="copy(form.builtinPrivateKey); showToast('主私钥已复制', 'info')">复制</button>
                  </div>
                  <code class="ki-val monospace highlight-val">{{ form.builtinPrivateKey }}</code>
                </div>
              </div>

              <!-- 自定义私钥输入 -->
              <div v-else class="custom-key-form">
                <div class="label-with-actions">
                  <label class="form-label" for="custom-key">输入自定义 Ed25519 私钥 (Base64)</label>
                  <div class="quick-links">
                    <button type="button" class="link-btn" @click="handleGenerateKeyPair">生成全新密钥对</button>
                    <button type="button" class="link-btn" @click="form.keyMode = 'builtin'">切回官方主私钥</button>
                  </div>
                </div>
                <textarea
                  id="custom-key"
                  v-model="form.customPrivateKey"
                  class="form-textarea monospace"
                  rows="2"
                  placeholder="粘贴 64 字节 Base64 编码的 Ed25519 私钥..."
                ></textarea>

                <div v-if="keygenResult" class="keygen-info-box">
                  <div class="keygen-title">新生成的 Ed25519 密钥对：</div>
                  <div class="key-field">
                    <span class="k-label">公钥 (需替换客户端程序常量)：</span>
                    <code class="k-val">{{ keygenResult.publicKey }}</code>
                  </div>
                  <div class="key-field">
                    <span class="k-label">私钥 (管理员签发凭证用)：</span>
                    <code class="k-val">{{ keygenResult.privateKey }}</code>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 提交签发按钮 -->
          <div class="form-actions">
            <button
              type="submit"
              class="submit-btn"
              :disabled="runner.running"
            >
              <IconBase name="shield" :size="16" />
              <span>{{ runner.running ? '正在使用 Ed25519 签名...' : '🚀 立即生成并签署许可证' }}</span>
            </button>
          </div>
        </form>
      </section>

      <!-- 右栏：签发成果预览与一键导出 -->
      <section class="panel-section result-panel">
        <div class="section-header">
          <div class="header-icon success-icon"><IconBase name="file" :size="16" /></div>
          <div class="header-text">
            <h3>许可证成果预览</h3>
            <span class="subtext">Ed25519 非对称密码学防伪数字签名凭证</span>
          </div>
        </div>

        <div v-if="issueResult" class="result-content">
          <!-- 凭证概览卡片 -->
          <div class="certificate-badge-card">
            <div class="cert-header">
              <div class="cert-title">
                <IconBase name="shield" :size="18" class="badge-icon" />
                <strong>Toolbox 商业软件使用许可凭证</strong>
              </div>
              <span class="cert-pill">{{ issueResult.tier.toUpperCase() }}</span>
            </div>

            <div class="cert-grid">
              <div class="cert-field">
                <span class="f-name">证书编号</span>
                <span class="f-val monospace highlight">{{ issueResult.licenseId }}</span>
              </div>
              <div class="cert-field">
                <span class="f-name">被授权人</span>
                <span class="f-val strong">{{ issueResult.customer }}</span>
              </div>
              <div class="cert-field">
                <span class="f-name">绑定机器码</span>
                <span class="f-val monospace">
                  {{ issueResult.machineId === '*' ? '不限机器 (通用授权)' : issueResult.machineId }}
                </span>
              </div>
              <div class="cert-field">
                <span class="f-name">有效期限</span>
                <span class="f-val success-val">
                  {{ issueResult.isPermanent ? '永久有效 (Permanent)' : issueResult.expireAt.split('T')[0] }}
                </span>
              </div>
            </div>
          </div>

          <!-- 导出操作条 -->
          <div class="export-actions-bar">
            <button type="button" class="action-btn primary" @click="handleDownloadLic">
              <IconBase name="file" :size="14" />
              <span>下载 .lic 授权文件</span>
            </button>
            <button type="button" class="action-btn" :class="{ copied }" @click="handleCopyLic">
              <IconBase :name="copied ? 'check' : 'copy'" :size="14" />
              <span>{{ copied ? '已复制' : '复制授权代码' }}</span>
            </button>
            <button
              type="button"
              class="action-btn subtle"
              title="将刚刚签发的授权直接应用到本机测试激活"
              @click="handleApplyToSelf"
            >
              <IconBase name="sparkle" :size="14" />
              <span>一键激活当前本机</span>
            </button>
          </div>

          <!-- 授权文件原始 JSON 文本 -->
          <div class="json-preview-wrap">
            <div class="preview-header">
              <span class="preview-title">许可证文件代码 (.lic JSON 格式)</span>
              <span class="tag-sig">Ed25519 数字签名验证通过</span>
            </div>
            <pre class="json-code-box"><code v-html="highlightedJson"></code></pre>
          </div>
        </div>

        <!-- 初始空状态 -->
        <div v-else class="empty-result-state">
          <div class="empty-icon-wrap">
            <IconBase name="shield" :size="36" />
          </div>
          <h4>尚未签发许可证</h4>
          <p>请在左侧配置客户名称、绑定机器码和有效期，点击「立即生成并签署许可证」即可在此查看生成的防伪签名文件并导出。</p>
        </div>
      </section>
    </div>
  </ToolLayout>
</template>

<style scoped>
.issuer-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 16px;
  width: 100%;
  box-sizing: border-box;
}

@media (max-width: 900px) {
  .issuer-workspace {
    grid-template-columns: minmax(0, 1fr);
  }
}

.panel-section {
  min-width: 0;
  background: var(--bg-card, #1c1c24);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 10px;
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  box-sizing: border-box;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border, #2d2d38);
}

.header-icon {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: rgba(59, 130, 246, 0.12);
  color: #3b82f6;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.header-icon.success-icon {
  background: rgba(16, 185, 129, 0.12);
  color: #10b989;
}

.header-text h3 {
  margin: 0;
  font-size: 14.5px;
  font-weight: 600;
  color: var(--text, #f8fafc);
}

.header-text .subtext {
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

/* 表单样式 */
.issuer-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.label-with-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.form-label {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text, #e2e8f0);
  display: flex;
  align-items: center;
  gap: 4px;
}

.required-star {
  color: #ef4444;
}

.quick-links {
  display: flex;
  gap: 8px;
}

.link-btn {
  background: transparent;
  border: none;
  font-size: 11.5px;
  color: #3b82f6;
  cursor: pointer;
  padding: 0;
  transition: all 0.15s;
}

.link-btn:hover {
  text-decoration: underline;
  color: #60a5fa;
}

.form-input,
.form-select,
.form-textarea {
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 6px;
  padding: 8px 12px;
  font-size: 12.5px;
  color: var(--text, #f8fafc);
  outline: none;
  transition: all 0.15s;
  box-sizing: border-box;
  width: 100%;
}

.form-input:focus,
.form-select:focus,
.form-textarea:focus {
  border-color: #3b82f6;
}

.monospace {
  font-family: 'JetBrains Mono', Consolas, Menlo, monospace;
}

.input-hint {
  font-size: 11px;
  color: var(--text-dim, #64748b);
  line-height: 1.4;
}

.input-hint code {
  color: #38bdf8;
  background: rgba(56, 189, 248, 0.1);
  padding: 1px 4px;
  border-radius: 3px;
}

.radio-tab-group {
  display: flex;
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 6px;
  padding: 3px;
  gap: 4px;
}

.radio-tab {
  flex: 1;
  text-align: center;
  padding: 6px 10px;
  font-size: 12px;
  border-radius: 5px;
  cursor: pointer;
  color: var(--text-dim, #94a3b8);
  transition: all 0.15s;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.radio-tab input {
  display: none;
}

.radio-tab.active {
  background: var(--bg-card, #22222e);
  color: #3b82f6;
  font-weight: 500;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
}

.days-input-wrapper {
  margin-top: 6px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.days-input-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.days-input {
  width: 100px;
}

.unit-text {
  font-size: 12px;
  color: var(--text-dim, #94a3b8);
}

.expire-preview {
  margin-left: auto;
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

.expire-preview strong {
  color: #34d399;
}

.preset-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.preset-btn {
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  color: var(--text-dim, #94a3b8);
  font-size: 11px;
  padding: 3px 8px;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s;
}

.preset-btn:hover {
  background: var(--bg-hover, rgba(255, 255, 255, 0.08));
  color: var(--text, #fff);
  border-color: #4b5563;
}

.form-row-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.advanced-section {
  border-top: 1px solid var(--border, #2d2d38);
  padding-top: 10px;
}

.advanced-toggle-btn {
  width: 100%;
  background: transparent;
  border: none;
  color: var(--text-dim, #94a3b8);
  font-size: 12px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 0;
  transition: color 0.15s;
}

.toggle-left {
  display: flex;
  align-items: center;
  gap: 6px;
}

.advanced-toggle-btn:hover {
  color: var(--text, #fff);
}

.key-status-pill {
  font-size: 10.5px;
  padding: 2px 8px;
  border-radius: 999px;
  background: rgba(100, 116, 139, 0.15);
  color: var(--text-dim, #94a3b8);
  font-weight: 500;
}

.key-status-pill.matched {
  background: rgba(16, 185, 129, 0.15);
  color: #10b989;
}

.advanced-content {
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 12px 14px;
  background: var(--bg-surface, #14141a);
  border-radius: 8px;
  border: 1px solid var(--border, #2d2d38);
}

/* 密钥模式切换器 */
.key-mode-selector {
  display: flex;
  gap: 8px;
}

.mode-pill-btn {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  background: var(--bg-card, #1c1c24);
  border: 1px solid var(--border, #2d2d38);
  color: var(--text-dim, #94a3b8);
  font-size: 11.5px;
  padding: 6px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
}

.mode-pill-btn:hover {
  color: var(--text, #f8fafc);
  border-color: #4b5563;
}

.mode-pill-btn.active {
  background: rgba(59, 130, 246, 0.12);
  color: #3b82f6;
  border-color: #3b82f6;
  font-weight: 500;
}

/* 官方内置主私钥卡片 */
.builtin-key-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  background: var(--bg-card, #1c1c24);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 6px;
  padding: 12px;
}

.key-match-banner {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  background: rgba(16, 185, 129, 0.08);
  border: 1px solid rgba(16, 185, 129, 0.2);
  border-radius: 6px;
  padding: 8px 10px;
}

.banner-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #10b989;
  flex-shrink: 0;
  margin-top: 4px;
  box-shadow: 0 0 6px rgba(16, 185, 129, 0.6);
}

.banner-text strong {
  display: block;
  font-size: 12px;
  color: #34d399;
  margin-bottom: 2px;
}

.banner-text p {
  margin: 0;
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
  line-height: 1.4;
}

.key-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.key-item-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.ki-label {
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
}

.copy-mini-btn {
  background: transparent;
  border: none;
  font-size: 11px;
  color: #3b82f6;
  cursor: pointer;
  padding: 0;
}

.copy-mini-btn:hover {
  text-decoration: underline;
}

.ki-val {
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  border-radius: 4px;
  padding: 5px 8px;
  font-size: 11px;
  color: #e2e8f0;
  word-break: break-all;
  user-select: all;
}

.ki-val.highlight-val {
  color: #38bdf8;
  border-color: rgba(56, 189, 248, 0.25);
  background: rgba(56, 189, 248, 0.05);
}

.custom-key-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.keygen-info-box {
  background: #0f0f14;
  border: 1px solid var(--border, #2d2d38);
  border-radius: 6px;
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 11px;
}

.keygen-title {
  color: #34d399;
  font-weight: 500;
}

.key-field {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.k-label {
  color: var(--text-dim, #64748b);
}

.k-val {
  font-family: monospace;
  color: #38bdf8;
  word-break: break-all;
}

.form-actions {
  margin-top: 6px;
}

.submit-btn {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: #3b82f6;
  color: #ffffff;
  border: none;
  font-size: 13.5px;
  font-weight: 600;
  padding: 10px 16px;
  border-radius: 7px;
  cursor: pointer;
  transition: all 0.15s;
}

.submit-btn:hover:not(:disabled) {
  background: #2563eb;
  transform: translateY(-1px);
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* 结果展示样式 */
.result-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.certificate-badge-card {
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.08) 0%, rgba(16, 185, 129, 0.08) 100%);
  border: 1px solid rgba(59, 130, 246, 0.25);
  border-radius: 8px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cert-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.cert-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text, #f8fafc);
}

.badge-icon {
  color: #10b989;
}

.cert-pill {
  font-size: 10.5px;
  font-weight: 600;
  background: #10b989;
  color: #ffffff;
  padding: 2px 8px;
  border-radius: 999px;
  letter-spacing: 0.5px;
}

.cert-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.cert-field {
  display: flex;
  flex-direction: column;
  gap: 2px;
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #282833);
  padding: 8px 10px;
  border-radius: 6px;
}

.f-name {
  font-size: 11px;
  color: var(--text-dim, #94a3b8);
}

.f-val {
  font-size: 12px;
  color: var(--text, #f8fafc);
}

.f-val.highlight {
  color: #38bdf8;
  font-weight: 600;
}

.f-val.strong {
  font-weight: 600;
}

.f-val.success-val {
  color: #34d399;
  font-weight: 600;
}

.export-actions-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  color: var(--text, #e2e8f0);
  font-size: 12px;
  font-weight: 500;
  padding: 7px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s;
}

.action-btn:hover {
  background: var(--bg-hover, rgba(255, 255, 255, 0.08));
  border-color: #4b5563;
}

.action-btn.primary {
  background: #10b989;
  color: #ffffff;
  border-color: #10b989;
}

.action-btn.primary:hover {
  background: #059669;
}

.action-btn.copied {
  background: #3b82f6;
  border-color: #3b82f6;
  color: #fff;
}

.action-btn.subtle {
  background: rgba(59, 130, 246, 0.1);
  color: #60a5fa;
  border-color: rgba(59, 130, 246, 0.25);
}

.action-btn.subtle:hover {
  background: rgba(59, 130, 246, 0.2);
}

.json-preview-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.preview-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--text-dim, #94a3b8);
}

.preview-title {
  font-weight: 500;
}

.tag-sig {
  font-size: 10.5px;
  color: #34d399;
}

/* 许可证 JSON 代码预览框（支持暗黑/浅色模式） */
.json-code-box {
  margin: 0;
  background: #101622;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 8px;
  padding: 14px 16px;
  color: #e2e8f0;
  font-size: 12px;
  line-height: 1.6;
  font-family: var(--font-mono, Consolas, Monaco, monospace);
  max-height: 280px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
  box-shadow: inset 0 1px 3px rgba(0, 0, 0, 0.2);
  transition: all 0.2s ease;
}

:deep(.json-key) {
  color: #38bdf8;
  font-weight: 600;
}

:deep(.json-string) {
  color: #34d399;
}

:deep(.json-number),
:deep(.json-boolean) {
  color: #fbbf24;
}

:deep(.json-null) {
  color: #94a3b8;
}

.empty-result-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 60px 20px;
  gap: 10px;
  color: var(--text-dim, #94a3b8);
}

.empty-icon-wrap {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: var(--bg-surface, #14141a);
  border: 1px solid var(--border, #2d2d38);
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-dim, #64748b);
  margin-bottom: 6px;
}

.empty-result-state h4 {
  margin: 0;
  font-size: 14px;
  color: var(--text, #e2e8f0);
}

.empty-result-state p {
  margin: 0;
  font-size: 12px;
  max-width: 320px;
  line-height: 1.5;
}

/* ==================== 浅色主题专属全套适配 ==================== */
:global(html[data-theme="light"]) .panel-section {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.1) !important;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.04) !important;
}

:global(html[data-theme="light"]) .section-header {
  border-bottom-color: rgba(15, 23, 42, 0.08) !important;
}

:global(html[data-theme="light"]) .header-text h3 {
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .header-text .subtext {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .form-label {
  color: #1e293b !important;
}

:global(html[data-theme="light"]) .form-input,
:global(html[data-theme="light"]) .form-select,
:global(html[data-theme="light"]) .form-textarea {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.15) !important;
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .form-input:focus,
:global(html[data-theme="light"]) .form-select:focus,
:global(html[data-theme="light"]) .form-textarea:focus {
  border-color: #2563eb !important;
  background: #ffffff !important;
  box-shadow: 0 0 0 2px rgba(37, 99, 235, 0.12) !important;
}

:global(html[data-theme="light"]) .radio-tab-group {
  background: #f1f5f9 !important;
  border-color: rgba(15, 23, 42, 0.1) !important;
}

:global(html[data-theme="light"]) .radio-tab {
  color: #475569 !important;
}

:global(html[data-theme="light"]) .radio-tab.active {
  background: #ffffff !important;
  border-color: #2563eb !important;
  color: #2563eb !important;
  box-shadow: 0 1px 3px rgba(37, 99, 235, 0.12) !important;
}

:global(html[data-theme="light"]) .preset-btn {
  background: #f1f5f9 !important;
  border-color: rgba(15, 23, 42, 0.1) !important;
  color: #334155 !important;
}

:global(html[data-theme="light"]) .preset-btn:hover {
  background: #e2e8f0 !important;
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .expire-preview {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .expire-preview strong {
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .advanced-section {
  border-top-color: rgba(15, 23, 42, 0.08) !important;
}

:global(html[data-theme="light"]) .advanced-toggle-btn {
  color: #475569 !important;
}

:global(html[data-theme="light"]) .advanced-toggle-btn:hover {
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .advanced-content {
  background: #f8fafc !important;
  border-color: rgba(15, 23, 42, 0.1) !important;
}

:global(html[data-theme="light"]) .mode-pill-btn {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.12) !important;
  color: #475569 !important;
}

:global(html[data-theme="light"]) .mode-pill-btn.active {
  background: rgba(37, 99, 235, 0.08) !important;
  border-color: #2563eb !important;
  color: #2563eb !important;
}

:global(html[data-theme="light"]) .builtin-key-card {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.1) !important;
}

:global(html[data-theme="light"]) .key-match-banner {
  background: rgba(16, 185, 129, 0.08) !important;
  border-color: rgba(16, 185, 129, 0.22) !important;
}

:global(html[data-theme="light"]) .banner-text strong {
  color: #047857 !important;
}

:global(html[data-theme="light"]) .banner-text p {
  color: #065f46 !important;
}

:global(html[data-theme="light"]) .ki-label {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .ki-val {
  background: #f8fafc !important;
  border-color: rgba(15, 23, 42, 0.12) !important;
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .ki-val.highlight-val {
  color: #1e40af !important;
  border-color: rgba(37, 99, 235, 0.25) !important;
  background: #eff6ff !important;
}

:global(html[data-theme="light"]) .certificate-badge-card {
  background: linear-gradient(135deg, rgba(37, 99, 235, 0.05) 0%, rgba(16, 185, 129, 0.05) 100%) !important;
  border-color: rgba(37, 99, 235, 0.18) !important;
}

:global(html[data-theme="light"]) .cert-title {
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .cert-field {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.08) !important;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03) !important;
}

:global(html[data-theme="light"]) .f-name {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .f-val {
  color: #0f172a !important;
}

:global(html[data-theme="light"]) .action-btn {
  background: #ffffff !important;
  border-color: rgba(15, 23, 42, 0.15) !important;
  color: #0f172a !important;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03) !important;
}

:global(html[data-theme="light"]) .action-btn:hover {
  background: #f8fafc !important;
  border-color: rgba(15, 23, 42, 0.25) !important;
}

:global(html[data-theme="light"]) .action-btn.subtle {
  background: rgba(37, 99, 235, 0.08) !important;
  color: #1d4ed8 !important;
  border-color: rgba(37, 99, 235, 0.2) !important;
}

:global(html[data-theme="light"]) .action-btn.subtle:hover {
  background: rgba(37, 99, 235, 0.15) !important;
}

/* 浅色模式专属代码预览框适配 */
:global(html[data-theme="light"]) .preview-header {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .preview-title {
  color: #334155 !important;
}

:global(html[data-theme="light"]) .json-code-box {
  background: #f8fafc !important;
  border: 1px solid rgba(15, 23, 42, 0.15) !important;
  color: #0f172a !important;
  box-shadow: inset 0 1px 3px rgba(15, 23, 42, 0.04) !important;
}

:global(html[data-theme="light"]) .json-code-box :deep(.json-key) {
  color: #0369a1 !important;
}

:global(html[data-theme="light"]) .json-code-box :deep(.json-string) {
  color: #047857 !important;
}

:global(html[data-theme="light"]) .json-code-box :deep(.json-number),
:global(html[data-theme="light"]) .json-code-box :deep(.json-boolean) {
  color: #b45309 !important;
}

:global(html[data-theme="light"]) .json-code-box :deep(.json-null) {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .empty-result-state {
  color: #64748b !important;
}

:global(html[data-theme="light"]) .empty-icon-wrap {
  background: #f8fafc !important;
  border-color: rgba(15, 23, 42, 0.1) !important;
  color: #94a3b8 !important;
}

:global(html[data-theme="light"]) .empty-result-state h4 {
  color: #1e293b !important;
}
</style>

<style>
/* 授权签发工具全局与浅色主题代码高亮保障 */
html[data-theme="light"] .json-code-box,
body[data-theme="light"] .json-code-box {
  background: #f8fafc !important;
  border: 1px solid rgba(15, 23, 42, 0.16) !important;
  color: #0f172a !important;
  box-shadow: inset 0 1px 3px rgba(15, 23, 42, 0.04) !important;
}

html[data-theme="light"] .json-code-box code {
  color: #0f172a !important;
}

html[data-theme="light"] .json-code-box .json-key {
  color: #0284c7 !important;
  font-weight: 600 !important;
}

html[data-theme="light"] .json-code-box .json-string {
  color: #047857 !important;
}

html[data-theme="light"] .json-code-box .json-number,
html[data-theme="light"] .json-code-box .json-boolean {
  color: #b45309 !important;
}

html[data-theme="light"] .json-code-box .json-null {
  color: #64748b !important;
}
</style>
