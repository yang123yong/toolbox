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
	rawBytes, err := hex.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("十六进制解析失败: %w", err)
	}

	proto := strings.ToLower(strings.TrimSpace(payload.Protocol))
	if proto == "" {
		proto = "rtu"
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
		}
		return res, nil
	}

	data := pdu[1:]
	res.DataHex = hex.EncodeToString(data)

	// 解析常见功能码
	switch funcCode {
	case 1, 2: // 读线圈 / 离散输入
		if len(data) >= 1 && len(data) == int(data[0])+1 {
			// 响应帧: [字节数 1B] [线圈位数据...]
			res.FrameType = "response"
			res.ByteCount = int(data[0])
			byteData := data[1:]
			for _, b := range byteData {
				for bit := 0; bit < 8; bit++ {
					res.Coils = append(res.Coils, ((b>>bit)&1) == 1)
				}
			}
		} else if len(data) == 4 {
			// 请求帧: [起始地址 2B] [数量 2B]
			res.FrameType = "request"
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
		}

	case 3, 4: // 读保持寄存器 / 输入寄存器
		if len(data) >= 1 && len(data) == int(data[0])+1 {
			// 响应帧: [字节数 1B] [寄存器值 2B * N]
			res.FrameType = "response"
			byteCount := int(data[0])
			res.ByteCount = byteCount
			regBytes := data[1:]
			numRegs := len(regBytes) / 2

			for i := 0; i < numRegs; i++ {
				u16 := binary.BigEndian.Uint16(regBytes[i*2 : i*2+2])
				hexStr := fmt.Sprintf("%04X", u16)
				binStr := fmt.Sprintf("%016b", u16)

				item := RegisterVal{
					Index:     i + 1,
					HexStr:    hexStr,
					Uint16Val: u16,
					Int16Val:  int16(u16),
					BinaryStr: binStr,
				}

				// 计算 32 位浮点数 (每两个寄存器组成一个 float32)
				if i%2 == 0 && i+1 < numRegs {
					fourBytes := regBytes[i*2 : i*2+4]
					// ABCD: 大端
					bitsABCD := binary.BigEndian.Uint32(fourBytes)
					item.Float32ABCD = math.Float32frombits(bitsABCD)
					// CDAB: 小端字交换
					cdabBytes := []byte{fourBytes[2], fourBytes[3], fourBytes[0], fourBytes[1]}
					bitsCDAB := binary.BigEndian.Uint32(cdabBytes)
					item.Float32CDAB = math.Float32frombits(bitsCDAB)
					item.HasFloat = true
				}

				res.Registers = append(res.Registers, item)
			}
		} else if len(data) == 4 {
			// 请求帧: [起始地址 2B] [寄存器数量 2B]
			res.FrameType = "request"
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
		}

	case 5, 6: // 写单个线圈 / 保持寄存器
		if len(data) == 4 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			val := binary.BigEndian.Uint16(data[2:4])
			res.Quantity = 1
			if funcCode == 5 {
				res.FrameType = "request/response"
				coilState := (val == 0xFF00)
				res.Coils = []bool{coilState}
			} else {
				res.FrameType = "request/response"
				res.Registers = []RegisterVal{
					{
						Index:     1,
						HexStr:    fmt.Sprintf("%04X", val),
						Uint16Val: val,
						Int16Val:  int16(val),
						BinaryStr: fmt.Sprintf("%016b", val),
					},
				}
			}
		}

	case 15, 16: // 写多个线圈 / 写多个寄存器
		if len(data) >= 5 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
			res.ByteCount = int(data[4])
			res.FrameType = "request"
		} else if len(data) == 4 {
			// 写多个的正常响应帧: [起始地址 2B] [数量 2B]
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
			res.FrameType = "response"
		}
	default:
		res.FrameType = "unknown"
	}

	return res, nil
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
