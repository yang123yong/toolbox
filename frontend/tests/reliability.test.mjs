import test from 'node:test'
import assert from 'node:assert/strict'
import { createRenderer, nextTick } from 'vue'
import { useToolRunner } from '../src/composables/useToolRunner.js'
import { useToolFeedback, errorMessage, getDiagnostics } from '../src/composables/toolFeedback.js'
import { writeStorage } from '../src/utils/storage.js'
import { readProfiles, saveProfiles } from '../src/utils/secureProfiles.js'
import { useNotepadState } from '../src/tools/quick-notepad/composables/useNotepadState.js'

const storage = new Map()
globalThis.localStorage = {
  getItem: key => storage.get(key) ?? null,
  setItem: (key, value) => storage.set(key, String(value)),
  removeItem: key => storage.delete(key),
}
globalThis.window = { localStorage, addEventListener() {}, removeEventListener() {}, confirm: () => true, dispatchEvent() {}, go: {main: {App: {}}} }
globalThis.document = { documentElement: {setAttribute() {}, classList: {add() {}, remove() {}}} }
const api = window.go.main.App
const deferred = () => { let resolve, reject; const promise = new Promise((a,b) => {resolve=a; reject=b}); return {promise,resolve,reject} }
const nativeTimeout = globalThis.setTimeout
globalThis.setTimeout = (...args) => { const timer = nativeTimeout(...args); timer.unref(); return timer }

test('overlapping requests keep their own result and the latest connection state', async () => {
  const first = deferred(), second = deferred()
  api.RunTool = (_, raw) => JSON.parse(raw).id === 1 ? first.promise : second.promise
  const runner = useToolRunner('test-overlap')
  const old = runner.run({id: 1}), latest = runner.run({id: 2})
  second.resolve({id: 2, connected: false})
  assert.equal((await latest).id, 2)
  assert.equal(runner.state.running, true)
  first.resolve({id: 1, connected: true})
  assert.equal((await old).id, 1)
  assert.equal(runner.state.result.id, 2)
  assert.equal(runner.state.connection, 'disconnected')
  assert.equal(runner.state.running, false)
})

test('reset invalidates late foreground and connection results', async () => {
  const request = deferred(); api.RunTool = () => request.promise
  const runner = useToolRunner('test-reset')
  const operation = runner.run({})
  runner.reset(); request.resolve({connected: true})
  await operation
  assert.equal(runner.state.status, 'idle')
  assert.notEqual(runner.state.connection, 'connected')
})

test('status polling updates connection state and a successful retry clears an error', async () => {
  const runner = useToolRunner('test-polling')
  api.RunTool = async () => ({connected:true})
  await runner.silentRun({action:'status'})
  assert.equal(runner.state.connection,'connected')
  api.RunTool = async () => {throw new Error('offline')}
  await runner.silentRun({action:'status'})
  assert.equal(runner.state.connection,'unknown')
  await runner.silentRun({action:'save'})
  assert.equal(runner.state.status,'error')
  api.RunTool = async () => ({success:true})
  await runner.silentRun({action:'save'})
  assert.equal(runner.state.status,'ok')
  assert.equal(runner.state.error,'')
})

test('background failure is observable and diagnostic secrets are redacted', async () => {
  api.RunTool = async () => { throw new Error('Authorization: Bearer test-secret password="two words"') }
  const runner = useToolRunner('test-errors')
  await assert.rejects(runner.silentRun({action: 'save-all'}, {throwOnError: true}), /已隐藏/)
  assert.equal(runner.state.status, 'error')
  const output = JSON.stringify(getDiagnostics())
  assert.ok(!output.includes('test-secret'))
  assert.ok(!output.includes('two words'))
  assert.ok(!errorMessage('redis://user:sample-secret@host').includes('sample-secret'))
})

test('quota failure shows failed save instead of success', () => {
  const saved = localStorage.setItem
  localStorage.setItem = () => {throw new Error('QuotaExceededError')}
  try {
    assert.throws(() => writeStorage('test-quota','key','value'), /Quota/)
    assert.equal(useToolFeedback('test-quota').saveState, 'error')
  } finally {localStorage.setItem = saved}
})

test('legacy credentials migrate only after protected save succeeds', async () => {
  const key = 'toolbox.ssh.hosts_v1'
  const original = JSON.stringify([{id:'a',password:'fixture-secret'}])
  storage.set(key, original)
  api.SaveSecureProfiles = async () => {throw new Error('protected store unavailable')}
  await assert.rejects(readProfiles(key), /unavailable/)
  assert.equal(storage.get(key), original)
  let protectedData
  api.SaveSecureProfiles = async (_, raw) => {protectedData = raw}
  assert.equal((await readProfiles(key))[0].id, 'a')
  assert.equal(protectedData, original)
  assert.equal(JSON.parse(storage.get(key)).secureRef, key)
  assert.ok(!storage.get(key).includes('fixture-secret'))
})

test('profile saves serialize immutable snapshots and metadata counts', async () => {
  const gate = deferred(), writes = []
  api.SaveSecureProfiles = async (_, raw) => {writes.push(JSON.parse(raw)); if(writes.length===1) await gate.promise}
  const profiles = [{id: 'a'}], key = 'toolbox_redis_bookmarks'
  const first = saveProfiles('test-profiles', key, profiles)
  profiles.push({id:'b'})
  const second = saveProfiles('test-profiles', key, profiles)
  await Promise.resolve(); await Promise.resolve()
  gate.resolve(); await Promise.all([first,second])
  assert.deepEqual(writes.map(list => list.length), [1,2])
  assert.equal(JSON.parse(storage.get(key)).count, 2)
})

const renderer = createRenderer({
  createElement: () => ({}), createText: () => ({}), createComment: () => ({}),
  insert() {}, remove() {}, setText() {}, setElementText() {}, parentNode() {}, nextSibling() {}, patchProp() {},
})
function mountState(runner) {
  let model
  const app = renderer.createApp({setup() {model = useNotepadState(runner); return () => null}})
  app.mount({})
  return {model, app}
}

test('notebook save queue preserves edits typed during a pending save', async () => {
  const gate = deferred(), saves=[]
  const snapshot = {revision:'r0', nodes:[{id:'a.txt',parentId:'',type:'file',name:'a.txt',content:'initial'}],activeId:'a.txt',openTabs:['a.txt']}
  const {model,app} = mountState({run:async()=>snapshot, silentRun:async payload => {
    saves.push(payload)
    if(saves.length === 1) await gate.promise
    return {...payload, revision:'r'+saves.length, idMap:{'a.txt':'a.txt'}}
  }})
  await model.loadData()
  model.activeFile.value.content = 'first'; model.triggerSave()
  const first = model.flushSave()
  model.activeFile.value.content = 'second'; model.triggerSave()
  const second = model.flushSave()
  gate.resolve(); await Promise.all([first,second])
  assert.deepEqual(saves.map(save => save.nodes[0].content), ['first','second'])
  assert.deepEqual(saves.map(save => save.revision), ['r0','r1'])
  assert.equal(model.activeFile.value.content,'second')
  assert.equal(useToolFeedback('quick-notepad').saveState,'saved')
  app.unmount()
})

test('notebook conflicts retain the draft and support retry', async () => {
  let fail = true
  const {model,app} = mountState({run:async()=>({revision:'r0', nodes:[{id:'a',name:'a',type:'file',content:''}],activeId:'a'}), silentRun:async payload => {
    if(fail) throw new Error('revision conflict')
    return {...payload,revision:'r1'}
  }})
  await model.loadData(); model.activeFile.value.content='keep me'; model.triggerSave()
  assert.equal(await model.flushSave(),false)
  assert.equal(model.activeFile.value.content,'keep me')
  assert.equal(useToolFeedback('quick-notepad').saveState,'error')
  fail=false; assert.equal(await model.flushSave(),true)
  app.unmount()
})

test('failed notebook saves retain the draft when switching away and back', async () => {
  const runner={run:async()=>({revision:'r0',nodes:[{id:'a',type:'file',name:'a',content:''}],activeId:'a'}),silentRun:async()=>{throw new Error('disk unavailable')}}
  const first=mountState(runner)
  await first.model.loadData()
  first.model.activeFile.value.content='draft across navigation'
  first.model.triggerSave()
  await first.model.flushSave()
  first.app.unmount()
  await Promise.resolve()
  const second=mountState({...runner,silentRun:async payload=>({...payload,revision:'r1'})})
  await second.model.loadData()
  assert.equal(second.model.activeFile.value.content,'draft across navigation')
  assert.equal(await second.model.flushSave(),true)
  second.app.unmount()
})

test('notepad modals open and handle actions safely with or without flushSave', async () => {
  const { useNotepadModals } = await import('../src/tools/quick-notepad/composables/useNotepadModals.js')
  let flushed = false
  const state = {
    revision: 'r0',
    nodes: [
      { id: 'f1', parentId: '', type: 'file', name: 'demo.txt', content: 'hello' },
      { id: 'dir1', parentId: '', type: 'folder', name: 'notes' },
    ],
    openTabs: ['f1'],
    activeId: 'f1',
  }
  const runner = { run: async () => ({}) }
  const modalsWithFlush = useNotepadModals({
    state,
    activeFile: { value: state.nodes[0] },
    getNodeDisplayName: n => n.name,
    runner,
    triggerSave: () => {},
    flushSave: async () => { flushed = true; return true },
  })

  await modalsWithFlush.openCreateModal('file')
  assert.equal(flushed, true)
  assert.equal(modalsWithFlush.modals.create.visible, true)
  assert.equal(modalsWithFlush.modals.create.type, 'file')

  await modalsWithFlush.openDeleteModal('f1', 'soft')
  assert.equal(modalsWithFlush.modals.delete.visible, true)
  assert.equal(modalsWithFlush.modals.delete.deleteType, 'soft')

  // Verify resilience even if flushSave is omitted
  const modalsWithoutFlush = useNotepadModals({
    state,
    activeFile: { value: state.nodes[0] },
    getNodeDisplayName: n => n.name,
    runner,
    triggerSave: () => {},
  })
  await modalsWithoutFlush.openCreateModal('folder')
  assert.equal(modalsWithoutFlush.modals.create.visible, true)
  assert.equal(modalsWithoutFlush.modals.create.type, 'folder')

  await modalsWithoutFlush.openDeleteModal('dir1', 'hard')
  assert.equal(modalsWithoutFlush.modals.delete.visible, true)
  assert.equal(modalsWithoutFlush.modals.delete.deleteType, 'hard')
})

test('hidden tools survive initialization while truly new tools appear', async () => {
  storage.clear()
  storage.set('toolbox.preferences.visible_tools_v4', JSON.stringify(['a']))
  const {usePreferences} = await import('../src/composables/usePreferences.js')
  const preferences = usePreferences()
  preferences.prune(['a','b']); await nextTick()
  assert.deepEqual([...preferences.visibleTools.value], ['a'])
  preferences.prune(['a','b','c']); await nextTick()
  assert.deepEqual([...preferences.visibleTools.value], ['a','c'])
  preferences.setAllToolsVisible([],false); await nextTick()
  preferences.prune(['a','b','c']); await nextTick()
  assert.equal(preferences.visibleTools.value.length,0)
})

test('backup validation and encryption reject invalid input before writes', async () => {
  const {useDataBackup} = await import('../src/composables/useDataBackup.js')
  const backup=useDataBackup()
  assert.equal(backup.inspectBackupFile(JSON.stringify({app:'Toolbox',version:'99',modules:[]})).isValid,false)
  await assert.rejects(backup.applyRestoreData({notebook:{nodes:[null]}}), /无效/)
  assert.equal(backup.isImporting.value,false)
  await assert.rejects(backup.exportBackup({enableEncryption:true,includeCredentials:true}), /密码/)
})

test('failed backup restore rolls back settings and keeps a recovery point', async () => {
  const {useDataBackup, STORAGE_KEYS} = await import('../src/composables/useDataBackup.js')
  const backup=useDataBackup(), saved=localStorage.setItem
  storage.set(STORAGE_KEYS.BROWSER_BOOKMARKS,JSON.stringify([{url:'https://example.org'}]))
  const original=storage.get(STORAGE_KEYS.BROWSER_BOOKMARKS)
  let recovery
  api.SaveRestorePoint=async raw=>{recovery=JSON.parse(raw)}
  let fail=true
  localStorage.setItem=(key,value)=>{if(fail && key===STORAGE_KEYS.PREF_THEME){fail=false;throw new Error('quota failure')} return saved(key,value)}
  try {
    await assert.rejects(backup.applyRestoreData({browser:{bookmarks:[{url:'https://example.com'}]},preferences:{theme:'light'}}, {mode:'overwrite'}), /已回滚/)
    assert.equal(storage.get(STORAGE_KEYS.BROWSER_BOOKMARKS),original)
    assert.ok(recovery.browser)
    assert.equal(backup.isImporting.value,false)
  } finally {localStorage.setItem=saved}
})
