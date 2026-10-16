---
name: ui-optimization
description: >-
  Specialized skill for frontend UI polishing, vector icon standardization, theme contrast assurance,
  button sizing/padding conflict prevention, and responsive toolbar layout. Activate this skill after
  code/component splitting or whenever refining UI quality, fixing icon collapse/invisible text,
  ensuring dark/light theme consistency, or adding user feedback micro-interactions.
---

# Frontend UI & Icon Optimization Guide (前端 UI 精细化优化与图标规范)

本规范专用于指导在前端组件拆分完成后，或在界面美化/缺陷修复阶段，对 UI 质感、矢量图标、主题对比度、响应式布局及操作微反馈进行全方位的专项审查与落地优化。

---

## 一、职责定位与协同工作流

在全栈或富客户端重构中，遵循**“拆分解耦”与“UI 精雕”双技能流水线**：

```text
[component-splitting 技能]
  1. 巨石代码识别
  2. 提取 Composables (业务逻辑)
  3. 拆分子组件 (UI 结构)
  4. 抽离独立 CSS 样式文件
         │
         ▼ 结构拆分完成，移交职责
[ui-optimization 技能]
  1. 图标矢量化与三锁尺寸保护 (锁定 0 内边距)
  2. 深浅色双主题对比度核验 (杜绝白底白字)
  3. 工具栏小窗防折行与平滑横滚支持
  4. 表格单元格 table-cell 特性防护
  5. 刷新与关键操作的旋转动效与双重反馈
         │
         ▼
[最终构建与视觉验证]
```

---

## 二、图标系统与尺寸保护规范 (Icon Sizing & Safeguards)

### 1. 纯图标按钮“三锁法则” (杜绝 2~4px 隐形微粒)
* **事故根因**：全局样式（如 `style.css`）通常会为通用 `button` 注入全局内边距（如 `padding: 6px 14px`）。当正方形/圆形图标按钮（如 32×32、24×24）未显式归零内边距时，左右 padding 抢占 28px，内部可用空间只剩 4px，SVG 直接被 Flex 压缩成不可见的微粒残影。
* **强制准则**：
  凡放置独立图标的按钮（`.btn-icon-square`、`.mini-tool-btn` 等），必须严格声明：
  ```css
  .icon-btn {
    width: 32px !important;
    height: 32px !important;
    min-width: 32px !important;
    min-height: 32px !important;
    padding: 0 !important;          /* 核心：彻底清空全局内边距 */
    margin: 0 !important;
    box-sizing: border-box !important;
    display: inline-flex !important;
    align-items: center !important;
    justify-content: center !important;
    flex-shrink: 0 !important;      /* 核心：防止被父级 Flex 挤压收缩 */
  }
  ```

### 2. SVG 尺寸“双重保险” (杜绝霸屏巨型图标)
* **事故根因**：裸 `<svg>` 若未在 HTML 标签上指定 `width/height`，且 CSS 类名缺失尺寸定义，SVG 会按照 100% 容器宽度拉伸，直接变成霸占半屏的巨型黑色怪兽。
* **强制准则**：
  * **首选全局组件**：一律优先使用 `<IconBase name="..." :size="16" />`，由全局图标库严格约束尺寸与 viewBox。
  * **内联 SVG 必须双写尺寸**：HTML 属性显式写死 `width="16" height="16"`，且在 CSS 中锁定：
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

### 3. 全面清剿 Emoji 字符
* 严禁在界面代码（包括弹窗提示、树节点、按钮文字、空状态引导等）中使用系统字符 Emoji（如 `⚠️`、`📦`、`📂/📁`、`🐬`、`🏠` 等）；
* 一律使用 `<IconBase name="alert|package|folder|database|refresh|..." />`，确保在不同操作系统 DPI 缩放及双色主题下拥有像素级锐利的高品质视觉。

---

## 三、双色主题高对比度与色彩防陷阱 (Theme & Contrast)

### 1. 颜色声明“成对法则” (杜绝白底白字)
* **事故根因**：全局浅色主题往往默认 `--btn-text: #ffffff`（白字）。自定义按钮一旦覆盖了 `background: #ffffff` 却漏写了深色文字颜色 `color`，就会直接导致白底白字。
* **强制准则**：
  任何自定义元素覆盖 `background` 时，必须成对设置浅色与深色主题下的 `color`：
  ```css
  /* 浅色主题 */
  .custom-item {
    background: #ffffff !important;
    color: var(--text-primary, #334155) !important;
    border: 1px solid #cbd5e1;
  }
  .custom-item:hover:not(:disabled) {
    background: #f1f5f9 !important;
    color: #0f172a !important;
  }

  /* 暗黑主题 */
  html[data-theme="dark"] .custom-item {
    background: #1e293b !important;
    color: #cbd5e1 !important;
    border-color: #334155 !important;
  }
  ```

### 2. 禁用状态 (Disabled) 的层次感设计
* 禁用按钮严禁简单使用 `opacity: 0.3`（容易在浅色底上彻底隐形）；
* 浅色底采用 `#f8fafc` 浅灰底 + `#cbd5e1` 浅灰边框 + `#64748b`（保持 0.65 不透明度），确保禁用轮廓和图标清晰辨识；悬停时提供明确的禁用手势与 `:title` 解释说明（如“连接实例后可用”）。

---

## 四、响应式工具栏与小窗防变形 (Responsive Toolbars)

### 1. 工具栏操作项“防折行与防挤压”
* **事故根因**：Flex 容器小屏收缩时，若按钮未设置 `white-space: nowrap`，文字会被挤压成单字宽度并被迫竖向折行（如“新\n增\n行”），且右侧按钮被裁切不可点击。
* **强制准则**：
  ```css
  .pane-toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    overflow-x: auto;
    overflow-y: hidden !important; /* 彻底禁止垂直滚动条 */
    white-space: nowrap;
    flex-shrink: 0;
    min-height: 44px;
    scrollbar-width: thin;
  }
  .pane-toolbar .tb-btn {
    white-space: nowrap !important; /* 严禁文字折行 */
    flex-shrink: 0 !important;      /* 严禁按钮收缩变形 */
  }
  ```
* **滚轮横向滚动增强**：在 `.pane-toolbar` 上挂载 `@wheel.passive="handleToolbarWheel"`，小窗下鼠标滚轮直接左右横向平移，极大提升操作触达率。

---

## 五、表格布局边界隔离 (Table Cell Layout Boundaries)

* **严禁修改 `<td>` 的原生 display**：
  * 严禁对 `<td>` 声明 `display: flex` 或 `display: inline-flex`，否则会摧毁表格 `table-cell` 的通高垂直拉伸特性，导致多行内容时操作列产生水平截断与断层。
* **内部包裹隔离**：
  * 在 `<td>` 内部包裹 `<div class="col-actions-wrap">`（通过内部 div 居中），让 `<td>` 自身始终作为原生的 `table-cell` 完美自适应整行高度。

---

## 六、刷新与数据操作的双重反馈机制 (User Feedback & Micro-interactions)

任何数据“刷新 / 重新同步 / 提交”操作，必须同时提供视觉动效与结果通知：
1. **旋转动画**：按钮内置图标在 `isReloading` 期间动态挂载旋转关键帧 `.spin-rotate`；
2. **最小视觉感知时长**：极快接口（< 50ms）在 `finally` 中加入 `setTimeout` 保留 **350ms ~ 450ms** 旋转，防止一闪而过误以为点击失效；
3. **成功 Toast**：即使数据没有变动，也必须提供成功 Toast（如“已刷新 12 条连接状态”）。

---

## 七、优化验收检查清单 (Checklist)

在完成任何 UI 优化或组件拆分后，按以下 6 点逐项打勾验收：
- [ ] **图标内边距**：所有方形/纯图标按钮是否有 `padding: 0 !important; flex-shrink: 0 !important;`？
- [ ] **SVG 尺寸**：所有 SVG 是否都有确切宽高，杜绝巨型拉伸？
- [ ] **主题显色**：在浅色模式和暗黑模式下切换，是否存在白底白字或黑底黑字？
- [ ] **小窗响应**：将视口缩至 800px 以下，工具栏是否整齐横排，且支持滚轮横向滚动？
- [ ] **Emoji 清理**：界面代码是否已无任何字符 Emoji，全部采用 `<IconBase>` 渲染？
- [ ] **编译测试**：`npm run build` 是否 0 警告 0 错误？
