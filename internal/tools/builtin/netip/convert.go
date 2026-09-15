package netip

import (
	"encoding/binary"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// ConvertResult 是 IPv4 与 Long 互转的结果。
// 两个方向共用同一份结构，便于前端一次点击后把两种表示同时显示出来。
type ConvertResult struct {
	IPv4   string `json:"ipv4"`   // 点分十进制
	Long   uint32 `json:"long"`   // 32 位无符号整数
	Hex    string `json:"hex"`    // 0xC0A80103
	Binary string `json:"binary"` // 11000000.10101000.00000001.00000011
	Scope  string `json:"scope"`  // 地址类型：私有 / 环回 / 链路本地 / 组播 / 公网
	Note   string `json:"note"`   // 地址类型的补充说明（可为空）
}

// IPv4ToLong 把点分十进制 IPv4 转换为 Long（32 位无符号整数）。
// 例：192.168.1.3 -> 3232235779。
func IPv4ToLong(input string) (ConvertResult, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return ConvertResult{}, fmt.Errorf("请先填写 ipv4 地址")
	}

	ip := net.ParseIP(text)
	if ip == nil {
		return ConvertResult{}, fmt.Errorf("%q 不是合法的 IP 地址", text)
	}
	v4 := ip.To4()
	if v4 == nil {
		return ConvertResult{}, fmt.Errorf("%q 是 IPv6 地址，无法转换为 32 位 Long", text)
	}

	return buildConvertResult(v4, binary.BigEndian.Uint32(v4)), nil
}

// LongToIPv4 把 Long 还原为点分十进制 IPv4。
// 例：3232235779 -> 192.168.1.3。
func LongToIPv4(input string) (ConvertResult, error) {
	value, err := ParseLong(input)
	if err != nil {
		return ConvertResult{}, err
	}

	v4 := make(net.IP, net.IPv4len)
	binary.BigEndian.PutUint32(v4, value)
	return buildConvertResult(v4, value), nil
}

// ParseLong 解析 Long 字面量：十进制（可带 + 号）或十六进制（0x / 0X 前缀），取值范围 0 ~ 4294967295。
func ParseLong(input string) (uint32, error) {
	text := strings.TrimSpace(input)
	if text == "" {
		return 0, fmt.Errorf("请先填写 Long 值")
	}

	base := 10
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		base, text = 16, text[2:]
	} else if strings.HasPrefix(text, "+") {
		text = text[1:] // ParseUint 不接受符号前缀，这里手工去掉正号
	}
	if text == "" {
		return 0, fmt.Errorf("Long 值不完整：0x 后缺少十六进制数字")
	}

	value, err := strconv.ParseUint(text, base, 32)
	if err != nil {
		return 0, fmt.Errorf("%q 不是合法的 Long 值（支持 0 ~ 4294967295 的十进制，或 0x 前缀的十六进制）", strings.TrimSpace(input))
	}
	return uint32(value), nil
}

// buildConvertResult 组装两个方向共用的结果结构。
func buildConvertResult(v4 net.IP, value uint32) ConvertResult {
	octets := []int{int(v4[0]), int(v4[1]), int(v4[2]), int(v4[3])}
	bits := make([]string, 0, len(octets))
	for _, octet := range octets {
		bits = append(bits, fmt.Sprintf("%08b", octet))
	}

	scope, note := ipv4Scope(v4)
	return ConvertResult{
		IPv4:   v4.String(),
		Long:   value,
		Hex:    fmt.Sprintf("0x%08X", value),
		Binary: strings.Join(bits, "."),
		Scope:  scope,
		Note:   note,
	}
}

// ipv4Scope 判定地址类型，便于现场快速识别这个 IP 属于内网还是公网。
func ipv4Scope(ip net.IP) (string, string) {
	switch {
	case ip.IsLoopback():
		return "环回地址", "127.0.0.0/8 仅供本机访问"
	case ip.IsUnspecified():
		return "未指定地址", "0.0.0.0 通常表示“任意地址”"
	case ip.IsLinkLocalUnicast():
		return "链路本地地址", "169.254.0.0/16，多为自动私有地址（APIPA）"
	case ip.IsMulticast():
		return "组播地址", "224.0.0.0/4"
	case isPrivateIPv4(ip):
		return "私有地址", "RFC1918 内网地址"
	default:
		return "公网地址", ""
	}
}

// isPrivateIPv4 判断是否为 RFC1918 私有地址（10/8、172.16/12、192.168/16）。
func isPrivateIPv4(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	switch {
	case v4[0] == 10:
		return true
	case v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31:
		return true
	case v4[0] == 192 && v4[1] == 168:
		return true
	default:
		return false
	}
}
