// Package hexconvert radix_checksum.go: 多进制 (2/8/10/16) 实时换算与常用工业通信校验和计算。
package hexconvert

import (
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"
)

// handleRadixConvert 任意进制与校验和计算
func handleRadixConvert(val string, fromBase int) (RadixChecksumResult, error) {
	s := strings.TrimSpace(val)
	if s == "" {
		return RadixChecksumResult{}, nil
	}
	if fromBase <= 0 {
		fromBase = 10
	}

	// 去除前缀
	if strings.HasPrefix(strings.ToLower(s), "0x") {
		fromBase = 16
		s = s[2:]
	} else if strings.HasPrefix(strings.ToLower(s), "0b") {
		fromBase = 2
		s = s[2:]
	} else if strings.HasPrefix(strings.ToLower(s), "0o") {
		fromBase = 8
		s = s[2:]
	}

	num, err := strconv.ParseUint(s, fromBase, 64)
	if err != nil {
		return RadixChecksumResult{}, fmt.Errorf("进制解析失败: %w", err)
	}

	binStr := strconv.FormatUint(num, 2)
	octStr := strconv.FormatUint(num, 8)
	decStr := strconv.FormatUint(num, 10)
	hexStr := strings.ToUpper(strconv.FormatUint(num, 16))

	// 计算当前十六进制的校验和
	hexBytes, _ := cleanHexString(hexStr)
	var sum8 uint8
	var sum16 uint16
	var bcc uint8
	for _, b := range hexBytes {
		sum8 += b
		sum16 += uint16(b)
		bcc ^= b
	}
	lrc := uint8((^uint16(sum8) + 1) & 0xFF)

	// CRC16-Modbus (A001 多项式)
	crc16 := uint16(0xFFFF)
	for _, b := range hexBytes {
		crc16 ^= uint16(b)
		for i := 0; i < 8; i++ {
			if (crc16 & 0x0001) != 0 {
				crc16 = (crc16 >> 1) ^ 0xA001
			} else {
				crc16 >>= 1
			}
		}
	}
	// Modbus 传输为小端：低位在前高位在后
	crc16ModbusStr := fmt.Sprintf("%04X (低前高后: %02X %02X)", crc16, uint8(crc16&0xFF), uint8(crc16>>8))
	crc32Val := crc32.ChecksumIEEE(hexBytes)

	return RadixChecksumResult{
		Bin:         binStr,
		Oct:         octStr,
		Dec:         decStr,
		Hex:         hexStr,
		Checksum8:   fmt.Sprintf("%02X", sum8),
		Checksum16:  fmt.Sprintf("%04X", sum16),
		LRC:         fmt.Sprintf("%02X", lrc),
		BCC:         fmt.Sprintf("%02X", bcc),
		CRC16Modbus: crc16ModbusStr,
		CRC32:       fmt.Sprintf("%08X", crc32Val),
	}, nil
}
