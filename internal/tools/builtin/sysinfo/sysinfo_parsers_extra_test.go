package sysinfo

import (
	"context"
	"math"
	"strings"
	"testing"
)

func TestSysInfoDarwinParserEdges(t *testing.T) {
	if v := parseDarwinMemTotal("not-a-number"); v != 0 {
		t.Fatalf("parseDarwinMemTotal 非法输入 = %d", v)
	}
	if v := parseDarwinMemTotal("  4096 \n"); v != 4096 {
		t.Fatalf("parseDarwinMemTotal 去空白失败 = %d", v)
	}

	// 缺省页大小 4096；非法行忽略；已用内存不超过总量
	vm := `Mach Virtual Memory Statistics: (page size of 0 bytes)
Pages active: 100.
Pages wired down: abc
bad line without colon
Pages occupied by compressor: 50.
Pages active: 200
`
	mem := parseDarwinVMStat(vm, 1024*1024)
	wantUsed := uint64(250 * 4096)
	if mem.UsedBytes != wantUsed || mem.AvailBytes != 1024*1024-wantUsed || mem.TotalMB != 1 {
		t.Fatalf("parseDarwinVMStat 缺省页大小结果异常: %+v", mem)
	}
	if mem.UsedPercent != math.Round(float64(wantUsed)/float64(1024*1024)*1000)/10 {
		t.Fatalf("parseDarwinVMStat 百分比异常: %+v", mem)
	}

	// 超出总量时截断到总量
	capped := parseDarwinVMStat("Pages active: 1000000.", 4096*10)
	if capped.UsedBytes != 4096*10 || capped.AvailBytes != 0 || capped.UsedPercent != 100 {
		t.Fatalf("parseDarwinVMStat 截断逻辑异常: %+v", capped)
	}
	// total 为 0 时不应除零
	zero := parseDarwinVMStat("Pages active: 10.", 0)
	if zero.UsedBytes != 10*4096 || zero.UsedPercent != 0 || zero.AvailBytes != 0 {
		t.Fatalf("parseDarwinVMStat total=0 异常: %+v", zero)
	}

	bootCases := []struct {
		raw  string
		now  int64
		want uint64
	}{
		{"no keyword", 1000, 0},
		{"{ sec }", 1000, 0},
		{"{ sec = abc }", 1000, 0},
		{"{ sec = -5 }", 1000, 0},
		{"{ sec = 1000 }", 1000, 0},
		{"{ sec = 2000 }", 1000, 0},
		{"{ sec = 500, usec = 1 }", 1000, 500},
		{"{ sec = 500 }", 1000, 500},
	}
	for _, tc := range bootCases {
		if got := parseDarwinBootTimeSec(tc.raw, tc.now); got != tc.want {
			t.Errorf("parseDarwinBootTimeSec(%q, %d) = %d，期望 %d", tc.raw, tc.now, got, tc.want)
		}
	}

	df := `Filesystem 1024-blocks Used Available Capacity Mounted on
/dev/disk1 1000000 250000 750000 25% /Volumes/My Disk
/dev/disk1 1000000 250000 750000 25% /Volumes/My Disk
/dev/disk2 bad 1 2 3% /bad
/dev/disk3 0 0 0 0% /zero
tmpfs 100 1 99 1% /tmp
/dev/disk4 2048 1024 1024 50% /System/Volumes/VM
/dev/disk5 2048 1024 1024 50% /System/Volumes/Data
short line
`
	disks := parseDarwinDisksDF(df)
	if len(disks) != 2 {
		t.Fatalf("parseDarwinDisksDF 期望 2 个磁盘，实际 %d: %+v", len(disks), disks)
	}
	if disks[0].Drive != "/Volumes/My Disk" || disks[0].TotalBytes != 1000000*1024 || disks[0].UsedPercent != 25 || disks[0].DriveType != "apfs" {
		t.Fatalf("parseDarwinDisksDF 带空格挂载点异常: %+v", disks[0])
	}
	if disks[1].Drive != "/System/Volumes/Data" {
		t.Fatalf("parseDarwinDisksDF 应保留 Data 卷: %+v", disks[1])
	}
	if only := parseDarwinDisksDF("Filesystem 1024-blocks Used Available Capacity Mounted on\n"); len(only) != 0 {
		t.Fatalf("仅表头应返回空列表: %+v", only)
	}
}

func TestSysInfoFormatUptimeAndRun(t *testing.T) {
	cases := []struct {
		sec  uint64
		want string
	}{
		{0, "0分 0秒"},
		{59, "0分 59秒"},
		{61, "1分 1秒"},
		{3600, "1小时 0分 0秒"},
		{7325, "2小时 2分 5秒"},
		{86400 + 3661, "1天 1小时 1分 1秒"},
	}
	for _, tc := range cases {
		if got := formatUptime(tc.sec); got != tc.want {
			t.Errorf("formatUptime(%d) = %q，期望 %q", tc.sec, got, tc.want)
		}
	}

	tool := New()
	res, err := tool.Run(context.Background(), `{"action":"get-sys-info"}`)
	if err != nil {
		t.Fatalf("Run get-sys-info 失败: %v", err)
	}
	data := res.(*SystemInfoData)
	if data.OS.GOOS == "" || data.OS.UptimeText == "" || data.CPU.LogicalCores <= 0 || data.TimeNow == "" {
		t.Fatalf("系统信息字段不完整: %+v", data)
	}

	// 网卡列表应跳过回环网卡且 MAC 大写
	for _, ni := range getNetIfsData() {
		if strings.Contains(strings.ToLower(ni.Name), "loopback") {
			t.Fatalf("不应包含回环网卡: %+v", ni)
		}
		if ni.MAC != strings.ToUpper(ni.MAC) {
			t.Fatalf("MAC 未大写: %+v", ni)
		}
		if len(ni.IPv4) == 0 && len(ni.IPv6) == 0 {
			t.Fatalf("网卡应至少包含一个地址: %+v", ni)
		}
	}
}
