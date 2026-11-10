/**
 * petConfig.js - YHY 桌面宠物精简核心配置规范
 * 依据用户最新要求：
 * - 仅保留待机微动 (idle)、跳跃欢呼 (happy)、害羞揉脸 (shy)、睡眠充能 (sleep) 4 大动作资产
 * - 仅保留 normal, happy, shy, sleepy 4 款表情贴纸
 */

// 角色核心元数据
export const PET_INFO = {
  id: 'yhy-pet',
  name: 'YHY 元气助手娘',
  title: 'YHY Desktop Pet',
  author: 'YHY Toolbox Team',
  version: '1.0.0',
}

// 动画状态枚举 (纯净互动专注版)
export const ANIMATION_STATES = {
  IDLE: 'idle',   // 默认待机微动 (呼吸/微动)
  HAPPY: 'happy', // 戳戳欢快/跳跃欢呼 / 唤醒动作
  SHY: 'shy',     // 戳戳害羞/揉脸比心
  SLEEP: 'sleep', // 挂机2分钟自动休眠 (趴云朵枕头安睡)
}

// 情绪状态枚举
export const MOOD_STATES = {
  NORMAL: 'normal',
  HAPPY: 'happy',
  SHY: 'shy',
  SLEEPY: 'sleepy',
}

// 标准画布尺寸规范 (256 × 256 高清微缩画布)
export const CANVAS_SPEC = {
  width: 256,
  height: 256,
  baselineY: 239,
  centerX: 128,
}

// 4 大动作 8 帧独立逐帧序列表 (/pet/animations/<action>/frame_001.webp ~ frame_008.webp)
export const IDLE_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/idle/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const HAPPY_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/happy/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const SHY_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/shy/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const SLEEP_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/sleep/frame_${String(i + 1).padStart(3, '0')}.webp`)

// 4 款核心独立表情贴纸 (/pet/expressions/)
export const EXPRESSION_STICKERS = {
  normal: '/pet/expressions/normal.webp',
  happy: '/pet/expressions/happy.webp',
  shy: '/pet/expressions/shy.webp',
  sleepy: '/pet/expressions/sleepy.webp',
}

// 动画播放配置表 (4 大序列：8 帧循环、帧率)
export const ANIMATION_CONFIGS = {
  [ANIMATION_STATES.IDLE]: {
    type: 'sequence',
    frames: IDLE_FRAMES,
    fps: 8,               // 8 FPS 自然平滑的待机呼吸微动
    loop: true,
  },
  [ANIMATION_STATES.HAPPY]: {
    type: 'sequence',
    frames: HAPPY_FRAMES,
    fps: 10,              // 10 FPS 欢快跳跃/欢呼
    loop: true,
  },
  [ANIMATION_STATES.SHY]: {
    type: 'sequence',
    frames: SHY_FRAMES,
    fps: 8,               // 8 FPS 害羞揉脸比心
    loop: true,
  },
  [ANIMATION_STATES.SLEEP]: {
    type: 'sequence',
    frames: SLEEP_FRAMES,
    fps: 6,               // 6 FPS 慢速平缓趴云朵安睡
    loop: true,
  },
}
