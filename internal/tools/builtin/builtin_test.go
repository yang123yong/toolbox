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
	if len(list) != 34 {
		t.Fatalf("内置工具数量异常：实际 %d，期望 34", len(list))
	}

	byID := make(map[string]tools.Info, len(list))
	for _, info := range list {
		byID[info.ID] = info
	}

	wsTool, ok := byID["websocket-debugger"]
	if !ok {
		t.Fatal("未找到 websocket-debugger 工具")
	}
	if got := tools.CategoryOf(wsTool.Category).Key; got != tools.CatCommunication {
		t.Fatalf("websocket-debugger 分类应为 %q，实际 %q", tools.CatCommunication, got)
	}
	if wsTool.Runtime != tools.RuntimeBackend {
		t.Fatalf("websocket-debugger Runtime 应为 %q，实际 %q", tools.RuntimeBackend, wsTool.Runtime)
	}
	if len(wsTool.Keywords) == 0 {
		t.Fatal("websocket-debugger 应当填写 Keywords 以支撑搜索")
	}

	redisTool, ok := byID["redis-client"]
	if !ok {
		t.Fatal("未找到 redis-client 工具")
	}
	if got := tools.CategoryOf(redisTool.Category).Key; got != tools.CatDev {
		t.Fatalf("redis-client 分类应为 %q，实际 %q", tools.CatDev, got)
	}
	if redisTool.Runtime != tools.RuntimeBackend {
		t.Fatalf("redis-client Runtime 应为 %q，实际 %q", tools.RuntimeBackend, redisTool.Runtime)
	}

	licenseIssuer, ok := byID["license-issuer"]
	if !ok {
		t.Fatal("未找到 license-issuer 工具")
	}
	if got := tools.CategoryOf(licenseIssuer.Category).Key; got != tools.CatCrypto {
		t.Fatalf("license-issuer 分类应为 %q，实际 %q", tools.CatCrypto, got)
	}
	if licenseIssuer.Runtime != tools.RuntimeBackend {
		t.Fatalf("license-issuer Runtime 应为 %q，实际 %q", tools.RuntimeBackend, licenseIssuer.Runtime)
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
	if got := tools.CategoryOf(js.Category).Key; got != tools.CatConvert {
		t.Fatalf("json-formatter 分类应为 %q，实际 %q", tools.CatConvert, got)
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
	if got := tools.CategoryOf(tsConv.Category).Key; got != tools.CatConvert {
		t.Fatalf("timestamp-conv 分类应为 %q，实际 %q", tools.CatConvert, got)
	}

	imgB64, ok := byID["image-base64"]
	if !ok {
		t.Fatal("未找到 image-base64 工具")
	}
	if got := tools.CategoryOf(imgB64.Category).Key; got != tools.CatConvert {
		t.Fatalf("image-base64 分类应为 %q，实际 %q", tools.CatConvert, got)
	}

	watchPkt, ok := byID["w200p-watch"]
	if !ok {
		t.Fatal("未找到 w200p-watch 工具")
	}
	if got := tools.CategoryOf(watchPkt.Category).Key; got != tools.CatProtocol {
		t.Fatalf("w200p-watch 分类应为 %q，实际 %q", tools.CatProtocol, got)
	}

	tcpInfo, ok := byID["tcp-debugger"]
	if !ok {
		t.Fatal("未找到 tcp-debugger 工具")
	}
	if got := tools.CategoryOf(tcpInfo.Category).Key; got != tools.CatCommunication {
		t.Fatalf("tcp-debugger 分类应为 %q，实际 %q", tools.CatCommunication, got)
	}

	serialInfo, ok := byID["serial-debugger"]
	if !ok {
		t.Fatal("未找到 serial-debugger 工具")
	}
	if got := tools.CategoryOf(serialInfo.Category).Key; got != tools.CatCommunication {
		t.Fatalf("serial-debugger 分类应为 %q，实际 %q", tools.CatCommunication, got)
	}

	webInfo, ok := byID["web-browser"]
	if !ok {
		t.Fatal("未找到 web-browser 工具")
	}
	if got := tools.CategoryOf(webInfo.Category).Key; got != tools.CatNetwork {
		t.Fatalf("web-browser 分类应为 %q，实际 %q", tools.CatNetwork, got)
	}

	hexInfo, ok := byID["hex-convert"]
	if !ok {
		t.Fatal("未找到 hex-convert 工具")
	}
	if got := tools.CategoryOf(hexInfo.Category).Key; got != tools.CatConvert {
		t.Fatalf("hex-convert 分类应为 %q，实际 %q", tools.CatConvert, got)
	}

	hashInfo, ok := byID["hash-calc"]
	if !ok {
		t.Fatal("未找到 hash-calc 工具")
	}
	if got := tools.CategoryOf(hashInfo.Category).Key; got != tools.CatCrypto {
		t.Fatalf("hash-calc 分类应为 %q，实际 %q", tools.CatCrypto, got)
	}

	diffInfo, ok := byID["text-diff"]
	if !ok {
		t.Fatal("未找到 text-diff 工具")
	}
	if got := tools.CategoryOf(diffInfo.Category).Key; got != tools.CatText {
		t.Fatalf("text-diff 分类应为 %q，实际 %q", tools.CatText, got)
	}

	portInfo, ok := byID["port-inspector"]
	if !ok {
		t.Fatal("未找到 port-inspector 工具")
	}
	if got := tools.CategoryOf(portInfo.Category).Key; got != tools.CatNetwork {
		t.Fatalf("port-inspector 分类应为 %q，实际 %q", tools.CatNetwork, got)
	}

	modbusInfo, ok := byID["modbus-debugger"]
	if !ok {
		t.Fatal("未找到 modbus-debugger 工具")
	}
	if got := tools.CategoryOf(modbusInfo.Category).Key; got != tools.CatProtocol {
		t.Fatalf("modbus-debugger 分类应为 %q，实际 %q", tools.CatProtocol, got)
	}

	pingInfo, ok := byID["ping-trace"]
	if !ok {
		t.Fatal("未找到 ping-trace 工具")
	}
	if got := tools.CategoryOf(pingInfo.Category).Key; got != tools.CatNetwork {
		t.Fatalf("ping-trace 分类应为 %q，实际 %q", tools.CatNetwork, got)
	}

	mqttInfo, ok := byID["mqtt-client"]
	if !ok {
		t.Fatal("未找到 mqtt-client 工具")
	}
	if got := tools.CategoryOf(mqttInfo.Category).Key; got != tools.CatCommunication {
		t.Fatalf("mqtt-client 分类应为 %q，实际 %q", tools.CatCommunication, got)
	}

	mqttServerInfo, ok := byID["mqtt-server"]
	if !ok {
		t.Fatal("未找到 mqtt-server 工具")
	}
	if got := tools.CategoryOf(mqttServerInfo.Category).Key; got != tools.CatCommunication {
		t.Fatalf("mqtt-server 分类应为 %q，实际 %q", tools.CatCommunication, got)
	}

	httpInfo, ok := byID["http-client"]
	if !ok {
		t.Fatal("未找到 http-client 工具")
	}
	if got := tools.CategoryOf(httpInfo.Category).Key; got != tools.CatCommunication {
		t.Fatalf("http-client 分类应为 %q，实际 %q", tools.CatCommunication, got)
	}

	sshInfo, ok := byID["ssh-client"]
	if !ok {
		t.Fatal("未找到 ssh-client 工具")
	}
	if got := tools.CategoryOf(sshInfo.Category).Key; got != tools.CatDev {
		t.Fatalf("ssh-client 分类应为 %q，实际 %q", tools.CatDev, got)
	}

	codeEditorInfo, ok := byID["code-editor"]
	if !ok {
		t.Fatal("未找到 code-editor 工具")
	}
	if got := tools.CategoryOf(codeEditorInfo.Category).Key; got != tools.CatText {
		t.Fatalf("code-editor 分类应为 %q，实际 %q", tools.CatText, got)
	}

	archiverInfo, ok := byID["archiver"]
	if !ok {
		t.Fatal("未找到 archiver 工具")
	}
	if got := tools.CategoryOf(archiverInfo.Category).Key; got != tools.CatText {
		t.Fatalf("archiver 分类应为 %q，实际 %q", tools.CatText, got)
	}

	shotInfo, ok := byID["screenshot"]
	if !ok {
		t.Fatal("未找到 screenshot 工具")
	}
	if got := tools.CategoryOf(shotInfo.Category).Key; got != tools.CatSystem {
		t.Fatalf("screenshot 分类应为 %q，实际 %q", tools.CatSystem, got)
	}

	qrInfo, ok := byID["qrcode"]
	if !ok {
		t.Fatal("未找到 qrcode 工具")
	}
	if got := tools.CategoryOf(qrInfo.Category).Key; got != tools.CatConvert {
		t.Fatalf("qrcode 分类应为 %q，实际 %q", tools.CatConvert, got)
	}
	if qrInfo.Runtime != tools.RuntimeFrontend {
		t.Fatalf("qrcode Runtime 应为 %q，实际 %q", tools.RuntimeFrontend, qrInfo.Runtime)
	}
	if len(qrInfo.Keywords) == 0 || qrInfo.DocPath == "" {
		t.Fatalf("qrcode 元数据不完整: %+v", qrInfo)
	}

	logViewerInfo, ok := byID["log-viewer"]
	if !ok {
		t.Fatal("未找到 log-viewer 工具")
	}
	if got := tools.CategoryOf(logViewerInfo.Category).Key; got != tools.CatText {
		t.Fatalf("log-viewer 分类应为 %q，实际 %q", tools.CatText, got)
	}
	if logViewerInfo.Runtime != tools.RuntimeBackend {
		t.Fatalf("log-viewer Runtime 应为 %q，实际 %q", tools.RuntimeBackend, logViewerInfo.Runtime)
	}
	if len(logViewerInfo.Keywords) == 0 || logViewerInfo.DocPath == "" {
		t.Fatalf("log-viewer 元数据不完整: %+v", logViewerInfo)
	}
}

// TestCategoryDistribution 约束分类规模：8 个业务分类每类保持 2-7 个工具，且不存在未分类工具，
// 防止后续新增工具时随意堆放导致导航失衡。
func TestCategoryDistribution(t *testing.T) {
	r := tools.NewRegistry()
	RegisterAll(r)

	counts := make(map[string]int)
	for _, info := range r.List() {
		counts[tools.CategoryOf(info.Category).Key]++
	}

	for _, cat := range tools.Categories {
		if cat.Key == tools.CatMisc {
			continue
		}
		if n := counts[cat.Key]; n < 2 || n > 7 {
			t.Errorf("分类 %s（%s）工具数量为 %d，应保持在 2-7 个", cat.Key, cat.Name, n)
		}
	}
	if n := counts[tools.CatMisc]; n > 0 {
		t.Errorf("存在 %d 个未归类工具，请为它们指定明确分类", n)
	}
}
