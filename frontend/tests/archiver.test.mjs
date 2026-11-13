import test from 'node:test'
import assert from 'node:assert/strict'
import { useArchiver, formatBytes } from '../src/tools/archiver/composables/useArchiver.js'
import { getAndClearPendingOpenFile } from '../src/tools/code-editor/composables/codeEditorBridge.js'

const eventListeners = new Map()
globalThis.window = {
  addEventListener(event, fn) {
    if (!eventListeners.has(event)) eventListeners.set(event, [])
    eventListeners.get(event).push(fn)
  },
  removeEventListener(event, fn) {
    if (eventListeners.has(event)) {
      const arr = eventListeners.get(event).filter((f) => f !== fn)
      eventListeners.set(event, arr)
    }
  },
  dispatchEvent(event) {
    const list = eventListeners.get(event.type) || []
    for (const fn of list) fn(event)
    return true
  },
}

test('formatBytes utility formats human-readable file sizes correctly', () => {
  assert.equal(formatBytes(0), '0 B')
  assert.equal(formatBytes(500), '500 B')
  assert.equal(formatBytes(1024), '1.0 KB')
  assert.equal(formatBytes(1536), '1.5 KB')
  assert.equal(formatBytes(1048576), '1.0 MB')
  assert.equal(formatBytes(1073741824), '1.0 GB')
})

test('archiver initializes with empty state and root breadcrumb', () => {
  const arch = useArchiver({
    runTool: async () => {},
  })

  assert.equal(arch.archivePath.value, '')
  assert.equal(arch.inspectData.value, null)
  assert.equal(arch.currentDir.value, '')
  assert.equal(arch.currentEntries.value.length, 0)
  assert.deepEqual(arch.breadcrumbs.value, [{ name: '根目录 (/)', path: '' }])
  assert.equal(arch.isAllSelected.value, false)
})

test('archiver opens archive, parses entries and computes directory tree', async () => {
  const mockInspectData = {
    archivePath: 'D:/test/backup.zip',
    format: 'ZIP',
    totalFiles: 2,
    totalDirs: 1,
    uncompressedSize: 5000,
    compressedSize: 2000,
    ratio: '60.0%',
    entries: [
      {
        path: 'src',
        name: 'src',
        parentDir: '',
        isDir: true,
        size: 0,
        packedSize: 0,
        modTime: '2026-11-12 12:00:00',
        crc32: '',
      },
      {
        path: 'src/app.js',
        name: 'app.js',
        parentDir: 'src',
        isDir: false,
        size: 2000,
        packedSize: 800,
        modTime: '2026-11-12 12:00:00',
        crc32: 'A1B2C3D4',
      },
      {
        path: 'readme.md',
        name: 'readme.md',
        parentDir: '',
        isDir: false,
        size: 3000,
        packedSize: 1200,
        modTime: '2026-11-12 12:00:00',
        crc32: 'E5F60718',
      },
    ],
  }

  const arch = useArchiver({
    runTool: async (payload) => {
      if (payload.action === 'inspect') {
        return mockInspectData
      }
      throw new Error(`Unexpected action: ${payload.action}`)
    },
  })

  await arch.openArchive('D:/test/backup.zip')

  assert.equal(arch.archivePath.value, 'D:/test/backup.zip')
  assert.equal(arch.inspectData.value.format, 'ZIP')

  // 根目录下直接子节点只有 `src` (目录) 和 `readme.md` (文件)
  assert.equal(arch.currentEntries.value.length, 2)
  assert.equal(arch.currentEntries.value[0].name, 'src')
  assert.equal(arch.currentEntries.value[1].name, 'readme.md')

  // 进入 src 目录
  arch.enterDir('src')
  assert.equal(arch.currentDir.value, 'src')
  assert.equal(arch.currentEntries.value.length, 1)
  assert.equal(arch.currentEntries.value[0].name, 'app.js')

  // 校验面包屑
  assert.deepEqual(arch.breadcrumbs.value, [
    { name: '根目录 (/)', path: '' },
    { name: 'src', path: 'src' },
  ])

  // 返回上一级
  arch.navigateUp()
  assert.equal(arch.currentDir.value, '')
  assert.equal(arch.currentEntries.value.length, 2)
})

test('archiver selection controls and batch toggle', async () => {
  const mockInspectData = {
    archivePath: 'D:/test/files.zip',
    format: 'ZIP',
    totalFiles: 2,
    totalDirs: 0,
    entries: [
      { path: 'a.txt', name: 'a.txt', parentDir: '', isDir: false },
      { path: 'b.txt', name: 'b.txt', parentDir: '', isDir: false },
    ],
  }

  const arch = useArchiver({
    runTool: async () => mockInspectData,
  })

  await arch.openArchive('D:/test/files.zip')

  assert.equal(arch.selectedPaths.value.size, 0)
  assert.equal(arch.isAllSelected.value, false)

  // 单选 a.txt
  arch.toggleSelect('a.txt')
  assert.equal(arch.selectedPaths.value.has('a.txt'), true)
  assert.equal(arch.isAllSelected.value, false)

  // 全选
  arch.toggleSelectAll()
  assert.equal(arch.isAllSelected.value, true)
  assert.equal(arch.selectedPaths.value.size, 2)

  // 反选/全部取消
  arch.toggleSelectAll()
  assert.equal(arch.selectedPaths.value.size, 0)
  assert.equal(arch.isAllSelected.value, false)
})

test('archiver extract and compress modal execution flows', async () => {
  let extractCalledWith = null
  let compressCalledWith = null

  const arch = useArchiver({
    runTool: async (payload) => {
      if (payload.action === 'extract') {
        extractCalledWith = payload
        return { extractedCount: 2, skippedCount: 0, targetDir: payload.targetDir, durationMs: 15 }
      }
      if (payload.action === 'compress') {
        compressCalledWith = payload
        return {
          archivePath: payload.archivePath,
          totalFiles: 1,
          originalSize: 100,
          compressedSize: 50,
          ratio: '50.0%',
          durationMs: 20,
        }
      }
      if (payload.action === 'inspect') {
        return {
          archivePath: payload.archivePath,
          format: 'ZIP',
          totalFiles: 1,
          totalDirs: 0,
          entries: [],
        }
      }
      return {}
    },
  })

  arch.archivePath.value = 'D:/test/test.zip'
  arch.selectedPaths.value = new Set(['a.txt'])

  // 测试解压
  await arch.promptExtract({ selectedOnly: true })
  assert.equal(arch.extractModal.value.visible, true)
  assert.equal(arch.extractModal.value.selectedOnly, true)

  arch.extractModal.value.targetDir = 'D:/test/out'
  await arch.executeExtract()

  assert.equal(extractCalledWith.archivePath, 'D:/test/test.zip')
  assert.equal(extractCalledWith.targetDir, 'D:/test/out')
  assert.deepEqual(extractCalledWith.selectedFiles, ['a.txt'])
  assert.equal(arch.extractModal.value.visible, false)

  // 测试压缩
  arch.promptCompress()
  assert.equal(arch.compressModal.value.visible, true)

  arch.compressModal.value.sourcePaths = ['D:/data/docs']
  arch.compressModal.value.archivePath = 'D:/data/backup.zip'
  arch.compressModal.value.format = 'zip'
  arch.compressModal.value.compressionLevel = 'best'

  await arch.executeCompress()
  assert.equal(compressCalledWith.archivePath, 'D:/data/backup.zip')
  assert.deepEqual(compressCalledWith.sourcePaths, ['D:/data/docs'])
  assert.equal(compressCalledWith.compressionLevel, 'best')
  assert.equal(arch.compressModal.value.visible, false)
})

test('archiver openInEditor extracts single file to temp and notifies editor', async () => {
  let extractTempPayload = null
  let toolOpenedDetail = null

  // 模拟 window 事件系统
  globalThis.window.addEventListener('toolbox:open-tool', (e) => {
    toolOpenedDetail = e.detail
  })

  const arch = useArchiver({
    runTool: async (payload) => {
      if (payload.action === 'extract-temp') {
        extractTempPayload = payload
        return {
          filePath: 'C:/Users/temp/mes_boot.sql',
          fileName: 'mes_boot.sql',
          size: 1024,
        }
      }
      return null
    },
  })

  arch.archivePath.value = 'D:/test/0903数据库.zip'
  const entry = {
    path: '0903数据库/mes_boot.sql',
    name: 'mes_boot.sql',
    isDir: false,
    size: 1024,
  }

  await arch.openInEditor(entry)

  assert.equal(extractTempPayload.action, 'extract-temp')
  assert.equal(extractTempPayload.archivePath, 'D:/test/0903数据库.zip')
  assert.equal(extractTempPayload.internalPath, '0903数据库/mes_boot.sql')
  assert.equal(toolOpenedDetail.id, 'code-editor')
  assert.equal(toolOpenedDetail.filePath, 'C:/Users/temp/mes_boot.sql')
  assert.equal(getAndClearPendingOpenFile(), 'C:/Users/temp/mes_boot.sql')
})

test('archiver context menu registration check and toggle', async () => {
  let isRegistered = false
  const calls = []

  const arch = useArchiver({
    runTool: async (payload) => {
      calls.push(payload.action)
      if (payload.action === 'check-context-menu') {
        return { registered: isRegistered }
      }
      if (payload.action === 'register-context-menu') {
        isRegistered = true
        return { success: true, message: '已成功添加' }
      }
      if (payload.action === 'unregister-context-menu') {
        isRegistered = false
        return { success: true, message: '已移除' }
      }
      throw new Error(`Unexpected: ${payload.action}`)
    },
  })

  // 初始检查
  await arch.checkContextMenuStatus()
  assert.equal(arch.isContextMenuRegistered.value, false)

  // 切换为注册
  await arch.toggleContextMenuRegistration()
  assert.equal(arch.isContextMenuRegistered.value, true)

  // 再次切换为注销
  await arch.toggleContextMenuRegistration()
  assert.equal(arch.isContextMenuRegistered.value, false)

  assert.deepEqual(calls, [
    'check-context-menu',
    'register-context-menu',
    'check-context-menu',
    'unregister-context-menu',
    'check-context-menu',
  ])
})

test('archiver promptCompress pre-fills sources and calculates archive path', () => {
  const arch = useArchiver({
    runTool: async () => {},
  })

  // 传入单个文件夹
  arch.promptCompress(['D:/projects/my-app'])
  assert.equal(arch.compressModal.value.visible, true)
  assert.deepEqual(arch.compressModal.value.sourcePaths, ['D:/projects/my-app'])
  assert.equal(arch.compressModal.value.archivePath, 'D:/projects/my-app.zip')

  // 传入单个文件
  arch.promptCompress('C:/logs/error.log')
  assert.equal(arch.compressModal.value.visible, true)
  assert.deepEqual(arch.compressModal.value.sourcePaths, ['C:/logs/error.log'])
  assert.equal(arch.compressModal.value.archivePath, 'C:/logs/error.zip')
})


