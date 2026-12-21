// Package sshclient: 进程列表与 top 输出解析
package sshclient

import (
	"bufio"
	"math"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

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
