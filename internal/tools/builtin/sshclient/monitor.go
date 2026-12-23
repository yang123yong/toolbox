// Package sshclient: Linux 服务器实时性能监控与系统指标采集
package sshclient

import (
	"fmt"
	"math"
	"sort"
	"time"

	"golang.org/x/crypto/ssh"
)

// getSysMonitor 通过 SSH 新建独立执行会话非阻塞采集 Linux 核心指标
func (t *Tool) getSysMonitor(sessionID string) (*SysMonitorData, error) {
	t.mu.RLock()
	sess, ok := t.sessions[sessionID]
	t.mu.RUnlock()

	if !ok || sess == nil || sess.isSessionClosed() {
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
