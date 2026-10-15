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
| ❌ 拆分后未运行单测就直接交付 | ✅ 必须通过前后端双重自动化验证（`npm run build` + `test-db-client.mjs` + `go test`） |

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
