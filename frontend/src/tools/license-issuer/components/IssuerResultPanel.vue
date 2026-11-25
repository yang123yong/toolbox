<!-- IssuerResultPanel.vue: 授权签发工具右侧成果预览面板组件，包含凭证卡片、导出动作条、JSON代码视口与空状态 -->
<script setup>
import IconBase from '@/components/IconBase.vue'

defineProps({
  issueResult: {
    type: Object,
    default: null,
  },
  highlightedJson: {
    type: String,
    required: true,
  },
  copied: {
    type: Boolean,
    default: false,
  },
  handleDownloadLic: {
    type: Function,
    required: true,
  },
  handleCopyLic: {
    type: Function,
    required: true,
  },
  handleApplyToSelf: {
    type: Function,
    required: true,
  },
})
</script>

<template>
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
          :disabled="issueResult.signedByCustom"
          :title="issueResult.signedByCustom ? '自定义私钥签发的结果与客户端内置公钥不匹配，无法激活本机' : '将刚刚签发的授权直接应用到本机测试激活'"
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
          <span class="tag-sig" :class="{ custom: issueResult.signedByCustom }">
            {{
              issueResult.signedByCustom
                ? '自定义私钥已签名（需配合对应公钥验签）'
                : '官方内置私钥签名 · 本机可验签'
            }}
          </span>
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
</template>
