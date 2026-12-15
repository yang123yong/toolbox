import test from 'node:test'
import assert from 'node:assert/strict'
import { nextTick } from 'vue'

// Mock localStorage & Wails KV bridge before importing app modules
const store = new Map()
const sqliteKV = new Map()

globalThis.localStorage = {
  getItem(key) {
    return store.has(key) ? store.get(key) : null
  },
  setItem(key, value) {
    store.set(key, String(value))
  },
  removeItem(key) {
    store.delete(key)
  },
  clear() {
    store.clear()
  },
}

globalThis.window = {
  addEventListener() {},
  removeEventListener() {},
  dispatchEvent() {},
  localStorage: globalThis.localStorage,
  go: {
    main: {
      App: {
        async SetConfigItem(k, v) {
          sqliteKV.set(k, v)
        },
        async GetConfigSnapshot() {
          return Object.fromEntries(sqliteKV.entries())
        },
      },
    },
  },
}

globalThis.document = {
  documentElement: {
    setAttribute() {},
    classList: { add() {}, remove() {} },
  },
}

import {
  KEY_LAST_SESSION,
  buildSessionPayload,
  sanitizeSessionPayload,
  persistWorkspaceSession,
  loadWorkspaceSession,
} from '../src/utils/sessionState.js'
import { flushSQLiteWrites } from '../src/utils/sqliteStore.js'
import { reloadPreferences, usePreferences } from '../src/composables/usePreferences.js'

const CATALOG_MAP = {
  'socket-sniffer': { id: 'socket-sniffer', name: 'Socket 抓包' },
  'database-client': { id: 'database-client', name: '数据库管理工具' },
  'code-editor': { id: 'code-editor', name: '代码编辑器' },
}

test('persistWorkspaceSession and loadWorkspaceSession round-trip valid tool tabs', async () => {
  store.clear()
  sqliteKV.clear()

  const ok = persistWorkspaceSession({
    openTabs: [
      { id: 'socket-sniffer', name: 'Socket 抓包' },
      { id: 'database-client', name: '数据库管理工具' },
    ],
    activeTabId: 'socket-sniffer',
    view: 'list',
    listMode: 'category',
    activeCategory: 'network',
  })
  assert.equal(ok, true)
  await flushSQLiteWrites(300)

  assert.ok(sqliteKV.has(KEY_LAST_SESSION))
  const restored = loadWorkspaceSession(CATALOG_MAP)
  assert.deepEqual(restored, {
    openTabIds: ['socket-sniffer', 'database-client'],
    activeTabId: 'socket-sniffer',
    view: 'list',
    listMode: 'category',
    activeCategory: 'network',
  })
})

test('sanitizeSessionPayload strips unknown tools, duplicates, and pet window', () => {
  const cleaned = sanitizeSessionPayload(
    {
      openTabIds: ['code-editor', 'unknown-tool', 'code-editor', 'pet', 'socket-sniffer'],
      activeTabId: 'unknown-tool',
      view: 'invalid-view',
      listMode: 'unknown-mode',
      activeCategory: 'ignored-cat',
    },
    CATALOG_MAP
  )
  assert.deepEqual(cleaned, {
    openTabIds: ['code-editor', 'socket-sniffer'],
    activeTabId: 'socket-sniffer',
    view: 'home',
    listMode: 'all',
    activeCategory: '',
  })

  // 若 activeTabId 合法但遗漏在 openTabIds 外，自动补齐
  const recovered = sanitizeSessionPayload(
    { openTabIds: ['code-editor'], activeTabId: 'socket-sniffer' },
    CATALOG_MAP
  )
  assert.deepEqual(recovered.openTabIds, ['code-editor', 'socket-sniffer'])
  assert.equal(recovered.activeTabId, 'socket-sniffer')
  assert.equal(sanitizeSessionPayload('{bad json', CATALOG_MAP), null)
})

test('buildSessionPayload deduplicates tabs and caps output shape', () => {
  const built = buildSessionPayload({
    openTabs: [{ id: 'code-editor' }, { id: 'code-editor' }, { id: 'pet' }, { id: 'database-client' }],
    activeTabId: 'database-client',
    view: 'home',
  })
  assert.deepEqual(built.openTabIds, ['code-editor', 'database-client'])
  assert.equal(built.activeTabId, 'database-client')
  assert.equal(typeof built.updatedAt, 'number')
})

test('restoreSession preference defaults to true and persists toggling', async () => {
  store.clear()
  reloadPreferences()
  const { restoreSession, toggleRestoreSession, setRestoreSession } = usePreferences()

  assert.equal(restoreSession.value, true)
  toggleRestoreSession()
  await nextTick()
  assert.equal(restoreSession.value, false)
  assert.equal(store.get('toolbox.preferences.restore_session'), '0')

  setRestoreSession(true)
  await nextTick()
  assert.equal(restoreSession.value, true)
  assert.equal(store.get('toolbox.preferences.restore_session'), '1')
})
