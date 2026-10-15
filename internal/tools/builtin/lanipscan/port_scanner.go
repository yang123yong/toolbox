// Package lanipscan 负责高并发多模式端口扫描引擎 (支持单IP范围/列表/网段/CIDR)
package lanipscan

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// PortScanManager 端口扫描引擎管理器
type PortScanManager struct {
	mu           sync.RWMutex
	scanning     bool
	totalPorts   int
	scannedCount int
	openCount    int
	logs         []string
	openResults  []PortResultItem
	cancelFunc   context.CancelFunc
}

var globalPortScanner = &PortScanManager{}

// StartPortScan 启动端口扫描任务
func (pm *PortScanManager) StartPortScan(p Payload) (map[string]string, error) {
	pm.mu.Lock()
	if pm.cancelFunc != nil {
		pm.cancelFunc()
	}

	ctx, cancel := context.WithCancel(context.Background())
	pm.cancelFunc = cancel
	pm.scanning = true
	pm.totalPorts = 0
	pm.scannedCount = 0
	pm.openCount = 0
	pm.logs = make([]string, 0, 100)
	pm.openResults = make([]PortResultItem, 0, 50)
	pm.mu.Unlock()

	go pm.runPortScan(ctx, p)
	return map[string]string{"status": "started"}, nil
}

// runPortScan 并发极速端口扫描任务
func (pm *PortScanManager) runPortScan(ctx context.Context, p Payload) {
	timeoutMs := p.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = 50
	}
	timeout := time.Duration(timeoutMs) * time.Millisecond

	type task struct {
		ip   string
		port int
	}
	var tasks []task

	switch p.Mode {
	case "single-range":
		ip := strings.TrimSpace(p.TargetIP)
		if ip == "" {
			ip = "127.0.0.1"
		}
		startP := p.StartPort
		endP := p.EndPort
		if startP <= 0 {
			startP = 1
		}
		if endP <= 0 || endP > 65535 {
			endP = 65535
		}
		if startP > endP {
			startP, endP = endP, startP
		}
		for port := startP; port <= endP; port++ {
			tasks = append(tasks, task{ip: ip, port: port})
		}

	case "single-list":
		ip := strings.TrimSpace(p.TargetIP)
		if ip == "" {
			ip = "127.0.0.1"
		}
		ports := parsePortList(p.PortListStr)
		for _, port := range ports {
			tasks = append(tasks, task{ip: ip, port: port})
		}

	case "subnet-list":
		prefix := strings.TrimSuffix(strings.TrimSpace(p.Subnet), ".")
		if prefix == "" {
			prefix = "192.168.11"
		}
		startH := p.StartHost
		endH := p.EndHost
		if startH <= 0 {
			startH = 1
		}
		if endH <= 0 || endH > 254 {
			endH = 254
		}
		ports := parsePortList(p.PortListStr)
		for h := startH; h <= endH; h++ {
			ip := fmt.Sprintf("%s.%d", prefix, h)
			for _, port := range ports {
				tasks = append(tasks, task{ip: ip, port: port})
			}
		}

	case "cidr":
		ipStr := fmt.Sprintf("%d.%d.%d.%d", p.IP1, p.IP2, p.IP3, p.IP4)
		prefix := extractIPPrefix(ipStr)
		ports := parsePortList(p.PortListStr)
		for h := 1; h <= 254; h++ {
			ip := fmt.Sprintf("%s.%d", prefix, h)
			for _, port := range ports {
				tasks = append(tasks, task{ip: ip, port: port})
			}
		}

	default:
		ip := strings.TrimSpace(p.TargetIP)
		if ip == "" {
			ip = "127.0.0.1"
		}
		ports := parsePortList(p.PortListStr)
		for _, port := range ports {
			tasks = append(tasks, task{ip: ip, port: port})
		}
	}

	total := len(tasks)
	pm.mu.Lock()
	pm.totalPorts = total
	pm.logs = append(pm.logs, fmt.Sprintf("开始端口扫描: 共 %d 个目标端口 (超时 %d ms)...", total, timeoutMs))
	pm.mu.Unlock()

	concurrency := 200
	if total < concurrency {
		concurrency = total
	}
	if concurrency <= 0 {
		concurrency = 1
	}

	taskChan := make(chan task, total)
	for _, t := range tasks {
		taskChan <- t
	}
	close(taskChan)

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range taskChan {
				select {
				case <-ctx.Done():
					return
				default:
				}

				target := fmt.Sprintf("%s:%d", t.ip, t.port)
				start := time.Now()
				conn, err := net.DialTimeout("tcp", target, timeout)
				rtt := time.Since(start).Milliseconds()

				pm.mu.Lock()
				pm.scannedCount++
				if err == nil {
					conn.Close()
					pm.openCount++
					resItem := PortResultItem{
						IP:    t.ip,
						Port:  t.port,
						Open:  true,
						RTTMs: rtt,
					}
					pm.openResults = append(pm.openResults, resItem)
					pm.logs = append(pm.logs, fmt.Sprintf("[+] %s:%d  --> 【开放】 (RTT=%dms)", t.ip, t.port, rtt))
				}
				pm.mu.Unlock()
			}
		}()
	}

	wg.Wait()

	pm.mu.Lock()
	pm.scanning = false
	pm.logs = append(pm.logs, fmt.Sprintf("扫描完成！共探测 %d 个端口，开放 %d 个", pm.scannedCount, pm.openCount))
	pm.mu.Unlock()
}

// GetPortProgress 获取端口扫描实时进度
func (pm *PortScanManager) GetPortProgress() (*PortScanProgress, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	logsCopy := make([]string, len(pm.logs))
	copy(logsCopy, pm.logs)

	resultsCopy := make([]PortResultItem, len(pm.openResults))
	copy(resultsCopy, pm.openResults)

	res := &PortScanProgress{
		Scanning:     pm.scanning,
		TotalPorts:   pm.totalPorts,
		ScannedCount: pm.scannedCount,
		OpenCount:    pm.openCount,
		Logs:         logsCopy,
		OpenResults:  resultsCopy,
	}
	return res, nil
}

// StopPortScan 中断端口扫描
func (pm *PortScanManager) StopPortScan() {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if pm.cancelFunc != nil {
		pm.cancelFunc()
		pm.cancelFunc = nil
	}
	pm.scanning = false
}

// parsePortList 从字符串分词解析合法端口列表
func parsePortList(s string) []int {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == ';' || r == '\t' || r == '-'
	})
	var list []int
	for _, p := range parts {
		var port int
		if _, err := fmt.Sscanf(p, "%d", &port); err == nil && port > 0 && port <= 65535 {
			list = append(list, port)
		}
	}
	if len(list) == 0 {
		list = []int{80, 443, 22, 21, 445, 3389, 8080, 8443}
	}
	return list
}
