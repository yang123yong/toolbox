package sysinfo

import (
	"math"
	"strconv"
	"strings"
)

func parseDarwinMemTotal(raw string) uint64 {
	v, _ := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	return v
}

func parseDarwinVMStat(raw string, totalBytes uint64) MemoryData {
	var pageSize uint64 = 4096
	var activePages, wiredPages, compressedPages uint64

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "page size of") {
			fields := strings.Fields(line)
			for i, f := range fields {
				if f == "of" && i+1 < len(fields) {
					if ps, err := strconv.ParseUint(fields[i+1], 10, 64); err == nil && ps > 0 {
						pageSize = ps
					}
					break
				}
			}
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		valStr := strings.TrimSuffix(strings.TrimSpace(parts[1]), ".")
		val, err := strconv.ParseUint(valStr, 10, 64)
		if err != nil {
			continue
		}
		switch key {
		case "Pages active":
			activePages = val
		case "Pages wired down":
			wiredPages = val
		case "Pages occupied by compressor":
			compressedPages = val
		}
	}

	usedBytes := (activePages + wiredPages + compressedPages) * pageSize
	if totalBytes > 0 && usedBytes > totalBytes {
		usedBytes = totalBytes
	}
	var availBytes uint64
	if totalBytes >= usedBytes {
		availBytes = totalBytes - usedBytes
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

func parseDarwinBootTimeSec(raw string, nowUnix int64) uint64 {
	// sysctl -n kern.boottime 输出类似: { sec = 1732940123, usec = 456789 } ...
	idx := strings.Index(raw, "sec")
	if idx == -1 {
		return 0
	}
	sub := raw[idx:]
	eq := strings.Index(sub, "=")
	if eq == -1 {
		return 0
	}
	sub = strings.TrimSpace(sub[eq+1:])
	if comma := strings.IndexAny(sub, ",}"); comma != -1 {
		sub = strings.TrimSpace(sub[:comma])
	}
	bootSec, err := strconv.ParseInt(sub, 10, 64)
	if err != nil || bootSec <= 0 || nowUnix <= bootSec {
		return 0
	}
	return uint64(nowUnix - bootSec)
}

func parseDarwinDisksDF(raw string) []DiskData {
	var list []DiskData
	seen := make(map[string]bool)
	const gb = 1024 * 1024 * 1024

	lines := strings.Split(raw, "\n")
	for _, line := range lines[min(1, len(lines)):] {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		fs := fields[0]
		if !strings.HasPrefix(fs, "/dev/") {
			continue
		}
		blocksKB, err1 := strconv.ParseUint(fields[1], 10, 64)
		usedKB, err2 := strconv.ParseUint(fields[2], 10, 64)
		availKB, err3 := strconv.ParseUint(fields[3], 10, 64)
		if err1 != nil || err2 != nil || err3 != nil || blocksKB == 0 {
			continue
		}
		mountPath := strings.Join(fields[5:], " ")
		// 跳过 macOS APFS 内部只读系统快照挂载，保留根卷 /、数据卷或外接盘
		if strings.HasPrefix(mountPath, "/System/Volumes/") && mountPath != "/System/Volumes/Data" {
			continue
		}
		if seen[mountPath] {
			continue
		}
		seen[mountPath] = true

		totalBytes := blocksKB * 1024
		usedBytes := usedKB * 1024
		freeBytes := availKB * 1024
		pct := math.Round(float64(usedBytes)/float64(totalBytes)*1000) / 10

		list = append(list, DiskData{
			Drive:       mountPath,
			DriveType:   "apfs",
			TotalBytes:  totalBytes,
			FreeBytes:   freeBytes,
			UsedBytes:   usedBytes,
			UsedPercent: pct,
			TotalGB:     math.Round(float64(totalBytes)/float64(gb)*10) / 10,
			FreeGB:      math.Round(float64(freeBytes)/float64(gb)*10) / 10,
			UsedGB:      math.Round(float64(usedBytes)/float64(gb)*10) / 10,
		})
	}
	return list
}
