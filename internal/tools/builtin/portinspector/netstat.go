// netstat.go: 网络连接与端口占用底层 netstat 解析及多维度过滤排序引擎
package portinspector

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// listPorts 调用系统底层 netstat 并结合 tasklist 解析连接
func listPorts(payload Payload) (*ListResult, error) {
	procMap := getProcessMap()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("netstat", "-ano")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	} else {
		cmd = exec.Command("netstat", "-tulnp")
	}

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("获取网络连接信息失败: %w", err)
	}

	items := parseNetstatOutput(string(out), procMap)

	// 过滤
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

	// 排序：先按端口升序，再按协议
	sort.Slice(filtered, func(i, j int) bool {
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

// parseNetstatOutput 解析 netstat -ano 输出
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

		if proto == "TCP" {
			if len(fields) < 5 {
				continue
			}
			localAddr = fields[1]
			foreignAddr = fields[2]
			state = strings.ToUpper(fields[3])
			pid, _ = strconv.Atoi(fields[4])
		} else { // UDP 没有状态列
			localAddr = fields[1]
			foreignAddr = fields[2]
			state = "-"
			pid, _ = strconv.Atoi(fields[3])
		}

		localPort := extractPort(localAddr)
		if localPort <= 0 {
			continue
		}

		// 去重标识符: proto:localAddr:foreignAddr:pid:state
		uniqueKey := fmt.Sprintf("%s:%s:%s:%d:%s", proto, localAddr, foreignAddr, pid, state)
		if seen[uniqueKey] {
			continue
		}
		seen[uniqueKey] = true

		procName := procMap[pid]
		procPath := getProcessExePath(pid)
		if procName == "" {
			if pid == 0 {
				procName = "System Idle Process"
			} else if procPath != "" {
				procName = filepath.Base(procPath)
			} else {
				procName = "-"
			}
		}

		isSys := pid <= 4

		items = append(items, PortItem{
			Protocol:    proto,
			LocalAddr:   localAddr,
			LocalPort:   localPort,
			ForeignAddr: foreignAddr,
			State:       state,
			PID:         pid,
			ProcessName: procName,
			ProcessPath: procPath,
			IsSystem:    isSys,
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
