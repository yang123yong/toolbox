// Package sshclient: CPU 与网络指标解析
package sshclient

import (
	"bufio"
	"math"
	"strconv"
	"strings"
)

// parseCPUStat 根据两次采样计算实时 CPU 综合占用率
func parseCPUStat(stat1, stat2 string) SysCPU {
	total1, idle1 := getCPUTicks(stat1)
	total2, idle2 := getCPUTicks(stat2)

	if total2 > total1 && total2-total1 >= idle2-idle1 {
		deltaTotal := total2 - total1
		deltaIdle := idle2 - idle1
		pct := 100.0 * (1.0 - float64(deltaIdle)/float64(deltaTotal))
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		return SysCPU{Percent: math.Round(pct*10) / 10}
	}

	return SysCPU{Percent: 0}
}

// getCPUTicks 提取 /proc/stat 首行总 Tick 与空闲 Tick
func getCPUTicks(line string) (uint64, uint64) {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return 0, 0
	}
	var total uint64
	var idle uint64
	for i := 1; i < len(fields); i++ {
		val, _ := strconv.ParseUint(fields[i], 10, 64)
		total += val
		if i == 4 || i == 5 { // 4: idle, 5: iowait
			idle += val
		}
	}
	return total, idle
}

// parseNetDev 解析各网卡吞吐速率与累计流量
func parseNetDev(content string, prevSamples map[string]netDevSample, dt float64) ([]SysNetwork, map[string]netDevSample) {
	currentSamples := make(map[string]netDevSample)
	var networks []SysNetwork

	var allRxBytes, allTxBytes uint64
	var allRxRate, allTxRate uint64

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		if name == "" {
			continue
		}

		fields := strings.Fields(parts[1])
		if len(fields) < 9 {
			continue
		}

		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)

		currentSamples[name] = netDevSample{rxBytes: rx, txBytes: tx}

		var rxRate, txRate uint64
		if dt > 0.3 && prevSamples != nil {
			if prev, ok := prevSamples[name]; ok {
				if rx >= prev.rxBytes {
					rxRate = uint64(float64(rx-prev.rxBytes) / dt)
				}
				if tx >= prev.txBytes {
					txRate = uint64(float64(tx-prev.txBytes) / dt)
				}
			}
		}

		// 累加非 loopback 网卡为 all 综合指标 (若全为 lo 则累加 lo)
		if name != "lo" {
			allRxBytes += rx
			allTxBytes += tx
			allRxRate += rxRate
			allTxRate += txRate
		}

		networks = append(networks, SysNetwork{
			Name:            name,
			RxBytes:         rx,
			TxBytes:         tx,
			RxRate:          rxRate,
			TxRate:          txRate,
			RxRateFormatted: formatRate(rxRate),
			TxRateFormatted: formatRate(txRate),
		})
	}

	// 如果没有物理网卡只有 lo，则 all 取 lo
	if allRxBytes == 0 && allTxBytes == 0 && len(networks) > 0 {
		for _, nw := range networks {
			if nw.Name == "lo" {
				allRxBytes = nw.RxBytes
				allTxBytes = nw.TxBytes
				allRxRate = nw.RxRate
				allTxRate = nw.TxRate
				break
			}
		}
	}

	// 将 all 聚合指标插入首位
	allItem := SysNetwork{
		Name:            "all",
		RxBytes:         allRxBytes,
		TxBytes:         allTxBytes,
		RxRate:          allRxRate,
		TxRate:          allTxRate,
		RxRateFormatted: formatRate(allRxRate),
		TxRateFormatted: formatRate(allTxRate),
	}
	networks = append([]SysNetwork{allItem}, networks...)

	return networks, currentSamples
}
