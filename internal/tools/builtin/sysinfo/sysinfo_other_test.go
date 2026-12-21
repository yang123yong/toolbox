//go:build !windows && !darwin

package sysinfo

import (
	"path/filepath"
	"testing"
)

func TestSysInfoOtherPlatformHelpers(t *testing.T) {
	if caption := getOSCaption(); caption == "" {
		t.Fatal("getOSCaption 不应为空")
	}
	if model := getCPUModel(); model == "" {
		t.Fatal("getCPUModel 不应为空")
	}
	mem := getMemoryData()
	if mem.TotalBytes == 0 || mem.TotalMB == 0 || mem.UsedBytes > mem.TotalBytes || mem.UsedPercent < 0 || mem.UsedPercent > 100 {
		t.Fatalf("getMemoryData 结果异常: %+v", mem)
	}
	if uptime := getUptimeSec(); uptime == 0 {
		t.Log("当前环境未能读取 /proc/uptime")
	}

	root, ok := statMountDisk("/", "rootfs")
	if !ok || root.TotalBytes == 0 || root.UsedBytes > root.TotalBytes || root.DriveType != "rootfs" {
		t.Fatalf("statMountDisk(/) 结果异常: ok=%v disk=%+v", ok, root)
	}
	missing := filepath.Join(t.TempDir(), "no-such-mount")
	if _, ok := statMountDisk(missing, "ext4"); ok {
		t.Fatal("不存在的挂载路径应返回 false")
	}
	if disks := getDisksData(); len(disks) == 0 {
		t.Fatal("getDisksData 应至少返回一个磁盘")
	}
}
