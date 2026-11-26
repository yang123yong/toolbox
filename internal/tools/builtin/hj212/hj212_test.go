package hj212

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

// sampleCP 是标准数据区样例（分号分组、逗号分隔同一参数的多个属性）。
const sampleCP = "DataTime=20260914093000;a21001-Rtd=2.1,a21001-Flag=N"

func newSample() Payload {
	return Payload{
		QN:   "20260914093000123001",
		ST:   "32",
		CN:   "2011",
		PW:   "123456",
		MN:   "91330100TEST0001",
		Flag: "5",
		CP:   sampleCP,
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("序列化参数失败: %v", err)
	}
	return string(b)
}

// TestCRC16KnownVector 用校验向量验证 CRC 算法，结果需与现场 Java 参考实现逐位一致。
// 注意：本实现每处理一个字节都会丢弃 16 位中间值的高 8 位，因此 "123456789" 的结果为
// 0x2F80，与标准 MODBUS 口径不同，属现场设备口径，请勿按标准值「修正」。
func TestCRC16KnownVector(t *testing.T) {
	if got := CRC16([]byte("123456789")); got != 0x2F80 {
		t.Fatalf("CRC16(\"123456789\") = 0x%04X, 期望 0x2F80", got)
	}
	if got := CRC16Hex([]byte("123456789")); got != "2F80" {
		t.Fatalf("CRC16Hex(\"123456789\") = %s, 期望 2F80", got)
	}
	if got := CRC16(nil); got != 0xFFFF {
		t.Fatalf("CRC16(空输入) = 0x%04X, 期望初值 0xFFFF", got)
	}
}

// realSegment 是现场数采仪上报的真实报文数据段（182 字节）。
const realSegment = "QN=20260914115500000;ST=22;CN=2051;PW=123456;MN=1440-0028-lwhb-1523;Flag=5;CP=&&" +
	"DataTime=20260914115500;a05002-Rtd=0.00;a19001-Rtd=21.1;a21005-Rtd=12.20;a21028-Rtd=0.0;BATTERY=22.1&&"

// realFrame 是对应的完整通讯包：长度字段 0182 为十进制写法（182 字节），CRC 为 F881。
const realFrame = FrameHeader + "0182" + realSegment + "F881" + FrameTail

// TestCRC16RealFrame 用现场真实报文回归 CRC：计算范围仅数据段（182 字节 → F881）。
func TestCRC16RealFrame(t *testing.T) {
	if len(realSegment) != 182 {
		t.Fatalf("真实数据段长度 = %d, 期望 182", len(realSegment))
	}
	if got := CRC16Hex([]byte(realSegment)); got != "F881" {
		t.Fatalf("CRC16Hex(真实数据段) = %s, 期望 F881", got)
	}
	// 纳入长度字段或包头后结果随之改变，可据此区分发送端口径差异。
	if got := CRC16Hex([]byte("0182" + realSegment)); got != "6300" {
		t.Fatalf("CRC16Hex(长度字段+数据段) = %s, 期望 6300", got)
	}
	if got := CRC16Hex([]byte(FrameHeader + "0182" + realSegment)); got != "24C0" {
		t.Fatalf("CRC16Hex(##+长度字段+数据段) = %s, 期望 24C0", got)
	}
}

// TestParseRealFrame 验证现场真实报文（十进制长度字段 0182）校验通过且不误报。
func TestParseRealFrame(t *testing.T) {
	f, err := ParseFrame(realFrame)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Errors) != 0 {
		t.Fatalf("现场真实报文不应产生错误: %v", f.Errors)
	}
	if !f.Valid || !f.CRCOK {
		t.Fatalf("现场真实报文应校验通过: valid=%v crcOk=%v", f.Valid, f.CRCOK)
	}
	if f.LengthMode != LengthModeDec || f.DeclaredLen != 182 || f.ActualLen != 182 {
		t.Fatalf("长度字段解析异常: mode=%s declared=%d actual=%d", f.LengthMode, f.DeclaredLen, f.ActualLen)
	}
	if contains(f.Warnings, "长度字段") {
		t.Fatalf("十进制长度字段属标准口径，不应产生长度字段提示: %v", f.Warnings)
	}
	if f.CRCField != "F881" || f.CRCExpect != "F881" {
		t.Fatalf("CRC 解析异常: field=%s expect=%s", f.CRCField, f.CRCExpect)
	}
	if f.Value("MN") != "1440-0028-lwhb-1523" || f.Value("CN") != "2051" || f.Value("ST") != "22" {
		t.Fatalf("关键字段解析异常: ST=%s CN=%s MN=%s", f.Value("ST"), f.Value("CN"), f.Value("MN"))
	}

	res, err := CalcCRC(realFrame)
	if err != nil {
		t.Fatalf("CRC 计算失败: %v", err)
	}
	if !res.IsFrame || !res.FrameOK || res.Bytes != 182 || res.CRCField != "F881" {
		t.Fatalf("真实报文 CRC 计算异常: %+v", res)
	}
	if res.FullCRC != "6300" {
		t.Fatalf("「长度字段+数据段」对照值 = %s, 期望 6300", res.FullCRC)
	}
}

// TestBuildFrame 验证组包结果的包头、长度字段、CRC 与数据段结构。
func TestBuildFrame(t *testing.T) {
	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}

	if !strings.HasPrefix(built.Frame, FrameHeader) || !strings.HasSuffix(built.Frame, FrameTail) {
		t.Fatalf("包头/包尾不正确: %q", built.Frame)
	}
	if built.Declared != len(built.Segment) {
		t.Fatalf("数据段长度 = %d, 期望 %d", built.Declared, len(built.Segment))
	}
	if built.CRC != CRC16Hex([]byte(built.Segment)) {
		t.Fatalf("CRC = %s, 与数据段计算结果不一致", built.CRC)
	}
	if built.Declared != 134 || built.CRC != "6B80" {
		t.Fatalf("示例报文长度/CRC = %d/%s, 期望 134/6B80", built.Declared, built.CRC)
	}
	if built.LengthMode != LengthModeDec || built.LenField != "0134" {
		t.Fatalf("示例报文长度字段 = %q（%s）, 期望 0134（dec）", built.LenField, built.LengthMode)
	}
	if !strings.HasPrefix(built.Frame, FrameHeader+"0134") {
		t.Fatalf("长度字段应按十进制写法紧随包头: %q", built.Frame)
	}
	if len(built.Warnings) != 0 {
		t.Fatalf("默认口径不应产生提示: %v", built.Warnings)
	}
	wantSegment := "QN=20260914093000123001;ST=32;CN=2011;PW=123456;MN=91330100TEST0001;Flag=5;CP=&&" + sampleCP + "&&"
	if built.Segment != wantSegment {
		t.Fatalf("数据段 = %q\n期望 = %q", built.Segment, wantSegment)
	}
}

// TestBuildFrameOptionalFields 验证 PW / Flag 为空时按标准省略。
func TestBuildFrameOptionalFields(t *testing.T) {
	built, err := BuildFrame(Payload{QN: "20260914093000123001", ST: "32", CN: "2011", MN: "91330100TEST0001", CP: ""})
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	if strings.Contains(built.Segment, "PW=") || strings.Contains(built.Segment, "Flag=") {
		t.Fatalf("可选字段为空时不应写入数据段: %q", built.Segment)
	}
	if !strings.HasSuffix(built.Segment, "CP=&&&&") {
		t.Fatalf("空数据区应产出 CP=&&&&，实际: %q", built.Segment)
	}
}

// TestBuildFrameRequiredFields 验证必填字段缺失时报错。
func TestBuildFrameRequiredFields(t *testing.T) {
	for _, p := range []Payload{
		{ST: "32", CN: "2011", MN: "M"},
		{QN: "Q", CN: "2011", MN: "M"},
		{QN: "Q", ST: "32", MN: "M"},
		{QN: "Q", ST: "32", CN: "2011"},
	} {
		if _, err := BuildFrame(p); err == nil {
			t.Fatalf("必填字段缺失应报错: %+v", p)
		}
	}
}

// TestParseRoundTrip 验证「组包 -> 解析」往返一致，且各字段被正确拆解。
func TestParseRoundTrip(t *testing.T) {
	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}

	f, err := ParseFrame(built.Frame)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if !f.Valid {
		t.Fatalf("往返报文应校验通过，errors=%v", f.Errors)
	}
	if len(f.Errors) != 0 || len(f.Warnings) != 0 {
		t.Fatalf("不应产生错误或警告，errors=%v warnings=%v", f.Errors, f.Warnings)
	}
	if f.Header != FrameHeader {
		t.Fatalf("包头 = %q", f.Header)
	}
	if f.LengthMode != LengthModeDec || f.DeclaredLen != built.Declared || f.ActualLen != built.Declared {
		t.Fatalf("长度字段口径异常: mode=%s declared=%d actual=%d", f.LengthMode, f.DeclaredLen, f.ActualLen)
	}
	if !f.CRCOK || f.CRCField != built.CRC || f.CRCExpect != built.CRC {
		t.Fatalf("CRC 解析异常: field=%s expect=%s crcOk=%v", f.CRCField, f.CRCExpect, f.CRCOK)
	}

	want := map[string]string{
		"QN": "20260914093000123001", "ST": "32", "CN": "2011",
		"PW": "123456", "MN": "91330100TEST0001", "Flag": "5",
	}
	if len(f.Fields) != 7 {
		t.Fatalf("字段个数 = %d, 期望 7, fields=%+v", len(f.Fields), f.Fields)
	}
	for key, value := range want {
		if got := f.Value(key); got != value {
			t.Fatalf("字段 %s = %q, 期望 %q", key, got, value)
		}
	}

	if f.CPInner != sampleCP {
		t.Fatalf("CP 数据区 = %q, 期望 %q", f.CPInner, sampleCP)
	}
	if len(f.CPItems) != 3 {
		t.Fatalf("CP 明细条目 = %d, 期望 3, items=%+v", len(f.CPItems), f.CPItems)
	}
	if f.CPItems[0].Key != "DataTime" || f.CPItems[0].Value != "20260914093000" {
		t.Fatalf("CP 明细[0] = %+v", f.CPItems[0])
	}
	if f.CPItems[1].Key != "a21001-Rtd" || f.CPItems[1].Value != "2.1" {
		t.Fatalf("CP 明细[1] = %+v", f.CPItems[1])
	}
	if f.CPItems[2].Key != "a21001-Flag" || f.CPItems[2].Value != "N" {
		t.Fatalf("CP 明细[2] = %+v", f.CPItems[2])
	}
}

// TestBuildFrameLengthFieldDecimal 验证组包按「数据段字节数的十进制写法、固定 4 位左补 0」写长度字段。
func TestBuildFrameLengthFieldDecimal(t *testing.T) {
	// 数据段 134 字节 → 0134 已在 TestBuildFrame 覆盖，此处补 132 与 86 两个样例
	p := newSample()
	p.CN = "20" // 数据段缩短 2 字节 → 132 字节
	built, err := BuildFrame(p)
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	if len(built.Segment) != 132 || built.LenField != "0132" {
		t.Fatalf("数据段 132 字节应写作长度字段 0132，实际 %d/%s", len(built.Segment), built.LenField)
	}
	if !strings.HasPrefix(built.Frame, FrameHeader+"0132") {
		t.Fatalf("长度字段未按十进制写法写入包头之后: %q", built.Frame)
	}
	if len(built.Warnings) != 0 {
		t.Fatalf("默认口径不应产生提示: %v", built.Warnings)
	}

	// 用填充字符把数据段补齐到 86 字节，长度字段应为 0086
	base := Payload{QN: "20260914093000123001", ST: "32", CN: "2011", MN: "91330100TEST0001"}
	probe, err := BuildFrame(base)
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	pad := 86 - len(probe.Segment)
	if pad < 0 {
		t.Fatalf("基础数据段已达 %d 字节，无法构造 86 字节样例", len(probe.Segment))
	}
	base.CP = strings.Repeat("a", pad)
	built, err = BuildFrame(base)
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	if len(built.Segment) != 86 || built.LenField != "0086" {
		t.Fatalf("数据段 86 字节应写作长度字段 0086，实际 %d/%s", len(built.Segment), built.LenField)
	}
	if !strings.HasPrefix(built.Frame, FrameHeader+"0086") {
		t.Fatalf("长度字段未按十进制写法写入包头之后: %q", built.Frame)
	}
	if len(built.Warnings) != 0 {
		t.Fatalf("默认口径不应产生提示: %v", built.Warnings)
	}
}

// TestParseLengthFieldDecimal 验证十进制长度字段被解读为数据段字节数，且不再产生额外提示。
func TestParseLengthFieldDecimal(t *testing.T) {
	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}

	f, err := ParseFrame(built.Frame)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Errors) != 0 || len(f.Warnings) != 0 {
		t.Fatalf("十进制长度字段不应产生错误或提示: errors=%v warnings=%v", f.Errors, f.Warnings)
	}
	if !f.Valid || f.LengthMode != LengthModeDec || f.DeclaredLen != 134 || f.ActualLen != 134 {
		t.Fatalf("十进制长度字段应校验通过: valid=%v mode=%s declared=%d actual=%d", f.Valid, f.LengthMode, f.DeclaredLen, f.ActualLen)
	}
}

// TestParseLengthModeHexLegacy 验证历史十六进制长度字段写法仍可解析，但会给出明确的口径提示。
func TestParseLengthModeHexLegacy(t *testing.T) {
	p := newSample()
	p.LengthMode = LengthModeHex
	built, err := BuildFrame(p)
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	if built.LengthMode != LengthModeHex || built.LenField != "0086" {
		t.Fatalf("历史写法应输出十六进制长度字段 0086，实际 %s/%s", built.LengthMode, built.LenField)
	}
	if !contains(built.Warnings, "历史十六进制写法") || !contains(built.Warnings, "0134") {
		t.Fatalf("组包应提示历史写法并给出十进制正确写法: %v", built.Warnings)
	}

	f, err := ParseFrame(built.Frame)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Errors) != 0 || !f.Valid {
		t.Fatalf("历史十六进制长度字段不应判定失败: valid=%v errors=%v", f.Valid, f.Errors)
	}
	if f.LengthMode != LengthModeHex || f.DeclaredLen != 134 || f.DeclaredDec != 86 || f.DeclaredHex != 134 || f.ActualLen != 134 {
		t.Fatalf("长度字段解析异常: mode=%s declared=%d dec=%d hex=%d actual=%d",
			f.LengthMode, f.DeclaredLen, f.DeclaredDec, f.DeclaredHex, f.ActualLen)
	}
	if !contains(f.Warnings, "历史十六进制写法") || !contains(f.Warnings, "0134") {
		t.Fatalf("应提示历史写法并给出十进制正确写法: %v", f.Warnings)
	}
}

// TestParseMissingHeader 缺少包头应判定失败。
func TestParseMissingHeader(t *testing.T) {
	f, err := ParseFrame("QN=20260914093000123001;ST=32;CN=2011;MN=M;Flag=5;CP=&&&&")
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if f.Valid || len(f.Errors) == 0 {
		t.Fatalf("缺少包头应判定为失败: %+v", f)
	}
}

// TestParseCRCError 篡改 CRC 后应报告 CRC 校验失败。
func TestParseCRCError(t *testing.T) {
	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	body := strings.TrimSuffix(built.Frame, FrameTail)
	broken := body[:len(body)-4] + "0000" + FrameTail

	f, err := ParseFrame(broken)
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if f.Valid || f.CRCOK {
		t.Fatalf("CRC 被篡改后不应通过: %+v", f)
	}
	if !contains(f.Errors, "CRC 校验失败") {
		t.Fatalf("应报告 CRC 校验失败: %v", f.Errors)
	}
	if f.CRCExpect != built.CRC {
		t.Fatalf("计算出的 CRC = %s, 期望 %s", f.CRCExpect, built.CRC)
	}
}

// TestParseLengthMismatch 篡改长度字段后应报告长度不符。
func TestParseLengthMismatch(t *testing.T) {
	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	broken := FrameHeader + "0010" + built.Frame[6:]

	f, err := ParseFrame(broken)
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if f.Valid {
		t.Fatalf("长度字段被篡改后不应通过: %+v", f)
	}
	if !contains(f.Errors, "数据段长度不符") {
		t.Fatalf("应报告长度不符: %v", f.Errors)
	}
	// 长度字段不可信时仍应能拆出字段，便于定位问题
	if f.Value("QN") != "20260914093000123001" {
		t.Fatalf("长度字段异常时仍应解析出字段，QN=%q", f.Value("QN"))
	}
}

// TestParseMissingTail 缺少包尾时给出提示但仍可解析。
func TestParseMissingTail(t *testing.T) {
	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	f, err := ParseFrame(strings.TrimSuffix(built.Frame, FrameTail))
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if !f.Valid || !contains(f.Warnings, "包尾") {
		t.Fatalf("缺少包尾应提示但仍通过: valid=%v warnings=%v", f.Valid, f.Warnings)
	}
}

// TestCalcCRC 验证 CRC 计算与完整报文校验。
func TestCalcCRC(t *testing.T) {
	res, err := CalcCRC("123456789")
	if err != nil {
		t.Fatalf("计算失败: %v", err)
	}
	if res.IsFrame || res.CRCField != "2F80" || res.Bytes != 9 {
		t.Fatalf("普通文本 CRC 计算异常: %+v", res)
	}

	built, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	res, err = CalcCRC(built.Frame)
	if err != nil {
		t.Fatalf("计算失败: %v", err)
	}
	if !res.IsFrame || !res.FrameOK || res.Segment != built.Segment || res.CRCField != built.CRC {
		t.Fatalf("完整报文 CRC 校验异常: %+v", res)
	}

	if _, err := CalcCRC("   "); err == nil {
		t.Fatal("空输入应报错")
	}
}

// TestCompareFrames 验证批量对照的统计与关键字段提取。
func TestCompareFrames(t *testing.T) {
	good, err := BuildFrame(newSample())
	if err != nil {
		t.Fatalf("组包失败: %v", err)
	}
	body := strings.TrimSuffix(good.Frame, FrameTail)
	badCRC := body[:len(body)-4] + "0000" + FrameTail
	badHeader := "QN=20260914093000123001;ST=32;CN=2011;MN=M;Flag=5;CP=&&&&"

	res, err := CompareFrames(strings.Join([]string{good.Frame, badCRC, badHeader, "   "}, "\r\n"))
	if err != nil {
		t.Fatalf("批量对照失败: %v", err)
	}
	if res.Total != 3 || res.Passed != 1 || res.Failed != 2 {
		t.Fatalf("统计异常: total=%d passed=%d failed=%d", res.Total, res.Passed, res.Failed)
	}
	if !res.Items[0].Valid || res.Items[0].QN != "20260914093000123001" || res.Items[0].CN != "2011" {
		t.Fatalf("第 1 条结果异常: %+v", res.Items[0])
	}
	if res.Items[0].Line != 1 || res.Items[2].Line != 3 {
		t.Fatalf("行号异常: %d / %d", res.Items[0].Line, res.Items[2].Line)
	}
	if res.Items[1].Valid || !strings.Contains(res.Items[1].Reason, "CRC 校验失败") {
		t.Fatalf("第 2 条结果异常: %+v", res.Items[1])
	}
	if res.Items[2].Valid || !strings.Contains(res.Items[2].Reason, "缺少包头") {
		t.Fatalf("第 3 条结果异常: %+v", res.Items[2])
	}

	if _, err := CompareFrames("  \r\n \r\n"); err == nil {
		t.Fatal("空输入应报错")
	}
}

// TestRunDispatch 验证工具注册元信息与 action 分发。
func TestRunDispatch(t *testing.T) {
	tool := New()
	if info := tool.Info(); info.ID != ToolID || info.Name == "" || info.Category == "" {
		t.Fatalf("工具元信息异常: %+v", info)
	}

	ctx := context.Background()

	// 组包
	out, err := tool.Run(ctx, mustJSON(t, Payload{Action: ActionBuild, QN: "20260914093000123001", ST: "32", CN: "2011", MN: "91330100TEST0001", Flag: "5", CP: sampleCP}))
	if err != nil {
		t.Fatalf("组包调用失败: %v", err)
	}
	built, ok := out.(*BuildResult)
	if !ok {
		t.Fatalf("组包返回类型异常: %T", out)
	}

	// 解析
	out, err = tool.Run(ctx, mustJSON(t, Payload{Action: ActionParse, Raw: built.Frame}))
	if err != nil {
		t.Fatalf("解析调用失败: %v", err)
	}
	frame, ok := out.(*Frame)
	if !ok || !frame.Valid {
		t.Fatalf("解析结果异常: %T %+v", out, out)
	}

	// CRC
	out, err = tool.Run(ctx, mustJSON(t, Payload{Action: ActionCRC, Text: "123456789"}))
	if err != nil {
		t.Fatalf("CRC 调用失败: %v", err)
	}
	if crcRes, ok := out.(*CRCResult); !ok || crcRes.CRCField != "2F80" {
		t.Fatalf("CRC 结果异常: %T %+v", out, out)
	}

	// 批量对照
	out, err = tool.Run(ctx, mustJSON(t, Payload{Action: ActionCompare, Raw: built.Frame + "\r\n" + built.Frame}))
	if err != nil {
		t.Fatalf("批量对照调用失败: %v", err)
	}
	if cmpRes, ok := out.(*CompareResult); !ok || cmpRes.Total != 2 || cmpRes.Passed != 2 {
		t.Fatalf("批量对照结果异常: %T %+v", out, out)
	}

	// 异常分支
	if _, err := tool.Run(ctx, `{"action":"unknown"}`); err == nil {
		t.Fatal("未知操作应返回错误")
	}
	if _, err := tool.Run(ctx, "not-json"); err == nil {
		t.Fatal("非法 JSON 应返回错误")
	}
}

// spaceHex 把连续十六进制字符串按两字符一组用空格分隔，模拟串口工具/日志的复制形态。
func spaceHex(s string) string {
	parts := []string{}
	for i := 0; i+1 < len(s); i += 2 {
		parts = append(parts, s[i:i+2])
	}
	return strings.Join(parts, " ")
}

// TestParseFrameASCIIAddsHex 验证选择 ASCII 编码时，除保持原有解析结果外还输出整帧十六进制字符串。
func TestParseFrameASCIIAddsHex(t *testing.T) {
	f, err := parseFrameEncoded(realFrame, EncodingASCII, false)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if !f.Valid || !f.CRCOK {
		t.Fatalf("现场样例报文应校验通过: valid=%v crcOk=%v errors=%v", f.Valid, f.CRCOK, f.Errors)
	}
	if f.InputEncoding != EncodingASCII || f.FormRole != FormRoleHex {
		t.Fatalf("输入编码/附加形态 = %q/%q, 期望 %q/%q", f.InputEncoding, f.FormRole, EncodingASCII, FormRoleHex)
	}

	wantHex := strings.ToUpper(hex.EncodeToString([]byte(realFrame)))
	if f.HexFrame != wantHex {
		t.Fatalf("整帧十六进制 = %s, 期望 %s", f.HexFrame, wantHex)
	}
	if f.HexFrame != strings.ToUpper(f.HexFrame) {
		t.Fatal("十六进制字符串应为大写")
	}
	if len(f.HexFrame) != len(realFrame)*2 {
		t.Fatalf("十六进制长度 = %d, 期望 %d（无分隔符）", len(f.HexFrame), len(realFrame)*2)
	}
	if f.ASCIIFrame != realFrame {
		t.Fatalf("整帧 ASCII = %q, 期望 %q", f.ASCIIFrame, realFrame)
	}
	if f.FrameBytes != len(realFrame) || !f.HasCRLF {
		t.Fatalf("整帧字节数/包尾识别异常: bytes=%d hasCrlf=%v", f.FrameBytes, f.HasCRLF)
	}

	// 未显式传 encoding 时按 ASCII 处理，保持既有调用方式兼容
	legacy, err := parseFrameEncoded(realFrame, "", false)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if legacy.InputEncoding != EncodingASCII || legacy.HexFrame != wantHex {
		t.Fatalf("缺省编码应按 ASCII 处理: %+v", legacy)
	}
}

// TestParseFrameHexDecodes 验证选择十六进制编码时，先还原为 ASCII 报文再按原有逻辑解析。
func TestParseFrameHexDecodes(t *testing.T) {
	noTail := strings.TrimSuffix(realFrame, FrameTail)

	// 串口工具/日志常见形态：大写、空格分隔、无包尾
	spaced := spaceHex(strings.ToUpper(hex.EncodeToString([]byte(noTail))))
	f, err := parseFrameEncoded("  "+spaced+"\r\n", EncodingHex, false)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(f.Errors) != 0 || !f.Valid || !f.CRCOK {
		t.Fatalf("十六进制输入应还原后校验通过: valid=%v crcOk=%v errors=%v", f.Valid, f.CRCOK, f.Errors)
	}
	if f.InputEncoding != EncodingHex || f.FormRole != FormRoleDecoded {
		t.Fatalf("输入编码/附加形态 = %q/%q, 期望 %q/%q", f.InputEncoding, f.FormRole, EncodingHex, FormRoleDecoded)
	}
	if f.ASCIIFrame != noTail || f.HasCRLF {
		t.Fatalf("还原后的报文异常: %q hasCrlf=%v", f.ASCIIFrame, f.HasCRLF)
	}
	if want := strings.ToUpper(hex.EncodeToString([]byte(noTail))); f.HexFrame != want {
		t.Fatalf("整帧十六进制 = %s, 期望 %s（分隔符应被去除）", f.HexFrame, want)
	}

	// 还原后应走原有解析逻辑：字段、长度字段编码、CRC 结论完全一致
	if f.Value("MN") != "1440-0028-lwhb-1523" || f.Value("CN") != "2051" || f.Value("ST") != "22" {
		t.Fatalf("关键字段解析异常: ST=%s CN=%s MN=%s", f.Value("ST"), f.Value("CN"), f.Value("MN"))
	}
	if len(f.Fields) != 7 {
		t.Fatalf("字段个数 = %d, 期望 7, fields=%+v", len(f.Fields), f.Fields)
	}
	if f.LengthMode != LengthModeDec || f.DeclaredLen != 182 || f.ActualLen != 182 {
		t.Fatalf("长度字段解析异常: mode=%s declared=%d actual=%d", f.LengthMode, f.DeclaredLen, f.ActualLen)
	}
	if f.CRCField != "F881" || f.CRCExpect != "F881" {
		t.Fatalf("CRC 解析异常: field=%s expect=%s", f.CRCField, f.CRCExpect)
	}

	// 小写十六进制、含包尾 CRLF 的形态
	f, err = parseFrameEncoded(strings.ToLower(hex.EncodeToString([]byte(realFrame))), EncodingHex, false)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if !f.Valid || f.ASCIIFrame != realFrame || !f.HasCRLF {
		t.Fatalf("小写十六进制还原异常: valid=%v ascii=%q hasCrlf=%v", f.Valid, f.ASCIIFrame, f.HasCRLF)
	}
}

// TestEncodingRoundTrip 用现场样例报文回归 ASCII 与十六进制的双向互转，结果须与原文逐字节一致。
func TestEncodingRoundTrip(t *testing.T) {
	ascii, err := parseFrameEncoded(realFrame, EncodingASCII, false)
	if err != nil {
		t.Fatalf("ASCII 解析失败: %v", err)
	}
	if ascii.HexFrame == "" {
		t.Fatal("ASCII 输入应输出现整帧十六进制字符串")
	}

	back, err := parseFrameEncoded(ascii.HexFrame, EncodingHex, false)
	if err != nil {
		t.Fatalf("十六进制还原失败: %v", err)
	}
	if back.ASCIIFrame != realFrame {
		t.Fatalf("还原后报文与样例不一致:\n%q\n期望 %q", back.ASCIIFrame, realFrame)
	}
	if back.HexFrame != ascii.HexFrame {
		t.Fatalf("互转后十六进制不稳定: %s / %s", back.HexFrame, ascii.HexFrame)
	}
	if !back.Valid || !back.CRCOK || back.Value("QN") != "20260914115500000" {
		t.Fatalf("互转后解析结论异常: valid=%v crcOk=%v QN=%s", back.Valid, back.CRCOK, back.Value("QN"))
	}
}

// TestParseEncodingMismatch 验证输入内容与所选编码不匹配时给出明确提示，且不产出误导性的解析结论。
func TestParseEncodingMismatch(t *testing.T) {
	noTail := strings.TrimSuffix(realFrame, FrameTail)
	hexDigits := strings.ToUpper(hex.EncodeToString([]byte(noTail)))

	// 场景一：选择 ASCII，却粘贴了十六进制字符串
	f, err := parseFrameEncoded(hexDigits, EncodingASCII, false)
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if f.Valid || f.Header != "" {
		t.Fatalf("编码不匹配时不应给出解析结论: %+v", f)
	}
	if !contains(f.Errors, "与所选编码「ASCII」不匹配") || !contains(f.Errors, "切换为「十六进制」编码") {
		t.Fatalf("提示文案不完整: %v", f.Errors)
	}
	if f.HexFrame != hexDigits || f.ASCIIFrame != noTail {
		t.Fatalf("应同时给出两种形态便于核对: hex=%s ascii=%q", f.HexFrame, f.ASCIIFrame)
	}
	if f.FormRole != FormRoleDecoded {
		t.Fatalf("ASCII 编码下粘贴十六进制字符串应优先呈现还原后的报文: formRole=%q", f.FormRole)
	}
	if f.Fields == nil || f.CPItems == nil || len(f.Fields) != 0 || len(f.CPItems) != 0 {
		t.Fatalf("失败结果中的列表应为空切片: fields=%v items=%v", f.Fields, f.CPItems)
	}

	// 场景二：选择十六进制，却粘贴了 ASCII 报文
	f, err = parseFrameEncoded(realFrame, EncodingHex, false)
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if f.Valid || !contains(f.Errors, "与所选编码「十六进制」不匹配") || !contains(f.Errors, "切换为「ASCII」编码") {
		t.Fatalf("提示文案不完整: %+v", f.Errors)
	}
	if !contains(f.Errors, `第 1 个字符为 "#"`) {
		t.Fatalf("应指出具体位置与字符: %v", f.Errors)
	}
	if want := strings.ToUpper(hex.EncodeToString([]byte(realFrame))); f.HexFrame != want {
		t.Fatalf("应按 ASCII 文本给出十六进制形态: %s", f.HexFrame)
	}
	if f.FormRole != FormRoleRaw {
		t.Fatalf("十六进制编码下粘贴 ASCII 报文应回显输入原文: formRole=%q", f.FormRole)
	}

	// 场景三：十六进制字符个数为奇数
	f, err = parseFrameEncoded("0182F88", EncodingHex, false)
	if err != nil {
		t.Fatalf("不应返回错误: %v", err)
	}
	if f.Valid || !contains(f.Errors, "长度必须为偶数") {
		t.Fatalf("奇数长度应给出提示: %+v", f)
	}
	if f.FormRole != FormRoleRaw || f.ASCIIFrame != "0182F88" {
		t.Fatalf("未能解码时应仅回显输入原文: formRole=%q ascii=%q", f.FormRole, f.ASCIIFrame)
	}

	// 场景四：空输入仍按参数错误处理
	if _, err := parseFrameEncoded("   ", EncodingHex, false); err == nil {
		t.Fatal("空输入应返回错误")
	}
}

// TestRunParseEncoding 验证 Run 分发把 encoding 参数透传给解析逻辑。
func TestRunParseEncoding(t *testing.T) {
	tool := New()
	noTail := strings.TrimSuffix(realFrame, FrameTail)

	out, err := tool.Run(context.Background(), mustJSON(t, Payload{
		Action:   ActionParse,
		Encoding: EncodingHex,
		Raw:      strings.ToLower(hex.EncodeToString([]byte(noTail))),
	}))
	if err != nil {
		t.Fatalf("解析调用失败: %v", err)
	}
	frame, ok := out.(*Frame)
	if !ok {
		t.Fatalf("解析返回类型异常: %T", out)
	}
	if !frame.Valid || frame.InputEncoding != EncodingHex || frame.ASCIIFrame != noTail {
		t.Fatalf("编码参数未正确透传: %+v", frame)
	}
}

func contains(list []string, sub string) bool {
	for _, item := range list {
		if strings.Contains(item, sub) {
			return true
		}
	}
	return false
}

// TestHJ212Enhancements 验证 0x 十六进制解码、重复/异常段告警、组包注入防护以及混合批量对照。
func TestHJ212Enhancements(t *testing.T) {
	// 1. 0x 前缀十六进制输入可自动识别与还原
	noTail := strings.TrimSuffix(realFrame, FrameTail)
	rawHex := hex.EncodeToString([]byte(noTail))
	var prefixedParts []string
	for i := 0; i < len(rawHex); i += 2 {
		prefixedParts = append(prefixedParts, "0x"+strings.ToUpper(rawHex[i:i+2]))
	}
	prefixedHex := strings.Join(prefixedParts, " ")

	fHex, err := parseFrameEncoded(prefixedHex, EncodingHex, false)
	if err != nil {
		t.Fatalf("0x 十六进制解析返回错误: %v", err)
	}
	if !fHex.Valid || fHex.ASCIIFrame != noTail {
		t.Fatalf("0x 十六进制解析未通过: valid=%v errors=%v", fHex.Valid, fHex.Errors)
	}

	// 2. 段拆解遇到孤立片段与重复键时继续解析后续 CP 并输出告警
	seg := "QN=20260914093000123001;BADTOKEN;ST=32;ST=22;CN=2011;MN=91330100TEST0001;CP=&&a21001-Rtd=1.5&&"
	malformed := FrameHeader + "0094" + seg + CRC16Hex([]byte(seg)) + FrameTail
	fDup, err := ParseFrame(malformed)
	if err != nil {
		t.Fatalf("解析异常段报错: %v", err)
	}
	if !fDup.Valid {
		t.Fatalf("期望合法校验通过（仅附带告警）: errors=%v", fDup.Errors)
	}
	if fDup.Value("ST") != "22" || len(fDup.CPItems) != 1 || fDup.CPItems[0].Key != "a21001-Rtd" {
		t.Fatalf("孤立片段或重复字段不应截断后续字段: fields=%+v cp=%+v", fDup.Fields, fDup.CPItems)
	}
	if !contains(fDup.Warnings, "BADTOKEN") || !contains(fDup.Warnings, "重复字段 ST") {
		t.Fatalf("缺少期望的段拆解告警: %v", fDup.Warnings)
	}

	// 3. BuildFrame 拒绝包含分隔符或换行符的字段注入
	badBuild := newSample()
	badBuild.MN = "123;CN=9999"
	if _, err := BuildFrame(badBuild); err == nil {
		t.Fatal("包含分号分隔符的 MN 应被拒绝")
	}

	// 4. CompareFrames 支持 ASCII 与 HEX 行混排对照
	cmp, err := CompareFrames(noTail + "\n" + prefixedHex + "\n0182F88\n")
	if err != nil {
		t.Fatalf("混合批量对照返回错误: %v", err)
	}
	if cmp.Total != 3 || cmp.Passed != 2 || cmp.Failed != 1 {
		t.Fatalf("批量对照统计异常: %+v", cmp)
	}
	if cmp.Items[0].InputEncoding != EncodingASCII || cmp.Items[1].InputEncoding != EncodingHex {
		t.Fatalf("行编码识别异常: item0=%s item1=%s", cmp.Items[0].InputEncoding, cmp.Items[1].InputEncoding)
	}
}
