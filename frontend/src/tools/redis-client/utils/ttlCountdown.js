// TTL 倒计时辅助：按绝对到期时间戳计算剩余秒数，避免后台节流或暂停导致逐秒递减漂移
export function createTtlCountdown() {
  let deadlineAt = 0

  // 同步服务端返回或用户设置的 TTL（秒）；-1/0 表示永久或已过期
  function sync(ttl) {
    const seconds = Number(ttl)
    deadlineAt = Number.isFinite(seconds) && seconds > 0 ? Date.now() + seconds * 1000 : 0
  }

  // 计算当前剩余秒数；未设置到期时间时返回 null
  function remaining(now = Date.now()) {
    if (!deadlineAt) return null
    return Math.max(0, Math.ceil((deadlineAt - now) / 1000))
  }

  function reset() {
    deadlineAt = 0
  }

  return { sync, remaining, reset }
}
