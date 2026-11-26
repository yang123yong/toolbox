// archiverPrefs.js: 压缩与解压工作台偏好持久化（写入 toolbox.db）与纯路径辅助函数
import { writeStorage } from '../../../utils/storage.js'

export const ARCHIVER_PREFS_STORAGE_KEY = 'toolbox.archiver.prefs_v1'

const VALID_FORMATS = new Set(['zip', 'tar.gz', 'tar'])
const VALID_LEVELS = new Set(['store', 'fast', 'default', 'best'])

export const DEFAULT_ARCHIVER_PREFS = {
  format: 'zip',
  compressionLevel: 'default',
  overwrite: true,
  recentArchives: [],
}

export function normalizeArchiverPrefs(parsed) {
  if (!parsed || typeof parsed !== 'object') {
    return structuredClone(DEFAULT_ARCHIVER_PREFS)
  }
  const recent = Array.isArray(parsed.recentArchives)
    ? parsed.recentArchives
        .filter((item) => typeof item === 'string' && item.trim())
        .slice(0, 8)
    : []

  return {
    format: VALID_FORMATS.has(parsed.format) ? parsed.format : DEFAULT_ARCHIVER_PREFS.format,
    compressionLevel: VALID_LEVELS.has(parsed.compressionLevel)
      ? parsed.compressionLevel
      : DEFAULT_ARCHIVER_PREFS.compressionLevel,
    overwrite: typeof parsed.overwrite === 'boolean' ? parsed.overwrite : DEFAULT_ARCHIVER_PREFS.overwrite,
    recentArchives: recent,
  }
}

export function loadArchiverPrefs() {
  try {
    const raw = (globalThis.localStorage || window.localStorage).getItem(ARCHIVER_PREFS_STORAGE_KEY)
    if (!raw) return structuredClone(DEFAULT_ARCHIVER_PREFS)
    return normalizeArchiverPrefs(JSON.parse(raw))
  } catch {
    return structuredClone(DEFAULT_ARCHIVER_PREFS)
  }
}

export function saveArchiverPrefs(patch) {
  if (!patch || typeof patch !== 'object') return
  const current = loadArchiverPrefs()
  const merged = {
    ...current,
    ...patch,
    recentArchives: Array.isArray(patch.recentArchives) ? patch.recentArchives : current.recentArchives,
  }
  const next = normalizeArchiverPrefs(merged)
  try {
    writeStorage('archiver', ARCHIVER_PREFS_STORAGE_KEY, JSON.stringify(next))
  } catch {
    // 兼容非浏览器单元测试环境
  }
}

export function recordRecentArchive(filePath) {
  const path = String(filePath || '').trim()
  if (!path) return
  const current = loadArchiverPrefs()
  const next = [path, ...current.recentArchives.filter((p) => p !== path)].slice(0, 8)
  saveArchiverPrefs({ recentArchives: next })
}

// 切换格式时同步替换归档输出文件扩展名
export function replaceArchiveExt(archivePath, format) {
  const raw = String(archivePath || '').trim()
  const ext = format === 'tar.gz' ? '.tar.gz' : format === 'tar' ? '.tar' : '.zip'
  if (!raw) return ''
  const stripped = raw.replace(/\.(tar\.gz|tar\.bz2|tgz|tbz2|zip|tar)$/i, '')
  return `${stripped}${ext}`
}

// 追加并去重源文件列表
export function mergeSourcePaths(existing, added) {
  const base = Array.isArray(existing) ? existing : []
  const extra = Array.isArray(added) ? added : added ? [added] : []
  const seen = new Set(base)
  const out = [...base]
  for (const item of extra) {
    const clean = String(item || '').trim()
    if (clean && !seen.has(clean)) {
      seen.add(clean)
      out.push(clean)
    }
  }
  return out
}

export function isSupportedArchiveFilename(filePath) {
  const lower = String(filePath || '').toLowerCase()
  return (
    lower.endsWith('.zip') ||
    lower.endsWith('.tar.gz') ||
    lower.endsWith('.tgz') ||
    lower.endsWith('.tar.bz2') ||
    lower.endsWith('.tbz2') ||
    lower.endsWith('.tar')
  )
}
