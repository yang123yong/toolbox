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

const maxPortScanTasks = 65536

type portScanTask struct {
	ip   string
	port int
}

// PortScanManager 端口扫描引擎管理器
type PortScanManager struct {
	mu           sync.RWMutex
	runID        uint64
	scanning     bool
	totalPorts   int
	scannedCount int
	openCount    int
	logs         []string
	openResults  []PortResultItem
	cancelFunc   context.CancelFunc
}

var globalPortScanner = &PortScanManager{}

func cidrHostIPs(ip1, ip2, ip3, ip4, cidr int) ([]string, error) {
	for _, oct := range []int{ip1, ip2, ip3, ip4} {
		if oct < 0 || oct > 255 {
			return nil, fmt.Errorf("CIDR IP 段必须为 0-255 之间的整数")
		}
	}
	if cidr <= 0 {
		cidr = 24
	}
	if cidr > 32 {
		return nil, fmt.Errorf("CIDR 掩码位必须在 1-32 之间")
	}

	ipVal := uint32(ip1)<<24 | uint32(ip2)<<16 | uint32(ip3)<<8 | uint32(ip4)
	mask := ^uint32(0) << uint(32-cidr)
	if cidr == 0 {
		mask = 0
	}
	netAddr := ipVal & mask
	bcastAddr := netAddr | ^mask

	startAddr := netAddr
	endAddr := bcastAddr
	if cidr <= 30 {
		startAddr = netAddr + 1
		endAddr = bcastAddr - 1
	}

	if endAddr < startAddr {
		return nil, fmt.Errorf("该 CIDR 范围无可扫描主机")
	}
	count := uint64(endAddr-startAddr) + 1
	if count > 4096 {
		return nil, fmt.Errorf("CIDR 主机数过多（%d 个），请将掩码位设为 20 及以上（最多 4096 台主机）", count)
	}

	ips := make([]string, 0, int(count))
	for addr := startAddr; addr <= endAddr; addr++ {
		ips = append(ips, fmt.Sprintf("%d.%d.%d.%d",
			byte(addr>>24), byte(addr>>16), byte(addr>>8), byte(addr)))
		if addr == ^uint32(0) {
			break
		}
	}
	return ips, nil
}

func validateTargetHost(raw string) (string, error) {
	host := strings.TrimSpace(raw)
	if host == "" {
		return "127.0.0.1", nil
	}
	if strings.ContainsAny(host, " \t\r\n/\\") {
		return "", fmt.Errorf("目标地址包含非法字符：%q", raw)
	}
	return host, nil
}

func buildPortScanTasks(p Payload) ([]portScanTask, error) {
	var tasks []portScanTask

	switch p.Mode {
	case "single-range":
		ip, err := validateTargetHost(p.TargetIP)
		if err != nil {
			return nil, err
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
			tasks = append(tasks, portScanTask{ip: ip, port: port})
		}

	case "single-list":
		ip, err := validateTargetHost(p.TargetIP)
		if err != nil {
			return nil, err
		}
		ports := parsePortList(p.PortListStr)
		for _, port := range ports {
			tasks = append(tasks, portScanTask{ip: ip, port: port})
		}

	case "subnet-list":
		prefixInput := p.Subnet
		if strings.TrimSpace(prefixInput) == "" {
			prefixInput = "192.168.11"
		}
		prefix, err := validateSubnetPrefix(prefixInput)
		if err != nil {
			return nil, err
		}
		startH := p.StartHost
		endH := p.EndHost
		if startH <= 0 {
			startH = 1
		}
		if endH <= 0 || endH > 254 {
			endH = 254
		}
		if startH > endH {
			startH, endH = endH, startH
		}
		ports := parsePortList(p.PortListStr)
		if (endH-startH+1)*len(ports) > maxPortScanTasks {
			return nil, fmt.Errorf("扫描目标总数超出上限（%d 个端口任务），请缩小主机或端口范围", maxPortScanTasks)
		}
		for h := startH; h <= endH; h++ {
			ip := fmt.Sprintf("%s.%d", prefix, h)
			for _, port := range ports {
				tasks = append(tasks, portScanTask{ip: ip, port: port})
			}
		}

	case "cidr":
		ips, err := cidrHostIPs(p.IP1, p.IP2, p.IP3, p.IP4, p.CIDR)
		if err != nil {
			return nil, err
		}
		ports := parsePortList(p.PortListStr)
		if len(ips)*len(ports) > maxPortScanTasks {
			return nil, fmt.Errorf("扫描目标总数（%d）超出上限（%d），请缩小 CIDR 范围或端口数量", len(ips)*len(ports), maxPortScanTasks)
		}
		for _, ip := range ips {
			for _, port := range ports {
				tasks = append(tasks, portScanTask{ip: ip, port: port})
			}
		}

	default:
		ip, err := validateTargetHost(p.TargetIP)
		if err != nil {
			return nil, err
		}
		ports := parsePortList(p.PortListStr)
		for _, port := range ports {
			tasks = append(tasks, portScanTask{ip: ip, port: port})
		}
	}

	if len(tasks) > maxPortScanTasks {
		return nil, fmt.Errorf("扫描目标总数（%d）超出上限（%d）", len(tasks), maxPortScanTasks)
	}
	return tasks, nil
}

// StartPortScan 启动端口扫描任务
func (pm *PortScanManager) StartPortScan(p Payload) (map[string]string, error) {
	tasks, err := buildPortScanTasks(p)
	if err != nil {
		return nil, err
	}

	timeoutMs := p.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = 50
	}

	pm.mu.Lock()
	if pm.cancelFunc != nil {
		pm.cancelFunc()
	}

	ctx, cancel := context.WithCancel(context.Background())
	pm.runID++
	currentRunID := pm.runID
	pm.cancelFunc = cancel
	pm.scanning = true
	pm.totalPorts = len(tasks)
	pm.scannedCount = 0
	pm.openCount = 0
	pm.logs = []string{fmt.Sprintf("开始端口扫描: 共 %d 个目标端口 (超时 %d ms)...", len(tasks), timeoutMs)}
	pm.openResults = make([]PortResultItem, 0, 50)
	pm.mu.Unlock()

	go pm.runPortScan(ctx, currentRunID, tasks, time.Duration(timeoutMs)*time.Millisecond)
	return map[string]string{"status": "started"}, nil
}

// runPortScan 并发极速端口扫描任务
func (pm *PortScanManager) runPortScan(ctx context.Context, runID uint64, tasks []portScanTask, timeout time.Duration) {
	total := len(tasks)
	concurrency := 200
	if total < concurrency {
		concurrency = total
	}
	if concurrency <= 0 {
		concurrency = 1
	}

	taskChan := make(chan portScanTask, total)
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

				target := net.JoinHostPort(t.ip, fmt.Sprintf("%d", t.port))
				start := time.Now()
				conn, err := net.DialTimeout("tcp", target, timeout)
				rtt := time.Since(start).Milliseconds()

				pm.mu.Lock()
				if pm.runID == runID && pm.scanning {
					pm.scannedCount++
					if err == nil {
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
				}
				pm.mu.Unlock()
				if err == nil {
					conn.Close()
				}
			}
		}()
	}

	wg.Wait()

	pm.mu.Lock()
	if pm.runID == runID {
		pm.scanning = false
		pm.logs = append(pm.logs, fmt.Sprintf("扫描完成！共探测 %d 个端口，开放 %d 个", pm.scannedCount, pm.openCount))
	}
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
