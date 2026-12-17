package tools

import (
	"context"
	"fmt"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"sync"

	"toolbox/internal/applog"
)

// idPattern 规定工具 ID 必须为 kebab-case（小写字母 / 数字，用连字符分隔）。
var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// validRuntimes 是 Info.Runtime 的合法取值集合，空字符串表示"交由前端按决策树推断"。
var validRuntimes = map[string]bool{
	"":              true,
	RuntimeFrontend: true,
	RuntimeBackend:  true,
	RuntimeHybrid:   true,
}

// Registry 是工具模块注册中心，负责统一注册、查找、列举与调度。
// 内部使用读写锁，可被多个 goroutine（含 Wails 并发的多次前端调用）安全使用。
type Registry struct {
	mu    sync.RWMutex
	items map[string]Tool
}

// NewRegistry 创建一个空的注册中心。
func NewRegistry() *Registry {
	return &Registry{items: make(map[string]Tool)}
}

// Register 注册一个工具模块。
//
// 所有校验失败一律 panic：这类问题都属于开发期错误，宁可启动即崩，
// 也不要让"分类写错导致工具从导航中消失"这类问题静默发生。
// 校验项（详见 docs/工具箱设计方案.md 4.4）：
//  1. Info 非空、ID 非空且不重复（原有规则）；
//  2. ID 必须为 kebab-case；
//  3. Category 必须为空或已在 CategoryMeta 注册；
//  4. Keywords 与 Tags 合计不得为空（搜索可见性底线）；
//  5. Runtime 为空或取值 ∈ {frontend, backend, hybrid}。
func (r *Registry) Register(t Tool) {
	if t == nil {
		panic("tools: 注册的工具模块不能为 nil")
	}

	info := t.Info()
	validateInfo(info)

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[info.ID]; exists {
		panic(fmt.Sprintf("tools: 工具 ID 重复注册: %s", info.ID))
	}
	r.items[info.ID] = t
}

// Get 按 ID 查找工具模块。
func (r *Registry) Get(id string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.items[id]
	return t, ok
}

// List 返回全部工具模块的元信息。
// 排序键为（分类 Order -> 工具 Order -> 工具 ID），保证导航顺序与卡片顺序稳定，
// 且与分类注册表的声明顺序保持一致（新增工具只需填 Order，无需关心其它工具的排布）。
func (r *Registry) List() []Info {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Info, 0, len(r.items))
	for _, t := range r.items {
		out = append(out, t.Info())
	}

	sort.Slice(out, func(i, j int) bool {
		ci, cj := CategoryOf(out[i].Category).Order, CategoryOf(out[j].Category).Order
		if ci != cj {
			return ci < cj
		}
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})

	return out
}

// ListCategories 返回分类注册表，供前端渲染导航骨架（尚无工具的分类也显示为空态）。
// 返回副本，避免调用方意外修改全局注册表。
func (r *Registry) ListCategories() []CategoryMeta {
	out := make([]CategoryMeta, len(Categories))
	copy(out, Categories)
	return out
}

// validateInfo 对工具元信息做注册期校验，任一项不合法即 panic。
func validateInfo(info Info) {
	if info.ID == "" {
		panic("tools: 工具模块 ID 不能为空")
	}
	if !idPattern.MatchString(info.ID) {
		panic(fmt.Sprintf("tools: 工具 ID %q 不符合 kebab-case 规范（示例：json-formatter）", info.ID))
	}
	if info.Category != "" && !IsRegisteredCategory(info.Category) {
		panic(fmt.Sprintf("tools: 工具 %s 的分类 %q 未注册，合法分类 key：%s",
			info.ID, info.Category, strings.Join(CategoryKeys(), ", ")))
	}
	if len(info.Keywords) == 0 && len(info.Tags) == 0 {
		panic(fmt.Sprintf("tools: 工具 %s 的 Keywords 与 Tags 不能同时为空（搜索可见性底线）", info.ID))
	}
	if !validRuntimes[info.Runtime] {
		panic(fmt.Sprintf("tools: 工具 %s 的 Runtime %q 非法，合法取值：frontend | backend | hybrid",
			info.ID, info.Runtime))
	}
}

// Run 执行指定 ID 的工具模块。
// 工具内部若发生 panic（例如协议解析遇到畸形字节导致越界），会被捕获并转为错误返回，
// 避免单个工具的异常拖垮整个桌面进程；同时记录工具 ID 与调用栈便于排查。
func (r *Registry) Run(ctx context.Context, id, payload string) (result any, err error) {
	t, ok := r.Get(id)
	if !ok {
		return nil, fmt.Errorf("未找到工具模块: %s", id)
	}

	defer func() {
		if rec := recover(); rec != nil {
			applog.Error("工具执行 panic，已恢复",
				"tool", id,
				"panic", fmt.Sprint(rec),
				"stack", string(debug.Stack()),
			)
			result = nil
			err = fmt.Errorf("工具 %s 执行异常: %v", id, rec)
		}
	}()

	return t.Run(ctx, payload)
}

// CloseAll 依次优雅关闭所有实现了 Close() error 的工具模块，释放端口与网络连接。
func (r *Registry) CloseAll() {
	r.mu.RLock()
	list := make([]Tool, 0, len(r.items))
	for _, t := range r.items {
		list = append(list, t)
	}
	r.mu.RUnlock()

	for _, t := range list {
		if closer, ok := t.(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}
}
