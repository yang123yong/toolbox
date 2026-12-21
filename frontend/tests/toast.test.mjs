import test from 'node:test'
import assert from 'node:assert/strict'
import { useToast } from '../src/composables/useToast.js'

test('showToast 显示消息并在到期后隐藏', (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const toast = useToast()
  assert.equal(toast.toastVisible.value, false)
  assert.equal(toast.toastMessage.value, '')
  assert.equal(toast.toastType.value, 'success')

  toast.showToast('保存成功')
  assert.equal(toast.toastVisible.value, true)
  assert.equal(toast.toastMessage.value, '保存成功')
  assert.equal(toast.toastType.value, 'success')
  t.mock.timers.tick(2199)
  assert.equal(toast.toastVisible.value, true)
  t.mock.timers.tick(1)
  assert.equal(toast.toastVisible.value, false)
})

test('重复调用 showToast 重置计时器并共享同一份状态', (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] })
  const first = useToast()
  const second = useToast()
  assert.equal(first.toastMessage, second.toastMessage)
  assert.equal(first.toastVisible, second.toastVisible)

  first.showToast('警告消息', 'warn', 100)
  assert.equal(second.toastMessage.value, '警告消息')
  assert.equal(second.toastType.value, 'warn')
  t.mock.timers.tick(50)
  second.showToast('错误消息', 'error', 100)
  assert.equal(first.toastMessage.value, '错误消息')
  assert.equal(first.toastType.value, 'error')
  t.mock.timers.tick(50)
  assert.equal(first.toastVisible.value, true)
  t.mock.timers.tick(50)
  assert.equal(first.toastVisible.value, false)
})
