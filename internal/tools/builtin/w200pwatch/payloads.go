// payloads.go: W200P 各种业务报文载荷（电量、报警、SOS、GPS、健康、充电、文本）解析
package w200pwatch

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
)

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

			lonStr := formatFloat64Safe(lon, 7)
			latStr := formatFloat64Safe(lat, 7)

			fields = append(fields,
				FieldKeyValue{Key: "longitude", Label: "经度 (lon)", Value: fmt.Sprintf("%s %s", lonStr, ew), RawBytes: hex.EncodeToString(payload[0:8])},
				FieldKeyValue{Key: "latitude", Label: "纬度 (lat)", Value: fmt.Sprintf("%s %s", latStr, ns), RawBytes: hex.EncodeToString(payload[8:16])},
				FieldKeyValue{Key: "hemisphere", Label: "方位标识", Value: fmt.Sprintf("%s / %s", ns, ew), RawBytes: hex.EncodeToString(payload[16:18])},
				FieldKeyValue{Key: "status", Label: "定位状态", Value: fmt.Sprintf("%s (%s)", status, statusStr), RawBytes: hex.EncodeToString(payload[18:19])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[19:23])},
			)

			jsonMap["longitude"] = safeJSONFloat64(lon)
			jsonMap["latitude"] = safeJSONFloat64(lat)
			jsonMap["northSouth"] = ns
			jsonMap["eastWest"] = ew
			jsonMap["status"] = statusStr
			jsonMap["timestamp"] = tm
		}

	case 0xD6: // 蓝牙定位信息 (LBE)
		if len(payload) >= 7 {
			lbeType := payload[0]
			flag := payload[1]
			tsSec := binary.LittleEndian.Uint32(payload[2:6])
			tm := time.Unix(int64(tsSec), 0).Local().Format("2006-01-02 15:04:05")
			beaconCount := int(payload[6])

			fields = append(fields,
				FieldKeyValue{Key: "lbeType", Label: "定位类型", Value: fmt.Sprintf("%d", lbeType), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "flag", Label: "标识位", Value: fmt.Sprintf("%d", flag), RawBytes: hex.EncodeToString(payload[1:2])},
				FieldKeyValue{Key: "timestamp", Label: "UTC 时间戳", Value: fmt.Sprintf("%d (%s)", tsSec, tm), RawBytes: hex.EncodeToString(payload[2:6])},
				FieldKeyValue{Key: "beaconCount", Label: "信标数量", Value: fmt.Sprintf("%d 个", beaconCount), RawBytes: hex.EncodeToString(payload[6:7])},
			)

			beacons := make([]map[string]any, 0, beaconCount)
			offset := 7
			for i := 0; i < beaconCount && offset+5 <= len(payload); i++ {
				bSlice := payload[offset : offset+5]
				major := binary.LittleEndian.Uint16(bSlice[0:2])
				minor := binary.LittleEndian.Uint16(bSlice[2:4])
				rssi := int8(bSlice[4])
				offset += 5

				fields = append(fields, FieldKeyValue{
					Key:      fmt.Sprintf("beacon_%d", i+1),
					Label:    fmt.Sprintf("信标 #%d", i+1),
					Value:    fmt.Sprintf("Major=%d, Minor=%d, RSSI=%d dBm", major, minor, rssi),
					RawBytes: hex.EncodeToString(bSlice),
				})
				beacons = append(beacons, map[string]any{
					"major": major,
					"minor": minor,
					"rssi":  rssi,
				})
			}

			jsonMap["lbeType"] = lbeType
			jsonMap["flag"] = flag
			jsonMap["timestamp"] = tm
			jsonMap["beaconCount"] = beaconCount
			jsonMap["beacons"] = beacons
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

	case 0xCE: // 综合设置指令
		if len(payload) >= 4 {
			ceType := payload[0]
			ceValid := payload[1]
			bodyLen := binary.LittleEndian.Uint16(payload[2:4])
			bodyBytes := payload[4:]
			if len(bodyBytes) > int(bodyLen) {
				bodyBytes = bodyBytes[:bodyLen]
			}
			ceTypeName := map[uint8]string{1: "定位功能", 2: "健康采样", 7: "跌落报警开关"}[ceType]
			if ceTypeName == "" {
				ceTypeName = "自定义"
			}
			ceValidName := map[uint8]string{0: "一直有效", 1: "此次生效", 2: "关闭"}[ceValid]
			if ceValidName == "" {
				ceValidName = "未知"
			}
			bodyHex := strings.ToUpper(hex.EncodeToString(bodyBytes))

			fields = append(fields,
				FieldKeyValue{Key: "ceType", Label: "设置类型 (ceType)", Value: fmt.Sprintf("%d (%s)", ceType, ceTypeName), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "ceValid", Label: "有效性 (ceValid)", Value: fmt.Sprintf("%d (%s)", ceValid, ceValidName), RawBytes: hex.EncodeToString(payload[1:2])},
				FieldKeyValue{Key: "bodyLen", Label: "参数长度", Value: fmt.Sprintf("%d 字节", bodyLen), RawBytes: hex.EncodeToString(payload[2:4])},
				FieldKeyValue{Key: "ceBody", Label: "扩展正文 (ceBody)", Value: bodyHex, RawBytes: bodyHex},
			)
			jsonMap["ceType"] = ceType
			jsonMap["ceValid"] = ceValid
			jsonMap["bodyLen"] = bodyLen
			jsonMap["ceBody"] = bodyHex
		}

	case 0xC0: // 下行指令反馈
		if len(payload) >= 1 {
			tokenLen := payload[0]
			ackBody := ""
			if len(payload) > 1 {
				ackBody = strings.ToUpper(hex.EncodeToString(payload[1:]))
			}
			fields = append(fields,
				FieldKeyValue{Key: "tokenLen", Label: "反馈数据长度", Value: fmt.Sprintf("%d 字节", tokenLen), RawBytes: hex.EncodeToString(payload[0:1])},
				FieldKeyValue{Key: "ackPayload", Label: "反馈载荷", Value: ackBody, RawBytes: ackBody},
			)
			jsonMap["tokenLen"] = tokenLen
			jsonMap["ackPayload"] = ackBody
		}

	case 0x17: // 设置定位上报频率
		if len(payload) > 0 {
			rawHex := strings.ToUpper(hex.EncodeToString(payload))
			fields = append(fields,
				FieldKeyValue{Key: "rawConfig", Label: "定位频率配置载荷", Value: fmt.Sprintf("%d 字节", len(payload)), RawBytes: rawHex},
			)
			jsonMap["rawConfig"] = rawHex
		}
	}

	return fields, jsonMap
}

func formatFloat64Safe(v float64, prec int) string {
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 1) {
		return "+Inf"
	}
	if math.IsInf(v, -1) {
		return "-Inf"
	}
	return fmt.Sprintf("%.*f", prec, v)
}

func safeJSONFloat64(v float64) any {
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 1) {
		return "+Inf"
	}
	if math.IsInf(v, -1) {
		return "-Inf"
	}
	return v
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
