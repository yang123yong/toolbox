// Package lanipscan 负责全网段高并发 IP 探测引擎，集成 Windows 原生 SendARP 与非 Windows 快速 TCP 探测
package lanipscan

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Windows iphlpapi.dll SendARP 绑定
var (
	iphlpapi    = syscall.NewLazyDLL("iphlpapi.dll")
	procSendARP = iphlpapi.NewProc("SendARP")
)

// ScannerManager 全网段并发扫描引擎管理器
type ScannerManager struct {
	mu           sync.RWMutex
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

// StartScan 启动后台扫描/实时监测任务
func (sm *ScannerManager) StartScan(prefix string, timeoutMs, intervalMs int, continuous bool) (map[string]string, error) {
	prefix = strings.TrimSuffix(strings.TrimSpace(prefix), ".")
	if prefix == "" {
		return nil, fmt.Errorf("请输入有效的网段前缀（如 192.168.11）")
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
	sm.cancelFunc = cancel
	sm.scanning = true
	sm.continuous = continuous
	sm.round = 0
	sm.prefix = prefix
	sm.scannedCount = 0
	sm.totalOnline = 0
	sm.totalOffline = 0

	sm.items = make([]HostResult, 254)
	for i := 0; i < 254; i++ {
		sm.items[i] = HostResult{
			Host:   i + 1,
			IP:     fmt.Sprintf("%s.%d", prefix, i+1),
			Status: "unscanned",
			RTTMs:  -1,
		}
	}
	sm.mu.Unlock()

	// 异步执行极速并发探测/实时循环监测
	go sm.runScan(ctx, prefix, timeoutMs, intervalMs, continuous)

	return map[string]string{"status": "started"}, nil
}

// runScan 后台并发探测网段（支持单次扫描与实时持续监测循环）
func (sm *ScannerManager) runScan(ctx context.Context, prefix string, timeoutMs, intervalMs int, continuous bool) {
	timeout := time.Duration(timeoutMs) * time.Millisecond
	interval := time.Duration(intervalMs) * time.Millisecond
	if interval < 100*time.Millisecond {
		interval = 1000 * time.Millisecond
	}

	for {
		select {
		case <-ctx.Done():
			sm.mu.Lock()
			sm.scanning = false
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

				// 实时更新单个主机结果（驱动前端“扫一个亮一个”）
				sm.mu.Lock()
				if sm.scanning {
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
			sm.scanning = false
			sm.mu.Unlock()
			return
		case <-time.After(interval):
		}
	}

	sm.mu.Lock()
	sm.scanning = false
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

	// 2. 非 Windows 系统快速 TCP 探测
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, "80"), timeout)
	if err == nil {
		conn.Close()
		return HostResult{
			IP:     ip,
			Status: "online",
			RTTMs:  time.Since(start).Milliseconds(),
		}
	}

	return HostResult{
		IP:     ip,
		Status: "offline",
		RTTMs:  -1,
	}
}

// sendARPWin 调用 Windows iphlpapi.dll SendARP 函数
func sendARPWin(ipStr string) (string, bool, int64) {
	if runtime.GOOS != "windows" || procSendARP.Find() != nil {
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
