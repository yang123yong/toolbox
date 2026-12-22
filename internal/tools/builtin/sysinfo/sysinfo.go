// Package sysinfo 提供「系统信息」工具模块，采集本地系统的硬件、内存、磁盘、网络与操作系统参数：
//
//   - 操作系统版本、内核架构、主机名、登录用户
//   - CPU 处理器型号、逻辑核心数
//   - 内存（RAM）总量、已用量、可用量及使用率
//   - 磁盘分区（C:\、D:\等）挂载点、容量、可用空间及使用百分比
//   - 网卡设备列表、MAC 地址、IPv4/IPv6 地址
//   - 系统开机持续运行时间 (Uptime) 与系统时间
package sysinfo

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"toolbox/internal/tools"
)

const ToolID = "sys-info"

const (
	ActionGetSysInfo = "get-sys-info"
)

type Tool struct{}

func New() *Tool { return &Tool{} }

func (t *Tool) Info() tools.Info {
	return tools.Info{
		ID:          ToolID,
		Name:        "系统信息",
		Description: "本地系统详细信息统计：操作系统版本、CPU 处理器、内存使用率、磁盘容量与挂载、网络网卡设备及运行时间",
		Category:    tools.CatSystem, // 归入「系统与桌面」分类
		Tags:        []string{"系统", "硬件", "cpu", "内存", "磁盘", "网卡", "操作系统", "uptime"},
		Keywords: []string{
			"系统信息", "操作系统", "硬件信息", "cpu", "内存", "ram", "磁盘", "硬盘",
			"分区", "网卡", "mac", "主机名", "运行时间", "uptime", "systeminfo", "sysinfo",
		},
		Icon:    "monitor",
		Order:   10,
		DocPath: "docs/系统信息使用说明.md",
	}
}

type Payload struct {
	Action string `json:"action"`
}

type SystemInfoData struct {
	OS      OSData      `json:"os"`
	CPU     CPUData     `json:"cpu"`
	Memory  MemoryData  `json:"memory"`
	Disks   []DiskData  `json:"disks"`
	NetIfs  []NetIfData `json:"netIfs"`
	Env     EnvData     `json:"env"`
	TimeNow string      `json:"timeNow"`
}

type OSData struct {
	Caption      string `json:"caption"`
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	Hostname     string `json:"hostname"`
	Username     string `json:"username"`
	GoVersion    string `json:"goVersion"`
	UptimeSec    uint64 `json:"uptimeSec"`
	UptimeText   string `json:"uptimeText"`
	BootTimeText string `json:"bootTimeText"`
}

type CPUData struct {
	Model        string `json:"model"`
	LogicalCores int    `json:"logicalCores"`
	Architecture string `json:"architecture"`
}

type MemoryData struct {
	TotalBytes  uint64  `json:"totalBytes"`
	AvailBytes  uint64  `json:"availBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	UsedPercent float64 `json:"usedPercent"`
	TotalMB     uint64  `json:"totalMB"`
	UsedMB      uint64  `json:"usedMB"`
	AvailMB     uint64  `json:"availMB"`
}

type DiskData struct {
	Drive       string  `json:"drive"`
	Label       string  `json:"label,omitempty"`
	DriveType   string  `json:"driveType,omitempty"`
	TotalBytes  uint64  `json:"totalBytes"`
	FreeBytes   uint64  `json:"freeBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	UsedPercent float64 `json:"usedPercent"`
	TotalGB     float64 `json:"totalGB"`
	FreeGB      float64 `json:"freeGB"`
	UsedGB      float64 `json:"usedGB"`
}

type NetIfData struct {
	Name   string   `json:"name"`
	MAC    string   `json:"mac"`
	IPv4   []string `json:"ipv4"`
	IPv6   []string `json:"ipv6"`
	Status string   `json:"status"`
	IsUp   bool     `json:"isUp"`
}

type EnvData struct {
	ComputerName string `json:"computerName"`
	SystemRoot   string `json:"systemRoot"`
	TempDir      string `json:"tempDir"`
}

func (t *Tool) Run(ctx context.Context, payload string) (any, error) {
	_ = ctx
	var p Payload
	if strings.TrimSpace(payload) != "" {
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("参数格式错误: %w", err)
		}
	}
	if p.Action != "" && p.Action != ActionGetSysInfo {
		return nil, fmt.Errorf("不支持的操作: %s", p.Action)
	}

	return collectSystemInfo()
}

func collectSystemInfo() (*SystemInfoData, error) {
	hostname, _ := os.Hostname()
	username := os.Getenv("USERNAME")
	if username == "" {
		username = os.Getenv("USER")
	}

	uptimeSec := getUptimeSec()
	bootTime := time.Now().Add(-time.Duration(uptimeSec) * time.Second)

	osInfo := OSData{
		Caption:      getOSCaption(),
		GOOS:         runtime.GOOS,
		GOARCH:       runtime.GOARCH,
		Hostname:     hostname,
		Username:     username,
		GoVersion:    runtime.Version(),
		UptimeSec:    uptimeSec,
		UptimeText:   formatUptime(uptimeSec),
		BootTimeText: bootTime.Format("2006-01-02 15:04:05"),
	}

	cpuInfo := CPUData{
		Model:        getCPUModel(),
		LogicalCores: runtime.NumCPU(),
		Architecture: runtime.GOARCH,
	}

	memInfo := getMemoryData()
	disks := getDisksData()
	netIfs := getNetIfsData()

	envInfo := EnvData{
		ComputerName: os.Getenv("COMPUTERNAME"),
		SystemRoot:   os.Getenv("SystemRoot"),
		TempDir:      os.TempDir(),
	}

	return &SystemInfoData{
		OS:      osInfo,
		CPU:     cpuInfo,
		Memory:  memInfo,
		Disks:   disks,
		NetIfs:  netIfs,
		Env:     envInfo,
		TimeNow: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func getNetIfsData() []NetIfData {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var list []NetIfData
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		var v4s, v6s []string
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			if ipNet.IP.To4() != nil {
				v4s = append(v4s, ipNet.IP.String())
			} else if ipNet.IP.To16() != nil {
				v6s = append(v6s, ipNet.IP.String())
			}
		}
		if len(v4s) > 0 || len(v6s) > 0 {
			list = append(list, NetIfData{
				Name:   iface.Name,
				MAC:    strings.ToUpper(iface.HardwareAddr.String()),
				IPv4:   v4s,
				IPv6:   v6s,
				Status: iface.Flags.String(),
				IsUp:   iface.Flags&net.FlagUp != 0,
			})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].IsUp != list[j].IsUp {
			return list[i].IsUp
		}
		return list[i].Name < list[j].Name
	})
	return list
}

func formatUptime(sec uint64) string {
	days := sec / 86400
	hours := (sec % 86400) / 3600
	mins := (sec % 3600) / 60
	secs := sec % 60
	if days > 0 {
		return fmt.Sprintf("%d天 %d小时 %d分 %d秒", days, hours, mins, secs)
	}
	if hours > 0 {
		return fmt.Sprintf("%d小时 %d分 %d秒", hours, mins, secs)
	}
	return fmt.Sprintf("%d分 %d秒", mins, secs)
}
