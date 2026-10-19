// utils.go: 十六进制字符串清洗与空格格式化辅助工具
package modbusdebugger

import (
	"errors"
	"strings"
)

// CleanHex 清理用户输入的十六进制字符串（去除空格、0x、逗号等）
func CleanHex(s string) (string, error) {
	s = strings.ReplaceAll(s, "0x", "")
	s = strings.ReplaceAll(s, "0X", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "\t", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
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
