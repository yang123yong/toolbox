package sysinfo

import "testing"

func TestDarwinParsers(t *testing.T) {
	total := parseDarwinMemTotal("17179869184\n")
	if total != 16*1024*1024*1024 {
		t.Fatalf("unexpected total mem bytes: %d", total)
	}

	vmSample := `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                               102400.
Pages active:                             320000.
Pages inactive:                           250000.
Pages speculative:                          1000.
Pages throttled:                               0.
Pages wired down:                         120000.
Pages occupied by compressor:                80000.
`
	mem := parseDarwinVMStat(vmSample, total)
	wantUsedMB := uint64((320000+120000+80000)*16384) / (1024 * 1024)
	if mem.TotalMB != 16384 || mem.UsedMB != wantUsedMB || mem.AvailMB != 16384-wantUsedMB {
		t.Fatalf("unexpected darwin vm_stat parsed mem: %+v", mem)
	}

	boot := parseDarwinBootTimeSec("{ sec = 1700000000, usec = 123456 } Wed Nov 15 00:00:00 2023", 1700003600)
	if boot != 3600 {
		t.Fatalf("expected uptime 3600s, got %d", boot)
	}

	dfSample := `Filesystem     1024-blocks      Used Available Capacity  Mounted on
/dev/disk3s1s1   482797652  11245672 260000000     5%    /
devfs                  210       210         0   100%    /dev
/dev/disk3s6     482797652   2097152 260000000     1%    /System/Volumes/VM
/dev/disk3s5     482797652 200000000 260000000    44%    /System/Volumes/Data
`
	disks := parseDarwinDisksDF(dfSample)
	if len(disks) != 2 || disks[0].Drive != "/" || disks[1].Drive != "/System/Volumes/Data" {
		t.Fatalf("unexpected parsed darwin disks: %+v", disks)
	}
}
