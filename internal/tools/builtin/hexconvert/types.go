// Package hexconvert types.go: 统一存放 Hex 进制转换工具的 Action 常量与请求响应数据结构体。
package hexconvert

import (
	"encoding/json"
	"math"
)

const ToolID = "hex-convert"

// Action 常量定义
const (
	ActionHexToNum     = "hex-to-num"
	ActionNumToHex     = "num-to-hex"
	ActionBase64ToHex  = "base64-to-hex"
	ActionHexToBase64  = "hex-to-base64"
	ActionStrToHex     = "str-to-hex"
	ActionHexToStr     = "hex-to-str"
	ActionRadixConvert = "radix-convert"
)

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
	Has32       bool    `json:"has32"`
	Int32       int32   `json:"int32"`
	UInt32      uint32  `json:"uint32"`
	Float32     float32 `json:"float32"`
	Float32Text string  `json:"float32Text,omitempty"`
	Bin32       string  `json:"bin32"`

	// 64 位
	Has64       bool    `json:"has64"`
	Int64       int64   `json:"int64"`
	UInt64      uint64  `json:"uint64"`
	Float64     float64 `json:"float64"`
	Float64Text string  `json:"float64Text,omitempty"`
	Bin64       string  `json:"bin64"`

	// 文本预览
	TextUTF8 string `json:"textUtf8"`
	TextGBK  string `json:"textGbk"`
}

// MarshalJSON 防止 IEEE-754 NaN / ±Inf 浮点位模式导致 encoding/json 序列化失败
func (r HexToNumResult) MarshalJSON() ([]byte, error) {
	type Alias HexToNumResult
	safe := struct {
		Alias
		Float32 *float32 `json:"float32"`
		Float64 *float64 `json:"float64"`
	}{
		Alias: Alias(r),
	}
	f32 := float64(r.Float32)
	if !math.IsNaN(f32) && !math.IsInf(f32, 0) {
		v := r.Float32
		safe.Float32 = &v
	}
	if !math.IsNaN(r.Float64) && !math.IsInf(r.Float64, 0) {
		v := r.Float64
		safe.Float64 = &v
	}
	return json.Marshal(safe)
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
