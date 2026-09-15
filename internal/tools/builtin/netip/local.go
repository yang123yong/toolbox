package netip

import (
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

// 协议族取值（与前端展示一致）。
const (
	familyIPv4 = "IPv4"
	familyIPv6 = "IPv6"
)

// LocalAddr 描述本机的一个网卡地址。
type LocalAddr struct {
	Interface string `json:"interface"` // 网卡名称（如「以太网」）
	Index     int    `json:"index"`     // 网卡序号
	Address   string `json:"address"`   // 地址（IPv6 链路本地地址带 %网卡名 作用域）
	Family    string `json:"family"`    // IPv4 | IPv6
	PrefixLen int    `json:"prefixLen"` // 掩码前缀长度
	Mask      string `json:"mask"`      // IPv4 点分掩码（IPv6 为空）
	Scope     string `json:"scope"`     // 环回 / 链路本地 / 私有 / 公网 / 全局 等
	MAC       string `json:"mac"`       // 网卡硬件地址（可为空）
	Status    string `json:"status"`    // up（已启用）/ down（已断开）
}

// LocalListResult 是本机地址列举的结果：Text 供前端直接展示，Items 为结构化明细。
type LocalListResult struct {
	Family      string      `json:"family"`
	Count       int         `json:"count"`
	Text        string      `json:"text"`
	Items       []LocalAddr `json:"items"`
	CollectedAt string      `json:"collectedAt"`
}

// ListLocalAddrs 列举本机指定协议族的地址（family 取 familyIPv4 / familyIPv6）。
// 纯本地只读操作，不发起任何网络请求。
func ListLocalAddrs(family string) (LocalListResult, error) {
	if family != familyIPv4 && family != familyIPv6 {
		return LocalListResult{}, fmt.Errorf("不支持的协议族：%q", family)
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return LocalListResult{}, fmt.Errorf("读取本机网卡列表失败：%w", err)
	}

	items := make([]LocalAddr, 0, 8)
	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue // 个别网卡（如已拔出的虚拟网卡）枚举失败时跳过，不影响其余结果
		}

		status := "down"
		if iface.Flags&net.FlagUp != 0 {
			status = "up"
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			ip := ipNet.IP
			isV4 := ip.To4() != nil
			if (family == familyIPv4) != isV4 {
				continue
			}

			ones, _ := ipNet.Mask.Size()
			item := LocalAddr{
				Interface: iface.Name,
				Index:     iface.Index,
				Family:    family,
				PrefixLen: ones,
				MAC:       iface.HardwareAddr.String(),
				Status:    status,
			}

			if isV4 {
				v4 := ip.To4()
				item.Address = v4.String()
				if len(ipNet.Mask) == net.IPv4len {
					item.Mask = net.IP(ipNet.Mask).String()
				}
				item.Scope, _ = ipv4Scope(v4)
			} else {
				item.Scope = ipv6Scope(ip)
				item.Address = ip.String()
				if ip.IsLinkLocalUnicast() {
					// 链路本地地址必须带作用域（网卡名）才能被上层使用
					item.Address = fmt.Sprintf("%s%%%s", ip.String(), iface.Name)
				}
			}

			items = append(items, item)
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Status != items[j].Status {
			return items[i].Status == "up"
		}
		if items[i].Interface != items[j].Interface {
			return items[i].Interface < items[j].Interface
		}
		return items[i].Address < items[j].Address
	})

	collectedAt := time.Now().Format("2006-01-02 15:04:05")
	return LocalListResult{
		Family:      family,
		Count:       len(items),
		Items:       items,
		CollectedAt: collectedAt,
		Text:        formatLocalList(family, items, collectedAt),
	}, nil
}

// ipv6Scope 判定 IPv6 地址类型。
func ipv6Scope(ip net.IP) string {
	switch {
	case ip.IsLoopback():
		return "环回地址"
	case ip.IsLinkLocalUnicast():
		return "链路本地地址"
	case ip.IsMulticast():
		return "组播地址"
	case isUniqueLocalIPv6(ip):
		return "唯一本地地址（ULA）"
	case ip.IsGlobalUnicast():
		return "全局地址"
	default:
		return "未分类"
	}
}

// isUniqueLocalIPv6 判断是否为唯一本地地址 fc00::/7。
func isUniqueLocalIPv6(ip net.IP) bool {
	return len(ip) == net.IPv6len && ip[0]&0xfe == 0xfc
}

// formatLocalList 把地址明细排版成等宽文本，前端直接放进输出框展示。
func formatLocalList(family string, items []LocalAddr, collectedAt string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "本机 %s 列表（共 %d 个地址，采集时间 %s）", family, len(items), collectedAt)
	if len(items) == 0 {
		b.WriteString("\n未发现 " + family + " 地址，请检查网卡是否已启用。")
		return b.String()
	}

	for i, item := range items {
		mac := item.MAC
		if mac == "" {
			mac = "—"
		}
		fmt.Fprintf(&b, "\n\n[%d] %s（网卡序号 %d，状态：%s）", i+1, item.Interface, item.Index, item.Status)
		fmt.Fprintf(&b, "\n    地址：%s/%d", item.Address, item.PrefixLen)
		if item.Mask != "" {
			fmt.Fprintf(&b, "    掩码：%s", item.Mask)
		}
		fmt.Fprintf(&b, "\n    类型：%s    MAC：%s", item.Scope, mac)
	}
	return b.String()
}
