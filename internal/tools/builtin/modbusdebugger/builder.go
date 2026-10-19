// builder.go: Modbus 标准请求指令自动组装与报文拼装生成器
package modbusdebugger

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// buildFrame 组装 Modbus 请求报文
func buildFrame(payload Payload) (*BuildResult, error) {
	proto := strings.ToLower(strings.TrimSpace(payload.Protocol))
	if proto == "" {
		proto = "rtu"
	}

	slaveID := payload.SlaveID
	if slaveID <= 0 || slaveID > 247 {
		slaveID = 1
	}

	funcCode := payload.FunctionCode
	if funcCode <= 0 {
		funcCode = 3 // 默认读保持寄存器
	}

	startAddr := uint16(payload.StartAddress)
	count := uint16(payload.Count)
	if count <= 0 {
		count = 1
	}

	var pdu []byte
	pdu = append(pdu, byte(funcCode))

	switch funcCode {
	case 1, 2, 3, 4: // 读取类请求: [FuncCode] [StartAddr 2B] [Count 2B]
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		binary.BigEndian.PutUint16(addrBuf[2:4], count)
		pdu = append(pdu, addrBuf...)

	case 5: // 写单个线圈: [StartAddr 2B] [FF00/0000 2B]
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		val := uint16(0x0000)
		if strings.Contains(strings.ToLower(payload.WriteValues), "true") || payload.WriteValues == "1" || strings.Contains(payload.WriteValues, "FF") {
			val = 0xFF00
		}
		binary.BigEndian.PutUint16(addrBuf[2:4], val)
		pdu = append(pdu, addrBuf...)

	case 6: // 写单个寄存器: [StartAddr 2B] [Value 2B]
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		valNum, _ := strconv.ParseUint(strings.TrimSpace(payload.WriteValues), 0, 16)
		binary.BigEndian.PutUint16(addrBuf[2:4], uint16(valNum))
		pdu = append(pdu, addrBuf...)

	case 16: // 写多个保持寄存器: [StartAddr 2B] [Count 2B] [ByteCount 1B] [Values...]
		valuesClean, _ := CleanHex(payload.WriteValues)
		valBytes, _ := hex.DecodeString(valuesClean)
		if len(valBytes) == 0 {
			// 若未填，默认按 count 生成 0x0000
			valBytes = make([]byte, int(count)*2)
		}
		actualCount := uint16(len(valBytes) / 2)
		byteCount := byte(len(valBytes))

		header := make([]byte, 5)
		binary.BigEndian.PutUint16(header[0:2], startAddr)
		binary.BigEndian.PutUint16(header[2:4], actualCount)
		header[4] = byteCount
		pdu = append(pdu, header...)
		pdu = append(pdu, valBytes...)

	default:
		return nil, fmt.Errorf("暂不支持组装功能码 0x%02X 的请求指令", funcCode)
	}

	var fullFrame []byte
	var crcStr string

	if proto == "tcp" {
		// TCP: [TransID 2B] [ProtoID 2B(0000)] [Length 2B] [UnitID 1B] + PDU
		transID := uint16(payload.TransID)
		if transID == 0 {
			transID = 1
		}
		mbap := make([]byte, 7)
		binary.BigEndian.PutUint16(mbap[0:2], transID)
		binary.BigEndian.PutUint16(mbap[2:4], 0) // Modbus 协议标识固定为 0
		length := uint16(1 + len(pdu))           // UnitID 1B + PDU
		binary.BigEndian.PutUint16(mbap[4:6], length)
		mbap[6] = byte(slaveID)

		fullFrame = append(mbap, pdu...)
	} else {
		// RTU: [SlaveID 1B] + PDU + [CRC 2B (Little-Endian)]
		fullFrame = append([]byte{byte(slaveID)}, pdu...)
		crc := ModbusCRC16(fullFrame)
		crcBytes := make([]byte, 2)
		binary.LittleEndian.PutUint16(crcBytes, crc)
		crcStr = fmt.Sprintf("%04X", crc)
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
