# Toolbox 工具箱 — 优化与补充方案

> 基于对全量源码的分析（31个工具，前端 Vue 3 + Vite，后端 Go + Wails v2），以下按优先级与模块分组列出可落地的改进项。

---

## 🔴 P0 — 高优先级（功能缺口 / 体验痛点）

### 1. 数据库管理工具：支持 PostgreSQL

**现状**：`conn.go` 仅注册了 `mysql` 和 `sqlite` 驱动，`ConnectionModal.vue` 也只显示两个选项卡。

**方案**：
- 后端引入 `github.com/lib/pq` 或 `github.com/jackc/pgx/v5/stdlib` 驱动。
- `conn.go` 的 `switch dbType` 分支新增 `"postgresql"/"postgres"` 分支，构造 DSN `postgres://user:pass@host:port/db?sslmode=disable`。
- `ConnectionModal.vue` 增加第三个选项卡 **PostgreSQL**，表单字段复用 MySQL 组，新增 `SSL 模式` 下拉框（disable / require / verify-ca）。
- `metadata.go` 中的 `SHOW TABLES`、`SHOW DATABASES` 等 MySQL 专属语句需按 `dbType` 分支改写为 `pg_catalog` 查询。

**工作量估算**：后端 ~3天，前端 ~1天。

---

### 2. 数据库管理工具：SQL 控制台多语句分段执行

**现状**：`useSqlConsole.js` 把整个编辑框内容作为单条 SQL 传给后端，遇到 `INSERT ... ; UPDATE ... ;` 的脚本只能整体发送，无法逐句执行。

**方案**：
- 前端分词器：按 `;` 拆分（需排除字符串/注释内的 `;`），高亮当前光标所在语句。
- 新增 **执行当前语句** 快捷键：`Ctrl+Enter` 执行当前光标所在语句，`Ctrl+Shift+Enter` 执行全部。
- 后端 `script_runner.go` 已有多语句执行逻辑，前端补上 UI 分步展示每条语句的执行结果与耗时。

---

### 3. Redis 调试工具：密码认证 / DB 切换 / Sentinel 模式

**现状**：`conn.go` 使用 `go-redis`，`ConnectionModal.vue` 缺少 `Password`、`DB Index`、`TLS` 等字段。

**方案**：
- `ConnectionModal.vue` 增加：密码输入框、DB 编号（0–15 下拉）、`连接模式` 切换（Standalone / Sentinel / Cluster）。
- Sentinel 模式下增加 Master Name 和多节点地址列表输入。
- 后端 `conn.go` 根据模式构造 `redis.FailoverClient` 或 `redis.ClusterClient`。

---

### 4. 代码编辑器：文件树侧边栏（工作区）

**现状**：`CodeEditorTool.vue` 只有标签栏，每次需通过 "打开文件" 对话框选文件，无法浏览目录结构。

**方案**：
- 新增 `EditorFileTree.vue` 侧边栏，可折叠（同 SSH-SFTP 的文件树组件风格）。
- 后端暴露 `ListDirectory(path)` 和 `OpenFolder(path)` 接口。
- 支持"打开文件夹"作为工作区根目录，树形浏览 + 双击打开。
- 侧边栏宽度可拖拽调整（复用项目内已有的 splitter 逻辑）。

---

## 🟠 P1 — 中优先级（功能增强）

### 5. HTTP 客户端：Postman 集合导入

**现状**：`useApiTree.js` 只支持自己格式的项目文件，无法导入同事共享的 Postman Collection v2.1 JSON。

**方案**：
- 新增 `ImportCollectionModal.vue`，支持拖拽上传 `.json`。
- `useProjectStore.js` 增加 `importFromPostman(json)` 解析函数，将 Postman 集合映射为内部 `folder → request` 树结构。
- 仅需支持 v2.1 格式，GET/POST/PUT/DELETE 基础请求、Headers、Body（raw/form-data）、环境变量引用 `{{variable}}`。

---

### 6. HTTP 客户端：cURL 双向转换 + XML/HTML 响应预览

**现状**：`CurlModal.vue` 只有 cURL 导出，无法从 cURL 命令反向填充请求；XML/HTML 响应无格式化。

**方案**：
- `CurlModal.vue` 增加 "从 cURL 粘贴导入" 功能，正则解析 URL、Headers、`-d` 体、`-X` 方法并填充到当前编辑器。
- XML 响应：手写轻量缩进逻辑展示树形结构。
- HTML 响应：内嵌 `<iframe srcdoc>` 预览模式（参考已有内置浏览器工具）。

---

### 7. SSH 终端：多终端分屏

**现状**：`SSHTerminalView.vue` 每个标签只有一个终端面板，无法上下/左右分屏。

**方案**：
- 在终端标签头部增加"水平分割"和"垂直分割"按钮。
- 分出的分屏共享同一个 SSH 连接（复用 `connId`，启动新 Shell Channel）。
- 分屏容器使用 CSS Grid + 拖拽分隔条实现动态比例调整。

---

### 8. 数据库管理工具：表数据批量 CSV 导入

**现状**：已有导出 CSV/JSON/INSERT，但缺少批量导入 CSV 功能。

**方案**：
- 新增 `ImportCsvModal.vue`：拖拽上传 CSV、预览列映射（自动检测 Header → 表字段）、支持 INSERT IGNORE / REPLACE INTO 两种冲突处理模式。
- 后端新增 `import-csv` action：流式读取 CSV，分批 INSERT（1000行/批）并返回进度百分比。

---

### 9. 端口占用排查：实时监控 + 进程分组

**现状**：`PortTable.vue` 只有静态列表，每次刷新全量更新，无历史趋势。

**方案**：
- 增加 **实时模式** 开关（每 3s 自动刷新），高亮新增/消失端口（绿色淡入 / 红色淡出动画）。
- 侧边新增迷你折线图（SVG 路径，不引入额外依赖）展示端口数量历史趋势。
- 增加 **按进程名分组** 视图（GROUP BY 进程名，展示该进程占用的所有端口与协议）。

---

### 10. Ping / 追踪路由：路径可视化

**现状**：`TracerouteTable.vue` 以纯表格展示 TTL 节点，缺乏空间感。

**方案**：
- 在表格上方增加横向"节点路径条"（每个 TTL hop 一个圆点，连线颜色按延迟分级：绿色 <50ms，橙色 <200ms，红色 ≥200ms）。
- 鼠标悬停圆点显示 tooltip：IP、hostname、往返时延三次探测值。

---

## 🟡 P2 — 低优先级（细节打磨）

### 11. 全局：键盘快捷键面板

快捷键分散在各工具，用户无处查阅。在 `CommandPaletteModal.vue` 底部增加 "快捷键参考" 折叠面板，按工具分组列出；支持 `?` 键在当前工具内快速呼出。

### 12. 数据库表格：右键菜单补全

`TableDataGrid.vue` 右键菜单新增：复制单元格值、复制行为 JSON、复制行为 INSERT 语句、以该行 PK 为 WHERE 条件新建查询。

### 13. 代码编辑器：文件编码自动检测

后端读取文件时用 `golang.org/x/text/encoding/simplifiedchinese` 检测 GBK/GB2312 并自动转码为 UTF-8；状态栏增加 BOM 指示与切换按钮。

### 14. 命令面板：跨工具操作命令

各工具注册自身命令集合（`{ label, icon, action }[]`），命令面板搜索时可匹配工具操作命令，Enter 执行（激活该工具并触发操作）。

### 15. 全局：主题切换过渡动画

切换主题时颜色值瞬间跳变，体验生硬。为 CSS 自定义变量载体元素添加 `transition: background-color 0.25s ease, color 0.15s ease`，注意排除 CodeMirror、xterm.js 等内部元素。

---

## 📋 新工具建议

| 工具名 | 描述 | 优先级 |
|--------|------|--------|
| **WebSocket 客户端（单机）** | 现有 WS 工具是服务端，缺少连接到外部 WS Server 的纯客户端模式 | P1 |
| **DNS 查询工具** | 输入域名查询 A / AAAA / MX / TXT / CNAME，支持自定义 DNS 服务器 | P1 |
| **正则表达式调试器** | 实时高亮匹配、捕获组可视化、多语言语法切换（Go / JS / Python） | P2 |
| **时区转换器** | 多城市同屏对比、时间戳 ↔ 本地时间、夏令时标注 | P3 |
| **哈希文件校验** | 拖拽文件计算 MD5/SHA1/SHA256，支持与预期值比对并显示 ✓/✗ | P2 |

---

## ⚙️ 工程质量

| 项目 | 现状 | 建议 |
|------|------|------|
| **Bundle 体积** | `CodeEditorTool-*.js` 达 708 KB | 对 CodeMirror 语言扩展做动态 `import()`，预计可减少 30%+ |
| **Go 版本号** | `go.mod` 中写的是 `go 1.26.0`（超前版本） | 核实并修正为实际使用版本（如 `go 1.22`），避免 CI 工具链报错 |
| **测试覆盖率** | 9 个前端测试套件，无 E2E 测试 | 增加 Playwright E2E 覆盖核心用户流程（连接DB、执行SQL、SSH 登录） |
| **错误边界** | `try/catch` 分散在各 composable | 封装全局 `useErrorHandler` composable，统一错误日志收集与上报 |
| **CSS 变量文档** | `style.css` 中变量无文档注释 | 在 `style.css` 顶部用注释分块说明各变量语义与取值范围 |
