// useSFTPDragUpload.js: HTML5 DataTransfer 拖拽批量文件及嵌套目录递归扫描解析逻辑
import { ref } from 'vue'

export function useSFTPDragUpload({ onDropFiles }) {
  const isDraggingOver = ref(false)
  let dragCounter = 0

  function onDragEnter(e) {
    e.preventDefault()
    dragCounter++
    isDraggingOver.value = true
  }

  function onDragOver(e) {
    e.preventDefault()
  }

  function onDragLeave(e) {
    e.preventDefault()
    dragCounter--
    if (dragCounter <= 0) {
      isDraggingOver.value = false
      dragCounter = 0
    }
  }

  async function onDrop(e) {
    e.preventDefault()
    isDraggingOver.value = false
    dragCounter = 0

    if (!e.dataTransfer) return
    const files = await getFilesFromDataTransfer(e.dataTransfer)
    if (files && files.length > 0 && typeof onDropFiles === 'function') {
      onDropFiles(files)
    }
  }

  return {
    isDraggingOver,
    onDragEnter,
    onDragOver,
    onDragLeave,
    onDrop,
  }
}

// 递归遍历通过拖拽拖入的文件/目录树
export async function getFilesFromDataTransfer(dataTransfer) {
  const items = dataTransfer.items
  if (!items || !items.length) {
    return Array.from(dataTransfer.files || [])
  }

  const result = []

  async function traverseEntry(entry, path = '') {
    if (!entry) return
    const currentPath = path ? `${path}/${entry.name}` : entry.name

    if (entry.isFile) {
      return new Promise((resolve) => {
        entry.file(
          (file) => {
            Object.defineProperty(file, 'relativePath', {
              value: currentPath,
              writable: true,
              configurable: true,
            })
            result.push(file)
            resolve()
          },
          (err) => {
            console.error('读取拖拽文件失败:', err)
            resolve()
          }
        )
      })
    } else if (entry.isDirectory) {
      const dirReader = entry.createReader()
      let hasEntries = false

      const readAllEntries = () => {
        return new Promise((resolve) => {
          dirReader.readEntries(
            async (entries) => {
              if (entries.length > 0) {
                hasEntries = true
                for (const child of entries) {
                  await traverseEntry(child, currentPath)
                }
                // 继续递归读取下一批 entries（部分浏览器每次最多返回 100 项）
                await readAllEntries()
              }
              resolve()
            },
            (err) => {
              console.error('读取拖拽目录失败:', err)
              resolve()
            }
          )
        })
      }

      await readAllEntries()

      // 若为空目录，仍需作为一个虚拟空目录记录，以便远端创建对应空文件夹
      if (!hasEntries) {
        const dummyDirFile = new File([''], '.empty_folder_placeholder', { type: 'application/x-directory' })
        Object.defineProperty(dummyDirFile, 'relativePath', {
          value: `${currentPath}/.empty_folder_placeholder`,
          writable: true,
          configurable: true,
        })
        Object.defineProperty(dummyDirFile, 'isEmptyDir', {
          value: true,
          writable: true,
          configurable: true,
        })
        result.push(dummyDirFile)
      }
    }
  }

  for (let i = 0; i < items.length; i++) {
    const item = items[i]
    if (item.webkitGetAsEntry) {
      const entry = item.webkitGetAsEntry()
      if (entry) {
        await traverseEntry(entry)
        continue
      }
    }
    // 回退单文件处理
    if (item.kind === 'file') {
      const file = item.getAsFile()
      if (file) result.push(file)
    }
  }

  return result
}
