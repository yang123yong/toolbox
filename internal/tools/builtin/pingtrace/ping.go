// Package pingtrace 负责单次 Ping 探测处理，支持 TCP 端口探测与系统原生 ping 命令行兜底
package pingtrace

import (
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// handlePingOnce 执行单次 Ping 探测 (ICMP 或 TCP)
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

// execPingFallback 系统自带 ping 命令兜底
func execPingFallback(host string, timeoutMs int, nowStr string) (PingResult, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "1", "-w", strconv.Itoa(timeoutMs), host)
	} else {
		timeoutSec := timeoutMs / 1000
		if timeoutSec < 1 {
			timeoutSec = 1
		}
		cmd = exec.Command("ping", "-c", "1", "-W", strconv.Itoa(timeoutSec), host)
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
