// textDiffHelpers.js: text-diff 偏好持久化、纯 JS Diff 兜底、行内字符差异、上下文折叠与 Patch 导出
import { writeStorage } from '../../../utils/storage.js'

export const TEXT_DIFF_PREFS_STORAGE_KEY = 'toolbox.text_diff.prefs_v1'

export const DEFAULT_TEXT_DIFF_PREFS = {
  viewMode: 'split',
  showInput: true,
  ignoreWhitespace: false,
  ignoreCase: false,
  onlyDiff: false,
}

export function loadTextDiffPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(TEXT_DIFF_PREFS_STORAGE_KEY)
    if (!raw) return { ...DEFAULT_TEXT_DIFF_PREFS }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return { ...DEFAULT_TEXT_DIFF_PREFS }
    return {
      viewMode: parsed.viewMode === 'unified' ? 'unified' : 'split',
      showInput: typeof parsed.showInput === 'boolean' ? parsed.showInput : true,
      ignoreWhitespace: Boolean(parsed.ignoreWhitespace),
      ignoreCase: Boolean(parsed.ignoreCase),
      onlyDiff: Boolean(parsed.onlyDiff),
    }
  } catch {
    return { ...DEFAULT_TEXT_DIFF_PREFS }
  }
}

export function saveTextDiffPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const next = { ...loadTextDiffPrefs(), ...patch }
  writeStorage('text-diff', TEXT_DIFF_PREFS_STORAGE_KEY, JSON.stringify(next))
}

function splitLines(s) {
  const norm = String(s || '').replace(/\r\n/g, '\n').replace(/\r/g, '\n')
  if (!norm) return []
  return norm.split('\n')
}

function lineEquals(a, b, ignoreWs, ignoreCase) {
  let la = ignoreWs ? a.trim() : a
  let lb = ignoreWs ? b.trim() : b
  if (ignoreCase) {
    la = la.toLowerCase()
    lb = lb.toLowerCase()
  }
  return la === lb
}

export function computeLocalDiff(original, modified, { ignoreWhitespace = false, ignoreCase = false } = {}) {
  const linesA = splitLines(original)
  const linesB = splitLines(modified)

  let prefixLen = 0
  while (
    prefixLen < linesA.length &&
    prefixLen < linesB.length &&
    lineEquals(linesA[prefixLen], linesB[prefixLen], ignoreWhitespace, ignoreCase)
  ) {
    prefixLen++
  }

  let suffixLen = 0
  while (
    suffixLen < linesA.length - prefixLen &&
    suffixLen < linesB.length - prefixLen &&
    lineEquals(
      linesA[linesA.length - 1 - suffixLen],
      linesB[linesB.length - 1 - suffixLen],
      ignoreWhitespace,
      ignoreCase
    )
  ) {
    suffixLen++
  }

  const midA = linesA.slice(prefixLen, linesA.length - suffixLen)
  const midB = linesB.slice(prefixLen, linesB.length - suffixLen)
  const m = midA.length
  const n = midB.length

  if (m * n > 2_000_000) {
    throw new Error(`差异区间过大（${m} × ${n} 行），请分段后再进行对比`)
  }

  const unified = []
  for (let k = 0; k < prefixLen; k++) {
    unified.push({ type: 'equal', oldLine: k + 1, newLine: k + 1, text: linesB[k] })
  }

  if (m > 0 || n > 0) {
    const dp = Array.from({ length: m + 1 }, () => new Int32Array(n + 1))
    for (let i = 0; i < m; i++) {
      for (let j = 0; j < n; j++) {
        if (lineEquals(midA[i], midB[j], ignoreWhitespace, ignoreCase)) {
          dp[i + 1][j + 1] = dp[i][j] + 1
        } else {
          dp[i + 1][j + 1] = Math.max(dp[i + 1][j], dp[i][j + 1])
        }
      }
    }

    const midRev = []
    let i = m
    let j = n
    while (i > 0 || j > 0) {
      if (i > 0 && j > 0 && lineEquals(midA[i - 1], midB[j - 1], ignoreWhitespace, ignoreCase)) {
        midRev.push({
          type: 'equal',
          oldLine: prefixLen + i,
          newLine: prefixLen + j,
          text: midB[j - 1],
        })
        i--
        j--
      } else if (j > 0 && (i === 0 || dp[i][j - 1] >= dp[i - 1][j])) {
        midRev.push({ type: 'insert', oldLine: 0, newLine: prefixLen + j, text: midB[j - 1] })
        j--
      } else {
        midRev.push({ type: 'delete', oldLine: prefixLen + i, newLine: 0, text: midA[i - 1] })
        i--
      }
    }
    for (let k = midRev.length - 1; k >= 0; k--) {
      unified.push(midRev[k])
    }
  }

  for (let k = 0; k < suffixLen; k++) {
    const oldNum = linesA.length - suffixLen + k + 1
    const newNum = linesB.length - suffixLen + k + 1
    unified.push({ type: 'equal', oldLine: oldNum, newLine: newNum, text: linesB[newNum - 1] })
  }

  const sideBySide = []
  const stats = { additions: 0, deletions: 0, unchanged: 0 }
  let idx = 0
  while (idx < unified.length) {
    const curr = unified[idx]
    if (curr.type === 'equal') {
      stats.unchanged++
      sideBySide.push({
        leftType: 'normal',
        leftNum: curr.oldLine,
        leftText: curr.text,
        rightType: 'normal',
        rightNum: curr.newLine,
        rightText: curr.text,
      })
      idx++
    } else {
      const dels = []
      const ins = []
      while (idx < unified.length && unified[idx].type !== 'equal') {
        if (unified[idx].type === 'delete') {
          dels.push(unified[idx])
          stats.deletions++
        } else if (unified[idx].type === 'insert') {
          ins.push(unified[idx])
          stats.additions++
        }
        idx++
      }
      const maxLen = Math.max(dels.length, ins.length)
      for (let k = 0; k < maxLen; k++) {
        sideBySide.push({
          leftType: k < dels.length ? 'delete' : 'empty',
          leftNum: k < dels.length ? dels[k].oldLine : 0,
          leftText: k < dels.length ? dels[k].text : '',
          rightType: k < ins.length ? 'insert' : 'empty',
          rightNum: k < ins.length ? ins[k].newLine : 0,
          rightText: k < ins.length ? ins[k].text : '',
        })
      }
    }
  }

  return { stats, unified, sideBySide }
}

/**
 * 计算单行左右文本的字符级差异片段，用于高亮成对变更行中的具体改动字符
 */
export function computeInlineSegments(leftText = '', rightText = '') {
  const a = Array.from(leftText)
  const b = Array.from(rightText)

  let prefix = 0
  while (prefix < a.length && prefix < b.length && a[prefix] === b[prefix]) {
    prefix++
  }

  let suffix = 0
  while (
    suffix < a.length - prefix &&
    suffix < b.length - prefix &&
    a[a.length - 1 - suffix] === b[b.length - 1 - suffix]
  ) {
    suffix++
  }

  const midA = a.slice(prefix, a.length - suffix)
  const midB = b.slice(prefix, b.length - suffix)
  const prefixStr = a.slice(0, prefix).join('')
  const suffixStr = suffix > 0 ? a.slice(a.length - suffix).join('') : ''

  const pushSeg = (arr, text, changed) => {
    if (!text) return
    const last = arr[arr.length - 1]
    if (last && last.changed === changed) {
      last.text += text
    } else {
      arr.push({ text, changed })
    }
  }

  const leftSegs = []
  const rightSegs = []
  pushSeg(leftSegs, prefixStr, false)
  pushSeg(rightSegs, prefixStr, false)

  if (midA.length * midB.length > 40_000) {
    pushSeg(leftSegs, midA.join(''), true)
    pushSeg(rightSegs, midB.join(''), true)
  } else if (midA.length > 0 || midB.length > 0) {
    const m = midA.length
    const n = midB.length
    const dp = Array.from({ length: m + 1 }, () => new Uint16Array(n + 1))
    for (let i = 0; i < m; i++) {
      for (let j = 0; j < n; j++) {
        dp[i + 1][j + 1] =
          midA[i] === midB[j] ? dp[i][j] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1])
      }
    }
    const leftMid = []
    const rightMid = []
    let i = m
    let j = n
    while (i > 0 || j > 0) {
      if (i > 0 && j > 0 && midA[i - 1] === midB[j - 1]) {
        leftMid.push({ text: midA[i - 1], changed: false })
        rightMid.push({ text: midB[j - 1], changed: false })
        i--
        j--
      } else if (j > 0 && (i === 0 || dp[i][j - 1] >= dp[i - 1][j])) {
        rightMid.push({ text: midB[j - 1], changed: true })
        j--
      } else {
        leftMid.push({ text: midA[i - 1], changed: true })
        i--
      }
    }
    for (let k = leftMid.length - 1; k >= 0; k--) {
      pushSeg(leftSegs, leftMid[k].text, leftMid[k].changed)
    }
    for (let k = rightMid.length - 1; k >= 0; k--) {
      pushSeg(rightSegs, rightMid[k].text, rightMid[k].changed)
    }
  }

  pushSeg(leftSegs, suffixStr, false)
  pushSeg(rightSegs, suffixStr, false)

  return { leftSegs, rightSegs }
}

/**
 * 为长文本对比折叠大段未变更行（保留每个变更行上下 contextLines 行上下文），并标注差异块索引
 */
export function buildDisplayRows(items, isChangedFn, onlyDiff = false, contextLines = 3) {
  if (!Array.isArray(items) || items.length === 0) return { rows: [], hunkCount: 0 }

  // 先为所有变更块的起始行标注 hunkIdx
  const hunkStartMap = new Map()
  let hunkCount = 0
  let inHunk = false
  for (let i = 0; i < items.length; i++) {
    const changed = Boolean(isChangedFn(items[i]))
    if (changed && !inHunk) {
      hunkStartMap.set(i, hunkCount++)
      inHunk = true
    } else if (!changed) {
      inHunk = false
    }
  }

  if (!onlyDiff) {
    return {
      rows: items.map((item, idx) => ({
        isFolded: false,
        item,
        rawIdx: idx,
        hunkIdx: hunkStartMap.has(idx) ? hunkStartMap.get(idx) : -1,
      })),
      hunkCount,
    }
  }

  if (hunkCount === 0) {
    return {
      rows: [{ isFolded: true, foldedCount: items.length, key: 'fold-all' }],
      hunkCount: 0,
    }
  }

  const visible = new Uint8Array(items.length)
  for (let i = 0; i < items.length; i++) {
    if (isChangedFn(items[i])) {
      const from = Math.max(0, i - contextLines)
      const to = Math.min(items.length - 1, i + contextLines)
      for (let k = from; k <= to; k++) visible[k] = 1
    }
  }

  const rows = []
  let i = 0
  while (i < items.length) {
    if (visible[i]) {
      rows.push({
        isFolded: false,
        item: items[i],
        rawIdx: i,
        hunkIdx: hunkStartMap.has(i) ? hunkStartMap.get(i) : -1,
      })
      i++
    } else {
      let end = i
      while (end < items.length && !visible[end]) end++
      rows.push({
        isFolded: true,
        foldedCount: end - i,
        key: `fold-${i}-${end}`,
      })
      i = end
    }
  }

  return { rows, hunkCount }
}

/**
 * 生成标准 Unified Diff 补丁文本
 */
export function buildUnifiedPatch(unified = [], originalName = 'original', modifiedName = 'modified', context = 3) {
  if (!Array.isArray(unified) || unified.length === 0) return ''
  const hasAnyDiff = unified.some((line) => line.type !== 'equal')
  if (!hasAnyDiff) return ''

  const include = new Uint8Array(unified.length)
  for (let i = 0; i < unified.length; i++) {
    if (unified[i].type !== 'equal') {
      const from = Math.max(0, i - context)
      const to = Math.min(unified.length - 1, i + context)
      for (let k = from; k <= to; k++) include[k] = 1
    }
  }

  const out = [`--- ${originalName}`, `+++ ${modifiedName}`]
  let idx = 0
  while (idx < unified.length) {
    if (!include[idx]) {
      idx++
      continue
    }
    let end = idx
    while (end < unified.length && include[end]) end++
    const slice = unified.slice(idx, end)

    let oldStart = 0
    let newStart = 0
    let oldCount = 0
    let newCount = 0
    const body = []

    for (const line of slice) {
      if (line.type === 'equal') {
        if (oldStart === 0) oldStart = line.oldLine
        if (newStart === 0) newStart = line.newLine
        oldCount++
        newCount++
        body.push(` ${line.text}`)
      } else if (line.type === 'delete') {
        if (oldStart === 0) oldStart = line.oldLine
        oldCount++
        body.push(`-${line.text}`)
      } else if (line.type === 'insert') {
        if (newStart === 0) newStart = line.newLine
        newCount++
        body.push(`+${line.text}`)
      }
    }

    if (oldStart === 0) oldStart = 1
    if (newStart === 0) newStart = 1
    out.push(`@@ -${oldStart},${oldCount} +${newStart},${newCount} @@`)
    out.push(...body)
    idx = end
  }

  return out.join('\n')
}
