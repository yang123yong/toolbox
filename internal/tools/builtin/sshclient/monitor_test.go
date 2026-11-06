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
  12345 131584  0.4 15.9 heyeAgent
  23456 146841  0.4  1.3 node
  34567 5138022 15.6  0.7 mysqld
  45678 1572864  4.8  0.7 java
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
