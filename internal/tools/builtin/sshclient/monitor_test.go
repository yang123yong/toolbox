package sshclient

import (
	"testing"
)

func TestParseMonitorOutput(t *testing.T) {
	raw := `===UPTIME===
19012345.67 1234567.89
===LOAD===
0.10 0.29 1.00 4/456 1520839
===MEM===
MemTotal:       32768000 kB
MemFree:         8527380 kB
MemAvailable:   22567453 kB
Buffers:         1896808 kB
Cached:          3502952 kB
SwapTotal:             0 kB
SwapFree:              0 kB
===STAT1===
cpu  2735614 3710 2525483 475528488 537218 0 666887 0 0 0
===NET===
Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo: 173126985 2246249    0    0    0     0          0         0 173126985 2246249    0    0    0     0       0          0
  eth0: 229431372  646720    0    0    0     0          0    380633 15507312  204401    0    0    0     0       0          0
===STAT2===
cpu  2735624 3710 2525493 475528988 537218 0 666887 0 0 0
===PS_CPU===
    PID   RSS %MEM %CPU COMMAND
  99999  4200  0.0  9.1 top
      2     0  0.0  0.0 kthreadd
  12345 131584  0.4 15.9 heyeAgent
  23456 146841  0.4  1.3 node
  34567 5138022 15.6  0.7 mysqld
  45678 1572864  4.8  0.7 java
  88888  3000  0.0  0.0 ps
===PS_MEM===
    PID   RSS %MEM %CPU COMMAND
  34567 5138022 15.6  0.7 mysqld
  45678 1572864  4.8  0.7 java
  23456 146841  0.4  1.3 node
  12345 131584  0.4 15.9 heyeAgent
===SYSINFO===
Linux 5.15.0-89-generic x86_64
Intel(R) Xeon(R) Platinum 8255C CPU @ 2.50GHz
4
PRETTY_NAME="Ubuntu 22.04.3 LTS"
prod-app-01
`

	sess := &SSHSession{
		ID:   "test-sess-1",
		Host: "182.61.131.58",
		Port: 22,
	}

	data, err := parseMonitorOutput(raw, sess, 18)
	if err != nil {
		t.Fatalf("parseMonitorOutput failed: %v", err)
	}

	if data.IP != "182.61.131.58" {
		t.Errorf("expected IP 182.61.131.58, got %s", data.IP)
	}

	if data.UptimeText != "运行 220 天" {
		t.Errorf("expected Uptime 运行 220 天, got %s", data.UptimeText)
	}

	if data.LoadAvg.Load1 != "0.10" || data.LoadAvg.Load5 != "0.29" || data.LoadAvg.Load15 != "1.00" {
		t.Errorf("unexpected loadavg: %+v", data.LoadAvg)
	}

	if data.CPU.Percent <= 0 {
		t.Errorf("expected CPU percent > 0, got %f", data.CPU.Percent)
	}

	if data.Memory.Percent <= 0 || data.Memory.TotalFormatted == "" {
		t.Errorf("unexpected memory: %+v", data.Memory)
	}

	if data.Swap.TotalFormatted != "0" || data.Swap.UsedFormatted != "0" {
		t.Errorf("unexpected swap: %+v", data.Swap)
	}

	if len(data.ProcessesCPU) != 4 {
		t.Fatalf("expected 4 processes, got %d", len(data.ProcessesCPU))
	}
	if data.ProcessesCPU[0].Command != "heyeAgent" {
		t.Errorf("expected first process heyeAgent, got %s", data.ProcessesCPU[0].Command)
	}
	if data.ProcessesCPU[0].CPUPercent != 15.9 {
		t.Errorf("expected 15.9%% CPU, got %f", data.ProcessesCPU[0].CPUPercent)
	}

	if len(data.Networks) < 2 {
		t.Fatalf("expected at least 2 networks, got %d", len(data.Networks))
	}

	if data.SysInfo.OSName != "Ubuntu 22.04.3 LTS" {
		t.Errorf("expected Ubuntu 22.04.3 LTS, got %s", data.SysInfo.OSName)
	}
	if data.SysInfo.CPUCores != 4 {
		t.Errorf("expected 4 cores, got %d", data.SysInfo.CPUCores)
	}
}

func TestParseTopOutput(t *testing.T) {
	mockTop := `top - 14:15:30 up 9 days, 12:09,  3 users,  load average: 0.12, 0.12, 0.21
Tasks:  39 total,   1 running,  37 sleeping,   0 stopped,   1 zombie
%Cpu(s):  1.0 us,  1.0 sy,  0.0 ni, 98.0 id,  0.0 wa,  0.0 hi,  0.0 si,  0.0 st
MiB Mem :  15930.1 total,   8201.2 free,   2137.9 used,   5591.0 buff/cache

    PID USER      PR  NI    VIRT    RES    SHR S  %CPU  %MEM     TIME+ COMMAND
      1 root      20   0  167244  13012   8544 S   0.0   0.1   4:24.33 systemd

top - 14:15:35 up 9 days, 12:09,  3 users,  load average: 0.12, 0.12, 0.21
Tasks:  39 total,   1 running,  37 sleeping,   0 stopped,   1 zombie
%Cpu(s):  2.4 us,  2.2 sy,  0.0 ni, 94.5 id,  0.3 wa,  0.0 hi,  0.5 si,  0.0 st
MiB Mem :  15930.1 total,   8201.2 free,   2137.9 used,   5591.0 buff/cache
MiB Swap:   4096.0 total,   4096.0 free,      0.0 used.  13462.3 avail Mem

    PID USER      PR  NI    VIRT    RES    SHR S  %CPU  %MEM     TIME+ COMMAND
     78 root      19  -1   72540  14980  13720 S   1.0   0.1  58:50.61 systemd-journal
      1 root      20   0  167244  13012   8544 S   0.3   0.1   4:24.33 systemd
1634691 yhy       20   0   17336   8228   5748 S   0.3   0.1   0:00.05 sshd
    330 yhy       20   0   11.0g  75248  52112 S   0.0   0.5   0:01.26 openclaw
    442 yhy       20   0   21.9g 855880  62264 S   0.0   5.2 154:30.18 openclaw-gateway
`

	cpu, psCPU, psMem, ok := parseTopOutput(mockTop)
	if !ok {
		t.Fatalf("expected parseTopOutput to succeed")
	}

	// 100.0 - 94.5 = 5.5%
	if cpu.Percent != 5.5 {
		t.Errorf("expected CPU 5.5, got %f", cpu.Percent)
	}

	// CPU 排序：首位必须是 systemd-journal (1.0%)
	if len(psCPU) != 5 {
		t.Fatalf("expected 5 processes in psCPU, got %d", len(psCPU))
	}
	if psCPU[0].Command != "systemd-journal" || psCPU[0].CPUPercent != 1.0 {
		t.Errorf("expected first CPU proc systemd-journal with 1.0%%, got %s (%f)", psCPU[0].Command, psCPU[0].CPUPercent)
	}

	// 内存排序：首位必须是 openclaw-gateway (855880 KiB = ~835.8 MB)
	if len(psMem) != 5 {
		t.Fatalf("expected 5 processes in psMem, got %d", len(psMem))
	}
	if psMem[0].Command != "openclaw-gateway" {
		t.Errorf("expected first Mem proc openclaw-gateway, got %s", psMem[0].Command)
	}
	if psMem[0].RSS != "835.8M" {
		t.Errorf("expected RSS 835.8M, got %s", psMem[0].RSS)
	}
	if psMem[1].Command != "openclaw" {
		t.Errorf("expected second Mem proc openclaw, got %s", psMem[1].Command)
	}

	// 测试 parseTopResBytes 各单位解析
	if parseTopResBytes("1024") != 1024*1024 {
		t.Errorf("expected 1024 to parse as 1024 KiB")
	}
	if parseTopResBytes("1.5M") != uint64(1.5*1024*1024) {
		t.Errorf("expected 1.5M to parse correctly")
	}
	if parseTopResBytes("2G") != uint64(2*1024*1024*1024) {
		t.Errorf("expected 2G to parse correctly")
	}
}

func TestParseTopOutput_ChineseLocale(t *testing.T) {
	mockChineseTop := `top - 14:43:10 up 221 days,  3:54,  2 users,  load average: 0.24, 0.25, 0.21
任务: 449 total,   1 running, 448 sleeping,   0 stopped,   0 zombie
%Cpu(s):  0.5 us,  0.2 sy,  0.0 ni, 99.2 id,  0.0 wa,  0.0 hi,  0.0 si,  0.0 st
MiB Mem :  32089.3 total,   423.1 free,   9239.6 used,  22426.6 buff/cache

进程号 USER      PR  NI    VIRT    RES    SHR    %CPU  %MEM     时间+ 命令
2248922 root     20   0  826768 129416  62668 S   3.3   0.4   0:10.00 nginx

top - 14:43:19 up 221 days,  3:54,  2 users,  load average: 0.24, 0.25, 0.21
任务: 449 total,   1 running, 448 sleeping,   0 stopped,   0 zombie
%Cpu(s):  0.5 us,  0.2 sy,  0.0 ni, 99.2 id,  0.0 wa,  0.0 hi,  0.0 si,  0.0 st
MiB Mem :  32089.3 total,   423.1 free,   9239.6 used,  22426.6 buff/cache
MiB Swap:    0.0 total,     0.0 free,      0.0 used.  22369.2 avail Mem

进程号 USER      PR  NI    VIRT    RES    SHR S  %CPU  %MEM     时间+ 命令
2248922 root     20   0  826768 129416  62668 S   3.3   0.4   0:10.50 nginx
   3709 lxd      20   0   16.5g   4.9g  31460 S   1.0  15.6  15:20.10 container
  42094 root     20   0 1248912  31396  15560 S   0.7   0.1   1:05.30 dockerd
`

	cpu, psCPU, psMem, ok := parseTopOutput(mockChineseTop)
	if !ok {
		t.Fatalf("expected parseTopOutput to handle Chinese locale")
	}

	if cpu.Percent != 0.8 {
		t.Errorf("expected CPU 0.8, got %f", cpu.Percent)
	}

	if len(psCPU) != 3 {
		t.Fatalf("expected 3 processes in psCPU, got %d", len(psCPU))
	}
	if psCPU[0].PID != 2248922 || psCPU[0].Command != "nginx" || psCPU[0].CPUPercent != 3.3 {
		t.Errorf("unexpected first CPU process: %+v", psCPU[0])
	}

	if len(psMem) != 3 {
		t.Fatalf("expected 3 processes in psMem, got %d", len(psMem))
	}
	if psMem[0].PID != 3709 || psMem[0].Command != "container" {
		t.Errorf("expected container (4.9g) as top memory process, got %+v", psMem[0])
	}
}

func TestProcStatDelta(t *testing.T) {
	// 样本 1：系统总 Tick 10000，idle 9000
	// 进程 1 (systemd): 100 ticks, 3000 pages (12MB)
	// 进程 2248922 (heyeAgent): 1000 ticks, 32000 pages (128MB)
	// 进程 2 (kthreadd): 50 ticks, 0 pages (内核线程，应被忽略)
	sample1 := `===SYSINFO===
Linux 5.15.0 x86_64
Intel Xeon
4
Ubuntu 22.04
server-1
===STAT===
cpu  500 0 500 9000 0 0 0 0 0 0
===PROCS===
1 (systemd) S 0 1 1 0 -1 4194560 0 0 0 0 50 50 0 0 20 0 1 0 0 0 3000
2 (kthreadd) S 0 0 0 0 -1 4194560 0 0 0 0 25 25 0 0 20 0 1 0 0 0 0
2248922 (heyeAgent) S 0 1 1 0 -1 4194560 0 0 0 0 500 500 0 0 20 0 1 0 0 0 32000
`

	// 样本 2 (2秒后)：
	// 系统总 Tick 增加 2000 (总 12000)，idle 增加 1800 (总 10800) -> 增量 CPU = (2000-1800)/2000 = 10.0%
	// 进程 1 (systemd): 102 ticks (增量 2 ticks) -> (2 * 4 / 2000) * 100 = 0.4%
	// 进程 2248922 (heyeAgent): 1150 ticks (增量 150 ticks) -> (150 * 4 / 2000) * 100 = 30.0%
	sample2 := `===SYSINFO===
Linux 5.15.0 x86_64
Intel Xeon
4
Ubuntu 22.04
server-1
===STAT===
cpu  600 0 600 10800 0 0 0 0 0 0
===PROCS===
1 (systemd) S 0 1 1 0 -1 4194560 0 0 0 0 51 51 0 0 20 0 1 0 0 0 3000
2 (kthreadd) S 0 0 0 0 -1 4194560 0 0 0 0 25 25 0 0 20 0 1 0 0 0 0
2248922 (heyeAgent) S 0 1 1 0 -1 4194560 0 0 0 0 575 575 0 0 20 0 1 0 0 0 32000
`

	sess := &SSHSession{
		ID:   "test-delta-sess",
		Host: "127.0.0.1",
		Port: 22,
	}

	// 第 1 轮采集（记录初值）
	_, err := parseMonitorOutput(sample1, sess, 10)
	if err != nil {
		t.Fatalf("first parse failed: %v", err)
	}

	// 第 2 轮采集（真实 2 秒 Delta 增量计算）
	data, err := parseMonitorOutput(sample2, sess, 10)
	if err != nil {
		t.Fatalf("second parse failed: %v", err)
	}

	// 系统 CPU 增量: 10.0%
	if data.CPU.Percent != 10.0 {
		t.Errorf("expected system CPU 10.0, got %f", data.CPU.Percent)
	}

	// 进程列表:
	// 第 1 名必须是 heyeAgent (30.0%)
	// 第 2 名必须是 systemd (0.4%)
	// 内核线程 kthreadd (RSS=0) 必须被完全过滤
	if len(data.ProcessesCPU) != 2 {
		t.Fatalf("expected 2 processes (kthreadd excluded), got %d", len(data.ProcessesCPU))
	}
	if data.ProcessesCPU[0].Command != "heyeAgent" || data.ProcessesCPU[0].CPUPercent != 30.0 {
		t.Errorf("expected heyeAgent 30.0%%, got %+v", data.ProcessesCPU[0])
	}
	if data.ProcessesCPU[1].Command != "systemd" || data.ProcessesCPU[1].CPUPercent != 0.4 {
		t.Errorf("expected systemd 0.4%%, got %+v", data.ProcessesCPU[1])
	}
}
