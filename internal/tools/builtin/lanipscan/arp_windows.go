//go:build windows

package lanipscan

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
	"time"
	"unsafe"
)

// Windows iphlpapi.dll SendARP 绑定
var (
	iphlpapi    = syscall.NewLazyDLL("iphlpapi.dll")
	procSendARP = iphlpapi.NewProc("SendARP")
)

// sendARPWin 调用 Windows iphlpapi.dll SendARP 函数
func sendARPWin(ipStr string) (string, bool, int64) {
	if procSendARP.Find() != nil {
		return "", false, -1
	}

	destIP := net.ParseIP(ipStr).To4()
	if destIP == nil {
		return "", false, -1
	}

	destDWORD := binary.LittleEndian.Uint32(destIP)

	var mac [6]byte
	macLen := uint32(len(mac))

	start := time.Now()
	ret, _, _ := procSendARP.Call(
		uintptr(destDWORD),
		0,
		uintptr(unsafe.Pointer(&mac[0])),
		uintptr(unsafe.Pointer(&macLen)),
	)
	rtt := time.Since(start).Milliseconds()

	if ret == 0 && macLen == 6 {
		macStr := fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
		if macStr == "00:00:00:00:00:00" || macStr == "FF:FF:FF:FF:FF:FF" {
			return "", false, -1
		}
		return macStr, true, rtt
	}

	return "", false, -1
}

func lookupUnixARPMac(ipStr string) string {
	_ = ipStr
	return ""
}
