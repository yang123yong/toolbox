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

// 根据文件后缀猜测语言
export function detectLanguageByExt(ext) {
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
    case 'xml':
    case 'svg':
      return 'xml'
    case 'yaml':
    case 'yml':
      return 'yaml'
    case 'sh':
    case 'bash':
    case 'zsh':
      return 'shell'
    case 'ini':
    case 'conf':
    case 'env':
      return 'ini'
    default:
      return 'plaintext'
  }
}
