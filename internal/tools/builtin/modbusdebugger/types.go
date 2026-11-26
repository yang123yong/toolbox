// types.go: Modbus 协议报文解析、指令组装与 CRC 校验领域模型及载荷定义
package modbusdebugger

const ToolID = "modbus-debugger"

const (
	ActionParse = "parse"
	ActionBuild = "build"
	ActionCRC   = "crc"
)

// Payload 请求载荷结构体
type Payload struct {
	Action string `json:"action"`

	// Parse 参数
	RawHex   string `json:"rawHex"`   // 十六进制报文
	Protocol string `json:"protocol"` // rtu | tcp

	// Build 参数
	SlaveID      int    `json:"slaveId"`      // 从机/单元地址 (1~247)
	FunctionCode int    `json:"functionCode"` // 功能码 (1, 2, 3, 4, 5, 6, 15, 16)
	StartAddress int    `json:"startAddress"` // 起始寄存器/线圈地址 (0~65535)
	Count        int    `json:"count"`        // 读取数量 (1~125)
	WriteValues  string `json:"writeValues"`  // 写入的数据值（十六进制或数字逗号分隔）
	TransID      int    `json:"transId"`      // TCP 事务元标识符
}

// RegisterVal 解析后的寄存器值展示
type RegisterVal struct {
	Index           int     `json:"index"`           // 序号 (1, 2, ...)
	Address         int     `json:"address"`         // 对应寄存器地址 (若可推断)
	HexStr          string  `json:"hexStr"`          // 原始 16 进制 e.g. "0102"
	Uint16Val       uint16  `json:"uint16Val"`       // 无符号 16 位整型
	Int16Val        int16   `json:"int16Val"`        // 有符号 16 位整型
	Uint32ABCD      uint32  `json:"uint32Abcd"`      // 32 位无符号大端整型 (若有连续 2 个寄存器)
	Int32ABCD       int32   `json:"int32Abcd"`       // 32 位有符号大端整型
	Float32ABCD     float32 `json:"float32Abcd"`     // 大端浮点数 (非有限值时置 0，文本见 float32AbcdText)
	Float32CDAB     float32 `json:"float32Cdab"`     // 小端字交换浮点数 (非有限值时置 0，文本见 float32CdabText)
	Float32ABCDText string  `json:"float32AbcdText"` // 浮点格式化文本（安全表达 NaN/+Inf/-Inf）
	Float32CDABText string  `json:"float32CdabText"` // 浮点交换格式化文本
	BinaryStr       string  `json:"binaryStr"`       // 16 位二进制字符串
	HasFloat        bool    `json:"hasFloat"`        // 是否可计算 32 位值
}

// ParseResult 报文解析结果
type ParseResult struct {
	Protocol     string        `json:"protocol"`     // rtu | tcp
	RawHex       string        `json:"rawHex"`       // 格式化后的十六进制
	SlaveID      int           `json:"slaveId"`      // 从机/单元地址
	FunctionCode int           `json:"functionCode"` // 功能码
	FunctionName string        `json:"functionName"` // 功能名称说明
	IsException  bool          `json:"isException"`  // 是否为异常响应帧
	ExceptionMsg string        `json:"exceptionMsg"` // 异常原因说明
	FrameType    string        `json:"frameType"`    // request | response | request/response | exception | unknown
	ByteCount    int           `json:"byteCount"`    // 数据字节数
	StartAddress int           `json:"startAddress"` // 起始地址 (请求帧)
	Quantity     int           `json:"quantity"`     // 数量 (请求帧)
	DataHex      string        `json:"dataHex"`      // 数据域纯十六进制
	Registers    []RegisterVal `json:"registers"`    // 寄存器拆解列表 (03/04 响应、06、16 请求)
	Coils        []bool        `json:"coils"`        // 线圈状态列表 (01/02 响应、05、15 请求)
	Warnings     []string      `json:"warnings,omitempty"`

	// RTU 校验字段
	HasCRC        bool   `json:"hasCrc"`
	CRCOk         bool   `json:"crcOk"`
	CalculatedCRC string `json:"calculatedCrc"` // 计算出的正确 CRC 线序 (如 "C4 0B")
	ReceivedCRC   string `json:"receivedCrc"`   // 报文中附带的 CRC 线序

	// TCP MBAP 字段
	TransID int `json:"transId"`
	ProtoID int `json:"protoId"`
	Length  int `json:"length"`
}

// BuildResult 指令组装生成结果
type BuildResult struct {
	Protocol string `json:"protocol"`
	HexStr   string `json:"hexStr"` // 带空格格式化 "01 03 00 00 00 0A C5 CD"
	RawBytes []byte `json:"rawBytes"`
	Length   int    `json:"length"`
	CRC      string `json:"crc"` // RTU 校验码线序 (如 "C5 CD")
}

// CRCResult CRC16 计算结果
type CRCResult struct {
	CRC16Hex     string `json:"crc16Hex"`     // 例如 "C40B"
	CRCLow       string `json:"crcLow"`       // "C4"
	CRCHigh      string `json:"crcHigh"`      // "0B"
	CombinedHex  string `json:"combinedHex"`  // 追加了 CRC 后的完整 HEX
	InputHex     string `json:"inputHex"`     // 规范化输入字节
	InputByteLen int    `json:"inputByteLen"` // 输入字节数
}
