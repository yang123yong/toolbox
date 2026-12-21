import test from 'node:test'
import assert from 'node:assert/strict'
import { isPageHidden, onPageVisible, createVisibilityGate } from '../src/utils/pageVisibility.js'

function installFakeDocument() {
  const target = new EventTarget()
  const doc = {
    hidden: false,
    addCalls: 0,
    removeCalls: 0,
    addEventListener(type, listener) {
      if (type === 'visibilitychange') this.addCalls++
      target.addEventListener(type, listener)
    },
    removeEventListener(type, listener) {
      if (type === 'visibilitychange') this.removeCalls++
      target.removeEventListener(type, listener)
    },
    setHidden(hidden) {
      this.hidden = hidden
      target.dispatchEvent(new Event('visibilitychange'))
    },
  }
  globalThis.document = doc
  return doc
}

test('isPageHidden reflects document.hidden state', () => {
  assert.equal(isPageHidden(), false)
  const doc = installFakeDocument()
  try {
    assert.equal(isPageHidden(), false)
    doc.setHidden(true)
    assert.equal(isPageHidden(), true)
    doc.setHidden(false)
    assert.equal(isPageHidden(), false)
  } finally {
    delete globalThis.document
  }
})

test('onPageVisible notifies only on hidden -> visible and cleans up listeners', () => {
  const doc = installFakeDocument()
  try {
    const events = []
    const offA = onPageVisible(() => events.push('a'))
    const offB = onPageVisible(() => events.push('b'))
    assert.equal(doc.addCalls, 1, '多个订阅应共享一个 visibilitychange 监听')

    doc.setHidden(true)
    assert.deepEqual(events, [], '页面隐藏时不应触发恢复回调')
    doc.setHidden(false)
    assert.deepEqual(events, ['a', 'b'], '恢复可见时按注册顺序通知')

    offA()
    offA()
    assert.equal(doc.removeCalls, 0, '仍有订阅者时不移除监听')
    doc.setHidden(true)
    doc.setHidden(false)
    assert.deepEqual(events, ['a', 'b', 'b'])

    offB()
    assert.equal(doc.removeCalls, 1, '最后一个订阅取消后移除监听')
  } finally {
    delete globalThis.document
  }
})

test('createVisibilityGate pauses until visible, replaces callback and disposes cleanly', () => {
  const doc = installFakeDocument()
  try {
    const gate = createVisibilityGate()
    const events = []
    gate.pause(() => events.push('first'))
    gate.pause(() => events.push('second'))
    doc.setHidden(true)
    assert.deepEqual(events, [])
    doc.setHidden(false)
    assert.deepEqual(events, ['second'], '挂起期间更新的回调应生效，且恢复后仅触发一次')

    gate.pause(() => events.push('third'))
    gate.dispose()
    doc.setHidden(true)
    doc.setHidden(false)
    assert.deepEqual(events, ['second'], 'dispose 后不应再触发回调')
    assert.equal(doc.removeCalls, 2)
  } finally {
    delete globalThis.document
  }
})
