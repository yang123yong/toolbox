// w200pwatch_test.go: 欧孚 W200P 腕表协议报文编解码单元测试集合
package w200pwatch

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestW200PWatchTool(t *testing.T) {
	tool := New()
	info := tool.Info()

	if info.ID != "w200p-watch" {
		t.Fatalf("Tool ID 应为 w200p-watch，实际为 %s", info.ID)
	}

	// 1. 测试解析健康数据报文 (0x32 固定 18 字节格式例句): bd32745153624b016d01040400000464049ed36196
	healthHex := "bd32745153624b016d01040400000464049ed36196"
	resParseHealth, err := tool.Run(context.Background(), `{"action":"parse","hex":"`+healthHex+`"}`)
	if err != nil {
		t.Fatalf("解析 0x32 报文失败: %v", err)
	}
	resultsHealth := resParseHealth.([]ParsePacketResult)
	if !resultsHealth[0].CheckValid {
		t.Errorf("0x32 校验和验证失败，期望 96，实际 %s，计算值 %s", resultsHealth[0].ChecksumHex, resultsHealth[0].CalculatedCheck)
	}

	// 1.1 测试解析健康数据报文 (0x32 动态 TLV 格式例句): BD3200EC65926A11000A00001159314E39711A6501220C014163C2
	tlvHealthHex := "BD3200EC65926A11000A00001159314E39711A6501220C014163C2"
	resParseTlv, err := tool.Run(context.Background(), `{"action":"parse","hex":"`+tlvHealthHex+`"}`)
	if err != nil {
		t.Fatalf("解析 0x32 TLV 报文失败: %v", err)
	}
	resultsTlv := resParseTlv.([]ParsePacketResult)
	if !resultsTlv[0].CheckValid {
		t.Errorf("0x32 TLV 校验和验证失败，期望 C2，实际 %s，计算值 %s", resultsTlv[0].ChecksumHex, resultsTlv[0].CalculatedCheck)
	}
	if step, ok := resultsTlv[0].ParsedJSON["stepNum"]; !ok || step != uint32(0) {
		t.Errorf("0x32 TLV 计步解析失败，期望 0，实际 %v", step)
	}
	if hrs, ok := resultsTlv[0].ParsedJSON["hrs"]; !ok || hrs != uint32(89) {
		t.Errorf("0x32 TLV 心率解析失败，期望 89，实际 %v", hrs)
	}

	// 2. 测试解析电量上传报文 (0xF9)
	f9Hex := "bdf9010300006400009404000028F2CD5F03"
	resParse, err := tool.Run(context.Background(), `{"action":"parse","hex":"`+f9Hex+`"}`)
	if err != nil {
		t.Fatalf("解析 0xF9 报文失败: %v", err)
	}

	results, ok := resParse.([]ParsePacketResult)
	if !ok || len(results) == 0 {
		t.Fatalf("返回解析结果空")
	}

	pkt := results[0]
	if !pkt.CheckValid {
		t.Errorf("校验和验证失败，期望 03，实际 %s，计算值 %s", pkt.ChecksumHex, pkt.CalculatedCheck)
	}

	if pkt.MsgID != "F9" {
		t.Errorf("MsgID 应为 F9，实际 %s", pkt.MsgID)
	}

	// 2.3 测试解析用户特定的 Base64 示例: vQIQAIRnkmpJ
	userB64 := "vQIQAIRnkmpJ"
	resUserB64, err := tool.Run(context.Background(), `{"action":"parse","hex":"`+userB64+`"}`)
	if err != nil {
		t.Fatalf("解析 vQIQAIRnkmpJ 失败: %v", err)
	}
	resultsUserB64 := resUserB64.([]ParsePacketResult)
	t.Logf("vQIQAIRnkmpJ 解析结果: MsgID=%s Valid=%v Hex=%s", resultsUserB64[0].MsgID, resultsUserB64[0].CheckValid, resultsUserB64[0].RawHex)

	// 3. 校验所有预设示例的校验和
	samples := []string{
		"bdf9010300006400009404000028f2cd5f03",
		"vfkBAwAAZAAAlAQAACjyzV8D",
		"bd02004028f2cd5fba",
		"bdb50128f2cd5f46",
		"bd0322fb20cb827a5c4021ea3e00a99536404e4541cf084e5f4a",
		"bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1",
		"bd32745153624b016d01040400000464049ed36196",
		"FF1007E409020B1B28FF",
		"bd2803030000000b68656c6c6f2c776f726c64a1",
		"bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1bdf9010000006400002800000019a9cf61ca",
	}

	for idx, s := range samples {
		res, err := tool.Run(context.Background(), `{"action":"parse","hex":"`+s+`"}`)
		if err != nil {
			t.Errorf("Sample #%d error: %v", idx, err)
			continue
		}
		pkts := res.([]ParsePacketResult)
		for pIdx, pkt := range pkts {
			if !pkt.CheckValid {
				t.Errorf("Sample #%d Frame #%d [%s] 校验失败: actual=%s calc=%s", idx, pIdx, pkt.MsgID, pkt.ChecksumHex, pkt.CalculatedCheck)
			}
		}
	}
	buildPayload := `{"action":"build","build":{"msgType":"F9","batType":1,"batVolt":3,"signalType":0,"signalStrength":100,"otherType":0,"stepNum":1172,"timestamp":1607334120}}`
	resBuild, err := tool.Run(context.Background(), buildPayload)
	if err != nil {
		t.Fatalf("构建 0xF9 报文失败: %v", err)
	}

	bRes, ok := resBuild.(*BuildResult)
	if !ok {
		t.Fatalf("返回构建结果类型错误")
	}

	if bRes.HexRaw == "" {
		t.Errorf("生成 HexRaw 不能为空")
	}

	t.Logf("构建的 F9 报文: %s (校验和: %s)", bRes.HexFormatted, bRes.ChecksumHex)
}

func TestW200PWatchD6CERoundTripAndValidation(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 1. 验证 0xD6 蓝牙定位字段拆解 (应解析出 4 个信标而非空字段表)
	d6Hex := "bdd60001be20315f0443271794ac43273094aa4327b956a54327fe94a5a1"
	resD6, err := tool.Run(ctx, `{"action":"parse","hex":"`+d6Hex+`"}`)
	if err != nil {
		t.Fatalf("parse 0xD6 failed: %v", err)
	}
	pktsD6 := resD6.([]ParsePacketResult)
	if len(pktsD6) != 1 || !pktsD6[0].CheckValid || len(pktsD6[0].ParsedFields) < 8 {
		t.Fatalf("0xD6 expected valid + parsed beacon fields, got: %+v", pktsD6)
	}

	// 2. 验证 0xCE 构建 + 回环解析（校验 off-by-one 修复）
	buildCE := `{"action":"build","build":{"msgType":"CE","ceType":2,"ceValid":0,"ceBody":"0300000500"}}`
	resBuildCE, err := tool.Run(ctx, buildCE)
	if err != nil {
		t.Fatalf("build 0xCE failed: %v", err)
	}
	bCE := resBuildCE.(*BuildResult)
	resParseCE, err := tool.Run(ctx, `{"action":"parse","hex":"`+bCE.HexRaw+`"}`)
	if err != nil {
		t.Fatalf("parse built 0xCE failed: %v", err)
	}
	pktsCE := resParseCE.([]ParsePacketResult)
	if len(pktsCE) != 1 || !pktsCE[0].CheckValid || pktsCE[0].ParsedJSON["ceBody"] != "0300000500" {
		t.Fatalf("0xCE round-trip mismatch: %+v", pktsCE)
	}

	// 3. 验证组包非法参数拒绝
	invalidBuilds := []string{
		`{"action":"build","build":{"msgType":"CE","ceBody":"030G"}}`,
		`{"action":"build","build":{"msgType":"CE","ceBody":"030"}}`,
		`{"action":"build","build":{"msgType":"FF","calibTime":"invalid-time"}}`,
		`{"action":"build","build":{"msgType":"03","lon":999,"lat":22}}`,
		`{"action":"build","build":{"msgType":"32","wristTemp":-5,"bodyTemp":36.5}}`,
		`{"action":"build","build":{"msgType":"28","textContent":"` + strings.Repeat("A", 260) + `"}}`,
	}
	for _, p := range invalidBuilds {
		if _, err := tool.Run(ctx, p); err == nil {
			t.Fatalf("expected error for invalid build payload: %s", p)
		}
	}

	// 4. 验证 GPS NaN 字节不会导致 json.Marshal 失败
	rawGPSNaN := []byte{0xBD, 0x03, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0, 0, 0, 0, 0, 0, 0xF8, 0x7F, 'N', 'E', 'A', 0x28, 0xF2, 0xCD, 0x5F}
	rawGPSNaN = append(rawGPSNaN, CalculateChecksum(rawGPSNaN))
	pktNaN, _, err := parseBDPacket(rawGPSNaN, 0)
	if err != nil {
		t.Fatalf("parseBDPacket GPS NaN failed: %v", err)
	}
	if _, jerr := json.Marshal(pktNaN); jerr != nil {
		t.Fatalf("json.Marshal failed on GPS NaN packet: %v", jerr)
	}

	// 5. 截断的 BD / FF 帧不应静默跳过或返回未知错误
	resShortBD, err := tool.Run(ctx, `{"action":"parse","hex":"BD F9"}`)
	if err != nil {
		t.Fatalf("parse truncated BD unexpected error: %v", err)
	}
	if pkts := resShortBD.([]ParsePacketResult); len(pkts) != 1 || pkts[0].ErrorMsg == "" {
		t.Fatalf("expected ErrorMsg on truncated BD packet, got: %+v", pkts)
	}
}

func TestW200PWatchDynamicHealthConcatenated(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 动态 TLV 健康报文（0x32）后紧跟一帧 0xF9 电量报文：应按各自长度拆成两帧，
	// 不能因为 TLV 长度字段偏移错误而把后一帧吞进第一帧。
	tlvHealthHex := "BD3200EC65926A11000A00001159314E39711A6501220C014163C2"
	f9Hex := "bdf9010300006400009404000028f2cd5f03"
	res, err := tool.Run(ctx, `{"action":"parse","hex":"`+tlvHealthHex+f9Hex+`"}`)
	if err != nil {
		t.Fatalf("parse concatenated dynamic health failed: %v", err)
	}
	pkts := res.([]ParsePacketResult)
	if len(pkts) != 2 {
		t.Fatalf("expected 2 packets, got %d: %+v", len(pkts), pkts)
	}
	if pkts[0].MsgID != "32" || !pkts[0].CheckValid {
		t.Fatalf("first packet should be valid 0x32, got: %+v", pkts[0])
	}
	if hrs, ok := pkts[0].ParsedJSON["hrs"]; !ok || hrs != uint32(89) {
		t.Fatalf("first packet hrs mismatch: %v", pkts[0].ParsedJSON)
	}
	if pkts[1].MsgID != "F9" || !pkts[1].CheckValid {
		t.Fatalf("second packet should be valid 0xF9, got: %+v", pkts[1])
	}
}

func TestW200PWatchCEBodyLengthOverflow(t *testing.T) {
	tool := New()
	// 65536 字节扩展正文超出 2 字节长度字段可表示范围，必须报错而不是回绕
	body := strings.Repeat("AB", 65536)
	payload := `{"action":"build","build":{"msgType":"CE","ceType":2,"ceValid":0,"ceBody":"` + body + `"}}`
	if _, err := tool.Run(context.Background(), payload); err == nil {
		t.Fatal("expected error when CE body exceeds 65535 bytes")
	}
}
