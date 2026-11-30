//go:build darwin

package sysinfo

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func cmdOutputTrim(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getOSCaption() string {
	name := cmdOutputTrim("sw_vers", "-productName")
	ver := cmdOutputTrim("sw_vers", "-productVersion")
	build := cmdOutputTrim("sw_vers", "-buildVersion")
	if name != "" && ver != "" {
		if build != "" {
			return fmt.Sprintf("%s %s (%s)", name, ver, build)
		}
		return fmt.Sprintf("%s %s", name, ver)
	}
	return fmt.Sprintf("macOS (%s)", runtime.GOARCH)
}

func getCPUModel() string {
	if brand := cmdOutputTrim("sysctl", "-n", "machdep.cpu.brand_string"); brand != "" {
		return brand
	}
	if model := cmdOutputTrim("sysctl", "-n", "hw.model"); model != "" {
		return fmt.Sprintf("%s (%s, %d 逻辑核心)", model, runtime.GOARCH, runtime.NumCPU())
	}
	return fmt.Sprintf("Apple %s (%d 逻辑核心)", runtime.GOARCH, runtime.NumCPU())
}

func getMemoryData() MemoryData {
	totalBytes := parseDarwinMemTotal(cmdOutputTrim("sysctl", "-n", "hw.memsize"))
	vmOut := cmdOutputTrim("vm_stat")
	return parseDarwinVMStat(vmOut, totalBytes)
}

func getDisksData() []DiskData {
	out := cmdOutputTrim("df", "-kP")
	if out != "" {
		if disks := parseDarwinDisksDF(out); len(disks) > 0 {
			return disks
		}
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs("/", &stat); err == nil && stat.Blocks > 0 {
		bsize := uint64(stat.Bsize)
		total := stat.Blocks * bsize
		free := stat.Bavail * bsize
		used := total - stat.Bfree*bsize
		const gb = 1024 * 1024 * 1024
		return []DiskData{{
			Drive:       "/",
			DriveType:   "apfs",
			TotalBytes:  total,
			FreeBytes:   free,
			UsedBytes:   used,
			UsedPercent: float64(used*1000/total) / 10,
			TotalGB:     float64(total*10/gb) / 10,
			FreeGB:      float64(free*10/gb) / 10,
			UsedGB:      float64(used*10/gb) / 10,
		}}
	}
	return nil
}

func getUptimeSec() uint64 {
	raw := cmdOutputTrim("sysctl", "-n", "kern.boottime")
	return parseDarwinBootTimeSec(raw, time.Now().Unix())
}
