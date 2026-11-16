// Package sshclient: 系统监控数据结构类型定义
package sshclient

// netDevSample 单个网卡瞬时累积收发流量快照
type netDevSample struct {
	rxBytes uint64
	txBytes uint64
}

// SysLoadAvg 系统 1/5/15 分钟负载均衡
type SysLoadAvg struct {
	Load1  string `json:"load1"`
	Load5  string `json:"load5"`
	Load15 string `json:"load15"`
}

// SysCPU CPU 实时综合使用率
type SysCPU struct {
	Percent float64 `json:"percent"`
}

// SysMemory 物理内存使用状态
type SysMemory struct {
	TotalBytes     uint64  `json:"totalBytes"`
	UsedBytes      uint64  `json:"usedBytes"`
	AvailableBytes uint64  `json:"availableBytes"`
	Percent        float64 `json:"percent"`
	TotalFormatted string  `json:"totalFormatted"`
	UsedFormatted  string  `json:"usedFormatted"`
}

// SysSwap 虚拟交换分区使用状态
type SysSwap struct {
	TotalBytes     uint64  `json:"totalBytes"`
	UsedBytes      uint64  `json:"usedBytes"`
	Percent        float64 `json:"percent"`
	TotalFormatted string  `json:"totalFormatted"`
	UsedFormatted  string  `json:"usedFormatted"`
}

// SysProcess 单个进程摘要条目
type SysProcess struct {
	PID        int     `json:"pid"`
	RSS        string  `json:"rss"`
	RSSBytes   uint64  `json:"rssBytes"`
	MemPercent float64 `json:"memPercent"`
	CPUPercent float64 `json:"cpuPercent"`
	Command    string  `json:"command"`
}

// SysNetwork 单个网卡设备收发速率与累计指标
type SysNetwork struct {
	Name            string `json:"name"`
	RxBytes         uint64 `json:"rxBytes"`
	TxBytes         uint64 `json:"txBytes"`
	RxRate          uint64 `json:"rxRate"`
	TxRate          uint64 `json:"txRate"`
	RxRateFormatted string `json:"rxRateFormatted"`
	TxRateFormatted string `json:"txRateFormatted"`
}

// SysInfo 系统基本硬件与发行版信息
type SysInfo struct {
	OSName   string `json:"osName"`
	Kernel   string `json:"kernel"`
	Arch     string `json:"arch"`
	CPUModel string `json:"cpuModel"`
	CPUCores int    `json:"cpuCores"`
	Hostname string `json:"hostname"`
}

// SysMonitorData 综合系统监控数据载荷
type SysMonitorData struct {
	IP           string       `json:"ip"`
	Port         int          `json:"port"`
	IsLocal      bool         `json:"isLocal"`
	LatencyMs    int64        `json:"latencyMs"`
	LatencyLabel string       `json:"latencyLabel"`
	UptimeText   string       `json:"uptimeText"`
	LoadAvg      SysLoadAvg   `json:"loadAvg"`
	CPU          SysCPU       `json:"cpu"`
	Memory       SysMemory    `json:"memory"`
	Swap         SysSwap      `json:"swap"`
	ProcessesCPU []SysProcess `json:"processesCpu"`
	ProcessesMem []SysProcess `json:"processesMem"`
	Networks     []SysNetwork `json:"networks"`
	SysInfo      SysInfo      `json:"sysInfo"`
	Timestamp    int64        `json:"timestamp"`
}

// rawProcStat 单个进程瞬时 CPU 累计 Tick 与常驻物理内存
type rawProcStat struct {
	pid      int
	comm     string
	ticks    uint64
	rssBytes uint64
}
