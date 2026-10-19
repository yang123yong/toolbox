// w200pwatch_test.go: 欧孚 W200P 腕表协议报文编解码单元测试集合
package w200pwatch

import (
	"context"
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
