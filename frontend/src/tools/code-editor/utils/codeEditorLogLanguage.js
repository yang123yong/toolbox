// codeEditorLogLanguage.js: 日志文件语法高亮（时间戳、日志级别、IP/端口、URL、路径、数字、字符串、键值对、堆栈行）
import { StreamLanguage, HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { Tag } from '@lezer/highlight'

const logTags = {
  timestamp: Tag.define(),
  error: Tag.define(),
  warn: Tag.define(),
  info: Tag.define(),
  debug: Tag.define(),
  ip: Tag.define(),
  url: Tag.define(),
  path: Tag.define(),
  number: Tag.define(),
  string: Tag.define(),
  key: Tag.define(),
  stack: Tag.define(),
}

const logHighlightStyle = HighlightStyle.define([
  { tag: logTags.timestamp, class: 'cm-log-timestamp' },
  { tag: logTags.error, class: 'cm-log-error' },
  { tag: logTags.warn, class: 'cm-log-warn' },
  { tag: logTags.info, class: 'cm-log-info' },
  { tag: logTags.debug, class: 'cm-log-debug' },
  { tag: logTags.ip, class: 'cm-log-ip' },
  { tag: logTags.url, class: 'cm-log-url' },
  { tag: logTags.path, class: 'cm-log-path' },
  { tag: logTags.number, class: 'cm-log-number' },
  { tag: logTags.string, class: 'cm-log-string' },
  { tag: logTags.key, class: 'cm-log-key' },
  { tag: logTags.stack, class: 'cm-log-stack' },
])

const ERROR_LEVELS = new Set(['ERROR', 'FATAL', 'CRITICAL', 'PANIC', 'SEVERE'])
const WARN_LEVELS = new Set(['WARN', 'WARNING', 'NOTICE'])

// 日志级别关键字：大小写不敏感，独立单词匹配
const LEVEL_PATTERN = /^(?:TRACE|DEBUG|INFO|NOTICE|WARN|WARNING|ERROR|FATAL|CRITICAL|PANIC|SEVERE|FINE|FINER|FINEST)(?![A-Za-z0-9_])/i
const LEVEL_WORD_PATTERN = /^(?:TRACE|DEBUG|INFO|NOTICE|WARN|WARNING|ERROR|FATAL|CRITICAL|PANIC|SEVERE|FINE|FINER|FINEST)$/i

const SYSLOG_DATE_PATTERN = /^(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+\d{1,2}\s+\d{2}:\d{2}:\d{2}/
const TIME_ONLY_PATTERN = /^\d{2}:\d{2}:\d{2}(?:[.,]\d{1,9})?/
const ISO_DATETIME_PATTERN = /^\d{4}[-/]\d{2}[-/]\d{2}(?:[T ]\d{2}:\d{2}:\d{2}(?:[.,]\d{1,9})?(?:Z|[+-]\d{2}:?\d{2})?)?/
const NGINX_DATE_PATTERN = /^\[\d{2}\/[A-Za-z]{3}\/\d{4}:\d{2}:\d{2}:\d{2}(?:\s[+-]\d{4})?\]/
const STACK_LINE_PATTERN = /^(?:\s+at\s+|Caused by:|Traceback\b|\s*File ".*", line \d+)/
const URL_PATTERN = /^https?:\/\/[^\s"'<>]+/i
const IPV4_PATTERN = /^(?:\d{1,3}\.){3}\d{1,3}(?::\d{1,5})?/
const IPV6_PATTERN = /^(?:[0-9a-fA-F]{1,4}:){2,7}[0-9a-fA-F]{1,4}(?::\d{1,5})?/
const WIN_PATH_PATTERN = /^[A-Za-z]:\\[^\s"'<>|]+/
const UNIX_PATH_PATTERN = /^\/(?:[\w.@-]+\/)+[\w.@-]*/
const DOUBLE_QUOTE_PATTERN = /^"(?:[^"\\\n]|\\.)*"/
const SINGLE_QUOTE_PATTERN = /^'(?:[^'\\\n]|\\.)*'/
const KEY_VALUE_PATTERN = /^[A-Za-z_][\w.-]*(?==)/
const HEX_NUMBER_PATTERN = /^0x[0-9a-fA-F]+/
const NUMBER_PATTERN = /^\d+(?:\.\d+)?(?:ms|us|ns|s|m|h|KB|MB|GB|TB|B|%)?/i

export function classifyLogLevel(word) {
  const level = String(word || '').toUpperCase()
  if (ERROR_LEVELS.has(level)) return 'logError'
  if (WARN_LEVELS.has(level)) return 'logWarn'
  if (level === 'INFO') return 'logInfo'
  return 'logDebug'
}

// JSON 日志中的 "level":"info" 这类引号内的级别值也按级别着色
function quotedToken(raw) {
  const inner = raw.slice(1, -1)
  if (LEVEL_WORD_PATTERN.test(inner)) return classifyLogLevel(inner)
  return 'logString'
}

export const logStreamParser = {
  startState() {
    return {}
  },
  token(stream) {
    if (stream.sol()) {
      const line = stream.string
      // 堆栈 / 异常行整行弱化显示
      if (STACK_LINE_PATTERN.test(line)) {
        stream.skipToEnd()
        return 'logStack'
      }
      if (stream.match(SYSLOG_DATE_PATTERN, true)) return 'logTimestamp'
      if (stream.match(TIME_ONLY_PATTERN, true)) return 'logTimestamp'
    }

    if (stream.match(NGINX_DATE_PATTERN, true)) return 'logTimestamp'
    if (stream.match(ISO_DATETIME_PATTERN, true)) return 'logTimestamp'

    // 日志级别需满足前后都不是单词字符，避免误染 INFORMATION 之类的单词
    const prevChar = stream.pos > 0 ? stream.string[stream.pos - 1] : ''
    if (!/[A-Za-z0-9_]/.test(prevChar)) {
      const levelMatch = stream.match(LEVEL_PATTERN, true)
      if (levelMatch) return classifyLogLevel(levelMatch[0])
    }

    if (stream.match(URL_PATTERN, true)) return 'logUrl'
    if (stream.match(IPV4_PATTERN, true)) return 'logIp'
    if (stream.match(IPV6_PATTERN, true)) return 'logIp'
    if (stream.match(WIN_PATH_PATTERN, true)) return 'logPath'
    if (stream.match(UNIX_PATH_PATTERN, true)) return 'logPath'
    const doubleQuoted = stream.match(DOUBLE_QUOTE_PATTERN, true)
    if (doubleQuoted) return quotedToken(doubleQuoted[0])
    const singleQuoted = stream.match(SINGLE_QUOTE_PATTERN, true)
    if (singleQuoted) return quotedToken(singleQuoted[0])
    if (stream.match(KEY_VALUE_PATTERN, true)) return 'logKey'
    if (stream.match(HEX_NUMBER_PATTERN, true)) return 'logNumber'
    if (stream.match(NUMBER_PATTERN, true)) return 'logNumber'

    // 普通单词整体跳过，避免长行日志逐字符尝试所有正则
    if (stream.match(/^[A-Za-z_][\w.-]*/, true)) return null
    // 连续空白/标点整体跳过
    if (stream.match(/^[^A-Za-z0-9_'"\[\/\\]+/, true)) return null

    stream.next()
    return null
  },
  tokenTable: {
    logTimestamp: logTags.timestamp,
    logError: logTags.error,
    logWarn: logTags.warn,
    logInfo: logTags.info,
    logDebug: logTags.debug,
    logIp: logTags.ip,
    logUrl: logTags.url,
    logPath: logTags.path,
    logNumber: logTags.number,
    logString: logTags.string,
    logKey: logTags.key,
    logStack: logTags.stack,
  },
}

export function logLanguageSupport() {
  return [StreamLanguage.define(logStreamParser), syntaxHighlighting(logHighlightStyle)]
}
