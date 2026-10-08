// Package pingtrace 提供「Ping 与路由追踪 (MTR)」工具模块：
//
//   - 实时连续图形化 Ping，记录时延、抖动、丢包率并绘制动态 RTT 曲线；
//   - 支持 ICMP Ping（原生 Win32 IcmpSendEcho 免管理员权限）与 TCP Ping（指定端口探测，防禁 ping）；
//   - WinMTR 风格路由链路跳点排查（Traceroute），逐跳分析丢包率与往返时延。
package pingtrace

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"toolbox/internal/tools"
	"unsafe"
)

const ToolID = "ping-trace"

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "Ping 与路由追踪",
		Description: "图形化实时连续 Ping 延迟波动监测，支持 ICMP/TCP 探测与 WinMTR 风格路由逐跳链路诊断",
		Category:    tools.CatNetwork,
		Tags:        []string{"ping", "traceroute", "mtr", "网络诊断", "延时", "丢包", "路由"},
		Keywords: []string{
			"ping", "traceroute", "mtr", "tracert", "网络延时", "路由追踪", "网络测试", "丢包率", "icmp", "tcp-ping",
		},
		Icon:     "activity",
		Order:    25,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/Ping与路由追踪使用说明.md",
		Degraded: "需要网络连接探测目标主机与中间路由",
	}
}

const (
	ActionPingOnce  = "ping-once"
	ActionTraceHop  = "trace-hop"
	ActionTraceFull = "trace-full"
)

type Payload struct {
	Action     string `json:"action"`     // ping-once | trace-hop | trace-full
	Host       string `json:"host"`       // 目标域名或 IP
	Protocol   string `json:"protocol"`   // icmp (默认) | tcp
	Port       int    `json:"port"`       // TCP 端口 (默认 80)
	TimeoutMs  int    `json:"timeoutMs"`  // 超时时间毫秒 (默认 1000)
	PacketSize int    `json:"packetSize"` // ICMP 包载荷大小字节 (默认 32)
	Hop        int    `json:"hop"`        // trace-hop 指定跳数 (TTL)
	MaxHops    int    `json:"maxHops"`    // trace-full 最大跳数 (默认 30)
}

type PingResult struct {
	Success bool    `json:"success"`
	Host    string  `json:"host"`
	IP      string  `json:"ip"`
	RTTMs   float64 `json:"rttMs"`
	TTL     int     `json:"ttl"`
	Bytes   int     `json:"bytes"`
	Error   string  `json:"error,omitempty"`
	Time    string  `json:"time"`
}

type HopResult struct {
	Hop      int     `json:"hop"`
	IP       string  `json:"ip"`
	Hostname string  `json:"hostname"`
	RTTMs    float64 `json:"rttMs"`
	Status   string  `json:"status"` // SUCCESS | EXPIRED | TIMEOUT | ERROR
	IsFinal  bool    `json:"isFinal"`
	Error    string  `json:"error,omitempty"`
}

type TraceFullResult struct {
	Host    string      `json:"host"`
	Target  string      `json:"target"`
	Hops    []HopResult `json:"hops"`
	Reached bool        `json:"reached"`
}

// Win32 Icmp API 定义
var (
	iphlpapi            = syscall.NewLazyDLL("iphlpapi.dll")
	procIcmpCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	procIcmpCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
	procIcmpSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
)

type ipOptionInformation struct {
	Ttl         byte
	Tos         byte
	Flags       byte
	OptionsSize byte
	OptionsData uintptr
}

type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

const (
	ipSuccess           = 0
	ipBufTooSmall       = 11001
	ipDestNetUnreach    = 11002
	ipDestHostUnreach   = 11003
	ipDestProtUnreach   = 11004
	ipDestPortUnreach   = 11005
	ipNoResources       = 11006
	ipBadOption         = 11007
	ipHwError           = 11008
	ipPacketTooBig      = 11009
	ipReqTimedOut       = 11010
	ipBadReq            = 11011
	ipBadRoute          = 11012
	ipTtlExpiredTransit = 11013
	ipTtlExpiredReasm   = 11014
	ipParamProblem      = 11015
	ipSourceQuench      = 11016
	ipOptionTooBig      = 11017
	ipBadDestination    = 11018
)

func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	_ = ctx
	var req Payload
	if err := json.Unmarshal([]byte(payloadJSON), &req); err != nil {
		return nil, fmt.Errorf("解析请求参数失败: %w", err)
	}

	req.Host = strings.TrimSpace(req.Host)
	if req.Host == "" {
		return nil, fmt.Errorf("请输入有效的目标主机名或 IP 地址")
	}

	// 统一去除非法前缀如 http://, https://
	cleanHost := req.Host
	if strings.Contains(cleanHost, "://") {
		parts := strings.SplitN(cleanHost, "://", 2)
		if len(parts) > 1 {
			cleanHost = parts[1]
		}
	}
	if slashIdx := strings.Index(cleanHost, "/"); slashIdx != -1 {
		cleanHost = cleanHost[:slashIdx]
	}
	// 如果带有端口且不是纯 IPv6，分离主机名
	if colonIdx := strings.LastIndex(cleanHost, ":"); colonIdx != -1 && !strings.Contains(cleanHost, "]") {
		if p, err := strconv.Atoi(cleanHost[colonIdx+1:]); err == nil && req.Port == 0 {
			req.Port = p
		}
		cleanHost = cleanHost[:colonIdx]
	}
	req.Host = cleanHost

	if req.TimeoutMs <= 0 {
		req.TimeoutMs = 1200
	}
	if req.PacketSize <= 0 {
		req.PacketSize = 32
	}
	if req.PacketSize > 1472 {
		req.PacketSize = 1472
	}

	switch req.Action {
	case ActionPingOnce:
		return t.handlePingOnce(req)
	case ActionTraceHop:
		return t.handleTraceHop(req)
	case ActionTraceFull:
		return t.handleTraceFull(req)
	default:
		return nil, fmt.Errorf("不支持的 action: %s", req.Action)
	}
}

func (t *Tool) handlePingOnce(req Payload) (PingResult, error) {
	nowStr := time.Now().Format("15:04:05.000")

	// 1. TCP Ping 模式（探测指定端口开放度与连接延迟，免除系统防火墙丢弃 ICMP 的干扰）
	if strings.ToLower(req.Protocol) == "tcp" {
		port := req.Port
		if port <= 0 {
			port = 80
		}
		targetAddr := net.JoinHostPort(req.Host, strconv.Itoa(port))
		start := time.Now()
		d := net.Dialer{Timeout: time.Duration(req.TimeoutMs) * time.Millisecond}
		conn, err := d.Dial("tcp", targetAddr)
		rtt := float64(time.Since(start).Microseconds()) / 1000.0

		ipStr := req.Host
		if conn != nil {
			if remote := conn.RemoteAddr(); remote != nil {
				if tcpAddr, ok := remote.(*net.TCPAddr); ok {
					ipStr = tcpAddr.IP.String()
				}
			}
			_ = conn.Close()
		} else {
			if ips, lookupErr := net.LookupIP(req.Host); lookupErr == nil && len(ips) > 0 {
				ipStr = ips[0].String()
			}
		}

		if err != nil {
			return PingResult{
				Success: false,
				Host:    req.Host,
				IP:      ipStr,
				RTTMs:   rtt,
				Error:   err.Error(),
				Time:    nowStr,
			}, nil
		}

		return PingResult{
			Success: true,
			Host:    req.Host,
			IP:      ipStr,
			RTTMs:   rtt,
			TTL:     64,
			Bytes:   0,
			Time:    nowStr,
		}, nil
	}

	// 2. ICMP Ping 模式
	if runtime.GOOS == "windows" {
		res, err := winIcmpEcho(req.Host, 64, req.TimeoutMs, req.PacketSize)
		if err == nil {
			res.Time = nowStr
			return res, nil
		}
	}

	// Fallback: 外部 ping 命令行兜底
	return execPingFallback(req.Host, req.TimeoutMs, nowStr)
}

func (t *Tool) handleTraceHop(req Payload) (HopResult, error) {
	hop := req.Hop
	if hop <= 0 {
		hop = 1
	}
	if runtime.GOOS == "windows" {
		return winTraceHop(req.Host, byte(hop), req.TimeoutMs, req.PacketSize)
	}
	return HopResult{
		Hop:    hop,
		Status: "ERROR",
		Error:  "非 Windows 环境请使用 trace-full",
	}, nil
}

func (t *Tool) handleTraceFull(req Payload) (TraceFullResult, error) {
	maxHops := req.MaxHops
	if maxHops <= 0 || maxHops > 64 {
		maxHops = 30
	}
	timeout := req.TimeoutMs
	if timeout <= 0 {
		timeout = 1000
	}

	res := TraceFullResult{
		Host: req.Host,
		Hops: make([]HopResult, 0, maxHops),
	}

	// 解析目标 IP
	ips, err := net.LookupIP(req.Host)
	if err == nil && len(ips) > 0 {
		for _, ip := range ips {
			if ip.To4() != nil {
				res.Target = ip.String()
				break
			}
		}
	}
	if res.Target == "" && len(ips) > 0 {
		res.Target = ips[0].String()
	}

	// Windows 原生逐跳探测
	if runtime.GOOS == "windows" {
		for h := 1; h <= maxHops; h++ {
			hopRes, _ := winTraceHop(req.Host, byte(h), timeout, 32)
			res.Hops = append(res.Hops, hopRes)
			if hopRes.IsFinal || hopRes.Status == "SUCCESS" {
				res.Reached = true
				break
			}
		}
		return res, nil
	}

	// 非 Windows 环境采用系统 tracert / traceroute
	return execTracerouteFallback(req.Host, maxHops, timeout)
}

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

// 快速反查主机名，超时 300ms，失败直接返回空字符串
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

// execPingFallback 系统自带 ping 命令兜底
func execPingFallback(host string, timeoutMs int, nowStr string) (PingResult, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "1", "-w", strconv.Itoa(timeoutMs), host)
	} else {
		cmd = exec.Command("ping", "-c", "1", "-W", strconv.Itoa(timeoutMs/1000), host)
	}

	start := time.Now()
	out, err := cmd.CombinedOutput()
	rtt := float64(time.Since(start).Microseconds()) / 1000.0

	outStr := string(out)
	if err != nil {
		return PingResult{
			Success: false,
			Host:    host,
			RTTMs:   rtt,
			Error:   "请求超时或不可达",
			Time:    nowStr,
		}, nil
	}

	// 提取 TTL 和延时
	ttl := 64
	if strings.Contains(outStr, "TTL=") || strings.Contains(outStr, "ttl=") {
		parts := strings.Fields(outStr)
		for _, p := range parts {
			if strings.HasPrefix(strings.ToUpper(p), "TTL=") {
				val := strings.TrimPrefix(strings.ToUpper(p), "TTL=")
				if v, e := strconv.Atoi(val); e == nil {
					ttl = v
				}
			}
		}
	}

	return PingResult{
		Success: true,
		Host:    host,
		IP:      host,
		RTTMs:   rtt,
		TTL:     ttl,
		Bytes:   32,
		Time:    nowStr,
	}, nil
}

// execTracerouteFallback 非 Windows 兜底
func execTracerouteFallback(host string, maxHops int, timeoutMs int) (TraceFullResult, error) {
	_ = timeoutMs
	cmd := exec.Command("traceroute", "-m", strconv.Itoa(maxHops), "-n", host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return TraceFullResult{Host: host}, err
	}

	res := TraceFullResult{
		Host: host,
		Hops: make([]HopResult, 0),
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "traceroute") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			hopNum, _ := strconv.Atoi(fields[0])
			ip := fields[1]
			rtt := 0.0
			if len(fields) >= 3 {
				rttStr := strings.TrimSuffix(fields[2], "ms")
				rtt, _ = strconv.ParseFloat(rttStr, 64)
			}
			res.Hops = append(res.Hops, HopResult{
				Hop:    hopNum,
				IP:     ip,
				RTTMs:  rtt,
				Status: "SUCCESS",
			})
		}
	}
	return res, nil
}
