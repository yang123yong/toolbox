# 前端 UI 图标、按钮与响应式布局硬性规范

本规范沉淀自多轮前端图标塌陷、文字竖排折行、深浅色主题隐形与 Emoji 风格割裂的实战排查经验。在开发或重构前端 Vue/CSS 界面时，必须严格遵守以下准则：

---

## 1. 纯图标按钮的“三锁”准则（杜绝 2~4px 隐形微粒）
- **背景/原因**：全局 `style.css` 给所有 `button` 注入了 `padding: 6px 14px`。正方形/圆形纯图标按钮若未显式归零内边距，左右 28px 内边距将占满整个按钮，导致内部 SVG 被 Flex 挤压成 2~4px 几乎不可见的微粒碎片。
- **强制规则**：
  凡是用于放置图标的独立按钮（`.btn-icon-square`、`.mini-tool-btn`、`.action-icon-btn` 等），必须严格声明：
  ```css
  .my-icon-btn {
    width: 32px !important;
    height: 32px !important;
    min-width: 32px !important;
    min-height: 32px !important;
    padding: 0 !important;          /* 必须彻底清除全局 button 的 14px 左右内边距 */
    margin: 0 !important;
    box-sizing: border-box !important;
    display: inline-flex !important;
    align-items: center !important;
    justify-content: center !important;
    flex-shrink: 0 !important;      /* 严禁被父级 Flex 容器挤压收缩 */
  }
  ```

---

## 2. SVG 图标尺寸的“双重保险”（杜绝霸屏巨型图标）
- **背景/原因**：裸 `<svg>` 若未在 HTML 属性上写 `width/height`，且 CSS 中缺失尺寸定义，SVG 会按照 100% 容器宽度拉伸，直接变成占满半屏的巨型怪物。
- **强制规则**：
  1. **首选全局组件**：一律优先使用 `<IconBase name="..." :size="16" />`，由全局矢量图标库严格保障尺寸与 viewBox。
  2. **手写 SVG 必须双写尺寸**：若因特殊场景使用内嵌 `<svg>`，必须在标签属性显式声明 `width="16" height="16"`，且在 CSS 中锁定：
     ```css
     .my-svg-ico {
       width: 16px !important;
       height: 16px !important;
       min-width: 16px !important;
       min-height: 16px !important;
       flex-shrink: 0 !important;
       display: block !important;
       stroke: currentColor !important;
     }
     ```

---

## 3. 颜色声明的“成对法则”（杜绝白底白字 / 隐形失真）
- **背景/原因**：全局 `button` 在浅色主题下默认指定了 `--btn-text: #ffffff`（白字）。自定义按钮一旦覆盖了 `background: #ffffff` 却漏写了深色文字颜色 `color`，就会直接触发“白底白字”，文字与图标完全融于背景不可见。
- **强制规则**：
  任何自定义按钮、卡片或触发器，只要声明了 `background`，必须成对显式声明深浅主题下的 `color`：
  ```css
  /* 浅色主题：必须显式声明深色文字颜色 */
  .custom-btn {
    background: #ffffff !important;
    color: var(--text-primary, #334155) !important;
    border: 1px solid #cbd5e1;
  }
  .custom-btn:hover:not(:disabled) {
    background: #f1f5f9 !important;
    color: #0f172a !important;
  }

  /* 暗黑主题：必须同步显式声明浅色文字颜色与暗黑边框 */
  html[data-theme="dark"] .custom-btn {
    background: #1e293b !important;
    color: #cbd5e1 !important;
    border-color: #334155 !important;
  }
  ```

---

## 4. 工具栏操作区的“防折行与平滑横滚”（杜绝小窗竖排变形）
- **背景/原因**：Flex 容器在小屏或小窗模式下默认会收缩子项（`flex-shrink: 1`），若按钮未声明 `white-space: nowrap`，文字会被挤压成单字宽度并被迫竖向折行（如“新\n增\n行”），且右侧按钮会被裁切无法点击。
- **强制规则**：
  1. 工具栏内部的按钮必须声明：`white-space: nowrap !important; flex-shrink: 0 !important;`。
  2. 复合触发器（如带下拉箭头的包装 div）必须声明：`flex-shrink: 0; white-space: nowrap;`。
  3. 工具栏容器必须具备横向滚动与防垂直滚动：
     ```css
     .pane-toolbar {
       display: flex;
       align-items: center;
       overflow-x: auto;
       overflow-y: hidden !important;
       white-space: nowrap;
       flex-shrink: 0;
       scrollbar-width: thin;
     }
     ```
  4. 支持鼠标滚轮在工具栏上横向平移（`@wheel.passive`）。

---

## 5. 表格 `<td>` 的布局边界（杜绝操作栏断层未合并）
- **背景/原因**：直接在 `<td>` 上声明 `display: inline-flex !important` 会破坏 HTML 表格原生的 `table-cell` 垂直撑满特性，相邻单元格因多行内容撑高时，该单元格无法自适应高度，下半截产生留白与断层。
- **强制规则**：
  - `<td>` 元素必须保持原生 `display: table-cell`，继承 `vertical-align: middle;`；
  - 多个操作按钮必须在 `<td>` 内部包裹 `<div class="col-actions-wrap">`（通过内部 div 居中），绝对不要破坏 `<td>` 自身的表格特性。

---

## 6. 全面清剿 Emoji，一律矢量化
- **强制规则**：
  - 严禁在界面代码（包括弹窗、树节点、按钮、空状态引导等）中使用字符 Emoji（如 `⚠️`、`📦`、`📂/📁`、`🐬`、`🏠` 等）；
  - 一律使用 `<IconBase name="alert|package|folder|database|refresh|..." />`，确保全平台、全分辨率以及深浅色主题下的像素级清晰度与统一质感。
