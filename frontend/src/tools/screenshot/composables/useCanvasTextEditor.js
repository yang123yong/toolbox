// 截图画板浮动文字编辑器：打开/提交/取消文字标注与输入框事件处理
import { nextTick } from 'vue'

export function useCanvasTextEditor({ annotation, canvasRef, displayMetrics, textInputRef }) {
  let isComposing = false
  let ignoreBlurUntil = 0

  function openTextEditorAt(canvasX, canvasY, existingIdx = -1) {
    const scale = displayMetrics.value.scale || 1
    let initialText = ''
    if (existingIdx >= 0) {
      const existing = annotation.shapes.value[existingIdx]
      if (existing) {
        initialText = existing.text || ''
        canvasX = existing.x1
        canvasY = existing.y1
        annotation.strokeColor.value = existing.color
        annotation.strokeWidth.value = existing.width
      }
    }
    ignoreBlurUntil = performance.now() + 220
    annotation.textEditor.value = {
      visible: true,
      editingIndex: existingIdx,
      canvasX,
      canvasY,
      cssX: canvasX * scale,
      cssY: canvasY * scale,
      value: initialText,
    }
    annotation.renderCanvas(canvasRef.value)
    nextTick(() => {
      requestAnimationFrame(() => {
        const inp = textInputRef.value
        if (inp) {
          inp.focus()
          const len = inp.value.length
          inp.setSelectionRange?.(len, len)
        }
      })
    })
  }

  function commitTextBox() {
    const te = annotation.textEditor.value
    if (!te.visible) return
    const txt = te.value.trimEnd()
    const editingIdx = te.editingIndex
    te.visible = false
    te.editingIndex = -1
    te.value = ''

    if (editingIdx >= 0) {
      if (!txt.trim()) {
        annotation.replaceShapeAt(editingIdx, null, canvasRef.value)
      } else {
        annotation.replaceShapeAt(
          editingIdx,
          {
            type: 'text',
            x1: te.canvasX,
            y1: te.canvasY,
            text: txt,
            color: annotation.strokeColor.value,
            width: annotation.strokeWidth.value,
          },
          canvasRef.value
        )
      }
      return
    }

    if (!txt.trim()) {
      annotation.renderCanvas(canvasRef.value)
      return
    }

    annotation.commitShape(
      {
        type: 'text',
        x1: te.canvasX,
        y1: te.canvasY,
        text: txt,
        color: annotation.strokeColor.value,
        width: annotation.strokeWidth.value,
      },
      canvasRef.value
    )
  }

  function cancelTextBox() {
    const te = annotation.textEditor.value
    if (!te.visible) return
    te.visible = false
    te.editingIndex = -1
    te.value = ''
    annotation.renderCanvas(canvasRef.value)
  }

  function handleTextBlur() {
    if (performance.now() < ignoreBlurUntil) {
      textInputRef.value?.focus()
      return
    }
    commitTextBox()
  }

  function handleTextKeydown(e) {
    if (e.isComposing || isComposing || e.keyCode === 229) return
    if (e.key === 'Escape') {
      e.preventDefault()
      cancelTextBox()
      return
    }
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      commitTextBox()
    }
  }

  function handleCompositionStart() {
    isComposing = true
  }

  function handleCompositionEnd() {
    isComposing = false
  }

  return {
    openTextEditorAt,
    commitTextBox,
    cancelTextBox,
    handleTextBlur,
    handleTextKeydown,
    handleCompositionStart,
    handleCompositionEnd,
  }
}
