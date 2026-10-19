// Package hexconvert utils.go: 16 进制字符串清洗、格式化与分隔符辅助函数。
package hexconvert

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// cleanHexString 提取并清洗 Hex 字符串，容忍空格、0x、逗号、\x、换行符等
func cleanHexString(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	// 去除常见前缀与分隔符
	s = strings.ReplaceAll(s, "0x", "")
	s = strings.ReplaceAll(s, "0X", "")
	s = strings.ReplaceAll(s, "\\x", "")
	s = strings.ReplaceAll(s, "\\X", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\t", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, ";", "")
	s = strings.ReplaceAll(s, ":", "")
	s = strings.ReplaceAll(s, "-", "")

	if len(s)%2 != 0 {
		s = "0" + s // 补齐奇数位
	}

	bytes, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("无效的16进制字符: %w", err)
	}
	return bytes, nil
}

// formatSpacedHex 格式化为大写空格分隔
func formatSpacedHex(bytes []byte) string {
	parts := make([]string, len(bytes))
	for i, b := range bytes {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, " ")
}
