//go:build !windows

package socketsniffer

import (
	"fmt"
)

// CheckIsAdmin 非 Windows 平台检查
func CheckIsAdmin() bool {
	return false
}

// StartRawSniffer 非 Windows 平台占位
func StartRawSniffer(ipStr string, onPacket func(raw []byte)) (func(), error) {
	return nil, fmt.Errorf("当前系统平台不支持 Windows 原生 SIO_RCVALL 网卡抓包")
}
