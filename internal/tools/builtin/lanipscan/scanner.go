// Package lanipscan 负责全网段高并发 IP 探测引擎，集成 Windows 原生 SendARP 与非 Windows 快速 TCP 探测
package lanipscan

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ScannerManager 全网段并发扫描引擎管理器
type ScannerManager struct {
	mu           sync.RWMutex
	runID        uint64
	scanning     bool
	continuous   bool
	round        int
	prefix       string
	scannedCount int
	totalOnline  int
	totalOffline int
	items        []HostResult
	cancelFunc   context.CancelFunc
}

var globalScanner = &ScannerManager{}

func validateSubnetPrefix(raw string) (string, error) {
	prefix := strings.TrimSuffix(strings.TrimSpace(raw), ".")
	parts := strings.Split(prefix, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("请输入有效的三段式 IPv4 网段前缀（如 192.168.11）")
	}
	clean := make([]string, 3)
	for i, part := range parts {
		if part == "" {
			return "", fmt.Errorf("请输入有效的三段式 IPv4 网段前缀（如 192.168.11）")
		}
		v, err := strconv.Atoi(part)
		if err != nil || v < 0 || v > 255 {
			return "", fmt.Errorf("网段前缀含无效数字 %q（每段须在 0-255 之间）", part)
		}
		clean[i] = strconv.Itoa(v)
	}
	return strings.Join(clean, "."), nil
}

// StartScan 启动后台扫描/实时监测任务
func (sm *ScannerManager) StartScan(prefix string, timeoutMs, intervalMs int, continuous bool) (map[string]string, error) {
	cleanPrefix, err := validateSubnetPrefix(prefix)
	if err != nil {
		return nil, err
	}

	if timeoutMs <= 0 {
		timeoutMs = 200
	}
	if intervalMs <= 0 {
		intervalMs = 1000
	}

	sm.mu.Lock()
	if sm.cancelFunc != nil {
		sm.cancelFunc()
	}

	ctx, cancel := context.WithCancel(context.Background())
	sm.runID++
	currentRunID := sm.runID
	sm.cancelFunc = cancel
	sm.scanning = true
	sm.continuous = continuous
	sm.round = 0
	sm.prefix = cleanPrefix
	sm.scannedCount = 0
	sm.totalOnline = 0
	sm.totalOffline = 0

	sm.items = make([]HostResult, 254)
	for i := 0; i < 254; i++ {
		sm.items[i] = HostResult{
			Host:   i + 1,
			IP:     fmt.Sprintf("%s.%d", cleanPrefix, i+1),
			Status: "unscanned",
			RTTMs:  -1,
		}
	}
	sm.mu.Unlock()

	// 异步执行极速并发探测/实时循环监测
	go sm.runScan(ctx, currentRunID, cleanPrefix, timeoutMs, intervalMs, continuous)

	return map[string]string{"status": "started"}, nil
}

// runScan 后台并发探测网段（支持单次扫描与实时持续监测循环）
func (sm *ScannerManager) runScan(ctx context.Context, runID uint64, prefix string, timeoutMs, intervalMs int, continuous bool) {
	timeout := time.Duration(timeoutMs) * time.Millisecond
	interval := time.Duration(intervalMs) * time.Millisecond
	if interval < 100*time.Millisecond {
		interval = 1000 * time.Millisecond
	}

	for {
		select {
		case <-ctx.Done():
			sm.mu.Lock()
			if sm.runID == runID {
				sm.scanning = false
			}
			sm.mu.Unlock()
			return
		default:
		}

		var wg sync.WaitGroup
		var probeMu sync.Mutex
		onlineCount := 0
		offlineCount := 0

		for i := 1; i <= 254; i++ {
			hostNum := i
			targetIP := fmt.Sprintf("%s.%d", prefix, hostNum)

			wg.Add(1)
			go func(h int, ip string) {
				defer wg.Done()

				select {
				case <-ctx.Done():
					return
				default:
				}

				// 极速探测单个 IP
				res := probeHost(ctx, ip, timeout)
				res.Host = h

				probeMu.Lock()
				if res.Status == "online" {
					onlineCount++
				} else {
					offlineCount++
				}
				probeMu.Unlock()

				// 实时更新单个主机结果（校验 runID 避免旧扫描污染新会话）
				sm.mu.Lock()
				if sm.scanning && sm.runID == runID {
					sm.items[h-1] = res
					if sm.round == 0 && sm.scannedCount < 254 {
						sm.scannedCount++
					}
				}
				sm.mu.Unlock()
			}(hostNum, targetIP)
		}

		wg.Wait()

		sm.mu.Lock()
		if sm.runID != runID {
			sm.mu.Unlock()
			return
		}
		if sm.scannedCount < 254 {
			sm.scannedCount = 254
		}
		sm.round++
		sm.totalOnline = onlineCount
		sm.totalOffline = offlineCount
		sm.mu.Unlock()

		if !continuous {
			break
		}

		select {
		case <-ctx.Done():
			sm.mu.Lock()
			if sm.runID == runID {
				sm.scanning = false
			}
			sm.mu.Unlock()
			return
		case <-time.After(interval):
		}
	}

	sm.mu.Lock()
	if sm.runID == runID {
		sm.scanning = false
	}
	sm.mu.Unlock()
}

// GetProgress 获取当前扫描进度
func (sm *ScannerManager) GetProgress() (*ProgressResult, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	itemsCopy := make([]HostResult, len(sm.items))
	copy(itemsCopy, sm.items)

	return &ProgressResult{
		Scanning:     sm.scanning,
		Continuous:   sm.continuous,
		Round:        sm.round,
		Prefix:       sm.prefix,
		ScannedCount: sm.scannedCount,
		TotalOnline:  sm.totalOnline,
		TotalOffline: sm.totalOffline,
		Items:        itemsCopy,
	}, nil
}

// StopScan 中断扫描
func (sm *ScannerManager) StopScan() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.cancelFunc != nil {
		sm.cancelFunc()
		sm.cancelFunc = nil
	}
	sm.scanning = false
}

// probeHost 极速探测单个 IP
func probeHost(ctx context.Context, ip string, timeout time.Duration) HostResult {
	_ = ctx
	start := time.Now()

	// 1. 在 Windows 上直接使用系统原生 SendARP（硬件级毫秒响应，失败即离线）
	if runtime.GOOS == "windows" {
		if mac, ok, rtt := sendARPWin(ip); ok {
			return HostResult{
				IP:     ip,
				Status: "online",
				RTTMs:  rtt,
				MAC:    mac,
			}
		}
		return HostResult{
			IP:     ip,
			Status: "offline",
			RTTMs:  -1,
		}
	}

	// 2. 非 Windows 系统（macOS / Linux）：多端口快速探测 + ARP 缓存补充 MAC 地址
	ports := []string{"80", "443", "22", "445", "548", "8080"}
	perTimeout := timeout / 2
	if perTimeout < 120*time.Millisecond {
		perTimeout = 120 * time.Millisecond
	}
	for _, port := range ports {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, port), perTimeout)
		if err == nil {
			conn.Close()
			mac := lookupUnixARPMac(ip)
			return HostResult{
				IP:     ip,
				Status: "online",
				RTTMs:  time.Since(start).Milliseconds(),
				MAC:    mac,
			}
		}
	}
	if mac := lookupUnixARPMac(ip); mac != "" {
		return HostResult{
			IP:     ip,
			Status: "online",
			RTTMs:  time.Since(start).Milliseconds(),
			MAC:    mac,
		}
	}

	return HostResult{
		IP:     ip,
		Status: "offline",
		RTTMs:  -1,
	}
}
