// process.go: 本地系统进程枚举与绝对路径解析（优先使用 Win32 Toolhelp 原生快照，具备超轻量 tasklist 降级）
package portinspector

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// getProcessMap 获取本地所有 PID -> 进程名 的映射字典
func getProcessMap(ctx context.Context) map[int]string {
	res := make(map[int]string)
	res[0] = "System Idle Process"
	res[4] = "System"

	if runtime.GOOS == "windows" {
		// 1. 首选 Windows 原生 Toolhelp32 快照：0.01 秒内直取全量进程，不依赖外部程序与 WMI/RPC
		if nativeMap, err := getProcessMapNative(); err == nil && len(nativeMap) > 2 {
			return nativeMap
		}
	}

	// 2. macOS 使用 ps 快速获取 PID -> 进程名映射
	if runtime.GOOS == "darwin" {
		if ctx == nil {
			ctx = context.Background()
		}
		timeoutCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		out, err := exec.CommandContext(timeoutCtx, "ps", "-ax", "-o", "pid=,comm=").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				fields := strings.Fields(line)
				if len(fields) < 2 {
					continue
				}
				pid, convErr := strconv.Atoi(fields[0])
				if convErr != nil || pid < 0 {
					continue
				}
				cmdPath := strings.TrimSpace(strings.TrimPrefix(line, fields[0]))
				res[pid] = filepath.Base(cmdPath)
			}
		}
		return res
	}

	// 3. 降级方案：Windows 执行 tasklist，带绝对路径防丢失与 3 秒超时保护
	if runtime.GOOS != "windows" {
		return res
	}
	cmdPath := "tasklist"
	if lp, err := exec.LookPath("tasklist"); err == nil {
		cmdPath = lp
	} else if sysRoot := os.Getenv("SystemRoot"); sysRoot != "" {
		cmdPath = filepath.Join(sysRoot, "System32", "tasklist.exe")
	}

	if ctx == nil {
		ctx = context.Background()
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(timeoutCtx, cmdPath, "/FO", "CSV", "/NH")
	setHideWindow(cmd)

	out, err := cmd.Output()
	if err != nil {
		return res
	}

	reader := csv.NewReader(bytes.NewReader(out))
	records, err := reader.ReadAll()
	if err == nil {
		for _, row := range records {
			if len(row) >= 2 {
				name := strings.TrimSpace(row[0])
				pidStr := strings.TrimSpace(row[1])
				if pid, convErr := strconv.Atoi(pidStr); convErr == nil && pid >= 0 {
					res[pid] = name
				}
			}
		}
		return res
	}

	// 若 CSV 解析失败（例如由于 ANSI 编码或特殊字符），使用行回退解析
	lines := strings.Split(string(out), "\n")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		parts := strings.Split(l, ",")
		if len(parts) >= 2 {
			name := strings.Trim(strings.TrimSpace(parts[0]), "\"")
			pidStr := strings.Trim(strings.TrimSpace(parts[1]), "\"")
			if pid, convErr := strconv.Atoi(pidStr); convErr == nil && pid >= 0 {
				res[pid] = name
			}
		}
	}

	return res
}

// getProcessExePath 获取指定 PID 对应的可执行文件完整绝对路径
func getProcessExePath(pid int) string {
	if pid <= 4 {
		return ""
	}
	if runtime.GOOS == "windows" {
		return getProcessExePathNative(pid)
	}
	if runtime.GOOS == "linux" {
		if target, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); err == nil {
			return target
		}
	}
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=").Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if strings.HasPrefix(p, "/") {
				return p
			}
		}
	}
	return ""
}
