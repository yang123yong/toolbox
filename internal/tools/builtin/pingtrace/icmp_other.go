//go:build !windows

package pingtrace

import "fmt"

func winIcmpEcho(host string, ttl int, timeoutMs int, packetSize int) (PingResult, error) {
	return PingResult{}, fmt.Errorf("winIcmpEcho 仅在 Windows 平台支持原生调用")
}

func winTraceHop(host string, hop byte, timeoutMs int, packetSize int) (HopResult, error) {
	return HopResult{}, fmt.Errorf("winTraceHop 仅在 Windows 平台支持原生调用")
}
