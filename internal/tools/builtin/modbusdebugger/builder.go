// builder.go: Modbus 标准请求指令自动组装、范围校验与报文拼装生成器
package modbusdebugger

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

// buildFrame 组装 Modbus 请求报文
func buildFrame(payload Payload) (*BuildResult, error) {
	proto := strings.ToLower(strings.TrimSpace(payload.Protocol))
	if proto == "" {
		proto = "rtu"
	}
	if proto != "rtu" && proto != "tcp" {
		return nil, fmt.Errorf("不支持的协议类型 %q（仅支持 rtu 或 tcp）", payload.Protocol)
	}

	slaveID := payload.SlaveID
	if proto == "tcp" {
		if slaveID < 0 || slaveID > 255 {
			return nil, fmt.Errorf("Modbus TCP Unit ID 必须在 0~255 之间（当前: %d）", slaveID)
		}
	} else {
		if slaveID < 0 || slaveID > 247 {
			return nil, fmt.Errorf("Modbus RTU 从机地址必须在 0~247 之间，0 为广播地址（当前: %d）", slaveID)
		}
	}

	funcCode := payload.FunctionCode
	if funcCode == 0 {
		funcCode = 3
	}

	if payload.StartAddress < 0 || payload.StartAddress > 65535 {
		return nil, fmt.Errorf("起始地址必须在 0~65535 之间（当前: %d）", payload.StartAddress)
	}
	startAddr := uint16(payload.StartAddress)

	if payload.TransID < 0 || payload.TransID > 65535 {
		return nil, fmt.Errorf("TCP 事务 ID 必须在 0~65535 之间（当前: %d）", payload.TransID)
	}

	var pdu []byte
	pdu = append(pdu, byte(funcCode))

	switch funcCode {
	case 1, 2: // 读线圈 / 离散输入 (数量 1~2000)
		if payload.Count < 1 || payload.Count > 2000 {
			return nil, fmt.Errorf("功能码 0x%02X 读取数量必须在 1~2000 之间（当前: %d）", funcCode, payload.Count)
		}
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		binary.BigEndian.PutUint16(addrBuf[2:4], uint16(payload.Count))
		pdu = append(pdu, addrBuf...)

	case 3, 4: // 读保持寄存器 / 输入寄存器 (数量 1~125)
		if payload.Count < 1 || payload.Count > 125 {
			return nil, fmt.Errorf("功能码 0x%02X 读取寄存器数量必须在 1~125 之间（当前: %d）", funcCode, payload.Count)
		}
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		binary.BigEndian.PutUint16(addrBuf[2:4], uint16(payload.Count))
		pdu = append(pdu, addrBuf...)

	case 5: // 写单个线圈: [StartAddr 2B] [FF00/0000 2B]
		val, err := parseSingleCoilValue(payload.WriteValues)
		if err != nil {
			return nil, err
		}
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		binary.BigEndian.PutUint16(addrBuf[2:4], val)
		pdu = append(pdu, addrBuf...)

	case 6: // 写单个寄存器: [StartAddr 2B] [Value 2B]
		valNum, err := parseSingleRegisterValue(payload.WriteValues)
		if err != nil {
			return nil, err
		}
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		binary.BigEndian.PutUint16(addrBuf[2:4], valNum)
		pdu = append(pdu, addrBuf...)

	case 15: // 写多个线圈: [StartAddr 2B] [Count 2B] [ByteCount 1B] [CoilBytes...]
		if payload.Count < 0 || payload.Count > 1968 {
			return nil, fmt.Errorf("功能码 0x0F 线圈数量必须在 1~1968 之间（当前: %d）", payload.Count)
		}
		coilBytes, actualCount, err := parseMultipleCoilValues(payload.WriteValues, payload.Count)
		if err != nil {
			return nil, err
		}
		header := make([]byte, 5)
		binary.BigEndian.PutUint16(header[0:2], startAddr)
		binary.BigEndian.PutUint16(header[2:4], uint16(actualCount))
		header[4] = byte(len(coilBytes))
		pdu = append(pdu, header...)
		pdu = append(pdu, coilBytes...)

	case 16: // 写多个保持寄存器: [StartAddr 2B] [Count 2B] [ByteCount 1B] [Values...]
		if payload.Count < 0 || payload.Count > 123 {
			return nil, fmt.Errorf("功能码 0x10 寄存器数量必须在 1~123 之间（当前: %d）", payload.Count)
		}
		valBytes, actualCount, err := parseMultipleRegisterValues(payload.WriteValues, payload.Count)
		if err != nil {
			return nil, err
		}
		header := make([]byte, 5)
		binary.BigEndian.PutUint16(header[0:2], startAddr)
		binary.BigEndian.PutUint16(header[2:4], uint16(actualCount))
		header[4] = byte(len(valBytes))
		pdu = append(pdu, header...)
		pdu = append(pdu, valBytes...)

	default:
		return nil, fmt.Errorf("暂不支持组装功能码 0x%02X 的请求指令", funcCode)
	}

	var fullFrame []byte
	var crcStr string

	if proto == "tcp" {
		// TCP: [TransID 2B] [ProtoID 2B(0000)] [Length 2B] [UnitID 1B] + PDU
		mbap := make([]byte, 7)
		binary.BigEndian.PutUint16(mbap[0:2], uint16(payload.TransID))
		binary.BigEndian.PutUint16(mbap[2:4], 0) // Modbus 协议标识固定为 0
		length := uint16(1 + len(pdu))           // UnitID 1B + PDU
		binary.BigEndian.PutUint16(mbap[4:6], length)
		mbap[6] = byte(slaveID)

		fullFrame = append(mbap, pdu...)
	} else {
		// RTU: [SlaveID 1B] + PDU + [CRC 2B (Little-Endian wire order: Low High)]
		fullFrame = append([]byte{byte(slaveID)}, pdu...)
		crc := ModbusCRC16(fullFrame)
		crcBytes := make([]byte, 2)
		binary.LittleEndian.PutUint16(crcBytes, crc)
		crcStr = fmt.Sprintf("%02X %02X", crcBytes[0], crcBytes[1])
		fullFrame = append(fullFrame, crcBytes...)
	}

	hexUpper := strings.ToUpper(hex.EncodeToString(fullFrame))

	return &BuildResult{
		Protocol: proto,
		HexStr:   formatHexWithSpace(hexUpper),
		RawBytes: fullFrame,
		Length:   len(fullFrame),
		CRC:      crcStr,
	}, nil
}
