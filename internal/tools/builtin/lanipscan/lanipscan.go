package lanipscan

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"toolbox/internal/tools"
)

const ToolID = "lan-ip-scan"

// Action 常量定义
const (
	ActionGetInterfaces   = "get-interfaces"
	ActionStartScan       = "start-scan"
	ActionGetProgress     = "get-progress"
	ActionStopScan        = "stop-scan"
	ActionExport          = "export"
	ActionExecCmd         = "exec-cmd"
	ActionPortScan        = "port-scan"
	ActionGetPortProgress = "get-port-progress"
	ActionStopPortScan    = "stop-port-scan"
)

// Windows iphlpapi.dll SendARP 绑定
var (
	iphlpapi    = syscall.NewLazyDLL("iphlpapi.dll")
	procSendARP = iphlpapi.NewProc("SendARP")
)

// NetworkInterface 网卡信息
type NetworkInterface struct {
	Name   string `json:"name"`   // 网卡名称
	IP     string `json:"ip"`     // IPv4 地址
	Mask   string `json:"mask"`   // 子网掩码
	Prefix string `json:"prefix"` // 网段前缀，如 "192.168.11"
}

// HostResult 单个 IP 的扫描结果
type HostResult struct {
	Host     int    `json:"host"`     // 主机号 (1..254)
	IP       string `json:"ip"`       // 完整 IP，如 "192.168.11.1"
	Status   string `json:"status"`   // "unscanned" | "online" | "offline"
	RTTMs    int64  `json:"rttMs"`    // 响应时间 (ms)，-1 表示超时/不通
	MAC      string `json:"mac"`      // MAC 地址 (若有)
	Hostname string `json:"hostname"` // 主机名 (若有)
}

// ProgressResult 进度与结果
type ProgressResult struct {
	Scanning     bool         `json:"scanning"`
	Continuous   bool         `json:"continuous"`
	Round        int          `json:"round"`
	Prefix       string       `json:"prefix"`
	ScannedCount int          `json:"scannedCount"`
	TotalOnline  int          `json:"totalOnline"`
	TotalOffline int          `json:"totalOffline"`
	Items        []HostResult `json:"items"`
}

// PortResultItem 单个端口探测结果
type PortResultItem struct {
	IP    string `json:"ip"`
	Port  int    `json:"port"`
	Open  bool   `json:"open"`
	RTTMs int64  `json:"rttMs"`
}

// PortScanProgress 端口扫描实时进度
type PortScanProgress struct {
	Scanning     bool             `json:"scanning"`
	TotalPorts   int              `json:"totalPorts"`
	ScannedCount int              `json:"scannedCount"`
	OpenCount    int              `json:"openCount"`
	Logs         []string         `json:"logs"`
	OpenResults  []PortResultItem `json:"openResults"`
}

// Payload 前端传入参数
type Payload struct {
	Action      string       `json:"action"`
	Prefix      string       `json:"prefix"`      // 网段前缀，如 "192.168.11"
	CmdType     string       `json:"cmdType"`     // 命令类型: "ping", "tracert", "telnet", "netstat", "arp", "share", "browser"
	TargetIP    string       `json:"targetIp"`    // 目标 IP 地址
	Mode        string       `json:"mode"`        // "single-range" | "single-list" | "subnet-list" | "cidr"
	StartPort   int          `json:"startPort"`   // 开始端口 (如 1)
	EndPort     int          `json:"endPort"`     // 结束端口 (如 65535)
	PortListStr string       `json:"portListStr"` // 端口列表字符串 "80, 443, 22"
	Subnet      string       `json:"subnet"`      // IP网段 "192.168.11"
	StartHost   int          `json:"startHost"`   // 开始主机 1
	EndHost     int          `json:"endHost"`     // 结束主机 254
	IP1         int          `json:"ip1"`         // CIDR IP 段
	IP2         int          `json:"ip2"`
	IP3         int          `json:"ip3"`
	IP4         int          `json:"ip4"`
	CIDR        int          `json:"cidr"`
	TimeoutMs   int          `json:"timeoutMs"`  // 超时时间，默认 200ms
	IntervalMs  int          `json:"intervalMs"` // 轮询间隔时间 (ms)，默认 1000ms
	Continuous  bool         `json:"continuous"` // 是否开启实时持续监测
	Items       []HostResult `json:"items"`      // export 使用
}

// Global Scanner State Manager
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

// Global Port Scanner Manager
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

// Tool 实现 tools.Tool 接口
type Tool struct{}

func New() *Tool {
	return &Tool{}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "局域网 IP 扫描",
		Description: "采用 SendARP 极速硬件连通性探测，全网段 254 主机毫秒级并发扫描与实时网格渲染",
		Category:    tools.CatNetwork,
		Tags:        []string{"网络", "ip", "扫描", "局域网", "ping", "arp", "网卡"},
		Keywords: []string{
			"lan", "ipscan", "局域网", "ip扫描", "网段", "主机扫描", "ping", "arp", "网卡",
		},
		Icon:     "globe",
		Order:    15,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.2.0",
		Degraded: "",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	switch p.Action {
	case ActionGetInterfaces:
		return GetLocalInterfaces()
	case ActionStartScan:
		return globalScanner.StartScan(p.Prefix, p.TimeoutMs, p.IntervalMs, p.Continuous)
	case ActionGetProgress:
		return globalScanner.GetProgress()
	case ActionStopScan:
		globalScanner.StopScan()
		return map[string]string{"status": "stopped"}, nil
	case ActionExport:
		return ExportCSV(p.Prefix, p.Items)
	case ActionExecCmd:
		return ExecuteToolCommand(p.CmdType, p.TargetIP)
	case ActionPortScan:
		return globalPortScanner.StartPortScan(p)
	case ActionGetPortProgress:
		return globalPortScanner.GetPortProgress()
	case ActionStopPortScan:
		globalPortScanner.StopPortScan()
		return map[string]string{"status": "stopped"}, nil
	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

// ExecuteToolCommand 呼出系统原生终端/浏览器/共享文件服务执行调试工具
func ExecuteToolCommand(cmdType, targetIP string) (map[string]string, error) {
	if runtime.GOOS != "windows" {
		return nil, fmt.Errorf("该快捷命令当前仅支持在 Windows 系统下直接调起")
	}

	targetIP = strings.TrimSpace(targetIP)
	if targetIP == "" {
		return nil, fmt.Errorf("目标 IP 不能为空")
	}

	var cmd *exec.Cmd

	switch cmdType {
	case "ping":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("ping %s", targetIP))
	case "tracert":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("tracert %s", targetIP))
	case "telnet":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("telnet %s", targetIP))
	case "netstat":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", "netstat -an")
	case "arp":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("arp -a %s", targetIP))
	case "share":
		cmd = exec.Command("cmd", "/c", "start", fmt.Sprintf("\\\\%s", targetIP))
	case "browser":
		cmd = exec.Command("cmd", "/c", "start", fmt.Sprintf("http://%s", targetIP))
	case "portscan":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("echo 正在对 %s 执行常用端口探测... & powershell -Command \"80,443,22,21,445,3389,8080,8443 | %% { $t=New-Object Net.Sockets.TcpClient; try{ $t.Connect('%s', $_); '端口 '+$_+' [开放]' }catch{ '端口 '+$_+' [关闭]' }finally{ $t.Close() } }\"", targetIP, targetIP))
	default:
		return nil, fmt.Errorf("未知的命令类型: %s", cmdType)
	}

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("调起系统命令失败: %w", err)
	}

	return map[string]string{"status": "ok"}, nil
}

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

// GetLocalInterfaces 获取本机的有效 IPv4 网卡信息
func GetLocalInterfaces() ([]NetworkInterface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网卡信息失败: %w", err)
	}

	var results []NetworkInterface
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() {
				continue
			}

			ip := ipNet.IP.To4()
			if ip == nil {
				continue
			}

			ipStr := ip.String()
			maskStr := net.IP(ipNet.Mask).String()
			prefix := extractIPPrefix(ipStr)

			results = append(results, NetworkInterface{
				Name:   iface.Name,
				IP:     ipStr,
				Mask:   maskStr,
				Prefix: prefix,
			})
		}
	}

	return results, nil
}

func extractIPPrefix(ipStr string) string {
	parts := strings.Split(strings.TrimSpace(ipStr), ".")
	if len(parts) >= 3 {
		return strings.Join(parts[:3], ".")
	}
	return ipStr
}

// ExportCSV 导出为 CSV 文本
func ExportCSV(prefix string, items []HostResult) (string, error) {
	var sb strings.Builder
	sb.WriteString("主机号,IP地址,状态,响应延迟(ms),MAC地址\n")

	sorted := make([]HostResult, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Host < sorted[j].Host
	})

	for _, item := range sorted {
		statusText := "正常/通"
		if item.Status != "online" {
			statusText = "不通"
		}
		rttText := "-"
		if item.RTTMs >= 0 {
			rttText = fmt.Sprintf("%d", item.RTTMs)
		}

		sb.WriteString(fmt.Sprintf("%d,%s,%s,%s,%s\n",
			item.Host,
			item.IP,
			statusText,
			rttText,
			item.MAC,
		))
	}

	return sb.String(), nil
}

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
