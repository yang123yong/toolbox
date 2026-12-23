// utils.go: 十六进制字符串清洗、字节校验与写值解析辅助工具
package modbusdebugger

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// CleanHex 清理并校验十六进制字符串（去除空格、0x、逗号等分隔符，并拒绝非 Hex 字符）
func CleanHex(s string) (string, error) {
	s = strings.ReplaceAll(s, "0x", "")
	s = strings.ReplaceAll(s, "0X", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "\t", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")

	for i := 0; i < len(s); i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return "", fmt.Errorf("十六进制内容包含非法字符 %q", string(c))
		}
	}
	if len(s)%2 != 0 {
		return "", errors.New("十六进制字符个数必须为偶数")
	}
	return strings.ToUpper(s), nil
}

// formatHexWithSpace 将紧凑的十六进制字符串每两个字符插入一个空格
func formatHexWithSpace(hexStr string) string {
	var parts []string
	for i := 0; i < len(hexStr); i += 2 {
		if i+2 <= len(hexStr) {
			parts = append(parts, hexStr[i:i+2])
		} else {
			parts = append(parts, hexStr[i:])
		}
	}
	return strings.Join(parts, " ")
}

// parseSingleCoilValue 解析功能码 05 的单线圈写入值，严格区分 ON/OFF 与非法输入
func parseSingleCoilValue(raw string) (uint16, error) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	switch norm {
	case "", "0", "false", "off", "0x0000", "0000", "00":
		return 0x0000, nil
	case "1", "true", "on", "0xff00", "ff00", "ff":
		return 0xFF00, nil
	default:
		return 0, fmt.Errorf("写单个线圈值 %q 无效（支持 1/ON/true/FF00 或 0/OFF/false/0000）", raw)
	}
}

// parseSingleRegisterValue 解析功能码 06 的单寄存器写入值（支持十进制 0~65535、有符号 -32768~32767 或 0x 十六进制）
func parseSingleRegisterValue(raw string) (uint16, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, nil
	}
	if strings.HasPrefix(trimmed, "-") {
		signedVal, err := strconv.ParseInt(trimmed, 10, 16)
		if err != nil {
			return 0, fmt.Errorf("写单个寄存器数值 %q 超出 int16 范围 (-32768~32767)", raw)
		}
		return uint16(int16(signedVal)), nil
	}
	// 仅显式带 0x/0X 前缀时按十六进制解析，其余按十进制，
	// 避免 "010" 这类带前导 0 的十进制输入被 ParseUint 的 base=0 误当作八进制。
	base := 10
	digits := trimmed
	if strings.HasPrefix(trimmed, "0x") || strings.HasPrefix(trimmed, "0X") {
		base = 16
		digits = trimmed[2:]
	}
	val, err := strconv.ParseUint(digits, base, 16)
	if err != nil {
		return 0, fmt.Errorf("写单个寄存器数值 %q 无效（请输入 0~65535 或 0x0000~0xFFFF）", raw)
	}
	return uint16(val), nil
}

// parseMultipleCoilValues 解析功能码 15（写多个线圈）输入：支持逗号/空格分隔的布尔/01 序列，或以 0x/hex: 开头的手工字节流
func parseMultipleCoilValues(raw string, requestedCount int) ([]byte, int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		count := requestedCount
		if count <= 0 {
			count = 1
		}
		if count > 1968 {
			return nil, 0, fmt.Errorf("写多个线圈数量 %d 超出 Modbus 上限 (1~1968)", count)
		}
		byteCount := (count + 7) / 8
		return make([]byte, byteCount), count, nil
	}

	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "hex:") {
		hexRaw := strings.TrimSpace(trimmed[4:])
		clean, err := CleanHex(hexRaw)
		if err != nil {
			return nil, 0, err
		}
		coilBytes, err := hex.DecodeString(clean)
		if err != nil || len(coilBytes) == 0 {
			return nil, 0, errors.New("写多个线圈十六进制字节不能为空且须合法")
		}
		count := requestedCount
		if count <= 0 {
			count = len(coilBytes) * 8
		}
		if count > 1968 {
			return nil, 0, fmt.Errorf("写多个线圈数量 %d 超出 Modbus 上限 (1~1968)", count)
		}
		expectedBytes := (count + 7) / 8
		if len(coilBytes) != expectedBytes {
			return nil, 0, fmt.Errorf("写多个线圈 %d 位需要 %d 字节数据，当前提供了 %d 字节", count, expectedBytes, len(coilBytes))
		}
		return coilBytes, count, nil
	}

	tokens := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == ';'
	})
	if len(tokens) == 0 {
		return nil, 0, errors.New("未识别到有效的线圈状态列表")
	}

	// 支持单段连续 bit 串如 "10110010"（仅当全部由 '0'/'1' 构成且长度 > 1）
	if len(tokens) == 1 && len(tokens[0]) > 1 {
		isPureBits := true
		for i := 0; i < len(tokens[0]); i++ {
			if tokens[0][i] != '0' && tokens[0][i] != '1' {
				isPureBits = false
				break
			}
		}
		if isPureBits {
			expanded := make([]string, len(tokens[0]))
			for i := 0; i < len(tokens[0]); i++ {
				expanded[i] = string(tokens[0][i])
			}
			tokens = expanded
		}
	}

	bits := make([]bool, 0, len(tokens))
	for _, tok := range tokens {
		switch strings.ToLower(tok) {
		case "1", "true", "on":
			bits = append(bits, true)
		case "0", "false", "off":
			bits = append(bits, false)
		default:
			return nil, 0, fmt.Errorf("写多个线圈包含无效状态 %q（请使用 1/0 或 true/false，如 1,0,1,1）", tok)
		}
	}

	if len(bits) > 1968 {
		return nil, 0, fmt.Errorf("写多个线圈数量 %d 超出 Modbus 上限 (1~1968)", len(bits))
	}

	byteCount := (len(bits) + 7) / 8
	coilBytes := make([]byte, byteCount)
	for i, on := range bits {
		if on {
			coilBytes[i/8] |= 1 << uint(i%8)
		}
	}
	return coilBytes, len(bits), nil
}

// parseMultipleRegisterValues 解析功能码 16（写多个寄存器）十六进制数据（必须为 2 字节整数倍）
func parseMultipleRegisterValues(raw string, requestedCount int) ([]byte, int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		count := requestedCount
		if count <= 0 {
			count = 1
		}
		if count > 123 {
			return nil, 0, fmt.Errorf("写多个寄存器数量 %d 超出 Modbus 上限 (1~123)", count)
		}
		return make([]byte, count*2), count, nil
	}

	clean, err := CleanHex(trimmed)
	if err != nil {
		return nil, 0, err
	}
	valBytes, err := hex.DecodeString(clean)
	if err != nil {
		return nil, 0, fmt.Errorf("写多个寄存器十六进制解析失败: %w", err)
	}
	if len(valBytes) == 0 || len(valBytes)%2 != 0 {
		return nil, 0, fmt.Errorf("写多个寄存器数据必须为 2 字节（4 个 Hex 字符）的整数倍，当前为 %d 字节", len(valBytes))
	}
	regCount := len(valBytes) / 2
	if regCount > 123 {
		return nil, 0, fmt.Errorf("写多个寄存器数量 %d 超出 Modbus 上限 (1~123)", regCount)
	}
	_ = binary.BigEndian
	return valBytes, regCount, nil
}
