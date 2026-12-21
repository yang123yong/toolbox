// Package sshclient: 系统监控原始数据解析函数集
package sshclient

import (
	"bufio"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
)

// splitSections 拆分带有 ===SECTION=== 标记的多段脚本输出
func splitSections(raw string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(raw, "\n")
	var currentKey string
	var sb strings.Builder

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "===") && strings.HasSuffix(trimmed, "===") {
			if currentKey != "" {
				result[currentKey] = sb.String()
				sb.Reset()
			}
			currentKey = strings.Trim(trimmed, "=")
		} else if currentKey != "" {
			sb.WriteString(line)
			sb.WriteString("\n")
		}
	}
	if currentKey != "" {
		result[currentKey] = sb.String()
	}

	return result
}

// parseUptime 解析运行时间
func parseUptime(content string) string {
	parts := strings.Fields(content)
	if len(parts) == 0 {
		return "运行 0 天"
	}
	sec, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || sec <= 0 {
		return "运行 0 天"
	}

	days := int(sec / 86400)
	if days >= 1 {
		return fmt.Sprintf("运行 %d 天", days)
	}
	hours := int(sec / 3600)
	mins := int((sec - float64(hours*3600)) / 60)
	if hours >= 1 {
		return fmt.Sprintf("运行 %d 小时 %d 分", hours, mins)
	}
	return fmt.Sprintf("运行 %d 分钟", mins)
}

// parseLoadAvg 解析负载均值
func parseLoadAvg(content string) SysLoadAvg {
	parts := strings.Fields(content)
	if len(parts) >= 3 {
		return SysLoadAvg{
			Load1:  parts[0],
			Load5:  parts[1],
			Load15: parts[2],
		}
	}
	return SysLoadAvg{Load1: "0.00", Load5: "0.00", Load15: "0.00"}
}

// parseMemInfo 解析内存与 Swap
func parseMemInfo(content string) (SysMemory, SysSwap) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var memTotalKB, memFreeKB, memAvailableKB, buffersKB, cachedKB uint64
	var swapTotalKB, swapFreeKB uint64

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		valFields := strings.Fields(parts[1])
		if len(valFields) == 0 {
			continue
		}
		val, _ := strconv.ParseUint(valFields[0], 10, 64)

		switch key {
		case "MemTotal":
			memTotalKB = val
		case "MemFree":
			memFreeKB = val
		case "MemAvailable":
			memAvailableKB = val
		case "Buffers":
			buffersKB = val
		case "Cached":
			cachedKB = val
		case "SwapTotal":
			swapTotalKB = val
		case "SwapFree":
			swapFreeKB = val
		}
	}

	memTotalBytes := memTotalKB * 1024
	var memUsedBytes uint64
	if memAvailableKB > 0 && memTotalKB >= memAvailableKB {
		memUsedBytes = (memTotalKB - memAvailableKB) * 1024
	} else if memTotalKB >= (memFreeKB + buffersKB + cachedKB) {
		memUsedBytes = (memTotalKB - memFreeKB - buffersKB - cachedKB) * 1024
	}

	var memPercent float64
	if memTotalBytes > 0 {
		memPercent = math.Round(float64(memUsedBytes)/float64(memTotalBytes)*1000) / 10
	}

	swapTotalBytes := swapTotalKB * 1024
	var swapUsedBytes uint64
	if swapTotalKB >= swapFreeKB {
		swapUsedBytes = (swapTotalKB - swapFreeKB) * 1024
	}
	var swapPercent float64
	if swapTotalBytes > 0 {
		swapPercent = math.Round(float64(swapUsedBytes)/float64(swapTotalBytes)*1000) / 10
	}

	mem := SysMemory{
		TotalBytes:     memTotalBytes,
		UsedBytes:      memUsedBytes,
		AvailableBytes: memAvailableKB * 1024,
		Percent:        memPercent,
		TotalFormatted: formatBytes(memTotalBytes),
		UsedFormatted:  formatBytes(memUsedBytes),
	}

	swapTotalFormatted := "0"
	swapUsedFormatted := "0"
	if swapTotalBytes > 0 {
		swapTotalFormatted = formatBytes(swapTotalBytes)
		swapUsedFormatted = formatBytes(swapUsedBytes)
	}

	swap := SysSwap{
		TotalBytes:     swapTotalBytes,
		UsedBytes:      swapUsedBytes,
		Percent:        swapPercent,
		TotalFormatted: swapTotalFormatted,
		UsedFormatted:  swapUsedFormatted,
	}

	return mem, swap
}

// parseSysInfo 解析系统环境与 CPU 规格
func parseSysInfo(content string) SysInfo {
	lines := strings.Split(content, "\n")
	var kernel, arch, cpuModel, osName, hostname string
	var cpuCores int

	if len(lines) > 0 {
		unameParts := strings.Fields(lines[0])
		if len(unameParts) >= 3 {
			kernel = unameParts[1]
			arch = unameParts[2]
		} else if len(unameParts) > 0 {
			kernel = unameParts[0]
		}
	}
	if len(lines) > 1 {
		cpuModel = strings.TrimSpace(lines[1])
	}
	if len(lines) > 2 {
		cpuCores, _ = strconv.Atoi(strings.TrimSpace(lines[2]))
	}
	if len(lines) > 3 {
		for i := 3; i < len(lines); i++ {
			trimmed := strings.TrimSpace(lines[i])
			if strings.HasPrefix(trimmed, "PRETTY_NAME=") {
				osName = strings.Trim(strings.TrimPrefix(trimmed, "PRETTY_NAME="), "\"")
			} else if hostname == "" && trimmed != "" && !strings.Contains(trimmed, "=") {
				hostname = trimmed
			}
		}
	}

	if osName == "" {
		osName = "Linux"
	}
	if cpuCores <= 0 {
		cpuCores = 1
	}

	return SysInfo{
		OSName:   osName,
		Kernel:   kernel,
		Arch:     arch,
		CPUModel: cpuModel,
		CPUCores: cpuCores,
		Hostname: hostname,
	}
}

// formatBytes 格式化字节尺寸 (B, K, M, G)
func formatBytes(b uint64) string {
	if b == 0 {
		return "0"
	}
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.1fG", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1fM", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1fK", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%dB", b)
	}
}

// formatRate 格式化实时传输速率 (B, K, M)
func formatRate(b uint64) string {
	if b == 0 {
		return "0B"
	}
	const (
		kb = 1024
		mb = 1024 * kb
	)
	switch {
	case b >= mb:
		return fmt.Sprintf("%.1fM", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%dK", b/kb)
	default:
		return fmt.Sprintf("%dB", b)
	}
}

// isLocalHost 检查 IP 是否为本地环回地址
func isLocalHost(host string) bool {
	if host == "127.0.0.1" || host == "localhost" || host == "::1" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
