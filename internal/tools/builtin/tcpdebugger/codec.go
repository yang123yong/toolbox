// Package tcpdebugger: TCP 数据编解码、HEX 十六进制清洗转换与格式化输出
package tcpdebugger

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// prepareBytes 工具解析入参为字节流
func prepareBytes(raw string, dataType string, appendCRLF bool) ([]byte, error) {
	var b []byte
	var err error

	if strings.ToLower(strings.TrimSpace(dataType)) == "hex" {
		tokens := strings.FieldsFunc(raw, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == ',' || r == ';'
		})
		var cleaned strings.Builder
		for _, tok := range tokens {
			if strings.HasPrefix(tok, "0x") || strings.HasPrefix(tok, "0X") {
				tok = tok[2:]
			}
			if tok != "" {
				cleaned.WriteString(tok)
			}
		}
		cleanHex := cleaned.String()
		if cleanHex == "" {
			return nil, fmt.Errorf("发送内容不能为空")
		}
		if len(cleanHex)%2 != 0 {
			return nil, fmt.Errorf("HEX 字符串长度必须为偶数（当前有效字符数: %d）", len(cleanHex))
		}
		b, err = hex.DecodeString(cleanHex)
		if err != nil {
			return nil, fmt.Errorf("非法 HEX 格式: %w", err)
		}
	} else {
		// 普通文本 UTF-8
		b = []byte(raw)
	}

	if appendCRLF {
		b = append(b, []byte("\r\n")...)
	}

	if len(b) == 0 {
		return nil, fmt.Errorf("发送内容不能为空")
	}

	return b, nil
}

// formatHex 格式化字节为美化的 HEX 空格分隔形式 (例: "48 65 6C 6C 6F")
func formatHex(buf []byte) string {
	var builder strings.Builder
	for i, b := range buf {
		if i > 0 {
			builder.WriteString(" ")
		}
		builder.WriteString(fmt.Sprintf("%02X", b))
	}
	return builder.String()
}
