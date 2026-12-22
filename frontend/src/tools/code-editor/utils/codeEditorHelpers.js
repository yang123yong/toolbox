// 代码编辑器纯工具函数：后端 RunTool 调用与文件后缀语言映射
export async function callRunTool(toolId, payloadStr) {
  if (globalThis.window?.go?.main?.App?.RunTool) {
    return await globalThis.window.go.main.App.RunTool(toolId, payloadStr)
  }
  try {
    const { RunTool } = await import('@wailsjs/go/main/App')
    return await RunTool(toolId, payloadStr)
  } catch (e) {
    throw new Error('未连接到桌面主程序: ' + e.message)
  }
}

// CodeMirror 内部文档统一以 \n 表示换行：打开/重载时把 CRLF/CR 归一化为 LF，
// 保存时再由后端按标签的 lineEnding 写回，避免刚打开文件就被判定为有未保存修改
export function normalizeEditorLineEndings(content) {
  return String(content ?? '').replace(/\r\n/g, '\n').replace(/\r/g, '\n')
}

// 根据文件名与扩展名猜测语言（先按特殊文件名判断，再回退到扩展名）
export function detectLanguageByExt(ext, fileName = '') {
  const baseName = String(fileName || '').trim().replace(/\\/g, '/').split('/').pop().toLowerCase()
  if (baseName) {
    if (baseName === 'dockerfile' || baseName.startsWith('dockerfile.') || baseName.endsWith('.dockerfile')) {
      return 'dockerfile'
    }
    if (baseName === 'nginx.conf' || baseName.endsWith('.nginx.conf')) {
      return 'nginx'
    }
    if (baseName === '.env' || baseName.startsWith('.env.') || baseName.endsWith('.env')) {
      return 'ini'
    }
    if (/\.log(?:\.\d+)?$/.test(baseName) || baseName === 'syslog' || baseName === 'messages') {
      return 'log'
    }
  }

  const e = (ext || '').toLowerCase().replace(/^\./, '')
  switch (e) {
    case 'js':
    case 'jsx':
    case 'mjs':
    case 'cjs':
    case 'ts':
    case 'tsx':
      return 'javascript'
    case 'py':
    case 'pyw':
      return 'python'
    case 'json':
      return 'json'
    case 'html':
    case 'htm':
    case 'vue':
    case 'xml':
    case 'svg':
      return 'html'
    case 'css':
    case 'scss':
    case 'less':
      return 'css'
    case 'md':
    case 'markdown':
      return 'markdown'
    case 'sql':
      return 'sql'
    case 'go':
      return 'go'
    case 'yaml':
    case 'yml':
      return 'yaml'
    case 'sh':
    case 'bash':
    case 'zsh':
      return 'shell'
    case 'ini':
    case 'conf':
    case 'properties':
    case 'env':
      return 'ini'
    case 'toml':
      return 'toml'
    case 'log':
      return 'log'
    case 'dockerfile':
      return 'dockerfile'
    default:
      return 'plaintext'
  }
}
