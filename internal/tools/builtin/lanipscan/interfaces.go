// Package lanipscan 提供本地网络接口检测、前缀提取、CSV 导出与系统原生命令调起
package lanipscan

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"sort"
	"strings"
)

// GetLocalInterfaces 获取本机的有效 IPv4 网卡信息
func GetLocalInterfaces() ([]NetworkInterface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网卡信息失败: %w", err)
	}

	var results []NetworkInterface
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() {
				continue
			}

			ip := ipNet.IP.To4()
			if ip == nil {
				continue
			}

			ipStr := ip.String()
			maskStr := net.IP(ipNet.Mask).String()
			prefix := extractIPPrefix(ipStr)

			results = append(results, NetworkInterface{
				Name:   iface.Name,
				IP:     ipStr,
				Mask:   maskStr,
				Prefix: prefix,
			})
		}
	}

	return results, nil
}

// extractIPPrefix 提取 IPv4 地址前三段网段前缀
func extractIPPrefix(ipStr string) string {
	parts := strings.Split(strings.TrimSpace(ipStr), ".")
	if len(parts) >= 3 {
		return strings.Join(parts[:3], ".")
	}
	return ipStr
}

// ExportCSV 将扫描结果导出为 CSV 文本
func ExportCSV(prefix string, items []HostResult) (string, error) {
	_ = prefix
	var sb strings.Builder
	sb.WriteString("主机号,IP地址,状态,响应延迟(ms),MAC地址\n")

	sorted := make([]HostResult, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Host < sorted[j].Host
	})

	for _, item := range sorted {
		statusText := "正常/通"
		if item.Status != "online" {
			statusText = "不通"
		}
		rttText := "-"
		if item.RTTMs >= 0 {
			rttText = fmt.Sprintf("%d", item.RTTMs)
		}

		sb.WriteString(fmt.Sprintf("%d,%s,%s,%s,%s\n",
			item.Host,
			item.IP,
			statusText,
			rttText,
			item.MAC,
		))
	}

	return sb.String(), nil
}

// ExecuteToolCommand 呼出系统原生终端/浏览器/共享文件服务执行调试工具
func ExecuteToolCommand(cmdType, targetIP string) (map[string]string, error) {
	if runtime.GOOS != "windows" {
		return nil, fmt.Errorf("该快捷命令当前仅支持在 Windows 系统下直接调起")
	}

	targetIP = strings.TrimSpace(targetIP)
	if targetIP == "" {
		return nil, fmt.Errorf("目标 IP 不能为空")
	}

	var cmd *exec.Cmd

	switch cmdType {
	case "ping":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("ping %s", targetIP))
	case "tracert":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("tracert %s", targetIP))
	case "telnet":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("telnet %s", targetIP))
	case "netstat":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", "netstat -an")
	case "arp":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("arp -a %s", targetIP))
	case "share":
		cmd = exec.Command("cmd", "/c", "start", fmt.Sprintf("\\\\%s", targetIP))
	case "browser":
		cmd = exec.Command("cmd", "/c", "start", fmt.Sprintf("http://%s", targetIP))
	case "portscan":
		cmd = exec.Command("cmd", "/c", "start", "cmd", "/k", fmt.Sprintf("echo 正在对 %s 执行常用端口探测... & powershell -Command \"80,443,22,21,445,3389,8080,8443 | %% { $t=New-Object Net.Sockets.TcpClient; try{ $t.Connect('%s', $_); '端口 '+$_+' [开放]' }catch{ '端口 '+$_+' [关闭]' }finally{ $t.Close() } }\"", targetIP, targetIP))
	default:
		return nil, fmt.Errorf("未知的命令类型: %s", cmdType)
	}

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("调起系统命令失败: %w", err)
	}

	return map[string]string{"status": "ok"}, nil
}
