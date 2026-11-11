import actions from '../../../../internal/ai/pet_actions.json' with { type: 'json' }

export const PET_INFO = {
  id: 'yhy-pet', name: '元气助手娘', title: 'Desktop Pet',
  author: '悠悠 Toolbox Team', version: '1.1.0',
}

// Go embeds this same manifest for AI validation and prompt construction.
export const ANIMATION_STATES = Object.freeze(Object.fromEntries(actions.map(({ id }) => [id.toUpperCase(), id])))
export const MOOD_STATES = Object.freeze({ NORMAL: 'normal', HAPPY: 'happy', SHY: 'shy', ALERT: 'alert', WORKING: 'working', SLEEPY: 'sleepy' })
export const CANVAS_SPEC = { width: 256, height: 256, baselineY: 239, centerX: 128 }
export const EXPRESSION_STICKERS = Object.freeze(Object.fromEntries(
  ['normal', 'happy', 'shy', 'surprised', 'sleepy', 'working'].map((id) => [id, `/pet/expressions/${id}.webp`]),
))

export const ANIMATION_CONFIGS = Object.freeze(Object.fromEntries(actions.map((action) => [action.id, Object.freeze({
  ...action,
  type: 'sequence',
  frames: Array.from({ length: action.frameCount }, (_, i) => `/pet/animations/${action.id}/frame_${String(i + 1).padStart(3, '0')}.webp`),
})])))

// Compatibility exports for existing consumers.
export const IDLE_FRAMES = ANIMATION_CONFIGS.idle.frames
export const HAPPY_FRAMES = ANIMATION_CONFIGS.happy.frames
export const SHY_FRAMES = ANIMATION_CONFIGS.shy.frames
export const SURPRISED_FRAMES = ANIMATION_CONFIGS.surprised.frames
export const WORKING_FRAMES = ANIMATION_CONFIGS.working.frames
export const SLEEP_FRAMES = ANIMATION_CONFIGS.sleep.frames

export function getActionConfig(id) {
  return Object.hasOwn(ANIMATION_CONFIGS, id) ? ANIMATION_CONFIGS[id] : null
}
