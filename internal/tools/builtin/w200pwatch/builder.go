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
