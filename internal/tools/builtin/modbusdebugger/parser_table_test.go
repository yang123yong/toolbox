package modbusdebugger

import (
	"encoding/hex"
	"math"
	"strings"
	"testing"
)

// rtuHex 按给定从机地址与 PDU 组装带正确 CRC 的 RTU 报文十六进制串。
func rtuHex(slave byte, pdu ...byte) string {
	data := append([]byte{slave}, pdu...)
	crc := ModbusCRC16(data)
	frame := append(data, byte(crc&0xFF), byte(crc>>8))
	return hex.EncodeToString(frame)
}

func containsSub(list []string, sub string) bool {
	for _, item := range list {
		if strings.Contains(item, sub) {
			return true
		}
	}
	return false
}

func TestDecodeRegistersTable(t *testing.T) {
	cases := []struct {
		name       string
		bytes      []byte
		start      int
		wantLen    int
		wantHex    []string
		wantAddr   []int
		wantUint16 []uint16
		wantInt16  []int16
		check      func(t *testing.T, regs []RegisterVal)
	}{
		{
			name:    "空字节返回空列表",
			bytes:   nil,
			start:   -1,
			wantLen: 0,
		},
		{
			name:       "单个寄存器无符号与有符号解析",
			bytes:      []byte{0xFF, 0xFE},
			start:      0,
			wantLen:    1,
			wantHex:    []string{"FFFE"},
			wantAddr:   []int{0},
			wantUint16: []uint16{65534},
			wantInt16:  []int16{-2},
			check: func(t *testing.T, regs []RegisterVal) {
				if regs[0].BinaryStr != "1111111111111110" || regs[0].HasFloat {
					t.Fatalf("二进制或浮点标记异常: %+v", regs[0])
				}
				if regs[0].Index != 1 {
					t.Fatalf("Index 应为 1，实际 %d", regs[0].Index)
				}
			},
		},
		{
			name:       "两个寄存器成对解析 ABCD 浮点",
			bytes:      []byte{0x3F, 0x80, 0x00, 0x00},
			start:      100,
			wantLen:    2,
			wantHex:    []string{"3F80", "0000"},
			wantAddr:   []int{100, 101},
			wantUint16: []uint16{0x3F80, 0x0000},
			wantInt16:  []int16{0x3F80, 0},
			check: func(t *testing.T, regs []RegisterVal) {
				r := regs[0]
				if !r.HasFloat || r.Float32ABCD != 1.0 || r.Float32ABCDText != "1" {
					t.Fatalf("ABCD 浮点解析异常: %+v", r)
				}
				if r.Uint32ABCD != 0x3F800000 || r.Int32ABCD != 1065353216 {
					t.Fatalf("32 位整型解析异常: %+v", r)
				}
				if regs[1].HasFloat {
					t.Fatalf("第二个寄存器不应再成对解析: %+v", regs[1])
				}
			},
		},
		{
			name:       "CDAB 字交换浮点解析",
			bytes:      []byte{0x00, 0x00, 0x3F, 0x80},
			start:      -1,
			wantLen:    2,
			wantHex:    []string{"0000", "3F80"},
			wantAddr:   []int{0, 0},
			wantUint16: []uint16{0, 0x3F80},
			wantInt16:  []int16{0, 0x3F80},
			check: func(t *testing.T, regs []RegisterVal) {
				r := regs[0]
				if !r.HasFloat || r.Float32CDAB != 1.0 || r.Float32CDABText != "1" {
					t.Fatalf("CDAB 浮点解析异常: %+v", r)
				}
				// ABCD 视角下这是极小次正规数，不应为 NaN/Inf
				if r.Float32ABCDText == "NaN" || r.Float32ABCDText == "+Inf" || r.Float32ABCDText == "-Inf" {
					t.Fatalf("ABCD 浮点不应为非有限值: %+v", r)
				}
			},
		},
		{
			name:       "奇数个字节忽略末尾单字节",
			bytes:      []byte{0x00, 0x01, 0x00, 0x02, 0xFF},
			start:      -1,
			wantLen:    2,
			wantHex:    []string{"0001", "0002"},
			wantAddr:   []int{0, 0},
			wantUint16: []uint16{1, 2},
			wantInt16:  []int16{1, 2},
			check: func(t *testing.T, regs []RegisterVal) {
				if regs[1].HasFloat {
					t.Fatalf("末尾寄存器不应有浮点配对: %+v", regs[1])
				}
			},
		},
		{
			name:       "NaN 置零并保留文本",
			bytes:      []byte{0x7F, 0xC0, 0x00, 0x00},
			start:      -1,
			wantLen:    2,
			wantHex:    []string{"7FC0", "0000"},
			wantAddr:   []int{0, 0},
			wantUint16: []uint16{0x7FC0, 0},
			wantInt16:  []int16{0x7FC0, 0},
			check: func(t *testing.T, regs []RegisterVal) {
				if regs[0].Float32ABCD != 0 || regs[0].Float32ABCDText != "NaN" {
					t.Fatalf("NaN 处理异常: %+v", regs[0])
				}
			},
		},
		{
			name:       "正无穷置零并保留文本",
			bytes:      []byte{0x7F, 0x80, 0x00, 0x00},
			start:      -1,
			wantLen:    2,
			wantHex:    []string{"7F80", "0000"},
			wantAddr:   []int{0, 0},
			wantUint16: []uint16{0x7F80, 0},
			wantInt16:  []int16{0x7F80, 0},
			check: func(t *testing.T, regs []RegisterVal) {
				if regs[0].Float32ABCD != 0 || regs[0].Float32ABCDText != "+Inf" {
					t.Fatalf("+Inf 处理异常: %+v", regs[0])
				}
			},
		},
		{
			name:       "负无穷置零并保留文本",
			bytes:      []byte{0xFF, 0x80, 0x00, 0x00},
			start:      -1,
			wantLen:    2,
			wantHex:    []string{"FF80", "0000"},
			wantAddr:   []int{0, 0},
			wantUint16: []uint16{0xFF80, 0},
			wantInt16:  []int16{-128, 0},
			check: func(t *testing.T, regs []RegisterVal) {
				if regs[0].Float32ABCD != 0 || regs[0].Float32ABCDText != "-Inf" {
					t.Fatalf("-Inf 处理异常: %+v", regs[0])
				}
			},
		},
		{
			name:       "负 Int32 解析",
			bytes:      []byte{0xFF, 0xFF, 0xFF, 0xFE},
			start:      -1,
			wantLen:    2,
			wantHex:    []string{"FFFF", "FFFE"},
			wantAddr:   []int{0, 0},
			wantUint16: []uint16{0xFFFF, 0xFFFE},
			wantInt16:  []int16{-1, -2},
			check: func(t *testing.T, regs []RegisterVal) {
				if regs[0].Uint32ABCD != 4294967294 || regs[0].Int32ABCD != -2 {
					t.Fatalf("负 Int32 解析异常: %+v", regs[0])
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			regs := decodeRegisters(tc.bytes, tc.start)
			if len(regs) != tc.wantLen {
				t.Fatalf("寄存器数量 = %d，期望 %d", len(regs), tc.wantLen)
			}
			for i := range tc.wantHex {
				if regs[i].HexStr != tc.wantHex[i] {
					t.Fatalf("regs[%d].HexStr = %q，期望 %q", i, regs[i].HexStr, tc.wantHex[i])
				}
			}
			for i := range tc.wantAddr {
				if regs[i].Address != tc.wantAddr[i] {
					t.Fatalf("regs[%d].Address = %d，期望 %d", i, regs[i].Address, tc.wantAddr[i])
				}
			}
			for i := range tc.wantUint16 {
				if regs[i].Uint16Val != tc.wantUint16[i] {
					t.Fatalf("regs[%d].Uint16Val = %d，期望 %d", i, regs[i].Uint16Val, tc.wantUint16[i])
				}
			}
			for i := range tc.wantInt16 {
				if regs[i].Int16Val != tc.wantInt16[i] {
					t.Fatalf("regs[%d].Int16Val = %d，期望 %d", i, regs[i].Int16Val, tc.wantInt16[i])
				}
			}
			if tc.check != nil {
				tc.check(t, regs)
			}
		})
	}
}

func TestFormatFloat32SafeTable(t *testing.T) {
	cases := []struct {
		name      string
		input     float32
		wantValue float32
		wantText  string
	}{
		{"NaN", float32(math.NaN()), 0, "NaN"},
		{"正无穷", float32(math.Inf(1)), 0, "+Inf"},
		{"负无穷", float32(math.Inf(-1)), 0, "-Inf"},
		{"普通小数", 1.5, 1.5, "1.5"},
		{"零", 0, 0, "0"},
		{"负数", -2.25, -2.25, "-2.25"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			val, text := formatFloat32Safe(tc.input)
			if val != tc.wantValue || text != tc.wantText {
				t.Fatalf("formatFloat32Safe(%v) = (%v, %q)，期望 (%v, %q)", tc.input, val, text, tc.wantValue, tc.wantText)
			}
		})
	}
}

func TestFunctionNameAndExceptionDescTable(t *testing.T) {
	fnCases := map[int]string{
		1:  "01 (0x01) 读线圈状态",
		2:  "02 (0x02) 读离散输入状态",
		3:  "03 (0x03) 读保持寄存器",
		4:  "04 (0x04) 读输入寄存器",
		5:  "05 (0x05) 写单个线圈",
		6:  "06 (0x06) 写单个保持寄存器",
		15: "15 (0x0F) 写多个线圈",
		16: "16 (0x10) 写多个保持寄存器",
		99: "99 (0x63) 自定义功能码",
	}
	for code, want := range fnCases {
		if got := getFunctionName(code); !strings.Contains(got, want) {
			t.Fatalf("getFunctionName(%d) = %q，期望包含 %q", code, got, want)
		}
	}

	excCases := map[int]string{
		1:    "非法功能码",
		2:    "非法数据地址",
		3:    "非法数据值",
		4:    "从站设备故障",
		5:    "确认",
		6:    "从属设备忙",
		0x7F: "未知异常代码 (0x7F)",
	}
	for code, want := range excCases {
		if got := getExceptionDesc(code); !strings.Contains(got, want) {
			t.Fatalf("getExceptionDesc(%d) = %q，期望包含 %q", code, got, want)
		}
	}
}

func TestParseFrameTable(t *testing.T) {
	type checkFn func(t *testing.T, res *ParseResult)

	cases := []struct {
		name        string
		payload     Payload
		wantErr     string
		wantProto   string
		wantFunc    int
		wantType    string
		wantCRCOK   *bool
		wantWarn    []string
		wantNoWarn  bool
		wantSlave   int
		wantStart   int
		wantQty     int
		wantByteCnt int
		wantRegs    int
		wantCoils   []bool
		check       checkFn
	}{
		{
			name:    "空报文报错",
			payload: Payload{RawHex: "  "},
			wantErr: "请输入待解析的 Modbus 十六进制报文",
		},
		{
			name:    "非法十六进制字符报错",
			payload: Payload{RawHex: "01 ZZ"},
			wantErr: "报文无效",
		},
		{
			name:    "奇数个十六进制字符报错",
			payload: Payload{RawHex: "010"},
			wantErr: "报文无效",
		},
		{
			name:    "不支持的协议类型报错",
			payload: Payload{RawHex: "0102", Protocol: "ascii"},
			wantErr: "不支持的协议类型",
		},
		{
			name:    "RTU 长度不足 4 字节报错",
			payload: Payload{RawHex: "010203", Protocol: "rtu"},
			wantErr: "至少需 4 字节",
		},
		{
			name:    "TCP 长度不足 8 字节报错",
			payload: Payload{RawHex: "000100000002", Protocol: "tcp"},
			wantErr: "至少需 8 字节",
		},
		{
			name:        "TCP 最小合法帧仅含功能码时告警数据域不足",
			payload:     Payload{RawHex: "00 01 00 00 00 02 01 03", Protocol: "TCP"},
			wantProto:   "tcp",
			wantFunc:    3,
			wantType:    "unknown",
			wantSlave:   1,
			wantWarn:    []string{"功能码 0x03 数据域长度为 0 字节"},
			wantByteCnt: 0,
		},
		{
			name:       "TCP 读保持寄存器请求解析",
			payload:    Payload{RawHex: "00010000000601030000000A", Protocol: "tcp"},
			wantProto:  "tcp",
			wantFunc:   3,
			wantType:   "request",
			wantSlave:  1,
			wantStart:  0,
			wantQty:    10,
			wantNoWarn: true,
			check: func(t *testing.T, res *ParseResult) {
				if res.TransID != 1 || res.ProtoID != 0 || res.Length != 6 {
					t.Fatalf("MBAP 字段解析异常: %+v", res)
				}
			},
		},
		{
			name:      "TCP 协议标识非 0 且长度不符时告警",
			payload:   Payload{RawHex: "00 01 00 01 00 63 01 03 00 00 00 0A", Protocol: "tcp"},
			wantProto: "tcp",
			wantFunc:  3,
			wantType:  "request",
			wantSlave: 1,
			wantStart: 0,
			wantQty:   10,
			wantWarn:  []string{"ProtoID", "MBAP 长度字段"},
		},
		{
			name:       "RTU 读保持寄存器请求解析且 CRC 正确",
			payload:    Payload{RawHex: rtuHex(0x01, 0x03, 0x00, 0x00, 0x00, 0x0A), Protocol: "rtu"},
			wantProto:  "rtu",
			wantFunc:   3,
			wantType:   "request",
			wantCRCOK:  boolPtr(true),
			wantSlave:  1,
			wantStart:  0,
			wantQty:    10,
			wantNoWarn: true,
			check: func(t *testing.T, res *ParseResult) {
				if !strings.HasPrefix(res.RawHex, "01 03 00 00 00 0A ") {
					t.Fatalf("RawHex 未按空格格式化: %q", res.RawHex)
				}
				if res.HasCRC != true || res.CalculatedCRC != res.ReceivedCRC {
					t.Fatalf("CRC 字段不一致: %+v", res)
				}
			},
		},
		{
			name:      "RTU CRC 错误标记 CRCOk=false",
			payload:   Payload{RawHex: "01 03 00 00 00 0A 00 00", Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  3,
			wantType:  "request",
			wantCRCOK: boolPtr(false),
			wantSlave: 1,
			wantStart: 0,
			wantQty:   10,
		},
		{
			name:       "RTU 异常响应解析",
			payload:    Payload{RawHex: rtuHex(0x01, 0x83, 0x02), Protocol: "rtu"},
			wantProto:  "rtu",
			wantFunc:   0x83,
			wantType:   "exception",
			wantCRCOK:  boolPtr(true),
			wantSlave:  1,
			wantNoWarn: true,
			check: func(t *testing.T, res *ParseResult) {
				if !res.IsException || !strings.Contains(res.FunctionName, "异常响应") {
					t.Fatalf("异常响应标记异常: %+v", res)
				}
				if !strings.Contains(res.ExceptionMsg, "非法数据地址") {
					t.Fatalf("异常原因解析异常: %q", res.ExceptionMsg)
				}
			},
		},
		{
			name:      "RTU 异常响应多出字节时告警",
			payload:   Payload{RawHex: rtuHex(0x01, 0x83, 0x02, 0x00), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  0x83,
			wantType:  "exception",
			wantCRCOK: boolPtr(true),
			wantSlave: 1,
			wantWarn:  []string{"异常响应 PDU 应为 2 字节"},
		},
		{
			name:      "RTU 异常响应缺少异常码",
			payload:   Payload{RawHex: rtuHex(0x01, 0x83), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  0x83,
			wantType:  "exception",
			wantCRCOK: boolPtr(true),
			wantSlave: 1,
			check: func(t *testing.T, res *ParseResult) {
				if !strings.Contains(res.ExceptionMsg, "缺少异常码") {
					t.Fatalf("缺少异常码提示缺失: %q", res.ExceptionMsg)
				}
			},
		},
		{
			name:        "功能码 01 响应解析线圈位",
			payload:     Payload{RawHex: rtuHex(0x01, 0x01, 0x01, 0x05), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    1,
			wantType:    "response",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantByteCnt: 1,
			wantCoils:   []bool{true, false, true, false, false, false, false, false},
		},
		{
			name:      "功能码 01 请求解析起始地址与数量",
			payload:   Payload{RawHex: rtuHex(0x02, 0x01, 0x00, 0x10, 0x00, 0x08), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  1,
			wantType:  "request",
			wantCRCOK: boolPtr(true),
			wantSlave: 2,
			wantStart: 16,
			wantQty:   8,
		},
		{
			name:      "功能码 01 数据域长度不匹配时标记 unknown 并告警",
			payload:   Payload{RawHex: rtuHex(0x01, 0x01, 0x02, 0x03), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  1,
			wantType:  "unknown",
			wantCRCOK: boolPtr(true),
			wantSlave: 1,
			wantWarn:  []string{"无法匹配请求(4字节)或响应(1+ByteCount)"},
		},
		{
			name:        "功能码 03 响应解析 32 位浮点寄存器",
			payload:     Payload{RawHex: rtuHex(0x01, 0x03, 0x04, 0x3F, 0x80, 0x00, 0x00), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    3,
			wantType:    "response",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantByteCnt: 4,
			wantRegs:    2,
			wantNoWarn:  true,
			check: func(t *testing.T, res *ParseResult) {
				if res.Registers[0].Float32ABCD != 1.0 || !res.Registers[0].HasFloat {
					t.Fatalf("浮点寄存器解析异常: %+v", res.Registers[0])
				}
			},
		},
		{
			name:        "功能码 03 响应字节数为奇数时告警并忽略末尾字节",
			payload:     Payload{RawHex: rtuHex(0x01, 0x03, 0x03, 0x00, 0x01, 0x00), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    3,
			wantType:    "response",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantByteCnt: 3,
			wantRegs:    1,
			wantWarn:    []string{"不为偶数"},
		},
		{
			name:       "功能码 05 写单线圈 ON",
			payload:    Payload{RawHex: rtuHex(0x01, 0x05, 0x00, 0x10, 0xFF, 0x00), Protocol: "rtu"},
			wantProto:  "rtu",
			wantFunc:   5,
			wantType:   "request/response",
			wantCRCOK:  boolPtr(true),
			wantSlave:  1,
			wantStart:  16,
			wantQty:    1,
			wantCoils:  []bool{true},
			wantNoWarn: true,
		},
		{
			name:      "功能码 05 线圈值非标准时告警",
			payload:   Payload{RawHex: rtuHex(0x01, 0x05, 0x00, 0x10, 0x12, 0x34), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  5,
			wantType:  "request/response",
			wantCRCOK: boolPtr(true),
			wantSlave: 1,
			wantStart: 16,
			wantQty:   1,
			wantCoils: []bool{false},
			wantWarn:  []string{"写单个线圈值通常为 0xFF00"},
		},
		{
			name:       "功能码 06 写单寄存器解析",
			payload:    Payload{RawHex: rtuHex(0x01, 0x06, 0x00, 0x01, 0x00, 0x2A), Protocol: "rtu"},
			wantProto:  "rtu",
			wantFunc:   6,
			wantType:   "request/response",
			wantCRCOK:  boolPtr(true),
			wantSlave:  1,
			wantStart:  1,
			wantQty:    1,
			wantRegs:   1,
			wantNoWarn: true,
			check: func(t *testing.T, res *ParseResult) {
				if res.Registers[0].Uint16Val != 42 || res.Registers[0].Address != 1 {
					t.Fatalf("写单寄存器解析异常: %+v", res.Registers[0])
				}
			},
		},
		{
			name:      "功能码 06 数据域长度错误时告警",
			payload:   Payload{RawHex: rtuHex(0x01, 0x06, 0x00, 0x01), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  6,
			wantType:  "unknown",
			wantCRCOK: boolPtr(true),
			wantSlave: 1,
			wantWarn:  []string{"功能码 0x06 数据域应为 4 字节"},
		},
		{
			name:        "功能码 15 写多线圈按位展开",
			payload:     Payload{RawHex: rtuHex(0x01, 0x0F, 0x00, 0x00, 0x00, 0x0A, 0x02, 0xCD, 0x01), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    15,
			wantType:    "request",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantStart:   0,
			wantQty:     10,
			wantByteCnt: 2,
			wantCoils:   []bool{true, false, true, true, false, false, true, true, true, false},
			wantNoWarn:  true,
		},
		{
			name:        "功能码 15 ByteCount 与线圈数不符时告警并截断",
			payload:     Payload{RawHex: rtuHex(0x01, 0x0F, 0x00, 0x00, 0x00, 0x0A, 0x01, 0xCD), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    15,
			wantType:    "request",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantStart:   0,
			wantQty:     10,
			wantByteCnt: 1,
			wantCoils:   []bool{true, false, true, true, false, false, true, true},
			wantWarn:    []string{"10 个线圈应占 2 字节"},
		},
		{
			name:        "功能码 16 写多寄存器解析",
			payload:     Payload{RawHex: rtuHex(0x01, 0x10, 0x00, 0x01, 0x00, 0x02, 0x04, 0x00, 0x0A, 0x00, 0x14), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    16,
			wantType:    "request",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantStart:   1,
			wantQty:     2,
			wantByteCnt: 4,
			wantRegs:    2,
			wantNoWarn:  true,
			check: func(t *testing.T, res *ParseResult) {
				if res.Registers[0].Uint16Val != 10 || res.Registers[1].Uint16Val != 20 {
					t.Fatalf("写多寄存器数值异常: %+v", res.Registers)
				}
				if res.Registers[0].Address != 1 || res.Registers[1].Address != 2 {
					t.Fatalf("写多寄存器地址异常: %+v", res.Registers)
				}
			},
		},
		{
			name:        "功能码 16 ByteCount 与数据不符时告警",
			payload:     Payload{RawHex: rtuHex(0x01, 0x10, 0x00, 0x00, 0x00, 0x02, 0x02), Protocol: "rtu"},
			wantProto:   "rtu",
			wantFunc:    16,
			wantType:    "request",
			wantCRCOK:   boolPtr(true),
			wantSlave:   1,
			wantStart:   0,
			wantQty:     2,
			wantByteCnt: 2,
			wantWarn:    []string{"写入 ByteCount 声明为 2 字节", "2 个寄存器应占 4 字节"},
		},
		{
			name:       "功能码 16 响应仅含起始地址与数量",
			payload:    Payload{RawHex: rtuHex(0x01, 0x10, 0x00, 0x00, 0x00, 0x02), Protocol: "rtu"},
			wantProto:  "rtu",
			wantFunc:   16,
			wantType:   "response",
			wantCRCOK:  boolPtr(true),
			wantSlave:  1,
			wantStart:  0,
			wantQty:    2,
			wantNoWarn: true,
		},
		{
			name:      "未知功能码标记 unknown",
			payload:   Payload{RawHex: rtuHex(0x01, 0x45, 0x00), Protocol: "rtu"},
			wantProto: "rtu",
			wantFunc:  0x45,
			wantType:  "unknown",
			wantCRCOK: boolPtr(true),
			wantSlave: 1,
			check: func(t *testing.T, res *ParseResult) {
				if !strings.Contains(res.FunctionName, "自定义功能码") {
					t.Fatalf("未知功能码名称异常: %q", res.FunctionName)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := parseFrame(tc.payload)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("期望 error 包含 %q，实际 err=%v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseFrame 不应返回 error: %v", err)
			}
			if tc.wantProto != "" && res.Protocol != tc.wantProto {
				t.Fatalf("Protocol = %q，期望 %q", res.Protocol, tc.wantProto)
			}
			if tc.wantFunc != 0 && res.FunctionCode != tc.wantFunc {
				t.Fatalf("FunctionCode = %d，期望 %d", res.FunctionCode, tc.wantFunc)
			}
			if tc.wantType != "" && res.FrameType != tc.wantType {
				t.Fatalf("FrameType = %q，期望 %q（Warnings=%v）", res.FrameType, tc.wantType, res.Warnings)
			}
			if tc.wantCRCOK != nil && res.CRCOk != *tc.wantCRCOK {
				t.Fatalf("CRCOk = %v，期望 %v", res.CRCOk, *tc.wantCRCOK)
			}
			if tc.wantSlave != 0 && res.SlaveID != tc.wantSlave {
				t.Fatalf("SlaveID = %d，期望 %d", res.SlaveID, tc.wantSlave)
			}
			if tc.wantStart != 0 && res.StartAddress != tc.wantStart {
				t.Fatalf("StartAddress = %d，期望 %d", res.StartAddress, tc.wantStart)
			}
			if tc.wantQty != 0 && res.Quantity != tc.wantQty {
				t.Fatalf("Quantity = %d，期望 %d", res.Quantity, tc.wantQty)
			}
			if tc.wantByteCnt != 0 && res.ByteCount != tc.wantByteCnt {
				t.Fatalf("ByteCount = %d，期望 %d", res.ByteCount, tc.wantByteCnt)
			}
			if tc.wantRegs != 0 && len(res.Registers) != tc.wantRegs {
				t.Fatalf("Registers 数量 = %d，期望 %d", len(res.Registers), tc.wantRegs)
			}
			if tc.wantCoils != nil {
				if len(res.Coils) != len(tc.wantCoils) {
					t.Fatalf("Coils 数量 = %d，期望 %d（%v）", len(res.Coils), len(tc.wantCoils), res.Coils)
				}
				for i := range tc.wantCoils {
					if res.Coils[i] != tc.wantCoils[i] {
						t.Fatalf("Coils[%d] = %v，期望 %v（完整=%v）", i, res.Coils[i], tc.wantCoils[i], res.Coils)
					}
				}
			}
			for _, want := range tc.wantWarn {
				if !containsSub(res.Warnings, want) {
					t.Fatalf("Warnings 缺少 %q，实际 %v", want, res.Warnings)
				}
			}
			if tc.wantNoWarn && len(res.Warnings) > 0 {
				t.Fatalf("不应产生告警，实际 %v", res.Warnings)
			}
			if tc.check != nil {
				tc.check(t, res)
			}
		})
	}
}

func boolPtr(v bool) *bool { return &v }
