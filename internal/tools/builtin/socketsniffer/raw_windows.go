//go:build windows

package socketsniffer

import (
	"fmt"
	"net"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	sioRcvAll = windows.IOC_IN | windows.IOC_VENDOR | 1
	rcvAllOn  = 1
)

// CheckIsAdmin 检查当前进程是否具备 Windows 管理员权限
func CheckIsAdmin() bool {
	var token windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token)
	if err != nil {
		return false
	}
	defer token.Close()

	return token.IsElevated()
}

// StartRawSniffer 在指定的网卡 IPv4 地址上启动 Winsock SIO_RCVALL 原始抓包
func StartRawSniffer(ipStr string, onPacket func(raw []byte)) (func(), error) {
	ip := net.ParseIP(ipStr).To4()
	if ip == nil {
		return nil, fmt.Errorf("无效的 IPv4 地址: %q", ipStr)
	}

	// 1. 创建 Raw Socket
	s, err := windows.Socket(windows.AF_INET, windows.SOCK_RAW, windows.IPPROTO_IP)
	if err != nil {
		return nil, fmt.Errorf("创建原始套接字失败 (需要管理员权限): %w", err)
	}

	// 2. 绑定网卡 IP
	var sa windows.SockaddrInet4
	copy(sa.Addr[:], ip)
	sa.Port = 0
	if err := windows.Bind(s, &sa); err != nil {
		_ = windows.Closesocket(s)
		return nil, fmt.Errorf("绑定网卡地址 %s 失败: %w", ipStr, err)
	}

	// 3. 启用 SIO_RCVALL (混杂模式捕获该接口所有进出报文)
	var flag uint32 = rcvAllOn
	var ret uint32
	err = windows.WSAIoctl(
		s,
		sioRcvAll,
		(*byte)(unsafe.Pointer(&flag)),
		uint32(unsafe.Sizeof(flag)),
		nil, 0,
		&ret,
		nil, 0,
	)
	if err != nil {
		_ = windows.Closesocket(s)
		return nil, fmt.Errorf("设置 SIO_RCVALL 混杂捕获失败 (需要管理员权限): %w", err)
	}

	// 4. 设置 500ms 接收超时，以便 stop 信号能及时生效
	tv := windows.Timeval{Sec: 0, Usec: 500000}
	_ = windows.SetsockoptTimeval(s, windows.SOL_SOCKET, windows.SO_RCVTIMEO, &tv)

	var running int32 = 1

	go func() {
		buf := make([]byte, 65535)
		for atomic.LoadInt32(&running) == 1 {
			n, _, recvErr := windows.Recvfrom(s, buf, 0)
			if atomic.LoadInt32(&running) != 1 {
				break
			}
			if recvErr != nil {
				// 超时或普通可恢复错误，继续下一轮
				continue
			}
			if n > 20 {
				pkt := make([]byte, n)
				copy(pkt, buf[:n])
				onPacket(pkt)
			}
		}
		_ = windows.Closesocket(s)
	}()

	stopFn := func() {
		if atomic.CompareAndSwapInt32(&running, 1, 0) {
			_ = windows.Closesocket(s)
		}
	}

	return stopFn, nil
}
