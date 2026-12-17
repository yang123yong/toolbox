package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// fakeTool 是最小的 Tool 实现，仅用于注册期校验与排序测试。
type fakeTool struct {
	info Info
}

func (f fakeTool) Info() Info { return f.info }

func (f fakeTool) Run(context.Context, string) (any, error) { return "ok", nil }

// validInfo 返回一份可通过全部校验的元信息，各用例只覆盖自己关心的字段。
func validInfo(id string) Info {
	return Info{
		ID:          id,
		Name:        "测试工具",
		Description: "仅用于单元测试",
		Category:    CatFormat,
		Tags:        []string{"test"},
		Runtime:     RuntimeBackend,
	}
}

// expectPanic 断言 fn 会 panic 且 panic 信息包含 want。
func expectPanic(t *testing.T, name, want string, fn func()) {
	t.Helper()

	defer func() {
		got := recover()
		if got == nil {
			t.Fatalf("%s: 期望 panic，实际正常返回", name)
		}
		if msg := fmt.Sprint(got); !strings.Contains(msg, want) {
			t.Fatalf("%s: panic 信息 %q 未包含 %q", name, msg, want)
		}
	}()

	fn()
}

func TestRegisterNilTool(t *testing.T) {
	r := NewRegistry()
	expectPanic(t, "nil 工具", "不能为 nil", func() { r.Register(nil) })
}

func TestRegisterEmptyID(t *testing.T) {
	r := NewRegistry()
	info := validInfo("")
	expectPanic(t, "空 ID", "ID 不能为空", func() { r.Register(fakeTool{info}) })
}

func TestRegisterDuplicateID(t *testing.T) {
	r := NewRegistry()
	r.Register(fakeTool{validInfo("dup-tool")})

	expectPanic(t, "重复 ID", "重复注册", func() { r.Register(fakeTool{validInfo("dup-tool")}) })
}

func TestRegisterInvalidIDFormat(t *testing.T) {
	cases := map[string]string{
		"大写与下划线": "JSON_Formatter",
		"尾部连字符":  "json-",
		"连续连字符":  "json--formatter",
		"含空格":    "json formatter",
	}

	for name, id := range cases {
		r := NewRegistry()
		info := validInfo(id)
		expectPanic(t, name, "kebab-case", func() { r.Register(fakeTool{info}) })
	}
}

func TestRegisterUnregisteredCategory(t *testing.T) {
	r := NewRegistry()
	info := validInfo("some-tool")
	info.Category = "协议工具" // 自由字符串，未在 CategoryMeta 注册

	expectPanic(t, "未注册分类", "未注册", func() { r.Register(fakeTool{info}) })
}

func TestRegisterEmptyCategoryFallsBackToMisc(t *testing.T) {
	r := NewRegistry()
	info := validInfo("no-category-tool")
	info.Category = "" // 允许为空，前端按 CategoryOf 回落到 misc

	r.Register(fakeTool{info})

	if got := CategoryOf(r.List()[0].Category).Key; got != CatMisc {
		t.Fatalf("空分类应回落 %q，实际 %q", CatMisc, got)
	}
}

func TestRegisterInvalidRuntime(t *testing.T) {
	r := NewRegistry()
	info := validInfo("bad-runtime-tool")
	info.Runtime = "server" // 非法取值

	expectPanic(t, "Runtime 非法", "Runtime", func() { r.Register(fakeTool{info}) })
}

func TestRegisterEmptyKeywordsAndTags(t *testing.T) {
	r := NewRegistry()
	info := validInfo("silent-tool")
	info.Tags = nil
	info.Keywords = nil

	expectPanic(t, "关键词与标签全空", "搜索可见性底线", func() { r.Register(fakeTool{info}) })
}

func TestRegisterKeywordsOnlyIsAllowed(t *testing.T) {
	r := NewRegistry()
	info := validInfo("keyword-only-tool")
	info.Tags = nil
	info.Keywords = []string{"kw"}

	r.Register(fakeTool{info})

	if _, ok := r.Get("keyword-only-tool"); !ok {
		t.Fatal("仅填 Keywords 的工具应当可以注册")
	}
}

// TestListSortOrder 覆盖跨分类排序与类内 Order 排序：
// 分类顺序由 CategoryMeta.Order 决定（format 20 < protocol 200 < misc 900），
// 类内先按 Info.Order，再按 ID 升序。
func TestListSortOrder(t *testing.T) {
	r := NewRegistry()

	mk := func(id, category string, order int) {
		info := validInfo(id)
		info.Category = category
		info.Order = order
		r.Register(fakeTool{info})
	}

	mk("proto-first", CatProtocol, 5)
	mk("format-second", CatFormat, 20)
	mk("format-first", CatFormat, 10)
	mk("misc-last", "", 0) // 空分类 -> misc，分类 Order 最大，排在最后

	got := make([]string, 0, 4)
	for _, info := range r.List() {
		got = append(got, info.ID)
	}

	want := []string{"format-first", "format-second", "proto-first", "misc-last"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("排序结果不符合预期\n实际: %v\n期望: %v", got, want)
	}
}

func TestListCategoriesOrderAndCopy(t *testing.T) {
	r := NewRegistry()
	got := r.ListCategories()

	if len(got) != len(Categories) {
		t.Fatalf("分类数量不一致：实际 %d，期望 %d", len(got), len(Categories))
	}
	for i, item := range got {
		if item.Key != Categories[i].Key {
			t.Fatalf("第 %d 个分类 key 不一致：实际 %q，期望 %q", i, item.Key, Categories[i].Key)
		}
	}

	// 返回的是副本，外部修改不得污染全局注册表
	got[0].Name = "被篡改"
	if Categories[0].Name == "被篡改" {
		t.Fatal("ListCategories 应当返回副本，全局注册表被污染")
	}
}

func TestCategoryOfUnknownKey(t *testing.T) {
	if got := CategoryOf("not-exist"); got.Key != CatMisc {
		t.Fatalf("未知 key 应回落 %q，实际 %q", CatMisc, got.Key)
	}
	if got := CategoryOf(""); got.Key != CatMisc {
		t.Fatalf("空 key 应回落 %q，实际 %q", CatMisc, got.Key)
	}
	if got := CategoryOf(CatProtocol); got.Name != "协议调试" || !got.IsDesktop {
		t.Fatalf("已注册分类解析异常: %+v", got)
	}
}

// panicTool 用于验证 Registry.Run 对工具内部 panic 的恢复能力。
type panicTool struct {
	info Info
}

func (p panicTool) Info() Info { return p.info }

func (p panicTool) Run(context.Context, string) (any, error) {
	panic("模拟解析越界")
}

func TestRegistryRunRecoversPanic(t *testing.T) {
	r := NewRegistry()
	r.Register(panicTool{validInfo("panic-tool")})
	r.Register(fakeTool{validInfo("healthy-tool")})

	got, err := r.Run(context.Background(), "panic-tool", "{}")
	if err == nil {
		t.Fatal("工具 panic 后应返回错误，而不是继续正常返回")
	}
	if got != nil {
		t.Fatalf("panic 恢复后返回值应为 nil，实际 %v", got)
	}
	if !strings.Contains(err.Error(), "panic-tool") || !strings.Contains(err.Error(), "模拟解析越界") {
		t.Fatalf("错误信息应包含工具 ID 与 panic 内容，实际: %v", err)
	}

	// 恢复后注册中心仍应可用，不影响其它工具
	if out, err := r.Run(context.Background(), "healthy-tool", "{}"); err != nil || out != "ok" {
		t.Fatalf("panic 恢复后其它工具应正常执行: out=%v err=%v", out, err)
	}
}

func TestRegistryGetAndRun(t *testing.T) {
	r := NewRegistry()
	r.Register(fakeTool{validInfo("run-tool")})

	if _, ok := r.Get("run-tool"); !ok {
		t.Fatal("已注册工具应当可以通过 ID 命中")
	}
	if _, ok := r.Get("missing-tool"); ok {
		t.Fatal("未注册工具不应命中")
	}

	got, err := r.Run(context.Background(), "run-tool", "{}")
	if err != nil {
		t.Fatalf("Run 返回错误: %v", err)
	}
	if got != "ok" {
		t.Fatalf("Run 返回值异常: %v", got)
	}

	if _, err := r.Run(context.Background(), "missing-tool", "{}"); err == nil {
		t.Fatal("未注册工具应当返回错误")
	}
}
