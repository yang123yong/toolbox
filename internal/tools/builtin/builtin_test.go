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
	if len(list) != 12 {
		t.Fatalf("内置工具数量异常：实际 %d，期望 12", len(list))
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

	netipInfo, ok := byID["net-ip"]
	if !ok {
		t.Fatal("未找到 net-ip 工具")
	}
	if got := tools.CategoryOf(netipInfo.Category).Key; got != tools.CatNetwork {
		t.Fatalf("net-ip 分类应为 %q，实际 %q", tools.CatNetwork, got)
	}

	lanipInfo, ok := byID["lan-ip-scan"]
	if !ok {
		t.Fatal("未找到 lan-ip-scan 工具")
	}
	if got := tools.CategoryOf(lanipInfo.Category).Key; got != tools.CatNetwork {
		t.Fatalf("lan-ip-scan 分类应为 %q，实际 %q", tools.CatNetwork, got)
	}

	sysInfo, ok := byID["sys-info"]
	if !ok {
		t.Fatal("未找到 sys-info 工具")
	}
	if got := tools.CategoryOf(sysInfo.Category).Key; got != tools.CatSystem {
		t.Fatalf("sys-info 分类应为 %q，实际 %q", tools.CatSystem, got)
	}

	tsConv, ok := byID["timestamp-conv"]
	if !ok {
		t.Fatal("未找到 timestamp-conv 工具")
	}
	if got := tools.CategoryOf(tsConv.Category).Key; got != tools.CatDatetime {
		t.Fatalf("timestamp-conv 分类应为 %q，实际 %q", tools.CatDatetime, got)
	}

	cryptoHash, ok := byID["crypto-hash"]
	if !ok {
		t.Fatal("未找到 crypto-hash 工具")
	}
	if got := tools.CategoryOf(cryptoHash.Category).Key; got != tools.CatCrypto {
		t.Fatalf("crypto-hash 分类应为 %q，实际 %q", tools.CatCrypto, got)
	}

	imgB64, ok := byID["image-base64"]
	if !ok {
		t.Fatal("未找到 image-base64 工具")
	}
	if got := tools.CategoryOf(imgB64.Category).Key; got != tools.CatImage {
		t.Fatalf("image-base64 分类应为 %q，实际 %q", tools.CatImage, got)
	}

	watchPkt, ok := byID["w200p-watch"]
	if !ok {
		t.Fatal("未找到 w200p-watch 工具")
	}
	if got := tools.CategoryOf(watchPkt.Category).Key; got != tools.CatProtocol {
		t.Fatalf("w200p-watch 分类应为 %q，实际 %q", tools.CatProtocol, got)
	}

	regexInfo, ok := byID["regex-tester"]
	if !ok {
		t.Fatal("未找到 regex-tester 工具")
	}
	if got := tools.CategoryOf(regexInfo.Category).Key; got != tools.CatDev {
		t.Fatalf("regex-tester 分类应为 %q，实际 %q", tools.CatDev, got)
	}

	urlInfo, ok := byID["url-encoder"]
	if !ok {
		t.Fatal("未找到 url-encoder 工具")
	}
	if got := tools.CategoryOf(urlInfo.Category).Key; got != tools.CatEncoding {
		t.Fatalf("url-encoder 分类应为 %q，实际 %q", tools.CatEncoding, got)
	}
}
