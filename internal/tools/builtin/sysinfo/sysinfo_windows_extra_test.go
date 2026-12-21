//go:build windows

package sysinfo

import "testing"

func TestSysInfoWindowsHelpers(t *testing.T) {
	cases := map[uint32]string{
		driveFixed:     "本地固定磁盘",
		driveRemovable: "可移动磁盘",
		driveRamDisk:   "RAM 磁盘",
		driveRemote:    "本地磁盘",
		driveCDROM:     "本地磁盘",
		driveUnknown:   "本地磁盘",
	}
	for dt, want := range cases {
		if got := driveTypeLabel(dt); got != want {
			t.Errorf("driveTypeLabel(%d) = %q，期望 %q", dt, got, want)
		}
	}

	if got := normalizeWindowsProductName("Windows 10 Pro", "19045"); got != "Windows 10 Pro" {
		t.Fatalf("旧版本构建号不应转换: %q", got)
	}
	if got := normalizeWindowsProductName("Windows 10 Pro", "abc"); got != "Windows 10 Pro" {
		t.Fatalf("非法构建号不应转换: %q", got)
	}
	if got := normalizeWindowsProductName("Windows 11 Pro", "22631"); got != "Windows 11 Pro" {
		t.Fatalf("Windows 11 名称不应重复替换: %q", got)
	}
	if got := normalizeWindowsProductName("Windows 10 Pro", " 22000 "); got != "Windows 11 Pro" {
		t.Fatalf("边界构建号 22000 应转换: %q", got)
	}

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
		t.Fatal("getUptimeSec 应大于 0")
	}
	disks := getDisksData()
	if len(disks) == 0 {
		t.Fatal("getDisksData 应至少返回一个磁盘")
	}
	for _, d := range disks {
		if d.Drive == "" || d.TotalBytes == 0 || d.UsedBytes > d.TotalBytes || d.DriveType == "" {
			t.Fatalf("磁盘信息异常: %+v", d)
		}
	}
}
