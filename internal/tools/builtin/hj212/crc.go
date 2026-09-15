package hj212

import (
	"errors"
	"fmt"
	"strings"
)

// CRC16 计算 HJ212 报文使用的 CRC16 校验值（与现场 Java 参考实现逐位一致）：
// 初值 0xFFFF，对每个字节先执行 crc = ((crc >> 8) & 0xFF) ^ byte，
// 再执行 8 次「最低位为 1 则 crc = (crc >> 1) ^ 0xA001，否则右移 1 位」，
// 结果不取反；输出形式见 CRC16Hex（4 位大写十六进制）。
//
// 注意：本实现每处理一个字节都会丢弃 16 位中间值的高 8 位，与常见的
// CRC-16/MODBUS 全字节异或（crc ^= byte 后再移位）实现结果不同：
// 校验向量 ASCII "123456789" 在本实现下为 0x2F80，标准 MODBUS 实现为 0x4B37；
// 现场真实报文数据段（182 字节）在本实现下为 0xF881。
func CRC16(data []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, b := range data {
		crc = ((crc >> 8) & 0xFF) ^ uint16(b)
		for i := 0; i < 8; i++ {
			if crc&0x0001 != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

// CRC16Hex 计算 CRC16 并返回 4 位大写十六进制字符串，即 HJ212 报文中 CRC 字段的形式。
func CRC16Hex(data []byte) string {
	return fmt.Sprintf("%04X", CRC16(data))
}

// CRCResult 是 CRC 计算 / 校验结果。
type CRCResult struct {
	Input    string `json:"input"`    // 参与 CRC 计算的原始输入
	Bytes    int    `json:"bytes"`    // 参与计算的字节数
	CRC      uint16 `json:"crc"`      // CRC16 数值
	CRCField string `json:"crcField"` // 4 位大写十六进制形式
	IsFrame  bool   `json:"isFrame"`  // 输入是否为完整通讯包

	Segment  string `json:"segment"`  // 完整通讯包时的数据段
	FrameCRC string `json:"frameCrc"` // 完整通讯包中携带的 CRC 字段
	FrameOK  bool   `json:"frameOk"`  // 校验是否一致
	FullCRC  string `json:"fullCrc"`  // 「长度字段 + 数据段」范围的 CRC，供跨实现对照
}

// CalcCRC 计算输入文本的 CRC16。
// 若输入本身是完整通讯包（以 ## 开头），则自动拆出数据段计算 CRC 并与报文中携带的 CRC 比对。
func CalcCRC(text string) (*CRCResult, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return nil, errors.New("请输入待计算 CRC 的文本")
	}
	t = strings.NewReplacer("\r\n", "", "\r", "", "\n", "").Replace(t)

	res := &CRCResult{Input: t}

	// 完整通讯包：## + 4 位长度 + 数据段 + 4 位 CRC，CRC 的计算范围为数据段
	if strings.HasPrefix(t, FrameHeader) && len(t) >= 10 {
		segment := t[6 : len(t)-4]
		res.IsFrame = true
		res.Segment = segment
		res.FrameCRC = t[len(t)-4:]
		res.Bytes = len(segment)
		res.CRC = CRC16([]byte(segment))
		res.CRCField = fmt.Sprintf("%04X", res.CRC)
		res.FrameOK = strings.EqualFold(res.FrameCRC, res.CRCField)
		res.FullCRC = CRC16Hex([]byte(t[2 : len(t)-4]))
		return res, nil
	}

	res.Bytes = len([]byte(t))
	res.CRC = CRC16([]byte(t))
	res.CRCField = fmt.Sprintf("%04X", res.CRC)
	return res, nil
}
