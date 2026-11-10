/**
 * petConfig.js - YHY 桌面宠物精简核心配置规范
 * 包含：
 * - 待机微动 (idle)
 * - 跳跃欢呼 (happy)
 * - 害羞揉脸 (shy)
 * - 警觉惊讶 (surprised) - 戳一戳随机触发
 * - 认真工作 (working) - 打开工具箱时自动进入，隐藏/退出时切回 idle
 * - 睡眠充能 (sleep) - 挂机 2 分钟进入
 */

// 角色核心元数据
export const PET_INFO = {
  id: 'yhy-pet',
  name: 'YHY 元气助手娘',
  title: 'YHY Desktop Pet',
  author: 'YHY Toolbox Team',
  version: '1.0.0',
}

// 动画状态枚举
export const ANIMATION_STATES = {
  IDLE: 'idle',           // 默认待机微动 (呼吸/微动)
  HAPPY: 'happy',         // 戳戳欢快/跳跃欢呼 / 唤醒动作
  SHY: 'shy',             // 戳戳害羞/揉脸比心
  SURPRISED: 'surprised', // 戳戳警觉/惊讶发抖
  WORKING: 'working',     // 工具箱打开时认真敲键盘工作状态
  SLEEP: 'sleep',         // 挂机2分钟自动休眠 (趴云朵枕头安睡)
}

// 情绪状态枚举
export const MOOD_STATES = {
  NORMAL: 'normal',
  HAPPY: 'happy',
  SHY: 'shy',
  ALERT: 'alert',
  WORKING: 'working',
  SLEEPY: 'sleepy',
}

// 标准画布尺寸规范 (256 × 256 高清微缩画布)
export const CANVAS_SPEC = {
  width: 256,
  height: 256,
  baselineY: 239,
  centerX: 128,
}

// 6 大动作 8 帧独立逐帧序列表 (/pet/animations/<action>/frame_001.webp ~ frame_008.webp)
export const IDLE_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/idle/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const HAPPY_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/happy/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const SHY_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/shy/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const SURPRISED_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/surprised/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const WORKING_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/working/frame_${String(i + 1).padStart(3, '0')}.webp`)
export const SLEEP_FRAMES = Array.from({ length: 8 }, (_, i) => `/pet/animations/sleep/frame_${String(i + 1).padStart(3, '0')}.webp`)

// 核心独立表情贴纸 (/pet/expressions/)
export const EXPRESSION_STICKERS = {
  normal: '/pet/expressions/normal.webp',
  happy: '/pet/expressions/happy.webp',
  shy: '/pet/expressions/shy.webp',
  surprised: '/pet/expressions/surprised.webp',
  sleepy: '/pet/expressions/sleepy.webp',
}

// 动画播放配置表 (8 帧循环、帧率)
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
  [ANIMATION_STATES.SURPRISED]: {
    type: 'sequence',
    frames: SURPRISED_FRAMES,
    fps: 10,              // 10 FPS 警觉惊讶快速微动
    loop: true,
  },
  [ANIMATION_STATES.WORKING]: {
    type: 'sequence',
    frames: WORKING_FRAMES,
    fps: 8,               // 8 FPS 认真专注敲键盘工作
    loop: true,
  },
  [ANIMATION_STATES.SLEEP]: {
    type: 'sequence',
    frames: SLEEP_FRAMES,
    fps: 6,               // 6 FPS 慢速平缓趴云朵安睡
    loop: true,
  },
}