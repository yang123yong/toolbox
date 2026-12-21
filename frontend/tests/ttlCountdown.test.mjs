import test from 'node:test'
import assert from 'node:assert/strict'
import { createTtlCountdown } from '../src/tools/redis-client/utils/ttlCountdown.js'

test('ttl countdown computes remaining seconds from absolute deadline without drift', () => {
  const realNow = Date.now
  let now = 1_700_000_000_000
  Date.now = () => now
  try {
    const countdown = createTtlCountdown()
    assert.equal(countdown.remaining(), null, '未同步 TTL 时不产生倒计时')

    countdown.sync(10)
    assert.equal(countdown.remaining(), 10)

    // 模拟窗口隐藏或后台节流 3.5 秒后重新计算，仍应按绝对到期时间得到正确剩余秒数
    now += 3500
    assert.equal(countdown.remaining(), 7)

    now += 6500
    assert.equal(countdown.remaining(), 0, '到期后剩余秒数归零')

    countdown.sync(-1)
    assert.equal(countdown.remaining(), null, '永久键不应产生倒计时')

    countdown.sync(30)
    countdown.reset()
    assert.equal(countdown.remaining(), null, 'reset 后应清除倒计时')
  } finally {
    Date.now = realNow
  }
})
