// useHj212Builder.js: HJ212 环保国标协议报文组包状态与逻辑管理
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { toHex } from './useHj212Parser.js'
import { loadHj212Prefs, saveHj212Prefs } from '../utils/hj212Prefs.js'

export function generateQN(d = new Date()) {
  const pad = (n, len = 2) => String(n).padStart(len, '0')
  const Y = d.getFullYear()
  const M = pad(d.getMonth() + 1)
  const D = pad(d.getDate())
  const h = pad(d.getHours())
  const m = pad(d.getMinutes())
  const s = pad(d.getSeconds())
  const ms = pad(d.getMilliseconds(), 3)
  return `${Y}${M}${D}${h}${m}${s}${ms}001`
}

// 解析 CP 字符串为参数列表 (类似 Postman / Query Params)
export function parseCPTextToParams(rawText) {
  if (!rawText) return []
  const clean = rawText.replace(/^&+/, '').replace(/&+$/, '').trim()
  if (!clean) return []

  // 匹配 key=val 及其末尾的分隔符(; 或 ,)
  const regex = /([^;,=]+)(?:=([^;,]*))?([;,])?/g
  const list = []
  let match
  while ((match = regex.exec(clean)) !== null) {
    const key = match[1].trim()
    const value = match[2] !== undefined ? match[2].trim() : ''
    const sep = match[3] || ';'
    if (key || value) {
      list.push({
        enabled: true,
        key,
        value,
        sep,
      })
    }
  }
  return list
}

// 序列化参数列表为 HJ212 CP 字符串
export function serializeParamsToCP(params) {
  const active = (params || []).filter((p) => p.enabled && (p.key.trim() || p.value.trim()))
  if (!active.length) return ''
  let result = ''
  for (let i = 0; i < active.length; i++) {
    const p = active[i]
    result += p.key.trim() + '=' + p.value.trim()
    if (i < active.length - 1) {
      result += p.sep || ';'
    }
  }
  return result
}

export function useHj212Builder(callTool) {
  const initialPrefs = loadHj212Prefs()
  const build = reactive({
    ...initialPrefs.build,
    qn: initialPrefs.build.qn || generateQN(),
  })

  const cpMode = ref(initialPrefs.cpMode)
  const cpParams = ref(initialPrefs.cpParams)

  const built = ref(null)

  let saveTimer = null
  function persistBuilderPrefs() {
    saveHj212Prefs({
      build: { ...build },
      cpMode: cpMode.value,
      cpParams: cpParams.value,
    })
  }

  function scheduleBuilderSave() {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      saveTimer = null
      persistBuilderPrefs()
    }, 250)
  }

  watch(build, scheduleBuilderSave, { deep: true })
  watch(cpParams, scheduleBuilderSave, { deep: true })
  watch(cpMode, persistBuilderPrefs)

  onUnmounted(() => {
    if (saveTimer) {
      clearTimeout(saveTimer)
      saveTimer = null
      persistBuilderPrefs()
    }
  })

  function syncParamsToCP() {
    build.cp = serializeParamsToCP(cpParams.value)
  }

  function switchCPMode(mode) {
    if (cpMode.value === mode) return
    if (mode === 'params') {
      const parsed = parseCPTextToParams(build.cp)
      cpParams.value = parsed.length > 0 ? parsed : [{ enabled: true, key: '', value: '', sep: ';' }]
    } else {
      syncParamsToCP()
    }
    cpMode.value = mode
  }

  function addParamRow() {
    cpParams.value.push({ enabled: true, key: '', value: '', sep: ';' })
    syncParamsToCP()
  }

  function removeParamRow(index) {
    cpParams.value.splice(index, 1)
    if (cpParams.value.length === 0) {
      cpParams.value.push({ enabled: true, key: '', value: '', sep: ';' })
    }
    syncParamsToCP()
  }

  function clearParamRows() {
    cpParams.value = [{ enabled: true, key: '', value: '', sep: ';' }]
    syncParamsToCP()
  }

  function addPresetDataTime() {
    const pad = (n) => String(n).padStart(2, '0')
    const now = new Date()
    const nowStr = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
    const existing = cpParams.value.find((p) => p.key === 'DataTime')
    if (existing) {
      existing.value = nowStr
      existing.enabled = true
    } else {
      cpParams.value.unshift({ enabled: true, key: 'DataTime', value: nowStr, sep: ';' })
    }
    syncParamsToCP()
  }

  function refreshQN() {
    build.qn = generateQN()
  }

  function fillFromFrame(frame) {
    if (!frame || !Array.isArray(frame.fields)) return
    const map = Object.fromEntries(frame.fields.map((f) => [f.key, f.value]))
    if (map.QN !== undefined) build.qn = map.QN
    if (map.ST !== undefined) build.st = map.ST
    if (map.CN !== undefined) build.cn = map.CN
    build.pw = map.PW ?? ''
    if (map.MN !== undefined) build.mn = map.MN
    build.flag = map.Flag ?? ''
    build.lengthMode = frame.lengthMode === 'hex' ? 'hex' : 'dec'

    const cpInner = typeof frame.cpInner === 'string' ? frame.cpInner : ''
    build.cp = cpInner
    const parsed = parseCPTextToParams(cpInner)
    cpParams.value = parsed.length > 0 ? parsed : [{ enabled: true, key: '', value: '', sep: ';' }]
  }

  const builtHexSpaced = computed(() => {
    if (!built.value) return ''
    if (built.value.frameHex) return built.value.frameHex
    const raw = built.value.frame || ''
    const hex = toHex(raw)
    return hex.match(/.{1,2}/g)?.join(' ') || ''
  })

  const builtHexCompact = computed(() => {
    if (!built.value) return ''
    return (builtHexSpaced.value || '').replace(/\s+/g, '')
  })

  async function doBuild() {
    if (cpMode.value === 'params') {
      syncParamsToCP()
    }
    built.value = await callTool('build', { ...build })
  }

  return {
    build,
    cpMode,
    cpParams,
    built,
    builtHexSpaced,
    builtHexCompact,
    syncParamsToCP,
    switchCPMode,
    addParamRow,
    removeParamRow,
    clearParamRows,
    addPresetDataTime,
    refreshQN,
    fillFromFrame,
    doBuild,
  }
}
