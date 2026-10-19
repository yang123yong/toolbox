// Package hexconvert strings_base64.go: Base64 与 16 进制互转，以及多编码字符串 (UTF-8, GBK, ASCII) 与 Hex 编解码。
package hexconvert

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// handleBase64ToHex 将 Base64 解码并输出为 16 进制
func handleBase64ToHex(rawBase64 string) (Base64HexResult, error) {
	s := strings.TrimSpace(rawBase64)
	if s == "" {
		return Base64HexResult{}, nil
	}

	// 优先尝试标准 Base64，其次尝试 URL-Safe Base64
	var bytes []byte
	var err error
	bytes, err = base64.StdEncoding.DecodeString(s)
	if err != nil {
		bytes, err = base64.URLEncoding.DecodeString(s)
		if err != nil {
			// 尝试无填充解码
			bytes, err = base64.RawStdEncoding.DecodeString(s)
			if err != nil {
				bytes, err = base64.RawURLEncoding.DecodeString(s)
				if err != nil {
					return Base64HexResult{}, fmt.Errorf("Base64 解码失败: %w", err)
				}
			}
		}
	}

	res := Base64HexResult{
		Base64Standard: base64.StdEncoding.EncodeToString(bytes),
		Base64URL:      base64.URLEncoding.EncodeToString(bytes),
		CleanHex:       strings.ToUpper(hex.EncodeToString(bytes)),
		SpacedHex:      formatSpacedHex(bytes),
		ByteCount:      len(bytes),
		TextUTF8:       string(bytes),
	}

	if gbkDecoder := simplifiedchinese.GBK.NewDecoder(); gbkDecoder != nil {
		if gbkBytes, err := gbkDecoder.Bytes(bytes); err == nil {
			res.TextGBK = string(gbkBytes)
		}
	}

	return res, nil
}

// handleHexToBase64 16 进制字符串编码为 Base64
func handleHexToBase64(rawHex string) (Base64HexResult, error) {
	bytes, err := cleanHexString(rawHex)
	if err != nil {
		return Base64HexResult{}, err
	}

	res := Base64HexResult{
		Base64Standard: base64.StdEncoding.EncodeToString(bytes),
		Base64URL:      base64.URLEncoding.EncodeToString(bytes),
		CleanHex:       strings.ToUpper(hex.EncodeToString(bytes)),
		SpacedHex:      formatSpacedHex(bytes),
		ByteCount:      len(bytes),
		TextUTF8:       string(bytes),
	}

	if gbkDecoder := simplifiedchinese.GBK.NewDecoder(); gbkDecoder != nil {
		if gbkBytes, err := gbkDecoder.Bytes(bytes); err == nil {
			res.TextGBK = string(gbkBytes)
		}
	}

	return res, nil
}

// handleStrToHex 字符串转 16 进制
func handleStrToHex(text, encoding string) (StringHexResult, error) {
	enc := strings.ToLower(strings.TrimSpace(encoding))
	if enc == "" {
		enc = "utf-8"
	}

	var bytes []byte
	var err error

	switch enc {
	case "gbk", "gb2312", "gb18030":
		encoder := simplifiedchinese.GBK.NewEncoder()
		bytes, err = encoder.Bytes([]byte(text))
		if err != nil {
			return StringHexResult{}, fmt.Errorf("GBK 编码失败: %w", err)
		}
	case "ascii":
		bytes = []byte(text)
	default:
		enc = "utf-8"
		bytes = []byte(text)
	}

	clean := strings.ToUpper(hex.EncodeToString(bytes))
	spaced := formatSpacedHex(bytes)

	prefixParts := make([]string, len(bytes))
	escapeParts := make([]string, len(bytes))
	for i, b := range bytes {
		prefixParts[i] = fmt.Sprintf("0x%02X", b)
		escapeParts[i] = fmt.Sprintf("\\x%02X", b)
	}

	prefixHex := strings.Join(prefixParts, ", ")
	cArrayHex := fmt.Sprintf("const uint8_t data[%d] = { %s };", len(bytes), prefixHex)
	goByteHex := fmt.Sprintf("[]byte{ %s }", prefixHex)
	escapeHex := strings.Join(escapeParts, "")

	return StringHexResult{
		Encoding:  enc,
		Text:      text,
		CleanHex:  clean,
		SpacedHex: spaced,
		PrefixHex: prefixHex,
		CArrayHex: cArrayHex,
		GoByteHex: goByteHex,
		EscapeHex: escapeHex,
		ByteCount: len(bytes),
	}, nil
}

// handleHexToStr 16 进制转字符串
func handleHexToStr(rawHex, encoding string) (StringHexResult, error) {
	bytes, err := cleanHexString(rawHex)
	if err != nil {
		return StringHexResult{}, err
	}

	enc := strings.ToLower(strings.TrimSpace(encoding))
	if enc == "" {
		enc = "utf-8"
	}

	var text string
	switch enc {
	case "gbk", "gb2312", "gb18030":
		decoder := simplifiedchinese.GBK.NewDecoder()
		gbkBytes, err := decoder.Bytes(bytes)
		if err != nil {
			text = string(bytes)
		} else {
			text = string(gbkBytes)
		}
	default:
		enc = "utf-8"
		text = string(bytes)
	}

	return handleStrToHex(text, enc)
}
