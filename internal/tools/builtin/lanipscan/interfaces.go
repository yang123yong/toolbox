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

func isVirtualInterfaceName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range []string{
		"vmware", "virtualbox", "vbox", "hyper-v", "vethernet",
		"loopback", "teredo", "isatap", "tailscale", "zerotier",
		"wireguard", "wintun", "openvpn", "sangfor", "docker",
		"wsl", "npcap", "bluetooth", "tunnel", "virtual",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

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

		isVirtual := isVirtualInterfaceName(iface.Name)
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
				Name:    iface.Name,
				IP:      ipStr,
				Mask:    maskStr,
				Prefix:  prefix,
				Virtual: isVirtual,
			})
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Virtual != results[j].Virtual {
			return !results[i].Virtual
		}
		return results[i].Name < results[j].Name
	})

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

func csvCell(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" && trimmed != "-" {
		switch trimmed[0] {
		case '=', '+', '-', '@', '\t', '\r':
			value = "'" + value
		}
	}
	if strings.ContainsAny(value, ",\"\r\n") {
		return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
	}
	return value
}

// ExportCSV 将扫描结果导出为 CSV 文本
func ExportCSV(prefix string, items []HostResult) (string, error) {
	_ = prefix
	var sb strings.Builder
	sb.WriteString("主机号,IP地址,状态,响应延迟(ms),MAC地址,主机名\n")

	sorted := make([]HostResult, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Host < sorted[j].Host
	})

	for _, item := range sorted {
		statusText := "正常/通"
		switch item.Status {
		case "online":
			statusText = "正常/通"
		case "offline":
			statusText = "不通"
		default:
			statusText = "未监测"
		}
		rttText := "-"
		if item.RTTMs >= 0 {
			rttText = fmt.Sprintf("%d", item.RTTMs)
		}

		sb.WriteString(fmt.Sprintf("%d,%s,%s,%s,%s,%s\n",
			item.Host,
			csvCell(item.IP),
			csvCell(statusText),
			rttText,
			csvCell(item.MAC),
			csvCell(item.Hostname),
		))
	}

	return sb.String(), nil
}

func buildToolCommandArgs(cmdType, targetIP string) ([]string, error) {
	if cmdType == "netstat" {
		return []string{"/c", "start", "", "cmd", "/k", "netstat", "-an"}, nil
	}

	cleanIP := strings.TrimSpace(targetIP)
	if cleanIP == "" {
		return nil, fmt.Errorf("目标 IP 不能为空")
	}
	parsed := net.ParseIP(cleanIP)
	if parsed == nil {
		return nil, fmt.Errorf("非法的目标 IP 地址：%q", targetIP)
	}
	safeIP := parsed.String()

	switch cmdType {
	case "ping":
		return []string{"/c", "start", "", "cmd", "/k", "ping", safeIP}, nil
	case "tracert":
		return []string{"/c", "start", "", "cmd", "/k", "tracert", safeIP}, nil
	case "telnet":
		return []string{"/c", "start", "", "cmd", "/k", "telnet", safeIP}, nil
	case "arp":
		return []string{"/c", "start", "", "cmd", "/k", "arp", "-a", safeIP}, nil
	case "share":
		return []string{"/c", "start", "", `\\` + safeIP}, nil
	case "browser":
		host := safeIP
		if parsed.To4() == nil {
			host = "[" + safeIP + "]"
		}
		return []string{"/c", "start", "", "http://" + host}, nil
	case "portscan":
		psScript := fmt.Sprintf("Write-Host '正在对 %s 执行常用端口探测...'; 80,443,22,21,445,3389,8080,8443 | ForEach-Object { $t = New-Object Net.Sockets.TcpClient; try { $t.Connect('%s', $_); '端口 ' + $_ + ' [开放]' } catch { '端口 ' + $_ + ' [关闭]' } finally { $t.Close() } }", safeIP, safeIP)
		return []string{"/c", "start", "", "powershell", "-NoExit", "-NoProfile", "-Command", psScript}, nil
	default:
		return nil, fmt.Errorf("未知的命令类型: %s", cmdType)
	}
}

// ExecuteToolCommand 呼出系统原生终端/浏览器/共享文件服务执行调试工具
func ExecuteToolCommand(cmdType, targetIP string) (map[string]string, error) {
	if runtime.GOOS == "darwin" {
		return executeDarwinToolCommand(cmdType, targetIP)
	}
	if runtime.GOOS != "windows" {
		return nil, fmt.Errorf("该快捷命令当前仅支持 Windows 和 macOS")
	}

	args, err := buildToolCommandArgs(cmdType, targetIP)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command("cmd", args...)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("调起系统命令失败: %w", err)
	}

	return map[string]string{"status": "ok"}, nil
}

func executeDarwinToolCommand(cmdType, targetIP string) (map[string]string, error) {
	runTerminal := func(scriptCmd string) error {
		osa := fmt.Sprintf(`tell application "Terminal"
	activate
	do script %q
end tell`, scriptCmd)
		return exec.Command("osascript", "-e", osa).Start()
	}

	if cmdType == "netstat" {
		if err := runTerminal("lsof -i -P -n"); err != nil {
			return nil, fmt.Errorf("打开终端失败: %w", err)
		}
		return map[string]string{"status": "ok"}, nil
	}

	cleanIP := strings.TrimSpace(targetIP)
	if cleanIP == "" {
		return nil, fmt.Errorf("目标 IP 不能为空")
	}
	parsed := net.ParseIP(cleanIP)
	if parsed == nil {
		return nil, fmt.Errorf("非法的目标 IP 地址：%q", targetIP)
	}
	safeIP := parsed.String()

	switch cmdType {
	case "ping":
		return map[string]string{"status": "ok"}, runTerminal("ping " + safeIP)
	case "tracert":
		return map[string]string{"status": "ok"}, runTerminal("traceroute " + safeIP)
	case "telnet":
		return map[string]string{"status": "ok"}, runTerminal("nc -vz " + safeIP + " 22 80 443")
	case "arp":
		return map[string]string{"status": "ok"}, runTerminal("arp -n " + safeIP)
	case "share":
		return map[string]string{"status": "ok"}, exec.Command("open", "smb://"+safeIP).Start()
	case "browser":
		host := safeIP
		if parsed.To4() == nil {
			host = "[" + safeIP + "]"
		}
		return map[string]string{"status": "ok"}, exec.Command("open", "http://"+host).Start()
	case "portscan":
		shellCmd := fmt.Sprintf("for p in 80 443 22 21 445 3389 8080 8443; do nc -z -G 1 %s $p && echo \"端口 $p [开放]\" || echo \"端口 $p [关闭]\"; done", safeIP)
		return map[string]string{"status": "ok"}, runTerminal(shellCmd)
	default:
		return nil, fmt.Errorf("未知的命令类型: %s", cmdType)
	}
}
