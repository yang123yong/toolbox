// netstat.go: 网络连接与端口占用底层解析（优先使用 Win32 原生 API，带 netstat 降级与 PID 缓存）
package portinspector

import (
	"context"
	"errors"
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
func listPorts(ctx context.Context, payload Payload) (*ListResult, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	procMap := getProcessMap(ctx)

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

	// 2. macOS 优先使用内置 lsof 机读输出（macOS 的 netstat 不支持 -tulnp 也不输出 PID）
	if !nativeSuccess && runtime.GOOS == "darwin" {
		lsofItems, err := getConnectionsFromLsofDarwin(ctx, procMap)
		if err == nil {
			items = lsofItems
			nativeSuccess = true
		}
	}

	// 3. 降级方案（非 Windows 或 Win32 API 异常时）：调用系统 netstat 命令（带 5 秒超时保护与完整路径回退）
	if !nativeSuccess {
		fallbackItems, err := getConnectionsFromNetstat(ctx, procMap)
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

	filtered := make([]PortItem, 0)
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
func getConnectionsFromNetstat(ctx context.Context, procMap map[int]string) ([]PortItem, error) {
	cmdPath := "netstat"
	var args []string

	if runtime.GOOS == "windows" {
		if lp, err := exec.LookPath("netstat"); err == nil {
			cmdPath = lp
		} else if sysRoot := os.Getenv("SystemRoot"); sysRoot != "" {
			cmdPath = filepath.Join(sysRoot, "System32", "netstat.exe")
		}
		args = []string{"-ano"}
	} else if runtime.GOOS == "darwin" {
		args = []string{"-anv"}
	} else {
		args = []string{"-tulnp"}
	}

	if ctx == nil {
		ctx = context.Background()
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(timeoutCtx, cmdPath, args...)
	setHideWindow(cmd)

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	return parseNetstatOutput(string(out), procMap), nil
}

// parsePIDField 解析 netstat 末列的 PID 字段（兼容 Windows 纯数字 "1234" 与 Linux "1234/nginx"、权限受限 "-"）
func parsePIDField(field string) (int, string) {
	field = strings.TrimSpace(field)
	if field == "" || field == "-" {
		return -1, ""
	}
	if pid, err := strconv.Atoi(field); err == nil && pid >= 0 {
		return pid, ""
	}
	if slashIdx := strings.Index(field, "/"); slashIdx > 0 {
		pidPart := strings.TrimSpace(field[:slashIdx])
		namePart := strings.TrimSpace(field[slashIdx+1:])
		if pid, err := strconv.Atoi(pidPart); err == nil && pid >= 0 {
			return pid, namePart
		}
	}
	return -1, ""
}

// isDigits 判断字符串是否全为 ASCII 数字（用于区分 Linux netstat 的 Recv-Q/Send-Q 列与 Windows 地址列）
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// parseNetstatOutput 解析 netstat 输出，同时兼容 Windows (netstat -ano / Server 扩展列) 与 Linux (netstat -tulnp)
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

		rawProto := strings.ToUpper(fields[0])
		var proto string
		switch rawProto {
		case "TCP", "TCP6":
			proto = "TCP"
		case "UDP", "UDP6":
			proto = "UDP"
		default:
			continue
		}

		// Linux netstat -tulnp 包含 Recv-Q / Send-Q 两列数字，地址从第 4 列开始
		addrOffset := 1
		if len(fields) >= 6 && isDigits(fields[1]) && isDigits(fields[2]) {
			addrOffset = 3
		}
		if len(fields) <= addrOffset+1 {
			continue
		}

		localAddr := fields[addrOffset]
		foreignAddr := fields[addrOffset+1]
		state := "-"

		lastField := fields[len(fields)-1]
		pid, procHint := parsePIDField(lastField)

		if proto == "TCP" {
			stateIdx := addrOffset + 2
			if len(fields) <= stateIdx+1 {
				continue
			}
			state = strings.ToUpper(fields[stateIdx])
			if state == "LISTEN" {
				state = "LISTENING"
			}
		}

		localPort := extractPort(localAddr)
		if localPort <= 0 || localPort > 65535 {
			continue
		}

		uniqueKey := fmt.Sprintf("%s:%s:%s:%d:%s", proto, localAddr, foreignAddr, pid, state)
		if seen[uniqueKey] {
			continue
		}
		seen[uniqueKey] = true

		var procName string
		if pid >= 0 {
			procName = procMap[pid]
		}
		if procName == "" {
			if procHint != "" {
				procName = procHint
			} else if pid == 0 {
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
			IsSystem:    pid >= 0 && pid <= 4,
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

func getConnectionsFromLsofDarwin(ctx context.Context, procMap map[int]string) ([]PortItem, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(timeoutCtx, "lsof", "-i", "-P", "-n", "-F", "pcnPT")
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		// macOS 下没有匹配 socket 时 lsof 会以退出码 1 返回空输出，属于正常空列表而非系统错误
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return []PortItem{}, nil
		}
		return nil, err
	}
	return parseLsofOutput(string(out), procMap), nil
}

// parseLsofOutput 解析 macOS lsof -i -P -n -F pcnPT 输出
func parseLsofOutput(raw string, procMap map[int]string) []PortItem {
	var items []PortItem
	seen := make(map[string]bool)

	curPID := -1
	curCmd := ""
	curProto := ""
	curName := ""
	curState := ""

	flushSocket := func() {
		if curName == "" || (curProto != "TCP" && curProto != "UDP") {
			curProto = ""
			curName = ""
			curState = ""
			return
		}
		localAddr := curName
		foreignAddr := "*:*"
		if arrowIdx := strings.Index(curName, "->"); arrowIdx != -1 {
			localAddr = strings.TrimSpace(curName[:arrowIdx])
			foreignAddr = strings.TrimSpace(curName[arrowIdx+2:])
		}
		localPort := extractPort(localAddr)
		if localPort <= 0 || localPort > 65535 {
			curProto = ""
			curName = ""
			curState = ""
			return
		}
		state := curState
		if state == "" {
			state = "-"
		} else {
			state = strings.ToUpper(state)
			if state == "LISTEN" {
				state = "LISTENING"
			}
		}

		uniqueKey := fmt.Sprintf("%s:%s:%s:%d:%s", curProto, localAddr, foreignAddr, curPID, state)
		if !seen[uniqueKey] {
			seen[uniqueKey] = true
			procName := curCmd
			if procName == "" && curPID >= 0 {
				procName = procMap[curPID]
			}
			if procName == "" {
				procName = "-"
			}
			items = append(items, PortItem{
				Protocol:    curProto,
				LocalAddr:   localAddr,
				LocalPort:   localPort,
				ForeignAddr: foreignAddr,
				State:       state,
				PID:         curPID,
				ProcessName: procName,
				IsSystem:    curPID >= 0 && curPID <= 4,
			})
		}
		curProto = ""
		curName = ""
		curState = ""
	}

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) < 2 {
			continue
		}
		tag := line[0]
		val := line[1:]
		switch tag {
		case 'p':
			flushSocket()
			curPID, _ = strconv.Atoi(strings.TrimSpace(val))
			curCmd = ""
		case 'c':
			curCmd = strings.TrimSpace(val)
		case 'f':
			flushSocket()
		case 'P':
			up := strings.ToUpper(strings.TrimSpace(val))
			if up == "TCP" || up == "UDP" {
				curProto = up
			} else {
				curProto = ""
			}
		case 'n':
			curName = strings.TrimSpace(val)
		case 'T':
			if strings.HasPrefix(val, "ST=") {
				curState = strings.TrimPrefix(val, "ST=")
			}
		}
	}
	flushSocket()
	return items
}
