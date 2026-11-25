<!-- IssuerKeyConfig.vue: 授权签发工具根密钥配置、官方主私钥配对与Ed25519密钥对生成折叠面板组件 -->
<script setup>
import IconBase from '@/components/IconBase.vue'
import { useToast } from '@/composables/useToast.js'

const props = defineProps({
  form: {
    type: Object,
    required: true,
  },
  keygenResult: {
    type: Object,
    default: null,
  },
  handleGenerateKeyPair: {
    type: Function,
    required: true,
  },
  copy: {
    type: Function,
    required: true,
  },
})

const { showToast } = useToast()

function copyPublicKey() {
  if (!props.form.builtinPublicKey) return
  props.copy(props.form.builtinPublicKey, '内置公钥已复制')
}

function copyPrivateKey() {
  if (!props.form.builtinPrivateKey) return
  props.copy(props.form.builtinPrivateKey, '内置主私钥已复制')
}

function copyKeyValue(value, label) {
  if (!value) return
  props.copy(value, `${label}已复制`)
}
</script>

<template>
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
        <span class="pill-dot"></span>
        <span>{{ form.keyMode === 'builtin' ? '官方主私钥 (已匹配)' : '自定义私钥' }}</span>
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
            <button
              v-if="form.builtinPublicKey"
              type="button"
              class="copy-mini-btn"
              @click="copyPublicKey"
            >
              复制
            </button>
          </div>
          <code class="ki-val monospace">{{ form.builtinPublicKey || '（由桌面端后端运行后自动读取）' }}</code>
        </div>

        <div class="key-item">
          <div class="key-item-header">
            <span class="ki-label">官方签发主私钥 (自动使用)：</span>
            <button
              v-if="form.builtinPrivateKey"
              type="button"
              class="copy-mini-btn"
              @click="copyPrivateKey"
            >
              复制
            </button>
          </div>
          <code class="ki-val monospace highlight-val">{{ form.builtinPrivateKey || '（由桌面端后端运行后自动读取）' }}</code>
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
            <div class="key-item-header">
              <span class="k-label">公钥 (需替换客户端程序常量)：</span>
              <button
                type="button"
                class="copy-mini-btn"
                @click="copyKeyValue(keygenResult.publicKey, '新公钥')"
              >
                复制公钥
              </button>
            </div>
            <code class="k-val">{{ keygenResult.publicKey }}</code>
          </div>
          <div class="key-field">
            <div class="key-item-header">
              <span class="k-label">私钥 (管理员签发凭证用)：</span>
              <button
                type="button"
                class="copy-mini-btn"
                @click="copyKeyValue(keygenResult.privateKey, '新私钥')"
              >
                复制私钥
              </button>
            </div>
            <code class="k-val">{{ keygenResult.privateKey }}</code>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
