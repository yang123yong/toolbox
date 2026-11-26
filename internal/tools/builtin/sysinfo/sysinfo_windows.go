//go:build windows

package sysinfo

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var (
	modkernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx    = modkernel32.NewProc("GlobalMemoryStatusEx")
	procGetLogicalDriveStringsW = modkernel32.NewProc("GetLogicalDriveStringsW")
	procGetDiskFreeSpaceExW     = modkernel32.NewProc("GetDiskFreeSpaceExW")
	procGetDriveTypeW           = modkernel32.NewProc("GetDriveTypeW")
	procGetTickCount64          = modkernel32.NewProc("GetTickCount64")
)

const (
	driveUnknown   = 0
	driveNoRootDir = 1
	driveRemovable = 2
	driveFixed     = 3
	driveRemote    = 4
	driveCDROM     = 5
	driveRamDisk   = 6
)

type MEMORYSTATUSEX struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

func normalizeWindowsProductName(prodName, buildStr string) string {
	buildNum, err := strconv.Atoi(strings.TrimSpace(buildStr))
	if err == nil && buildNum >= 22000 && strings.Contains(prodName, "Windows 10") {
		return strings.Replace(prodName, "Windows 10", "Windows 11", 1)
	}
	return prodName
}

func getOSCaption() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		prodName, _, _ := k.GetStringValue("ProductName")
		displayVer, _, _ := k.GetStringValue("DisplayVersion")
		build, _, _ := k.GetStringValue("CurrentBuild")
		prodName = normalizeWindowsProductName(prodName, build)
		if prodName != "" {
			if displayVer != "" {
				return fmt.Sprintf("%s (%s Build %s)", prodName, displayVer, build)
			}
			return fmt.Sprintf("%s (Build %s)", prodName, build)
		}
	}
	return fmt.Sprintf("Windows (%s)", runtime.GOARCH)
}

func getCPUModel() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		val, _, err := k.GetStringValue("ProcessorNameString")
		if err == nil && val != "" {
			return strings.TrimSpace(val)
		}
	}
	return fmt.Sprintf("x86_64 处理器 (%d 逻辑核心)", runtime.NumCPU())
}

func getMemoryData() MemoryData {
	var ms MEMORYSTATUSEX
	ms.dwLength = uint32(unsafe.Sizeof(ms))
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if r == 0 {
		return MemoryData{}
	}

	total := ms.ullTotalPhys
	avail := ms.ullAvailPhys
	var used uint64
	if total >= avail {
		used = total - avail
	}
	var pct float64
	if total > 0 {
		pct = math.Round(float64(used)/float64(total)*1000) / 10
	}

	const mb = 1024 * 1024
	return MemoryData{
		TotalBytes:  total,
		AvailBytes:  avail,
		UsedBytes:   used,
		UsedPercent: pct,
		TotalMB:     total / mb,
		UsedMB:      used / mb,
		AvailMB:     avail / mb,
	}
}

func driveTypeLabel(dt uint32) string {
	switch dt {
	case driveFixed:
		return "本地固定磁盘"
	case driveRemovable:
		return "可移动磁盘"
	case driveRamDisk:
		return "RAM 磁盘"
	default:
		return "本地磁盘"
	}
}

func getDisksData() []DiskData {
	buf := make([]uint16, 256)
	r, _, _ := procGetLogicalDriveStringsW.Call(uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	if r == 0 {
		return nil
	}

	var drives []string
	for i := 0; i < int(r); {
		if buf[i] == 0 {
			break
		}
		end := i
		for end < int(r) && buf[end] != 0 {
			end++
		}
		drives = append(drives, syscall.UTF16ToString(buf[i:end]))
		i = end + 1
	}

	const gb = 1024 * 1024 * 1024
	var list []DiskData
	for _, d := range drives {
		var freeBytes, totalBytes, totalFreeBytes uint64
		dPtr, err := syscall.UTF16PtrFromString(d)
		if err != nil {
			continue
		}
		dt, _, _ := procGetDriveTypeW.Call(uintptr(unsafe.Pointer(dPtr)))
		if uint32(dt) == driveCDROM || uint32(dt) == driveRemote || uint32(dt) == driveUnknown || uint32(dt) == driveNoRootDir {
			continue
		}
		res, _, _ := procGetDiskFreeSpaceExW.Call(
			uintptr(unsafe.Pointer(dPtr)),
			uintptr(unsafe.Pointer(&freeBytes)),
			uintptr(unsafe.Pointer(&totalBytes)),
			uintptr(unsafe.Pointer(&totalFreeBytes)),
		)
		if res != 0 && totalBytes > 0 {
			var used uint64
			if totalBytes >= freeBytes {
				used = totalBytes - freeBytes
			}
			pct := math.Round(float64(used)/float64(totalBytes)*1000) / 10
			list = append(list, DiskData{
				Drive:       d,
				DriveType:   driveTypeLabel(uint32(dt)),
				TotalBytes:  totalBytes,
				FreeBytes:   freeBytes,
				UsedBytes:   used,
				UsedPercent: pct,
				TotalGB:     math.Round(float64(totalBytes)/float64(gb)*10) / 10,
				FreeGB:      math.Round(float64(freeBytes)/float64(gb)*10) / 10,
				UsedGB:      math.Round(float64(used)/float64(gb)*10) / 10,
			})
		}
	}
	return list
}

func getUptimeSec() uint64 {
	r, _, _ := procGetTickCount64.Call()
	return uint64(r) / 1000
}
