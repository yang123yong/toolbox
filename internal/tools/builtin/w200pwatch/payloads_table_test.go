package w200pwatch

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func fieldByKey(fields []FieldKeyValue, key string) (FieldKeyValue, bool) {
	for _, f := range fields {
		if f.Key == key {
			return f, true
		}
	}
	return FieldKeyValue{}, false
}

func fieldKeys(fields []FieldKeyValue) string {
	keys := make([]string, 0, len(fields))
	for _, f := range fields {
		keys = append(keys, f.Key)
	}
	return strings.Join(keys, ",")
}

func le16(v uint16) []byte { b := make([]byte, 2); binary.LittleEndian.PutUint16(b, v); return b }
func le32(v uint32) []byte { b := make([]byte, 4); binary.LittleEndian.PutUint32(b, v); return b }
func le64(v uint64) []byte { b := make([]byte, 8); binary.LittleEndian.PutUint64(b, v); return b }

func TestGetMsgInfoTable(t *testing.T) {
	cases := []struct {
		msgID   uint8
		wantSub string
		wantDir string
	}{
		{0xF9, "电量与计步", "上行"},
		{0x02, "报警数据上传", "上行"},
		{0xB5, "SOS 紧急报警", "上行"},
		{0x03, "GPS 位置", "上行"},
		{0xD6, "蓝牙定位", "上行"},
		{0x32, "健康数据", "上行"},
		{0xC3, "设备充电状态", "上行"},
		{0xC0, "下行指令反馈", "上行"},
		{0x17, "设置定位上报频率", "下行"},
		{0x28, "文字消息下发", "下行"},
		{0xCE, "综合设置指令", "下行"},
		{0x99, "未知报文 (0x99)", "未知"},
	}
	for _, tc := range cases {
		name, dir := getMsgInfo(tc.msgID)
		if !strings.Contains(name, tc.wantSub) || dir != tc.wantDir {
			t.Fatalf("getMsgInfo(0x%02X) = (%q, %q)，期望名称含 %q 且方向 %q", tc.msgID, name, dir, tc.wantSub, tc.wantDir)
		}
	}
}

func TestParsePayloadTruncatedTable(t *testing.T) {
	cases := []struct {
		name    string
		msgID   uint8
		payload []byte
	}{
		{"F9 少一字节", 0xF9, make([]byte, 14)},
		{"02 报警长度不足", 0x02, make([]byte, 5)},
		{"B5 SOS 长度不足", 0xB5, make([]byte, 4)},
		{"03 GPS 长度不足", 0x03, make([]byte, 22)},
		{"D6 蓝牙定位长度不足", 0xD6, make([]byte, 6)},
		{"32 TLV 头长度不足", 0x32, []byte{0x00, 1, 2, 3, 4, 5}},
		{"32 固定格式长度不足", 0x32, append([]byte{0x01}, make([]byte, 16)...)},
		{"C3 充电长度不足", 0xC3, make([]byte, 4)},
		{"28 文本长度不足", 0x28, make([]byte, 5)},
		{"CE 设置长度不足", 0xCE, make([]byte, 3)},
		{"C0 空载荷", 0xC0, nil},
		{"17 空载荷", 0x17, nil},
		{"未知消息号", 0x99, []byte{1, 2, 3, 4, 5}},
		{"空载荷", 0xF9, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fields, m := parsePayloadByMsgID(tc.msgID, tc.payload)
			if len(fields) != 0 {
				t.Fatalf("截断载荷不应解析出字段，实际: %s", fieldKeys(fields))
			}
			if len(m) != 0 {
				t.Fatalf("截断载荷不应解析出 JSON 字段，实际: %v", m)
			}
		})
	}
}

func TestParsePayloadF9Table(t *testing.T) {
	payload := make([]byte, 0, 15)
	payload = append(payload, 2)                   // batType: 百分比
	payload = append(payload, le16(3800)...)       // batVolt
	payload = append(payload, 1)                   // signalType
	payload = append(payload, le16(0xFFB5)...)     // signalStrength = -75
	payload = append(payload, 1)                   // otherType: 增量记步
	payload = append(payload, le32(12345)...)      // stepNum
	payload = append(payload, le32(1700000000)...) // tsSec

	fields, m := parsePayloadByMsgID(0xF9, payload)
	wantKeys := "batType,batVolt,signalType,signalStrength,otherType,stepNum,timestamp"
	if got := fieldKeys(fields); got != wantKeys {
		t.Fatalf("字段顺序不一致：实际 %s，期望 %s", got, wantKeys)
	}
	if m["batType"] != uint8(2) || m["batVolt"] != uint16(3800) || m["signalStrength"] != int16(-75) || m["stepNum"] != uint32(12345) {
		t.Fatalf("JSON 字段解析异常: %v", m)
	}
	if ts, ok := m["timestamp"].(string); !ok || ts == "" {
		t.Fatalf("timestamp 应为非空字符串，实际 %v", m["timestamp"])
	}
	if f, _ := fieldByKey(fields, "batType"); !strings.Contains(f.Value, "2 (百分比)") {
		t.Fatalf("batType 枚举文案异常: %q", f.Value)
	}
	if f, _ := fieldByKey(fields, "stepNum"); !strings.Contains(f.Value, "12345 步") {
		t.Fatalf("stepNum 文案异常: %q", f.Value)
	}
	if f, _ := fieldByKey(fields, "signalStrength"); !strings.Contains(f.Value, "-75") {
		t.Fatalf("signalStrength 文案异常: %q", f.Value)
	}
}

func TestParsePayloadAlarmTable(t *testing.T) {
	build := func(mask uint16) []byte {
		payload := make([]byte, 0, 6)
		payload = append(payload, le16(mask)...)
		payload = append(payload, le32(1700000000)...)
		return payload
	}

	fields, m := parsePayloadByMsgID(0x02, build(1|2|4|16|128|256|16384))
	if got := fieldKeys(fields); got != "warnMask,timestamp" {
		t.Fatalf("字段列表异常: %s", got)
	}
	if m["warnMask"] != uint16(16791) {
		t.Fatalf("warnMask 解析异常: %v", m["warnMask"])
	}
	warns, ok := m["warns"].([]string)
	if !ok || len(warns) != 7 {
		t.Fatalf("报警位展开数量异常: %v", m["warns"])
	}
	wantOrder := []string{"低电量", "SOS 报警", "关机", "摘掉设备(脱落)", "SOS 取消", "设备佩戴", "跌落报警"}
	for i, want := range wantOrder {
		if warns[i] != want {
			t.Fatalf("warns[%d] = %q，期望 %q", i, warns[i], want)
		}
	}

	// 掩码为 0 时不产生任何报警项
	_, m0 := parsePayloadByMsgID(0x02, build(0))
	if w, ok := m0["warns"].([]string); !ok || len(w) != 0 {
		t.Fatalf("掩码 0 不应产生报警项: %v", m0["warns"])
	}
}

func TestParsePayloadSosAndGpsTable(t *testing.T) {
	// SOS
	sosPayload := append([]byte{1}, le32(1700000000)...)
	fields, m := parsePayloadByMsgID(0xB5, sosPayload)
	if got := fieldKeys(fields); got != "status,timestamp" {
		t.Fatalf("SOS 字段列表异常: %s", got)
	}
	if m["status"] != uint8(1) {
		t.Fatalf("SOS 状态解析异常: %v", m["status"])
	}
	if f, _ := fieldByKey(fields, "status"); !strings.Contains(f.Value, "1 (1:SOS触发)") {
		t.Fatalf("SOS 状态文案异常: %q", f.Value)
	}

	buildGPS := func(lon, lat float64, ns, ew byte, status byte) []byte {
		payload := make([]byte, 0, 23)
		payload = append(payload, le64(math.Float64bits(lon))...)
		payload = append(payload, le64(math.Float64bits(lat))...)
		payload = append(payload, ns, ew, status)
		payload = append(payload, le32(1700000000)...)
		return payload
	}

	fields, m = parsePayloadByMsgID(0x03, buildGPS(116.397, 39.909, 'N', 'E', 'A'))
	if got := fieldKeys(fields); got != "longitude,latitude,hemisphere,status,timestamp" {
		t.Fatalf("GPS 字段列表异常: %s", got)
	}
	if m["longitude"] != 116.397 || m["latitude"] != 39.909 {
		t.Fatalf("GPS 经纬度解析异常: lon=%v lat=%v", m["longitude"], m["latitude"])
	}
	if m["northSouth"] != "N" || m["eastWest"] != "E" || m["status"] != "有效定位" {
		t.Fatalf("GPS 方位/状态解析异常: %v", m)
	}

	_, mv := parsePayloadByMsgID(0x03, buildGPS(0, 0, 'S', 'W', 'V'))
	if mv["status"] != "无效定位" {
		t.Fatalf("无效定位状态文案异常: %v", mv["status"])
	}

	// NaN 经纬度必须降级为字符串，保证 json.Marshal 不失败
	_, mn := parsePayloadByMsgID(0x03, buildGPS(math.NaN(), math.Inf(1), 'N', 'E', 'A'))
	if mn["longitude"] != "NaN" || mn["latitude"] != "+Inf" {
		t.Fatalf("非有限经纬度未降级为文本: %v", mn)
	}
	if _, err := json.Marshal(mn); err != nil {
		t.Fatalf("含非有限经纬度的 JSON 不应序列化失败: %v", err)
	}
}

func TestParsePayloadD6Table(t *testing.T) {
	build := func(beaconCount byte, beacons ...[]byte) []byte {
		payload := make([]byte, 0, 7+len(beacons)*5)
		payload = append(payload, 1, 0)
		payload = append(payload, le32(1700000000)...)
		payload = append(payload, beaconCount)
		for _, b := range beacons {
			payload = append(payload, b...)
		}
		return payload
	}
	beacon := func(major, minor uint16, rssi int8) []byte {
		b := make([]byte, 0, 5)
		b = append(b, le16(major)...)
		b = append(b, le16(minor)...)
		b = append(b, byte(rssi))
		return b
	}

	fields, m := parsePayloadByMsgID(0xD6, build(2, beacon(1, 2, -60), beacon(3, 4, -70)))
	if got := fieldKeys(fields); got != "lbeType,flag,timestamp,beaconCount,beacon_1,beacon_2" {
		t.Fatalf("D6 字段列表异常: %s", got)
	}
	if m["beaconCount"] != 2 {
		t.Fatalf("beaconCount 解析异常: %v", m["beaconCount"])
	}
	list, ok := m["beacons"].([]map[string]any)
	if !ok || len(list) != 2 {
		t.Fatalf("beacons 数量异常: %v", m["beacons"])
	}
	if list[0]["major"] != uint16(1) || list[0]["minor"] != uint16(2) || list[0]["rssi"] != int8(-60) {
		t.Fatalf("beacon_1 解析异常: %v", list[0])
	}
	if list[1]["major"] != uint16(3) || list[1]["rssi"] != int8(-70) {
		t.Fatalf("beacon_2 解析异常: %v", list[1])
	}

	// 声明 5 个信标但只携带 1 个：只解析实际存在的，不能越界
	_, mShort := parsePayloadByMsgID(0xD6, build(5, beacon(7, 8, -50)))
	if got := len(mShort["beacons"].([]map[string]any)); got != 1 {
		t.Fatalf("截断信标列表应只解析 1 个，实际 %d", got)
	}
	// 声明 0 个信标
	_, mZero := parsePayloadByMsgID(0xD6, build(0))
	if got := len(mZero["beacons"].([]map[string]any)); got != 0 {
		t.Fatalf("0 个信标应返回空列表，实际 %d", got)
	}
}

func TestParsePayloadHealthTable(t *testing.T) {
	t.Run("固定 18 字节格式", func(t *testing.T) {
		payload := make([]byte, 0, 18)
		payload = append(payload, 120, 80, 72, 98)     // 血压/心率/血氧
		payload = append(payload, le16(365)...)        // 腕温 36.5
		payload = append(payload, le16(368)...)        // 体温 36.8
		payload = append(payload, le32(1000)...)       // 计步
		payload = append(payload, 80, 90)              // 电量/信号
		payload = append(payload, le32(1700000000)...) // 时间戳

		fields, m := parsePayloadByMsgID(0x32, payload)
		wantKeys := "bpHigh,bpLow,hrs,spo2,wristTemp,bodyTemp,stepNum,bat,sig,timestamp"
		if got := fieldKeys(fields); got != wantKeys {
			t.Fatalf("固定格式字段列表异常: %s", got)
		}
		if m["bpHigh"] != uint8(120) || m["bpLow"] != uint8(80) || m["hrs"] != uint8(72) || m["spo2"] != uint8(98) {
			t.Fatalf("健康指标解析异常: %v", m)
		}
		if m["wristTemp"] != 36.5 || m["bodyTemp"] != 36.8 || m["stepNum"] != uint32(1000) {
			t.Fatalf("体温/计步解析异常: %v", m)
		}
	})

	t.Run("动态 TLV 格式", func(t *testing.T) {
		tlv := []byte{
			(0x01 << 3) | 2, 0x39, 0x05, // 计步 2 字节 = 1337
			(0x02 << 3) | 1, 78, // 心率 1 字节 = 78
			(0x1F << 3) | 1, 7, // 未知扩展参数 1 字节 = 7
		}
		payload := make([]byte, 0, 7+len(tlv))
		payload = append(payload, 0x00)
		payload = append(payload, le32(1700000000)...)
		payload = append(payload, le16(uint16(len(tlv)))...)
		payload = append(payload, tlv...)

		fields, m := parsePayloadByMsgID(0x32, payload)
		if got := fieldKeys(fields); got != "type,timestamp,contentLength,stepNum,hrs,param_0x1F" {
			t.Fatalf("TLV 字段列表异常: %s", got)
		}
		if m["stepNum"] != uint32(1337) || m["hrs"] != uint32(78) || m["param_0x1F"] != uint32(7) {
			t.Fatalf("TLV 参数解析异常: %v", m)
		}
	})

	t.Run("TLV 截断时停止解析且不越界", func(t *testing.T) {
		// 声明一个需要 4 字节值的条目，但载荷只剩 1 字节
		payload := []byte{0x00, 1, 2, 3, 4, 0x03, 0x00, (0x01 << 3) | 4, 0x05}
		fields, m := parsePayloadByMsgID(0x32, payload)
		if got := fieldKeys(fields); got != "type,timestamp,contentLength" {
			t.Fatalf("截断 TLV 不应解析出条目，实际字段: %s", got)
		}
		if _, exists := m["stepNum"]; exists {
			t.Fatalf("截断 TLV 不应写入 stepNum: %v", m)
		}
	})

	t.Run("contentLength 大于实际载荷时按实际长度收敛", func(t *testing.T) {
		payload := []byte{0x00, 1, 2, 3, 4, 0xFF, 0x00, (0x02 << 3) | 1, 66}
		_, m := parsePayloadByMsgID(0x32, payload)
		if m["hrs"] != uint32(66) {
			t.Fatalf("contentLength 超长时仍应解析实际载荷: %v", m)
		}
	})
}

func TestParsePayloadMiscTable(t *testing.T) {
	t.Run("C3 充电状态枚举", func(t *testing.T) {
		cases := map[byte]string{0: "开始充电", 1: "结束充电", 2: "已充满", 9: ""}
		for status, want := range cases {
			payload := append([]byte{status}, le32(1700000000)...)
			fields, m := parsePayloadByMsgID(0xC3, payload)
			if got := fieldKeys(fields); got != "status,timestamp" {
				t.Fatalf("C3 字段列表异常: %s", got)
			}
			if m["chargeStatus"] != want {
				t.Fatalf("充电状态 %d 文案 = %v，期望 %q", status, m["chargeStatus"], want)
			}
		}
	})

	t.Run("28 文本消息与 GB2312 解码", func(t *testing.T) {
		ascii := append([]byte{3}, le32(42)...)
		ascii = append(ascii, 5)
		ascii = append(ascii, []byte("hello")...)
		fields, m := parsePayloadByMsgID(0x28, ascii)
		if got := fieldKeys(fields); got != "msgType,seqId,contentLen,textContent" {
			t.Fatalf("28 字段列表异常: %s", got)
		}
		if m["seqId"] != uint32(42) || m["textContent"] != "hello" {
			t.Fatalf("ASCII 文本解析异常: %v", m)
		}

		// "你好" 的 GB2312 编码
		gb := append([]byte{3}, le32(43)...)
		gb = append(gb, 4, 0xC4, 0xE3, 0xBA, 0xC3)
		_, mg := parsePayloadByMsgID(0x28, gb)
		if mg["textContent"] != "你好" {
			t.Fatalf("GB2312 解码异常: %v", mg["textContent"])
		}

		// 声明长度大于实际内容：不越界，文本为空
		truncated := append([]byte{3}, le32(44)...)
		truncated = append(truncated, 10, 'a', 'b')
		_, mt := parsePayloadByMsgID(0x28, truncated)
		if mt["textContent"] != "" {
			t.Fatalf("内容截断时文本应为空，实际 %v", mt["textContent"])
		}
	})

	t.Run("CE 综合设置与扩展正文裁剪", func(t *testing.T) {
		payload := []byte{1, 2, 2, 0, 0xAA, 0xBB, 0xCC}
		fields, m := parsePayloadByMsgID(0xCE, payload)
		if got := fieldKeys(fields); got != "ceType,ceValid,bodyLen,ceBody" {
			t.Fatalf("CE 字段列表异常: %s", got)
		}
		if m["ceBody"] != "AABB" || m["bodyLen"] != uint16(2) {
			t.Fatalf("CE 正文应按 bodyLen 裁剪: %v", m)
		}
		if f, _ := fieldByKey(fields, "ceType"); !strings.Contains(f.Value, "定位功能") {
			t.Fatalf("ceType 文案异常: %q", f.Value)
		}

		// 未知 ceType / ceValid 使用兜底文案；bodyLen 大于实际长度时保留全部正文
		unknown := []byte{9, 9, 10, 0, 0xDE, 0xAD}
		fieldsU, mU := parsePayloadByMsgID(0xCE, unknown)
		if mU["ceBody"] != "DEAD" {
			t.Fatalf("CE 正文超长声明时应保留实际正文: %v", mU["ceBody"])
		}
		if f, _ := fieldByKey(fieldsU, "ceType"); !strings.Contains(f.Value, "自定义") {
			t.Fatalf("未知 ceType 兜底文案异常: %q", f.Value)
		}
		if f, _ := fieldByKey(fieldsU, "ceValid"); !strings.Contains(f.Value, "未知") {
			t.Fatalf("未知 ceValid 兜底文案异常: %q", f.Value)
		}
	})

	t.Run("C0 下行指令反馈", func(t *testing.T) {
		fields, m := parsePayloadByMsgID(0xC0, []byte{3, 0xAA, 0xBB, 0xCC})
		if got := fieldKeys(fields); got != "tokenLen,ackPayload" {
			t.Fatalf("C0 字段列表异常: %s", got)
		}
		if m["tokenLen"] != uint8(3) || m["ackPayload"] != "AABBCC" {
			t.Fatalf("C0 解析异常: %v", m)
		}

		_, m0 := parsePayloadByMsgID(0xC0, []byte{0})
		if m0["ackPayload"] != "" {
			t.Fatalf("无反馈载荷时 ackPayload 应为空: %v", m0["ackPayload"])
		}
	})

	t.Run("17 定位频率配置", func(t *testing.T) {
		fields, m := parsePayloadByMsgID(0x17, []byte{0x01, 0x02})
		if got := fieldKeys(fields); got != "rawConfig" {
			t.Fatalf("17 字段列表异常: %s", got)
		}
		if m["rawConfig"] != "0102" {
			t.Fatalf("17 配置载荷异常: %v", m["rawConfig"])
		}
	})
}

func TestPayloadHelperFunctionsTable(t *testing.T) {
	readCases := []struct {
		name string
		in   []byte
		want uint32
	}{
		{"nil", nil, 0},
		{"单字节", []byte{0x7F}, 127},
		{"双字节小端", []byte{0x34, 0x12}, 0x1234},
		{"三字节当前返回 0", []byte{1, 2, 3}, 0},
		{"四字节小端", []byte{0x78, 0x56, 0x34, 0x12}, 0x12345678},
		{"超过四字节取前四字节", []byte{1, 2, 3, 4, 5}, 0x04030201},
	}
	for _, tc := range readCases {
		if got := readUintLE(tc.in); got != tc.want {
			t.Fatalf("readUintLE(%s) = 0x%X，期望 0x%X", tc.name, got, tc.want)
		}
	}

	floatCases := []struct {
		name string
		in   float64
		prec int
		want string
	}{
		{"NaN", math.NaN(), 2, "NaN"},
		{"正无穷", math.Inf(1), 2, "+Inf"},
		{"负无穷", math.Inf(-1), 2, "-Inf"},
		{"保留两位", 3.14159, 2, "3.14"},
		{"保留零位", 1.6, 0, "2"},
		{"负数", -0.5, 1, "-0.5"},
	}
	for _, tc := range floatCases {
		if got := formatFloat64Safe(tc.in, tc.prec); got != tc.want {
			t.Fatalf("formatFloat64Safe(%s) = %q，期望 %q", tc.name, got, tc.want)
		}
	}

	jsonCases := []struct {
		name string
		in   float64
		want any
	}{
		{"NaN", math.NaN(), "NaN"},
		{"正无穷", math.Inf(1), "+Inf"},
		{"负无穷", math.Inf(-1), "-Inf"},
		{"有限值原样返回", 1.5, 1.5},
	}
	for _, tc := range jsonCases {
		got := safeJSONFloat64(tc.in)
		if got != tc.want {
			t.Fatalf("safeJSONFloat64(%s) = %v，期望 %v", tc.name, got, tc.want)
		}
	}
	if _, err := json.Marshal(map[string]any{
		"a": safeJSONFloat64(math.NaN()),
		"b": safeJSONFloat64(math.Inf(1)),
		"c": safeJSONFloat64(math.Inf(-1)),
	}); err != nil {
		t.Fatalf("安全浮点包装后 JSON 不应序列化失败: %v", err)
	}
}
