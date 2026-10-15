---
name: component-splitting
description: >-
  Expert guidance for full-stack feature and component splitting, refactoring monolithic files (>500 lines),
  decoupling Vue/React frontend modules into clean composables and subcomponents, and decomposing massive
  Go backend packages into domain-focused files. Activate this skill when refactoring oversized codebases,
  separating business logic, or restructuring frontend tools and backend Go services.
---

# Full-Stack Feature & Component Splitting Guide (全栈功能与组件拆分重构规范)

本规范专用于指导对巨石代码（前端单文件过长、后端单个 `.go` 文件承载过多 Action/业务逻辑）进行高内聚、低耦合的架构重构与平滑拆分，确保在零业务中断的前提下提升代码可读性、可维护性与测试覆盖率。

---

## 目录
1. [重构触发信号 (Smell Checklist)](#一重构触发信号-smell-checklist)
2. [前端组件与状态分层规范 (Vue / React)](#二前端组件与状态分层规范-vue--react)
3. [前端标准四步拆分工作流](#三前端标准四步拆分工作流)
4. [后端领域拆分规范 (Go Backend Domain Decomposition)](#四后端领域拆分规范-go-backend-domain-decomposition)
5. [后端标准四步拆分工作流](#五后端标准四步拆分工作流)
6. [全栈拆分避坑指南 (Anti-Patterns)](#六全栈拆分避坑指南-anti-patterns)
7. [矢量图标与 UI 视觉规范 (Vector Icons & Sizing Precautions)](#七矢量图标与-ui-视觉规范-vector-icons--sizing-precautions)
8. [刷新与数据操作的双重反馈规范 (User Feedback & Action Observability)](#八刷新与数据操作的双重反馈规范-user-feedback--action-observability)
9. [组件拆分中的样式引入与作用域陷阱 (CSS Scoping & Child Component Traps)](#九组件拆分中的样式引入与作用域陷阱-css-scoping--child-component-traps)
10. [拆分交付前的强制视觉验证规范 (Mandatory Browser Visual Verification)](#十拆分交付前的强制视觉验证规范-mandatory-browser-visual-verification)
11. [CSS 样式模块化细粒度拆分规范 (Modular CSS Decomposition)](#十一css-样式模块化细粒度拆分规范-modular-css-decomposition)
12. [全栈拆分标准九步闭环完整交付工作流 (End-to-End Splitting Workflow)](#十二全栈拆分标准九步闭环完整交付工作流-end-to-end-splitting-workflow)

---

## 一、重构触发信号 (Smell Checklist)

当文件满足以下任意 2 项时，必须启动组件/功能拆分：
1. **代码体量过大**：
   * 前端：单文件超过 600~800 行代码（模板 + 脚本 + 样式）；
   * 后端：单个 `.go` 文件超过 500~800 行代码；
2. **状态/方法过多**：
   * 前端：声明了 15 个以上的 `ref` / `reactive` / `useState`；
   * 后端：一个文件内实现超过 10 个不同的 Action 调度，包含庞大的 `switch-case` 分发；
3. **职责杂糅**：一个组件或文件同时承担底层连接维护、元数据查询、分页数据增删改、DDL 表结构设计、文件转储导出与脚本执行；
4. **并发锁与状态管理脆弱**：后端单文件一把大锁争用严重，或前端跨多个子业务共享局部临时状态；
5. **脆弱改动 (Shotgun Surgery)**：修改一个子功能（如导出数据），容易意外触碰或破坏另一个子功能（如表结构设计）。

---

## 二、前端组件与状态分层规范 (Vue / React)

以一个完整前端功能工具（如 `database-client`）为例，推荐的标准目录结构：

```text
tools/<tool-name>/
├── <ToolName>.vue                 # 主入口根组件（仅负责布局骨架、顶层状态注入与子组件拼装，建议 < 300 行）
├── <tool-name>.css                # 独立分离的工具全局/主题样式表
├── composables/                   # 领域业务逻辑层（纯 JS/TS，无 UI 渲染）
│   ├── useConnectionTree.js       # 模块 1: 连接管理与树状导航逻辑
│   ├── useTableData.js            # 模块 2: 表格数据加载、原地编辑、筛选与导出
│   ├── useTableDesigner.js        # 模块 3: 表结构设计器与 DDL 调度
│   ├── useSqlConsole.js           # 模块 4: SQL 编辑器、分词切分与执行历史
│   └── useTableActions.js         # 模块 5: 右键菜单调度、快捷键与表格元操作
├── components/                    # 视图展示层（纯 UI / 子视图切片）
│   ├── tabs/                      # 主工作区选项卡视图切片
│   │   ├── TabDataGrid.vue        # 数据浏览与编辑表格
│   │   ├── TabSqlConsole.vue      # SQL 控制台与执行结果面板
│   │   └── TabTableDesign.vue     # 表结构与索引设计工作区
│   ├── modals/                    # 业务对话框（每个弹窗独立文件）
│   │   ├── EditConnectionModal.vue# 新建/编辑连接弹窗
│   │   ├── ExportSqlModal.vue     # 导出 SQL 转储弹窗
│   │   └── RunSqlScriptModal.vue  # 运行 SQL 脚本文件弹窗
│   └── menus/                     # 弹出层/传送门与快捷菜单
│       ├── ContextMenuTeleports.vue # 全局右键菜单 Teleport 集合
│       └── ColumnPickerPopover.vue  # 独立选择器浮层
└── tests/ (或根目录 test-*.mjs)     # 拆分后各 Composable 的无头单元测试
```

---

## 三、前端标准四步拆分工作流

1. **依赖与状态拓扑分析 (Topology Audit)**：
   * **全局共享状态**：跨多个子视图共享的数据（当前激活连接、Tab 列表），保留在根组件中；
   * **领域私有状态**：仅属于特定功能的私有状态（设计表字段草稿、SQL 历史、导出配置），彻底下沉至领域 Composable。
2. **抽离领域 Composables (纯业务逻辑解耦)**：
   * 采用**工厂函数模式**，接收全局上下文，对外暴露最小响应式状态与操作函数；
   * 严禁 Composable 之间产生循环 `import` 引用。
3. **UI 视图切片与子组件化**：
   * 选项卡视图切片（`/components/tabs/`）；
   * 对话框独立子组件化（`/components/modals/`），自闭环显隐与表单校验；
   * 右键菜单与 Teleport 传送门集中解耦（`/components/menus/`）。
4. **双重防回归测试校验**：
   * 构建校验：`npm run build` 确保零编译错误；
   * 逻辑契约单测：运行无头单测脚本（如 `node test-*.mjs`），确保纯逻辑运行稳定。

---

## 四、后端领域拆分规范 (Go Backend Domain Decomposition)

在 Go 语言中，**同一个 `package` 下的所有 `.go` 文件共享私有结构体、变量与方法**。充分利用此天然优势，无需增加额外的 package 导入层级，即可实现零运行时成本的彻底解耦。

### 标准包内多文件领域架构（以 `databaseclient` 为例）

```text
internal/tools/builtin/databaseclient/
├── databaseclient.go      # 【入口与路由分发】定义 Tool 结构、Action 常量、Execute 入口与注册（建议 < 150 行）
├── types.go              # 【领域数据模型】统一存放所有 Request/Response 结构体、枚举与公用常量
├── conn.go               # 【连接池与生命周期】TestConnect, Connect, Disconnect, activeConnection
├── metadata.go           # 【元数据与模式查询】ListDatabases, ListTables, GetTableSchema（字段/索引解析）
├── data_ops.go           # 【数据操作与分页】GetTableData（分页/排序/搜索）, UpdateRow, InsertRow, DeleteRows
├── table_ops.go          # 【表与库 DDL 操作】RenameTable, CopyTable, TruncateTable, DropTable, CreateDatabase
├── dump.go               # 【SQL 转储引擎】DumpTableSQL, DumpDatabaseSQL（生成 DDL 与 INSERT 批次语句）
├── script_runner.go      # 【脚本流式执行】ExecSQLScript（大 SQL 文件按语句分词与流式分批执行）
└── databaseclient_test.go# 【自动化单元测试】包含对各 Action 的全覆盖测试
```

### 各文件职责与编写约定

1. **`databaseclient.go`（纯入口调度层）**：
   * 仅保留 `Tool` 结构体、`New()` 构造函数、元信息（ID, Name, Description, Category）以及核心的 `Execute()` 函数；
   * `Execute(ctx, action, payload)` 只负责 `switch action` 路由分发到各个领域的私有方法，不实现具体业务细节。
2. **`types.go`（模型层）**：
   * 集中定义所有 Payload 的 JSON 结构体；
   * 消除隐式 `map[string]any`，优先定义强类型结构，并在各方法中使用 `json.Unmarshal(payload, &req)` 解析。
3. **业务领域文件（如 `conn.go`, `metadata.go`, `data_ops.go` 等）**：
   * 所有领域处理函数均作为 `Tool` 结构体的方法：`func (t *Tool) handleXxx(ctx context.Context, payload []byte) (any, error)`；
   * 连接相关的结构体（如 `activeConnection`）及其内部方法（如 `queryPage`, `generateDDL`）内聚在专属领域文件中。

---

## 五、后端标准四步拆分工作流

```mermaid
graph LR
    A[1. Action 归类与职责清单] --> B[2. types.go 结构体下沉]
    B --> C[3. 领域文件平移与方法收敛]
    C --> D[4. go test & go build 校验]
```

1. **第一步：Action 梳理与领域归类**：
   * 列出所有支持的 Action 常量；
   * 将每个 Action 划分到对应领域（连接、元数据、数据读写、DDL、转储、脚本）。
2. **第二步：抽取 `types.go`**：
   * 将散落在主文件各处的入参/出参 `struct` 统一下沉到 `types.go`；
   * 保证数据结构统一、无重复定义。
3. **第三步：按领域逐个文件平移迁移**：
   * 新建领域文件（如 `conn.go`），将关联的处理方法整块平移；
   * 检查接收者方法与锁保护范围（`t.mu.RLock()` / `t.mu.Lock()`），确保细粒度并发安全。
4. **第四步：自动化测试与编译双重锁死**：
   * 运行 `go test -v ./...`，确保已有功能单测 100% 通过；
   * 运行 `go build ./...`，确保所有文件同包编译无冲突。

---

## 六、全栈拆分避坑指南 (Anti-Patterns)

| 禁忌做法 (Don't) | 正确实践 (Do) |
| :--- | :--- |
| ❌ 前端不同 Composable 之间产生相互 `import` 的循环引用 | ✅ 建立单向数据流；若需要跨模块协同，在根组件或通过全局状态事件通信 |
| ❌ 拆分时破坏 Vue 响应式（例如解构 `const { rows } = dataState`） | ✅ 使用 `toRefs(dataState)` 或直接通过 `dataState.rows` 访问 |
| ❌ 子组件 emit 时将 props 中的只读代理（shallowReadonly 数组/对象）直接回传父级执行原地突变（`.splice()` / `.push()`），导致操作失效或响应式断裂 | ✅ 子组件仅 emit 语义化事件与行索引/Key（如 `emit('remove-row', index)`），由持有原始响应式状态（`reactive`/`ref`）的父级或 Composable 执行状态修改；或通过 `v-model` 标准双向绑定 |
| ❌ 图标未设固定宽高或缺少 `flex-shrink: 0`，父级未设置 `white-space: nowrap` 导致窄屏或紧凑容器下文字换行、图标被挤压变形 | ✅ 图标统一设置 `flex-shrink: 0` 与显式像素宽高（如 `14px`），外层按钮统一 `inline-flex` + `white-space: nowrap` + `align-items: center`，杜绝变形与错位 |
| ❌ 后端在同一 package 下随意增加复杂子包导致循环依赖（import cycle） | ✅ 优先利用 Go 同 package 多文件拆分；无特殊需求不随意划分微型 package |
| ❌ 后端各领域方法中使用全局无锁裸写共享 map | ✅ 明确并发所有权，连接池和全局实例集中由 `t.mu` 保护，读写锁粒度最小化 |
| ❌ 用户主动点击的“刷新 / 重新加载 / 同步”采用静默执行（无按钮 loading、无图标旋转、无结果提示），数据无变化时导致用户误以为系统卡死或点击失效 | ✅ 必须实现双重反馈规范：① 按钮与图标挂载 360° 旋转动效（锁定最小 350~450ms 动效时长），期间禁用防重复提交；② 请求完成弹出全局明确的 Toast 提示（附带最新数据概览或状态说明） |
| ❌ 拆分后未运行单测就直接交付 | ✅ 必须通过前后端双重自动化验证（`npm run build` + `test-db-client.mjs` + `go test`） |
| ❌ 在父组件 `<style scoped>` 中用 `@import` 引入公共 CSS，导致 scoped hash 阻断子组件选择器，样式全盘丢失 | ✅ 在 `<script setup>` 顶部直接 `import './styles/xxx.css'`，并由外层业务类名（如 `.iptool-container`）做命名空间隔离 |
| ❌ 拆分完成仅凭 `npm run build` 成功就直接交卷，忽略真实排版渲染 | ✅ 交付前必须通过真实浏览器（`browser_subagent`）实地加载页面并截屏核验，确保按键、表格、分栏视觉效果 100% 正常 |

---

## 七、矢量图标与 UI 视觉规范 (Vector Icons & Sizing Precautions)

在复杂桌面端工具应用（如 Database Client、Redis Client、HTTP 调试等）中，高密度的按钮、表格操作项与标签页大量依赖图标。若缺乏严谨的尺寸、弹性与色彩约束，极易引发布局错位、图标拉伸压扁或主题对比度崩塌。

### 1. 严格尺寸与弹性防变形（Flex-Shrink 约束）

* **显式宽高定义**：
  * 每个 `<svg>` 标签必须声明 `viewBox`（如 `viewBox="0 0 24 24"`）以及原生属性 `width="14"`、`height="14"`；
  * CSS 样式中必须强制声明尺寸与防挤压：
    ```css
    .icon-svg,
    .btn-icon svg {
      width: 14px;
      height: 14px;
      flex-shrink: 0; /* 核心：防止父级 flex 布局空间不足时将图标压缩为椭圆或扁线 */
    }
    ```
* **推荐的阶梯尺寸规范**：
  * **微型操作/表格行内按钮 (Mini Actions)**：`12px ~ 13px`，间距 `gap: 4px`；
  * **常规工具栏/Tab 标签 (Toolbar & Tabs)**：`14px ~ 15px`，间距 `gap: 6px`；
  * **主导航/首屏卡片 (Nav & Hero Icons)**：`16px ~ 20px`，间距 `gap: 8px`；
  * **缺省空状态 (Empty State)**：`32px ~ 48px`，居中独立容器。

### 2. 按钮防文字折行约束（Text Wrap Prevention）

在紧凑侧边栏、可拖拽分栏（Splitter）或自适应卡片中，按钮文字折行会导致高度撑开、UI 视觉瞬间崩塌：

```css
/* 规范的标准按钮布局模板 */
.action-btn,
.add-row-mini-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  white-space: nowrap; /* 核心：严格禁止文字折行，保证一行排布 */
  overflow: hidden;
  text-overflow: ellipsis; /* 超长时优雅截断而非折行换行 */
}
```

### 3. 图标色彩继承与主题适配（Theme & Contrast）

* **使用 `currentColor` 实现自动变色**：
  * SVG 内部的 `stroke` 或 `fill` 属性应设为 `currentColor`，使其随父级文本的 `color` 及 `:hover` / `:active` 状态自动变色，避免为每个状态单独编写多份 SVG 代码。
* **双主题对比度基线**：
  * **深色模式 (Dark Theme)**：
    * 常规/弱化图标：`#94a3b8` (Slate 400)；
    * 悬停/激活图标：`#38bdf8` (Sky 400) 或 `#ffffff`；
    * 危险/删除操作：`#f87171` (Red 400)。
  * **浅色模式 (Light Theme)**：
    * 常规/弱化图标：`#64748b` (Slate 500) 或 `#475569`；
    * 悬停/激活图标：`#0284c7` (Sky 600)；
    * 危险/删除操作：`#ef4444` (Red 500)，背景悬停 `#fee2e2`。

### 4. 几何线宽与渲染平滑度 (Geometric Consistency)

* **一致的描边与拐角**：
  * 线性图标统一采用 `stroke-width="2"`、`stroke-linecap="round"`、`stroke-linejoin="round"`；
  * 避免同一界面中混用不同粗细或同时出现 1px 发丝线与 2.5px 粗线条；
* **清晰度渲染优化**：
  * 在全局样式中可加入 `shape-rendering: geometricPrecision;`，确保在各类高分屏或缩放比例下图标边缘平滑不产生毛刺。

---

## 八、刷新与数据操作的双重反馈规范 (User Feedback & Action Observability)

在全栈或富客户端应用中，用户对主动触发的命令操作（特别是“重新加载 / 刷新 / 同步 / 重新连接”）对系统响应敏感度极高。如果后端或本地数据未发生改变，且前端缺少显式微交互和状态反馈，用户会判定为“功能失效”、“假死”或“点击无效”。

因此，**所有涉及“刷新 / 重新获取数据”的操作，必须无条件遵循以下双重反馈机制**：

### 1. 视觉动效反馈 (Visual Animation & Anti-Spam)

* **旋转加载动画**：
  * 按钮内的刷新/重试矢量 SVG 图标必须在加载状态（`isReloading || isLoading`）期间动态挂载旋转样式（如 `.spin-rotate`）；
  * 必须配置平滑的关键帧动画：
    ```css
    @keyframes btn-spin {
      from { transform: rotate(0deg); }
      to { transform: rotate(360deg); }
    }
    .spin-rotate {
      animation: btn-spin 0.65s linear infinite;
    }
    ```
* **最小视觉感知时长（Minimum Perceptual Duration）**：
  * 本地或极快接口（< 50ms）必须在 `finally` 中保留 **350ms ~ 450ms** 的平滑延迟解除旋转状态，防止旋转动画一闪而过导致肉眼无法捕捉；
* **防重入与禁用保护**：
  * 刷新进行中按钮必须置为 `:disabled="isReloading"` 并添加 `:class="{ 'is-loading': isReloading }"`（降低不透明度或改变鼠标为 `wait`），杜绝重复狂点导致后台并发请求风暴。

### 2. 结果状态反馈 (Result Toast Notifications)

* **成功加载必须提供明确 Toast**：
  * 即使数据无实质变更，也必须弹出轻量级的全局成功提示，例如：
    * `showToast("已刷新「" + keyName + "」数据 (大小: " + size + ", TTL: " + ttl + ")", "success")`
    * `showToast("已刷新连接列表与状态", "success")`
* **异常与过期主动拦截**：
  * 若目标在服务器端已不存在或已过期，严禁吞掉异常，必须主动抛出警告级别 Toast（如 `showToast("目标数据在服务器上已不存在或已过期", "warn")`），并安全关闭关联的 Tab 或清理过期选项；
  * 若网络或接口异常，必须明确提示 `showToast("刷新失败: " + err.message, "error")`。

---

## 九、组件拆分中的样式引入与作用域陷阱 (CSS Scoping & Child Component Traps)

当将超大单体 Vue 组件拆分为多个子组件（如 `Toolbar.vue`、`Table.vue`、`Panel.vue`）并外置公共 CSS 时，极易出现**全局样式全盘失效、UI 塌陷成原生 HTML** 的严重事故。

### 1. 致命陷阱：父组件 `<style scoped>` 无法作用于子组件内部

* **错误反例 ❌**：
  ```html
  <!-- SocketSnifferTool.vue (父组件) -->
  <template>
    <div class="iptool-container">
      <SnifferToolbar /> <!-- 子组件内部包含 class="action-btn" -->
      <PacketTable />    <!-- 子组件内部包含 class="packet-table" -->
    </div>
  </template>

  <style scoped>
  /* 致命错误！该 import 会被编译为带有父组件 data-v-xxxx 的限定选择器 */
  /* 例如: .action-btn[data-v-xxxx] */
  /* 但子组件内部节点只有自己的 data-v-yyyy，根本无法匹配，导致所有子组件样式丢失！ */
  @import './styles/socket-sniffer.css';
  </style>
  ```

### 2. 规范正解：Script 顶层导入与业务命名空间隔离

* **正确做法 ✅**：
  1. **在 `<script setup>` 顶部直接以 ES Module 导入**：
     ```html
     <script setup>
     // 直接导入样式，避免 scoped 属性破坏子组件内部选择器匹配
     import './styles/socket-sniffer.css'
     </script>
     ```
  2. **使用顶层业务专属类名进行命名空间隔离**：
     CSS 文件内部所有规则必须包裹在顶层容器类名下（如 `.iptool-container .action-btn`），从根源杜绝全局样式污染，同时确保所有深层子组件、弹窗、下拉列表均能 100% 继承完整样式设计。

### 3. 严格命名空间防护，严禁任何“裸选择器”（No Naked Selectors）
* **事故警示 ❌**：在抽离公共样式时，严禁出现未经业务命名空间前缀限定的常见通用类名，例如：
  * `.nav-item` / `.nav-item.active`（会直接覆盖主框架 SideBar 侧边栏的选中高亮样式，将其染成黑块！）
  * `.dialog-body` / `.dialog-header` / `.dialog-footer`（会直接污染其它工具模态框，强制覆盖其排列方向和间距！）
  * `.action-btn` / `.btn-text` / `.active-badge`
* **正确做法 ✅**：所有业务样式选择器必须 100% 以专属父级为根（如 `.filter-dialog .nav-item`、`.iptool-container .action-btn`），保证离开组件根容器后在全局无任何副作用。

---

## 十、拆分交付前的强制视觉验证规范 (Mandatory Browser Visual Verification)

**绝不能仅凭 `npm run build` 构建成功就判定拆分完成并向用户交付！**
`npm run build` 仅能验证 JavaScript/Vue 语法正确性与模块导入导出合法性，**无法检测任何 CSS 选择器命中失败、作用域隔离穿透失效或 UI 容器塌陷**。

### 1. 强制验证工作流
每次完成一个组件的重构拆分后，必须按以下三步进行视觉检验：
1. **确认服务运行**：检查本地 Vite/开发服务器（如 `http://localhost:5173`）处于活跃监听状态；
2. **浏览器实景核对**：
   - 借助 `browser_subagent` 或无头浏览器直接导航至该工具路由/标签页；
   - 触发一次渲染，捕获真实页面高精度截图；
3. **关键视觉检查清单 (Visual Checklist)**：
   - [ ] 顶部工具栏按钮背景色、边框、图标与文字是否水平居中对齐；
   - [ ] 表格/树形结构是否有正确的行列边框、背景交替色与高亮选中行；
   - [ ] 左右/上下分栏比例是否符合预期，有无内容被挤压溢出或垂直拉伸；
   - [ ] 暗色（Dark）与浅色（Light）主题切换下文字与边框对比度是否清晰舒适；
   - [ ] 弹窗（Dialog/Modal）遮罩层、卡片圆角与操作按钮是否正常居中浮动。

---

## 十一、CSS 样式模块化细粒度拆分规范 (Modular CSS Decomposition)

**严禁把一个工具的所有样式整体打包成一个 500~1000 行的大单体 CSS 文件！**
单体 CSS 维护成本极高、容易产生样式死角与选择器冲突。样式表必须与前端子组件、UI 领域一一对应，实现细粒度模块化解耦。

### 1. 标准样式目录结构 (`styles/`)
每个前端工具目录下必须建立 `styles/` 子目录，拆分为以下标准模块：

```text
frontend/src/tools/<tool-name>/styles/
├── <tool-name>.css        # 【主样式总入口】使用 @import 集中汇聚各模块，外部主组件仅需导入这一个入口文件
├── base.css               # 【基础与布局】容器尺寸、flex 弹性骨架、通用图标基类、通用文字按钮 (.txt-btn)
├── toolbar.css            # 【顶部/工具栏】搜索框、操作按钮、模式切换胶囊、参数输入与下拉选择
├── content.css / table.css# 【主内容/表格】数据表格、代码高亮视口、卡片网格矩阵
├── modals.css             # 【对话框与菜单】弹窗浮层、右键上下文菜单、抽屉抽拉面板
└── theme.css              # 【双主题适配保障】浅色模式 (html[data-theme="light"]) 与深色模式的高反差强化
```

### 2. CSS 拆分三大铁律
1. **体量约束**：拆分出的单个 CSS 文件体积原则上控制在 **100~250 行以内**，超过 300 行必须继续二次细化。
2. **第一行强制规范注释**：
   * 所有新创建的 `.css` 文件第一行**必须包含清晰的中文功能说明注释**，例如：
     ```css
     /* toolbar.css: 局域网 IP 扫描工具栏、操作按钮、轮询监控开关与状态指示样式 */
     ```
3. **主入口 `@import` 汇聚**：
   * 主样式文件 `<tool-name>.css` 第一行写明入口总括注释，随后使用标准 CSS `@import` 汇集所有子样式表：
     ```css
     /* lan-ip-scan.css: 局域网 IP 扫描主样式入口，按模块导入工具栏、矩阵网格、列表表格、弹窗与主题样式 */
     @import './toolbar.css';
     @import './matrix-grid.css';
     @import './table-view.css';
     @import './modals.css';
     @import './theme.css';
     ```

---

## 十二、全栈拆分标准九步闭环完整交付工作流 (End-to-End Splitting Workflow)

在对工具进行全栈重构与拆分时，**严禁只拆分了后端和前端 Vue 组件就草率交付！** 必须严格遵循以下 **九步闭环标准化交付清单**，步步推进、步步校验：

```mermaid
graph TD
    S1[第 1 步：后端领域拆分] --> S2[第 2 步：后端自动化单测验证]
    S2 --> S3[第 3 步：前端 Composables 业务解耦]
    S3 --> S4[第 4 步：前端 UI 视图与子组件拆分]
    S4 --> S5[第 5 步：CSS 样式按领域模块化细分]
    S5 --> S6[第 6 步：全文件首行注释严格自检]
    S6 --> S7[第 7 步：前端生产打包 build 锁死]
    S7 --> S8[第 8 步：双主题与交互细节实景核验]
    S8 --> S9[第 9 步：文档与注册元信息同步交付]
```

### 📋 九步闭环执行细则

#### 第 1 步：后端领域拆分 (Backend Domain Decomposition)
- 提取 `types.go`：统一存放所有的 Request/Response Payload、Action 常量、数据模型结构体；
- 提取领域业务文件（如 `conn.go`, `scanner.go`, `storage.go`, `proxy.go` 等）；
- 精简入口文件 `<tool>.go`，将核心主调度器精简为纯路由转发（建议 `< 120` 行）。

#### 第 2 步：后端自动化单测验证 (Backend Test Verification)
- 完善 `<tool>_test.go`，覆盖各核心 Action 与异常分支；
- 必须运行 `go test -v ./internal/tools/builtin/<tool>/...`，**确保 100% PASS**。

#### 第 3 步：前端 Composables 业务逻辑解耦 (Business Logic Separation)
- 将状态管理与网络请求下沉至 `composables/useXxx.js`（纯 JS，无任何 template 依赖）；
- 保持单向数据流与清晰的入参/出参，杜绝循环依赖。

#### 第 4 步：前端 UI 视图切片与子组件化 (Component Decomposition)
- 拆分为单一职责的子组件（如 `Navbar.vue`, `TableView.vue`, `DetailModal.vue`）；
- 主入口组件 `<Tool>Tool.vue` 仅负责骨架布局与子组件装配，代码量精简至 **`< 250 行`**。

#### 第 5 步：CSS 样式按领域模块化细分 (Modular CSS Splitting)
- 在 `styles/` 下按模块创建独立 CSS 文件（如 `toolbar.css`, `matrix.css`, `modals.css`, `theme.css`）；
- 严格限定在根命名空间下，禁止任何未加前缀的“裸选择器”；
- 主样式入口 `<tool>.css` 通过 `@import` 汇聚。

#### 第 6 步：全文件首行注释严格自检 (Mandatory First-Line Comments)
- **铁律**：所有重构和新建的 Go、Vue、JS、CSS 文件的**第 1 行必须包含详实明确的中文功能注释**；
- 必须执行自动化检测脚本，验证覆盖率必须达到 **100%**。

#### 第 7 步：前端生产打包校验 (Production Build Lock)
- 必须在终端执行 `npm run build`；
- 确保 Vite 编译在几秒内顺利完成，**零 Error、零 Warning**。

#### 第 8 步：双主题与交互细节实景核验 (Dual-Theme & Visual Details)
- 检查浅色模式（`html[data-theme="light"]`）下的输入框、表格、文字对比度，杜绝任何发白或隐形文字；
- 检查按钮文字防折行（`white-space: nowrap`）；
- 检查图标是否全部升级为现代矢量 SVG 并具备固定宽高与 `flex-shrink: 0`。

#### 第 9 步：文档与注册元信息同步交付 (Docs & Tool Metadata Sync)
- 检查后端 `Info()` 中的版本号、特性描述（`Degraded`、`Tags`、`Keywords`）是否准确；
- 检查 `docs/<tool>使用说明.md`，若重构涉及配置或功能变动，同步更新用户文档；
- 向用户系统汇报前后端文件行数缩减对比、拆分架构与验证状态。


