package sshclient

import (
	"fmt"
	"strings"
	"testing"
)

func TestSplitSectionsTable(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		wantKeys []string
		want     map[string]string
	}{
		{
			name:     "标准多段输出忽略首个标记前内容",
			raw:      "boot noise\n===UPTIME===\n123 456\n===MEM===\nMemTotal: 1 kB\n  ===LOAD===  \n0.1 0.2 0.3\n",
			wantKeys: []string{"UPTIME", "MEM", "LOAD"},
			want: map[string]string{
				"UPTIME": "123 456\n",
				"MEM":    "MemTotal: 1 kB\n",
				"LOAD":   "0.1 0.2 0.3\n\n",
			},
		},
		{
			name:     "空段落保留为空字符串",
			raw:      "===A===\n===B===\nline\n",
			wantKeys: []string{"A", "B"},
			want:     map[string]string{"A": "", "B": "line\n\n"},
		},
		{
			name:     "未闭合的最后一段仍然保留",
			raw:      "===SYSINFO===\nLinux 6.1 x86_64",
			wantKeys: []string{"SYSINFO"},
			want:     map[string]string{"SYSINFO": "Linux 6.1 x86_64\n"},
		},
		{
			name:     "没有任何标记返回空 map",
			raw:      "plain text without markers\n",
			wantKeys: nil,
			want:     map[string]string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitSections(tc.raw)
			if len(got) != len(tc.wantKeys) {
				t.Fatalf("段落数量 = %d，期望 %d（实际 %v）", len(got), len(tc.wantKeys), got)
			}
			for _, key := range tc.wantKeys {
				if got[key] != tc.want[key] {
					t.Fatalf("sections[%q] = %q，期望 %q", key, got[key], tc.want[key])
				}
			}
		})
	}
}

func TestParseUptimeTable(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"", "运行 0 天"},
		{"abc 123", "运行 0 天"},
		{"-5", "运行 0 天"},
		{"0", "运行 0 天"},
		{"59", "运行 0 分钟"},
		{"3600", "运行 1 小时 0 分"},
		{"3660", "运行 1 小时 1 分"},
		{"86399.5", "运行 23 小时 59 分"},
		{"86400", "运行 1 天"},
		{"19012345.67 1234567.89", "运行 220 天"},
	}
	for _, tc := range cases {
		if got := parseUptime(tc.raw); got != tc.want {
			t.Fatalf("parseUptime(%q) = %q，期望 %q", tc.raw, got, tc.want)
		}
	}
}

func TestParseLoadAvgTable(t *testing.T) {
	cases := []struct {
		raw  string
		want SysLoadAvg
	}{
		{"0.10 0.29 1.00 4/456 1520839", SysLoadAvg{Load1: "0.10", Load5: "0.29", Load15: "1.00"}},
		{" 1.5  2.5  3.5 ", SysLoadAvg{Load1: "1.5", Load5: "2.5", Load15: "3.5"}},
		{"1.0 2.0", SysLoadAvg{Load1: "0.00", Load5: "0.00", Load15: "0.00"}},
		{"", SysLoadAvg{Load1: "0.00", Load5: "0.00", Load15: "0.00"}},
	}
	for _, tc := range cases {
		if got := parseLoadAvg(tc.raw); got != tc.want {
			t.Fatalf("parseLoadAvg(%q) = %+v，期望 %+v", tc.raw, got, tc.want)
		}
	}
}

func TestParseMemInfoTable(t *testing.T) {
	cases := []struct {
		name          string
		raw           string
		wantTotal     uint64
		wantUsed      uint64
		wantAvailable uint64
		wantPercent   float64
		wantSwapTotal uint64
		wantSwapUsed  uint64
		wantSwapPct   float64
		wantTotalFmt  string
		wantSwapFmt   string
	}{
		{
			name: "有 MemAvailable 时按可用内存计算",
			raw: "MemTotal:       1000 kB\nMemFree:         200 kB\nMemAvailable:    600 kB\n" +
				"Buffers:          50 kB\nCached:          150 kB\nSwapTotal:       400 kB\nSwapFree:        100 kB\n",
			wantTotal:     1000 * 1024,
			wantUsed:      400 * 1024,
			wantAvailable: 600 * 1024,
			wantPercent:   40.0,
			wantSwapTotal: 400 * 1024,
			wantSwapUsed:  300 * 1024,
			wantSwapPct:   75.0,
			wantTotalFmt:  "1000.0K",
			wantSwapFmt:   "400.0K",
		},
		{
			name:         "无 MemAvailable 时回退 free+buffers+cached",
			raw:          "MemTotal: 1000 kB\nMemFree: 200 kB\nBuffers: 100 kB\nCached: 300 kB\n",
			wantTotal:    1000 * 1024,
			wantUsed:     400 * 1024,
			wantPercent:  40.0,
			wantTotalFmt: "1000.0K",
			wantSwapFmt:  "0",
		},
		{
			name:          "MemAvailable 大于 MemTotal 时回退且不下溢",
			raw:           "MemTotal: 1000 kB\nMemAvailable: 2000 kB\nMemFree: 0 kB\nBuffers: 0 kB\nCached: 0 kB\n",
			wantTotal:     1000 * 1024,
			wantUsed:      1000 * 1024,
			wantAvailable: 2000 * 1024,
			wantPercent:   100.0,
			wantTotalFmt:  "1000.0K",
			wantSwapFmt:   "0",
		},
		{
			name:          "SwapFree 大于 SwapTotal 时已用为 0",
			raw:           "MemTotal: 1000 kB\nMemAvailable: 500 kB\nSwapTotal: 100 kB\nSwapFree: 200 kB\n",
			wantTotal:     1000 * 1024,
			wantUsed:      500 * 1024,
			wantAvailable: 500 * 1024,
			wantPercent:   50.0,
			wantSwapTotal: 100 * 1024,
			wantSwapUsed:  0,
			wantSwapPct:   0,
			wantTotalFmt:  "1000.0K",
			wantSwapFmt:   "100.0K",
		},
		{
			name:         "非法数字与畸形行被忽略",
			raw:          "no colon line\nMemTotal:\nMemTotal: abc kB\nMemFree: -5 kB\n",
			wantTotalFmt: "0",
			wantSwapFmt:  "0",
		},
		{
			name:         "空内容返回全零",
			raw:          "",
			wantTotalFmt: "0",
			wantSwapFmt:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mem, swap := parseMemInfo(tc.raw)
			if mem.TotalBytes != tc.wantTotal || mem.UsedBytes != tc.wantUsed || mem.AvailableBytes != tc.wantAvailable {
				t.Fatalf("内存字节数异常: %+v", mem)
			}
			if mem.Percent != tc.wantPercent {
				t.Fatalf("内存占比 = %v，期望 %v", mem.Percent, tc.wantPercent)
			}
			if mem.TotalFormatted != tc.wantTotalFmt {
				t.Fatalf("内存总容量文案 = %q，期望 %q", mem.TotalFormatted, tc.wantTotalFmt)
			}
			if swap.TotalBytes != tc.wantSwapTotal || swap.UsedBytes != tc.wantSwapUsed || swap.Percent != tc.wantSwapPct {
				t.Fatalf("Swap 解析异常: %+v", swap)
			}
			if swap.TotalFormatted != tc.wantSwapFmt {
				t.Fatalf("Swap 总容量文案 = %q，期望 %q", swap.TotalFormatted, tc.wantSwapFmt)
			}
		})
	}
}

func TestParseCPUStatTable(t *testing.T) {
	cases := []struct {
		name  string
		stat1 string
		stat2 string
		want  float64
	}{
		{"常规两次采样", "cpu  100 0 100 800 0 0 0 0 0 0", "cpu  150 0 150 850 0 0 0 0 0 0", 66.7},
		{"空闲与 iowait 合并计入 idle", "cpu 100 0 100 800 100 0 0 0 0 0", "cpu 200 0 200 850 150 0 0 0 0 0", 66.7},
		{"完全空闲", "cpu 0 0 0 100 0", "cpu 0 0 0 200 0", 0},
		{"完全繁忙", "cpu 100 0 0 0 0", "cpu 200 0 0 0 0", 100},
		{"相同采样返回 0", "cpu 100 0 100 800 0", "cpu 100 0 100 800 0", 0},
		{"计数器回退返回 0", "cpu 500 0 0 0 0", "cpu 100 0 0 0 0", 0},
		{"非法行返回 0", "eth0 1 2 3 4 5", "eth0 2 3 4 5 6", 0},
		{"空内容返回 0", "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseCPUStat(tc.stat1, tc.stat2).Percent; got != tc.want {
				t.Fatalf("parseCPUStat = %v，期望 %v", got, tc.want)
			}
		})
	}
}

func TestGetCPUTicksTable(t *testing.T) {
	cases := []struct {
		name      string
		line      string
		wantTotal uint64
		wantIdle  uint64
	}{
		{"包含 idle 与 iowait", "cpu  10 20 30 40 50", 150, 90},
		{"仅有 idle 没有 iowait", "cpu 1 2 3 4", 10, 4},
		{"字段不足返回 0", "cpu 1 2 3", 0, 0},
		{"非汇总行返回 0", "cpu0 1 2 3 4 5", 0, 0},
		{"非数字字段按 0 处理", "cpu x 2 3 4 5", 14, 9},
		{"空行返回 0", "", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			total, idle := getCPUTicks(tc.line)
			if total != tc.wantTotal || idle != tc.wantIdle {
				t.Fatalf("getCPUTicks(%q) = (%d, %d)，期望 (%d, %d)", tc.line, total, idle, tc.wantTotal, tc.wantIdle)
			}
		})
	}
}

func TestParseNetDevTable(t *testing.T) {
	header := "Inter-|   Receive |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n"
	loLine := "    lo: 500 5 0 0 0 0 0 0 500 5 0 0 0 0 0 0\n"
	ethLine := "  eth0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0\n"

	findNet := func(list []SysNetwork, name string) (SysNetwork, bool) {
		for _, n := range list {
			if n.Name == name {
				return n, true
			}
		}
		return SysNetwork{}, false
	}

	t.Run("无历史采样时速率全为 0 且 all 排除 lo", func(t *testing.T) {
		list, samples := parseNetDev(header+loLine+ethLine, nil, 1.0)
		if len(list) != 3 || list[0].Name != "all" {
			t.Fatalf("网卡列表异常: %+v", list)
		}
		all := list[0]
		if all.RxBytes != 1000 || all.TxBytes != 2000 || all.RxRate != 0 || all.TxRate != 0 {
			t.Fatalf("all 聚合异常: %+v", all)
		}
		if len(samples) != 2 || samples["eth0"].rxBytes != 1000 || samples["eth0"].txBytes != 2000 {
			t.Fatalf("采样快照异常: %+v", samples)
		}
	})

	t.Run("有历史采样且 dt 足够时计算速率", func(t *testing.T) {
		prev := map[string]netDevSample{"eth0": {rxBytes: 1000, txBytes: 2000}, "lo": {rxBytes: 500, txBytes: 500}}
		content := header + loLine + "  eth0: 3000 10 0 0 0 0 0 0 4000 20 0 0 0 0 0 0\n"
		list, _ := parseNetDev(content, prev, 2.0)
		eth, ok := findNet(list, "eth0")
		if !ok {
			t.Fatalf("缺少 eth0: %+v", list)
		}
		if eth.RxRate != 1000 || eth.TxRate != 1000 {
			t.Fatalf("eth0 速率异常: %+v", eth)
		}
		if eth.RxRateFormatted != "1000B" {
			t.Fatalf("速率格式化异常: %q", eth.RxRateFormatted)
		}
		if list[0].RxRate != 1000 || list[0].TxRate != 1000 {
			t.Fatalf("all 速率未聚合 eth0: %+v", list[0])
		}
	})

	t.Run("dt 过小不计算速率", func(t *testing.T) {
		prev := map[string]netDevSample{"eth0": {rxBytes: 0, txBytes: 0}}
		list, _ := parseNetDev(header+ethLine, prev, 0.1)
		eth, _ := findNet(list, "eth0")
		if eth.RxRate != 0 || eth.TxRate != 0 {
			t.Fatalf("dt<=0.3 时速率应为 0: %+v", eth)
		}
	})

	t.Run("计数器回退时该方向速率为 0 不产生下溢", func(t *testing.T) {
		prev := map[string]netDevSample{"eth0": {rxBytes: 5000, txBytes: 1000}}
		list, _ := parseNetDev(header+ethLine, prev, 2.0)
		eth, _ := findNet(list, "eth0")
		if eth.RxRate != 0 || eth.TxRate != 500 {
			t.Fatalf("回退处理异常: %+v", eth)
		}
	})

	t.Run("新出现的网卡不计算速率", func(t *testing.T) {
		prev := map[string]netDevSample{"lo": {rxBytes: 500, txBytes: 500}}
		list, _ := parseNetDev(header+ethLine, prev, 1.0)
		eth, _ := findNet(list, "eth0")
		if eth.RxRate != 0 || eth.TxRate != 0 {
			t.Fatalf("新网卡速率应为 0: %+v", eth)
		}
	})

	t.Run("只有 lo 时 all 取 lo 的数值", func(t *testing.T) {
		list, _ := parseNetDev(header+loLine, nil, 1.0)
		if len(list) != 2 || list[0].Name != "all" {
			t.Fatalf("网卡列表异常: %+v", list)
		}
		if list[0].RxBytes != 500 || list[0].TxBytes != 500 {
			t.Fatalf("仅 lo 时 all 应取 lo 数值: %+v", list[0])
		}
	})

	t.Run("畸形行全部跳过只保留 all", func(t *testing.T) {
		content := header + "    : 1 2 3 4 5 6 7 8 9\n  eth0: 1 2 3\n  eth1 100 200\n"
		list, samples := parseNetDev(content, nil, 1.0)
		if len(list) != 1 || list[0].Name != "all" {
			t.Fatalf("畸形行不应生成网卡项: %+v", list)
		}
		if list[0].RxBytes != 0 || list[0].TxBytes != 0 || len(samples) != 0 {
			t.Fatalf("畸形行不应产生数据: list=%+v samples=%+v", list, samples)
		}
	})
}

func procStatLine(pid int, comm string, utime, stime, rss uint64) string {
	return fmt.Sprintf("%d (%s) S 0 1 1 0 -1 0 0 0 0 0 %d %d 0 0 20 0 1 0 0 100 %d", pid, comm, utime, stime, rss)
}

func TestParseProcStatLinesTable(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		wantPIDs []int
		check    func(t *testing.T, list []rawProcStat)
	}{
		{
			name:     "正常行解析 utime+stime 与 rss",
			content:  procStatLine(1234, "nginx", 30, 20, 100) + "\n",
			wantPIDs: []int{1234},
			check: func(t *testing.T, list []rawProcStat) {
				if list[0].comm != "nginx" || list[0].ticks != 50 || list[0].rssBytes != 100*4096 {
					t.Fatalf("进程解析异常: %+v", list[0])
				}
			},
		},
		{
			name:     "进程名含空格与括号时按最后一个右括号切分",
			content:  procStatLine(88, "my (weird) proc", 5, 5, 10) + "\n",
			wantPIDs: []int{88},
			check: func(t *testing.T, list []rawProcStat) {
				if list[0].comm != "my (weird) proc" {
					t.Fatalf("comm 解析异常: %q", list[0].comm)
				}
			},
		},
		{
			name: "过滤探针进程与内核线程",
			content: procStatLine(1, "cat", 1, 1, 10) + "\n" +
				procStatLine(2, "ps", 1, 1, 10) + "\n" +
				procStatLine(3, "top", 1, 1, 10) + "\n" +
				procStatLine(4, "grep", 1, 1, 10) + "\n" +
				procStatLine(5, "kthreadd", 1, 1, 0) + "\n",
			wantPIDs: nil,
		},
		{
			name: "畸形行全部跳过",
			content: "garbage\nabc (x) S 0 1 1 0 -1 0 0 0 0 0 1 1 0 0 20 0 1 0 0 100 10\n" +
				"123 no-parens S 0 1 1 0 -1 0 0 0 0 0 1 1 0 0 20 0 1 0 0 100 10\n" +
				"124 (unclosed S 0 1 1 0 -1 0 0 0 0 0 1 1 0 0 20 0 1 0 0 100 10\n" +
				"125 (short) S 0 1\n" + procStatLine(126, "ok", 1, 2, 3) + "\n",
			wantPIDs: []int{126},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list := parseProcStatLines(tc.content)
			if len(list) != len(tc.wantPIDs) {
				t.Fatalf("解析数量 = %d，期望 %d（%+v）", len(list), len(tc.wantPIDs), list)
			}
			for i, want := range tc.wantPIDs {
				if list[i].pid != want {
					t.Fatalf("list[%d].pid = %d，期望 %d", i, list[i].pid, want)
				}
			}
			if tc.check != nil && len(list) > 0 {
				tc.check(t, list)
			}
		})
	}
}

func TestParseProcessesTable(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantLen int
		check   func(t *testing.T, list []SysProcess)
	}{
		{
			name:    "标准 ps 行解析并取可执行文件名",
			content: "12345 131584 0.4 15.9 /usr/bin/node /app/server.js\n",
			wantLen: 1,
			check: func(t *testing.T, list []SysProcess) {
				p := list[0]
				if p.PID != 12345 || p.RSSBytes != 131584*1024 || p.RSS != "128.5M" || p.MemPercent != 0.4 || p.CPUPercent != 15.9 || p.Command != "node" {
					t.Fatalf("进程字段解析异常: %+v", p)
				}
			},
		},
		{
			name: "跳过表头、探针进程、零 RSS 与畸形行",
			content: "PID RSS %MEM %CPU COMMAND\n" +
				"1 100 0.0 1.0 ps\n" +
				"2 100 0.0 1.0 top\n" +
				"3 100 0.0 1.0 grep\n" +
				"4 100 0.0 1.0 awk\n" +
				"5 0 0.0 0.0 kthreadd\n" +
				"6 100 0.0\n" +
				"7 abc x y cmd\n" +
				"8 2048 0.5 2.5 /usr/sbin/sshd -D\n",
			wantLen: 1,
			check: func(t *testing.T, list []SysProcess) {
				if list[0].PID != 8 || list[0].Command != "sshd" || list[0].RSSBytes != 2048*1024 {
					t.Fatalf("应仅保留 sshd 进程: %+v", list[0])
				}
			},
		},
		{
			name:    "空内容返回空列表",
			content: "",
			wantLen: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list := parseProcesses(tc.content)
			if len(list) != tc.wantLen {
				t.Fatalf("进程数量 = %d，期望 %d（%+v）", len(list), tc.wantLen, list)
			}
			if tc.check != nil && len(list) > 0 {
				tc.check(t, list)
			}
		})
	}
}

func TestParseSysInfoTable(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want SysInfo
	}{
		{
			name: "完整输出",
			raw: "Linux 5.15.0-89-generic x86_64\nIntel(R) Xeon(R) Platinum 8255C CPU @ 2.50GHz\n4\n" +
				"PRETTY_NAME=\"Ubuntu 22.04.3 LTS\"\nprod-app-01\n",
			want: SysInfo{
				OSName: "Ubuntu 22.04.3 LTS", Kernel: "5.15.0-89-generic", Arch: "x86_64",
				CPUModel: "Intel(R) Xeon(R) Platinum 8255C CPU @ 2.50GHz", CPUCores: 4, Hostname: "prod-app-01",
			},
		},
		{
			name: "空内容使用兜底值",
			raw:  "",
			want: SysInfo{OSName: "Linux", CPUCores: 1},
		},
		{
			name: "uname 只有一个字段时作为内核版本",
			raw:  "Linux\n",
			want: SysInfo{OSName: "Linux", Kernel: "Linux", CPUCores: 1},
		},
		{
			name: "核心数非法时回退为 1，PRETTY_NAME 无引号",
			raw:  "Linux 6.1 x86_64\nGeneric CPU\nabc\nPRETTY_NAME=Debian\nhost1\n",
			want: SysInfo{OSName: "Debian", Kernel: "6.1", Arch: "x86_64", CPUModel: "Generic CPU", CPUCores: 1, Hostname: "host1"},
		},
		{
			name: "核心数为 0 回退为 1，主机名跳过含等号的行",
			raw:  "Linux 6.1 x86_64\nCPU\n0\nPRETTY_NAME=\"Alpine\"\nFOO=bar\nrealhost\n",
			want: SysInfo{OSName: "Alpine", Kernel: "6.1", Arch: "x86_64", CPUModel: "CPU", CPUCores: 1, Hostname: "realhost"},
		},
		{
			name: "仅三行时没有主机名与系统名",
			raw:  "Linux 6.1 x86_64\nCPU\n-2",
			want: SysInfo{OSName: "Linux", Kernel: "6.1", Arch: "x86_64", CPUModel: "CPU", CPUCores: 1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseSysInfo(tc.raw); got != tc.want {
				t.Fatalf("parseSysInfo = %+v，期望 %+v", got, tc.want)
			}
		})
	}
}

func TestFormatBytesAndRateTable(t *testing.T) {
	byteCases := []struct {
		in   uint64
		want string
	}{
		{0, "0"}, {1, "1B"}, {1023, "1023B"}, {1024, "1.0K"}, {1536, "1.5K"},
		{1024 * 1024, "1.0M"}, {1024 * 1024 * 1024, "1.0G"}, {5 * 1024 * 1024 * 1024, "5.0G"},
	}
	for _, tc := range byteCases {
		if got := formatBytes(tc.in); got != tc.want {
			t.Fatalf("formatBytes(%d) = %q，期望 %q", tc.in, got, tc.want)
		}
	}

	rateCases := []struct {
		in   uint64
		want string
	}{
		{0, "0B"}, {1, "1B"}, {1023, "1023B"}, {1024, "1K"}, {2048, "2K"},
		{1024 * 1024, "1.0M"}, {1536 * 1024, "1.5M"},
	}
	for _, tc := range rateCases {
		if got := formatRate(tc.in); got != tc.want {
			t.Fatalf("formatRate(%d) = %q，期望 %q", tc.in, got, tc.want)
		}
	}
}

func TestIsLocalHostTable(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1":    true,
		"localhost":    true,
		"::1":          true,
		"127.0.0.2":    true,
		"192.168.1.10": false,
		"10.0.0.1":     false,
		"example.com":  false,
		"":             false,
	}
	for host, want := range cases {
		if got := isLocalHost(host); got != want {
			t.Fatalf("isLocalHost(%q) = %v，期望 %v", host, got, want)
		}
	}
}

func TestParseTopResBytesTable(t *testing.T) {
	cases := []struct {
		raw  string
		want uint64
	}{
		{"", 0},
		{"0", 0},
		{"1024", 1024 * 1024},
		{"512k", 512 * 1024},
		{"512K", 512 * 1024},
		{"1.5M", uint64(1.5 * 1024 * 1024)},
		{"1.5m", uint64(1.5 * 1024 * 1024)},
		{"2G", 2 * 1024 * 1024 * 1024},
		{"1T", 1024 * 1024 * 1024 * 1024},
		{"abc", 0},
		{"1.5X", 0},
	}
	for _, tc := range cases {
		if got := parseTopResBytes(tc.raw); got != tc.want {
			t.Fatalf("parseTopResBytes(%q) = %d，期望 %d", tc.raw, got, tc.want)
		}
	}
}

func topSample(cpuIdle string, rows ...string) string {
	lines := []string{
		"top - 14:15:35 up 9 days, 12:09,  3 users,  load average: 0.12, 0.12, 0.21",
		"Tasks:  39 total,   1 running,  37 sleeping,   0 stopped,   1 zombie",
		"%Cpu(s):  1.0 us,  1.0 sy,  0.0 ni, " + cpuIdle + " id,  0.0 wa,  0.0 hi,  0.0 si,  0.0 st",
		"",
		"    PID USER      PR  NI    VIRT    RES    SHR S  %CPU  %MEM     TIME+ COMMAND",
	}
	lines = append(lines, rows...)
	return strings.Join(lines, "\n")
}

func topRow(pid int, cpu, mem float64, resKB int, cmd string) string {
	return fmt.Sprintf("%d root 20 0 100000 %d 100 S %.1f %.1f 0:01.00 %s", pid, resKB, cpu, mem, cmd)
}

func TestParseTopOutputEdgeCasesTable(t *testing.T) {
	t.Run("缺少 top 标记返回失败", func(t *testing.T) {
		if _, _, _, ok := parseTopOutput("%Cpu(s): 1.0 id\n"); ok {
			t.Fatal("缺少 top 标记应返回 false")
		}
	})

	t.Run("只有 CPU 行没有进程时返回失败但保留 CPU 值", func(t *testing.T) {
		cpu, psCPU, psMem, ok := parseTopOutput(topSample("94.5"))
		if ok || psCPU != nil || psMem != nil {
			t.Fatalf("无进程时应返回 false 与 nil 列表: ok=%v cpu=%v", ok, psCPU)
		}
		if cpu.Percent != 5.5 {
			t.Fatalf("CPU 使用率 = %v，期望 5.5", cpu.Percent)
		}
	})

	t.Run("idle 超过 100 时下限钳制为 0", func(t *testing.T) {
		cpu, _, _, _ := parseTopOutput(topSample("105.0", topRow(1, 1.0, 1.0, 1024, "worker")))
		if cpu.Percent != 0 {
			t.Fatalf("CPU 使用率应钳制为 0，实际 %v", cpu.Percent)
		}
	})

	t.Run("idle 为负时上限钳制为 100", func(t *testing.T) {
		cpu, _, _, _ := parseTopOutput(topSample("-5.0", topRow(1, 1.0, 1.0, 1024, "worker")))
		if cpu.Percent != 100 {
			t.Fatalf("CPU 使用率应钳制为 100，实际 %v", cpu.Percent)
		}
	})

	t.Run("过滤探针进程与零内存内核线程", func(t *testing.T) {
		content := topSample("90.0",
			topRow(10, 9.0, 0.1, 1024, "top"),
			topRow(11, 8.0, 0.1, 1024, "ps"),
			topRow(12, 7.0, 0.0, 0, "kthreadd"),
			topRow(13, 6.0, 0.2, 2048, "nginx"),
		)
		_, psCPU, psMem, ok := parseTopOutput(content)
		if !ok {
			t.Fatal("应解析成功")
		}
		if len(psCPU) != 1 || len(psMem) != 1 || psCPU[0].Command != "nginx" {
			t.Fatalf("过滤结果异常: cpu=%+v mem=%+v", psCPU, psMem)
		}
	})

	t.Run("CPU 相同按内存降序、内存相同按 CPU 降序", func(t *testing.T) {
		content := topSample("90.0",
			topRow(1, 5.0, 1.0, 10240, "alpha"),
			topRow(2, 5.0, 2.0, 20480, "beta"),
			topRow(3, 9.0, 0.5, 5120, "gamma"),
			topRow(4, 1.0, 3.0, 30720, "delta"),
		)
		_, psCPU, psMem, ok := parseTopOutput(content)
		if !ok {
			t.Fatal("应解析成功")
		}
		wantCPU := []string{"gamma", "beta", "alpha", "delta"}
		for i, want := range wantCPU {
			if psCPU[i].Command != want {
				t.Fatalf("CPU 排序第 %d 位 = %q，期望 %q（完整=%v）", i, psCPU[i].Command, want, psCPU)
			}
		}
		wantMem := []string{"delta", "beta", "alpha", "gamma"}
		for i, want := range wantMem {
			if psMem[i].Command != want {
				t.Fatalf("内存排序第 %d 位 = %q，期望 %q（完整=%v）", i, psMem[i].Command, want, psMem)
			}
		}
	})

	t.Run("进程数量超过 12 个时截断", func(t *testing.T) {
		rows := make([]string, 0, 15)
		for i := 0; i < 15; i++ {
			rows = append(rows, topRow(100+i, float64(i+1), 0.1, 1024+i*128, fmt.Sprintf("worker%d", i)))
		}
		_, psCPU, psMem, ok := parseTopOutput(topSample("90.0", rows...))
		if !ok {
			t.Fatal("应解析成功")
		}
		if len(psCPU) != 12 || len(psMem) != 12 {
			t.Fatalf("列表应截断为 12，实际 cpu=%d mem=%d", len(psCPU), len(psMem))
		}
		if psCPU[0].Command != "worker14" {
			t.Fatalf("CPU 首位应为 worker14，实际 %q", psCPU[0].Command)
		}
	})
}
