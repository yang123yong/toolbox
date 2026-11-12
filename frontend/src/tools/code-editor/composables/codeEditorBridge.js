// codeEditorBridge.js: 跨工具调用代码与文件编辑器的通信桥梁
let pendingOpenFile = null

export function setPendingOpenFile(filePath) {
  pendingOpenFile = filePath
}

export function getAndClearPendingOpenFile() {
  const p = pendingOpenFile
  pendingOpenFile = null
  return p
}

