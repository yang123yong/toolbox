// crc.go: Modbus CRC-16 (多项式 0xA001) 核心算法与独立校验计算
package modbusdebugger

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

// ModbusCRC16 计算 Modbus CRC-16 校验码 (多项式 0xA001，初值 0xFFFF)
func ModbusCRC16(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if (crc & 0x0001) != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

// calculateCRC 专门计算任意十六进制数据的 Modbus CRC-16
func calculateCRC(rawHex string) (*CRCResult, error) {
	clean, err := CleanHex(rawHex)
	if err != nil {
		return nil, err
	}
	if clean == "" {
		return nil, errors.New("请输入待计算 CRC-16 的十六进制字节序列")
	}
	bytes, err := hex.DecodeString(clean)
	if err != nil {
		return nil, err
	}

	crc := ModbusCRC16(bytes)
	crcBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(crcBytes, crc)

	crcLow := fmt.Sprintf("%02X", crcBytes[0])
	crcHigh := fmt.Sprintf("%02X", crcBytes[1])
	crcHex := fmt.Sprintf("%02X%02X", crcBytes[0], crcBytes[1])
	combined := clean + crcHex

	return &CRCResult{
		CRC16Hex:     crcHex,
		CRCLow:       crcLow,
		CRCHigh:      crcHigh,
		CombinedHex:  formatHexWithSpace(combined),
		InputHex:     formatHexWithSpace(clean),
		InputByteLen: len(bytes),
	}, nil
}
