// Package hexconvert numbers.go: 16 进制与多种数值类型（整数/浮点数）及大小端字节序双向转换。
package hexconvert

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/simplifiedchinese"
)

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
		res.Float32Text = formatFloatText(float64(res.Float32), 32)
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
		res.Float64Text = formatFloatText(res.Float64, 64)
		res.Bin64 = fmt.Sprintf("%064b", u64)
	}

	return res, nil
}

func formatFloatText(v float64, bitSize int) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "+Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	default:
		return strconv.FormatFloat(v, 'g', -1, bitSize)
	}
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
