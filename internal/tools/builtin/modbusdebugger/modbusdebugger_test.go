// modbusdebugger_test.go: Modbus 报文解析、指令组装与 CRC-16 单元测试集合
package modbusdebugger

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func TestModbusCRC16Standard(t *testing.T) {
	// Standard Modbus request: 01 03 00 00 00 02
	// Wire frame: 01 03 00 00 00 02 C4 0B (C4 is low byte, 0B is high byte)
	data, _ := hex.DecodeString("010300000002")
	crc := ModbusCRC16(data)
	if crc != 0x0BC4 {
		t.Fatalf("expected CRC uint16 0x0BC4, got 0x%04X", crc)
	}
	low := byte(crc & 0xFF)
	high := byte(crc >> 8)
	if low != 0xC4 || high != 0x0B {
		t.Fatalf("expected low 0xC4, high 0x0B, got low=0x%02X, high=0x%02X", low, high)
	}

	// 01 06 00 01 00 17 -> CRC uint16 0x0498 (low=0x98, high=0x04)
	data2, _ := hex.DecodeString("010600010017")
	crc2 := ModbusCRC16(data2)
	if crc2 != 0x0498 {
		t.Fatalf("expected CRC 0x0498, got 0x%04X", crc2)
	}
}

func TestParseRTUResponseRegisters(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// Calculate correct CRC for: 01 03 04 01 02 03 04
	data, _ := hex.DecodeString("01030401020304")
	crc := ModbusCRC16(data)
	// Build packet: 01 03 04 01 02 03 04 + low byte + high byte
	packet := append(data, byte(crc&0xFF), byte(crc>>8))
	hexStr := hex.EncodeToString(packet)

	payload := `{"action":"parse","rawHex":"` + hexStr + `","protocol":"rtu"}`
	res, err := tool.Run(ctx, payload)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	parseRes, ok := res.(*ParseResult)
	if !ok {
		t.Fatalf("expected *ParseResult, got %T", res)
	}

	if parseRes.SlaveID != 1 {
		t.Errorf("expected SlaveID 1, got %d", parseRes.SlaveID)
	}
	if parseRes.FunctionCode != 3 {
		t.Errorf("expected FunctionCode 3, got %d", parseRes.FunctionCode)
	}
	if !parseRes.CRCOk {
		t.Errorf("expected CRC to be OK")
	}
	if len(parseRes.Registers) != 2 {
		t.Fatalf("expected 2 registers, got %d", len(parseRes.Registers))
	}
	if parseRes.Registers[0].Uint16Val != 0x0102 {
		t.Errorf("expected Reg1 uint16 258, got %d", parseRes.Registers[0].Uint16Val)
	}
	if parseRes.Registers[1].Uint16Val != 0x0304 {
		t.Errorf("expected Reg2 uint16 772, got %d", parseRes.Registers[1].Uint16Val)
	}
}

func TestParseRTUException(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 01 83 02 C0 F1 -> Slave 1, Func 0x83 (Exception to 03), Code 02 (Illegal Data Address), CRC C0F1
	payload := `{"action":"parse","rawHex":"01 83 02 C0 F1","protocol":"rtu"}`
	res, err := tool.Run(ctx, payload)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	parseRes, ok := res.(*ParseResult)
	if !ok {
		t.Fatalf("expected *ParseResult, got %T", res)
	}

	if !parseRes.IsException {
		t.Errorf("expected IsException to be true")
	}
	if !parseRes.CRCOk {
		t.Errorf("expected CRC to be OK, got %s vs %s", parseRes.CalculatedCRC, parseRes.ReceivedCRC)
	}
	if !strings.Contains(parseRes.ExceptionMsg, "非法数据地址") {
		t.Errorf("expected exception msg to contain '非法数据地址', got %s", parseRes.ExceptionMsg)
	}
}

func TestBuildRTUFrame(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// Build: Slave 1, Func 3, Start 0, Count 10 -> 01 03 00 00 00 0A C5 CD
	payload := `{"action":"build","protocol":"rtu","slaveId":1,"functionCode":3,"startAddress":0,"count":10}`
	res, err := tool.Run(ctx, payload)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	buildRes, ok := res.(*BuildResult)
	if !ok {
		t.Fatalf("expected *BuildResult, got %T", res)
	}

	expectedHex := "01 03 00 00 00 0A C5 CD"
	if buildRes.HexStr != expectedHex {
		t.Errorf("expected %q, got %q", expectedHex, buildRes.HexStr)
	}
}

func TestCalculateCRC(t *testing.T) {
	tool := New()
	ctx := context.Background()

	payload := `{"action":"crc","rawHex":"01 03 00 00 00 02"}`
	res, err := tool.Run(ctx, payload)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	crcRes, ok := res.(*CRCResult)
	if !ok {
		t.Fatalf("expected *CRCResult, got %T", res)
	}

	if crcRes.CRCLow != "C4" || crcRes.CRCHigh != "0B" {
		t.Errorf("expected C4 0B, got low=%s high=%s", crcRes.CRCLow, crcRes.CRCHigh)
	}
}

func TestBuildValidationAndFC15(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// 非法参数必须明确报错
	invalidPayloads := []string{
		`{"action":"build","protocol":"rtu","slaveId":248,"functionCode":3,"startAddress":0,"count":2}`,
		`{"action":"build","protocol":"rtu","slaveId":1,"functionCode":3,"startAddress":0,"count":126}`,
		`{"action":"build","protocol":"rtu","slaveId":1,"functionCode":5,"startAddress":0,"writeValues":"invalid_coil"}`,
		`{"action":"build","protocol":"rtu","slaveId":1,"functionCode":6,"startAddress":0,"writeValues":"abcxyz"}`,
		`{"action":"build","protocol":"rtu","slaveId":1,"functionCode":16,"startAddress":0,"writeValues":"010203"}`,
	}
	for _, p := range invalidPayloads {
		if _, err := tool.Run(ctx, p); err == nil {
			t.Fatalf("expected error for invalid payload: %s", p)
		}
	}

	// FC 05 大小写不敏感 0xff00 与 OFF
	res05, err := tool.Run(ctx, `{"action":"build","protocol":"rtu","slaveId":1,"functionCode":5,"startAddress":0,"writeValues":"0xff00"}`)
	if err != nil {
		t.Fatalf("FC 05 valid failed: %v", err)
	}
	if got := res05.(*BuildResult).HexStr; got != "01 05 00 00 FF 00 8C 3A" {
		t.Fatalf("FC 05 hex got %q", got)
	}

	// FC 15 写多个线圈: 1,0,1,1 -> 0b1101 = 0x0D
	res15, err := tool.Run(ctx, `{"action":"build","protocol":"rtu","slaveId":1,"functionCode":15,"startAddress":0,"count":4,"writeValues":"1,0,1,1"}`)
	if err != nil {
		t.Fatalf("FC 15 failed: %v", err)
	}
	b15 := res15.(*BuildResult)
	if !strings.HasPrefix(b15.HexStr, "01 0F 00 00 00 04 01 0D ") {
		t.Fatalf("FC 15 unexpected hex: %q", b15.HexStr)
	}

	// FC 06 写入值：带前导 0 的输入按十进制解析（010 -> 0x000A），显式 0x 前缀才按十六进制（0x0010 -> 0x0010）
	res06Dec, err := tool.Run(ctx, `{"action":"build","protocol":"rtu","slaveId":1,"functionCode":6,"startAddress":0,"writeValues":"010"}`)
	if err != nil {
		t.Fatalf("FC 06 decimal with leading zero failed: %v", err)
	}
	if got := res06Dec.(*BuildResult).HexStr; !strings.HasPrefix(got, "01 06 00 00 00 0A ") {
		t.Fatalf("FC 06 leading-zero decimal should be 0x000A, got %q", got)
	}
	res06Hex, err := tool.Run(ctx, `{"action":"build","protocol":"rtu","slaveId":1,"functionCode":6,"startAddress":0,"writeValues":"0x0010"}`)
	if err != nil {
		t.Fatalf("FC 06 hex prefix failed: %v", err)
	}
	if got := res06Hex.(*BuildResult).HexStr; !strings.HasPrefix(got, "01 06 00 00 00 10 ") {
		t.Fatalf("FC 06 0x0010 should be 0x0010, got %q", got)
	}

	// TCP TransID=0 不得被强行篡改为 1
	resTCP, err := tool.Run(ctx, `{"action":"build","protocol":"tcp","slaveId":1,"functionCode":3,"startAddress":0,"count":2,"transId":0}`)
	if err != nil {
		t.Fatalf("TCP build transId=0 failed: %v", err)
	}
	if !strings.HasPrefix(resTCP.(*BuildResult).HexStr, "00 00 00 00 00 06 01 03") {
		t.Fatalf("expected transId=0 preserved, got %q", resTCP.(*BuildResult).HexStr)
	}
}

func TestParseNaNFloatJSONSafeAndMBAPWarnings(t *testing.T) {
	tool := New()
	ctx := context.Background()

	// FC 03 响应包含 0xFF 0xFF 0xFF 0xFF (float32 NaN)，必须可正常 JSON 序列化而不崩溃
	data, _ := hex.DecodeString("010304FFFFFFFF")
	crc := ModbusCRC16(data)
	pkt := append(data, byte(crc&0xFF), byte(crc>>8))
	res, err := tool.Run(ctx, `{"action":"parse","protocol":"rtu","rawHex":"`+hex.EncodeToString(pkt)+`"}`)
	if err != nil {
		t.Fatalf("parse NaN registers failed: %v", err)
	}
	pr := res.(*ParseResult)
	if len(pr.Registers) != 2 || pr.Registers[0].Float32ABCDText != "NaN" {
		t.Fatalf("expected NaN text label, got %+v", pr.Registers)
	}
	if _, jerr := json.Marshal(pr); jerr != nil {
		t.Fatalf("json.Marshal failed on NaN register result: %v", jerr)
	}

	// FC 15 请求帧应解析出 Coils
	res15, err := tool.Run(ctx, `{"action":"parse","protocol":"rtu","rawHex":"01 0F 00 00 00 04 01 0D AE 07"}`)
	if err != nil {
		t.Fatalf("parse FC15 failed: %v", err)
	}
	pr15 := res15.(*ParseResult)
	if len(pr15.Coils) != 4 || !pr15.Coils[0] || pr15.Coils[1] || !pr15.Coils[2] || !pr15.Coils[3] {
		t.Fatalf("unexpected FC15 parsed coils: %+v", pr15.Coils)
	}

	// TCP MBAP Length 与实际不符时应产生告警
	resTCP, err := tool.Run(ctx, `{"action":"parse","protocol":"tcp","rawHex":"00 01 00 01 00 09 01 03 00 00 00 02"}`)
	if err != nil {
		t.Fatalf("parse TCP MBAP failed: %v", err)
	}
	if len(resTCP.(*ParseResult).Warnings) < 2 {
		t.Fatalf("expected MBAP protoId + length warnings, got %+v", resTCP.(*ParseResult).Warnings)
	}
}

func TestCRCAndCleanHexValidation(t *testing.T) {
	tool := New()
	ctx := context.Background()

	if _, err := tool.Run(ctx, `{"action":"crc","rawHex":"ZZ 01"}`); err == nil {
		t.Fatal("expected error for non-hex characters")
	}
	if _, err := tool.Run(ctx, `{"action":"crc","rawHex":"   "}`); err == nil {
		t.Fatal("expected error for empty crc input")
	}
}
