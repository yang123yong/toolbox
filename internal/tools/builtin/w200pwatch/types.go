// types.go: 欧孚 W200P 腕表协议领域模型、请求载荷与解析结果数据结构
package w200pwatch

const ToolID = "w200p-watch"

const (
	ActionParse = "parse"
	ActionBuild = "build"
)

// Payload 请求载荷
type Payload struct {
	Action string          `json:"action"`
	Hex    string          `json:"hex"`   // 待解析的 Hex 报文
	Build  BuildMsgRequest `json:"build"` // 待构建的参数
}

// BuildMsgRequest 下行或上行消息构建参数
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

// ParsePacketResult 单帧解析结果详情
type ParsePacketResult struct {
	RawHex          string          `json:"rawHex"`
	RawHexFormatted string          `json:"rawHexFormatted,omitempty"`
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

// FieldKeyValue 字段解析键值明细
type FieldKeyValue struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Value    string `json:"value"`
	RawBytes string `json:"rawBytes"`
	Desc     string `json:"desc"`
}

// BuildResult 报文构建生成结果
type BuildResult struct {
	HexRaw       string `json:"hexRaw"`       // 连贯 Hex
	HexFormatted string `json:"hexFormatted"` // 带空格格式化 Hex
	Base64       string `json:"base64"`       // Base64 编码
	MsgID        string `json:"msgId"`
	MsgName      string `json:"msgName"`
	ChecksumHex  string `json:"checksumHex"`
}
