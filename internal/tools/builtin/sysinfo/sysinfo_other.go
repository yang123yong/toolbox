//go:build !windows && !darwin

package sysinfo

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func getOSCaption() string {
	if f, err := os.Open("/etc/os-release"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				val := strings.TrimPrefix(line, "PRETTY_NAME=")
				val = strings.Trim(val, `"'`)
				if val != "" {
					return val
				}
			}
		}
	}
	return fmt.Sprintf("%s (%s)", runtime.GOOS, runtime.GOARCH)
}

func getCPUModel() string {
	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "model name") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					val := strings.TrimSpace(parts[1])
					if val != "" {
						return val
					}
				}
			}
		}
	}
	return fmt.Sprintf("%s 处理器 (%d 逻辑核心)", runtime.GOARCH, runtime.NumCPU())
}

func getMemoryData() MemoryData {
	var totalKB, availKB uint64
	if f, err := os.Open("/proc/meminfo"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) >= 2 {
				val, _ := strconv.ParseUint(fields[1], 10, 64)
				switch fields[0] {
				case "MemTotal:":
					totalKB = val
				case "MemAvailable:":
					availKB = val
				}
			}
		}
	}

	totalBytes := totalKB * 1024
	availBytes := availKB * 1024
	usedBytes := uint64(0)
	if totalBytes >= availBytes {
		usedBytes = totalBytes - availBytes
	}
	var pct float64
	if totalBytes > 0 {
		pct = math.Round(float64(usedBytes)/float64(totalBytes)*1000) / 10
	}

	const mb = 1024 * 1024
	return MemoryData{
		TotalBytes:  totalBytes,
		AvailBytes:  availBytes,
		UsedBytes:   usedBytes,
		UsedPercent: pct,
		TotalMB:     totalBytes / mb,
		UsedMB:      usedBytes / mb,
		AvailMB:     availBytes / mb,
	}
}

func statMountDisk(mountPath, fsType string) (DiskData, bool) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(mountPath, &stat); err != nil {
		return DiskData{}, false
	}

	bsize := uint64(stat.Bsize)
	totalBytes := stat.Blocks * bsize
	freeBytes := stat.Bavail * bsize
	if totalBytes == 0 {
		return DiskData{}, false
	}

	var usedBytes uint64
	if totalBytes >= stat.Bfree*bsize {
		usedBytes = totalBytes - stat.Bfree*bsize
	}
	pct := math.Round(float64(usedBytes)/float64(totalBytes)*1000) / 10
	const gb = 1024 * 1024 * 1024

	return DiskData{
		Drive:       mountPath,
		DriveType:   fsType,
		TotalBytes:  totalBytes,
		FreeBytes:   freeBytes,
		UsedBytes:   usedBytes,
		UsedPercent: pct,
		TotalGB:     math.Round(float64(totalBytes)/float64(gb)*10) / 10,
		FreeGB:      math.Round(float64(freeBytes)/float64(gb)*10) / 10,
		UsedGB:      math.Round(float64(usedBytes)/float64(gb)*10) / 10,
	}, true
}

func getDisksData() []DiskData {
	allowedFS := map[string]bool{
		"ext2": true, "ext3": true, "ext4": true, "xfs": true, "btrfs": true,
		"zfs": true, "apfs": true, "vfat": true, "exfat": true, "ntfs": true, "fuseblk": true,
	}

	var list []DiskData
	seen := make(map[string]bool)

	if f, err := os.Open("/proc/mounts"); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 3 {
				continue
			}
			mountPath := fields[1]
			fsType := fields[2]
			if !allowedFS[fsType] || seen[mountPath] {
				continue
			}
			seen[mountPath] = true
			if d, ok := statMountDisk(mountPath, fsType); ok {
				list = append(list, d)
			}
		}
	}

	if len(list) == 0 {
		if d, ok := statMountDisk("/", "rootfs"); ok {
			list = append(list, d)
		}
	}
	return list
}

func getUptimeSec() uint64 {
	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) > 0 {
			if sec, err := strconv.ParseFloat(fields[0], 64); err == nil {
				return uint64(sec)
			}
		}
	}
	return 0
}
