// netstat.go: 网络连接与端口占用底层解析（优先使用 Win32 原生 API，带 netstat 降级与 PID 缓存）
package portinspector

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// listPorts 获取网络连接与端口占用，优先采用 Win32 API 毫秒级直取
func listPorts(payload Payload) (*ListResult, error) {
	procMap := getProcessMap()

	var items []PortItem
	var nativeSuccess bool

	// 1. Windows 优先使用原生 IP 助手 API（iphlpapi.dll）：耗时 < 5ms，解决 Windows Server 上 netstat/tasklist 阻塞与权限问题
	if runtime.GOOS == "windows" {
		nativeItems, err := getConnectionsNativeDirect()
		if err == nil && len(nativeItems) > 0 {
			items = nativeItems
			nativeSuccess = true
		}
	}

	// 2. 降级方案（非 Windows 或 Win32 API 异常时）：调用系统 netstat 命令（带 5 秒超时保护与完整路径回退）
	if !nativeSuccess {
		fallbackItems, err := getConnectionsFromNetstat(procMap)
		if err != nil && len(items) == 0 {
			return nil, fmt.Errorf("获取网络连接信息失败: %w", err)
		}
		items = fallbackItems
	}

	// 3. 关联进程名称与可执行文件路径（使用 pathCache 消除 N+1 系统调用瓶颈）
	pathCache := make(map[int]string)
	for i := range items {
		pid := items[i].PID
		if items[i].ProcessName == "" || items[i].ProcessName == "-" {
			if name, ok := procMap[pid]; ok && name != "" {
				items[i].ProcessName = name
			}
		}

		// 填充 ProcessPath（仅对每个独立 PID 调用一次系统 API，避免数万次遍历卡死）
		if items[i].ProcessPath == "" && pid > 4 {
			if cachedPath, ok := pathCache[pid]; ok {
				items[i].ProcessPath = cachedPath
			} else {
				p := getProcessExePath(pid)
				pathCache[pid] = p
				items[i].ProcessPath = p
			}
		}

		// 如果仍缺少进程名，根据路径或特殊 PID 推断
		if items[i].ProcessName == "" || items[i].ProcessName == "-" {
			if pid == 0 {
				items[i].ProcessName = "System Idle Process"
			} else if items[i].ProcessPath != "" {
				items[i].ProcessName = filepath.Base(items[i].ProcessPath)
			} else {
				items[i].ProcessName = "-"
			}
		}
	}

	// 4. 多维度过滤
	protoFilter := strings.ToUpper(strings.TrimSpace(payload.Protocol))
	stateFilter := strings.ToUpper(strings.TrimSpace(payload.State))
	keyword := strings.ToLower(strings.TrimSpace(payload.Keyword))

	var filtered []PortItem
	var countListening, countEstablished int

	for _, item := range items {
		if item.State == "LISTENING" {
			countListening++
		} else if item.State == "ESTABLISHED" {
			countEstablished++
		}

		// 协议过滤
		if protoFilter != "" && protoFilter != "ALL" {
			if item.Protocol != protoFilter {
				continue
			}
		}

		// 状态过滤
		if stateFilter != "" && stateFilter != "ALL" {
			if item.State != stateFilter {
				continue
			}
		}

		// 关键字过滤（端口、进程名、本地地址、外部地址、PID）
		if keyword != "" {
			cleanKw := strings.TrimPrefix(keyword, ":")
			portMatch := strconv.Itoa(item.LocalPort) == cleanKw || strings.Contains(strconv.Itoa(item.LocalPort), cleanKw)
			nameMatch := strings.Contains(strings.ToLower(item.ProcessName), keyword)
			ipMatch := strings.Contains(strings.ToLower(item.LocalAddr), keyword)
			foreignMatch := strings.Contains(strings.ToLower(item.ForeignAddr), keyword)
			pidMatch := strconv.Itoa(item.PID) == cleanKw || strings.Contains(strconv.Itoa(item.PID), cleanKw)
			if !portMatch && !nameMatch && !ipMatch && !foreignMatch && !pidMatch {
				continue
			}
		}

		filtered = append(filtered, item)
	}

	// 5. 排序：默认优先 LISTENING 监听端口，同类型按端口升序排列
	sort.Slice(filtered, func(i, j int) bool {
		isListenI := filtered[i].State == "LISTENING"
		isListenJ := filtered[j].State == "LISTENING"
		if isListenI != isListenJ {
			return isListenI
		}
		if filtered[i].LocalPort == filtered[j].LocalPort {
			return filtered[i].Protocol < filtered[j].Protocol
		}
		return filtered[i].LocalPort < filtered[j].LocalPort
	})

	return &ListResult{
		Total:       len(filtered),
		Listening:   countListening,
		Established: countEstablished,
		Items:       filtered,
	}, nil
}

// getConnectionsFromNetstat 调用 netstat 命令行进行降级解析
func getConnectionsFromNetstat(procMap map[int]string) ([]PortItem, error) {
	cmdPath := "netstat"
	var args []string

	if runtime.GOOS == "windows" {
		if lp, err := exec.LookPath("netstat"); err == nil {
			cmdPath = lp
		} else if sysRoot := os.Getenv("SystemRoot"); sysRoot != "" {
			cmdPath = filepath.Join(sysRoot, "System32", "netstat.exe")
		}
		args = []string{"-ano"}
	} else {
		args = []string{"-tulnp"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdPath, args...)
	setHideWindow(cmd)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseNetstatOutput(string(out), procMap), nil
}

// parseNetstatOutput 解析 netstat -ano 输出，兼容 Windows Server 扩展列与各类系统语言
func parseNetstatOutput(raw string, procMap map[int]string) []PortItem {
	lines := strings.Split(raw, "\n")
	var items []PortItem
	seen := make(map[string]bool)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		proto := strings.ToUpper(fields[0])
		if proto != "TCP" && proto != "UDP" {
			continue
		}

		var localAddr, foreignAddr, state string
		var pid int

		// Windows 上 PID 始终位于最后一个数字字段
		lastField := fields[len(fields)-1]
		pid, _ = strconv.Atoi(lastField)

		if proto == "TCP" {
			if len(fields) < 5 {
				continue
			}
			localAddr = fields[1]
			foreignAddr = fields[2]
			state = strings.ToUpper(fields[3])
		} else { // UDP 没有状态列
			localAddr = fields[1]
			foreignAddr = fields[2]
			state = "-"
		}

		localPort := extractPort(localAddr)
		if localPort <= 0 {
			continue
		}

		uniqueKey := fmt.Sprintf("%s:%s:%s:%d:%s", proto, localAddr, foreignAddr, pid, state)
		if seen[uniqueKey] {
			continue
		}
		seen[uniqueKey] = true

		procName := procMap[pid]
		if procName == "" {
			if pid == 0 {
				procName = "System Idle Process"
			} else {
				procName = "-"
			}
		}

		items = append(items, PortItem{
			Protocol:    proto,
			LocalAddr:   localAddr,
			LocalPort:   localPort,
			ForeignAddr: foreignAddr,
			State:       state,
			PID:         pid,
			ProcessName: procName,
			ProcessPath: "",
			IsSystem:    pid <= 4,
		})
	}

	return items
}

// extractPort 从地址字符串（例如 "0.0.0.0:8080" 或 "[::]:443"）提取端口数字
func extractPort(addr string) int {
	idx := strings.LastIndex(addr, ":")
	if idx == -1 || idx == len(addr)-1 {
		return 0
	}
	portStr := addr[idx+1:]
	port, _ := strconv.Atoi(portStr)
	return port
}
