// useSFTP.js: 管理远程 SFTP 文件浏览、上传下载、目录跳转与在线编辑
import { computed, getCurrentScope, onScopeDispose, reactive, ref, watch } from 'vue'
import { RunTool } from '@wailsjs/go/main/App'
import { EventsOff, EventsOn } from '@wailsjs/runtime/runtime'
import { loadSshClientPrefs, saveSshClientPrefs } from '../utils/sshClientPrefs.js'

function joinRemotePath(dir, name) {
  const cleanDir = String(dir || '/').replace(/\\/g, '/').replace(/\/+$/, '') || '/'
  const cleanName = String(name || '').replace(/\\/g, '/').replace(/^\/+/, '')
  if (!cleanName) return cleanDir
  return cleanDir === '/' ? `/${cleanName}` : `${cleanDir}/${cleanName}`
}

export function useSFTP({ showToast }) {
  const prefs = loadSshClientPrefs()

  const currentPath = ref('')
  const files = ref([])
  const loading = ref(false)
  const searchQuery = ref('')
  const sortBy = ref(prefs.sftpSortBy) // 'name' | 'size' | 'time'
  const sortAsc = ref(prefs.sftpSortAsc)
  let dirLoadToken = 0

  watch([sortBy, sortAsc], ([by, asc]) => {
    saveSshClientPrefs({ sftpSortBy: by, sftpSortAsc: asc })
  })

  // 文件就地编辑模态框状态
  const editorModal = ref({
    visible: false,
    sessionId: '',
    path: '',
    filename: '',
    content: '',
    isBinary: false,
    truncated: false,
    size: 0,
    maxBytes: 0,
    saving: false,
  })

  // 批量/文件夹上传进度管理
  const uploadProgress = reactive({
    active: false,
    total: 0,
    current: 0,
    currentName: '',
    percent: 0,
    cancelled: false,
  })

  // 流式下载进度管理
  const downloadProgress = reactive({
    active: false,
    filename: '',
    transferred: 0,
    total: 0,
    percent: 0,
  })

  // 已订阅的 SFTP 进度事件通道，切换会话或作用域销毁时统一 EventsOff，避免监听累积
  const progressChannels = new Set()
  let uploadProgressChannel = ''
  let downloadProgressChannel = ''

  function subscribeProgress(channel, handler) {
    EventsOff(channel)
    EventsOn(channel, handler)
    progressChannels.add(channel)
  }

  function releaseProgressChannel(channel) {
    if (!channel || !progressChannels.has(channel)) return
    EventsOff(channel)
    progressChannels.delete(channel)
  }

  // 监听 Go 后台流式上传事件
  function subscribeUploadProgress(sessionId) {
    if (!sessionId) return
    const channel = `sftp:upload-progress:${sessionId}`
    if (uploadProgressChannel && uploadProgressChannel !== channel) {
      releaseProgressChannel(uploadProgressChannel)
    }
    uploadProgressChannel = channel
    subscribeProgress(channel, (data) => {
      if (!data) return
      uploadProgress.active = !!data.active
      uploadProgress.current = data.current || 0
      uploadProgress.total = data.total || 0
      uploadProgress.currentName = data.currentName || ''
      uploadProgress.percent = data.percent || 0
    })
  }

  async function cancelUpload(sessionId) {
    uploadProgress.cancelled = true
    if (sessionId) {
      try {
        await RunTool(
          'ssh-client',
          JSON.stringify({
            action: 'sftp_cancel_upload',
            sessionId,
          })
        )
      } catch (e) {
        console.warn('取消后台上传失败:', e)
      }
    }
  }

  // 监听 Go 后台流式下载事件
  function subscribeDownloadProgress(sessionId) {
    if (!sessionId) return
    const channel = `sftp:download-progress:${sessionId}`
    if (downloadProgressChannel && downloadProgressChannel !== channel) {
      releaseProgressChannel(downloadProgressChannel)
    }
    downloadProgressChannel = channel
    subscribeProgress(channel, (data) => {
      if (!data) return
      downloadProgress.active = !!data.active
      downloadProgress.filename = data.filename || ''
      downloadProgress.transferred = data.transferred || 0
      downloadProgress.total = data.total || 0
      downloadProgress.percent = data.percent || 0
    })
  }

  async function cancelDownload(sessionId) {
    if (!sessionId) return
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_cancel_download',
          sessionId,
        })
      )
    } catch (e) {
      console.warn('取消后台下载失败:', e)
    }
  }

  // 排序与过滤后的文件列表 (文件夹排在前面)
  const sortedFiles = computed(() => {
    let list = [...files.value]
    if (searchQuery.value.trim()) {
      const q = searchQuery.value.trim().toLowerCase()
      list = list.filter((f) => f.name.toLowerCase().includes(q))
    }

    list.sort((a, b) => {
      // 目录永远优先展示
      if (a.isDir && !b.isDir) return -1
      if (!a.isDir && b.isDir) return 1

      let diff = 0
      if (sortBy.value === 'size') {
        diff = a.size - b.size
      } else if (sortBy.value === 'time') {
        diff = a.modTime.localeCompare(b.modTime)
      } else {
        diff = a.name.localeCompare(b.name)
      }
      return sortAsc.value ? diff : -diff
    })

    return list
  })

  // 面包屑路径数组
  const breadcrumbs = computed(() => {
    if (!currentPath.value || currentPath.value === '/') {
      return [{ name: '/', path: '/' }]
    }
    const parts = currentPath.value.split('/').filter(Boolean)
    const crumbs = [{ name: '根目录', path: '/' }]
    let acc = ''
    for (const p of parts) {
      acc += `/${p}`
      crumbs.push({ name: p, path: acc })
    }
    return crumbs
  })

  // 加载指定远程目录
  async function loadDir(sessionId, path = '') {
    if (!sessionId) return
    const token = ++dirLoadToken
    loading.value = true
    try {
      const res = await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_list',
          sessionId,
          path: path || currentPath.value || '.',
        })
      )
      if (token !== dirLoadToken) return
      let data = res
      if (typeof res === 'string') {
        try {
          data = JSON.parse(res)
        } catch {}
      }
      currentPath.value = data?.currentPath || '/'
      files.value = data?.entries || []
    } catch (err) {
      if (token !== dirLoadToken) return
      showToast?.(`读取目录失败: ${err?.message || err}`, 'error')
    } finally {
      if (token === dirLoadToken) {
        loading.value = false
      }
    }
  }

  // 刷新当前目录
  async function refresh(sessionId) {
    return loadDir(sessionId, currentPath.value)
  }

  // 返回上一级
  async function goUp(sessionId) {
    if (!currentPath.value || currentPath.value === '/') return
    const parts = currentPath.value.split('/').filter(Boolean)
    parts.pop()
    const parent = parts.length === 0 ? '/' : `/${parts.join('/')}`
    return loadDir(sessionId, parent)
  }

  // 打开目录或预览编辑文件
  async function handleEntryClick(sessionId, entry) {
    if (entry.isDir) {
      return loadDir(sessionId, entry.path)
    }
    // 文本或常规文件：在线就地打开编辑/查看
    return openFileEditor(sessionId, entry.path, entry.name)
  }

  // 打开远程文件编辑器
  async function openFileEditor(sessionId, filePath, filename) {
    editorModal.value = {
      visible: true,
      sessionId,
      path: filePath,
      filename: filename || filePath.split('/').pop(),
      content: '正在加载内容...',
      isBinary: false,
      truncated: false,
      size: 0,
      maxBytes: 0,
      saving: false,
    }

    try {
      const res = await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_read',
          sessionId,
          path: filePath,
          maxBytes: 3 * 1024 * 1024, // 最大 3MB，与后端默认预览上限一致
        })
      )
      let data = res
      if (typeof res === 'string') {
        try {
          data = JSON.parse(res)
        } catch {}
      }
      editorModal.value.truncated = Boolean(data?.truncated)
      editorModal.value.size = Number(data?.size || 0)
      editorModal.value.maxBytes = Number(data?.maxBytes || 3 * 1024 * 1024)
      if (data?.isBinary) {
        editorModal.value.isBinary = true
        editorModal.value.content = '[ 二进制文件暂不支持在线文本编辑，请下载到本地查看 ]'
      } else {
        editorModal.value.isBinary = false
        editorModal.value.content = data?.content || ''
        if (editorModal.value.truncated) {
          showToast?.('文件超过 3MB 仅预览前段内容，已禁用在线覆盖保存以免截断丢失', 'warn')
        }
      }
    } catch (err) {
      editorModal.value.content = `加载文件失败: ${err?.message || err}`
      showToast?.(`读取文件异常: ${err?.message || err}`, 'error')
    }
  }

  // 预览被截断时，从编辑弹窗直接触发流式下载到本地
  async function downloadEditorFile() {
    const modal = editorModal.value
    if (!modal.sessionId || !modal.path) return
    return downloadEntry(modal.sessionId, {
      path: modal.path,
      name: modal.filename || modal.path.split('/').pop(),
      size: modal.size || 0,
      isDir: false,
    })
  }

  // 保存远程文件修改
  async function saveFileEditor() {
    if (editorModal.value.isBinary) {
      showToast?.('二进制文件无法直接保存', 'warn')
      return
    }
    if (editorModal.value.truncated) {
      showToast?.('该文件因超过 3MB 仅加载了部分内容，不允许直接覆盖保存，请下载编辑后上传', 'warn')
      return
    }

    editorModal.value.saving = true
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_write',
          sessionId: editorModal.value.sessionId,
          path: editorModal.value.path,
          content: editorModal.value.content,
          isBase64: false,
        })
      )
      showToast?.(`文件 ${editorModal.value.filename} 保存成功`, 'success')
      editorModal.value.visible = false
      // 刷新列表以更新时间与大小
      refresh(editorModal.value.sessionId)
    } catch (err) {
      showToast?.(`保存失败: ${err?.message || err}`, 'error')
    } finally {
      editorModal.value.saving = false
    }
  }

  // 下载远程文件（后端原生保存对话框 + 流式写盘，支持大文件、进度与取消）
  async function downloadEntry(sessionId, entry) {
    if (entry.isDir) {
      showToast?.('暂不支持直接下载整个文件夹，请打包后下载', 'warn')
      return
    }

    subscribeDownloadProgress(sessionId)
    downloadProgress.active = true
    downloadProgress.filename = entry.name || ''
    downloadProgress.transferred = 0
    downloadProgress.total = entry.size || 0
    downloadProgress.percent = 0

    try {
      const res = await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_download_to_local',
          sessionId,
          path: entry.path,
        })
      )
      if (res && res.cancelled) {
        // 取消保存对话框时静默返回；下载中途取消给出提示
        if (res.success === false) showToast?.('已取消下载', 'info')
        return
      }
      if (res && res.success) {
        showToast?.(`文件 ${res.filename || entry.name} 已保存到 ${res.localPath || '本地'}`, 'success')
      }
    } catch (err) {
      showToast?.(`下载失败: ${err?.message || err}`, 'error')
    } finally {
      setTimeout(() => {
        downloadProgress.active = false
      }, 1200)
    }
  }

  // 上传本地文件/文件夹到当前远程目录 (支持递归相对路径与空目录创建)
  async function uploadFiles(sessionId, fileList) {
    if (!fileList || !fileList.length) return

    uploadProgress.active = true
    uploadProgress.total = fileList.length
    uploadProgress.current = 0
    uploadProgress.currentName = ''
    uploadProgress.percent = 0
    uploadProgress.cancelled = false

    const basePath = currentPath.value.replace(/\/+$/, '')
    let successCount = 0
    let failCount = 0

    try {
      for (let i = 0; i < fileList.length; i++) {
        if (uploadProgress.cancelled) {
          showToast?.(`已取消后续上传 (已处理 ${successCount} 项)`, 'warning')
          break
        }

        const item = fileList[i]
        const rawRelPath = item.relativePath || item.webkitRelativePath || item.name || ''
        const relPath = rawRelPath.replace(/\\/g, '/').replace(/^\/+/, '')
        const targetRemotePath = `${basePath}/${relPath}`
        const displayName = item.name || relPath

        uploadProgress.current = i + 1
        uploadProgress.currentName = displayName
        uploadProgress.percent = Math.round(((i + 1) / fileList.length) * 100)

        // 针对拖拽或选择空文件夹的处理
        if (item.isEmptyDir) {
          try {
            await RunTool(
              'ssh-client',
              JSON.stringify({
                action: 'sftp_mkdir',
                sessionId,
                path: targetRemotePath,
              })
            )
            successCount++
          } catch (err) {
            failCount++
            console.error(`创建远程文件夹失败: ${targetRemotePath}`, err)
          }
          continue
        }

        try {
          const base64 = await readFileAsBase64(item)
          await RunTool(
            'ssh-client',
            JSON.stringify({
              action: 'sftp_upload',
              sessionId,
              path: targetRemotePath,
              content: base64,
              isBase64: true,
            })
          )
          successCount++
        } catch (err) {
          failCount++
          console.error(`上传文件失败: ${displayName}`, err)
          showToast?.(`上传 ${displayName} 失败: ${err?.message || err}`, 'error')
        }
      }

      if (!uploadProgress.cancelled) {
        if (failCount === 0) {
          showToast?.(`全部上传完成 (共 ${successCount} 项)`, 'success')
        } else {
          showToast?.(`上传结束: 成功 ${successCount} 项, 失败 ${failCount} 项`, 'warning')
        }
      }
    } finally {
      setTimeout(() => {
        uploadProgress.active = false
      }, 1200)
      refresh(sessionId)
    }
  }

  // 通过系统原生目录选择器上传整目录 (无浏览器网页安全弹窗，零 Base64 开销)
  async function uploadNativeDir(sessionId) {
    subscribeUploadProgress(sessionId)
    try {
      const res = await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_upload_dir',
          sessionId,
          path: currentPath.value,
        })
      )
      if (res && res.cancelled) {
        return
      }
      if (res && res.success) {
        if (res.failCount === 0) {
          showToast?.(`文件夹上传完成 (共 ${res.successCount} 项)`, 'success')
        } else {
          showToast?.(`上传结束: 成功 ${res.successCount} 项, 失败 ${res.failCount} 项`, 'warning')
        }
      }
    } catch (err) {
      showToast?.(`上传文件夹失败: ${err?.message || err}`, 'error')
    } finally {
      setTimeout(() => {
        uploadProgress.active = false
      }, 1200)
      refresh(sessionId)
    }
  }

  // 通过系统原生多文件选择器上传文件
  async function uploadNativeFiles(sessionId) {
    subscribeUploadProgress(sessionId)
    try {
      const res = await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_upload_files',
          sessionId,
          path: currentPath.value,
        })
      )
      if (res && res.cancelled) {
        return
      }
      if (res && res.success) {
        if (res.failCount === 0) {
          showToast?.(`文件上传完成 (共 ${res.successCount} 个)`, 'success')
        } else {
          showToast?.(`上传结束: 成功 ${res.successCount} 个, 失败 ${res.failCount} 个`, 'warning')
        }
      }
    } catch (err) {
      showToast?.(`上传文件失败: ${err?.message || err}`, 'error')
    } finally {
      setTimeout(() => {
        uploadProgress.active = false
      }, 1200)
      refresh(sessionId)
    }
  }

  // 新建远程目录
  async function createFolder(sessionId, folderName) {
    if (!folderName || !folderName.trim()) return
    const targetPath = joinRemotePath(currentPath.value, folderName.trim())
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_mkdir',
          sessionId,
          path: targetPath,
        })
      )
      showToast?.(`新建目录 ${folderName} 成功`, 'success')
      refresh(sessionId)
    } catch (err) {
      showToast?.(`新建目录失败: ${err?.message || err}`, 'error')
    }
  }

  // 删除文件或目录
  async function removeEntry(sessionId, entry) {
    if (!entry) return
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_remove',
          sessionId,
          path: entry.path,
          isDir: entry.isDir,
        })
      )
      showToast?.(`已删除「${entry.name}」`, 'success')
      refresh(sessionId)
    } catch (err) {
      showToast?.(`删除失败: ${err?.message || err}`, 'error')
    }
  }

  // 重命名文件或目录
  async function renameEntry(sessionId, entry, newName) {
    if (!newName || newName === entry.name) return
    const parent = entry.path.substring(0, entry.path.lastIndexOf('/'))
    const newPath = `${parent}/${newName}`
    try {
      await RunTool(
        'ssh-client',
        JSON.stringify({
          action: 'sftp_rename',
          sessionId,
          oldPath: entry.path,
          newPath,
        })
      )
      showToast?.(`重命名为「${newName}」成功`, 'success')
      refresh(sessionId)
    } catch (err) {
      showToast?.(`重命名失败: ${err?.message || err}`, 'error')
    }
  }

  if (getCurrentScope()) {
    onScopeDispose(() => {
      for (const channel of progressChannels) EventsOff(channel)
      progressChannels.clear()
      uploadProgressChannel = ''
      downloadProgressChannel = ''
    })
  }

  return reactive({
    currentPath,
    files,
    loading,
    searchQuery,
    sortBy,
    sortAsc,
    sortedFiles,
    breadcrumbs,
    editorModal,
    loadDir,
    refresh,
    goUp,
    handleEntryClick,
    openFileEditor,
    downloadEditorFile,
    saveFileEditor,
    downloadEntry,
    uploadFiles,
    uploadNativeDir,
    uploadNativeFiles,
    uploadProgress,
    cancelUpload,
    downloadProgress,
    cancelDownload,
    createFolder,
    removeEntry,
    renameEntry,
  })
}

function readFileAsBase64(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      const result = reader.result
      // 提取 base64 前缀后的数据部分
      const base64Index = result.indexOf(',')
      if (base64Index !== -1) {
        resolve(result.substring(base64Index + 1))
      } else {
        resolve(result)
      }
    }
    reader.onerror = (error) => reject(error)
    reader.readAsDataURL(file)
  })
}
