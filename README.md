# Toolbox 工具箱

基于 **Go + Wails v2 + Vite + Vue 3** 的本地桌面工具箱框架，用于把日常小工具（JSON 处理、编码转换、文本对比、
系统信息查询等）统一集成到一个桌面应用里。

- **后端**：Go + Wails v2，负责业务逻辑与工具模块的注册、调度
- **前端**：Vue 3 + Vite，负责界面渲染
- **扩展方式**：新增一个工具 = 一个 Go 包 + 一个 Vue 组件，前后端通过统一的 `ID` 关联

---

## 一、目录结构

```
toolbox/
├── main.go                      # 应用入口：窗口配置、单实例、启动参数与 Wails 启动
├── app.go                       # App 核心：生命周期、注册中心、热键/IPC、RunTool 与退出清理
├── app_ai.go / app_backup.go / app_config.go / app_diagnostics.go
├── app_docs.go / app_license.go / app_storage.go / app_window.go
├── hotkey_*.go / shortcut_*.go / window_*.go / relaunch_*.go  # Windows 热键、快捷方式、窗口与重启
├── go.mod / go.sum              # Go 依赖
├── wails.json                   # Wails 项目配置（前端安装/构建/开发命令与构建钩子）
├── Dockerfile.build             # Ubuntu 22.04 下的 Linux 打包镜像（可选）
├── build/                       # 打包资源目录（图标、Windows 清单、NSIS 安装脚本等）
├── docs/                        # 工具使用说明与授权说明（内嵌进应用，应用内可查看）
├── docs_dev/                    # 开发、设计、排期与历史排查文档（不内嵌）
├── scripts/
│   ├── genlicense/              # 管理员许可证签发 CLI
│   ├── compress.ps1             # 发布前可执行文件压缩钩子（UPX）
│   └── check_pet_assets.py / audit_pet_assets.py  # 桌宠素材检查脚本
├── internal/
│   ├── ai/                      # AI 对话服务、配置与桌宠记忆
│   ├── applog/                  # 文件日志（轮转、尾部读取）
│   ├── ipc/                     # 单实例唤醒与进程间文件转发
│   ├── license/                 # 软件授权（机器码、Ed25519 验签、防时钟回拨）
│   ├── pet/                     # 桌宠成长、需求、事件与存档
│   ├── userstore/               # 配置/历史/凭据存储（SQLite + DPAPI 保护）
│   └── tools/                   # 工具接口、注册中心与 builtin/ 下 34 个内置工具
│       ├── tool.go / registry.go / categories.go
│       └── builtin/             # 各工具独立 Go 包（jsonfmt、httpclient、screenshot 等）
└── frontend/                    # 前端（Vite + Vue 3）
    ├── index.html / package.json / vite.config.js / eslint.config.js
    ├── wailsjs/                 # Wails 自动生成的 Go 绑定（勿手改）
    ├── tests/                   # Node 单元测试（markdown、diagnostics、数据库组合函数等）
    └── src/
        ├── main.js / App.vue / style.css
        ├── components/          # 通用界面：TitleBar、SideBar、ToolLayout、设置弹窗等
        ├── composables/         # 目录检索、工具运行器、偏好、备份、授权、诊断等
        ├── pet/                 # 桌宠组件、状态、动画、样式与工具函数
        ├── tools/               # 34 个工具页面（按工具 ID 分目录）
        └── utils/               # Markdown 清洗、存储、模糊匹配、会话状态等
```

---

## 二、环境要求

| 组件      | 建议版本   | 说明                                                      |
|-----------|-----------|-----------------------------------------------------------|
| Go        | ≥ 1.26.0  | 与 go.mod 保持一致                                             |
| Node.js   | ≥ 20      | 本机为 v24.11.0，CI 使用 Node 24                              |
| npm       | 随 Node   | 本机为 11.6.1                                             |
| Wails CLI | v2.11.0   | 与 go.mod 中的 wails v2 版本保持一致，安装：`go install github.com/wailsapp/wails/v2/cmd/wails@v2.11.0` |

---

## 三、运行与构建

```powershell
cd D:\encode\GO\toolbox

# 1) 安装前端依赖（wails dev 在检测到 node_modules 缺失时会自动执行）
cd frontend; npm install; cd ..

# 2) 开发模式：前端热更新 + 后端自动重编译，并自动重新生成 wailsjs 绑定
wails dev

# 3) 生产构建：产物位于 build\bin\toolbox.exe
wails build

# 4) 单元测试
go test ./...
```

> 浏览器调试：`wails dev` 会同时提供一个调试服务（默认 http://localhost:34115），
> 可直接在浏览器中打开并通过 devtools 调用 Go 方法。

---

## 四、如何新增一个工具模块

以「Base64 编解码」为例：

1. **后端实现**：新建 `internal/tools/base64/base64.go`，实现 `tools.Tool` 接口（`Info()` + `Run()`）。
2. **后端注册**：在 `internal/tools/builtin/builtin.go` 的 `RegisterAll` 中追加 `r.Register(base64.New())`。
3. **前端页面**：新建 `frontend/src/tools/base64/Base64Tool.vue`，
   通过 `RunTool('base64', JSON.stringify({ ... }))` 调用后端逻辑。
4. **前端登记**：在 `frontend/src/tools/index.js` 的 `toolComponents` 中补一行映射：
   `'base64': defineAsyncComponent(() => import('./base64/Base64Tool.vue'))`。

完成后重新执行 `wails dev`，侧边栏会自动出现新工具入口（工具列表由后端注册中心下发，无需改动 App.vue）。

> 完整步骤（元数据字段说明、注册期校验、前端容器用法、调试与发布）见
> **[工具箱开发指引](docs_dev/工具箱开发指引.md)**。

### 开发约定

- `tools.Info.ID` 是前后端唯一关联键，两侧必须完全一致。
- `Tool.Run(ctx, payload)` 的 `payload` 统一约定为 **JSON 字符串**；返回值会被序列化为 JSON 回传前端。
- 工具内部错误通过 `error` 返回，前端会以 Promise reject 的形式捕获，直接展示给用户即可。
- 新增或修改带参方法后，`wails dev` / `wails build` 会自动重新生成 `frontend/wailsjs/` 下的绑定文件，
  手工编辑的内容会被覆盖，请勿在该目录内做业务改动。

---

## 五、设计与规划

- **[桌宠动作扩展](docs_dev/桌宠动作扩展.md)**：共享动作清单、动作队列与优先级、四组新增动作素材的接入和启用方法。

- **[工具箱开发指引](docs_dev/工具箱开发指引.md)**：面向开发者的扩展指引，内容包括：
  1. 扩展模型总览：新增一个工具 = 一个 Go 包 + 一个 Vue 组件，前后端以 `Info.ID` 关联；
  2. 新增工具的后端步骤、`tools.Info` 全字段说明与 `Registry` 注册期校验规则；
  3. 新增工具的前端步骤：`ToolLayout` 五段式容器用法、`useToolRunner` 状态机、`index.js` 登记；
  4. 前后端约定（payload 为 JSON 字符串、错误返回、`wailsjs` 绑定勿手改、前端体量阈值）；
  5. 开发调试（`wails dev`）、打包发布（`wails build`）、完整示例与常见问题排查表。

- **[工具箱设计方案](docs_dev/工具箱设计方案.md)**：本工具箱的设计基线文档，内容包括：
  1. 信息架构：13 个一级分类（编码转换、代码格式化、加密与哈希、数据转换、生成器、文本处理、日期时间、
     网络工具、图片工具、PDF 与文件、开发辅助，以及桌面端特有的「协议调试」「本地系统」）与 104 项工具的
     P0/P1/P2 分级清单；
  2. 界面布局与交互：顶部全局搜索与最近使用、左侧分类导航、卡片网格、工具页统一容器、收藏机制（含 ASCII 布局图）；
  3. `tools.Info` 元数据扩展规范（`Category` / `Keywords` / `Icon` / `Order` / `Runtime` / `Stage` 等新增字段）
     与 `Registry` 注册校验、分类注册表设计；
  4. 前端处理与下发 Go 后端处理的边界划分原则（大文件、本地文件系统、内网请求）；
  5. 分批落地路线与验收要点。

> 新增工具模块前，建议先阅读该文档的第 4 章（元数据规范）与第 5 章（职责边界）。

---

## 六、内置工具使用说明文档

当前系统已内置 34 款工具（按后端注册中心 `builtin.RegisterAll` 的实际注册结果与分类顺序列出），点击对应文档可查看详细功能、操作步骤与常见排障指引：

| 分类 | 工具名称 | 工具 ID | 文档链接 |
| :--- | :--- | :--- | :--- |
| **转换与编码** | Hex 进制转换 | `hex-convert` | [Hex进制转换使用说明.md](docs/Hex进制转换使用说明.md) |
| **转换与编码** | JSON 格式化 | `json-formatter` | [JSON格式化使用说明.md](docs/JSON格式化使用说明.md) |
| **转换与编码** | 时间戳转换 | `timestamp-conv` | [时间戳转换使用说明.md](docs/时间戳转换使用说明.md) |
| **转换与编码** | 图片 Base64 编码 | `image-base64` | [图片Base64互转使用说明.md](docs/图片Base64互转使用说明.md) |
| **转换与编码** | 二维码工具 | `qrcode` | [二维码工具使用说明.md](docs/二维码工具使用说明.md) |
| **安全与校验** | Hash 计算器 | `hash-calc` | [Hash计算器使用说明.md](docs/Hash计算器使用说明.md) |
| **安全与校验** | 授权签发工具 | `license-issuer` | [授权签发工具使用说明.md](docs/授权签发工具使用说明.md) |
| **文本与文件** | 随手记 / 笔记本 | `quick-notepad` | [随手记笔记本使用说明.md](docs/随手记笔记本使用说明.md) |
| **文本与文件** | 代码与文件编辑器 | `code-editor` | [代码编辑器使用说明.md](docs/代码编辑器使用说明.md) |
| **文本与文件** | 大文件日志查看器 | `log-viewer` | [大文件日志查看器使用说明.md](docs/大文件日志查看器使用说明.md) |
| **文本与文件** | 文本对比 | `text-diff` | [文本对比使用说明.md](docs/文本对比使用说明.md) |
| **文本与文件** | 压缩与解压 | `archiver` | [压缩与解压使用说明.md](docs/压缩与解压使用说明.md) |
| **网络工具** | 静态文件服务器 | `static-server` | [本地静态服务使用说明.md](docs/本地静态服务使用说明.md) |
| **网络工具** | 内嵌网页浏览器 | `web-browser` | [内嵌网页浏览器使用说明.md](docs/内嵌网页浏览器使用说明.md) |
| **网络工具** | 网络 / IP | `net-ip` | [网络IP计算使用说明.md](docs/网络IP计算使用说明.md) |
| **网络工具** | 局域网 IP 扫描 | `lan-ip-scan` | [局域网设备扫描使用说明.md](docs/局域网设备扫描使用说明.md) |
| **网络工具** | 网络抓包工具 | `socket-sniffer` | [Socket抓包分析使用说明.md](docs/Socket抓包分析使用说明.md) |
| **网络工具** | Ping 与路由追踪 | `ping-trace` | [Ping与路由追踪使用说明.md](docs/Ping与路由追踪使用说明.md) |
| **网络工具** | 端口占用排查 | `port-inspector` | [端口占用排查使用说明.md](docs/端口占用排查使用说明.md) |
| **通信调试** | 串口调试工具 | `serial-debugger` | [串口调试工具使用说明.md](docs/串口调试工具使用说明.md) |
| **通信调试** | TCP 调试工具 | `tcp-debugger` | [TCP调试工具使用说明.md](docs/TCP调试工具使用说明.md) |
| **通信调试** | WebSocket 调试 | `websocket-debugger` | [WebSocket调试工具使用说明.md](docs/WebSocket调试工具使用说明.md) |
| **通信调试** | HTTP 调试 | `http-client` | [HTTP接口调试使用说明.md](docs/HTTP接口调试使用说明.md) |
| **通信调试** | MQTT 客户端 | `mqtt-client` | [MQTT调试工具使用说明.md](docs/MQTT调试工具使用说明.md) |
| **通信调试** | MQTT 服务端 | `mqtt-server` | [MQTT服务端使用说明.md](docs/MQTT服务端使用说明.md) |
| **协议解析** | HJ212 报文工具 | `hj212` | [HJ212报文工具使用说明.md](docs/HJ212报文工具使用说明.md) |
| **协议解析** | Modbus 报文助手 | `modbus-debugger` | [Modbus报文工具使用说明.md](docs/Modbus报文工具使用说明.md) |
| **协议解析** | 欧孚 W200P 腕表协议 | `w200p-watch` | [欧孚W200P手表调试使用说明.md](docs/欧孚W200P手表调试使用说明.md) |
| **服务与数据** | SSH 终端与 SFTP | `ssh-client` | [SSH终端与SFTP工具使用说明.md](docs/SSH终端与SFTP工具使用说明.md) |
| **服务与数据** | Redis 调试工具 | `redis-client` | [Redis调试工具使用说明.md](docs/Redis调试工具使用说明.md) |
| **服务与数据** | 数据库管理工具 | `database-client` | [数据库客户端使用说明.md](docs/数据库客户端使用说明.md) |
| **系统与桌面** | 系统信息 | `sys-info` | [系统信息使用说明.md](docs/系统信息使用说明.md) |
| **系统与桌面** | 屏幕截图 | `screenshot` | [截图工具使用说明.md](docs/截图工具使用说明.md) |
| **系统与桌面** | 宠物小窝 | `pet-care` | [宠物小窝使用说明.md](docs/宠物小窝使用说明.md) |

> 各工具的名称 / ID / 分类以 Go 侧 `tools.Info` 为唯一真相；新增或调整工具时请同步本表。


## 回归检查与本地数据

在 frontend 目录运行 npm run check，可执行桌宠、保存与备份可靠性、数据库组合函数测试和生产构建。后端在项目根目录运行 go test ./...；Windows 桌面构建运行 wails build。CI 使用 Windows 校验这些入口。

笔记迁移至当前用户的 Toolbox/quicknotepad 目录；旧目录保留，最近三次笔记快照保存在同级 .notepad-recovery-* 目录。笔记保存遇到其他窗口或外部程序的修改会停止覆盖，请先导出当前内容再重新加载。单次笔记库快照最多 32 MiB、10000 个节点；单个文件导入最多 8 MiB。

SSH、数据库和 Redis 连接配置使用 Windows DPAPI 保护；前端存储引用，旧明文配置在保护文件成功写入后迁移。跨 Windows 账户或电脑迁移请使用设置中的加密备份，并勾选包含连接凭据。默认导出不包含连接密码和 SSH 私钥；HTTP 项目与历史可能含令牌，导出时请使用加密。

备份可选笔记正文与目录、宠物成长和记忆；不包含回收站、恢复历史、AI 配置、授权及 SSH 主机信任记录。恢复前保存一个系统保护的恢复点，出错时回滚；宠物数据整体替换，笔记合并放入独立导入目录。
