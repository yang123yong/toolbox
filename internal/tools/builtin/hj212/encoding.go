package hj212

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// 报文编码（输入形态）取值。
const (
	// EncodingASCII 表示输入为 ASCII 报文原文（默认）。
	EncodingASCII = "ascii"
	// EncodingHex 表示输入为整帧十六进制字符串。
	EncodingHex = "hex"
)

// 附加形态（FormRole）取值：决定前端把哪一种形态呈现给使用者。
const (
	// FormRoleHex 输入 ASCII 报文时，附加输出整帧十六进制字符串（取 HexFrame）。
	FormRoleHex = "hex"
	// FormRoleDecoded 输入（或识别出）十六进制字符串时，附加输出还原后的完整报文（取 ASCIIFrame）。
	FormRoleDecoded = "decoded"
	// FormRoleRaw 输入与所选编码不匹配且无法换算时，仅回显输入原文供核对（取 ASCIIFrame）。
	FormRoleRaw = "raw"
)

// hexSeparators 是十六进制输入中允许出现的分隔符。
// 从串口工具、调试软件或日志中复制时常带空格、冒号、连字符与换行，统一忽略。
const hexSeparators = " \t\r\n:-,;"

// normalizeEncoding 归一化报文编码参数：空值与非识别值一律按 ASCII 处理。
func normalizeEncoding(encoding string) string {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case EncodingHex, "hexadecimal", "16进制":
		return EncodingHex
	default:
		return EncodingASCII
	}
}

// isHexRune 判断字符是否为十六进制字符。
func isHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// hasOnlyHexDigits 判断字符串是否非空且全部由十六进制字符组成。
func hasOnlyHexDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isHexRune(r) {
			return false
		}
	}
	return true
}

// firstNonHexRune 返回首个非十六进制字符及其序号（从 1 开始计数）。
func firstNonHexRune(s string) (rune, int, bool) {
	idx := 0
	for _, r := range s {
		idx++
		if !isHexRune(r) {
			return r, idx, true
		}
	}
	return 0, 0, false
}

// stripHexSeparators 去掉十六进制输入中的分隔符与空白，并兼容每字节 token 前可选的 0x/0X 前缀。
func stripHexSeparators(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, tok := range strings.FieldsFunc(s, func(r rune) bool {
		return strings.ContainsRune(hexSeparators, r)
	}) {
		if len(tok) > 2 && tok[0] == '0' && (tok[1] == 'x' || tok[1] == 'X') {
			tok = tok[2:]
		}
		b.WriteString(tok)
	}
	return b.String()
}

// looksLikeHexText 判断输入是否「明显是十六进制字符串而非 ASCII 报文」：
// 不含包头 ##、去掉分隔符后非空且全部由十六进制字符组成。
func looksLikeHexText(raw string) bool {
	text := strings.TrimSpace(raw)
	if text == "" || strings.Contains(text, FrameHeader) {
		return false
	}
	return hasOnlyHexDigits(stripHexSeparators(text))
}

// encodeHexFrame 返回整帧报文的十六进制字符串（大写、无分隔）。
func encodeHexFrame(text string) string {
	return strings.ToUpper(hex.EncodeToString([]byte(text)))
}

// normalizeFrameText 去掉报文首尾空白，并移除报文内部的换行符（粘贴多行时的常见情况）。
func normalizeFrameText(raw string) string {
	text := strings.TrimSpace(raw)
	if strings.ContainsAny(text, "\r\n") {
		text = strings.NewReplacer("\r\n", "", "\r", "", "\n", "").Replace(text)
	}
	return text
}

// frameTextWithTail 返回参与十六进制换算的整帧文本：
// 首尾空白被去除，但输入原本带包尾 CRLF 时保留，使十六进制输出与设备实际发送的字节一致。
func frameTextWithTail(raw string) string {
	text := normalizeFrameText(raw)
	if strings.HasSuffix(raw, FrameTail) {
		return text + FrameTail
	}
	return text
}

// decodeHexFrame 把十六进制字符串还原为 ASCII 报文。
// 返回的错误文案直接面向使用者，说明输入与「十六进制」编码不匹配的具体原因。
func decodeHexFrame(raw string) (string, error) {
	digits := stripHexSeparators(raw)
	if digits == "" {
		return "", errors.New("输入为空，请输入整帧十六进制字符串")
	}
	if r, idx, ok := firstNonHexRune(digits); ok {
		if r == '#' {
			return "", fmt.Errorf("第 %d 个字符为 %q，输入的是 ASCII 报文原文", idx, string(r))
		}
		return "", fmt.Errorf("第 %d 个字符 %q 不是十六进制字符，输入的是 ASCII 报文原文", idx, string(r))
	}
	if len(digits)%2 != 0 {
		return "", fmt.Errorf("去掉分隔符后共 %d 个字符（奇数），十六进制字符串长度必须为偶数", len(digits))
	}
	bs, err := hex.DecodeString(digits)
	if err != nil {
		return "", fmt.Errorf("解码失败：%v", err)
	}
	return string(bs), nil
}

// fillFrameForms 回填整帧的两种形态：ASCII 原文与十六进制字符串。
func fillFrameForms(f *Frame, frameText string) {
	f.ASCIIFrame = frameText
	f.HexFrame = encodeHexFrame(frameText)
	f.FrameBytes = len(frameText)
	f.HasCRLF = strings.HasSuffix(frameText, FrameTail)
}

// mismatchFrame 构造「输入内容与所选编码不匹配」的失败结果。
// 前端据此在原位给出明确提示，而不是输出误导性的解析结论；
// previewText 非空时同时给出整帧的两种形态，便于使用者核对，role 指定优先呈现哪一种。
func mismatchFrame(encoding, role, message, previewText string) *Frame {
	f := &Frame{
		InputEncoding: encoding,
		FormRole:      role,
		Fields:        []Field{},
		CPItems:       []CPItem{},
		Errors:        []string{message},
		Warnings:      []string{},
	}
	if previewText != "" {
		fillFrameForms(f, previewText)
	}
	return f
}

// parseFrameEncoded 按所选报文编码解析报文。
//
//   - EncodingASCII：输入为 ASCII 报文原文，按原有逻辑解析，并额外输出整帧的十六进制字符串；
//   - EncodingHex：输入为整帧十六进制字符串，先还原为 ASCII 报文再解析，结果中给出还原后的完整报文；
//   - 输入内容与所选编码不匹配时不做猜测性解析，直接返回带明确提示的失败结果。
func parseFrameEncoded(raw, encoding string, strictTail bool) (*Frame, error) {
	enc := normalizeEncoding(encoding)
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("请输入待解析的 HJ212 报文")
	}

	if enc == EncodingHex {
		decoded, err := decodeHexFrame(raw)
		if err != nil {
			// 输入其实是 ASCII 报文：回显原文，提示切换编码
			return mismatchFrame(enc, FormRoleRaw, fmt.Sprintf(
				"输入内容与所选编码「十六进制」不匹配：%s。请核对输入内容，或切换为「ASCII」编码后重试",
				err.Error()), frameTextWithTail(raw)), nil
		}
		f, err := parseFrame(normalizeFrameText(decoded), strictTail)
		if err != nil {
			return nil, err
		}
		f.InputEncoding = EncodingHex
		f.FormRole = FormRoleDecoded
		fillFrameForms(f, frameTextWithTail(decoded))
		return f, nil
	}

	if looksLikeHexText(raw) {
		// 用户选了 ASCII 却粘贴了十六进制字符串：能还原就顺带还原一份，
		// 结果区既给出明确提示，也让使用者直接看到还原后的报文。
		role, preview := FormRoleRaw, ""
		if decoded, err := decodeHexFrame(raw); err == nil {
			role, preview = FormRoleDecoded, frameTextWithTail(decoded)
		}
		return mismatchFrame(EncodingASCII, role, fmt.Sprintf(
			"输入内容与所选编码「ASCII」不匹配：输入不含包头 ##，且去掉分隔符后全部由十六进制字符组成（共 %d 个字符），是一串十六进制字符串。请切换为「十六进制」编码后重试",
			len(stripHexSeparators(raw))), preview), nil
	}

	f, err := parseFrame(normalizeFrameText(raw), strictTail)
	if err != nil {
		return nil, err
	}
	f.InputEncoding = EncodingASCII
	f.FormRole = FormRoleHex
	fillFrameForms(f, frameTextWithTail(raw))
	return f, nil
}
