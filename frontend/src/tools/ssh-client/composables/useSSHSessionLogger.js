// useSSHSessionLogger.js: SSH 会话日志录制、ANSI 字符清洗、实时状态追踪与日志导出
import { computed, onUnmounted, ref } from 'vue'
import { ClipboardSetText } from '@wailsjs/runtime/runtime'

// 正则清洗 ANSI 转义序列（颜色代码、光标移动、屏幕清空、字符集切换等控制字符）
export function stripAnsi(text) {
  if (!text) return ''
  return text
    // 1. OSC / DCS / PM / APC 超链接与状态序列: \x1b[]^_] ... (\x07 | \x1b\)
    .replace(/\x1b[\]^_][^\x07\x1b]*(?:\x07|\x1b\\)/g, '')
    // 2. CSI 控制序列: \x1b[ ... [a-zA-Z]
    .replace(/\x1b\[[0-9;?]*[ -/]*[@-~]/g, '')
    // 3. VT100 / ISO-2022 字符集选择序列: \x1b[()*+-./][0-9A-Za-z] (彻底清除 (B 等字符集切换代码)
    .replace(/\x1b[()*+-./][0-9A-Za-z]/g, '')
    // 4. 单字符转义/模式切换序列: \x1b[=><NM78HDEG#%] 等 (如 \x1b=, \x1b>)
    .replace(/\x1b[=><NM78HDEG#%]/g, '')
    // 5. 其它通用单字符转义: \x1b[@-Z\\-_]
    .replace(/\x1b[@-Z\\-_]/g, '')
    // 6. 清除孤立残余的 ESC 字符
    .replace(/\x1b/g, '')
    // 7. 换行回车标准化：Windows/Terminal \r\n -> \n，单独的 \r -> \n
    .replace(/\r\n/g, '\n')
    .replace(/\r/g, '\n')
}

// 格式化时长秒数 -> 01:25 或 01:12:45
export function formatDuration(sec = 0) {
  const s = Math.max(0, Math.floor(sec))
  const hours = Math.floor(s / 3600)
  const minutes = Math.floor((s % 3600) / 60)
  const seconds = s % 60

  const pad = (n) => String(n).padStart(2, '0')
  if (hours > 0) {
    return `${pad(hours)}:${pad(minutes)}:${pad(seconds)}`
  }
  return `${pad(minutes)}:${pad(seconds)}`
}

// 格式化字节数 -> 12.4 KB / 1.5 MB
export function formatBytes(bytes = 0) {
  if (bytes <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(1))} ${sizes[i]}`
}

// 单个会话录制缓冲区上限（约 10 MB 字符数），防止长时间高输出会话无限占用内存
const MAX_RECORD_BYTES = 10 * 1024 * 1024

export function useSSHSessionLogger({ showToast } = {}) {
  // 会话录制状态字典：sessionId -> recordingInfo
  const recordings = ref({})

  // 获取指定会话的录制状态对象（若不存在返回默认结构）
  function getSessionRecord(sessionId) {
    if (!sessionId) return null
    if (!recordings.value[sessionId]) {
      recordings.value[sessionId] = {
        isRecording: false,
        startedAt: null,
        stoppedAt: null,
        durationSeconds: 0,
        rawBytes: 0,
        buffer: [],
        timerId: null,
        hostTitle: '',
        hostDetail: '',
      }
    }
    return recordings.value[sessionId]
  }

  // 开始录制
  function startRecording(session) {
    if (!session || !session.id) return
    const rec = getSessionRecord(session.id)

    if (rec.timerId) {
      clearInterval(rec.timerId)
    }

    rec.isRecording = true
    rec.startedAt = Date.now()
    rec.stoppedAt = null
    rec.durationSeconds = 0
    rec.rawBytes = 0
    rec.buffer = []
    rec.hostTitle = session.title || 'SSH 会话'
    rec.hostDetail = `${session.username || 'root'}@${session.host}:${session.port || 22}`

    // 启动秒表定时器
    rec.timerId = setInterval(() => {
      if (rec.isRecording) {
        rec.durationSeconds = Math.floor((Date.now() - rec.startedAt) / 1000)
      }
    }, 1000)

    showToast?.(`已开始录制会话「${rec.hostTitle}」日志`, 'success')
  }

  // 停止录制
  function stopRecording(sessionId) {
    const rec = recordings.value[sessionId]
    if (!rec || !rec.isRecording) return

    rec.isRecording = false
    rec.stoppedAt = Date.now()
    if (rec.timerId) {
      clearInterval(rec.timerId)
      rec.timerId = null
    }

    showToast?.(`已停止录制，捕获时长: ${formatDuration(rec.durationSeconds)}`, 'info')
  }

  // 捕获终端数据流追加到对应会话日志（达到容量上限自动停止录制并保留已录内容）
  function appendLog(sessionId, text) {
    if (!sessionId || !text) return
    const rec = recordings.value[sessionId]
    if (!rec || !rec.isRecording) return
    if (rec.rawBytes + text.length > MAX_RECORD_BYTES) {
      rec.isRecording = false
      rec.stoppedAt = Date.now()
      if (rec.timerId) {
        clearInterval(rec.timerId)
        rec.timerId = null
      }
      showToast?.(`会话日志录制已达到 ${formatBytes(MAX_RECORD_BYTES)} 上限，已自动停止录制`, 'warn')
      return
    }
    rec.buffer.push(text)
    rec.rawBytes += text.length
  }

  // 会话标签关闭时释放对应录制缓冲与定时器，避免已关闭会话长期占用内存
  function removeSession(sessionId) {
    const rec = recordings.value[sessionId]
    if (!rec) return
    if (rec.timerId) {
      clearInterval(rec.timerId)
      rec.timerId = null
    }
    delete recordings.value[sessionId]
  }

  // 获取整合后的日志文本（支持 ANSI 清洗与元信息头尾拼接）
  function getLogText(sessionId, { cleanAnsi = true, withMeta = true } = {}) {
    const rec = recordings.value[sessionId]
    if (!rec) return ''

    const rawJoined = rec.buffer.join('')
    const processedText = cleanAnsi ? stripAnsi(rawJoined) : rawJoined

    if (!withMeta) {
      return processedText
    }

    const startDateStr = rec.startedAt ? new Date(rec.startedAt).toLocaleString() : '未知'
    const endDateStr = rec.stoppedAt
      ? new Date(rec.stoppedAt).toLocaleString()
      : rec.isRecording
      ? `${new Date().toLocaleString()} (导出时仍处于实时录制中)`
      : '已完成'

    const header = [
      '======================================================================',
      ' Toolbox SSH 终端会话审计日志',
      ` 会话名称: ${rec.hostTitle || '未知'}`,
      ` 目标主机: ${rec.hostDetail || '未知'}`,
      ` 开始时间: ${startDateStr}`,
      ` 结束时间: ${endDateStr}`,
      ` 录制时长: ${formatDuration(rec.durationSeconds)}`,
      '======================================================================\n\n',
    ].join('\n')

    return header + processedText
  }

  // 清空当前录制缓冲区
  function clearLog(sessionId) {
    const rec = recordings.value[sessionId]
    if (!rec) return
    rec.buffer = []
    rec.rawBytes = 0
    rec.durationSeconds = 0
    rec.startedAt = rec.isRecording ? Date.now() : null
    showToast?.('会话日志缓冲区已清空', 'info')
  }

  // 触发本地保存下载 .log 文件
  function downloadLogFile(session, options = {}) {
    if (!session || !session.id) return
    const content = getLogText(session.id, {
      cleanAnsi: options.cleanAnsi !== false,
      withMeta: options.withMeta !== false,
    })

    if (!content.trim()) {
      showToast?.('日志内容为空，无需导出', 'warn')
      return
    }

    try {
      const now = new Date()
      const timeStr = `${now.getFullYear()}${String(now.getMonth() + 1).padStart(2, '0')}${String(
        now.getDate()
      ).padStart(2, '0')}_${String(now.getHours()).padStart(2, '0')}${String(
        now.getMinutes()
      ).padStart(2, '0')}`
      const safeHost = (session.host || 'unknown').replace(/[^a-zA-Z0-9.-]/g, '_')
      const fileName = `ssh_${safeHost}_${timeStr}.log`

      const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = fileName
      a.click()
      URL.revokeObjectURL(url)

      showToast?.(`已导出日志文件「${fileName}」`, 'success')
    } catch (e) {
      showToast?.(`导出日志失败: ${e.message}`, 'error')
    }
  }

  // 复制日志到剪贴板
  async function copyLogText(sessionId, options = {}) {
    const content = getLogText(sessionId, {
      cleanAnsi: options.cleanAnsi !== false,
      withMeta: options.withMeta !== false,
    })

    if (!content.trim()) {
      showToast?.('日志内容为空，无内容可复制', 'warn')
      return false
    }

    let success = false
    try {
      if (ClipboardSetText) {
        await ClipboardSetText(content)
        success = true
      }
    } catch (e) {}

    if (!success) {
      try {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          await navigator.clipboard.writeText(content)
          success = true
        } else {
          const textarea = document.createElement('textarea')
          textarea.value = content
          document.body.appendChild(textarea)
          textarea.select()
          document.execCommand('copy')
          document.body.removeChild(textarea)
          success = true
        }
      } catch (e) {}
    }

    if (success) {
      showToast?.('会话日志已成功复制到剪贴板', 'success')
      return true
    }
    showToast?.('复制失败，请检查系统剪贴板权限', 'error')
    return false
  }

  // 组件卸载时释放所有定时器
  onUnmounted(() => {
    Object.values(recordings.value).forEach((rec) => {
      if (rec?.timerId) {
        clearInterval(rec.timerId)
      }
    })
  })

  return {
    recordings,
    getSessionRecord,
    startRecording,
    stopRecording,
    appendLog,
    removeSession,
    getLogText,
    clearLog,
    downloadLogFile,
    copyLogText,
    formatDuration,
    formatBytes,
  }
}

