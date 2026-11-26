package hj212

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// BuildResult 是组包结果。
type BuildResult struct {
	Frame      string   `json:"frame"`      // 完整通讯包（含包尾 CRLF）
	FrameHex   string   `json:"frameHex"`   // 整帧十六进制字符串（大写，带空格）
	Segment    string   `json:"segment"`    // 数据段
	LenField   string   `json:"lenField"`   // 数据段长度字段原文
	LengthMode string   `json:"lengthMode"` // 长度字段写法：dec（默认，标准口径）/ hex（历史写法）
	Declared   int      `json:"declaredLen"`
	CRC        string   `json:"crc"` // 4 位十六进制 CRC
	Warnings   []string `json:"warnings"`
}

// BuildFrame 按标准顺序拼装数据段，自动计算数据段长度与 CRC16，生成完整通讯包。
// 长度字段默认按十进制口径生成（数据段字节数的十进制写法、固定 4 位左补 0，如 132 字节写作 0132）；
// 仅当 p.LengthMode 显式指定 hex 时才输出历史十六进制写法，并在 Warnings 中提示。
// QN / ST / CN / MN 为必填，PW / Flag 为空时按标准省略，CP 会自动补齐外层 &&。
func BuildFrame(p Payload) (*BuildResult, error) {
	qn := strings.TrimSpace(p.QN)
	st := strings.TrimSpace(p.ST)
	cn := strings.TrimSpace(p.CN)
	pw := strings.TrimSpace(p.PW)
	mn := strings.TrimSpace(p.MN)
	flag := strings.TrimSpace(p.Flag)
	cp := strings.TrimSpace(p.CP)

	for _, item := range []struct {
		key      string
		value    string
		required bool
	}{
		{"QN", qn, true},
		{"ST", st, true},
		{"CN", cn, true},
		{"PW", pw, false},
		{"MN", mn, true},
		{"Flag", flag, false},
	} {
		if item.required && item.value == "" {
			return nil, fmt.Errorf("字段 %s 不能为空", item.key)
		}
		if strings.ContainsAny(item.value, ";=\r\n") || strings.Contains(item.value, "&&") {
			return nil, fmt.Errorf("字段 %s 不能包含分隔符 ;、=、&& 或换行符", item.key)
		}
	}

	// 数据区允许直接粘贴完整的 &&数据区&&，统一去掉外层 && 后重新拼接
	cp = strings.TrimPrefix(cp, "&&")
	cp = strings.TrimSuffix(cp, "&&")

	var sb strings.Builder
	sb.WriteString("QN=" + qn + ";")
	sb.WriteString("ST=" + st + ";")
	sb.WriteString("CN=" + cn + ";")
	if pw != "" {
		sb.WriteString("PW=" + pw + ";")
	}
	sb.WriteString("MN=" + mn + ";")
	if flag != "" {
		sb.WriteString("Flag=" + flag + ";")
	}
	sb.WriteString("CP=&&" + cp + "&&")
	segment := sb.String()

	// 长度字段口径：默认按十进制书写（数据段字节数的十进制写法，固定 4 位左补 0），
	// 仅当显式指定 hex 时才输出历史十六进制写法，并在结果中给出提示。
	mode := LengthModeDec
	if p.LengthMode == LengthModeHex {
		mode = LengthModeHex
	}

	if mode == LengthModeDec {
		// 标准口径：长度字段为数据段字节数的十进制写法，固定 4 位左补 0
		if len(segment) > 9999 {
			return nil, fmt.Errorf("数据段长度 %d 字节，超出 4 位十进制长度字段可表示的范围（最大 9999）", len(segment))
		}
	} else if len(segment) > 0xFFFF {
		return nil, fmt.Errorf("数据段长度 %d 字节，超出 4 位十六进制长度字段可表示的范围（最大 65535）", len(segment))
	}

	var lenField string
	if mode == LengthModeHex {
		lenField = fmt.Sprintf("%04X", len(segment))
	} else {
		lenField = fmt.Sprintf("%04d", len(segment))
	}

	crc := CRC16Hex([]byte(segment))
	frame := FrameHeader + lenField + segment + crc + FrameTail

	frameBytes := []byte(frame)
	hexParts := make([]string, len(frameBytes))
	for i, b := range frameBytes {
		hexParts[i] = fmt.Sprintf("%02X", b)
	}
	frameHex := strings.Join(hexParts, " ")

	result := &BuildResult{
		Frame:      frame,
		FrameHex:   frameHex,
		Segment:    segment,
		LenField:   lenField,
		LengthMode: mode,
		Declared:   len(segment),
		CRC:        crc,
		Warnings:   []string{},
	}
	if mode == LengthModeHex {
		result.Warnings = append(result.Warnings, fmt.Sprintf(
			"长度字段 %s 为历史十六进制写法（%d 字节）；本工具标准口径为数据段字节数的十进制写法、固定 4 位左补 0，该长度应写作 %04d",
			lenField, len(segment), len(segment)))
	}
	if utf8.RuneCountInString(segment) != len(segment) {
		result.Warnings = append(result.Warnings, "数据段包含非 ASCII 字符，HJ212 报文建议仅使用 ASCII 字符")
	}
	return result, nil
}
