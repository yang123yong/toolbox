// decoder.go: 腕表报文流解包、Base64/Hex 识别与并包连续拆解引擎
package w200pwatch

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

func parsePackets(rawInput string) ([]ParsePacketResult, error) {
	cleanInput := strings.TrimSpace(rawInput)
	if cleanInput == "" {
		return nil, fmt.Errorf("请输入要解析的 Hex 或 Base64 报文")
	}

	cleanHex := strings.ReplaceAll(cleanInput, " ", "")
	cleanHex = strings.ReplaceAll(cleanHex, "\n", "")
	cleanHex = strings.ReplaceAll(cleanHex, "\r", "")
	cleanHex = strings.ReplaceAll(cleanHex, "\t", "")

	var data []byte

	// 1. 优先尝试 Hex 解码 (要求解码成功且开头为已知 Head 0xBD 或 0xFF)
	hexBytes, hexErr := hex.DecodeString(cleanHex)
	if hexErr == nil && len(hexBytes) > 0 && (hexBytes[0] == 0xBD || hexBytes[0] == 0xFF) {
		data = hexBytes
	}

	// 2. 若 Hex 未成功识别头部，尝试 Base64 解码
	if len(data) == 0 {
		b64Bytes, b64Err := decodeBase64(cleanInput)
		if b64Err == nil && len(b64Bytes) > 0 {
			if b64Bytes[0] == 0xBD || b64Bytes[0] == 0xFF || hasValidHeader(b64Bytes) {
				data = b64Bytes
			} else {
				// 尝试 Base64 解码后的文本是否为 Hex 字符串 (例如 base64("bdf90103..."))
				b64Str := strings.TrimSpace(string(b64Bytes))
				b64HexClean := strings.ReplaceAll(b64Str, " ", "")
				b64HexClean = strings.ReplaceAll(b64HexClean, "\n", "")
				b64HexClean = strings.ReplaceAll(b64HexClean, "\r", "")
				b64HexClean = strings.ReplaceAll(b64HexClean, "\t", "")
				if b64HexBytes, err := hex.DecodeString(b64HexClean); err == nil && len(b64HexBytes) > 0 {
					data = b64HexBytes
				}
			}
		}
	}

	// 3. 兜底逻辑：若前两者均未明确匹配头部，但 Hex 解码无语法错误，使用 Hex 解码结果；若 Hex 失败尝试 Base64
	if len(data) == 0 {
		if b64Bytes, err := decodeBase64(cleanInput); err == nil && len(b64Bytes) > 0 {
			data = b64Bytes
		} else if hexErr == nil {
			data = hexBytes
		} else {
			return nil, fmt.Errorf("非法 Hex 或 Base64 字符串: %v", hexErr)
		}
	}

	var results []ParsePacketResult
	offset := 0

	for offset < len(data) {
		// 检查时间同步回复指令 (FF 开头)
		if data[offset] == 0xFF {
			packet, nextOffset, err := parseTimeCalibPacket(data, offset)
			if err == nil {
				results = append(results, packet)
				offset = nextOffset
				continue
			}
			// 若处于末尾截断，返回明确的错误帧而非静默丢弃
			if offset+10 > len(data) {
				results = append(results, ParsePacketResult{
					RawHex:          strings.ToUpper(hex.EncodeToString(data[offset:])),
					RawHexFormatted: formatHexSpaces(strings.ToUpper(hex.EncodeToString(data[offset:]))),
					ErrorMsg:        err.Error(),
				})
				break
			}
		}

		// 检查标准 0xBD 开头的报文
		if data[offset] == 0xBD {
			packet, nextOffset, err := parseBDPacket(data, offset)
			if err != nil {
				rawSlice := strings.ToUpper(hex.EncodeToString(data[offset:]))
				results = append(results, ParsePacketResult{
					RawHex:          rawSlice,
					RawHexFormatted: formatHexSpaces(rawSlice),
					ErrorMsg:        err.Error(),
				})
				break
			}
			results = append(results, packet)
			offset = nextOffset
		} else {
			offset++
		}
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("未找到有效报文 (报文须以 BD 或 FF 开头)")
	}

	return results, nil
}

func parseTimeCalibPacket(data []byte, start int) (ParsePacketResult, int, error) {
	if start+10 > len(data) {
		return ParsePacketResult{}, start, fmt.Errorf("时间同步报文长度不足 10 字节")
	}

	pktBytes := data[start : start+10]
	if pktBytes[0] != 0xFF || pktBytes[9] != 0xFF {
		return ParsePacketResult{}, start, fmt.Errorf("时间同步报文尾部不是 0xFF")
	}

	seqID := pktBytes[1]
	year := binary.BigEndian.Uint16(pktBytes[2:4])
	month := pktBytes[4]
	day := pktBytes[5]
	hour := pktBytes[6]
	minute := pktBytes[7]
	second := pktBytes[8]

	timeStr := fmt.Sprintf("%04d-%02d-%02d %02d:%02d:%02d", year, month, day, hour, minute, second)

	fields := []FieldKeyValue{
		{Key: "header", Label: "包头 Header", Value: "0xFF", RawBytes: "FF"},
		{Key: "seqId", Label: "序列号 SeqID", Value: fmt.Sprintf("0x%02X", seqID), RawBytes: fmt.Sprintf("%02X", seqID)},
		{Key: "calibTime", Label: "校准时间", Value: timeStr, RawBytes: hex.EncodeToString(pktBytes[2:9])},
		{Key: "end", Label: "包尾 End", Value: "0xFF", RawBytes: "FF"},
	}

	jsonMap := map[string]any{
		"seqId":     seqID,
		"calibTime": timeStr,
	}

	rawUpper := strings.ToUpper(hex.EncodeToString(pktBytes))
	return ParsePacketResult{
		RawHex:          rawUpper,
		RawHexFormatted: formatHexSpaces(rawUpper),
		Header:          "0xFF",
		MsgID:           "FF",
		MsgName:         "服务器时间同步回复",
		Direction:       "下行",
		PayloadHex:      strings.ToUpper(hex.EncodeToString(pktBytes[1:9])),
		ChecksumHex:     "FF",
		CalculatedCheck: "FF",
		CheckValid:      true,
		ParsedFields:    fields,
		ParsedJSON:      jsonMap,
	}, start + 10, nil
}

func parseBDPacket(data []byte, start int) (ParsePacketResult, int, error) {
	if start+3 > len(data) {
		return ParsePacketResult{}, start, fmt.Errorf("BD 帧长度不足（至少需 3 字节：Header + MsgID + Checksum）")
	}

	msgID := data[start+1]
	msgIDHex := fmt.Sprintf("%02X", msgID)

	var payloadLen int
	switch msgID {
	case 0xF9: // 电量计步 (15 Bytes payload + 1 Checksum)
		payloadLen = 15
	case 0x02: // 报警 (6 Bytes payload)
		payloadLen = 6
	case 0xB5: // SOS (5 Bytes payload)
		payloadLen = 5
	case 0x03: // GPS (23 Bytes payload)
		payloadLen = 23
	case 0xD6: // 蓝牙定位 LBE: [type 1B][flag 1B][ts 4B][count 1B][beacons count*5B]
		if start+9 <= len(data) {
			beaconCount := int(data[start+8])
			payloadLen = 7 + beaconCount*5
		} else {
			payloadLen = 27
		}
	case 0x32: // 健康数据 (18 Bytes 或动态 payload)
		if start+3 <= len(data) && data[start+2] == 0x00 { // 动态健康数据: [type 1B][ts 4B][contentLen 2B LE][TLV...]
			if start+9 <= len(data) {
				contentLen := int(binary.LittleEndian.Uint16(data[start+7 : start+9]))
				payloadLen = 7 + contentLen
			} else {
				payloadLen = 18
			}
		} else {
			payloadLen = 18
		}
	case 0xC3: // 充电状态 (5 Bytes payload)
		payloadLen = 5
	case 0xC0: // 下行反馈
		if start+3 <= len(data) {
			tokenLen := int(data[start+2])
			payloadLen = 1 + tokenLen
		} else {
			payloadLen = 2
		}
	case 0x17: // 设置定位频率
		payloadLen = 28
	case 0x28: // 文字下发 / 状态
		if start+8 <= len(data) {
			contentLen := int(data[start+7])
			payloadLen = 6 + contentLen
		} else {
			payloadLen = 6
		}
	case 0xCE: // 综合设置: [ceType 1B][ceValid 1B][contentLen 2B LE][ceBody...]
		if start+6 <= len(data) {
			contentLen := int(binary.LittleEndian.Uint16(data[start+4 : start+6]))
			payloadLen = 4 + contentLen
		} else {
			payloadLen = 4
		}
	default: // 尝试取最可能的已知报文长度
		payloadLen = len(data) - start - 3
		if payloadLen < 1 {
			payloadLen = 1
		}
	}

	totalLen := 2 + payloadLen + 1 // Header(1) + MsgID(1) + Payload(payloadLen) + Checksum(1)
	if start+totalLen > len(data) {
		totalLen = len(data) - start
		payloadLen = totalLen - 3
		if payloadLen < 0 {
			payloadLen = 0
		}
	}

	pktBytes := data[start : start+totalLen]
	payloadBytes := pktBytes[2 : 2+payloadLen]
	actualCheck := pktBytes[len(pktBytes)-1]
	calcCheck := CalculateChecksum(pktBytes[:len(pktBytes)-1])

	msgName, direction := getMsgInfo(msgID)
	fields, jsonMap := parsePayloadByMsgID(msgID, payloadBytes)
	rawUpper := strings.ToUpper(hex.EncodeToString(pktBytes))

	return ParsePacketResult{
		RawHex:          rawUpper,
		RawHexFormatted: formatHexSpaces(rawUpper),
		Header:          "0xBD",
		MsgID:           msgIDHex,
		MsgName:         msgName,
		Direction:       direction,
		PayloadHex:      strings.ToUpper(hex.EncodeToString(payloadBytes)),
		ChecksumHex:     fmt.Sprintf("%02X", actualCheck),
		CalculatedCheck: fmt.Sprintf("%02X", calcCheck),
		CheckValid:      actualCheck == calcCheck,
		ParsedFields:    fields,
		ParsedJSON:      jsonMap,
	}, start + totalLen, nil
}

func decodeBase64(input string) ([]byte, error) {
	s := strings.TrimSpace(input)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\t", "")

	if s == "" {
		return nil, fmt.Errorf("空 Base64 字符串")
	}

	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.URLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

func hasValidHeader(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	for i := 0; i < len(data); i++ {
		if data[i] == 0xBD || data[i] == 0xFF {
			return true
		}
	}
	return false
}
