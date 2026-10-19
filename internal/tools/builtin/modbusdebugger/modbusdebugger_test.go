// modbusdebugger_test.go: Modbus 报文解析、指令组装与 CRC-16 单元测试集合
package modbusdebugger

import (
	"context"
	"encoding/hex"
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
