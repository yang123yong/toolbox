//go:build windows

// connections_windows.go: 基于 Windows 原生 Win32 IP 助手 API (iphlpapi.dll) 与 Toolhelp 快照的高性能端口与进程枚举引擎
package portinspector

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modIphlpapi             = syscall.NewLazyDLL("iphlpapi.dll")
	procGetExtendedTcpTable = modIphlpapi.NewProc("GetExtendedTcpTable")
	procGetExtendedUdpTable = modIphlpapi.NewProc("GetExtendedUdpTable")

	modKernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot  = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW           = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW            = modKernel32.NewProc("Process32NextW")
	procQueryFullProcessImageName = modKernel32.NewProc("QueryFullProcessImageNameW")
)

const (
	afInet  = 2
	afInet6 = 23

	tcpTableOwnerPidAll = 5
	udpTableOwnerPid    = 1

	errorInsufficientBuffer = 122
)

type processEntry32W struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

// getProcessMapNative 使用 Win32 Toolhelp 快照毫秒级枚举系统所有 PID -> 进程名（免调外部 tasklist.exe）
func getProcessMapNative() (map[int]string, error) {
	res := make(map[int]string)
	res[0] = "System Idle Process"
	res[4] = "System"

	handle, _, err := procCreateToolhelp32Snapshot.Call(0x00000002, 0) // TH32CS_SNAPPROCESS = 0x2
	if handle == 0 || handle == uintptr(windows.InvalidHandle) {
		return res, fmt.Errorf("创建进程快照失败: %w", err)
	}
	defer windows.CloseHandle(windows.Handle(handle))

	var entry processEntry32W
	entry.dwSize = uint32(unsafe.Sizeof(entry))

	r1, _, _ := procProcess32FirstW.Call(handle, uintptr(unsafe.Pointer(&entry)))
	if r1 == 0 {
		return res, nil
	}

	for {
		name := syscall.UTF16ToString(entry.szExeFile[:])
		if name != "" {
			res[int(entry.th32ProcessID)] = name
		}
		rNext, _, _ := procProcess32NextW.Call(handle, uintptr(unsafe.Pointer(&entry)))
		if rNext == 0 {
			break
		}
	}

	return res, nil
}

// getProcessExePathNative 使用 Win32 API 查询指定 PID 对应的可执行文件绝对路径
func getProcessExePathNative(pid int) string {
	if pid <= 4 {
		return ""
	}
	const processQueryLimitedInformation = 0x1000
	h, err := windows.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil || h == 0 {
		return ""
	}
	defer windows.CloseHandle(h)

	var buf [1024]uint16
	size := uint32(len(buf))
	r1, _, _ := procQueryFullProcessImageName.Call(
		uintptr(h),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r1 == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}

// getConnectionsNativeDirect 调用 Windows 原生 IP 助手 API 直接获取 TCP/UDP 端口及 PID
func getConnectionsNativeDirect() ([]PortItem, error) {
	var items []PortItem
	seen := make(map[string]bool)

	// 1. 获取 IPv4 TCP 连接
	tcp4Items, err := getTcpTableIPv4()
	if err == nil {
		for _, it := range tcp4Items {
			key := fmt.Sprintf("%s:%s:%s:%d:%s", it.Protocol, it.LocalAddr, it.ForeignAddr, it.PID, it.State)
			if !seen[key] {
				seen[key] = true
				items = append(items, it)
			}
		}
	}

	// 2. 获取 IPv6 TCP 连接
	tcp6Items, err := getTcpTableIPv6()
	if err == nil {
		for _, it := range tcp6Items {
			key := fmt.Sprintf("%s:%s:%s:%d:%s", it.Protocol, it.LocalAddr, it.ForeignAddr, it.PID, it.State)
			if !seen[key] {
				seen[key] = true
				items = append(items, it)
			}
		}
	}

	// 3. 获取 IPv4 UDP 监听
	udp4Items, err := getUdpTableIPv4()
	if err == nil {
		for _, it := range udp4Items {
			key := fmt.Sprintf("%s:%s:%s:%d:%s", it.Protocol, it.LocalAddr, it.ForeignAddr, it.PID, it.State)
			if !seen[key] {
				seen[key] = true
				items = append(items, it)
			}
		}
	}

	// 4. 获取 IPv6 UDP 监听
	udp6Items, err := getUdpTableIPv6()
	if err == nil {
		for _, it := range udp6Items {
			key := fmt.Sprintf("%s:%s:%s:%d:%s", it.Protocol, it.LocalAddr, it.ForeignAddr, it.PID, it.State)
			if !seen[key] {
				seen[key] = true
				items = append(items, it)
			}
		}
	}

	return items, nil
}

func getTcpTableIPv4() ([]PortItem, error) {
	var size uint32
	procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 1, afInet, tcpTableOwnerPidAll, 0)
	if size == 0 {
		return nil, fmt.Errorf("无法获取 TCPv4 缓冲区大小")
	}

	buf := make([]byte, size)
	ret, _, err := procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 1, afInet, tcpTableOwnerPidAll, 0)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable TCPv4 失败 (code: %d): %w", ret, err)
	}

	numEntries := binary.LittleEndian.Uint32(buf[:4])
	var items []PortItem
	offset := 4

	for i := 0; i < int(numEntries); i++ {
		if offset+24 > len(buf) {
			break
		}
		stateCode := binary.LittleEndian.Uint32(buf[offset : offset+4])
		localAddrRaw := binary.LittleEndian.Uint32(buf[offset+4 : offset+8])
		localPort := int(binary.BigEndian.Uint16(buf[offset+8 : offset+10]))
		remoteAddrRaw := binary.LittleEndian.Uint32(buf[offset+12 : offset+16])
		remotePort := int(binary.BigEndian.Uint16(buf[offset+16 : offset+18]))
		pid := int(binary.LittleEndian.Uint32(buf[offset+20 : offset+24]))

		localIP := net.IPv4(byte(localAddrRaw), byte(localAddrRaw>>8), byte(localAddrRaw>>16), byte(localAddrRaw>>24)).String()
		remoteIP := net.IPv4(byte(remoteAddrRaw), byte(remoteAddrRaw>>8), byte(remoteAddrRaw>>16), byte(remoteAddrRaw>>24)).String()

		state := tcpStateToString(stateCode)
		localAddr := fmt.Sprintf("%s:%d", localIP, localPort)
		foreignAddr := fmt.Sprintf("%s:%d", remoteIP, remotePort)

		items = append(items, PortItem{
			Protocol:    "TCP",
			LocalAddr:   localAddr,
			LocalPort:   localPort,
			ForeignAddr: foreignAddr,
			State:       state,
			PID:         pid,
			IsSystem:    pid <= 4,
		})

		offset += 24
	}

	return items, nil
}

func getTcpTableIPv6() ([]PortItem, error) {
	var size uint32
	procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 1, afInet6, tcpTableOwnerPidAll, 0)
	if size == 0 {
		return nil, nil // IPv6 未启用或无连接
	}

	buf := make([]byte, size)
	ret, _, _ := procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 1, afInet6, tcpTableOwnerPidAll, 0)
	if ret != 0 {
		return nil, nil
	}

	numEntries := binary.LittleEndian.Uint32(buf[:4])
	var items []PortItem
	offset := 4

	for i := 0; i < int(numEntries); i++ {
		if offset+56 > len(buf) {
			break
		}
		localIP := net.IP(buf[offset : offset+16]).String()
		localPort := int(binary.BigEndian.Uint16(buf[offset+20 : offset+22]))
		remoteIP := net.IP(buf[offset+24 : offset+40]).String()
		remotePort := int(binary.BigEndian.Uint16(buf[offset+44 : offset+46]))
		stateCode := binary.LittleEndian.Uint32(buf[offset+48 : offset+52])
		pid := int(binary.LittleEndian.Uint32(buf[offset+52 : offset+56]))

		state := tcpStateToString(stateCode)
		localAddr := fmt.Sprintf("[%s]:%d", localIP, localPort)
		foreignAddr := fmt.Sprintf("[%s]:%d", remoteIP, remotePort)

		items = append(items, PortItem{
			Protocol:    "TCP",
			LocalAddr:   localAddr,
			LocalPort:   localPort,
			ForeignAddr: foreignAddr,
			State:       state,
			PID:         pid,
			IsSystem:    pid <= 4,
		})

		offset += 56
	}

	return items, nil
}

func getUdpTableIPv4() ([]PortItem, error) {
	var size uint32
	procGetExtendedUdpTable.Call(0, uintptr(unsafe.Pointer(&size)), 1, afInet, udpTableOwnerPid, 0)
	if size == 0 {
		return nil, fmt.Errorf("无法获取 UDPv4 缓冲区大小")
	}

	buf := make([]byte, size)
	ret, _, err := procGetExtendedUdpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 1, afInet, udpTableOwnerPid, 0)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedUdpTable UDPv4 失败: %w", err)
	}

	numEntries := binary.LittleEndian.Uint32(buf[:4])
	var items []PortItem
	offset := 4

	for i := 0; i < int(numEntries); i++ {
		if offset+12 > len(buf) {
			break
		}
		localAddrRaw := binary.LittleEndian.Uint32(buf[offset : offset+4])
		localPort := int(binary.BigEndian.Uint16(buf[offset+4 : offset+6]))
		pid := int(binary.LittleEndian.Uint32(buf[offset+8 : offset+12]))

		localIP := net.IPv4(byte(localAddrRaw), byte(localAddrRaw>>8), byte(localAddrRaw>>16), byte(localAddrRaw>>24)).String()
		localAddr := fmt.Sprintf("%s:%d", localIP, localPort)

		items = append(items, PortItem{
			Protocol:    "UDP",
			LocalAddr:   localAddr,
			LocalPort:   localPort,
			ForeignAddr: "*:*",
			State:       "-",
			PID:         pid,
			IsSystem:    pid <= 4,
		})

		offset += 12
	}

	return items, nil
}

func getUdpTableIPv6() ([]PortItem, error) {
	var size uint32
	procGetExtendedUdpTable.Call(0, uintptr(unsafe.Pointer(&size)), 1, afInet6, udpTableOwnerPid, 0)
	if size == 0 {
		return nil, nil
	}

	buf := make([]byte, size)
	ret, _, _ := procGetExtendedUdpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 1, afInet6, udpTableOwnerPid, 0)
	if ret != 0 {
		return nil, nil
	}

	numEntries := binary.LittleEndian.Uint32(buf[:4])
	var items []PortItem
	offset := 4

	for i := 0; i < int(numEntries); i++ {
		if offset+28 > len(buf) {
			break
		}
		localIP := net.IP(buf[offset : offset+16]).String()
		localPort := int(binary.BigEndian.Uint16(buf[offset+20 : offset+22]))
		pid := int(binary.LittleEndian.Uint32(buf[offset+24 : offset+28]))

		localAddr := fmt.Sprintf("[%s]:%d", localIP, localPort)

		items = append(items, PortItem{
			Protocol:    "UDP",
			LocalAddr:   localAddr,
			LocalPort:   localPort,
			ForeignAddr: "*:*",
			State:       "-",
			PID:         pid,
			IsSystem:    pid <= 4,
		})

		offset += 28
	}

	return items, nil
}

func tcpStateToString(state uint32) string {
	switch state {
	case 1:
		return "CLOSED"
	case 2:
		return "LISTENING"
	case 3:
		return "SYN_SENT"
	case 4:
		return "SYN_RCVD"
	case 5:
		return "ESTABLISHED"
	case 6:
		return "FIN_WAIT1"
	case 7:
		return "FIN_WAIT2"
	case 8:
		return "CLOSE_WAIT"
	case 9:
		return "CLOSING"
	case 10:
		return "LAST_ACK"
	case 11:
		return "TIME_WAIT"
	case 12:
		return "DELETE_TCB"
	default:
		return fmt.Sprintf("STATE_%d", state)
	}
}
