// useServerActions.js: 静态文件服务器目录选择、资源管理器定位、浏览器预览与访问链接复制

export function useServerActions({ run, state, copy }) {
  async function selectDirectory() {
    const res = await run({ action: 'select-dir', dir: state.dir }, '选择根目录')
    if (res && !res.cancelled && res.dir) {
      state.dir = res.dir
    }
  }

  async function openDirInExplorer() {
    await run({ action: 'open-dir', dir: state.dir }, '打开目录')
  }

  async function openInBrowser(url) {
    await run({ action: 'open-browser', url }, '打开浏览器')
  }

  function copyUrl(url) {
    copy(url, '服务访问地址已复制到剪贴板')
  }

  return {
    selectDirectory,
    openDirInExplorer,
    openInBrowser,
    copyUrl,
  }
}
