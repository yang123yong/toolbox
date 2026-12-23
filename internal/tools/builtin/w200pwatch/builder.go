// builder.go: W200P 腕表下行控制与上行模拟报文拼装构建器
package w200pwatch

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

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
		calib := strings.TrimSpace(req.CalibTime)
		if calib != "" {
			t, err := time.Parse("2006-01-02 15:04:05", calib)
			if err != nil {
				return nil, fmt.Errorf("校准时间格式无效 %q（请按 YYYY-MM-DD HH:mm:ss 输入）", req.CalibTime)
			}
			tm = t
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
		if math.IsNaN(req.Lon) || math.IsInf(req.Lon, 0) || req.Lon < -180 || req.Lon > 180 {
			return nil, fmt.Errorf("经度超出合法范围 (-180~180): %v", req.Lon)
		}
		if math.IsNaN(req.Lat) || math.IsInf(req.Lat, 0) || req.Lat < -90 || req.Lat > 90 {
			return nil, fmt.Errorf("纬度超出合法范围 (-90~90): %v", req.Lat)
		}

		ns := strings.ToUpper(strings.TrimSpace(req.NorthSouth))
		if ns == "" {
			ns = "N"
		}
		if ns != "N" && ns != "S" {
			return nil, fmt.Errorf("南北纬标识无效 %q（仅支持 N 或 S）", req.NorthSouth)
		}
		ew := strings.ToUpper(strings.TrimSpace(req.EastWest))
		if ew == "" {
			ew = "E"
		}
		if ew != "E" && ew != "W" {
			return nil, fmt.Errorf("东西经标识无效 %q（仅支持 E 或 W）", req.EastWest)
		}
		st := strings.ToUpper(strings.TrimSpace(req.GpsStatus))
		if st == "" {
			st = "A"
		}
		if st != "A" && st != "V" {
			return nil, fmt.Errorf("定位状态标识无效 %q（仅支持 A 或 V）", req.GpsStatus)
		}

		lonBits := math.Float64bits(req.Lon)
		latBits := math.Float64bits(req.Lat)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, lonBits)
		_ = binary.Write(&payloadBuf, binary.LittleEndian, latBits)
		payloadBuf.WriteByte(ns[0])
		payloadBuf.WriteByte(ew[0])
		payloadBuf.WriteByte(st[0])
		_ = binary.Write(&payloadBuf, binary.LittleEndian, nowTs)

	case "32": // 健康上传
		if req.WristTemp < 0 || req.WristTemp > 100 || math.IsNaN(req.WristTemp) {
			return nil, fmt.Errorf("腕温数值无效（须在 0~100 ℃之间）: %v", req.WristTemp)
		}
		if req.BodyTemp < 0 || req.BodyTemp > 100 || math.IsNaN(req.BodyTemp) {
			return nil, fmt.Errorf("体温数值无效（须在 0~100 ℃之间）: %v", req.BodyTemp)
		}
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

		// 编码 GB18030（兼容 GB2312/GBK）
		gbEncoder := simplifiedchinese.GB18030.NewEncoder()
		gbBytes, err := gbEncoder.Bytes([]byte(req.TextContent))
		if err != nil {
			gbBytes = []byte(req.TextContent)
		}
		if len(gbBytes) > 255 {
			return nil, fmt.Errorf("文本 GB 编码后长度为 %d 字节，超出单帧上限 255 字节", len(gbBytes))
		}

		payloadBuf.WriteByte(uint8(len(gbBytes)))
		payloadBuf.Write(gbBytes)

	case "CE": // 综合设置指令
		payloadBuf.WriteByte(req.CeType)
		payloadBuf.WriteByte(req.CeValid)

		ceHex := cleanCeHex(req.CeBody)
		if len(ceHex)%2 != 0 {
			return nil, fmt.Errorf("综合设置扩展 Hex (%q) 字符数必须为偶数", req.CeBody)
		}
		extraBytes, err := hex.DecodeString(ceHex)
		if err != nil {
			return nil, fmt.Errorf("综合设置扩展 Hex 格式无效: %w", err)
		}
		if len(extraBytes) > 0xFFFF {
			return nil, fmt.Errorf("综合设置扩展 Hex 长度 %d 字节，超出 2 字节长度字段上限 65535", len(extraBytes))
		}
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

func cleanCeHex(s string) string {
	s = strings.ReplaceAll(s, "0x", "")
	s = strings.ReplaceAll(s, "0X", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "\t", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	return s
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
