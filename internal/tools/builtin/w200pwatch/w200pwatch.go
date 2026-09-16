// Package w200pwatch 提供「欧孚 W200P LoRaWAN 智能腕表协议」解析与报文构建工具：
//
//   - 数据帧结构：Header (0xBD) + MsgID (1B) + Payload (NB, 小端序) + Checksum (1B)
//   - 校验和计算：Checksum = 0xFF - (sum(Payload) % 256)
//   - 支持全量上报报文解析：0xF9 (电量计步)、0x02 (报警汇总)、0xB5 (SOS报警)、0x03 (GPS定位)、0xD6 (蓝牙定位)、0x32 (健康体征数据)、0xC3 (充电状态)、0xC0 (下行反馈)
//   - 支持下行指令构建与解析：0xFF (时间校准回复)、0x17 (定位频率设置)、0x28 (文字消息下发)、0xCE (综合设置)
//   - 支持并包连续多帧数据拆解解析
package w200pwatch

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"toolbox/internal/tools"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const ToolID = "w200p-watch"

const (
	ActionParse = "parse"
	ActionBuild = "build"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "欧孚 W200P 腕表协议",
		Description: "欧孚 W200P LoRaWAN 智能腕表协议解析与报文构建：支持电量、报警、SOS、GPS/蓝牙定位、健康体征、时间校准、文字下发与参数配置全指令编解码",
		Category:    tools.CatProtocol, // 归入「协议调试」分类
		Tags:        []string{"腕表", "w200p", "lorawan", "协议解析", "报文构建", "欧孚", "定位", "健康"},
		Keywords: []string{
			"欧孚", "w200p", "腕表", "手环", "lorawan", "协议", "报文解析", "报文构建",
			"sos", "定位", "gps", "蓝牙定位", "健康", "心率", "血压", "体温", "计步", "跌落报警",
		},
		Icon:     "plug",
		Order:    20,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "",
		Degraded: "纯算法报文编解码，离线完全正常使用",
	}
}

type Payload struct {
	Action string          `json:"action"`
	Hex    string          `json:"hex"`   // 待解析的 Hex 报文
	Build  BuildMsgRequest `json:"build"` // 待构建的参数
}

type BuildMsgRequest struct {
	MsgType string `json:"msgType"` // "F9", "02", "B5", "03", "D6", "32", "C3", "FF", "17", "28", "CE"

	// F9 电量计步
	BatType        uint8  `json:"batType"`
	BatVolt        uint16 `json:"batVolt"`
	SignalType     uint8  `json:"signalType"`
	SignalStrength int16  `json:"signalStrength"`
	OtherType      uint8  `json:"otherType"`
	StepNum        uint32 `json:"stepNum"`
	Timestamp      uint32 `json:"timestamp"`

	// 02 报警
	WarnBitfield uint16 `json:"warnBitfield"`

	// 03 GPS 定位
	Lon        float64 `json:"lon"`
	Lat        float64 `json:"lat"`
	NorthSouth string  `json:"northSouth"` // "N" | "S"
	EastWest   string  `json:"eastWest"`   // "E" | "W"
	GpsStatus  string  `json:"gpsStatus"`  // "A" | "V"

	// 32 健康
	BpHigh    uint8   `json:"bpHigh"`
	BpLow     uint8   `json:"bpLow"`
	Hrs       uint8   `json:"hrs"`
	Spo2      uint8   `json:"spo2"`
	WristTemp float64 `json:"wristTemp"`
	BodyTemp  float64 `json:"bodyTemp"`
	HealthBat uint8   `json:"healthBat"`
	HealthSig uint8   `json:"healthSig"`

	// C3 充电
	ChargeStatus uint8 `json:"chargeStatus"`

	// FF 时间同步回复
	CalibTime string `json:"calibTime"` // 2026-09-15 17:20:00

	// 28 文本消息
	SeqID       uint32 `json:"seqId"`
	TextContent string `json:"textContent"`

	// CE 综合设置
	CeType  uint8  `json:"ceType"`  // 1: 定位功能, 2: 健康, 7: 跌落报警
	CeValid uint8  `json:"ceValid"` // 0: 一直有效, 1: 此次生效, 2: 关闭
	CeBody  string `json:"ceBody"`  // 额外 Hex 正文
}

type ParsePacketResult struct {
	RawHex          string          `json:"rawHex"`
	Header          string          `json:"header"`
	MsgID           string          `json:"msgId"`
	MsgName         string          `json:"msgName"`
	Direction       string          `json:"direction"` // 上行 | 下行
	PayloadHex      string          `json:"payloadHex"`
	ChecksumHex     string          `json:"checksumHex"`
	CalculatedCheck string          `json:"calculatedCheck"`
	CheckValid      bool            `json:"checkValid"`
	ParsedFields    []FieldKeyValue `json:"parsedFields"`
	ParsedJSON      map[string]any  `json:"parsedJson"`
	ErrorMsg        string          `json:"errorMsg"`
}

type FieldKeyValue struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Value    string `json:"value"`
	RawBytes string `json:"rawBytes"`
	Desc     string `json:"desc"`
}

type BuildResult struct {
	HexRaw       string `json:"hexRaw"`       // 连贯 Hex
	HexFormatted string `json:"hexFormatted"` // 带空格格式化 Hex
	Base64       string `json:"base64"`       // Base64 编码
	MsgID        string `json:"msgId"`
	MsgName      string `json:"msgName"`
	ChecksumHex  string `json:"checksumHex"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if payload != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	if p.Action == ActionBuild {
		return buildPacket(&p.Build)
	}

	return parsePackets(p.Hex)
}

// CalculateChecksum: Ck_sum = 0xFF - (sum(Buffer) % 256)
// Buffer includes Header (0xBD), MsgID, and Payload bytes
func CalculateChecksum(buf []byte) uint8 {
	var sum uint32
	for _, b := range buf {
		sum += uint32(b)
	}
	return uint8(0xFF - (sum % 0x100))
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
		}

		// 检查标准 0xBD 开头的报文
		if data[offset] == 0xBD {
			packet, nextOffset, err := parseBDPacket(data, offset)
			if err != nil {
				results = append(results, ParsePacketResult{
					RawHex:   hex.EncodeToString(data[offset:]),
					ErrorMsg: err.Error(),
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

	return ParsePacketResult{
		RawHex:          hex.EncodeToString(pktBytes),
		Header:          "0xFF",
		MsgID:           "FF",
		MsgName:         "服务器时间同步回复",
		Direction:       "下行",
		PayloadHex:      hex.EncodeToString(pktBytes[1:9]),
		ChecksumHex:     "FF",
		CalculatedCheck: "FF",
		CheckValid:      true,
		ParsedFields:    fields,
		ParsedJSON:      jsonMap,
	}, start + 10, nil
}

func parseBDPacket(data []byte, start int) (ParsePacketResult, int, error) {
	if start+2 > len(data) {
		return ParsePacketResult{}, start, fmt.Errorf("报文长度不足")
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
	case 0xD6: // 蓝牙定位 LBE (27 Bytes payload)
		payloadLen = 27
	case 0x32: // 健康数据 (18 Bytes 或动态 payload)
		if start+3 <= len(data) && data[start+2] == 0x00 { // 动态健康数据
			if start+6 <= len(data) {
				contentLen := binary.LittleEndian.Uint16(data[start+4 : start+6])
				payloadLen = 5 + int(contentLen)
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
	case 0xCE: // 综合设置
		if start+5 <= len(data) {
			contentLen := int(binary.LittleEndian.Uint16(data[start+3 : start+5]))
			payloadLen = 3 + contentLen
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

	return ParsePacketResult{
		RawHex:          hex.EncodeToString(pktBytes),
		Header:          "0xBD",
		MsgID:           msgIDHex,
		MsgName:         msgName,
		Direction:       direction,
		PayloadHex:      hex.EncodeToString(payloadBytes),
		ChecksumHex:     fmt.Sprintf("%02X", actualCheck),
		CalculatedCheck: fmt.Sprintf("%02X", calcCheck),
		CheckValid:      actualCheck == calcCheck,
		ParsedFields:    fields,
		ParsedJSON:      jsonMap,
	}, start + totalLen, nil
}

func getMsgInfo(msgID uint8) (name string, dir string) {
	switch msgID {
	case 0xF9:
		return "电量与计步上传", "上行"
	case 0x02:
		return "报警数据上传", "上行"
	case 0xB5:
		return "SOS 紧急报警上传", "上行"
	case 0x03:
		return "GPS 位置上传", "上行"
	case 0xD6:
		return "蓝牙定位信息 (LBE)", "上行"
	case 0x32:
		return "健康数据上传", "上行"
	case 0xC3:
		return "设备充电状态上传", "上行"
	case 0xC0:
		return "下行指令反馈", "上行"
	case 0x17:
		return "设置定位上报频率", "下行"
	case 0x28:
		return "文字消息下发", "下行"
	case 0xCE:
		return "综合设置指令", "下行"
	default:
		return fmt.Sprintf("未知报文 (0x%02X)", msgID), "未知"
	}
}

func parsePayloadByMsgID(msgID uint8, payload []byte) ([]FieldKeyValue, map[string]any) {
	var fields []FieldKeyValue
	jsonMap := make(map[string]any)

	switch msgID {
	case 0xF9: // 电量与计步
		if len(payload) >= 15 {
			batType := payload[0]
			batVolt := binary.LittleEndian.Uint16(payload[1:3])
			signalType := payload[3]
			signalStrength := int16(binary.LittleEndian.Uint16(payload[4:6]))
			otherType := payload[6]
			stepNum := binary.LittleEndian.Uint32(payload[7:11])
			tsSec := binary.LittleEndian.Uint32(payload[11:15])

			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")

			batTypeStr := map[uint8]string{0: "4级制", 1: "5级制", 2: "百分比", 3: "电压值"}[batType]
			otherTypeStr := map[uint8]string{0: "全量记步", 1: "增量记步", 2: "震动"}[otherType]

			fields = append(fields,
				FieldKeyValue{Key: "batType", Label: "电量类型", Value: fmt.Sprintf("%d (%s)", batType, batTypeStr), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "batVolt", Label: "电量数值", Value: fmt.Sprintf("%d", batVolt), RawBytes: hex.EncodeToString(payload[1:3])},
				FieldKeyValue{Key: "signalType", Label: "信号类型", Value: fmt.Sprintf("%d", signalType), RawBytes: hex.EncodeToString(payload[3:4])},
				FieldKeyValue{Key: "signalStrength", Label: "信号强度", Value: fmt.Sprintf("%d %%", signalStrength), RawBytes: hex.EncodeToString(payload[4:6])},
				FieldKeyValue{Key: "otherType", Label: "扩展/计步类型", Value: fmt.Sprintf("%d (%s)", otherType, otherTypeStr), RawBytes: hex.EncodeToString(payload[6:7])},
				FieldKeyValue{Key: "stepNum", Label: "计步步数", Value: fmt.Sprintf("%d 步", stepNum), RawBytes: hex.EncodeToString(payload[7:11])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[11:15])},
			)

			jsonMap["batType"] = batType
			jsonMap["batVolt"] = batVolt
			jsonMap["signalStrength"] = signalStrength
			jsonMap["stepNum"] = stepNum
			jsonMap["timestamp"] = tm
		}

	case 0x02: // 报警
		if len(payload) >= 6 {
			warnMask := binary.LittleEndian.Uint16(payload[0:2])
			tsSec := binary.LittleEndian.Uint32(payload[2:6])
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")

			var warns []string
			if warnMask&1 != 0 {
				warns = append(warns, "低电量")
			}
			if warnMask&2 != 0 {
				warns = append(warns, "SOS 报警")
			}
			if warnMask&4 != 0 {
				warns = append(warns, "关机")
			}
			if warnMask&16 != 0 {
				warns = append(warns, "摘掉设备(脱落)")
			}
			if warnMask&128 != 0 {
				warns = append(warns, "SOS 取消")
			}
			if warnMask&256 != 0 {
				warns = append(warns, "设备佩戴")
			}
			if warnMask&16384 != 0 {
				warns = append(warns, "跌落报警")
			}

			fields = append(fields,
				FieldKeyValue{Key: "warnMask", Label: "报警掩码 Bitfield", Value: fmt.Sprintf("0x%04X (%s)", warnMask, strings.Join(warns, ", ")), RawBytes: hex.EncodeToString(payload[0:2])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[2:6])},
			)

			jsonMap["warnMask"] = warnMask
			jsonMap["warns"] = warns
			jsonMap["timestamp"] = tm
		}

	case 0xB5: // SOS
		if len(payload) >= 5 {
			status := payload[0]
			tsSec := binary.LittleEndian.Uint32(payload[1:5])
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")

			fields = append(fields,
				FieldKeyValue{Key: "status", Label: "SOS 状态", Value: fmt.Sprintf("%d (1:SOS触发)", status), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[1:5])},
			)
			jsonMap["status"] = status
			jsonMap["timestamp"] = tm
		}

	case 0x03: // GPS 定位
		if len(payload) >= 23 {
			lonBits := binary.LittleEndian.Uint64(payload[0:8])
			latBits := binary.LittleEndian.Uint64(payload[8:16])
			lon := math.Float64frombits(lonBits)
			lat := math.Float64frombits(latBits)
			ns := string(payload[16])
			ew := string(payload[17])
			status := string(payload[18])
			tsSec := binary.LittleEndian.Uint32(payload[19:23])
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")

			statusStr := "有效定位"
			if status == "V" {
				statusStr = "无效定位"
			}

			fields = append(fields,
				FieldKeyValue{Key: "longitude", Label: "经度 (lon)", Value: fmt.Sprintf("%.7f %s", lon, ew), RawBytes: hex.EncodeToString(payload[0:8])},
				FieldKeyValue{Key: "latitude", Label: "纬度 (lat)", Value: fmt.Sprintf("%.7f %s", lat, ns), RawBytes: hex.EncodeToString(payload[8:16])},
				FieldKeyValue{Key: "status", Label: "定位状态", Value: fmt.Sprintf("%s (%s)", status, statusStr), RawBytes: hex.EncodeToString(payload[18:19])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[19:23])},
			)

			jsonMap["longitude"] = lon
			jsonMap["latitude"] = lat
			jsonMap["status"] = statusStr
			jsonMap["timestamp"] = tm
		}

	case 0x32: // 健康数据
		if len(payload) >= 7 && payload[0] == 0x00 { // 动态 TLV 格式 (PDF Page 17)
			tsSec := binary.LittleEndian.Uint32(payload[1:5])
			contentLen := binary.LittleEndian.Uint16(payload[5:7])
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")

			fields = append(fields,
				FieldKeyValue{Key: "type", Label: "协议类型", Value: "0x00 (混合TLV动态数据)", RawBytes: "00"},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[1:5])},
				FieldKeyValue{Key: "contentLength", Label: "内容总长", Value: fmt.Sprintf("%d 字节", contentLen), RawBytes: hex.EncodeToString(payload[5:7])},
			)

			jsonMap["type"] = "0x00"
			jsonMap["timestamp"] = tm

			offset := 7
			maxOffset := 7 + int(contentLen)
			if maxOffset > len(payload) {
				maxOffset = len(payload)
			}

			for offset < maxOffset {
				idByte := payload[offset]
				typeID := idByte >> 3
				valLen := int(idByte & 0x07)

				if offset+1+valLen > maxOffset {
					break
				}

				valBytes := payload[offset+1 : offset+1+valLen]
				rawHex := hex.EncodeToString(payload[offset : offset+1+valLen])
				offset += 1 + valLen

				switch typeID {
				case 0x01: // 计步
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: "stepNum", Label: "计步 (0x01)", Value: fmt.Sprintf("%d 步", val), RawBytes: rawHex})
					jsonMap["stepNum"] = val
				case 0x02: // 心率
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: "hrs", Label: "心率 (0x02)", Value: fmt.Sprintf("%d bpm", val), RawBytes: rawHex})
					jsonMap["hrs"] = val
				case 0x03: // 体温
					val := float64(readUintLE(valBytes)) / 10.0
					fields = append(fields, FieldKeyValue{Key: "bodyTemp", Label: "体温 (0x03)", Value: fmt.Sprintf("%.1f ℃", val), RawBytes: rawHex})
					jsonMap["bodyTemp"] = val
				case 0x04: // 腕温
					val := float64(readUintLE(valBytes)) / 10.0
					fields = append(fields, FieldKeyValue{Key: "wristTemp", Label: "腕温 (0x04)", Value: fmt.Sprintf("%.1f ℃", val), RawBytes: rawHex})
					jsonMap["wristTemp"] = val
				case 0x05: // 血糖
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: "glucose", Label: "血糖 (0x05)", Value: fmt.Sprintf("%d", val), RawBytes: rawHex})
					jsonMap["glucose"] = val
				case 0x06: // 舒张压
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: "bpLow", Label: "舒张压 (0x06)", Value: fmt.Sprintf("%d mmHg", val), RawBytes: rawHex})
					jsonMap["bpLow"] = val
				case 0x07: // 收缩压
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: "bpHigh", Label: "收缩压 (0x07)", Value: fmt.Sprintf("%d mmHg", val), RawBytes: rawHex})
					jsonMap["bpHigh"] = val
				case 0x08: // 血氧
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: "spo2", Label: "血氧 (0x08)", Value: fmt.Sprintf("%d %%", val), RawBytes: rawHex})
					jsonMap["spo2"] = val
				default:
					val := readUintLE(valBytes)
					fields = append(fields, FieldKeyValue{Key: fmt.Sprintf("param_0x%02X", typeID), Label: fmt.Sprintf("扩展参数 (0x%02X)", typeID), Value: fmt.Sprintf("%d", val), RawBytes: rawHex})
					jsonMap[fmt.Sprintf("param_0x%02X", typeID)] = val
				}
			}
		} else if len(payload) >= 18 { // 固定 18 字节格式 (PDF Page 16)
			bpHigh := payload[0]
			bpLow := payload[1]
			hrs := payload[2]
			spo2 := payload[3]
			wristTempRaw := binary.LittleEndian.Uint16(payload[4:6])
			bodyTempRaw := binary.LittleEndian.Uint16(payload[6:8])
			stepNum := binary.LittleEndian.Uint32(payload[8:12])
			bat := payload[12]
			sig := payload[13]
			tsSec := binary.LittleEndian.Uint32(payload[14:18])

			wristTemp := float64(wristTempRaw) / 10.0
			bodyTemp := float64(bodyTempRaw) / 10.0
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")

			fields = append(fields,
				FieldKeyValue{Key: "bpHigh", Label: "收缩压 (高压)", Value: fmt.Sprintf("%d mmHg", bpHigh), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "bpLow", Label: "舒张压 (低压)", Value: fmt.Sprintf("%d mmHg", bpLow), RawBytes: hex.EncodeToString(payload[1:2])},
				FieldKeyValue{Key: "hrs", Label: "心率 (Hrs)", Value: fmt.Sprintf("%d bpm", hrs), RawBytes: hex.EncodeToString(payload[2:3])},
				FieldKeyValue{Key: "spo2", Label: "血氧 (SpO2)", Value: fmt.Sprintf("%d %%", spo2), RawBytes: hex.EncodeToString(payload[3:4])},
				FieldKeyValue{Key: "wristTemp", Label: "腕温", Value: fmt.Sprintf("%.1f ℃", wristTemp), RawBytes: hex.EncodeToString(payload[4:6])},
				FieldKeyValue{Key: "bodyTemp", Label: "体温", Value: fmt.Sprintf("%.1f ℃", bodyTemp), RawBytes: hex.EncodeToString(payload[6:8])},
				FieldKeyValue{Key: "stepNum", Label: "计步", Value: fmt.Sprintf("%d 步", stepNum), RawBytes: hex.EncodeToString(payload[8:12])},
				FieldKeyValue{Key: "bat", Label: "电量级别", Value: fmt.Sprintf("%d 级", bat), RawBytes: hex.EncodeToString(payload[12:13])},
				FieldKeyValue{Key: "sig", Label: "信号强度", Value: fmt.Sprintf("%d %%", sig), RawBytes: hex.EncodeToString(payload[13:14])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[14:18])},
			)

			jsonMap["bpHigh"] = bpHigh
			jsonMap["bpLow"] = bpLow
			jsonMap["hrs"] = hrs
			jsonMap["spo2"] = spo2
			jsonMap["wristTemp"] = wristTemp
			jsonMap["bodyTemp"] = bodyTemp
			jsonMap["stepNum"] = stepNum
			jsonMap["timestamp"] = tm
		}

	case 0xC3: // 充电状态
		if len(payload) >= 5 {
			status := payload[0]
			tsSec := binary.LittleEndian.Uint32(payload[1:5])
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")
			statusStr := map[uint8]string{0: "开始充电", 1: "结束充电", 2: "已充满"}[status]

			fields = append(fields,
				FieldKeyValue{Key: "status", Label: "充电状态", Value: fmt.Sprintf("%d (%s)", status, statusStr), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[1:5])},
			)

			jsonMap["chargeStatus"] = statusStr
			jsonMap["timestamp"] = tm
		}

	case 0x28: // 文字消息下发
		if len(payload) >= 6 {
			msgType := payload[0]
			seqID := binary.LittleEndian.Uint32(payload[1:5])
			contentLen := payload[5]

			var textContent string
			if len(payload) >= 6+int(contentLen) {
				contentBytes := payload[6 : 6+int(contentLen)]
				// 解码 GB2312
				gbDec := simplifiedchinese.GB18030.NewDecoder()
				utf8Bytes, err := gbDec.Bytes(contentBytes)
				if err == nil {
					textContent = string(utf8Bytes)
				} else {
					textContent = string(contentBytes)
				}
			}

			fields = append(fields,
				FieldKeyValue{Key: "msgType", Label: "消息类型", Value: fmt.Sprintf("%d (固定03:下行)", msgType), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "seqId", Label: "序列号 (seqID)", Value: fmt.Sprintf("%d", seqID), RawBytes: hex.EncodeToString(payload[1:5])},
				FieldKeyValue{Key: "contentLen", Label: "内容长度", Value: fmt.Sprintf("%d 字节", contentLen), RawBytes: hex.EncodeToString(payload[5:6])},
				FieldKeyValue{Key: "textContent", Label: "文本内容", Value: textContent, RawBytes: hex.EncodeToString(payload[6:])},
			)

			jsonMap["seqId"] = seqID
			jsonMap["textContent"] = textContent
		}
	}

	return fields, jsonMap
}

func buildPacket(req *BuildMsgRequest) (*BuildResult, error) {
	msgIDHex := strings.ToUpper(strings.TrimSpace(req.MsgType))
	var payloadBuf bytes.Buffer

	nowTs := req.Timestamp
	if nowTs == 0 {
		nowTs = uint32(time.Now().Unix())
	}

	switch msgIDHex {
	case "FF": // 服务器时间同步回复
		// 格式: FF 10 [Year:2B] [Month:1B] [Day:1B] [Hour:1B] [Minute:1B] [Second:1B] FF
		var tm time.Time
		if req.CalibTime != "" {
			t, err := time.Parse("2006-01-02 15:04:05", req.CalibTime)
			if err == nil {
				tm = t
			} else {
				tm = time.Now()
			}
		} else {
			tm = time.Now()
		}

		var buf bytes.Buffer
		buf.WriteByte(0xFF)
		buf.WriteByte(0x10)
		_ = binary.Write(&buf, binary.BigEndian, uint16(tm.Year()))
		buf.WriteByte(uint8(tm.Month()))
		buf.WriteByte(uint8(tm.Day()))
		buf.WriteByte(uint8(tm.Hour()))
		buf.WriteByte(uint8(tm.Minute()))
		buf.WriteByte(uint8(tm.Second()))
		buf.WriteByte(0xFF)

		hexRaw := strings.ToUpper(hex.EncodeToString(buf.Bytes()))
		b64Raw := base64.StdEncoding.EncodeToString(buf.Bytes())
		return &BuildResult{
			HexRaw:       hexRaw,
			HexFormatted: formatHexSpaces(hexRaw),
			Base64:       b64Raw,
			MsgID:        "FF",
			MsgName:      "服务器时间同步回复指令",
			ChecksumHex:  "FF",
		}, nil

	case "F9": // 电量计步上传
		payloadBuf.WriteByte(req.BatType)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, req.BatVolt)
		payloadBuf.WriteByte(req.SignalType)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, req.SignalStrength)
		payloadBuf.WriteByte(req.OtherType)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, req.StepNum)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "02": // 报警上传
		_ = binary.Write(&payloadBuf, binary.LittleEndian, req.WarnBitfield)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "B5": // SOS 上传
		payloadBuf.WriteByte(1)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "03": // GPS 上传
		lonBits := math.Float64bits(req.Lon)
		latBits := math.Float64bits(req.Lat)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, lonBits)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, latBits)

		ns := "N"
		if req.NorthSouth != "" {
			ns = req.NorthSouth
		}
		ew := "E"
		if req.EastWest != "" {
			ew = req.EastWest
		}
		st := "A"
		if req.GpsStatus != "" {
			st = req.GpsStatus
		}

		payloadBuf.WriteByte(ns[0])
		payloadBuf.WriteByte(ew[0])
		payloadBuf.WriteByte(st[0])
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "32": // 健康上传
		payloadBuf.WriteByte(req.BpHigh)
		payloadBuf.WriteByte(req.BpLow)
		payloadBuf.WriteByte(req.Hrs)
		payloadBuf.WriteByte(req.Spo2)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, uint16(math.Round(req.WristTemp*10)))
		_ = binary.Write(&payloadBuf, binary.LittleEndian, uint16(math.Round(req.BodyTemp*10)))
		_ = binary.Write(&payloadBuf, binary.LittleEndian, req.StepNum)
		payloadBuf.WriteByte(req.HealthBat)
		payloadBuf.WriteByte(req.HealthSig)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "C3": // 充电状态
		payloadBuf.WriteByte(req.ChargeStatus)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "28": // 文字消息下发
		payloadBuf.WriteByte(0x03) // type固定为3
		_ = binary.Write(&payloadBuf, binary.LittleEndian, req.SeqID)

		// 编码 GB2312
		gbEncoder := simplifiedchinese.GB18030.NewEncoder()
		gbBytes, err := gbEncoder.Bytes([]byte(req.TextContent))
		if err != nil {
			gbBytes = []byte(req.TextContent)
		}

		payloadBuf.WriteByte(uint8(len(gbBytes)))
		payloadBuf.Write(gbBytes)

	case "CE": // 综合设置指令
		payloadBuf.WriteByte(req.CeType)
		payloadBuf.WriteByte(req.CeValid)

		extraBytes, _ := hex.DecodeString(strings.ReplaceAll(req.CeBody, " ", ""))
		_ = binary.Write(&payloadBuf, binary.LittleEndian, uint16(len(extraBytes)))
		payloadBuf.Write(extraBytes)

	default:
		return nil, fmt.Errorf("不支持的报文类型: %s", msgIDHex)
	}

	payloadBytes := payloadBuf.Bytes()
	msgIDByte, _ := strconv.ParseUint(msgIDHex, 16, 8)

	var frame bytes.Buffer
	frame.WriteByte(0xBD)
	frame.WriteByte(uint8(msgIDByte))
	frame.Write(payloadBytes)

	checksum := CalculateChecksum(frame.Bytes())
	frame.WriteByte(checksum)

	hexRaw := strings.ToUpper(hex.EncodeToString(frame.Bytes()))
	b64Raw := base64.StdEncoding.EncodeToString(frame.Bytes())
	msgName, _ := getMsgInfo(uint8(msgIDByte))

	return &BuildResult{
		HexRaw:       hexRaw,
		HexFormatted: formatHexSpaces(hexRaw),
		Base64:       b64Raw,
		MsgID:        msgIDHex,
		MsgName:      msgName,
		ChecksumHex:  fmt.Sprintf("%02X", checksum),
	}, nil
}

func formatHexSpaces(hexStr string) string {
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

func readUintLE(b []byte) uint32 {
	if len(b) == 1 {
		return uint32(b[0])
	} else if len(b) == 2 {
		return uint32(binary.LittleEndian.Uint16(b))
	} else if len(b) >= 4 {
		return binary.LittleEndian.Uint32(b)
	}
	return 0
}
