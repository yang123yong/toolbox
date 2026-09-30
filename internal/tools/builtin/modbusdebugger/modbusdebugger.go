// Package modbusdebugger 提供「Modbus 报文解析与校验助手」工具模块：
//
//   - 支持 Modbus RTU 与 Modbus TCP 协议报文双向解析
//   - 支持 01/02/03/04/05/06/15(0x0F)/16(0x10) 核心功能码解析与异常码 (0x80+) 诊断
//   - 自动核算与校验 Modbus CRC-16（低字节在前、高字节在后，多项式 0xA001）
//   - 支持将寄存器原始十六进制字节自动转换为 uint16、int16、float32 (ABCD / CDAB 字节序)
//   - 内置指令组装生成器，可快速拼装标准 Modbus 请求帧
package modbusdebugger

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"toolbox/internal/tools"
)

const ToolID = "modbus-debugger"

const (
	ActionParse = "parse"
	ActionBuild = "build"
	ActionCRC   = "crc"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Modbus 报文助手",
		Description: "Modbus RTU / TCP 报文智能解析与 CRC16 校验，支持寄存器数值换算（int16/uint16/float32）及指令一键生成",
		Category:    tools.CatProtocol,
		Tags:        []string{"modbus", "rtu", "tcp", "crc16", "工控", "寄存器", "功能码", "485"},
		Keywords: []string{
			"modbus", "modbus-rtu", "modbus-tcp", "crc16", "保持寄存器",
			"输入寄存器", "线圈", "03", "04", "06", "10", "485", "工控",
		},
		Icon:     "cpu",
		Order:    15,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/Modbus报文工具使用说明.md",
		Degraded: "本工具纯本地离线计算，无需连接外网",
	}
}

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
	Index       int     `json:"index"`       // 序号 (1, 2, ...)
	Address     int     `json:"address"`     // 对应寄存器地址 (若可推断)
	HexStr      string  `json:"hexStr"`      // 原始 16 进制 e.g. "0102"
	Uint16Val   uint16  `json:"uint16Val"`   // 无符号 16 位整型
	Int16Val    int16   `json:"int16Val"`    // 有符号 16 位整型
	Float32ABCD float32 `json:"float32Abcd"` // 大端浮点数 (若有连续 2 个寄存器)
	Float32CDAB float32 `json:"float32Cdab"` // 小端交换浮点数
	BinaryStr   string  `json:"binaryStr"`   // 16 位二进制字符串
	HasFloat    bool    `json:"hasFloat"`    // 是否可计算 float32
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
	FrameType    string        `json:"frameType"`    // request | response | exception
	ByteCount    int           `json:"byteCount"`    // 数据字节数
	StartAddress int           `json:"startAddress"` // 起始地址 (请求帧)
	Quantity     int           `json:"quantity"`     // 数量 (请求帧)
	DataHex      string        `json:"dataHex"`      // 数据域纯十六进制
	Registers    []RegisterVal `json:"registers"`    // 寄存器拆解列表 (若为 03/04 响应)
	Coils        []bool        `json:"coils"`        // 线圈状态列表 (若为 01/02 响应)

	// RTU 校验字段
	HasCRC        bool   `json:"hasCrc"`
	CRCOk         bool   `json:"crcOk"`
	CalculatedCRC string `json:"calculatedCrc"` // 计算出的正确 CRC (如 "C40B")
	ReceivedCRC   string `json:"receivedCrc"`   // 报文中附带的 CRC

	// TCP MBAP 字段
	TransID int `json:"transId"`
	ProtoID int `json:"protoId"`
	Length  int `json:"length"`
}

type BuildResult struct {
	Protocol string `json:"protocol"`
	HexStr   string `json:"hexStr"` // 带空格格式化 "01 03 00 00 00 0A C5 CD"
	RawBytes []byte `json:"rawBytes"`
	Length   int    `json:"length"`
	CRC      string `json:"crc"` // RTU 校验码
}

type CRCResult struct {
	CRC16Hex    string `json:"crc16Hex"`    // 例如 "C40B"
	CRCLow      string `json:"crcLow"`      // "0B"
	CRCHigh     string `json:"crcHigh"`     // "C4"
	CombinedHex string `json:"combinedHex"` // 追加了 CRC 后的完整 HEX
}

func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	_ = ctx
	var payload Payload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	switch payload.Action {
	case ActionParse:
		return parseFrame(payload)
	case ActionBuild:
		return buildFrame(payload)
	case ActionCRC:
		return calculateCRC(payload.RawHex)
	default:
		return nil, fmt.Errorf("未知操作: %s", payload.Action)
	}
}

// CleanHex 清理用户输入的十六进制字符串（去除空格、0x、逗号等）
func CleanHex(s string) (string, error) {
	s = strings.ReplaceAll(s, "0x", "")
	s = strings.ReplaceAll(s, "0X", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "\t", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	if len(s)%2 != 0 {
		return "", errors.New("十六进制字符个数必须为偶数")
	}
	return strings.ToUpper(s), nil
}

// ModbusCRC16 计算 Modbus CRC-16 校验码 (多项式 0xA001，初值 0xFFFF)
func ModbusCRC16(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if (crc & 0x0001) != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

// parseFrame 解析 Modbus 报文
func parseFrame(payload Payload) (*ParseResult, error) {
	clean, err := CleanHex(payload.RawHex)
	if err != nil {
		return nil, fmt.Errorf("报文无效: %w", err)
	}
	rawBytes, err := hex.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("十六进制解析失败: %w", err)
	}

	proto := strings.ToLower(strings.TrimSpace(payload.Protocol))
	if proto == "" {
		proto = "rtu"
	}

	res := &ParseResult{
		Protocol: proto,
		RawHex:   formatHexWithSpace(clean),
	}

	var pdu []byte
	var slaveID int

	if proto == "tcp" {
		// TCP 报文 MBAP: 7 字节 [TransID 2B] [ProtoID 2B] [Length 2B] [UnitID 1B]
		if len(rawBytes) < 8 {
			return nil, errors.New("Modbus TCP 报文长度至少需 8 字节")
		}
		res.TransID = int(binary.BigEndian.Uint16(rawBytes[0:2]))
		res.ProtoID = int(binary.BigEndian.Uint16(rawBytes[2:4]))
		res.Length = int(binary.BigEndian.Uint16(rawBytes[4:6]))
		slaveID = int(rawBytes[6])
		res.SlaveID = slaveID
		pdu = rawBytes[7:]
	} else {
		// RTU: [SlaveID 1B] [PDU...] [CRC 2B]
		if len(rawBytes) < 4 {
			return nil, errors.New("Modbus RTU 报文长度至少需 4 字节")
		}
		slaveID = int(rawBytes[0])
		res.SlaveID = slaveID

		// CRC 校验
		res.HasCRC = true
		payloadLen := len(rawBytes) - 2
		dataWithoutCRC := rawBytes[:payloadLen]
		expectedCRC := ModbusCRC16(dataWithoutCRC)
		recvCRC := binary.LittleEndian.Uint16(rawBytes[payloadLen:])

		res.CalculatedCRC = fmt.Sprintf("%02X %02X", byte(expectedCRC&0xFF), byte(expectedCRC>>8))
		res.ReceivedCRC = fmt.Sprintf("%02X %02X", rawBytes[payloadLen], rawBytes[payloadLen+1])
		res.CRCOk = (expectedCRC == recvCRC)

		pdu = rawBytes[1:payloadLen]
	}

	if len(pdu) == 0 {
		return nil, errors.New("PDU 数据域为空")
	}

	funcCode := int(pdu[0])
	res.FunctionCode = funcCode
	res.FunctionName = getFunctionName(funcCode)

	// 检查是否为异常响应帧 (功能码最高位为 1，即 funcCode >= 0x80)
	if funcCode >= 0x80 {
		res.IsException = true
		res.FrameType = "exception"
		baseCode := funcCode - 0x80
		res.FunctionName = fmt.Sprintf("%s (异常响应)", getFunctionName(baseCode))
		if len(pdu) >= 2 {
			excCode := int(pdu[1])
			res.ExceptionMsg = fmt.Sprintf("异常码 0x%02X: %s", excCode, getExceptionDesc(excCode))
		}
		return res, nil
	}

	data := pdu[1:]
	res.DataHex = hex.EncodeToString(data)

	// 解析常见功能码
	switch funcCode {
	case 1, 2: // 读线圈 / 离散输入
		if len(data) >= 1 && len(data) == int(data[0])+1 {
			// 响应帧: [字节数 1B] [线圈位数据...]
			res.FrameType = "response"
			res.ByteCount = int(data[0])
			byteData := data[1:]
			for _, b := range byteData {
				for bit := 0; bit < 8; bit++ {
					res.Coils = append(res.Coils, ((b>>bit)&1) == 1)
				}
			}
		} else if len(data) == 4 {
			// 请求帧: [起始地址 2B] [数量 2B]
			res.FrameType = "request"
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
		}

	case 3, 4: // 读保持寄存器 / 输入寄存器
		if len(data) >= 1 && len(data) == int(data[0])+1 {
			// 响应帧: [字节数 1B] [寄存器值 2B * N]
			res.FrameType = "response"
			byteCount := int(data[0])
			res.ByteCount = byteCount
			regBytes := data[1:]
			numRegs := len(regBytes) / 2

			for i := 0; i < numRegs; i++ {
				u16 := binary.BigEndian.Uint16(regBytes[i*2 : i*2+2])
				hexStr := fmt.Sprintf("%04X", u16)
				binStr := fmt.Sprintf("%016b", u16)

				item := RegisterVal{
					Index:     i + 1,
					HexStr:    hexStr,
					Uint16Val: u16,
					Int16Val:  int16(u16),
					BinaryStr: binStr,
				}

				// 计算 32 位浮点数 (每两个寄存器组成一个 float32)
				if i%2 == 0 && i+1 < numRegs {
					fourBytes := regBytes[i*2 : i*2+4]
					// ABCD: 大端
					bitsABCD := binary.BigEndian.Uint32(fourBytes)
					item.Float32ABCD = math.Float32frombits(bitsABCD)
					// CDAB: 小端字交换
					cdabBytes := []byte{fourBytes[2], fourBytes[3], fourBytes[0], fourBytes[1]}
					bitsCDAB := binary.BigEndian.Uint32(cdabBytes)
					item.Float32CDAB = math.Float32frombits(bitsCDAB)
					item.HasFloat = true
				}

				res.Registers = append(res.Registers, item)
			}
		} else if len(data) == 4 {
			// 请求帧: [起始地址 2B] [寄存器数量 2B]
			res.FrameType = "request"
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
		}

	case 5, 6: // 写单个线圈 / 保持寄存器
		if len(data) == 4 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			val := binary.BigEndian.Uint16(data[2:4])
			res.Quantity = 1
			if funcCode == 5 {
				res.FrameType = "request/response"
				coilState := (val == 0xFF00)
				res.Coils = []bool{coilState}
			} else {
				res.FrameType = "request/response"
				res.Registers = []RegisterVal{
					{
						Index:     1,
						HexStr:    fmt.Sprintf("%04X", val),
						Uint16Val: val,
						Int16Val:  int16(val),
						BinaryStr: fmt.Sprintf("%016b", val),
					},
				}
			}
		}

	case 15, 16: // 写多个线圈 / 写多个寄存器
		if len(data) >= 5 {
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
			res.ByteCount = int(data[4])
			res.FrameType = "request"
		} else if len(data) == 4 {
			// 写多个的正常响应帧: [起始地址 2B] [数量 2B]
			res.StartAddress = int(binary.BigEndian.Uint16(data[0:2]))
			res.Quantity = int(binary.BigEndian.Uint16(data[2:4]))
			res.FrameType = "response"
		}
	default:
		res.FrameType = "unknown"
	}

	return res, nil
}

// buildFrame 组装 Modbus 请求报文
func buildFrame(payload Payload) (*BuildResult, error) {
	proto := strings.ToLower(strings.TrimSpace(payload.Protocol))
	if proto == "" {
		proto = "rtu"
	}

	slaveID := payload.SlaveID
	if slaveID <= 0 || slaveID > 247 {
		slaveID = 1
	}

	funcCode := payload.FunctionCode
	if funcCode <= 0 {
		funcCode = 3 // 默认读保持寄存器
	}

	startAddr := uint16(payload.StartAddress)
	count := uint16(payload.Count)
	if count <= 0 {
		count = 1
	}

	var pdu []byte
	pdu = append(pdu, byte(funcCode))

	switch funcCode {
	case 1, 2, 3, 4: // 读取类请求: [FuncCode] [StartAddr 2B] [Count 2B]
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		binary.BigEndian.PutUint16(addrBuf[2:4], count)
		pdu = append(pdu, addrBuf...)

	case 5: // 写单个线圈: [StartAddr 2B] [FF00/0000 2B]
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		val := uint16(0x0000)
		if strings.Contains(strings.ToLower(payload.WriteValues), "true") || payload.WriteValues == "1" || strings.Contains(payload.WriteValues, "FF") {
			val = 0xFF00
		}
		binary.BigEndian.PutUint16(addrBuf[2:4], val)
		pdu = append(pdu, addrBuf...)

	case 6: // 写单个寄存器: [StartAddr 2B] [Value 2B]
		addrBuf := make([]byte, 4)
		binary.BigEndian.PutUint16(addrBuf[0:2], startAddr)
		valNum, _ := strconv.ParseUint(strings.TrimSpace(payload.WriteValues), 0, 16)
		binary.BigEndian.PutUint16(addrBuf[2:4], uint16(valNum))
		pdu = append(pdu, addrBuf...)

	case 16: // 写多个保持寄存器: [StartAddr 2B] [Count 2B] [ByteCount 1B] [Values...]
		valuesClean, _ := CleanHex(payload.WriteValues)
		valBytes, _ := hex.DecodeString(valuesClean)
		if len(valBytes) == 0 {
			// 若未填，默认按 count 生成 0x0000
			valBytes = make([]byte, int(count)*2)
		}
		actualCount := uint16(len(valBytes) / 2)
		byteCount := byte(len(valBytes))

		header := make([]byte, 5)
		binary.BigEndian.PutUint16(header[0:2], startAddr)
		binary.BigEndian.PutUint16(header[2:4], actualCount)
		header[4] = byteCount
		pdu = append(pdu, header...)
		pdu = append(pdu, valBytes...)

	default:
		return nil, fmt.Errorf("暂不支持组装功能码 0x%02X 的请求指令", funcCode)
	}

	var fullFrame []byte
	var crcStr string

	if proto == "tcp" {
		// TCP: [TransID 2B] [ProtoID 2B(0000)] [Length 2B] [UnitID 1B] + PDU
		transID := uint16(payload.TransID)
		if transID == 0 {
			transID = 1
		}
		mbap := make([]byte, 7)
		binary.BigEndian.PutUint16(mbap[0:2], transID)
		binary.BigEndian.PutUint16(mbap[2:4], 0) // Modbus 协议标识固定为 0
		length := uint16(1 + len(pdu))           // UnitID 1B + PDU
		binary.BigEndian.PutUint16(mbap[4:6], length)
		mbap[6] = byte(slaveID)

		fullFrame = append(mbap, pdu...)
	} else {
		// RTU: [SlaveID 1B] + PDU + [CRC 2B (Little-Endian)]
		fullFrame = append([]byte{byte(slaveID)}, pdu...)
		crc := ModbusCRC16(fullFrame)
		crcBytes := make([]byte, 2)
		binary.LittleEndian.PutUint16(crcBytes, crc)
		crcStr = fmt.Sprintf("%04X", crc)
		fullFrame = append(fullFrame, crcBytes...)
	}

	hexUpper := strings.ToUpper(hex.EncodeToString(fullFrame))

	return &BuildResult{
		Protocol: proto,
		HexStr:   formatHexWithSpace(hexUpper),
		RawBytes: fullFrame,
		Length:   len(fullFrame),
		CRC:      crcStr,
	}, nil
}

// calculateCRC 专门计算任意十六进制数据的 Modbus CRC-16
func calculateCRC(rawHex string) (*CRCResult, error) {
	clean, err := CleanHex(rawHex)
	if err != nil {
		return nil, err
	}
	bytes, err := hex.DecodeString(clean)
	if err != nil {
		return nil, err
	}

	crc := ModbusCRC16(bytes)
	crcBytes := make([]byte, 2)
	binary.LittleEndian.PutUint16(crcBytes, crc)

	crcLow := fmt.Sprintf("%02X", crcBytes[0])
	crcHigh := fmt.Sprintf("%02X", crcBytes[1])
	crcHex := fmt.Sprintf("%02X%02X", crcBytes[0], crcBytes[1])
	combined := clean + crcHex

	return &CRCResult{
		CRC16Hex:    crcHex,
		CRCLow:      crcLow,
		CRCHigh:     crcHigh,
		CombinedHex: formatHexWithSpace(combined),
	}, nil
}

func getFunctionName(code int) string {
	switch code {
	case 1:
		return "01 (0x01) 读线圈状态 (Read Coils)"
	case 2:
		return "02 (0x02) 读离散输入状态 (Read Discrete Inputs)"
	case 3:
		return "03 (0x03) 读保持寄存器 (Read Holding Registers)"
	case 4:
		return "04 (0x04) 读输入寄存器 (Read Input Registers)"
	case 5:
		return "05 (0x05) 写单个线圈 (Write Single Coil)"
	case 6:
		return "06 (0x06) 写单个保持寄存器 (Write Single Register)"
	case 15:
		return "15 (0x0F) 写多个线圈 (Write Multiple Coils)"
	case 16:
		return "16 (0x10) 写多个保持寄存器 (Write Multiple Registers)"
	default:
		return fmt.Sprintf("%02d (0x%02X) 自定义功能码", code, code)
	}
}

func getExceptionDesc(code int) string {
	switch code {
	case 1:
		return "非法功能码 (Illegal Function) - 从站不支持该功能码"
	case 2:
		return "非法数据地址 (Illegal Data Address) - 寄存器或线圈地址越界"
	case 3:
		return "非法数据值 (Illegal Data Value) - 数量超限或数据格式错误"
	case 4:
		return "从站设备故障 (Slave Device Failure) - 执行命令时从机发生内部不可恢复错误"
	case 5:
		return "确认 (Acknowledge) - 请求已被接受正在处理"
	case 6:
		return "从属设备忙 (Slave Device Busy) - 从站正在执行长耗时程序无法响应"
	default:
		return fmt.Sprintf("未知异常代码 (0x%02X)", code)
	}
}

func formatHexWithSpace(hexStr string) string {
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
