// Package pingtrace 负责逐跳路由诊断 (Hop) 与全链路排查 (Full Trace)，支持跨平台命令行兜底
package pingtrace

import (
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// handleTraceHop 处理单跳路由诊断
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

// handleTraceFull 处理完整路由跳点排查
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

// execTracerouteFallback 非 Windows 兜底
func execTracerouteFallback(host string, maxHops int, timeoutMs int) (TraceFullResult, error) {
	_ = timeoutMs
	cmd := exec.Command("traceroute", "-m", strconv.Itoa(maxHops), "-n", host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return TraceFullResult{Host: host}, err
	}
	return parseTracerouteOutput(host, string(out)), nil
}

// parseTracerouteOutput 解析系统 traceroute 命令输出为逐跳结果
func parseTracerouteOutput(host, out string) TraceFullResult {
	res := TraceFullResult{
		Host: host,
		Hops: make([]HopResult, 0),
	}
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "traceroute") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			hopNum, err := strconv.Atoi(fields[0])
			if err != nil {
				continue
			}
			ip := fields[1]
			if ip == "*" {
				continue
			}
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
	return res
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
