package codeeditor

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Encoding 常用编码名称
const (
	EncodingUTF8    = "UTF-8"
	EncodingUTF8BOM = "UTF-8 BOM"
	EncodingGBK     = "GBK"
	EncodingGB18030 = "GB18030"
	EncodingUTF16LE = "UTF-16 LE"
	EncodingUTF16BE = "UTF-16 BE"
)

// LineEnding 换行符类型
const (
	LineEndingCRLF = "CRLF" // Windows
	LineEndingLF   = "LF"   // Unix / Linux / macOS
	LineEndingCR   = "CR"   // Classic Mac
)

// isBinaryContent 检查字节序列前缀是否包含不可见或控制二进制字节 (NUL)
func isBinaryContent(data []byte) bool {
	// UTF-16 文本带 BOM 时字符高位字节天然包含 0x00，不应按二进制处理
	if bytes.HasPrefix(data, []byte{0xFF, 0xFE}) || bytes.HasPrefix(data, []byte{0xFE, 0xFF}) {
		return false
	}
	checkLen := len(data)
	if checkLen > 8192 {
		checkLen = 8192
	}
	for i := 0; i < checkLen; i++ {
		if data[i] == 0 {
			return true
		}
	}
	return false
}

// detectEncodingAndDecode 嗅探文件编码并转换为标准 UTF-8 字符串
func detectEncodingAndDecode(raw []byte) (content string, detectedEncoding string, err error) {
	// 1. 检查 UTF-8 BOM
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		content = string(raw[3:])
		return content, EncodingUTF8BOM, nil
	}

	// 2. 检查 UTF-16 LE BOM
	if bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) {
		decoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
		decoded, _, decErr := transform.Bytes(decoder, raw)
		if decErr == nil {
			return string(decoded), EncodingUTF16LE, nil
		}
	}

	// 3. 检查 UTF-16 BE BOM
	if bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		decoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
		decoded, _, decErr := transform.Bytes(decoder, raw)
		if decErr == nil {
			return string(decoded), EncodingUTF16BE, nil
		}
	}

	// 4. 检查是否为合法 UTF-8
	if utf8.Valid(raw) {
		return string(raw), EncodingUTF8, nil
	}

	// 5. 尝试以 GB18030 / GBK 解码（覆盖大部分中文 Windows 遗留文本/日志）
	gbkDecoder := simplifiedchinese.GB18030.NewDecoder()
	decoded, _, gbkErr := transform.Bytes(gbkDecoder, raw)
	if gbkErr == nil && utf8.Valid(decoded) {
		return string(decoded), EncodingGBK, nil
	}

	// 兜底返回损失转义 UTF-8
	return strings.ToValidUTF8(string(raw), ""), EncodingUTF8, nil
}

// encodeToTargetEncoding 将标准 UTF-8 内容编码为指定目标编码的字节流
func encodeToTargetEncoding(content string, targetEncoding string) ([]byte, error) {
	norm := strings.ToUpper(strings.TrimSpace(targetEncoding))
	norm = strings.ReplaceAll(norm, "-", "")
	norm = strings.ReplaceAll(norm, " ", "")

	switch norm {
	case "UTF8BOM":
		buf := append([]byte{0xEF, 0xBB, 0xBF}, []byte(content)...)
		return buf, nil

	case "GBK", "GB18030":
		encoder := simplifiedchinese.GB18030.NewEncoder()
		reader := transform.NewReader(strings.NewReader(content), encoder)
		encoded, err := io.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("转换为 %s 编码失败: %w", targetEncoding, err)
		}
		return encoded, nil

	case "UTF16LE":
		encoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder()
		reader := transform.NewReader(strings.NewReader(content), encoder)
		return io.ReadAll(reader)

	case "UTF16BE":
		encoder := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewEncoder()
		reader := transform.NewReader(strings.NewReader(content), encoder)
		return io.ReadAll(reader)

	case "UTF8", "":
		return []byte(content), nil

	default:
		return nil, fmt.Errorf("不支持的目标编码格式: %s", targetEncoding)
	}
}

// detectLineEnding 统计并检测文本中的主导换行符风格
func detectLineEnding(data []byte) string {
	crlfCount := bytes.Count(data, []byte("\r\n"))
	lfOnlyCount := bytes.Count(data, []byte("\n")) - crlfCount
	crOnlyCount := bytes.Count(data, []byte("\r")) - crlfCount

	if crlfCount == 0 && lfOnlyCount == 0 && crOnlyCount == 0 {
		return LineEndingLF
	}
	if crlfCount >= lfOnlyCount && crlfCount >= crOnlyCount && crlfCount > 0 {
		return LineEndingCRLF
	}
	if lfOnlyCount >= crOnlyCount && lfOnlyCount > 0 {
		return LineEndingLF
	}
	return LineEndingCR
}

// applyLineEnding 统一调整文本内容的换行符格式
func applyLineEnding(content string, targetLineEnding string) string {
	// 先统一转为 LF
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	switch strings.ToUpper(strings.TrimSpace(targetLineEnding)) {
	case LineEndingCRLF:
		return strings.ReplaceAll(normalized, "\n", "\r\n")
	case LineEndingCR:
		return strings.ReplaceAll(normalized, "\n", "\r")
	case LineEndingLF, "":
		return normalized
	default:
		return normalized
	}
}
