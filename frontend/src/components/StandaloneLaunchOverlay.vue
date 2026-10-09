<script setup>
import { useStandaloneLauncher } from '@/composables/useStandaloneLauncher.js'

const { isLaunching, launchingTool, launchProgress } = useStandaloneLauncher()
</script>

<template>
  <transition name="launch-overlay-fade">
    <div v-if="isLaunching" class="standalone-launch-card">
      <div class="launch-icon-wrapper">
        <div class="launch-halo"></div>
        <div class="launch-icon">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"></path>
            <polyline points="15 3 21 3 21 9"></polyline>
            <line x1="10" y1="14" x2="21" y2="3"></line>
          </svg>
        </div>
      </div>

      <div class="launch-body">
        <div class="launch-title-row">
          <span class="launch-title">正在唤起独立窗口...</span>
          <span class="launch-badge">{{ launchProgress }}%</span>
        </div>
        <div class="launch-target-text">{{ launchingTool ? `「${launchingTool}」启动中，请稍候` : '独立进程就绪中' }}</div>
        
        <!-- 进度流光动效 -->
        <div class="launch-progress-bar">
          <div class="launch-progress-fill" :style="{ width: `${launchProgress}%` }">
            <div class="progress-shimmer"></div>
          </div>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.standalone-launch-card {
  position: fixed;
  bottom: 28px;
  right: 28px;
  z-index: 99999;
  display: flex;
  align-items: center;
  gap: 14px;
  min-width: 290px;
  max-width: 380px;
  padding: 12px 16px;
  border-radius: 12px;
  background: rgba(22, 32, 48, 0.94);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border: 1px solid rgba(90, 169, 255, 0.35);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.45), 0 0 16px rgba(90, 169, 255, 0.18);
  color: #eaf0f7;
  pointer-events: none;
}

html[data-theme="light"] .standalone-launch-card {
  background: rgba(255, 255, 255, 0.96);
  border: 1px solid rgba(90, 169, 255, 0.5);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.14), 0 0 16px rgba(90, 169, 255, 0.2);
  color: #1a2736;
}

.launch-icon-wrapper {
  position: relative;
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.launch-halo {
  position: absolute;
  inset: -2px;
  border-radius: 50%;
  border: 2px dashed rgba(90, 169, 255, 0.5);
  animation: haloRotate 3s linear infinite;
}

@keyframes haloRotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.launch-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  background: linear-gradient(135deg, #3b82f6, #6366f1);
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px rgba(59, 130, 246, 0.4);
  animation: iconPulse 1.4s ease-in-out infinite alternate;
}

@keyframes iconPulse {
  0% { transform: scale(0.96); }
  100% { transform: scale(1.05); }
}

.launch-body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.launch-title-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.launch-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--accent, #5aa9ff);
  letter-spacing: 0.3px;
}

.launch-badge {
  font-size: 11px;
  font-weight: 600;
  font-family: monospace;
  opacity: 0.8;
}

.launch-target-text {
  font-size: 12px;
  color: var(--text-dim, #94a3b8);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.launch-progress-bar {
  width: 100%;
  height: 4px;
  border-radius: 2px;
  background: rgba(255, 255, 255, 0.1);
  overflow: hidden;
  margin-top: 2px;
  position: relative;
}

html[data-theme="light"] .launch-progress-bar {
  background: rgba(0, 0, 0, 0.08);
}

.launch-progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #38bdf8, #60a5fa, #818cf8);
  border-radius: 2px;
  transition: width 0.1s linear;
  position: relative;
  overflow: hidden;
}

.progress-shimmer {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgba(255, 255, 255, 0.6) 50%,
    transparent 100%
  );
  animation: shimmerMove 1s linear infinite;
}

@keyframes shimmerMove {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

.launch-overlay-fade-enter-active,
.launch-overlay-fade-leave-active {
  transition: all 0.28s cubic-bezier(0.16, 1, 0.3, 1);
}

.launch-overlay-fade-enter-from {
  opacity: 0;
  transform: translateY(16px) scale(0.95);
}

.launch-overlay-fade-leave-to {
  opacity: 0;
  transform: translateY(12px) scale(0.97);
}
</style>
