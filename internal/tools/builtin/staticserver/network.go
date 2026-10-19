// network.go: 本机局域网 IP 枚举与对外访问 URL 生成
package staticserver

import (
	"fmt"
	"net"
)

// getLocalIPs 获取本机所有有效的 IPv4 局域网访问链接。
func getLocalIPs(port int) []string {
	urls := []string{fmt.Sprintf("http://localhost:%d", port), fmt.Sprintf("http://127.0.0.1:%d", port)}
	ifaces, err := net.Interfaces()
	if err != nil {
		return urls
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip4 := ip.To4()
			if ip4 == nil {
				continue
			}
			u := fmt.Sprintf("http://%s:%d", ip4.String(), port)
			// 去重
			exists := false
			for _, existing := range urls {
				if existing == u {
					exists = true
					break
				}
			}
			if !exists {
				urls = append(urls, u)
			}
		}
	}
	return urls
}
