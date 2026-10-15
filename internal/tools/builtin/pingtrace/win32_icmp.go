// Package pingtrace 封装 Win32 iphlpapi.dll 动态系统调用，实现免管理员权限的原生 ICMP Ping 与逐跳探测
package pingtrace

import (
	"fmt"
	"net"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Win32 Icmp API 定义
var (
	iphlpapi            = syscall.NewLazyDLL("iphlpapi.dll")
	procIcmpCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	procIcmpCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
	procIcmpSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
)

// winIcmpEcho 利用 Win32 IcmpSendEcho API 发起高精度无提权 ICMP Ping
func winIcmpEcho(host string, ttl int, timeoutMs int, packetSize int) (PingResult, error) {
	hIcmp, _, err := procIcmpCreateFile.Call()
	if hIcmp == 0 || hIcmp == ^uintptr(0) {
		return PingResult{}, fmt.Errorf("IcmpCreateFile 失败: %v", err)
	}
	defer procIcmpCloseHandle.Call(hIcmp)

	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return PingResult{
			Success: false,
			Host:    host,
			Error:   fmt.Sprintf("域名解析失败: %v", err),
		}, nil
	}

	var ipv4 net.IP
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			ipv4 = v4
			break
		}
	}
	if ipv4 == nil {
		return PingResult{
			Success: false,
			Host:    host,
			Error:   "未找到 IPv4 地址",
		}, nil
	}

	destIP := *(*uint32)(unsafe.Pointer(&ipv4[0]))

	sendData := make([]byte, packetSize)
	for i := range sendData {
		sendData[i] = byte('a' + (i % 26))
	}

	replySize := uint32(unsafe.Sizeof(icmpEchoReply{}) + uintptr(len(sendData)) + 16)
	replyBuf := make([]byte, replySize)

	opts := ipOptionInformation{
		Ttl: byte(ttl),
	}

	start := time.Now()
	ret, _, _ := procIcmpSendEcho.Call(
		hIcmp,
		uintptr(destIP),
		uintptr(unsafe.Pointer(&sendData[0])),
		uintptr(len(sendData)),
		uintptr(unsafe.Pointer(&opts)),
		uintptr(unsafe.Pointer(&replyBuf[0])),
		uintptr(replySize),
		uintptr(timeoutMs),
	)

	rtt := float64(time.Since(start).Microseconds()) / 1000.0
	reply := (*icmpEchoReply)(unsafe.Pointer(&replyBuf[0]))
	replyIP := net.IPv4(byte(reply.Address), byte(reply.Address>>8), byte(reply.Address>>16), byte(reply.Address>>24)).String()

	if ret == 0 || reply.Status != ipSuccess {
		var statusText string
		switch reply.Status {
		case ipReqTimedOut:
			statusText = "请求超时 (Request Timed Out)"
		case ipDestHostUnreach:
			statusText = "目标主机不可达"
		case ipDestNetUnreach:
			statusText = "目标网络不可达"
		default:
			statusText = fmt.Sprintf("ICMP 状态码 %d", reply.Status)
		}
		return PingResult{
			Success: false,
			Host:    host,
			IP:      ipv4.String(),
			RTTMs:   rtt,
			Error:   statusText,
		}, nil
	}

	// 优先使用 Win32 API 内部记录的 RTT，若小于 1ms 则用高精度测量微秒换算
	finalRTT := float64(reply.RoundTripTime)
	if finalRTT <= 0 && rtt > 0 {
		finalRTT = rtt
	}

	resTTL := int(reply.Options.Ttl)
	if resTTL <= 0 {
		resTTL = ttl
	}

	return PingResult{
		Success: true,
		Host:    host,
		IP:      replyIP,
		RTTMs:   finalRTT,
		TTL:     resTTL,
		Bytes:   int(reply.DataSize),
	}, nil
}

// winTraceHop 发送指定 TTL 的 ICMP 包，检测特定跳数的路由节点
func winTraceHop(host string, hop byte, timeoutMs int, packetSize int) (HopResult, error) {
	hIcmp, _, err := procIcmpCreateFile.Call()
	if hIcmp == 0 || hIcmp == ^uintptr(0) {
		return HopResult{Hop: int(hop), Status: "ERROR", Error: fmt.Sprintf("IcmpCreateFile 错误: %v", err)}, nil
	}
	defer procIcmpCloseHandle.Call(hIcmp)

	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return HopResult{Hop: int(hop), Status: "ERROR", Error: "解析域名失败"}, nil
	}

	var ipv4 net.IP
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			ipv4 = v4
			break
		}
	}
	if ipv4 == nil {
		return HopResult{Hop: int(hop), Status: "ERROR", Error: "缺少 IPv4 地址"}, nil
	}

	destIP := *(*uint32)(unsafe.Pointer(&ipv4[0]))
	sendData := make([]byte, packetSize)
	for i := range sendData {
		sendData[i] = byte('a' + (i % 26))
	}

	replySize := uint32(unsafe.Sizeof(icmpEchoReply{}) + uintptr(len(sendData)) + 16)
	replyBuf := make([]byte, replySize)

	opts := ipOptionInformation{Ttl: hop}

	start := time.Now()
	ret, _, _ := procIcmpSendEcho.Call(
		hIcmp,
		uintptr(destIP),
		uintptr(unsafe.Pointer(&sendData[0])),
		uintptr(len(sendData)),
		uintptr(unsafe.Pointer(&opts)),
		uintptr(unsafe.Pointer(&replyBuf[0])),
		uintptr(replySize),
		uintptr(timeoutMs),
	)

	rtt := float64(time.Since(start).Microseconds()) / 1000.0
	reply := (*icmpEchoReply)(unsafe.Pointer(&replyBuf[0]))
	replyIP := net.IPv4(byte(reply.Address), byte(reply.Address>>8), byte(reply.Address>>16), byte(reply.Address>>24)).String()

	finalRTT := float64(reply.RoundTripTime)
	if finalRTT <= 0 && rtt > 0 {
		finalRTT = rtt
	}

	if ret == 0 {
		if reply.Status == ipReqTimedOut || reply.Status == 0 {
			return HopResult{
				Hop:    int(hop),
				Status: "TIMEOUT",
				IP:     "*",
				RTTMs:  0,
			}, nil
		}
	}

	hostname := ""
	if replyIP != "0.0.0.0" && replyIP != "*" {
		// 异步快速反查主机名，设置超短超时避免卡顿
		hostname = fastLookupHostname(replyIP)
	}

	if reply.Status == ipSuccess {
		return HopResult{
			Hop:      int(hop),
			IP:       replyIP,
			Hostname: hostname,
			RTTMs:    finalRTT,
			Status:   "SUCCESS",
			IsFinal:  true,
		}, nil
	}

	if reply.Status == ipTtlExpiredTransit || reply.Status == ipTtlExpiredReasm {
		isFinal := replyIP == ipv4.String()
		return HopResult{
			Hop:      int(hop),
			IP:       replyIP,
			Hostname: hostname,
			RTTMs:    finalRTT,
			Status:   "EXPIRED",
			IsFinal:  isFinal,
		}, nil
	}

	if reply.Status == ipReqTimedOut {
		return HopResult{
			Hop:    int(hop),
			IP:     "*",
			Status: "TIMEOUT",
			RTTMs:  0,
		}, nil
	}

	return HopResult{
		Hop:      int(hop),
		IP:       replyIP,
		Hostname: hostname,
		RTTMs:    finalRTT,
		Status:   fmt.Sprintf("STATUS_%d", reply.Status),
		IsFinal:  replyIP == ipv4.String(),
	}, nil
}

// fastLookupHostname 快速反查主机名，超时 300ms，失败直接返回空字符串
func fastLookupHostname(ip string) string {
	ch := make(chan string, 1)
	go func() {
		names, err := net.LookupAddr(ip)
		if err == nil && len(names) > 0 {
			clean := strings.TrimSuffix(names[0], ".")
			ch <- clean
			return
		}
		ch <- ""
	}()

	select {
	case name := <-ch:
		return name
	case <-time.After(300 * time.Millisecond):
		return ""
	}
}
