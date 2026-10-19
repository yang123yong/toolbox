// process.go: 本地系统进程枚举与 Win32 API 高性能可执行文件绝对路径解析
package portinspector

import (
	"bytes"
	"encoding/csv"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	modkernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procQueryFullProcessImageName = modkernel32.NewProc("QueryFullProcessImageNameW")
)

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
