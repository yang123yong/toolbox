package socketsniffer

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestDecodeAndTree(t *testing.T) {
	// 构造测试 HTTP GET 报文
	httpData := []byte("GET /hello HTTP/1.1\r\nHost: localhost\r\n\r\n")
	raw := buildMockIPv4Packet("192.168.1.10", "192.168.1.20", 6, 54321, 80, 100, 200, 0x18, httpData)

	pkt, err := DecodeIPv4Packet(1, time.Now(), raw, "192.168.1.10", "AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatalf("DecodeIPv4Packet 失败: %v", err)
	}

	if pkt.ProtoType != "TCP" {
		t.Errorf("期望 TCP, 实际: %s", pkt.ProtoType)
	}
	if pkt.SrcPort != 54321 || pkt.DstPort != 80 {
		t.Errorf("端口解析错误: %d -> %d", pkt.SrcPort, pkt.DstPort)
	}
	if pkt.Seq != 100 || pkt.Ack != 200 {
		t.Errorf("SEQ/ACK 解析错误: %d / %d", pkt.Seq, pkt.Ack)
	}
	if len(pkt.Tree) < 4 {
		t.Errorf("协议树节点不足, 得到 %d 个", len(pkt.Tree))
	}
	if pkt.PayloadLen != len(httpData) {
		t.Errorf("有效负载长度错误: 期望 %d, 实际 %d", len(httpData), pkt.PayloadLen)
	}
}

func TestPortFilter(t *testing.T) {
	raw := buildMockIPv4Packet("10.0.0.1", "10.0.0.2", 6, 12345, 8080, 1, 1, 0x10, []byte("test"))
	pkt, _ := DecodeIPv4Packet(1, time.Now(), raw, "10.0.0.1", "")

	// 1. 包含模式 - 单端口匹配
	cfg := &FilterConfig{
		PortFilter: PortFilterConfig{
			Enabled: true,
			Mode:    FilterModeInclude,
			Rules: []PortRule{
				{Start: 8080, End: 8080, IsRange: false},
			},
		},
	}
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("端口 8080 应该被包含匹配")
	}

	// 2. 包含模式 - 未匹配端口
	cfg.PortFilter.Rules = []PortRule{
		{Start: 443, End: 443, IsRange: false},
	}
	if MatchFilter(cfg, pkt, raw) {
		t.Errorf("端口 443 不应该被匹配")
	}

	// 3. 范围端口匹配 8000-8090
	cfg.PortFilter.Rules = []PortRule{
		{Start: 8000, End: 8090, IsRange: true},
	}
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("端口范围 8000-8090 应该匹配 8080")
	}

	// 4. 除外模式 (Exclude)
	cfg.PortFilter.Mode = FilterModeExclude
	if MatchFilter(cfg, pkt, raw) {
		t.Errorf("除外模式下命中 8080 应该被过滤掉")
	}
}

func TestDataBlockFilter(t *testing.T) {
	payload := []byte("User-Agent: IPTool-Test\r\nData: 12345")
	raw := buildMockIPv4Packet("10.0.0.1", "10.0.0.2", 6, 12345, 80, 1, 1, 0x10, payload)
	pkt, _ := DecodeIPv4Packet(1, time.Now(), raw, "10.0.0.1", "")

	// 1. ASCII 包含模式 (任意位置)
	cfg := &FilterConfig{
		DataBlockFilter: DataBlockFilterConfig{
			Enabled: true,
			Mode:    FilterModeInclude,
			Rules: []DataBlockRule{
				{Format: DataBlockASCII, Pattern: "iptool-test", Position: PositionAnywhere, CaseSensitive: false},
			},
		},
	}
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("大小写不敏感匹配应该命中 iptool-test")
	}

	// 2. ASCII 区分大小写不匹配
	cfg.DataBlockFilter.Rules[0].CaseSensitive = true
	if MatchFilter(cfg, pkt, raw) {
		t.Errorf("区分大小写时不应该命中小写 iptool-test")
	}

	// 3. HEX 匹配 (匹配 "User" 的 HEX 55 73 65 72)
	cfg.DataBlockFilter.Rules = []DataBlockRule{
		{Format: DataBlockHex, Pattern: "55 73 65 72", Position: PositionOffset, Offset: 0},
	}
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("HEX 匹配 55 73 65 72 偏移 0 应该命中")
	}

	// 4. HEX 排除模式
	cfg.DataBlockFilter.Mode = FilterModeExclude
	if MatchFilter(cfg, pkt, raw) {
		t.Errorf("除外模式下命中 HEX 应该被丢弃")
	}
}

func TestIPTool3SlotDataBlock(t *testing.T) {
	// 构造包含 "sclw" 头的业务报文
	payload := []byte("sclw\x01\x02\x03\x04hello world")
	raw := buildMockIPv4Packet("192.168.1.100", "192.168.1.200", 6, 9999, 8888, 1, 1, 0x18, payload)
	pkt, _ := DecodeIPv4Packet(1, time.Now(), raw, "192.168.1.100", "")

	// 1. 单槽位测试：特定位置 0x0000 匹配 "73 63 6c 77" (sclw)
	cfg := &FilterConfig{
		DataBlockFilter: DataBlockFilterConfig{
			Enabled:   true,
			MatchMode: "specific",
			Items: []DataBlockItem{
				{OffsetHex: "0x0000", Offset: 0, HexData: "73 63 6c 77", TextData: "sclw", Length: 4},
				{OffsetHex: "0x0000", Offset: 0, HexData: "", TextData: "", Length: 0},
				{OffsetHex: "0x0000", Offset: 0, HexData: "", TextData: "", Length: 0},
			},
			Op1: "or",
			Op2: "or",
		},
	}
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("槽位 0 匹配 sclw (0x0000) 应该成功")
	}

	// 2. 任意位置匹配 "hello"
	cfg.DataBlockFilter.MatchMode = "anywhere"
	cfg.DataBlockFilter.Items[0] = DataBlockItem{TextData: "hello", Length: 5}
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("任意位置匹配 hello 应该成功")
	}

	// 3. 优先级测试：“并且”高于“或者”
	// 规则：Slot0 (不匹配 "bad") 或者 Slot1 (匹配 "sclw") 并且 Slot2 (匹配 "hello")
	// 预期：(Slot1 && Slot2) = true，整个表达式 Slot0 || (Slot1 && Slot2) 应该为 true
	cfg.DataBlockFilter.MatchMode = "anywhere"
	cfg.DataBlockFilter.Items = []DataBlockItem{
		{TextData: "bad-no-match", Length: 12}, // false
		{TextData: "sclw", Length: 4},          // true
		{TextData: "hello", Length: 5},         // true
	}
	cfg.DataBlockFilter.Op1 = "or"
	cfg.DataBlockFilter.Op2 = "and"
	if !MatchFilter(cfg, pkt, raw) {
		t.Errorf("false OR (true AND true) 应该为 true")
	}

	// 4. 若 Slot2 为 false:
	// false OR (true AND false) -> false
	cfg.DataBlockFilter.Items[2] = DataBlockItem{TextData: "xyz-not-found", Length: 13}
	if MatchFilter(cfg, pkt, raw) {
		t.Errorf("false OR (true AND false) 应该为 false")
	}
}

func TestToolActions(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 获取网卡列表
	res, err := tool.Run(ctx, `{"action":"list-interfaces"}`)
	if err != nil {
		t.Fatalf("list-interfaces 错误: %v", err)
	}
	ifaces, ok := res.([]InterfaceInfo)
	if !ok {
		t.Fatalf("返回类型不符合预期")
	}
	t.Logf("扫描到 %d 个网卡接口", len(ifaces))

	// 2. 注入示例数据包
	_, err = tool.Run(ctx, `{"action":"inject-sample", "sampleCount": 5}`)
	if err != nil {
		t.Fatalf("inject-sample 错误: %v", err)
	}

	// 3. 检查状态
	res, err = tool.Run(ctx, `{"action":"status"}`)
	if err != nil {
		t.Fatalf("status 错误: %v", err)
	}
	status := res.(Status)
	if status.DisplayedCount != 5 {
		t.Errorf("期望已捕获 5 个包, 实际: %d", status.DisplayedCount)
	}

	// 4. 设置端口过滤为仅包含 80 端口
	filterPayload := `{"action":"set-filter", "filter":{"portFilter":{"enabled":true, "mode":"include", "rules":[{"start":80, "end":80, "isRange":false}]}}}`
	_, err = tool.Run(ctx, filterPayload)
	if err != nil {
		t.Fatalf("set-filter 错误: %v", err)
	}

	// 5. 清空
	res, err = tool.Run(ctx, `{"action":"clear"}`)
	if err != nil {
		t.Fatalf("clear 错误: %v", err)
	}
	status = res.(Status)
	if status.DisplayedCount != 0 {
		t.Errorf("期望已清空为 0, 实际: %d", status.DisplayedCount)
	}
}

func TestDecodeHexPattern(t *testing.T) {
	b := decodeHexPattern("0x48 0X54:54,50\n20")
	if string(b) != "HTTP " {
		t.Fatalf("decodeHexPattern 解析失败: %q", string(b))
	}
	if bad := decodeHexPattern("0x48 5"); bad != nil {
		t.Fatalf("奇数长度 hex 应返回 nil，实际：%v", bad)
	}
}

func TestPacketDetailAndExport(t *testing.T) {
	tool := New()
	ctx := context.Background()
	if _, err := tool.Run(ctx, `{"action":"inject-sample", "sampleCount": 3}`); err != nil {
		t.Fatalf("inject-sample 错误: %v", err)
	}

	// 1. status 仅返回列表摘要，不携带协议树/HexDump/Base64 等大字段
	res, err := tool.Run(ctx, `{"action":"status"}`)
	if err != nil {
		t.Fatalf("status 错误: %v", err)
	}
	status := res.(Status)
	if len(status.Packets) != 3 {
		t.Fatalf("期望 3 个摘要包，实际 %d", len(status.Packets))
	}
	first := status.Packets[0]
	if first.Tree != nil || first.HexDump != "" || first.HexOnly != "" || first.AsciiOnly != "" || first.RawBytesB64 != "" || first.PayloadText != "" || first.PayloadHex != "" {
		t.Fatalf("status 摘要不应携带大字段: %+v", first)
	}
	if first.Summary == "" || first.SrcIP == "" || first.Length == 0 {
		t.Fatalf("status 摘要缺少基础字段: %+v", first)
	}

	// 2. packet-detail 按序号返回完整详情
	detailRes, err := tool.Run(ctx, fmt.Sprintf(`{"action":"packet-detail", "index":%d}`, first.Index))
	if err != nil {
		t.Fatalf("packet-detail 错误: %v", err)
	}
	detail := detailRes.(*PacketLog)
	if detail.Index != first.Index || detail.HexDump == "" || detail.RawBytesB64 == "" || len(detail.Tree) == 0 {
		t.Fatalf("packet-detail 未返回完整详情: %+v", detail)
	}

	// 3. 不存在的序号返回错误
	if _, err := tool.Run(ctx, `{"action":"packet-detail", "index":99999}`); err == nil {
		t.Fatal("packet-detail 不存在的序号应返回错误")
	}

	// 4. export-packets 返回全部完整详情
	exportRes, err := tool.Run(ctx, `{"action":"export-packets"}`)
	if err != nil {
		t.Fatalf("export-packets 错误: %v", err)
	}
	exported := exportRes.([]PacketLog)
	if len(exported) != 3 || exported[0].HexDump == "" || exported[0].RawBytesB64 == "" {
		t.Fatalf("export-packets 返回数据不完整: %+v", exported)
	}
}

func TestMaxPacketsRingAndStopGuard(t *testing.T) {
	tool := New()
	tool.maxPackets = 3
	raw := buildMockIPv4Packet("10.0.0.1", "10.0.0.2", 6, 1234, 80, 1, 1, 0x18, []byte("hello"))

	for i := 0; i < 5; i++ {
		tool.handleRawPacket(raw)
	}
	status := tool.getStatus()
	if len(status.Packets) != 3 || status.Packets[0].Index != 2 || status.Packets[2].Index != 4 {
		t.Fatalf("环形缓冲保留最近 3 条失败: %+v", status.Packets)
	}

	// 未处于 running 或过期 captureID 的回调应直接丢弃
	tool.handleCapturedPacket(999, raw)
	if len(tool.getStatus().Packets) != 3 {
		t.Fatal("已停止/过期会话回调不应写入缓冲区")
	}
}

func TestToolCloseStopsCapture(t *testing.T) {
	tool := New()
	stopped := false
	tool.mu.Lock()
	tool.running = true
	tool.captureID = 7
	tool.stopSniffer = func() { stopped = true }
	tool.mu.Unlock()

	if err := tool.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if !stopped {
		t.Fatal("expected Close to invoke stopSniffer")
	}
	if tool.getStatus().Running {
		t.Fatal("expected running=false after Close")
	}
}
