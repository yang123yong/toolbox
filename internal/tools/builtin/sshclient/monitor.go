// Package sshclient: Linux 服务器实时性能监控与系统指标采集
package sshclient

import (
	"bufio"
	"fmt"
	"math"
	"net"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// netDevSample 单个网卡瞬时累积收发流量快照
type netDevSample struct {
	rxBytes uint64
	txBytes uint64
}

// SysLoadAvg 系统 1/5/15 分钟负载均衡
type SysLoadAvg struct {
	Load1  string `json:"load1"`
	Load5  string `json:"load5"`
	Load15 string `json:"load15"`
}

// SysCPU CPU 实时综合使用率
type SysCPU struct {
	Percent float64 `json:"percent"`
}

// SysMemory 物理内存使用状态
type SysMemory struct {
	TotalBytes     uint64  `json:"totalBytes"`
	UsedBytes      uint64  `json:"usedBytes"`
	AvailableBytes uint64  `json:"availableBytes"`
	Percent        float64 `json:"percent"`
	TotalFormatted string  `json:"totalFormatted"`
	UsedFormatted  string  `json:"usedFormatted"`
}

// SysSwap 虚拟交换分区使用状态
type SysSwap struct {
	TotalBytes     uint64  `json:"totalBytes"`
	UsedBytes      uint64  `json:"usedBytes"`
	Percent        float64 `json:"percent"`
	TotalFormatted string  `json:"totalFormatted"`
	UsedFormatted  string  `json:"usedFormatted"`
}

// SysProcess 单个进程摘要条目
type SysProcess struct {
	PID        int     `json:"pid"`
	RSS        string  `json:"rss"`
	RSSBytes   uint64  `json:"rssBytes"`
	MemPercent float64 `json:"memPercent"`
	CPUPercent float64 `json:"cpuPercent"`
	Command    string  `json:"command"`
}

// SysNetwork 单个网卡设备收发速率与累计指标
type SysNetwork struct {
	Name            string `json:"name"`
	RxBytes         uint64 `json:"rxBytes"`
	TxBytes         uint64 `json:"txBytes"`
	RxRate          uint64 `json:"rxRate"`
	TxRate          uint64 `json:"txRate"`
	RxRateFormatted string `json:"rxRateFormatted"`
	TxRateFormatted string `json:"txRateFormatted"`
}

// SysInfo 系统基本硬件与发行版信息
type SysInfo struct {
	OSName   string `json:"osName"`
	Kernel   string `json:"kernel"`
	Arch     string `json:"arch"`
	CPUModel string `json:"cpuModel"`
	CPUCores int    `json:"cpuCores"`
	Hostname string `json:"hostname"`
}

// SysMonitorData 综合系统监控数据载荷
type SysMonitorData struct {
	IP           string       `json:"ip"`
	Port         int          `json:"port"`
	IsLocal      bool         `json:"isLocal"`
	LatencyMs    int64        `json:"latencyMs"`
	LatencyLabel string       `json:"latencyLabel"`
	UptimeText   string       `json:"uptimeText"`
	LoadAvg      SysLoadAvg   `json:"loadAvg"`
	CPU          SysCPU       `json:"cpu"`
	Memory       SysMemory    `json:"memory"`
	Swap         SysSwap      `json:"swap"`
	ProcessesCPU []SysProcess `json:"processesCpu"`
	ProcessesMem []SysProcess `json:"processesMem"`
	Networks     []SysNetwork `json:"networks"`
	SysInfo      SysInfo      `json:"sysInfo"`
	Timestamp    int64        `json:"timestamp"`
}

// getSysMonitor 通过 SSH 新建独立执行会话非阻塞采集 Linux 核心指标
func (t *Tool) getSysMonitor(sessionID string) (*SysMonitorData, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isClosed {
		return nil, fmt.Errorf("会话不存在或已断开")
	}

	// 1. 防重入保护：若同一会话已有探测任务正在执行，立刻跳过以避免通道堆叠耗尽 MaxSessions 导致卡死
	if !sess.monitorMu.TryLock() {
		return nil, fmt.Errorf("上一次监控指标采集仍在进行中，已自动跳过以保障终端流畅")
	}
	defer sess.monitorMu.Unlock()

	sess.mu.Lock()
	client := sess.Client
	isClosed := sess.isClosed
	sess.mu.Unlock()

	if isClosed || client == nil {
		return nil, fmt.Errorf("SSH 客户端未连接")
	}

	start := time.Now()

	execSession, err := client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("创建监控通道失败: %w", err)
	}

	// 2. 超高速高精瞬时采集脚本：零 sleep、零 top 开销，20ms 内极速返回 /proc 全量统计
	// 关键：强制设置 LC_ALL=C，彻底杜绝多语言环境（如 进程号/任务）导致字段错位
	script := `echo "===UPTIME==="; cat /proc/uptime 2>/dev/null; ` +
		`echo "===LOAD==="; cat /proc/loadavg 2>/dev/null; ` +
		`echo "===MEM==="; grep -E '^(MemTotal|MemFree|MemAvailable|Buffers|Cached|SwapTotal|SwapFree):' /proc/meminfo 2>/dev/null; ` +
		`echo "===NET==="; cat /proc/net/dev 2>/dev/null; ` +
		`echo "===STAT==="; grep '^cpu ' /proc/stat 2>/dev/null; ` +
		`echo "===PROCS==="; cat /proc/[0-9]*/stat 2>/dev/null; ` +
		`echo "===PS_CPU==="; LC_ALL=C ps -eo pid,rss,pmem,pcpu,comm --sort=-pcpu 2>/dev/null | head -n 35; ` +
		`echo "===PS_MEM==="; LC_ALL=C ps -eo pid,rss,pmem,pcpu,comm --sort=-rss 2>/dev/null | head -n 35; ` +
		`echo "===SYSINFO==="; uname -s -r -m 2>/dev/null; grep -m 1 'model name' /proc/cpuinfo 2>/dev/null | cut -d: -f2; grep -c '^processor' /proc/cpuinfo 2>/dev/null; grep -E '^PRETTY_NAME=' /etc/os-release 2>/dev/null; hostname 2>/dev/null`

	type execResult struct {
		output []byte
		err    error
	}
	ch := make(chan execResult, 1)

	go func() {
		out, err := execSession.CombinedOutput(script)
		ch <- execResult{output: out, err: err}
	}()

	var outputBytes []byte
	select {
	case res := <-ch:
		_ = execSession.Close()
		if res.err != nil && len(res.output) == 0 {
			return nil, fmt.Errorf("执行系统状态监测指令失败: %w", res.err)
		}
		outputBytes = res.output
	case <-time.After(2500 * time.Millisecond):
		// 3. 严格 2.5 秒超时熔断：超时即刻释放 execSession 通道，坚决杜绝因远端慢查询累死 SSH 链接
		_ = execSession.Signal(ssh.SIGKILL)
		_ = execSession.Close()
		return nil, fmt.Errorf("系统指标采集超时 (2.5s)，已主动释放通道")
	}

	latency := time.Since(start).Milliseconds()
	return parseMonitorOutput(string(outputBytes), sess, latency)
}

// parseMonitorOutput 解析复合脚本输出并填充结构体
func parseMonitorOutput(raw string, sess *SSHSession, latency int64) (*SysMonitorData, error) {
	sections := splitSections(raw)

	// 1. 判断是否为本机
	isLocal := isLocalHost(sess.Host)
	latencyLabel := fmt.Sprintf("%dms", latency)
	if isLocal {
		latencyLabel = "本机"
		latency = 0
	}

	// 2. 解析 Uptime
	uptimeText := parseUptime(sections["UPTIME"])

	// 3. 解析 LoadAvg
	loadAvg := parseLoadAvg(sections["LOAD"])

	// 4. 解析 Memory & Swap
	mem, swap := parseMemInfo(sections["MEM"])

	// 5. 解析系统基本信息
	sysInfo := parseSysInfo(sections["SYSINFO"])
	cpuCores := sysInfo.CPUCores
	if cpuCores <= 0 {
		cpuCores = 1
	}

	// 6. 解析 CPU 与进程实时动态增量（基于连续两次轮询之间的真实动态 Delta）
	var cpu SysCPU
	var psCPU []SysProcess
	var psMem []SysProcess

	currTotal, currIdle := getCPUTicks(sections["STAT"])
	rawProcs := parseProcStatLines(sections["PROCS"])

	sess.mu.Lock()
	prevTotal := sess.prevCPUTotal
	prevIdle := sess.prevCPUIdle
	prevProcTicks := sess.prevProcTicks
	sess.prevCPUTotal = currTotal
	sess.prevCPUIdle = currIdle

	currTicksMap := make(map[int]uint64, len(rawProcs))
	for _, p := range rawProcs {
		currTicksMap[p.pid] = p.ticks
	}
	sess.prevProcTicks = currTicksMap
	sess.mu.Unlock()

	var dTotal uint64
	if currTotal > prevTotal && prevTotal > 0 {
		dTotal = currTotal - prevTotal
		dIdle := currIdle - prevIdle
		if dTotal > 0 && dIdle <= dTotal {
			pct := (1.0 - float64(dIdle)/float64(dTotal)) * 100.0
			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}
			cpu = SysCPU{Percent: math.Round(pct*10) / 10}
		}
	} else if sections["STAT1"] != "" && sections["STAT2"] != "" {
		cpu = parseCPUStat(sections["STAT1"], sections["STAT2"])
	}

	if len(rawProcs) > 0 {
		var procItems []SysProcess
		for _, p := range rawProcs {
			var cpuPct float64
			if dTotal > 0 && prevProcTicks != nil {
				if prevTick, ok := prevProcTicks[p.pid]; ok && p.ticks >= prevTick {
					dProc := p.ticks - prevTick
					// 遵循 Linux top / FinalShell 标准多核归一化 (1满核=100%)
					cpuPct = (float64(dProc) * float64(cpuCores) / float64(dTotal)) * 100.0
					if cpuPct < 0 {
						cpuPct = 0
					}
					if cpuPct > float64(cpuCores)*100.0 {
						cpuPct = float64(cpuCores) * 100.0
					}
					cpuPct = math.Round(cpuPct*10) / 10
				}
			}

			var memPct float64
			if mem.TotalBytes > 0 {
				memPct = math.Round((float64(p.rssBytes)/float64(mem.TotalBytes))*1000) / 10
			}

			procItems = append(procItems, SysProcess{
				PID:        p.pid,
				RSS:        formatBytes(p.rssBytes),
				RSSBytes:   p.rssBytes,
				MemPercent: memPct,
				CPUPercent: cpuPct,
				Command:    p.comm,
			})
		}

		// 按 CPU 增量降序（当 CPU 均为 0 时按 PID 升序排列，完全对齐系统原生 top 与 FinalShell）
		psCPU = make([]SysProcess, len(procItems))
		copy(psCPU, procItems)
		sort.SliceStable(psCPU, func(i, j int) bool {
			if psCPU[i].CPUPercent != psCPU[j].CPUPercent {
				return psCPU[i].CPUPercent > psCPU[j].CPUPercent
			}
			return psCPU[i].PID < psCPU[j].PID
		})
		if len(psCPU) > 12 {
			psCPU = psCPU[:12]
		}

		// 按物理常驻内存降序
		psMem = make([]SysProcess, len(procItems))
		copy(psMem, procItems)
		sort.SliceStable(psMem, func(i, j int) bool {
			if psMem[i].RSSBytes != psMem[j].RSSBytes {
				return psMem[i].RSSBytes > psMem[j].RSSBytes
			}
			return psMem[i].PID < psMem[j].PID
		})
		if len(psMem) > 12 {
			psMem = psMem[:12]
		}
	}

	// 优雅降级兼容（无 /proc/[pid]/stat 环境）
	if len(psCPU) == 0 && len(psMem) == 0 {
		psCPU = parseProcesses(sections["PS_CPU"])
		psMem = parseProcesses(sections["PS_MEM"])
		if len(psCPU) == 0 && len(psMem) == 0 && sections["TOP"] != "" {
			c, cpuList, memList, okTop := parseTopOutput(sections["TOP"])
			if okTop {
				if cpu.Percent == 0 {
					cpu = c
				}
				psCPU = cpuList
				psMem = memList
			}
		}
		if len(psCPU) > 12 {
			psCPU = psCPU[:12]
		}
		if len(psMem) > 12 {
			psMem = psMem[:12]
		}
	}

	// 6. 解析网卡流量
	currTime := time.Now()
	var dt float64
	if !sess.prevNetTime.IsZero() {
		dt = currTime.Sub(sess.prevNetTime).Seconds()
	}
	networks, newSamples := parseNetDev(sections["NET"], sess.prevNetBytes, dt)

	sess.mu.Lock()
	sess.prevNetBytes = newSamples
	sess.prevNetTime = currTime
	sess.mu.Unlock()

	// 8. 组装监控返回结构
	data := &SysMonitorData{
		IP:           sess.Host,
		Port:         sess.Port,
		IsLocal:      isLocal,
		LatencyMs:    latency,
		LatencyLabel: latencyLabel,
		UptimeText:   uptimeText,
		LoadAvg:      loadAvg,
		CPU:          cpu,
		Memory:       mem,
		Swap:         swap,
		ProcessesCPU: psCPU,
		ProcessesMem: psMem,
		Networks:     networks,
		SysInfo:      sysInfo,
		Timestamp:    currTime.UnixMilli(),
	}

	return data, nil
}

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

// parseCPUStat 根据两次采样计算实时 CPU 综合占用率
func parseCPUStat(stat1, stat2 string) SysCPU {
	total1, idle1 := getCPUTicks(stat1)
	total2, idle2 := getCPUTicks(stat2)

	if total2 > total1 && total2-total1 >= idle2-idle1 {
		deltaTotal := total2 - total1
		deltaIdle := idle2 - idle1
		pct := 100.0 * (1.0 - float64(deltaIdle)/float64(deltaTotal))
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		return SysCPU{Percent: math.Round(pct*10) / 10}
	}

	return SysCPU{Percent: 0}
}

// getCPUTicks 提取 /proc/stat 首行总 Tick 与空闲 Tick
func getCPUTicks(line string) (uint64, uint64) {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0
	}
	var total uint64
	var idle uint64
	for i := 1; i < len(fields); i++ {
		val, _ := strconv.ParseUint(fields[i], 10, 64)
		total += val
		if i == 4 || i == 5 { // 4: idle, 5: iowait
			idle += val
		}
	}
	return total, idle
}

// parseNetDev 解析各网卡吞吐速率与累计流量
func parseNetDev(content string, prevSamples map[string]netDevSample, dt float64) ([]SysNetwork, map[string]netDevSample) {
	currentSamples := make(map[string]netDevSample)
	var networks []SysNetwork

	var allRxBytes, allTxBytes uint64
	var allRxRate, allTxRate uint64

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		if name == "" {
			continue
		}

		fields := strings.Fields(parts[1])
		if len(fields) < 9 {
			continue
		}

		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)

		currentSamples[name] = netDevSample{rxBytes: rx, txBytes: tx}

		var rxRate, txRate uint64
		if dt > 0.3 && prevSamples != nil {
			if prev, ok := prevSamples[name]; ok {
				if rx >= prev.rxBytes {
					rxRate = uint64(float64(rx-prev.rxBytes) / dt)
				}
				if tx >= prev.txBytes {
					txRate = uint64(float64(tx-prev.txBytes) / dt)
				}
			}
		}

		// 累加非 loopback 网卡为 all 综合指标 (若全为 lo 则累加 lo)
		if name != "lo" {
			allRxBytes += rx
			allTxBytes += tx
			allRxRate += rxRate
			allTxRate += txRate
		}

		networks = append(networks, SysNetwork{
			Name:            name,
			RxBytes:         rx,
			TxBytes:         tx,
			RxRate:          rxRate,
			TxRate:          txRate,
			RxRateFormatted: formatRate(rxRate),
			TxRateFormatted: formatRate(txRate),
		})
	}

	// 如果没有物理网卡只有 lo，则 all 取 lo
	if allRxBytes == 0 && allTxBytes == 0 && len(networks) > 0 {
		for _, nw := range networks {
			if nw.Name == "lo" {
				allRxBytes = nw.RxBytes
				allTxBytes = nw.TxBytes
				allRxRate = nw.RxRate
				allTxRate = nw.TxRate
				break
			}
		}
	}

	// 将 all 聚合指标插入首位
	allItem := SysNetwork{
		Name:            "all",
		RxBytes:         allRxBytes,
		TxBytes:         allTxBytes,
		RxRate:          allRxRate,
		TxRate:          allTxRate,
		RxRateFormatted: formatRate(allRxRate),
		TxRateFormatted: formatRate(allTxRate),
	}
	networks = append([]SysNetwork{allItem}, networks...)

	return networks, currentSamples
}

// rawProcStat 单个进程瞬时 CPU 累计 Tick 与常驻物理内存
type rawProcStat struct {
	pid      int
	comm     string
	ticks    uint64
	rssBytes uint64
}

// parseProcStatLines 解析 /proc/[0-9]*/stat 多行内容
func parseProcStatLines(content string) []rawProcStat {
	var list []rawProcStat
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		idxSpace := strings.Index(line, " ")
		if idxSpace < 0 {
			continue
		}
		pid, err := strconv.Atoi(line[:idxSpace])
		if err != nil {
			continue
		}
		idxOpen := strings.Index(line, "(")
		idxClose := strings.LastIndex(line, ")")
		if idxOpen < 0 || idxClose <= idxOpen {
			continue
		}
		comm := line[idxOpen+1 : idxClose]
		// 过滤探针本身与极高频探测子进程
		if comm == "cat" || comm == "ps" || comm == "top" || comm == "grep" {
			continue
		}

		after := strings.TrimSpace(line[idxClose+1:])
		fields := strings.Fields(after)
		// fields[0] is state (Field 3 of stat)
		// utime is Field 14 -> index 11
		// stime is Field 15 -> index 12
		// rss is Field 24 -> index 21
		if len(fields) <= 21 {
			continue
		}
		utime, _ := strconv.ParseUint(fields[11], 10, 64)
		stime, _ := strconv.ParseUint(fields[12], 10, 64)
		rssPages, _ := strconv.ParseUint(fields[21], 10, 64)
		rssBytes := rssPages * 4096

		// 过滤内核线程 (RSS 物理常驻内存为 0)
		if rssBytes == 0 {
			continue
		}

		list = append(list, rawProcStat{
			pid:      pid,
			comm:     comm,
			ticks:    utime + stime,
			rssBytes: rssBytes,
		})
	}
	return list
}

// parseProcesses 解析高负载 Top 进程列表
func parseProcesses(content string) []SysProcess {
	var list []SysProcess
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "PID") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		pid, _ := strconv.Atoi(fields[0])
		rssKB, _ := strconv.ParseUint(fields[1], 10, 64)
		memP, _ := strconv.ParseFloat(fields[2], 64)
		cpuP, _ := strconv.ParseFloat(fields[3], 64)
		cmd := strings.Join(fields[4:], " ")
		// 截取纯命令名称，去掉冗长路径并优先提取首个可执行文件名 (如 "node /home/appl" -> "node")
		cmdWords := strings.Fields(cmd)
		var exe string
		if len(cmdWords) > 0 {
			exe = cmdWords[0]
		} else {
			exe = cmd
		}
		cmdName := filepath.Base(exe)
		if cmdName == "." || cmdName == "/" || cmdName == "" {
			cmdName = exe
		}

		// 1. 过滤探针自身命令，杜绝自监控干扰 (如 ps, top, grep, bash, awk)
		if cmdName == "ps" || cmdName == "top" || cmdName == "grep" || cmdName == "awk" {
			continue
		}

		// 2. 过滤 Linux 内核守护线程 (kthreadd, rcu_gp, netns 等)，其物理常驻内存 RSS 永远为 0
		if rssKB == 0 {
			continue
		}

		list = append(list, SysProcess{
			PID:        pid,
			RSS:        formatBytes(rssKB * 1024),
			RSSBytes:   rssKB * 1024,
			MemPercent: memP,
			CPUPercent: cpuP,
			Command:    cmdName,
		})
	}
	return list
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

// parseTopOutput 解析 top 批量输出 (提取第 2 轮采样的真实系统 CPU% 与进程列表)
func parseTopOutput(content string) (SysCPU, []SysProcess, []SysProcess, bool) {
	// 找到最后一轮 top 采样的起始位置（第 2 轮采样反映精准瞬时增量，消除进程启动至今的平均值偏差）
	lastTopIdx := strings.LastIndex(content, "top - ")
	if lastTopIdx < 0 {
		return SysCPU{}, nil, nil, false
	}
	secondIter := content[lastTopIdx:]
	lines := strings.Split(secondIter, "\n")
	var cpu SysCPU
	hasCPU := false
	var inProcessTable bool
	var processes []SysProcess

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// 1. 解析 CPU 使用率行：%Cpu(s):  2.4 us,  2.2 sy,  0.0 ni, 94.5 id,  0.3 wa...
		if strings.HasPrefix(trimmed, "%Cpu") {
			parts := strings.Split(trimmed, ",")
			for _, p := range parts {
				fields := strings.Fields(p)
				for i := 0; i < len(fields)-1; i++ {
					if fields[i+1] == "id" {
						if idle, err := strconv.ParseFloat(fields[i], 64); err == nil {
							pct := 100.0 - idle
							if pct < 0 {
								pct = 0
							}
							if pct > 100 {
								pct = 100
							}
							cpu = SysCPU{Percent: math.Round(pct*10) / 10}
							hasCPU = true
						}
						break
					}
				}
			}
			continue
		}

		// 2. 判定进入进程表格（全面兼容英文 PID 与中文 进程号/命令 各种语言环境）
		if (strings.Contains(trimmed, "PID") || strings.Contains(trimmed, "进程号")) &&
			(strings.Contains(trimmed, "COMMAND") || strings.Contains(trimmed, "命令") || strings.Contains(trimmed, "%CPU") || strings.Contains(trimmed, "USER")) {
			inProcessTable = true
			continue
		}

		// 3. 解析进程行（无论是否匹配到表头，只要该行首字段为纯数字 PID 且字段数充足，即作为进程行提取）
		fields := strings.Fields(trimmed)
		if len(fields) >= 11 {
			pid, err := strconv.Atoi(fields[0])
			if err == nil && (inProcessTable || len(processes) > 0 || hasCPU) {
				inProcessTable = true
				resBytes := parseTopResBytes(fields[5])
				cpuP, _ := strconv.ParseFloat(fields[8], 64)
				memP, _ := strconv.ParseFloat(fields[9], 64)
				var cmd string
				if len(fields) >= 12 {
					cmd = strings.Join(fields[11:], " ")
				} else {
					cmd = fields[10]
				}
				cmdWords := strings.Fields(cmd)
				var exe string
				if len(cmdWords) > 0 {
					exe = cmdWords[0]
				} else {
					exe = cmd
				}
				cmdName := filepath.Base(exe)
				if cmdName == "." || cmdName == "/" || cmdName == "" {
					cmdName = exe
				}

				// 1. 过滤探针自身命令 (如 top, ps)
				if cmdName == "top" || cmdName == "ps" || cmdName == "grep" || cmdName == "awk" {
					continue
				}

				// 2. 过滤内核守护线程 (物理内存 resBytes 为 0)
				if resBytes == 0 {
					continue
				}

				processes = append(processes, SysProcess{
					PID:        pid,
					RSS:        formatBytes(resBytes),
					RSSBytes:   resBytes,
					MemPercent: memP,
					CPUPercent: cpuP,
					Command:    cmdName,
				})
				continue
			}
		}
	}

	if len(processes) == 0 {
		return cpu, nil, nil, false
	}

	// 按 CPU 占用降序（CPU 相同时按物理内存降序打破平局，杜绝低内存守护进程霸榜）
	psCPU := make([]SysProcess, len(processes))
	copy(psCPU, processes)
	sort.SliceStable(psCPU, func(i, j int) bool {
		if psCPU[i].CPUPercent != psCPU[j].CPUPercent {
			return psCPU[i].CPUPercent > psCPU[j].CPUPercent
		}
		return psCPU[i].RSSBytes > psCPU[j].RSSBytes
	})
	if len(psCPU) > 12 {
		psCPU = psCPU[:12]
	}

	// 按物理内存占用降序（内存相同时按 CPU 占用降序打破平局）
	psMem := make([]SysProcess, len(processes))
	copy(psMem, processes)
	sort.SliceStable(psMem, func(i, j int) bool {
		if psMem[i].RSSBytes != psMem[j].RSSBytes {
			return psMem[i].RSSBytes > psMem[j].RSSBytes
		}
		return psMem[i].CPUPercent > psMem[j].CPUPercent
	})
	if len(psMem) > 12 {
		psMem = psMem[:12]
	}

	return cpu, psCPU, psMem, true
}

// parseTopResBytes 解析 top RES 列单位 (K, M, G, T 或默认 KiB)
func parseTopResBytes(raw string) uint64 {
	s := strings.TrimSpace(strings.ToLower(raw))
	if s == "" {
		return 0
	}
	switch {
	case strings.HasSuffix(s, "t"):
		f, _ := strconv.ParseFloat(strings.TrimSuffix(s, "t"), 64)
		return uint64(f * 1024 * 1024 * 1024 * 1024)
	case strings.HasSuffix(s, "g"):
		f, _ := strconv.ParseFloat(strings.TrimSuffix(s, "g"), 64)
		return uint64(f * 1024 * 1024 * 1024)
	case strings.HasSuffix(s, "m"):
		f, _ := strconv.ParseFloat(strings.TrimSuffix(s, "m"), 64)
		return uint64(f * 1024 * 1024)
	case strings.HasSuffix(s, "k"):
		f, _ := strconv.ParseFloat(strings.TrimSuffix(s, "k"), 64)
		return uint64(f * 1024)
	default:
		// top 默认以 KiB 为纯数字输出
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return uint64(f * 1024)
		}
		return 0
	}
}
