<script setup>
import { computed, inject, onMounted, onUnmounted, ref, watch } from 'vue'
import ToolLayout from '@/components/ToolLayout.vue'
import IconBase from '@/components/IconBase.vue'
import { usePetCare } from '@/pet/composables/usePetCare.js'
import { createVisibilityGate, isPageHidden } from '@/utils/pageVisibility.js'

const props = defineProps({ tool: { type: Object, required: true } })
const emit = defineEmits(['back', 'open-doc'])
const activeTabId = inject('activeTabId', ref('pet-care'))
const active = computed(() => activeTabId.value === props.tool.id)
const { attributes, error, isLoading, isActing, refresh, interact, updateReminders, respondLifeEvent, setLifeEventsEnabled } = usePetCare({ poll: true, active })
const clock = ref(Date.now())
const feedback = ref('')
const journalView = ref('diary')
const lifeFeedback = ref('')
const hours = Array.from({ length: 24 }, (_, hour) => hour)
const tendencies = [
  { id: 'playful', label: '一起玩耍', icon: 'sparkle' },
  { id: 'affectionate', label: '亲近陪伴', icon: 'paw' },
  { id: 'gentle', label: '安心照顾', icon: 'moon' },
]
let clockTimer = null
const clockVisibilityGate = createVisibilityGate()

function stopClock() {
  clockVisibilityGate.dispose()
  if (clockTimer) {
    clearInterval(clockTimer)
    clockTimer = null
  }
}

function startClock() {
  stopClock()
  if (!active.value) return
  clock.value = Date.now()
  if (isPageHidden()) {
    // 页面隐藏或标签失活时暂停 1s 时钟，恢复后立即刷新并继续
    clockVisibilityGate.pause(() => {
      if (!active.value) return
      startClock()
    })
    return
  }
  clockTimer = setInterval(() => {
    if (!active.value || isPageHidden()) {
      stopClock()
      startClock()
      return
    }
    clock.value = Date.now()
  }, 1000)
}

onMounted(() => startClock())
onUnmounted(() => stopClock())
watch(active, (isActive) => {
  if (isActive) {
    startClock()
  } else {
    stopClock()
  }
})

const meters = computed(() => [
  { key: 'happiness', label: '心情', icon: 'sun', color: '#e49a47', description: '玩耍和摸摸头，会积攒小快乐' },
  { key: 'affection', label: '好感', icon: 'paw', color: '#d97991', description: '每次真诚陪伴，都让彼此更亲近' },
  { key: 'energy', label: '精力', icon: 'lightning', color: '#78a386', description: '玩累了，睡一小觉慢慢恢复' },
  { key: 'satiety', label: '饱腹', icon: 'box', color: '#7f9ec5', description: '小零食吃饱刚好，不需要一直喂' },
])
const actions = [
  { id: 'feed', name: '喂点零食', icon: 'box', hint: '饱腹 +22 · 心情 +4' },
  { id: 'play', name: '一起玩耍', icon: 'sparkle', hint: '心情 +12 · 精力 −12' },
  { id: 'pet', name: '摸摸脑袋', icon: 'paw', hint: '心情 +5 · 好感慢慢增长' },
  { id: 'rest', name: '休息一会', icon: 'moon', hint: '小憩 10 分钟 · 恢复精力' },
]
const valueOf = (key) => Math.round(attributes.value?.[key] || 0)
const secondsUntil = (stamp) => Math.max(0, Math.ceil(((stamp || 0) - clock.value) / 1000))
const restSeconds = computed(() => secondsUntil(attributes.value?.restUntil))
const snoozed = computed(() => secondsUntil(attributes.value?.reminders?.snoozedUntil) > 0)
const pendingLifeEvent = computed(() => {
  const event = attributes.value?.life?.pending
  return event?.expiresAt > clock.value ? event : null
})
const interactionCount = computed(() => Object.values(attributes.value?.growth?.counts || {}).reduce((total, count) => total + count, 0))
const daysTogether = computed(() => Math.max(1, Math.floor((clock.value - (attributes.value?.createdAt || clock.value)) / 86400000) + 1))
const portrait = computed(() => {
  if (attributes.value?.resting) return 'sleepy'
  const mood = attributes.value?.mood
  return ['normal', 'happy', 'shy', 'sleepy', 'surprised', 'working'].includes(mood) ? mood : 'normal'
})
function disabled(action) {
  return !attributes.value || isActing.value || secondsUntil(attributes.value.cooldowns?.[action]) > 0 ||
    (attributes.value.resting && action !== 'wake')
}
async function care(action) {
  try {
    const result = await interact(action)
    clock.value = Date.now()
    feedback.value = result.message
  } catch (err) { feedback.value = err?.message || String(err) }
}
async function showPet() {
  try {
    if (!window?.go?.main?.App?.OpenToolInNewWindow) throw new Error('请在桌面应用中呼唤悠悠')
    await window.go.main.App.OpenToolInNewWindow('pet')
  } catch (err) { feedback.value = err?.message || String(err) }
}
async function reminderPatch(patch) {
  const prefs = attributes.value?.reminders
  if (!prefs || isActing.value) return
  try {
    await updateReminders({ enabled: prefs.enabled, quietStart: prefs.quietStart, quietEnd: prefs.quietEnd, snoozedUntil: prefs.snoozedUntil, ...patch })
    clock.value = Date.now()
    feedback.value = '需求提醒设置已保存，悠悠会按你的节奏来。'
  } catch (err) { feedback.value = err?.message || String(err) }
}
const timeLabel = (stamp) => new Date(stamp).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
async function replyToLife(choice) {
  const event = pendingLifeEvent.value
  if (!event || isActing.value) return
  try {
    const result = await respondLifeEvent(event.id, choice)
    lifeFeedback.value = result.message
    clock.value = Date.now()
  } catch (err) { lifeFeedback.value = err?.message || String(err) }
}
async function toggleLifeEvents() {
  if (isActing.value) return
  try {
    await setLifeEventsEnabled(!attributes.value.life.enabled)
    lifeFeedback.value = attributes.value.life.enabled ? '悠悠会在空闲时和你分享新的小发现。' : '已关闭主动小事件，待回应的小事仍可在这里查看。'
  } catch (err) { lifeFeedback.value = err?.message || String(err) }
}
const diaryDate = (stamp) => new Date(stamp).toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })
</script>

<template>
  <ToolLayout :tool="tool" :status="isActing ? '悠悠正在回应' : '属性自动保存 · 与桌宠同步'" @back="emit('back')" @open-doc="emit('open-doc', $event)">
    <div class="pet-care-page custom-scroll">
      <div class="care-topline">
        <span class="eyebrow">悠悠的日常</span>
        <button class="quiet-btn" :disabled="isLoading || isActing" @click="refresh"><IconBase name="refresh" :size="14" />刷新状态</button>
      </div>
      <p v-if="error" class="care-error" role="alert">{{ error }} <span v-if="attributes">当前展示上次读取的属性。</span></p>
      <div v-if="!attributes" class="care-empty">
        <IconBase name="paw" :size="34" />
        <p>{{ isLoading ? '正在看看悠悠的小窝…' : '还没有读到悠悠的属性' }}</p>
        <button class="quiet-btn" :disabled="isLoading" @click="refresh">重新读取</button>
      </div>
      <template v-else>
        <section class="pet-hero">
          <div class="portrait-wrap"><img :src="`/pet/expressions/${portrait}.webp`" alt="悠悠当前的心情" /></div>
          <div class="hero-copy">
            <div class="hero-title"><h2>悠悠的小窝</h2><span class="mood-pill">{{ attributes.moodLabel }}</span></div>
            <p class="pet-thought">{{ attributes.suggestion }}</p>
            <div class="hero-meta"><span>相伴第 {{ daysTogether }} 天</span><span class="meta-dot"></span><span>{{ attributes.relationship }}</span></div>
          </div>
          <button class="call-pet-btn" @click="showPet"><IconBase name="pet" :size="17" />呼唤悠悠</button>
        </section>

        <div class="attribute-grid">
          <article v-for="meter in meters" :key="meter.key" class="attribute-card" :style="{ '--meter-color': meter.color }">
            <div class="meter-title"><span><IconBase :name="meter.icon" :size="17" />{{ meter.label }}</span><strong>{{ valueOf(meter.key) }}<small> / 100</small></strong></div>
            <div class="meter-track" role="progressbar" :aria-label="meter.label" :aria-valuenow="valueOf(meter.key)" aria-valuemin="0" aria-valuemax="100"><i :style="{ width: `${valueOf(meter.key)}%` }"></i></div>
            <p>{{ meter.description }}</p>
          </article>
        </div>

        <section class="growth-overview">
          <div class="care-section personality-card">
            <div class="section-heading"><h3>正在长出的小性格</h3><span class="mood-pill">{{ attributes.personality?.label || '慢慢熟悉中' }}</span></div>
            <p class="personality-description">{{ attributes.personality?.description || '继续一起相处，悠悠会慢慢长出自己的小习惯。' }}</p>
            <div class="tendency-list"><span v-for="trait in tendencies" :key="trait.id"><IconBase :name="trait.icon" :size="14" />{{ trait.label }}<strong>{{ attributes.growth?.traits?.[trait.id] || 0 }}</strong></span></div>
            <p class="section-note">每天慢慢积攒相处印记，不用重复点击；多样的陪伴也会养出随和的悠悠。</p>
          </div>
          <div v-if="attributes.reminders" class="care-section reminder-card">
            <div class="section-heading"><h3>想要什么，轻轻告诉你</h3><button class="quiet-btn" role="switch" :aria-checked="attributes.reminders.enabled" aria-label="需求提醒" :disabled="isActing" @click="reminderPatch({ enabled: !attributes.reminders.enabled })">{{ attributes.reminders.enabled ? '提醒已开启' : '提醒已关闭' }}</button></div>
            <p class="section-note">饿了、累了或想要陪伴时，悠悠会轻声表达。聊天、工作和睡觉时保持安静。</p>
            <div class="reminder-times"><span>安静时段</span><label>从<select aria-label="安静开始时间" :value="attributes.reminders.quietStart" :disabled="isActing" @change="reminderPatch({ quietStart: Number($event.target.value) })"><option v-for="hour in hours" :key="hour" :value="hour">{{ String(hour).padStart(2, '0') }}:00</option></select></label><label>到<select aria-label="安静结束时间" :value="attributes.reminders.quietEnd" :disabled="isActing" @change="reminderPatch({ quietEnd: Number($event.target.value) })"><option v-for="hour in hours" :key="hour" :value="hour">{{ String(hour).padStart(2, '0') }}:00</option></select></label></div>
            <div class="reminder-snooze"><button class="quiet-btn" :disabled="isActing || !attributes.reminders.enabled" @click="reminderPatch({ snoozedUntil: snoozed ? 0 : Date.now() + 3600000 })"><IconBase :name="snoozed ? 'sun' : 'moon'" :size="14" />{{ snoozed ? '恢复需求提醒' : '暂停一小时' }}</button><span v-if="snoozed">约 {{ Math.ceil(secondsUntil(attributes.reminders.snoozedUntil) / 60) }} 分钟后恢复</span><span v-else>起止相同表示全天可提醒</span></div>
          </div>
        </section>

        <section v-if="attributes.life" class="care-section life-section">
          <div class="section-heading"><h3><IconBase name="sparkle" :size="16" />日常里的小发现</h3><button class="quiet-btn" role="switch" :aria-checked="attributes.life.enabled" aria-label="生活小事件" :disabled="isActing" @click="toggleLifeEvents">{{ attributes.life.enabled ? '小事件已开启' : '小事件已关闭' }}</button></div>
          <div v-if="pendingLifeEvent" class="life-story">
            <span class="mood-pill">一件等你回应的小事</span>
            <h4>{{ pendingLifeEvent.title }}</h4>
            <p>{{ pendingLifeEvent.text }}</p>
            <div class="life-options" role="group" aria-label="回应生活小事件"><button v-for="choice in pendingLifeEvent.choices" :key="choice.id" class="quiet-btn" :disabled="isActing" @click="replyToLife(choice.id)">{{ choice.label }}</button><button class="quiet-btn life-skip" :disabled="isActing" @click="replyToLife('skip')">这次略过</button></div>
            <p class="section-note">约 {{ Math.max(1, Math.ceil(secondsUntil(pendingLifeEvent.expiresAt) / 3600)) }} 小时内都可以回应。不着急，错过也不会扣属性。</p>
          </div>
          <p v-else class="section-note">{{ attributes.life.enabled ? '悠悠醒着、空闲时，偶尔会捡到小叶子、送来纸条，或邀请你一起发现点什么。' : '先安静地陪着你，想听新的小故事时再开启。' }}</p>
          <p v-if="lifeFeedback" class="care-feedback" role="status">{{ lifeFeedback }}</p>
          <p class="section-note life-rules">每天最多 3 件，至少间隔 3 小时；沿用上方的安静时段和暂停时间。回应后记入成长日记。</p>
        </section>

        <section class="care-section">
          <div class="section-heading"><h3>陪它做点小事</h3><span>每一点陪伴，都算数</span></div>
          <div v-if="attributes.resting" class="rest-banner"><IconBase name="moon" :size="18" /><span>小憩中，约 {{ Math.ceil(restSeconds / 60) }} 分钟后醒来</span><button class="quiet-btn" :disabled="isActing" @click="care('wake')">轻轻叫醒</button></div>
          <div class="care-action-grid">
            <button v-for="action in actions" :key="action.id" class="care-action" :disabled="disabled(action.id)" @click="care(action.id)">
              <span class="action-symbol"><IconBase :name="action.icon" :size="22" /></span>
              <strong>{{ action.name }}</strong><small>{{ secondsUntil(attributes.cooldowns?.[action.id]) ? `${secondsUntil(attributes.cooldowns[action.id])} 秒后再来` : action.hint }}</small>
            </button>
          </div>
          <p class="care-feedback" aria-live="polite">{{ feedback || '不用急着把数值填满，按照你们喜欢的节奏相处。' }}</p>
        </section>

        <section class="care-bottom-grid">
          <div class="care-section">
            <div class="section-heading"><h3>把小日子记下来</h3><span>{{ interactionCount }} 次相处，慢慢积攒</span></div>
            <div class="journal-tabs" role="group" aria-label="回忆类型"><button class="quiet-btn" :aria-pressed="journalView === 'diary'" @click="journalView = 'diary'">成长日记</button><button class="quiet-btn" :aria-pressed="journalView === 'recent'" @click="journalView = 'recent'">近期互动</button></div>
            <template v-if="journalView === 'diary'">
              <p v-if="!attributes.growth?.diary?.length" class="section-note">下一次陪伴，会留下新的成长足迹。</p>
              <ol v-else class="growth-diary custom-scroll"><li v-for="entry in attributes.growth.diary" :key="entry.id"><time :datetime="new Date(entry.at).toISOString()">{{ diaryDate(entry.at) }}</time><div><strong>{{ entry.title }}</strong><p>{{ entry.message }}</p></div></li></ol>
            </template>
            <template v-else>
              <p v-if="!attributes.events?.length" class="section-note">第一次摸摸头，会成为你们的小回忆。</p>
              <ol v-else class="memory-events"><li v-for="(event, index) in attributes.events.slice(0, 5)" :key="`${event.at}-${index}`"><span>{{ timeLabel(event.at) }}</span><p>{{ event.message }}</p></li></ol>
            </template>
          </div>
          <div class="care-section care-notes">
            <h3>慢慢熟悉，慢慢长大</h3>
            <p>好感每天最多增长 12 点，离线不会降低好感。心情和饱腹会缓慢变化，久别后也不必担心。</p>
            <p>休息逐步恢复精力；喂食、玩耍、摸头和聊天都有自己的冷却。这里的互动无需调用 AI。</p>
            <p>性格影响动作与回应；首次互动、关系升级和相伴纪念会留在成长日记里。需求提醒使用本地规则，同类一小时内只提醒一次。</p>
          </div>
        </section>
      </template>
    </div>
  </ToolLayout>
</template>

<style scoped src="./pet-care.css"></style>
