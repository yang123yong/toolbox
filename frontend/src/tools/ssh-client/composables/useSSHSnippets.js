import { writeStorage } from '../../../utils/storage.js'
// useSSHSnippets.js: SSH 常用快捷指令簿状态管理、分组检索、参数占位符提取与本地持久化
import { computed, getCurrentScope, onScopeDispose, ref } from 'vue'

const STORAGE_KEY = 'toolbox.ssh.snippets'

// 开箱即用高频运维预设指令集 (含系统监控、日志排查、Docker、网络等实用集合)
const DEFAULT_SNIPPETS = [
  // ==================== 1. 日志排查 (高频核心) ====================
  {
    id: 'log-tail-app',
    title: '实时跟踪应用日志 (尾部200行)',
    group: '日志排查',
    command: 'tail -n 200 -f {{log_file}}',
    description: '持续滚动查看指定应用或服务的最新日志输出',
  },
  {
    id: 'log-syslog',
    title: '实时监控系统全局核心日志',
    group: '日志排查',
    command: 'tail -f /var/log/syslog 2>/dev/null || tail -f /var/log/messages',
    description: '查看 Debian/Ubuntu (syslog) 或 RHEL/CentOS (messages) 全局系统日志',
  },
  {
    id: 'log-journal-xe',
    title: '系统最近异常与启动失败 (journalctl -xe)',
    group: '日志排查',
    command: 'journalctl -xe --no-pager',
    description: '排查服务启动失败、系统崩溃等致命异常上下文与堆栈',
  },
  {
    id: 'log-journal-svc',
    title: '持续跟踪指定 Systemd 服务日志',
    group: '日志排查',
    command: 'journalctl -u {{service_name}} -n 100 -f',
    description: '使用 systemd 日志工具持续监控特定服务的日志流',
  },
  {
    id: 'log-journal-since',
    title: '查看最近 1 小时内的全部日志',
    group: '日志排查',
    command: 'journalctl --since "1 hour ago" --no-pager',
    description: '聚焦最近 1 小时内产生的所有系统与守护进程日志',
  },
  {
    id: 'log-journal-err',
    title: '仅查看错误级别及以上日志 (Error/Crit)',
    group: '日志排查',
    command: 'journalctl -p 3 -xb --no-pager',
    description: '快速过滤本次开机所有级别为 3 (Error) 及以上的关键故障',
  },
  {
    id: 'log-dmesg-err',
    title: '内核报错与硬件硬件故障 (dmesg)',
    group: '日志排查',
    command: 'dmesg -T --level=err,warn',
    description: '检查内核 panic、OOM-Killer 杀进程、网卡或磁盘读写错误',
  },
  {
    id: 'log-grep-keyword',
    title: '日志文件中彩色检索关键字',
    group: '日志排查',
    command: 'grep --color=auto -rn "{{keyword}}" {{log_path}}',
    description: '在指定日志文件或目录中高亮查找关键字并展示行号',
  },
  {
    id: 'log-grep-context',
    title: '查找关键字并展示前后 10 行上下文',
    group: '日志排查',
    command: 'grep -C 10 --color=auto "{{keyword}}" {{log_path}}',
    description: '定位异常发生的具体前因后果与详细调用堆栈',
  },
  {
    id: 'log-grep-count',
    title: '统计日志中特定关键字频次',
    group: '日志排查',
    command: 'grep -c "{{keyword}}" {{log_path}}',
    description: '快速统计 ERROR、Exception 或 404 等出现的总次数',
  },
  {
    id: 'log-nginx-err',
    title: '实时跟踪 Nginx 错误日志',
    group: '日志排查',
    command: 'tail -n 100 -f /var/log/nginx/error.log',
    description: '排查 Web 站点 502 Bad Gateway、403 权限等服务器报错',
  },
  {
    id: 'log-nginx-top-ip',
    title: '统计 Nginx 访问频次最高的 10 个 IP',
    group: '日志排查',
    command: "awk '{print $1}' {{nginx_access_log}} | sort | uniq -c | sort -nr | head -n 10",
    description: '快速分析 Web 访问来源与排查恶意高频爬虫/DDoS 攻击源',
  },
  {
    id: 'log-auth-fail',
    title: '查看 SSH 密码鉴权失败与攻击记录',
    group: '日志排查',
    command: 'grep "Failed password" /var/log/auth.log 2>/dev/null | tail -n 25 || grep "Failed password" /var/log/secure 2>/dev/null | tail -n 25',
    description: '审计最近尝试暴力破解 SSH 密码的远程攻击者 IP 与用户名',
  },
  {
    id: 'log-find-big',
    title: '排查 /var/log 下大于 50M 的膨胀日志',
    group: '日志排查',
    command: 'find /var/log -type f -name "*.log" -size +50M -exec ls -lh {} +',
    description: '定位未配置 logrotate 导致占满磁盘空间的超大日志文件',
  },
  {
    id: 'log-truncate',
    title: '安全清空指定日志文件 (文件大小归零)',
    group: '日志排查',
    command: 'truncate -s 0 {{log_path}}',
    description: '在不删除文件句柄的前提下将日志大小归零，不影响服务持续写入',
  },

  // ==================== 2. 终端与历史 (Clear & History 常用操作) ====================
  {
    id: 'term-clear',
    title: '清空终端屏幕 (clear)',
    group: '终端与历史',
    command: 'clear',
    description: '快速清空当前终端视口显示，将命令行光标复位到首行',
  },
  {
    id: 'term-clear-scrollback',
    title: '彻底清屏并清空滚动缓冲',
    group: '终端与历史',
    command: "clear && printf '\\e[3J'",
    description: '清空屏幕同时擦除终端上方的全部历史滚动缓冲 (Scrollback Buffer)',
  },
  {
    id: 'term-history-list',
    title: '查看最近执行命令 (history)',
    group: '终端与历史',
    command: 'history 50',
    description: '列出最近输入的 50 条 Shell 历史指令及行号序号',
  },
  {
    id: 'term-history-clear',
    title: '清空当前会话历史 (history -c)',
    group: '终端与历史',
    command: 'history -c && history -w',
    description: '清空当前会话的内存历史命令并同步写回历史文件 (~/.bash_history)',
  },
  {
    id: 'term-history-wipe',
    title: '彻底抹除全部历史记录 (无痕安全)',
    group: '终端与历史',
    command: 'cat /dev/null > ~/.bash_history && history -c',
    description: '将 ~/.bash_history 清空并抹除内存历史，不在服务器留下操作痕迹',
  },
  {
    id: 'term-history-grep',
    title: '按关键字检索历史命令',
    group: '终端与历史',
    command: 'history | grep --color=auto "{{keyword}}"',
    description: '在历史执行记录中检索包含特定关键字或参数的历史指令',
  },

  // ==================== 3. 系统信息 ====================
  {
    id: 'sys-info-1',
    title: '系统概要与发行版',
    group: '系统信息',
    command: 'uname -a && cat /etc/os-release',
    description: '查看 Linux 内核版本、系统架构与发行版详细信息',
  },
  {
    id: 'sys-uptime',
    title: '系统开机时长与负载',
    group: '系统信息',
    command: 'uptime -p && uptime',
    description: '查看服务器连续运行时间及 1/5/15 分钟平均负载',
  },

  // ==================== 3. 资源监控 ====================
  {
    id: 'res-disk',
    title: '磁盘分区占用情况',
    group: '资源监控',
    command: 'df -h',
    description: '以易读的单位 (GB/MB) 查看各磁盘分区容量与剩余空间',
  },
  {
    id: 'res-mem',
    title: '物理内存与 Swap',
    group: '资源监控',
    command: 'free -h',
    description: '查看当前物理内存、空闲内存与交换分区使用情况',
  },
  {
    id: 'res-top',
    title: '实时进程面板 (top)',
    group: '资源监控',
    command: 'top',
    description: '进入交互式进程视口，监控 CPU 与内存占用最高的进程',
  },

  // ==================== 4. 网络排查 ====================
  {
    id: 'net-ports',
    title: '查看所有网络监听端口',
    group: '网络排查',
    command: 'ss -tulpn',
    description: '列出所有活跃的 TCP 与 UDP 监听端口及对应程序名称/PID',
  },
  {
    id: 'net-port-search',
    title: '排查指定端口占用',
    group: '网络排查',
    command: 'lsof -i:{{port}} || netstat -tulnp | grep {{port}}',
    description: '精准定位占用特定端口的进程 PID 与执行路径',
  },
  {
    id: 'net-curl-head',
    title: '探测 HTTP 响应头',
    group: '网络排查',
    command: 'curl -I -s -L {{url}}',
    description: '快速测试目标 URL 网络连通性、重定向状态码与服务器标头',
  },

  // ==================== 5. Docker 运维 ====================
  {
    id: 'docker-ps',
    title: '列出所有容器',
    group: 'Docker',
    command: 'docker ps -a --format "table {{.ID}}\\t{{.Names}}\\t{{.Status}}\\t{{.Ports}}"',
    description: '整洁排版查看所有运行中与停止的容器名称与端口映射',
  },
  {
    id: 'docker-stats',
    title: '容器资源实时统计快照',
    group: 'Docker',
    command: 'docker stats --no-stream',
    description: '非阻塞查看当前所有容器的 CPU、内存占比与网络 IO',
  },
  {
    id: 'docker-logs',
    title: '查看容器实时日志',
    group: 'Docker',
    command: 'docker logs -f --tail 100 {{container_name}}',
    description: '持续跟踪输出指定 Docker 容器最新的 100 行控制台日志',
  },
  {
    id: 'docker-exec',
    title: '进入容器交互式 Bash',
    group: 'Docker',
    command: 'docker exec -it {{container_name}} /bin/bash || docker exec -it {{container_name}} /bin/sh',
    description: '打开指定容器的交互式 Bash 或 Sh 命令行',
  },

  // ==================== 6. 文件与服务运维 ====================
  {
    id: 'file-big',
    title: '查找大于 100M 的大文件',
    group: '文件管理',
    command: 'find . -type f -size +100M -exec ls -lh {} + 2>/dev/null',
    description: '在当前目录及子目录中排查占用空间超过 100MB 的文件',
  },
  {
    id: 'svc-status',
    title: '查看 Systemd 服务状态',
    group: '服务运维',
    command: 'systemctl status {{service_name}} --no-pager',
    description: '检查系统服务的当前运行状态与最近几条启动日志',
  },
  {
    id: 'svc-restart',
    title: '重启 Systemd 服务',
    group: '服务运维',
    command: 'sudo systemctl restart {{service_name}}',
    description: '以管理员权限重新启动指定的系统后台服务',
  },
]

export function useSSHSnippets({ showToast } = {}) {
  const snippets = ref([])
  const searchQuery = ref('')
  const selectedGroup = ref('全部')

  // 从本地存储读取，并自动合并新增的官方默认预设（不破坏用户自定义项）
  function loadSnippets() {
    try {
      const raw = localStorage.getItem(STORAGE_KEY)
      if (raw) {
        const parsed = JSON.parse(raw)
        if (Array.isArray(parsed) && parsed.length > 0) {
          const existingIds = new Set(parsed.map((s) => s.id))
          const missingDefaults = DEFAULT_SNIPPETS.filter((s) => !existingIds.has(s.id))
          if (missingDefaults.length > 0) {
            snippets.value = [...parsed, ...missingDefaults]
            saveSnippets()
          } else {
            snippets.value = parsed
          }
          return
        }
      }
    } catch (e) {
      console.warn('加载本地 SSH 指令簿失败，使用默认预设:', e)
    }
    snippets.value = [...DEFAULT_SNIPPETS]
    saveSnippets()
  }

  // 持久化保存到本地存储
  function saveSnippets() {
    try {
      writeStorage('ssh-client', STORAGE_KEY, JSON.stringify(snippets.value))
    } catch (e) {
      console.error('保存 SSH 指令簿失败:', e)
    }
  }

  // 数据恢复后重新载入指令簿；命名监听并在作用域销毁时移除，避免冷标签重挂载重复注册
  function handleDataRestored() {
    loadSnippets()
  }

  if (typeof window !== 'undefined') {
    window.addEventListener('toolbox:data-restored', handleDataRestored)
    if (getCurrentScope()) {
      onScopeDispose(() => window.removeEventListener('toolbox:data-restored', handleDataRestored))
    }
  }

  // 动态提取指令中的占位符变量，如 {{container_name}} -> ['container_name']
  function extractParams(command) {
    if (!command) return []
    const regex = /\{\{\s*([^}]+?)\s*\}\}/g
    const matches = []
    let m
    while ((m = regex.exec(command)) !== null) {
      const varName = m[1].trim()
      if (varName && !matches.includes(varName)) {
        matches.push(varName)
      }
    }
    return matches
  }

  // 将变量值替换入指令模板
  function replaceParams(command, paramValues = {}) {
    if (!command) return ''
    return command.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (_, varName) => {
      const key = varName.trim()
      return paramValues[key] !== undefined ? paramValues[key] : `{{${key}}}`
    })
  }

  // 分组列表（去重计算）
  const groups = computed(() => {
    const set = new Set(['全部', '日志排查', '终端与历史'])
    snippets.value.forEach((s) => {
      if (s.group) set.add(s.group)
    })
    return Array.from(set)
  })

  // 经关键词与分组过滤后的指令列表
  const filteredSnippets = computed(() => {
    const q = searchQuery.value.trim().toLowerCase()
    const g = selectedGroup.value

    return snippets.value.filter((s) => {
      const matchGroup = g === '全部' || s.group === g
      if (!matchGroup) return false
      if (!q) return true
      return (
        (s.title && s.title.toLowerCase().includes(q)) ||
        (s.command && s.command.toLowerCase().includes(q)) ||
        (s.description && s.description.toLowerCase().includes(q)) ||
        (s.group && s.group.toLowerCase().includes(q))
      )
    })
  })

  // 添加新指令
  function addSnippet({ title, group, command, description }) {
    if (!title || !command) {
      showToast?.('指令标题与命令内容不能为空', 'warn')
      return false
    }
    const newSnippet = {
      id: `snip_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
      title: title.trim(),
      group: (group || '常用').trim(),
      command: command.trim(),
      description: (description || '').trim(),
      createdAt: Date.now(),
    }
    snippets.value.unshift(newSnippet)
    saveSnippets()
    showToast?.(`已添加指令「${newSnippet.title}」`, 'success')
    return true
  }

  // 更新指令
  function updateSnippet(id, patch) {
    if (!patch) return false
    const idx = snippets.value.findIndex((s) => s.id === id)
    if (idx === -1) return false
    const updated = {
      ...snippets.value[idx],
      ...patch,
      updatedAt: Date.now(),
    }
    snippets.value.splice(idx, 1, updated)
    saveSnippets()
    showToast?.('指令已保存修改', 'success')
    return true
  }

  // 删除指令
  function deleteSnippet(id) {
    const idx = snippets.value.findIndex((s) => s.id === id)
    if (idx === -1) return false
    const removed = snippets.value.splice(idx, 1)
    saveSnippets()
    showToast?.(`已删除指令「${removed[0]?.title || ''}」`, 'info')
    return true
  }

  // 恢复默认预设
  function resetSnippets() {
    snippets.value = [...DEFAULT_SNIPPETS]
    saveSnippets()
    showToast?.('已恢复默认常用指令集', 'success')
  }

  // 导出为 JSON 配置文件
  function exportSnippetsJson() {
    try {
      const dataStr = JSON.stringify(snippets.value, null, 2)
      const blob = new Blob([dataStr], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `ssh_snippets_${new Date().toISOString().slice(0, 10)}.json`
      a.click()
      URL.revokeObjectURL(url)
      showToast?.('指令簿已成功导出', 'success')
    } catch (e) {
      showToast?.(`导出失败: ${e.message}`, 'error')
    }
  }

  // 从 JSON 导入指令
  function importSnippetsJson(jsonStr) {
    try {
      const parsed = JSON.parse(jsonStr)
      if (!Array.isArray(parsed)) {
        throw new Error('导入数据必须是 JSON 数组格式')
      }
      let validCount = 0
      parsed.forEach((item) => {
        if (item.title && item.command) {
          snippets.value.push({
            id: item.id || `snip_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`,
            title: item.title,
            group: item.group || '导入指令',
            command: item.command,
            description: item.description || '',
          })
          validCount++
        }
      })
      saveSnippets()
      showToast?.(`成功导入 ${validCount} 条指令`, 'success')
      return true
    } catch (e) {
      showToast?.(`导入失败: ${e.message}`, 'error')
      return false
    }
  }

  // 初始化加载
  loadSnippets()

  return {
    snippets,
    searchQuery,
    selectedGroup,
    groups,
    filteredSnippets,
    addSnippet,
    updateSnippet,
    deleteSnippet,
    resetSnippets,
    extractParams,
    replaceParams,
    exportSnippetsJson,
    importSnippetsJson,
  }
}
