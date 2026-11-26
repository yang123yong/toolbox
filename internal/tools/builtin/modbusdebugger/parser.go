// parser.go: Modbus RTU / TCP 双向报文解析、功能码拆解与异常诊断引擎
package modbusdebugger

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
)

// parseFrame 解析 Modbus 报文
func parseFrame(payload Payload) (*ParseResult, error) {
	clean, err := CleanHex(payload.RawHex)
	if err != nil {
		return nil, fmt.Errorf("报文无效: %w", err)
	}
	if clean == "" {
		return nil, errors.New("请输入待解析的 Modbus 十六进制报文")
	}
	rawBytes, err := hex.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("十六进制解析失败: %w", err)
	}

	proto := strings.ToLower(strings.TrimSpace(payload.Protocol))
	if proto == "" {
		proto = "rtu"
	}
	if proto != "rtu" && proto != "tcp" {
		return nil, fmt.Errorf("不支持的协议类型 %q（仅支持 rtu 或 tcp）", payload.Protocol)
	}

	res := &ParseResult{
		Protocol: proto,
		RawHex:   formatHexWithSpace(clean),
	}

	var pdu []byte
	var slaveID int

	if proto == "tcp" {
		// TCP 报文 MBAP: 7 字节 [TransID 2B] [ProtoID 2B] [Length 2B] [UnitID 1B]
		if len(rawBytes) < 8 {
			return nil, errors.New("Modbus TCP 报文长度至少需 8 字节")
		}
		res.TransID = int(binary.BigEndian.Uint16(rawBytes[0:2]))
		res.ProtoID = int(binary.BigEndian.Uint16(rawBytes[2:4]))
		res.Length = int(binary.BigEndian.Uint16(rawBytes[4:6]))
		slaveID = int(rawBytes[6])
		res.SlaveID = slaveID
		pdu = rawBytes[7:]

		if res.ProtoID != 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("MBAP 协议标识 (ProtoID) 非 0（当前: 0x%04X）", res.ProtoID))
		}
		actualFollow := len(rawBytes) - 6
		if res.Length != actualFollow {
			res.Warnings = append(res.Warnings, fmt.Sprintf("MBAP 长度字段声明后续 %d 字节，实际报文中为 %d 字节", res.Length, actualFollow))
		}
	} else {
		// RTU: [SlaveID 1B] [PDU...] [CRC 2B]
		if len(rawBytes) < 4 {
			return nil, errors.New("Modbus RTU 报文长度至少需 4 字节")
		}
		slaveID = int(rawBytes[0])
		res.SlaveID = slaveID

		// CRC 校验
		res.HasCRC = true
		payloadLen := len(rawBytes) - 2
		dataWithoutCRC := rawBytes[:payloadLen]
		expectedCRC := ModbusCRC16(dataWithoutCRC)
		recvCRC := binary.LittleEndian.Uint16(rawBytes[payloadLen:])

		res.CalculatedCRC = fmt.Sprintf("%02X %02X", byte(expectedCRC&0xFF), byte(expectedCRC>>8))
		res.ReceivedCRC = fmt.Sprintf("%02X %02X", rawBytes[payloadLen], rawBytes[payloadLen+1])
		res.CRCOk = (expectedCRC == recvCRC)

		pdu = rawBytes[1:payloadLen]
	}

	if len(pdu) == 0 {
		return nil, errors.New("PDU 数据域为空")
	}

	funcCode := int(pdu[0])
	res.FunctionCode = funcCode
	res.FunctionName = getFunctionName(funcCode)

	// 检查是否为异常响应帧 (功能码最高位为 1，即 funcCode >= 0x80)
	if funcCode >= 0x80 {
		res.IsException = true
		res.FrameType = "exception"
		baseCode := funcCode - 0x80
		res.FunctionName = fmt.Sprintf("%s (异常响应)", getFunctionName(baseCode))
		if len(pdu) >= 2 {
			excCode := int(pdu[1])
			res.ExceptionMsg = fmt.Sprintf("异常码 0x%02X: %s", excCode, getExceptionDesc(excCode))
			if len(pdu) > 2 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("异常响应 PDU 应为 2 字节，实际为 %d 字节", len(pdu)))
			}
		} else {
			res.ExceptionMsg = "异常响应缺少异常码字节"
		}
		return res, nil
	}

	data := pdu[1:]
	res.DataHex = strings.ToUpper(hex.EncodeToString(data))

	// 解析常见功能码
	switch funcCode {
	case 1, 2: // 读线圈 / 离散输入
		if len(data) >= 1 && len(data) == int(data[0])+1 {
			res.FrameType = "response"
			res.ByteCount = int(data[0])
			byteData := data[1:]
			for _, b := range byteData {
				for bit := 0; bit < 8; bit++ {
					res.Coils = append(res.Coils, ((b>>bit)&1) == 1)
				}
			}
		} else if len(data) == 4 {
			res.FrameType = "request"
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
		} else {
			res.FrameType = "unknown"
			res.Warnings = append(res.Warnings, fmt.Sprintf("功能码 0x%02X 数据域长度为 %d 字节，无法匹配请求(4字节)或响应(1+ByteCount)", funcCode, len(data)))
		}

	case 3, 4: // 读保持寄存器 / 输入寄存器
		if len(data) >= 1 && len(data) == int(data[0])+1 {
			res.FrameType = "response"
			byteCount := int(data[0])
			res.ByteCount = byteCount
			regBytes := data[1:]
			if len(regBytes)%2 != 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("寄存器响应字节数 (%d) 不为偶数，末尾字节已忽略", len(regBytes)))
			}
			res.Registers = decodeRegisters(regBytes, -1)
		} else if len(data) == 4 {
			res.FrameType = "request"
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
		} else {
			res.FrameType = "unknown"
			res.Warnings = append(res.Warnings, fmt.Sprintf("功能码 0x%02X 数据域长度为 %d 字节，无法匹配请求(4字节)或响应(1+ByteCount)", funcCode, len(data)))
		}

	case 5, 6: // 写单个线圈 / 保持寄存器
		if len(data) == 4 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			val := binary.BigEndian.Uint16(data[2:4])
			res.Quantity = 1
			res.FrameType = "request/response"
			if funcCode == 5 {
				coilState := (val == 0xFF00)
				if val != 0xFF00 && val != 0x0000 {
					res.Warnings = append(res.Warnings, fmt.Sprintf("写单个线圈值通常为 0xFF00 (ON) 或 0x0000 (OFF)，当前为 0x%04X", val))
				}
				res.Coils = []bool{coilState}
			} else {
				res.Registers = decodeRegisters(data[2:4], res.StartAddress)
			}
		} else {
			res.FrameType = "unknown"
			res.Warnings = append(res.Warnings, fmt.Sprintf("功能码 0x%02X 数据域应为 4 字节，实际为 %d 字节", funcCode, len(data)))
		}

	case 15, 16: // 写多个线圈 / 写多个寄存器
		if len(data) >= 5 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
			res.ByteCount = int(data[4])
			res.FrameType = "request"
			payloadBytes := data[5:]
			if len(payloadBytes) != res.ByteCount {
				res.Warnings = append(res.Warnings, fmt.Sprintf("写入 ByteCount 声明为 %d 字节，实际后续数据为 %d 字节", res.ByteCount, len(payloadBytes)))
			}
			if funcCode == 15 {
				expectedBytes := (res.Quantity + 7) / 8
				if res.ByteCount != expectedBytes {
					res.Warnings = append(res.Warnings, fmt.Sprintf("%d 个线圈应占 %d 字节，当前 ByteCount=%d", res.Quantity, expectedBytes, res.ByteCount))
				}
				limit := res.Quantity
				if limit > len(payloadBytes)*8 {
					limit = len(payloadBytes) * 8
				}
				for idx := 0; idx < limit; idx++ {
					b := payloadBytes[idx/8]
					res.Coils = append(res.Coils, ((b>>uint(idx%8))&1) == 1)
				}
			} else {
				expectedBytes := res.Quantity * 2
				if res.ByteCount != expectedBytes {
					res.Warnings = append(res.Warnings, fmt.Sprintf("%d 个寄存器应占 %d 字节，当前 ByteCount=%d", res.Quantity, expectedBytes, res.ByteCount))
				}
				res.Registers = decodeRegisters(payloadBytes, res.StartAddress)
			}
		} else if len(data) == 4 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
			res.FrameType = "response"
		} else {
			res.FrameType = "unknown"
			res.Warnings = append(res.Warnings, fmt.Sprintf("功能码 0x%02X 数据域长度为 %d 字节，格式不完整", funcCode, len(data)))
		}

	default:
		res.FrameType = "unknown"
	}

	return res, nil
}

// formatFloat32Safe 返回安全的浮点数字段与可序列化数值（NaN/±Inf 置 0 避免 JSON 序列化失败）
func formatFloat32Safe(f float32) (float32, string) {
	f64 := float64(f)
	switch {
	case math.IsNaN(f64):
		return 0, "NaN"
	case math.IsInf(f64, 1):
		return 0, "+Inf"
	case math.IsInf(f64, -1):
		return 0, "-Inf"
	default:
		return f, fmt.Sprintf("%.6g", f)
	}
}

func decodeRegisters(regBytes []byte, startAddress int) []RegisterVal {
	numRegs := len(regBytes) / 2
	out := make([]RegisterVal, 0, numRegs)
	for i := 0; i < numRegs; i++ {
		u16 := binary.BigEndian.Uint16(regBytes[i*2 : i*2+2])
		addr := 0
		if startAddress >= 0 {
			addr = startAddress + i
		}
		item := RegisterVal{
			Index:     i + 1,
			Address:   addr,
			HexStr:    fmt.Sprintf("%04X", u16),
			Uint16Val: u16,
			Int16Val:  int16(u16),
			BinaryStr: fmt.Sprintf("%016b", u16),
		}

		if i%2 == 0 && i+1 < numRegs {
			fourBytes := regBytes[i*2 : i*2+4]
			bitsABCD := binary.BigEndian.Uint32(fourBytes)
			fABCD := math.Float32frombits(bitsABCD)
			safeABCD, textABCD := formatFloat32Safe(fABCD)

			cdabBytes := []byte{fourBytes[2], fourBytes[3], fourBytes[0], fourBytes[1]}
			bitsCDAB := binary.BigEndian.Uint32(cdabBytes)
			fCDAB := math.Float32frombits(bitsCDAB)
			safeCDAB, textCDAB := formatFloat32Safe(fCDAB)

			item.Uint32ABCD = bitsABCD
			item.Int32ABCD = int32(bitsABCD)
			item.Float32ABCD = safeABCD
			item.Float32CDAB = safeCDAB
			item.Float32ABCDText = textABCD
			item.Float32CDABText = textCDAB
			item.HasFloat = true
		}

		out = append(out, item)
	}
	return out
}

func getFunctionName(code int) string {
	switch code {
	case 1:
		return "01 (0x01) 读线圈状态 (Read Coils)"
	case 2:
		return "02 (0x02) 读离散输入状态 (Read Discrete Inputs)"
	case 3:
		return "03 (0x03) 读保持寄存器 (Read Holding Registers)"
	case 4:
		return "04 (0x04) 读输入寄存器 (Read Input Registers)"
	case 5:
		return "05 (0x05) 写单个线圈 (Write Single Coil)"
	case 6:
		return "06 (0x06) 写单个保持寄存器 (Write Single Register)"
	case 15:
		return "15 (0x0F) 写多个线圈 (Write Multiple Coils)"
	case 16:
		return "16 (0x10) 写多个保持寄存器 (Write Multiple Registers)"
	default:
		return fmt.Sprintf("%02d (0x%02X) 自定义功能码", code, code)
	}
}

func getExceptionDesc(code int) string {
	switch code {
	case 1:
		return "非法功能码 (Illegal Function) - 从站不支持该功能码"
	case 2:
		return "非法数据地址 (Illegal Data Address) - 寄存器或线圈地址越界"
	case 3:
		return "非法数据值 (Illegal Data Value) - 数量超限或数据格式错误"
	case 4:
		return "从站设备故障 (Slave Device Failure) - 执行命令时从机发生内部不可恢复错误"
	case 5:
		return "确认 (Acknowledge) - 请求已被接受正在处理"
	case 6:
		return "从属设备忙 (Slave Device Busy) - 从站正在执行长耗时程序无法响应"
	default:
		return fmt.Sprintf("未知异常代码 (0x%02X)", code)
	}
}
