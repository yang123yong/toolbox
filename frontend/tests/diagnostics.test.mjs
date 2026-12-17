import test from 'node:test'
import assert from 'node:assert/strict'
import { buildDiagnosticsReport, collectDiagnosticsReport } from '../src/utils/diagnostics.js'
import { recordToolError, getDiagnostics, clearDiagnostics } from '../src/composables/toolFeedback.js'

test('buildDiagnosticsReport merges backend info with redacted frontend errors', () => {
  clearDiagnostics()
  recordToolError('demo-tool', 'run', new Error('token=super-secret failed'))
  const report = buildDiagnosticsReport({ logPath: '/tmp/logs/toolbox.log', logSizeText: '1.2 KB' })
  assert.equal(typeof report.exportedAt, 'string')
  assert.equal(report.backend.logPath, '/tmp/logs/toolbox.log')
  assert.equal(report.frontendErrors.length, 1)
  assert.equal(report.frontendErrors[0].tool, 'demo-tool')
  assert.ok(!JSON.stringify(report).includes('super-secret'))
})

test('frontend diagnostics keep only the latest 100 errors and can be cleared', () => {
  clearDiagnostics()
  for (let i = 0; i < 105; i++) recordToolError('cap-tool', `action-${i}`, new Error(`boom ${i}`))
  const list = getDiagnostics()
  assert.equal(list.length, 100)
  assert.equal(list[0].action, 'action-5')
  assert.equal(list[99].action, 'action-104')
  clearDiagnostics()
  assert.equal(getDiagnostics().length, 0)
})

test('collectDiagnosticsReport includes backend log tail and degrades gracefully', async () => {
  clearDiagnostics()
  const hadWindow = Object.prototype.hasOwnProperty.call(globalThis, 'window')
  const prevWindow = globalThis.window
  try {
    globalThis.window = {
      go: {
        main: {
          App: {
            GetDiagnosticsInfo: async () => ({ logPath: 'C:/data/logs/toolbox.log', logExists: true }),
            ReadRecentLogs: async (lines) => `lines=${lines}\nlog-line token=log-secret`,
          },
        },
      },
    }
    let report = await collectDiagnosticsReport()
    assert.equal(report.backend.logPath, 'C:/data/logs/toolbox.log')
    assert.ok(report.backend.recentLogs.includes('lines=120'))
    assert.ok(!JSON.stringify(report).includes('log-secret'))

    globalThis.window = {
      go: {
        main: {
          App: {
            GetDiagnosticsInfo: async () => { throw new Error('boom') },
            ReadRecentLogs: async () => { throw new Error('io failed') },
          },
        },
      },
    }
    report = await collectDiagnosticsReport()
    assert.ok(report.backend.infoError.includes('boom'))
    assert.ok(report.backend.logError.includes('io failed'))

    delete globalThis.window
    report = await collectDiagnosticsReport()
    assert.deepEqual(report.backend, {})
  } finally {
    if (hadWindow) globalThis.window = prevWindow
    else delete globalThis.window
    clearDiagnostics()
  }
})
