import { ref } from 'vue'

export function createPetCareStore(getAPI) {
  const attributes = ref(null)
  const error = ref('')
  const isLoading = ref(false)
  const isActing = ref(false)
  let generation = 0

  function api() {
    const backend = getAPI()
    if (!backend?.GetPetAttributes || !backend?.InteractWithPet) {
      throw new Error('宠物属性接口未就绪，请重新编译并启动桌面应用')
    }
    return backend
  }

  async function refresh() {
    if (isLoading.value || isActing.value) return
    isLoading.value = true
    const revision = generation
    try {
      const state = await api().GetPetAttributes()
      if (revision === generation) {
        attributes.value = state
        error.value = ''
      }
    } catch (err) {
      if (revision === generation) error.value = err?.message || String(err)
    } finally { isLoading.value = false }
  }

  async function mutate(call) {
    if (isActing.value) throw new Error('悠悠还在回应上一次互动，请稍等一下')
    isActing.value = true
    ++generation
    try {
      const result = await call(api())
      if (!result?.attributes) throw new Error('没有收到宠物属性，请稍后重试')
      attributes.value = result.attributes
      error.value = ''
      return result
    } catch (err) {
      error.value = err?.message || String(err)
      throw err
    } finally { isActing.value = false }
  }

  const interact = (action) => mutate((backend) => backend.InteractWithPet(action))
  const updateReminders = (preferences) => mutate(async (backend) => {
    if (!backend.UpdatePetReminders) throw new Error('提醒设置接口未就绪，请重新编译并启动桌面应用')
    return { attributes: await backend.UpdatePetReminders(preferences) }
  })

  const claimLifeEvent = () => mutate((backend) => {
    if (!backend.ClaimPetLifeEvent) throw new Error('生活小事件接口未就绪，请重新编译并启动桌面应用')
    return backend.ClaimPetLifeEvent()
  })
  const respondLifeEvent = (id, choice) => mutate((backend) => {
    if (!backend.RespondPetLifeEvent) throw new Error('生活小事件接口未就绪，请重新编译并启动桌面应用')
    return backend.RespondPetLifeEvent(id, choice)
  })
  const setLifeEventsEnabled = (enabled) => mutate(async (backend) => {
    if (!backend.SetPetLifeEventsEnabled) throw new Error('生活小事件接口未就绪，请重新编译并启动桌面应用')
    return { attributes: await backend.SetPetLifeEventsEnabled(enabled) }
  })

  return { attributes, error, isLoading, isActing, refresh, interact, updateReminders,
    claimLifeEvent, respondLifeEvent, setLifeEventsEnabled }
}
