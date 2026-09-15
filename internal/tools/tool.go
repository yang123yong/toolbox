// Package tools 定义「工具模块」的统一扩展规范。
//
// 一个工具模块 = 后端实现（实现 Tool 接口）+ 前端页面（Vue 组件），
// 二者通过相同的 Info.ID 关联。新增工具时无需改动框架代码：
//
//  1. 后端：在 internal/tools/ 下新建子包实现 Tool 接口，并在 builtin.RegisterAll 中注册；
//  2. 前端：在 frontend/src/tools/ 下新建页面组件，并在 frontend/src/tools/index.js 中登记 ID。
package tools

import "context"

// 执行位置取值（Info.Runtime），供前端决定"小输入前端跑、大输入下沉后端"的阈值切换策略。
const (
	RuntimeFrontend = "frontend" // 纯前端执行：无字节级计算，输入体量小
	RuntimeBackend  = "backend"  // 统一走后端：避免大输入阻塞 WebView
	RuntimeHybrid   = "hybrid"   // 混合：小输入前端执行，超过阈值回落后端
)

// 成熟度取值（Info.Stage）。
const (
	StageStable  = "stable"  // 稳定可用（默认）
	StageBeta    = "beta"    // 实验特性，界面显示"实验"角标
	StagePlanned = "planned" // 规划中：仅在路线图出现，不注册进注册中心
)

// Info 描述一个工具模块的元信息，前端据此渲染侧边栏导航、卡片网格、搜索结果与工具页标题。
//
// 设计约定（详见 docs/工具箱设计方案.md 第 4 章）：
//   - 现有字段 ID / Name / Description / Category / Tags 的语义与 JSON 名保持不变；
//   - 新增字段全部可选、零值有兜底：Category 为空 -> misc，Icon 为空 -> 取分类默认图标，
//     Order 为 0 -> 按 ID 升序，Runtime 为空 -> 由前端按决策树推断；
//   - 单一真相在后端：名称、分类、关键词、图标标识只在 Go 侧声明一次，
//     前端 frontend/src/tools/index.js 继续只做「ID -> 组件」映射。
type Info struct {
	// —— 现有字段 ——
	ID          string   `json:"id"`          // 工具唯一标识，kebab-case，前后端以此关联，例如 "json-formatter"
	Name        string   `json:"name"`        // 展示名称
	Description string   `json:"description"` // 一句话描述，作为卡片副标题
	Category    string   `json:"category"`    // 分类 key，必须是 CategoryMeta 已注册的 key（空 -> misc）
	Tags        []string `json:"tags"`        // 标签，用于筛选与搜索（权重低于 Keywords）

	// —— 新增字段（全部可选）——
	Keywords []string `json:"keywords"` // 搜索别名：英文名 / 缩写 / 俗称，例如 ["b64","base64url"]
	Icon     string   `json:"icon"`     // 图标标识：内置图标名，为空时取所属分类的默认图标
	Order    int      `json:"order"`    // 类内排序权重，越小越靠前，同值按 ID 升序
	Runtime  string   `json:"runtime"`  // 执行位置：frontend | backend | hybrid
	Stage    string   `json:"stage"`    // 成熟度：stable（默认）| beta | planned
	Version  string   `json:"version"`  // 工具级版本号，便于排查现场问题，例如 "1.0.0"
	DocPath  string   `json:"docPath"`  // 使用说明文档相对路径，为空则隐藏工具页「使用说明」按钮
	Degraded string   `json:"degraded"` // 降级说明：联网类工具离线时的提示文案，纯本地工具留空
}

// Tool 是所有工具模块必须实现的接口。
type Tool interface {
	// Info 返回工具元信息。
	Info() Info

	// Run 执行工具逻辑。
	// payload 为前端传入的参数（约定为 JSON 字符串），返回值会被序列化为 JSON 回传前端。
	Run(ctx context.Context, payload string) (any, error)
}
