// Package portinspector 提供「端口占用排查与管理」工具模块：
//
//   - 实时扫描与列出本机当前所有网络连接与监听端口（TCP / UDP）
//   - 自动关联 PID 对应进程名（如 nginx.exe, java.exe, mysqld.exe）
//   - 支持按端口号、进程名、本地地址、协议类型（TCP/UDP）与连接状态（LISTENING/ESTABLISHED）多维度检索与过滤
//   - 提供一键终止占用进程功能（带系统关键保护进程防误杀逻辑）
package portinspector

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"toolbox/internal/tools"
	"unsafe"
)

const ToolID = "port-inspector"

const (
	ActionListPorts    = "list-ports"
	ActionKillProcess  = "kill-process"
	ActionOpenLocation = "open-location"
	ActionOpenBrowser  = "open-browser"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "端口占用排查",
		Description: "查询本机 TCP/UDP 端口占用状态、监听地址与关联进程 PID，支持按端口或进程名检索，并支持安全结束占用进程",
		Category:    tools.CatSystem,
		Tags:        []string{"端口", "网络", "系统", "pid", "进程", "netstat", "tcp", "udp"},
		Keywords: []string{
			"端口", "端口占用", "端口排查", "netstat", "kill", "杀进程", "pid",
			"8080", "3306", "tcp", "udp", "listening", "port", "inspector",
		},
		Icon:     "cpu",
		Order:    20,
		Runtime:  tools.RuntimeBackend,
		Stage:    tools.StageStable,
		Version:  "1.0.0",
		DocPath:  "docs/端口占用排查使用说明.md",
		Degraded: "本工具仅查询本地网络套接字与进程，离线可完全正常使用",
	}
}

type Payload struct {
	Action   string `json:"action"`
	Protocol string `json:"protocol"` // all | tcp | udp
	State    string `json:"state"`    // all | listening | established
	Keyword  string `json:"keyword"`  // 模糊匹配端口或进程名
	PID      int    `json:"pid"`      // 用于 kill-process / open-location
	Path     string `json:"path"`     // 用于 open-location
	URL      string `json:"url"`      // 用于 open-browser
}

type PortItem struct {
	Protocol    string `json:"protocol"`    // TCP / UDP
	LocalAddr   string `json:"localAddr"`   // e.g. 0.0.0.0:8080 or [::]:8080
	LocalPort   int    `json:"localPort"`   // e.g. 8080
	ForeignAddr string `json:"foreignAddr"` // e.g. 0.0.0.0:0 or *:*
	State       string `json:"state"`       // LISTENING / ESTABLISHED / TIME_WAIT / -
	PID         int    `json:"pid"`         // 进程 PID
	ProcessName string `json:"processName"` // 进程名 e.g. node.exe / mysqld.exe
	ProcessPath string `json:"processPath"` // 进程完整可执行文件绝对路径
	IsSystem    bool   `json:"isSystem"`    // 是否为系统核心进程（禁止直接 kill）
}

type ListResult struct {
	Total       int        `json:"total"`
	Listening   int        `json:"listening"`
	Established int        `json:"established"`
	Items       []PortItem `json:"items"`
}

type KillResult struct {
	Success bool   `json:"success"`
	PID     int    `json:"pid"`
	Message string `json:"message"`
}

func (t *Tool) Run(ctx context.Context, payloadJSON string) (any, error) {
	_ = ctx
	var payload Payload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		return nil, fmt.Errorf("参数格式错误: %w", err)
	}

	switch payload.Action {
	case ActionListPorts:
		return listPorts(payload)
	case ActionKillProcess:
		return killProcess(payload.PID)
	case ActionOpenLocation:
		return openLocation(payload.Path, payload.PID)
	case ActionOpenBrowser:
		return openBrowser(payload.URL)
	default:
		return nil, fmt.Errorf("未知操作: %s", payload.Action)
	}
}

// getProcessMap 获取本地所有 PID -> 进程名 的映射字典
func getProcessMap() map[int]string {
	res := make(map[int]string)
	res[0] = "System Idle Process"
	res[4] = "System"

	if runtime.GOOS != "windows" {
		return res
	}

	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return res
	}

	reader := csv.NewReader(bytes.NewReader(out))
	records, err := reader.ReadAll()
	if err != nil {
		return res
	}

	for _, row := range records {
		if len(row) >= 2 {
			name := strings.TrimSpace(row[0])
			pidStr := strings.TrimSpace(row[1])
			if pid, convErr := strconv.Atoi(pidStr); convErr == nil {
				res[pid] = name
			}
		}
	}
	return res
}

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

var (
	modkernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procQueryFullProcessImageName = modkernel32.NewProc("QueryFullProcessImageNameW")
)

// getProcessExePath 获取指定 PID 对应的可执行文件完整绝对路径（Win32 API 高性能提取）
func getProcessExePath(pid int) string {
	if runtime.GOOS != "windows" || pid <= 4 {
		return ""
	}
	const PROCESS_QUERY_LIMITED_INFORMATION = 0x1000
	h, err := syscall.OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil || h == 0 {
		return ""
	}
	defer syscall.CloseHandle(h)

	var buf [1024]uint16
	size := uint32(len(buf))
	r1, _, _ := procQueryFullProcessImageName.Call(
		uintptr(h),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if r1 == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}

// openLocation 在系统资源管理器中定位并选中可执行文件
func openLocation(path string, pid int) (any, error) {
	if path == "" && pid > 0 {
		path = getProcessExePath(pid)
	}
	if path == "" {
		return nil, errors.New("未能获取到该进程的可执行文件路径（可能为系统核心服务或权限受限）")
	}

	cleanPath := filepath.Clean(path)
	if _, err := os.Stat(cleanPath); err != nil {
		return nil, fmt.Errorf("目标文件路径不存在或已被移动: %s", cleanPath)
	}

	if runtime.GOOS == "windows" {
		cmd := exec.Command("explorer.exe", "/select,", cleanPath)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("在资源管理器中定位文件失败: %w", err)
		}
		return map[string]any{"success": true, "path": cleanPath}, nil
	} else if runtime.GOOS == "darwin" {
		cmd := exec.Command("open", "-R", cleanPath)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("定位文件失败: %w", err)
		}
		return map[string]any{"success": true, "path": cleanPath}, nil
	} else {
		dir := filepath.Dir(cleanPath)
		cmd := exec.Command("xdg-open", dir)
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("打开文件目录失败: %w", err)
		}
		return map[string]any{"success": true, "path": cleanPath}, nil
	}
}

// openBrowser 在系统默认外部浏览器中打开指定 Web 端口 URL
func openBrowser(targetURL string) (any, error) {
	if targetURL == "" {
		return nil, errors.New("目标 URL 不能为空")
	}
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "http://" + targetURL
	}

	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "start", "", targetURL)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": targetURL}, nil
	} else if runtime.GOOS == "darwin" {
		if err := exec.Command("open", targetURL).Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": targetURL}, nil
	} else {
		if err := exec.Command("xdg-open", targetURL).Start(); err != nil {
			return nil, fmt.Errorf("打开外部浏览器失败: %w", err)
		}
		return map[string]any{"success": true, "url": targetURL}, nil
	}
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

// killProcess 终止指定 PID 进程，带有系统核心进程防误杀保护
func killProcess(pid int) (*KillResult, error) {
	if pid <= 0 {
		return nil, errors.New("无效的进程 PID")
	}
	if pid <= 4 {
		return nil, fmt.Errorf("禁止终止系统核心进程 (PID: %d)", pid)
	}

	if runtime.GOOS == "windows" {
		cmd := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid))
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &KillResult{
				Success: false,
				PID:     pid,
				Message: fmt.Sprintf("结束进程失败: %s (%v)", strings.TrimSpace(string(out)), err),
			}, nil
		}
		return &KillResult{
			Success: true,
			PID:     pid,
			Message: fmt.Sprintf("已成功终止进程 PID: %d", pid),
		}, nil
	}

	// Linux / macOS fallback
	cmd := exec.Command("kill", "-9", strconv.Itoa(pid))
	if err := cmd.Run(); err != nil {
		return &KillResult{
			Success: false,
			PID:     pid,
			Message: fmt.Sprintf("结束进程失败: %v", err),
		}, nil
	}

	return &KillResult{
		Success: true,
		PID:     pid,
		Message: fmt.Sprintf("已成功终止进程 PID: %d", pid),
	}, nil
}
