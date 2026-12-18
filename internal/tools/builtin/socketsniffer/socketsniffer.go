package socketsniffer

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"toolbox/internal/tools"
)

const ToolID = "socket-sniffer"

// 动作类型常量
const (
	ActionStatus         = "status"
	ActionListInterfaces = "list-interfaces"
	ActionStart          = "start"
	ActionStop           = "stop"
	ActionClear          = "clear"
	ActionSetFilter      = "set-filter"
	ActionInjectSample   = "inject-sample"
	ActionPacketDetail   = "packet-detail"
	ActionExportPackets  = "export-packets"
)

// Tool 实现 tools.Tool 接口
type Tool struct {
	mu sync.RWMutex

	running      bool
	captureID    uint64
	selectedNic  string
	selectedIP   string
	localMAC     string
	startTime    time.Time
	stopSniffer  func()
	errorMessage string

	// 流量与报文统计
	packetSeq    int64
	totalPackets int64
	totalBytes   int64

	// 数据包缓冲
	packets    []PacketLog
	maxPackets int

	// 过滤配置
	filter FilterConfig

	cachedInterfaces []InterfaceInfo
}

func New() *Tool {
	return &Tool{
		packets:    make([]PacketLog, 0, 1000),
		maxPackets: 2000,
		filter: FilterConfig{
			PortFilter: PortFilterConfig{
				Enabled: false,
				Mode:    FilterModeInclude,
				Rules:   make([]PortRule, 0),
			},
			DataBlockFilter: DataBlockFilterConfig{
				Enabled: false,
				Mode:    FilterModeInclude,
				Rules:   make([]DataBlockRule, 0),
			},
		},
	}
}

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "网络抓包工具",
		Description: "仿经典 IPTool 架构的网络数据包抓包分析利器：支持网卡混杂抓包、端口过滤、数据块匹配、协议树逐层解码与十六进制/文本对照",
		Category:    tools.CatNetwork,
		Tags:        []string{"抓包", "IPTool", "网络抓包", "数据块匹配", "端口过滤", "TCP抓包", "UDP抓包", "HexDump", "报文分析"},
		Keywords: []string{
			"sniffer", "packet", "iptool", "抓包", "raw socket", "混杂模式",
			"端口过滤", "数据块匹配", "tcp", "udp", "icmp", "hex", "dump", "wireshark",
		},
		Icon:     "shuffle",
		Order:    15,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "2.0.0",
		DocPath:  "docs/Socket抓包分析使用说明.md",
		Degraded: "支持 Windows 本机网卡混杂抓包及端口/数据块规则过滤分析",
	}
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	var p Payload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		var rawStr string
		if uerr := json.Unmarshal([]byte(payload), &rawStr); uerr == nil {
			if err2 := json.Unmarshal([]byte(rawStr), &p); err2 != nil {
				return nil, fmt.Errorf("参数解析失败: %w", err)
			}
		} else {
			return nil, fmt.Errorf("参数解析失败: %w", err)
		}
	}

	switch p.Action {
	case ActionStatus:
		return t.getStatus(), nil

	case ActionListInterfaces:
		t.cachedInterfaces = nil
		return t.listInterfaces(), nil

	case ActionStart:
		return t.start(p)

	case ActionStop:
		return t.stop(), nil

	case ActionClear:
		t.clear()
		return t.getStatus(), nil

	case ActionSetFilter:
		t.setFilter(p.Filter)
		return t.getStatus(), nil

	case ActionInjectSample:
		t.injectSamplePackets(p.SampleCount)
		return t.getStatus(), nil

	case ActionPacketDetail:
		return t.packetDetail(p.Index)

	case ActionExportPackets:
		return t.exportPackets(), nil

	default:
		return nil, fmt.Errorf("不支持的操作: %q", p.Action)
	}
}

func (t *Tool) listInterfaces() []InterfaceInfo {
	if len(t.cachedInterfaces) > 0 {
		return t.cachedInterfaces
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	var results []InterfaceInfo
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		var ipv4List []string
		primaryIP := ""
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			v4 := ipNet.IP.To4()
			if v4 != nil {
				ipStr := v4.String()
				ipv4List = append(ipv4List, ipStr)
				if primaryIP == "" && !v4.IsLoopback() {
					primaryIP = ipStr
				}
			}
		}

		if len(ipv4List) == 0 {
			continue
		}
		if primaryIP == "" {
			primaryIP = ipv4List[0]
		}

		isUp := iface.Flags&net.FlagUp != 0
		isLoopback := iface.Flags&net.FlagLoopback != 0

		results = append(results, InterfaceInfo{
			Index:       iface.Index,
			Name:        iface.Name,
			Description: fmt.Sprintf("%s (%s)", iface.Name, primaryIP),
			MAC:         strings.ToUpper(iface.HardwareAddr.String()),
			IPv4:        primaryIP,
			IPv4List:    ipv4List,
			IsUp:        isUp,
			IsLoopback:  isLoopback,
			SupportsRaw: isUp && !isLoopback && primaryIP != "",
		})
	}

	t.cachedInterfaces = results
	return results
}

func (t *Tool) start(p Payload) (Status, error) {
	t.mu.Lock()
	if t.running {
		t.mu.Unlock()
		return t.getStatus(), nil
	}

	nicName := p.NicName
	targetIP := p.NicIP
	matchedMAC := ""

	ifaces := t.listInterfaces()
	if targetIP != "" {
		for _, info := range ifaces {
			matched := info.IPv4 == targetIP
			if !matched {
				for _, ip := range info.IPv4List {
					if ip == targetIP {
						matched = true
						break
					}
				}
			}
			if matched {
				if nicName == "" {
					nicName = info.Name
				}
				matchedMAC = info.MAC
				break
			}
		}
	} else {
		// 若未指定网卡，自动挑选首个有效且启用的网卡
		for _, info := range ifaces {
			if info.SupportsRaw && info.IPv4 != "" {
				nicName = info.Name
				targetIP = info.IPv4
				matchedMAC = info.MAC
				break
			}
		}
	}

	if targetIP == "" {
		t.errorMessage = "未找到可用于抓包的本机 IPv4 网卡地址"
		t.mu.Unlock()
		return t.getStatus(), nil
	}

	// 记录选定网卡与过滤参数
	t.selectedNic = nicName
	t.selectedIP = targetIP
	t.localMAC = matchedMAC
	if p.HasFilter || p.Filter.PortFilter.Enabled || p.Filter.DataBlockFilter.Enabled || len(p.Filter.PortFilter.Rules) > 0 {
		t.filter = p.Filter
	}
	t.errorMessage = ""
	t.startTime = time.Now()
	t.captureID++
	currentCaptureID := t.captureID

	// 启动底层 Raw Socket 抓包
	stopFn, err := StartRawSniffer(targetIP, func(raw []byte) {
		t.handleCapturedPacket(currentCaptureID, raw)
	})

	if err != nil {
		t.errorMessage = fmt.Sprintf("底层网卡抓包启动失败: %v (提示: Windows 原始套接字抓包需管理员权限)", err)
		t.mu.Unlock()
		return t.getStatus(), nil
	}

	t.running = true
	t.stopSniffer = stopFn
	t.mu.Unlock()

	return t.getStatus(), nil
}

func (t *Tool) stop() Status {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		t.captureID++
		t.running = false
		if t.stopSniffer != nil {
			t.stopSniffer()
			t.stopSniffer = nil
		}
	}

	return t.getStatusLocked()
}

// Close 在应用退出时停止网卡抓包并释放底层 Raw Socket。
func (t *Tool) Close() error {
	_ = t.stop()
	return nil
}

func (t *Tool) clear() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.packets = make([]PacketLog, 0, t.maxPackets)
	t.packetSeq = 0
	atomic.StoreInt64(&t.totalPackets, 0)
	atomic.StoreInt64(&t.totalBytes, 0)
	t.errorMessage = ""
}

func (t *Tool) setFilter(f FilterConfig) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.filter = f
}

func (t *Tool) handleCapturedPacket(captureID uint64, raw []byte) {
	now := time.Now()

	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running || t.captureID != captureID {
		return
	}
	t.appendPacketLocked(now, raw)
}

func (t *Tool) handleRawPacket(raw []byte) {
	now := time.Now()

	t.mu.Lock()
	defer t.mu.Unlock()
	t.appendPacketLocked(now, raw)
}

func (t *Tool) appendPacketLocked(now time.Time, raw []byte) {
	atomic.AddInt64(&t.totalPackets, 1)
	atomic.AddInt64(&t.totalBytes, int64(len(raw)))

	seq := t.packetSeq
	t.packetSeq++

	pkt, err := DecodeIPv4Packet(seq, now, raw, t.selectedIP, t.localMAC)
	if err != nil {
		return
	}

	// 过滤检查 (端口过滤 + 数据块匹配)
	if !MatchFilter(&t.filter, pkt, raw) {
		return
	}

	// 缓冲区满时按 20% 批量丢弃最旧报文（均摊 O(1)），
	// 避免逐包整体左移造成线速抓包下的 CPU 与内存带宽瓶颈。
	if len(t.packets) >= t.maxPackets {
		drop := t.maxPackets / 5
		if drop < 1 {
			drop = 1
		}
		t.packets = append(t.packets[:0], t.packets[drop:]...)
	}
	t.packets = append(t.packets, *pkt)
}

func (t *Tool) getStatus() Status {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.getStatusLocked()
}

func (t *Tool) getStatusLocked() Status {
	// 状态轮询仅返回列表摘要字段：Tree/HexDump/HexOnly/AsciiOnly/RawBytesB64/Payload*
	// 等大字段动辄使 2000 条报文 JSON 达到数十 MB，选中单包时再按需拉取完整详情。
	packetsCopy := make([]PacketLog, len(t.packets))
	for i := range t.packets {
		p := t.packets[i]
		p.Tree = nil
		p.HexDump = ""
		p.HexOnly = ""
		p.AsciiOnly = ""
		p.RawBytesB64 = ""
		p.PayloadText = ""
		p.PayloadHex = ""
		packetsCopy[i] = p
	}

	startStr := ""
	if !t.startTime.IsZero() {
		startStr = t.startTime.Format("2006-01-02 15:04:05")
	}

	return Status{
		Running:        t.running,
		IsAdmin:        CheckIsAdmin(),
		SelectedNic:    t.selectedNic,
		SelectedIP:     t.selectedIP,
		StartTime:      startStr,
		TotalPackets:   atomic.LoadInt64(&t.totalPackets),
		TotalBytes:     atomic.LoadInt64(&t.totalBytes),
		DisplayedCount: len(packetsCopy),
		Filter:         t.filter,
		Packets:        packetsCopy,
		Interfaces:     t.listInterfaces(),
		ErrorMessage:   t.errorMessage,
	}
}

// packetDetail 按序号返回单个数据包的完整解析详情（含协议树、HexDump 与原始字节）。
func (t *Tool) packetDetail(index int64) (*PacketLog, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	for i := range t.packets {
		if t.packets[i].Index == index {
			pkt := t.packets[i]
			return &pkt, nil
		}
	}
	return nil, fmt.Errorf("未找到序号为 %d 的数据包", index)
}

// exportPackets 导出全部已捕获数据包的完整详情（仅用户主动导出时调用）。
func (t *Tool) exportPackets() []PacketLog {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]PacketLog, len(t.packets))
	copy(out, t.packets)
	return out
}

// injectSamplePackets 用于在开发测试或无管理员权限时，注入仿真的真实网络数据报文
func (t *Tool) injectSamplePackets(count int) {
	if count <= 0 {
		count = 5
	}

	samples := generateMockPackets(t.selectedIP, t.localMAC)
	for i := 0; i < count; i++ {
		idx := i % len(samples)
		t.handleRawPacket(samples[idx])
	}
}

func generateMockPackets(localIP, localMAC string) [][]byte {
	if localIP == "" {
		localIP = "192.168.11.144"
	}

	// 1. HTTP GET 请求模拟
	httpReq := []byte("GET /index.html HTTP/1.1\r\nHost: example.com\r\nUser-Agent: IPTool/2.0\r\nAccept: */*\r\n\r\n")
	p1 := buildMockIPv4Packet("192.168.11.144", "93.184.216.34", 6, 54656, 80, 1000, 2000, 0x18, httpReq)

	// 2. HTTP 200 OK 响应模拟
	httpResp := []byte("HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 45\r\n\r\n<html><body><h1>Hello IPTool!</h1></body></html>")
	p2 := buildMockIPv4Packet("93.184.216.34", "192.168.11.144", 6, 80, 54656, 2000, 1000+uint32(len(httpReq)), 0x18, httpResp)

	// 3. DNS 查询 UDP 报文模拟 (8.8.8.8:53)
	dnsQuery := []byte{0x12, 0x34, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0x03, 'c', 'o', 'm', 0x00, 0x00, 0x01, 0x00, 0x01}
	p3 := buildMockIPv4UDP("192.168.11.144", "8.8.8.8", 53210, 53, dnsQuery)

	// 4. Modbus TCP 报文模拟 (502 端口)
	modbusData := []byte{0x00, 0x01, 0x00, 0x00, 0x00, 0x06, 0x01, 0x03, 0x00, 0x00, 0x00, 0x0A}
	p4 := buildMockIPv4Packet("192.168.11.144", "192.168.1.100", 6, 49201, 502, 3001, 4001, 0x18, modbusData)

	// 5. ICMP Ping 模拟
	p5 := buildMockIPv4ICMP("192.168.11.144", "1.1.1.1", 8, 0, []byte("abcdefghijklmnopqrstuvwabcdefghi"))

	return [][]byte{p1, p2, p3, p4, p5}
}

func buildMockIPv4Packet(srcIP, dstIP string, proto byte, srcPort, dstPort int, seq, ack uint32, flags byte, payload []byte) []byte {
	totalLen := 20 + 20 + len(payload)
	b := make([]byte, totalLen)
	// IPv4 header (20 bytes)
	b[0] = 0x45 // Version 4, IHL 5
	b[1] = 0x00 // TOS
	binary.BigEndian.PutUint16(b[2:4], uint16(totalLen))
	binary.BigEndian.PutUint16(b[4:6], 0x83FE) // ID
	binary.BigEndian.PutUint16(b[6:8], 0x4000) // DF
	b[8] = 64                                  // TTL
	b[9] = proto                               // 6 = TCP
	binary.BigEndian.PutUint16(b[10:12], 0)    // Checksum
	copy(b[12:16], net.ParseIP(srcIP).To4())
	copy(b[16:20], net.ParseIP(dstIP).To4())

	// TCP header (20 bytes)
	tcp := b[20:]
	binary.BigEndian.PutUint16(tcp[0:2], uint16(srcPort))
	binary.BigEndian.PutUint16(tcp[2:4], uint16(dstPort))
	binary.BigEndian.PutUint32(tcp[4:8], seq)
	binary.BigEndian.PutUint32(tcp[8:12], ack)
	tcp[12] = 0x50 // Data offset 5 (20 bytes)
	tcp[13] = flags
	binary.BigEndian.PutUint16(tcp[14:16], 64240)  // Window
	binary.BigEndian.PutUint16(tcp[16:18], 0xBEEF) // Checksum
	binary.BigEndian.PutUint16(tcp[18:20], 0)      // Urgent

	copy(b[40:], payload)
	return b
}

func buildMockIPv4UDP(srcIP, dstIP string, srcPort, dstPort int, payload []byte) []byte {
	totalLen := 20 + 8 + len(payload)
	b := make([]byte, totalLen)
	b[0] = 0x45
	binary.BigEndian.PutUint16(b[2:4], uint16(totalLen))
	binary.BigEndian.PutUint16(b[4:6], 0x1234)
	b[8] = 64
	b[9] = 17 // UDP
	copy(b[12:16], net.ParseIP(srcIP).To4())
	copy(b[16:20], net.ParseIP(dstIP).To4())

	udp := b[20:]
	binary.BigEndian.PutUint16(udp[0:2], uint16(srcPort))
	binary.BigEndian.PutUint16(udp[2:4], uint16(dstPort))
	binary.BigEndian.PutUint16(udp[4:6], uint16(8+len(payload)))
	binary.BigEndian.PutUint16(udp[6:8], 0)

	copy(b[28:], payload)
	return b
}

func buildMockIPv4ICMP(srcIP, dstIP string, icmpType, code byte, payload []byte) []byte {
	totalLen := 20 + 4 + len(payload)
	b := make([]byte, totalLen)
	b[0] = 0x45
	binary.BigEndian.PutUint16(b[2:4], uint16(totalLen))
	b[8] = 128
	b[9] = 1 // ICMP
	copy(b[12:16], net.ParseIP(srcIP).To4())
	copy(b[16:20], net.ParseIP(dstIP).To4())

	b[20] = icmpType
	b[21] = code
	binary.BigEndian.PutUint16(b[22:24], 0x4B32)

	copy(b[24:], payload)
	return b
}
