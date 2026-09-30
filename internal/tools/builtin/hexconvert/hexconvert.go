// Package hexconvert 提供「Hex 进制转换」工具模块：
//   - 16 进制字节序列与各种数据类型（Int8~64, UInt8~64, Float32, Float64）的大端/小端双向互转
//   - Base64 字符串解码为 16 进制字符串及文本还原；16 进制字符串编码为 Base64
//   - 字符串与 16 进制（UTF-8, GBK/GB2312, ASCII）双向编码转换
//   - 多进制（2/8/10/16）实时换算与常用校验和计算（CRC16-Modbus、CRC32、LRC、BCC、累加和）
package hexconvert

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/simplifiedchinese"

	"toolbox/internal/tools"
)

const ToolID = "hex-convert"

const (
	ActionHexToNum     = "hex-to-num"
	ActionNumToHex     = "num-to-hex"
	ActionBase64ToHex  = "base64-to-hex"
	ActionHexToBase64  = "hex-to-base64"
	ActionStrToHex     = "str-to-hex"
	ActionHexToStr     = "hex-to-str"
	ActionRadixConvert = "radix-convert"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Hex 进制转换",
		Description: "16进制/大小端数值转换、Base64与Hex互转、字符串与Hex编解码及多进制换算",
		Category:    tools.CatConvert, // 归入「数据转换」分类
		Tags:        []string{"Hex", "16进制", "大小端", "Base64", "进制转换", "浮点数", "字节序", "编解码"},
		Keywords: []string{
			"hex", "base64", "byte", "endian", "大小端", "16进制", "二进制", "十进制",
			"float32", "float64", "int32", "gbk", "utf8", "ascii", "crc", "checksum",
		},
		Icon:     "shuffle",
		Order:    10,
		Runtime:  tools.RuntimeHybrid,
		Stage:    tools.StageStable,
		DocPath:  "docs/Hex进制转换使用说明.md",
		Version:  "1.0.0",
		Degraded: "纯本地算法，完全离线单机可用",
	}
}

// RequestPayload 统一入参
type RequestPayload struct {
	Action   string `json:"action"`
	Hex      string `json:"hex,omitempty"`
	Endian   string `json:"endian,omitempty"` // "big" | "little"
	Number   string `json:"number,omitempty"`
	NumType  string `json:"numType,omitempty"` // "int8"|"uint8"|"int16"|"uint16"|"int32"|"uint32"|"int64"|"uint64"|"float32"|"float64"
	Base64   string `json:"base64,omitempty"`
	Text     string `json:"text,omitempty"`
	Encoding string `json:"encoding,omitempty"` // "utf-8"|"gbk"|"ascii"
	RadixVal string `json:"radixVal,omitempty"`
	FromBase int    `json:"fromBase,omitempty"`
}

// HexToNumResult 字节序转换数值结果
type HexToNumResult struct {
	ByteCount int    `json:"byteCount"`
	CleanHex  string `json:"cleanHex"`
	SpacedHex string `json:"spacedHex"`
	Endian    string `json:"endian"` // "big" | "little"

	// 8 位
	Has8  bool   `json:"has8"`
	Int8  int8   `json:"int8"`
	UInt8 uint8  `json:"uint8"`
	Bin8  string `json:"bin8"`

	// 16 位
	Has16  bool   `json:"has16"`
	Int16  int16  `json:"int16"`
	UInt16 uint16 `json:"uint16"`
	Bin16  string `json:"bin16"`

	// 32 位
	Has32   bool    `json:"has32"`
	Int32   int32   `json:"int32"`
	UInt32  uint32  `json:"uint32"`
	Float32 float32 `json:"float32"`
	Bin32   string  `json:"bin32"`

	// 64 位
	Has64   bool    `json:"has64"`
	Int64   int64   `json:"int64"`
	UInt64  uint64  `json:"uint64"`
	Float64 float64 `json:"float64"`
	Bin64   string  `json:"bin64"`

	// 文本预览
	TextUTF8 string `json:"textUtf8"`
	TextGBK  string `json:"textGbk"`
}

// NumToHexResult 数值转 Hex 结果
type NumToHexResult struct {
	NumType      string `json:"numType"`
	HexBig       string `json:"hexBig"`
	HexLittle    string `json:"hexLittle"`
	HexBigSpaced string `json:"hexBigSpaced"`
	HexLitSpaced string `json:"hexLitSpaced"`
	BinBig       string `json:"binBig"`
	BinLittle    string `json:"binLittle"`
}

// Base64HexResult Base64 ↔ Hex 互转结果
type Base64HexResult struct {
	Base64Standard string `json:"base64Standard"`
	Base64URL      string `json:"base64Url"`
	CleanHex       string `json:"cleanHex"`
	SpacedHex      string `json:"spacedHex"`
	ByteCount      int    `json:"byteCount"`
	TextUTF8       string `json:"textUtf8"`
	TextGBK        string `json:"textGbk"`
}

// StringHexResult 字符串 ↔ Hex 互转结果
type StringHexResult struct {
	Encoding  string `json:"encoding"`
	Text      string `json:"text"`
	CleanHex  string `json:"cleanHex"`
	SpacedHex string `json:"spacedHex"`
	PrefixHex string `json:"prefixHex"` // 0xAA, 0xBB
	CArrayHex string `json:"cArrayHex"` // { 0xAA, 0xBB }
	GoByteHex string `json:"goByteHex"` // []byte{0xAA, 0xBB}
	EscapeHex string `json:"escapeHex"` // \xAA\xBB
	ByteCount int    `json:"byteCount"`
}

// RadixChecksumResult 进制与校验和结果
type RadixChecksumResult struct {
	Bin         string `json:"bin"`
	Oct         string `json:"oct"`
	Dec         string `json:"dec"`
	Hex         string `json:"hex"`
	Checksum8   string `json:"checksum8"`
	Checksum16  string `json:"checksum16"`
	LRC         string `json:"lrc"`
	BCC         string `json:"bcc"`
	CRC16Modbus string `json:"crc16Modbus"`
	CRC32       string `json:"crc32"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var req RequestPayload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &req); err != nil {
			return nil, fmt.Errorf("解析请求参数失败: %w", err)
		}
	}

	switch req.Action {
	case ActionHexToNum:
		return handleHexToNum(req.Hex, req.Endian)
	case ActionNumToHex:
		return handleNumToHex(req.Number, req.NumType)
	case ActionBase64ToHex:
		return handleBase64ToHex(req.Base64)
	case ActionHexToBase64:
		return handleHexToBase64(req.Hex)
	case ActionStrToHex:
		return handleStrToHex(req.Text, req.Encoding)
	case ActionHexToStr:
		return handleHexToStr(req.Hex, req.Encoding)
	case ActionRadixConvert:
		return handleRadixConvert(req.RadixVal, req.FromBase)
	default:
		return nil, fmt.Errorf("未知操作: %s", req.Action)
	}
}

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

// handleHexToNum 16进制转各类型数值与大小端
func handleHexToNum(rawHex, endian string) (HexToNumResult, error) {
	bytes, err := cleanHexString(rawHex)
	if err != nil {
		return HexToNumResult{}, err
	}

	res := HexToNumResult{
		ByteCount: len(bytes),
		CleanHex:  strings.ToUpper(hex.EncodeToString(bytes)),
		SpacedHex: formatSpacedHex(bytes),
		Endian:    endian,
	}
	if res.Endian == "" {
		res.Endian = "big"
	}

	isLittle := res.Endian == "little"

	// 文本预览
	res.TextUTF8 = string(bytes)
	if gbkDecoder := simplifiedchinese.GBK.NewDecoder(); gbkDecoder != nil {
		if gbkBytes, err := gbkDecoder.Bytes(bytes); err == nil {
			res.TextGBK = string(gbkBytes)
		}
	}

	n := len(bytes)
	if n >= 1 {
		res.Has8 = true
		res.UInt8 = bytes[0]
		res.Int8 = int8(bytes[0])
		res.Bin8 = fmt.Sprintf("%08b", bytes[0])
	}

	if n >= 2 {
		res.Has16 = true
		var u16 uint16
		if isLittle {
			u16 = binary.LittleEndian.Uint16(bytes[:2])
		} else {
			u16 = binary.BigEndian.Uint16(bytes[:2])
		}
		res.UInt16 = u16
		res.Int16 = int16(u16)
		res.Bin16 = fmt.Sprintf("%016b", u16)
	}

	if n >= 4 {
		res.Has32 = true
		var u32 uint32
		if isLittle {
			u32 = binary.LittleEndian.Uint32(bytes[:4])
		} else {
			u32 = binary.BigEndian.Uint32(bytes[:4])
		}
		res.UInt32 = u32
		res.Int32 = int32(u32)
		res.Float32 = math.Float32frombits(u32)
		res.Bin32 = fmt.Sprintf("%032b", u32)
	}

	if n >= 8 {
		res.Has64 = true
		var u64 uint64
		if isLittle {
			u64 = binary.LittleEndian.Uint64(bytes[:8])
		} else {
			u64 = binary.BigEndian.Uint64(bytes[:8])
		}
		res.UInt64 = u64
		res.Int64 = int64(u64)
		res.Float64 = math.Float64frombits(u64)
		res.Bin64 = fmt.Sprintf("%064b", u64)
	}

	return res, nil
}

// handleNumToHex 数值转 16 进制（大小端）
func handleNumToHex(rawNum, numType string) (NumToHexResult, error) {
	valStr := strings.TrimSpace(rawNum)
	res := NumToHexResult{NumType: numType}

	switch numType {
	case "int8":
		v, err := strconv.ParseInt(valStr, 10, 8)
		if err != nil {
			return res, fmt.Errorf("无效的 int8 数值: %w", err)
		}
		b := []byte{byte(v)}
		res.HexBig = fmt.Sprintf("%02X", b[0])
		res.HexLittle = res.HexBig
		res.HexBigSpaced = res.HexBig
		res.HexLitSpaced = res.HexLittle
		res.BinBig = fmt.Sprintf("%08b", b[0])
		res.BinLittle = res.BinBig

	case "uint8":
		v, err := strconv.ParseUint(valStr, 10, 8)
		if err != nil {
			return res, fmt.Errorf("无效的 uint8 数值: %w", err)
		}
		b := []byte{byte(v)}
		res.HexBig = fmt.Sprintf("%02X", b[0])
		res.HexLittle = res.HexBig
		res.HexBigSpaced = res.HexBig
		res.HexLitSpaced = res.HexLittle
		res.BinBig = fmt.Sprintf("%08b", b[0])
		res.BinLittle = res.BinBig

	case "int16", "uint16":
		var u16 uint16
		if numType == "int16" {
			v, err := strconv.ParseInt(valStr, 10, 16)
			if err != nil {
				return res, fmt.Errorf("无效的 int16 数值: %w", err)
			}
			u16 = uint16(v)
		} else {
			v, err := strconv.ParseUint(valStr, 10, 16)
			if err != nil {
				return res, fmt.Errorf("无效的 uint16 数值: %w", err)
			}
			u16 = uint16(v)
		}
		bBig := make([]byte, 2)
		binary.BigEndian.PutUint16(bBig, u16)
		bLit := make([]byte, 2)
		binary.LittleEndian.PutUint16(bLit, u16)

		res.HexBig = strings.ToUpper(hex.EncodeToString(bBig))
		res.HexLittle = strings.ToUpper(hex.EncodeToString(bLit))
		res.HexBigSpaced = formatSpacedHex(bBig)
		res.HexLitSpaced = formatSpacedHex(bLit)
		res.BinBig = fmt.Sprintf("%016b", u16)
		res.BinLittle = fmt.Sprintf("%016b", binary.LittleEndian.Uint16(bLit))

	case "int32", "uint32", "float32":
		var u32 uint32
		if numType == "float32" {
			f, err := strconv.ParseFloat(valStr, 32)
			if err != nil {
				return res, fmt.Errorf("无效的 float32 数值: %w", err)
			}
			u32 = math.Float32bits(float32(f))
		} else if numType == "int32" {
			v, err := strconv.ParseInt(valStr, 10, 32)
			if err != nil {
				return res, fmt.Errorf("无效的 int32 数值: %w", err)
			}
			u32 = uint32(v)
		} else {
			v, err := strconv.ParseUint(valStr, 10, 32)
			if err != nil {
				return res, fmt.Errorf("无效的 uint32 数值: %w", err)
			}
			u32 = uint32(v)
		}
		bBig := make([]byte, 4)
		binary.BigEndian.PutUint32(bBig, u32)
		bLit := make([]byte, 4)
		binary.LittleEndian.PutUint32(bLit, u32)

		res.HexBig = strings.ToUpper(hex.EncodeToString(bBig))
		res.HexLittle = strings.ToUpper(hex.EncodeToString(bLit))
		res.HexBigSpaced = formatSpacedHex(bBig)
		res.HexLitSpaced = formatSpacedHex(bLit)
		res.BinBig = fmt.Sprintf("%032b", u32)
		res.BinLittle = fmt.Sprintf("%032b", binary.LittleEndian.Uint32(bLit))

	case "int64", "uint64", "float64":
		var u64 uint64
		if numType == "float64" {
			f, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				return res, fmt.Errorf("无效的 float64 数值: %w", err)
			}
			u64 = math.Float64bits(f)
		} else if numType == "int64" {
			v, err := strconv.ParseInt(valStr, 10, 64)
			if err != nil {
				return res, fmt.Errorf("无效的 int64 数值: %w", err)
			}
			u64 = uint64(v)
		} else {
			v, err := strconv.ParseUint(valStr, 10, 64)
			if err != nil {
				return res, fmt.Errorf("无效的 uint64 数值: %w", err)
			}
			u64 = v
		}
		bBig := make([]byte, 8)
		binary.BigEndian.PutUint64(bBig, u64)
		bLit := make([]byte, 8)
		binary.LittleEndian.PutUint64(bLit, u64)

		res.HexBig = strings.ToUpper(hex.EncodeToString(bBig))
		res.HexLittle = strings.ToUpper(hex.EncodeToString(bLit))
		res.HexBigSpaced = formatSpacedHex(bBig)
		res.HexLitSpaced = formatSpacedHex(bLit)
		res.BinBig = fmt.Sprintf("%064b", u64)
		res.BinLittle = fmt.Sprintf("%064b", binary.LittleEndian.Uint64(bLit))

	default:
		return res, fmt.Errorf("未知数值类型: %s", numType)
	}

	return res, nil
}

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
