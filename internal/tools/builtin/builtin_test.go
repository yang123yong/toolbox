package builtin

import (
	"testing"

	"toolbox/internal/tools"
)

// TestRegisterAllMetadata 验证三个内置工具的元数据归属与排序：
// 注册不 panic 即代表全部元数据通过注册期校验（分类合法、Runtime 合法、关键词非空）。
func TestRegisterAllMetadata(t *testing.T) {
	r := tools.NewRegistry()
	RegisterAll(r)

	list := r.List()
	if len(list) != 3 {
		t.Fatalf("内置工具数量异常：实际 %d，期望 3", len(list))
	}

	byID := make(map[string]tools.Info, len(list))
	for _, info := range list {
		byID[info.ID] = info
	}

	hj, ok := byID["hj212"]
	if !ok {
		t.Fatal("未找到 hj212 工具")
	}
	if got := tools.CategoryOf(hj.Category).Key; got != tools.CatProtocol {
		t.Fatalf("hj212 分类应为 %q，实际 %q", tools.CatProtocol, got)
	}
	if hj.Runtime != tools.RuntimeBackend {
		t.Fatalf("hj212 Runtime 应为 %q，实际 %q", tools.RuntimeBackend, hj.Runtime)
	}
	if len(hj.Keywords) == 0 {
		t.Fatal("hj212 应当填写 Keywords 以支撑搜索")
	}
	if hj.Stage != tools.StageStable || hj.Version == "" {
		t.Fatalf("hj212 元数据不完整: %+v", hj)
	}

	js, ok := byID["json-formatter"]
	if !ok {
		t.Fatal("未找到 json-formatter 工具")
	}
	if got := tools.CategoryOf(js.Category).Key; got != tools.CatFormat {
		t.Fatalf("json-formatter 分类应为 %q，实际 %q", tools.CatFormat, got)
	}
	if len(js.Keywords) == 0 {
		t.Fatal("json-formatter 应当填写 Keywords 以支撑搜索")
	}

	// 代码格式化（分类 Order 20）→ 网络工具（80）→ 协议调试（200），
	// 且三个工具在各自分类内均为 Order=10 的首位
	netipInfo, ok := byID["net-ip"]
	if !ok {
		t.Fatal("未找到 net-ip 工具")
	}
	if got := tools.CategoryOf(netipInfo.Category).Key; got != tools.CatNetwork {
		t.Fatalf("net-ip 分类应为 %q，实际 %q", tools.CatNetwork, got)
	}
	if netipInfo.Runtime != tools.RuntimeBackend {
		t.Fatalf("net-ip Runtime 应为 %q，实际 %q", tools.RuntimeBackend, netipInfo.Runtime)
	}
	if len(netipInfo.Keywords) == 0 {
		t.Fatal("net-ip 应当填写 Keywords 以支撑搜索")
	}
	if netipInfo.Stage != tools.StageStable || netipInfo.Version == "" {
		t.Fatalf("net-ip 元数据不完整: %+v", netipInfo)
	}
	if netipInfo.DocPath != "" {
		t.Fatalf("net-ip 不附带使用说明文档，实际 DocPath = %q", netipInfo.DocPath)
	}
	if netipInfo.Icon == "" {
		t.Fatal("net-ip 应当指定 Icon")
	}
	if netipInfo.Description == "" {
		t.Fatal("net-ip 应当填写 Description")
	}

	if list[0].ID != "json-formatter" || list[1].ID != "net-ip" || list[2].ID != "hj212" {
		t.Fatalf("内置工具排序异常: %s, %s, %s", list[0].ID, list[1].ID, list[2].ID)
	}
}
